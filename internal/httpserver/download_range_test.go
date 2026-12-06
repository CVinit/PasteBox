package httpserver

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pastebox/internal/app"
	"pastebox/internal/config"
	"pastebox/internal/objectstore"
)

type presignCapableTestStore struct {
	mu      sync.Mutex
	objects map[string][]byte
	presign *objectstore.S3Store
}

func newPresignCapableTestStore(t *testing.T) *presignCapableTestStore {
	t.Helper()
	s3Store, err := objectstore.NewS3Store(config.S3Config{
		Endpoint:         "https://s3.pastebox-storage.app",
		Bucket:           "pastebox",
		Region:           "auto",
		AccessKey:        "test-access-key",
		SecretKey:        "test-secret-key",
		UsePathStyle:     false,
		PresignDownloads: true,
	})
	if err != nil {
		t.Fatalf("new s3 store for presign: %v", err)
	}
	return &presignCapableTestStore{
		objects: map[string][]byte{},
		presign: s3Store,
	}
}

func (s *presignCapableTestStore) PutObject(_ context.Context, key string, content []byte, _ string) error {
	s.mu.Lock()
	s.objects[key] = append([]byte(nil), content...)
	s.mu.Unlock()
	return nil
}

func (s *presignCapableTestStore) PutObjectStream(_ context.Context, key string, content io.Reader, _ int64, _ string) error {
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.objects[key] = data
	s.mu.Unlock()
	return nil
}

func (s *presignCapableTestStore) OpenObject(_ context.Context, key string) (app.ObjectStream, error) {
	s.mu.Lock()
	data, ok := s.objects[key]
	s.mu.Unlock()
	if !ok {
		return app.ObjectStream{}, app.ErrObjectNotFound
	}
	return app.ObjectStream{Body: io.NopCloser(bytes.NewReader(data)), Size: int64(len(data)), ContentType: "application/octet-stream"}, nil
}

func (s *presignCapableTestStore) GetObject(_ context.Context, key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.objects[key]
	if !ok {
		return nil, app.ErrObjectNotFound
	}
	return append([]byte(nil), data...), nil
}

func (s *presignCapableTestStore) DeleteObject(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	return nil
}

func (s *presignCapableTestStore) PresignGetObject(ctx context.Context, key string, contentDisposition string, contentType string, ttl time.Duration) (string, error) {
	return s.presign.PresignGetObject(ctx, key, contentDisposition, contentType, ttl)
}

