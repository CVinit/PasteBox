package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pastebox/internal/app"
	"pastebox/internal/config"
	"pastebox/internal/httpserver"
)

type cliCleanScanner struct{}

func (cliCleanScanner) Scan(_ context.Context, _ string, _ string, _ []byte) (app.ScanResult, error) {
	return app.ScanResult{Status: "clean"}, nil
}

func TestCLISendStreamsFilesAndTextViaAPIToken(t *testing.T) {
	cfg := config.FromEnv()
	svc := app.New(cfg)
	admin, err := svc.SeedAdmin("cli-admin@example.com", "password123")
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	createdToken, err := svc.CreateAPITokenWithContext(context.Background(), admin.ID, app.APITokenInput{
		Name:  "CLI Integration Test",
		Scope: "send",
	})
	if err != nil {
		t.Fatalf("issue send API token: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(httpserver.NewWithService(cfg, logger, svc))
	defer srv.Close()

	tmpDir := t.TempDir()
	fileA := filepath.Join(tmpDir, "readme.md")
	fileB := filepath.Join(tmpDir, "config.json")
	if err := os.WriteFile(fileA, []byte("# Hello CLI\n"), 0o600); err != nil {
		t.Fatalf("write fileA: %v", err)
	}
	if err := os.WriteFile(fileB, []byte(`{"ok":true}`), 0o600); err != nil {
		t.Fatalf("write fileB: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{
		"send",
		"--url", srv.URL,
		"--token", createdToken.Token,
		"--title", "CLI Multi-File Drop",
		"--claims", "2",
		"--json",
		fileA,
		fileB,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%q", code, stderr.String())
	}

	var out struct {
		TransferID string `json:"transferId"`
		PasteID    string `json:"pasteId"`
		ShareURL   string `json:"shareUrl"`
		PickupCode string `json:"pickupCode"`
		ClaimQuota int    `json:"claimQuota"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("decode CLI JSON output %q: %v", stdout.String(), err)
	}
	if out.TransferID == "" || len(out.PickupCode) != 6 || !strings.Contains(out.ShareURL, "/s/") {
		t.Fatalf("unexpected CLI output: %#v", out)
	}

	// Also verify piped stdin text send via runSendWithStdin.
	stdout.Reset()
	stderr.Reset()
	code = runSendWithStdin(
		[]string{"--url", srv.URL, "--token", createdToken.Token, "--title", "Stdin Snippet"},
		strings.NewReader("package main\nfunc main() {}\n"),
		&stdout,
		&stderr,
	)
	if code != 0 {
		t.Fatalf("expected stdin send exit 0, got %d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Pickup code:") || !strings.Contains(stdout.String(), "/s/") {
		t.Fatalf("expected human-readable share summary, got %q", stdout.String())
	}

	// Verify claim + ZIP download on the published multi-file CLI transfer after scan clean.
	idx := strings.LastIndex(out.ShareURL, "/s/")
	if idx < 0 {
		t.Fatalf("expected /s/<token> in ShareURL %q", out.ShareURL)
	}
	tokenPart := out.ShareURL[idx+3:]
	pasteList, err := svc.ListPastes(admin.ID, app.ListOptions{})
	if err != nil {
		t.Fatalf("list admin pastes: %v", err)
	}
	for _, p := range pasteList {
		for _, att := range p.Attachments {
			_ = svc.RunAttachmentScan(cliCleanScanner{}, att.ID)
		}
	}
	csrfRes, err := srv.Client().Get(srv.URL + "/api/v1/csrf")
	if err != nil {
		t.Fatalf("get csrf: %v", err)
	}
	var csrfBody struct {
		CSRFToken string `json:"csrfToken"`
	}
	_ = json.NewDecoder(csrfRes.Body).Decode(&csrfBody)
	csrfCookies := csrfRes.Cookies()
	_ = csrfRes.Body.Close()

	claimReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/shares/"+tokenPart+"/claims", strings.NewReader(`{"operationId":"cli-claim-1"}`))
	claimReq.Header.Set("Content-Type", "application/json")
	claimReq.Header.Set("X-CSRF-Token", csrfBody.CSRFToken)
	for _, c := range csrfCookies {
		claimReq.AddCookie(c)
	}
	claimRes, err := srv.Client().Do(claimReq)
	if err != nil {
		t.Fatalf("claim CLI share: %v", err)
	}
	defer claimRes.Body.Close()
	if claimRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(claimRes.Body)
		t.Fatalf("claim status %d: %s", claimRes.StatusCode, string(body))
	}

	zipReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/shares/"+tokenPart+"/attachments/archive.zip", nil)
	for _, c := range claimRes.Cookies() {
		zipReq.AddCookie(c)
	}
	zipRes, err := srv.Client().Do(zipReq)
	if err != nil {
		t.Fatalf("download CLI zip: %v", err)
	}
	defer zipRes.Body.Close()
	if zipRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(zipRes.Body)
		t.Fatalf("zip download status %d: %s", zipRes.StatusCode, string(body))
	}
	zipBytes, _ := io.ReadAll(zipRes.Body)
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil || len(zr.File) != 2 {
		t.Fatalf("expected 2 files in downloaded CLI archive, got len=%d err=%v", len(zr.File), err)
	}
}
