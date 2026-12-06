package httpserver

import (
	"archive/zip"
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pastebox/internal/app"
	"pastebox/internal/config"
)

func TestAPITokenScopesSessionIsolationAndArchiveEndpoints(t *testing.T) {
	cfg := config.FromEnv()
	svc := app.New(cfg)
	disableRegistrationEmailVerification(t, svc)
	handler := NewWithService(cfg, slog.New(slog.NewTextHandler(testWriter{t: t}, nil)), svc)
	sessionClient := newHTTPTestClient(t, handler)
	regRes := registerHTTPUser(t, sessionClient, "token-http@example.com", "Token User")
	var regAuth struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	decodeResponse(t, regRes, &regAuth)
	userID := regAuth.User.ID

	// Issue send, read, and full tokens via cookie session.
	createToken := func(name string, scope string) app.CreatedAPIToken {
		t.Helper()
		res := sessionClient.json(http.MethodPost, "/api/v1/me/tokens", `{"name":"`+name+`","scope":"`+scope+`"}`)
		assertStatus(t, res, http.StatusCreated)
		var out app.CreatedAPIToken
		decodeResponse(t, res, &out)
		if !strings.HasPrefix(out.Token, "pbx_") {
			t.Fatalf("expected pbx_ token, got %q", out.Token)
		}
		return out
	}
	sendTok := createToken("CLI Send", "send")
	readTok := createToken("Read Only", "read")
	fullTok := createToken("Full Access", "full")

	bearerJSON := func(token string, method string, path string, body string) *httptest.ResponseRecorder {
		t.Helper()
		var reader io.Reader
		if body != "" {
			reader = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, path, reader)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}

	// 1. Send-scoped token can create & publish a text transfer WITHOUT CSRF header/cookie.
	createTransferRes := bearerJSON(sendTok.Token, http.MethodPost, "/api/v1/transfers", `{"title":"CLI Transfer","text":"hello from send scope","expiresInSeconds":3600,"claimQuota":2,"items":[]}`)
	assertStatus(t, createTransferRes, http.StatusCreated)
	var createdTransfer struct {
		Transfer struct {
			ID string `json:"id"`
		} `json:"transfer"`
	}
	decodeResponse(t, createTransferRes, &createdTransfer)
	publishRes := bearerJSON(sendTok.Token, http.MethodPost, "/api/v1/transfers/"+createdTransfer.Transfer.ID+"/publish", `{}`)
	assertStatus(t, publishRes, http.StatusOK)

	// 2. Send-scoped token CANNOT list pastes, manage tokens, or hit admin endpoints.
	assertStatus(t, bearerJSON(sendTok.Token, http.MethodGet, "/api/v1/pastes", ""), http.StatusForbidden)
	assertStatus(t, bearerJSON(sendTok.Token, http.MethodGet, "/api/v1/me/tokens", ""), http.StatusForbidden)
	assertStatus(t, bearerJSON(sendTok.Token, http.MethodGet, "/api/v1/admin/dashboard", ""), http.StatusForbidden)

	// 3. Full-scoped token CAN create pastes & list pastes, STILL CANNOT manage tokens or delete account.
	pasteRes := bearerJSON(fullTok.Token, http.MethodPost, "/api/v1/pastes", `{"title":"Multi File Bundle","text":"archive test","expiresInSeconds":3600}`)
	assertStatus(t, pasteRes, http.StatusCreated)
	var createdPaste app.Paste
	decodeResponse(t, pasteRes, &createdPaste)
	assertStatus(t, bearerJSON(fullTok.Token, http.MethodPost, "/api/v1/me/tokens", `{"name":"escalate","scope":"full"}`), http.StatusForbidden)
	assertStatus(t, bearerJSON(fullTok.Token, http.MethodPost, "/api/v1/me/delete-request", `{}`), http.StatusForbidden)

	// 4. Read-scoped token CAN read pastes, CANNOT create or delete pastes.
	assertStatus(t, bearerJSON(readTok.Token, http.MethodGet, "/api/v1/pastes", ""), http.StatusOK)
	assertStatus(t, bearerJSON(readTok.Token, http.MethodPost, "/api/v1/pastes", `{"title":"Nope","text":"denied","expiresInSeconds":3600}`), http.StatusForbidden)
	assertStatus(t, bearerJSON(readTok.Token, http.MethodDelete, "/api/v1/pastes/"+createdPaste.ID, ""), http.StatusForbidden)

	// 5. Malformed/invalid Bearer header NEVER falls back to valid session cookies on the same request.
	mixedReq := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	mixedReq.Header.Set("Authorization", "Bearer pbx_invalid_token_value")
	for _, cookie := range sessionClient.cookies {
		mixedReq.AddCookie(cookie)
	}
	mixedRes := httptest.NewRecorder()
	handler.ServeHTTP(mixedRes, mixedReq)
	assertStatus(t, mixedRes, http.StatusUnauthorized)

	// 6. Attach two files to createdPaste, mark clean, create share, and test both owner & public ZIP archive HTTP endpoints.
	att1, err := svc.AddAttachment(userID, createdPaste.ID, "alpha.txt", "text/plain", []byte("alpha-content"))
	if err != nil {
		t.Fatalf("add alpha.txt: %v", err)
	}
	att2, err := svc.AddAttachment(userID, createdPaste.ID, "beta.txt", "text/plain", []byte("beta-content"))
	if err != nil {
		t.Fatalf("add beta.txt: %v", err)
	}
	if err := svc.RunAttachmentScan(staticHTTPScanner{result: app.ScanResult{Status: "clean"}}, att1.ID); err != nil {
		t.Fatalf("mark att1 clean: %v", err)
	}
	if err := svc.RunAttachmentScan(staticHTTPScanner{result: app.ScanResult{Status: "clean"}}, att2.ID); err != nil {
		t.Fatalf("mark att2 clean: %v", err)
	}

	ownerZipRes := bearerJSON(readTok.Token, http.MethodGet, "/api/v1/pastes/"+createdPaste.ID+"/attachments/archive.zip", "")
	assertStatus(t, ownerZipRes, http.StatusOK)
	if ct := ownerZipRes.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/zip") {
		t.Fatalf("expected application/zip content type, got %q", ct)
	}
	zr, err := zip.NewReader(bytes.NewReader(ownerZipRes.Body.Bytes()), int64(ownerZipRes.Body.Len()))
	if err != nil || len(zr.File) != 2 {
		t.Fatalf("expected valid 2-file owner zip, len=%d err=%v", len(zr.File), err)
	}

	share, err := svc.CreateShare(userID, createdPaste.ID, app.ShareInput{ExpiresInSeconds: 3600})
	if err != nil {
		t.Fatalf("create share: %v", err)
	}
	anonClient := newHTTPTestClient(t, handler)
	accessRes := anonClient.json(http.MethodPost, "/api/v1/shares/"+share.Token+"/access", `{}`)
	assertStatus(t, accessRes, http.StatusOK)
	pubRes := anonClient.doWithoutCSRF(httptest.NewRequest(http.MethodGet, "/api/v1/shares/"+share.Token+"/attachments/archive.zip", nil))
	assertStatus(t, pubRes, http.StatusOK)
	pubZr, err := zip.NewReader(bytes.NewReader(pubRes.Body.Bytes()), int64(pubRes.Body.Len()))
	if err != nil || len(pubZr.File) != 2 {
		t.Fatalf("expected valid 2-file public share zip, len=%d err=%v", len(pubZr.File), err)
	}
}