func TestDownloadAttachmentSupportsHTTPRangeResumeAndRejectsInvalidRange(t *testing.T) {
	cfg := rateLimitTestConfig()
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.DevAuthTokens = true
	service := app.New(cfg)
	handler := NewWithService(cfg, slog.New(slog.NewTextHandler(testWriter{t: t}, nil)), service)

	owner := newHTTPTestClient(t, handler)
	registerHTTPUser(t, owner, "range-owner@example.com", "Range Owner")

	createRes := owner.json(http.MethodPost, "/api/v1/pastes", `{"title":"Range Test","text":"body","expiresInSeconds":3600}`)
	assertStatus(t, createRes, http.StatusCreated)
	var created struct {
		ID string `json:"id"`
	}
	decodeResponse(t, createRes, &created)

	payload := []byte("0123456789abcdef")
	uploadRes := owner.multipart("/api/v1/pastes/"+created.ID+"/attachments", "file", "range.bin", payload)
	assertStatus(t, uploadRes, http.StatusCreated)
	var att app.AttachmentView
	decodeResponse(t, uploadRes, &att)
	if err := service.RunAttachmentScan(staticHTTPScanner{result: app.ScanResult{Status: "clean", Risk: "none"}}, att.ID); err != nil {
		t.Fatalf("process scan job: %v", err)
	}

	// Owner ranged request
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+att.ID+"/download", nil)
	req.Header.Set("Range", "bytes=0-5")
	res := owner.do(req)
	assertStatus(t, res, http.StatusPartialContent)
	if got := res.Body.String(); got != "012345" {
		t.Fatalf("expected ranged body 012345, got %q", got)
	}
	if got := res.Header().Get("Content-Range"); got != "bytes 0-5/16" {
		t.Fatalf("expected Content-Range bytes 0-5/16, got %q", got)
	}
	if got := res.Header().Get("Accept-Ranges"); got != "bytes" {
		t.Fatalf("expected Accept-Ranges=bytes, got %q", got)
	}
	if got := res.Header().Get("ETag"); got == "" {
		t.Fatal("expected ETag header on download response")
	}

	// Invalid range returns 416 with Content-Range: bytes */16
	badReq := httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+att.ID+"/download", nil)
	badReq.Header.Set("Range", "bytes=32-64")
	badRes := owner.do(badReq)
	assertStatus(t, badRes, http.StatusRequestedRangeNotSatisfiable)
	if got := badRes.Header().Get("Content-Range"); got != "bytes */16" {
		t.Fatalf("expected 416 Content-Range bytes */16, got %q", got)
	}

	// Shared download with MaxDownloads=1 allows resume chunks without burning a second download slot
	shareRes := owner.json(http.MethodPost, "/api/v1/pastes/"+created.ID+"/shares", `{"maxDownloads":1,"expiresInSeconds":3600}`)
	assertStatus(t, shareRes, http.StatusCreated)
	var share app.ShareView
	decodeResponse(t, shareRes, &share)

	viewer := newHTTPTestClient(t, handler)
	accessRes := viewer.json(http.MethodPost, "/api/v1/shares/"+share.Token+"/access", `{}`)
	assertStatus(t, accessRes, http.StatusOK)

	part1Req := httptest.NewRequest(http.MethodGet, "/api/v1/shares/"+share.Token+"/attachments/"+att.ID+"/download", nil)
	part1Req.Header.Set("Range", "bytes=0-4")
	part1Res := viewer.do(part1Req)
	assertStatus(t, part1Res, http.StatusPartialContent)
	if part1Res.Body.String() != "01234" {
		t.Fatalf("expected first shared range 01234, got %q", part1Res.Body.String())
	}

	part2Req := httptest.NewRequest(http.MethodGet, "/api/v1/shares/"+share.Token+"/attachments/"+att.ID+"/download", nil)
	part2Req.Header.Set("Range", "bytes=5-15")
	part2Res := viewer.do(part2Req)
	assertStatus(t, part2Res, http.StatusPartialContent)
	if part2Res.Body.String() != "56789abcdef" {
		t.Fatalf("expected resumed shared range 56789abcdef, got %q", part2Res.Body.String())
	}

	// Starting a brand-new download from byte 0 after MaxDownloads=1 was spent must fail with 410
	secondFullRes := viewer.do(httptest.NewRequest(http.MethodGet, "/api/v1/shares/"+share.Token+"/attachments/"+att.ID+"/download", nil))
	assertStatus(t, secondFullRes, http.StatusGone)
}

func TestDownloadAttachmentPresignsHTTPSOwnerAndLegacyShareWhileGuardingTransferClaims(t *testing.T) {
	cfg := rateLimitTestConfig()
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.DevAuthTokens = true
	cfg.S3.Endpoint = "https://s3.pastebox-storage.app"
	cfg.S3.Bucket = "pastebox"
	cfg.S3.Region = "auto"
	cfg.S3.AccessKey = "test-access-key"
	cfg.S3.SecretKey = "test-secret-key"
	cfg.S3.PresignDownloads = true

	store := newPresignCapableTestStore(t)
	service, err := app.NewWithStorage(context.Background(), cfg, app.Stores{Objects: store})
	if err != nil {
		t.Fatalf("new service with storage: %v", err)
	}
	handler := NewWithService(cfg, slog.New(slog.NewTextHandler(testWriter{t: t}, nil)), service)

	owner := newHTTPTestClient(t, handler)
	registerHTTPUser(t, owner, "presign-owner@example.com", "Presign Owner")

	// 1. Owner + legacy share download -> 307 Temporary Redirect to presigned URL
	createRes := owner.json(http.MethodPost, "/api/v1/pastes", `{"title":"Presign","text":"hello","expiresInSeconds":3600}`)
	assertStatus(t, createRes, http.StatusCreated)
	var paste struct {
		ID string `json:"id"`
	}
	decodeResponse(t, createRes, &paste)

	upRes := owner.multipart("/api/v1/pastes/"+paste.ID+"/attachments", "file", "report.pdf", []byte("pdf-bytes"))
	assertStatus(t, upRes, http.StatusCreated)
	var att app.AttachmentView
	decodeResponse(t, upRes, &att)
	if err := service.RunAttachmentScan(staticHTTPScanner{result: app.ScanResult{Status: "clean", Risk: "none"}}, att.ID); err != nil {
		t.Fatalf("scan attachment: %v", err)
	}

	ownerDl := owner.do(httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+att.ID+"/download", nil))
	assertStatus(t, ownerDl, http.StatusTemporaryRedirect)
	loc := ownerDl.Header().Get("Location")
	if !strings.HasPrefix(loc, "https://") || !strings.Contains(loc, "X-Amz-Signature=") || !strings.Contains(loc, "response-content-disposition=") {
		t.Fatalf("expected HTTPS SigV4 presigned redirect location, got %q", loc)
	}

	shareRes := owner.json(http.MethodPost, "/api/v1/pastes/"+paste.ID+"/shares", `{"expiresInSeconds":3600}`)
	assertStatus(t, shareRes, http.StatusCreated)
	var share app.ShareView
	decodeResponse(t, shareRes, &share)

	viewer := newHTTPTestClient(t, handler)
	assertStatus(t, viewer.json(http.MethodPost, "/api/v1/shares/"+share.Token+"/access", `{}`), http.StatusOK)
	shareDl := viewer.do(httptest.NewRequest(http.MethodGet, "/api/v1/shares/"+share.Token+"/attachments/"+att.ID+"/download", nil))
	assertStatus(t, shareDl, http.StatusTemporaryRedirect)

	// 2. Burn-after-reading transfer-claimed download -> stays proxied (200 OK) so stream guard remains enforced
	createdTransfer := createTransfer(t, owner, `{"title":"Burnable","burnAfterReading":true,"expiresInSeconds":3600,"items":[{"itemId":"i1","fileName":"secret.txt","contentType":"text/plain"}]}`)
	uploaded := uploadTransferItem(t, owner, createdTransfer.ID, "i1", "secret.txt", []byte("guarded-secret"))
	if err := service.RunAttachmentScan(staticHTTPScanner{result: app.ScanResult{Status: "clean", Risk: "none"}}, uploaded.Attachment.ID); err != nil {
		t.Fatalf("scan transfer item: %v", err)
	}
	published := publishTransfer(t, owner, createdTransfer.ID)

	recipient := newHTTPTestClient(t, handler)
	claimRes := recipient.json(http.MethodPost, "/api/v1/shares/"+published.Share.Token+"/claims", `{"operationId":"claim-op-1"}`)
	assertStatus(t, claimRes, http.StatusOK)

	guardedDl := recipient.do(httptest.NewRequest(http.MethodGet, "/api/v1/shares/"+published.Share.Token+"/attachments/"+uploaded.Attachment.ID+"/download", nil))
	assertStatus(t, guardedDl, http.StatusOK)
	if guardedDl.Body.String() != "guarded-secret" {
		t.Fatalf("expected transfer download to stream guarded body, got %q", guardedDl.Body.String())
	}
}

type countingSessionStore struct {
	mu       sync.Mutex
	sessions map[string]app.Session
	lookups  atomic.Int32
}

func (s *countingSessionStore) CreateSession(_ context.Context, session app.Session) error {
	s.mu.Lock()
	s.sessions[session.ID] = session
	s.mu.Unlock()
	return nil
}

func (s *countingSessionStore) SessionByID(_ context.Context, id string) (app.Session, error) {
	s.lookups.Add(1)
	s.mu.Lock()
	session, ok := s.sessions[id]
	s.mu.Unlock()
	if !ok {
		return app.Session{}, app.ErrStoreNotFound
	}
	return session, nil
}

func (s *countingSessionStore) RevokeSession(_ context.Context, id string, revokedAt time.Time) error {
	s.mu.Lock()
	if session, ok := s.sessions[id]; ok {
		session.RevokedAt = &revokedAt
		s.sessions[id] = session
	}
	s.mu.Unlock()
	return nil
}

func (s *countingSessionStore) RevokeUserSessions(_ context.Context, userID string, revokedAt time.Time) (int64, error) {
	s.mu.Lock()
	var count int64
	for id, session := range s.sessions {
		if session.UserID == userID && session.RevokedAt == nil {
			session.RevokedAt = &revokedAt
			s.sessions[id] = session
			count++
		}
	}
	s.mu.Unlock()
	return count, nil
}

func TestAuthenticatedRequestResolvesSessionOnce(t *testing.T) {
	cfg := rateLimitTestConfig()
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	cfg.DevAuthTokens = true

	sessions := &countingSessionStore{sessions: map[string]app.Session{}}
	service, err := app.NewWithStorage(context.Background(), cfg, app.Stores{
		Auth: app.AuthStores{Sessions: sessions},
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	handler := NewWithService(cfg, slog.New(slog.NewTextHandler(testWriter{t: t}, nil)), service)

	client := newHTTPTestClient(t, handler)
	registerHTTPUser(t, client, "single-session-lookup@example.com", "Session Tester")

	sessions.lookups.Store(0)
	res := client.json(http.MethodPost, "/api/v1/pastes", `{"title":"Memo","text":"once","expiresInSeconds":3600}`)
	assertStatus(t, res, http.StatusCreated)

	if got := sessions.lookups.Load(); got != 1 {
		t.Fatalf("expected rateLimit + requireUser to share 1 session lookup per request, got %d", got)
	}
}
