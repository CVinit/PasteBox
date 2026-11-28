package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"pastebox/internal/config"
)

type generatedScanBody struct {
	remaining, read int64
	maxChunk        int
}

func (r *generatedScanBody) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		return 0, io.EOF
	}
	n := len(p)
	if int64(n) > r.remaining {
		n = int(r.remaining)
	}
	clear(p[:n])
	r.remaining -= int64(n)
	r.read += int64(n)
	if n > r.maxChunk {
		r.maxChunk = n
	}
	return n, nil
}

type largeScanStore struct {
	ObjectStore
	body *generatedScanBody
	size int64
}

func (s *largeScanStore) OpenObject(context.Context, string) (ObjectStream, error) {
	return ObjectStream{Body: io.NopCloser(s.body), Size: s.size, ContentType: "application/octet-stream"}, nil
}
func (s *largeScanStore) PutObjectStream(context.Context, string, io.Reader, int64, string) error {
	return errors.New("unexpected upload")
}
func (s *largeScanStore) GetObject(context.Context, string) ([]byte, error) {
	return nil, errors.New("scan attempted to buffer entire object")
}

type streamingTestScanner struct{ size int64 }

func (s *streamingTestScanner) Scan(context.Context, string, string, []byte) (ScanResult, error) {
	return ScanResult{}, errors.New("legacy scan path used")
}
func (s *streamingTestScanner) ScanStream(_ context.Context, _ string, _ string, body io.Reader, size int64) (ScanResult, error) {
	s.size = size
	n, err := io.CopyBuffer(io.Discard, body, make([]byte, 32<<10))
	if n != size {
		return ScanResult{}, errors.New("scan skipped bytes")
	}
	return ScanResult{Status: "clean"}, err
}

func TestTwoGiBAttachmentScanKeepsReadsBounded(t *testing.T) {
	now := time.Now()
	s := newTestService(t, &now)
	owner := registerTestUser(t, s, "stream@example.com")
	paste, err := s.CreatePaste(owner.User.ID, PasteInput{Title: "large scan"})
	if err != nil {
		t.Fatal(err)
	}
	const size = int64(2 << 30)
	body := &generatedScanBody{remaining: size}
	s.objectStore = &largeScanStore{body: body, size: size}
	s.attachmentsByID["large"] = &Attachment{ID: "large", UserID: owner.User.ID, PasteID: paste.ID, ObjectKey: "large", FileName: "large.bin", ContentType: "application/octet-stream", Status: "active", ScanStatus: "pending", Size: size}
	s.pastesByID[paste.ID].AttachmentIDs = []string{"large"}
	scanner := &streamingTestScanner{}
	if err := s.RunAttachmentScanWithContext(context.Background(), scanner, "large"); err != nil {
		t.Fatal(err)
	}
	if scanner.size != size || body.read != size || body.maxChunk > 64<<10 {
		t.Fatalf("scan was not bounded: size=%d read=%d chunk=%d", scanner.size, body.read, body.maxChunk)
	}
	if s.attachmentsByID["large"].ScanStatus != "clean" {
		t.Fatal("scan verdict not applied")
	}
}

type failingOpenObjectStore struct {
	ObjectStore
	fail bool
	data []byte
}

func (s *failingOpenObjectStore) OpenObject(_ context.Context, _ string) (ObjectStream, error) {
	if s.fail {
		return ObjectStream{}, errors.New("s3 endpoint unreachable")
	}
	return ObjectStream{Body: io.NopCloser(bytes.NewReader(s.data)), Size: int64(len(s.data)), ContentType: "text/plain"}, nil
}

func (s *failingOpenObjectStore) PutObjectStream(context.Context, string, io.Reader, int64, string) error {
	return nil
}

func (s *failingOpenObjectStore) GetObject(context.Context, string) ([]byte, error) {
	if s.fail {
		return nil, errors.New("s3 endpoint unreachable")
	}
	return s.data, nil
}

func TestAttachmentScanMarksScanFailedWhenObjectStreamFailsAndRecoversOnRetry(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	s := newTestService(t, &now)
	owner := registerTestUser(t, s, "scan-fail-stream@example.com")
	paste, err := s.CreatePaste(owner.User.ID, PasteInput{Title: "scan failure test"})
	if err != nil {
		t.Fatal(err)
	}
	store := &failingOpenObjectStore{fail: true, data: []byte("hello world")}
	s.objectStore = store
	s.attachmentsByID["att_fail"] = &Attachment{
		ID:          "att_fail",
		UserID:      owner.User.ID,
		PasteID:     paste.ID,
		ObjectKey:   "att_fail_key",
		FileName:    "report.txt",
		ContentType: "text/plain",
		Status:      "active",
		ScanStatus:  "pending",
		Size:        int64(len(store.data)),
	}
	s.pastesByID[paste.ID].AttachmentIDs = []string{"att_fail"}

	err = s.RunAttachmentScanWithContext(context.Background(), &streamingTestScanner{}, "att_fail")
	if err == nil {
		t.Fatal("expected object stream failure error")
	}
	if got := s.attachmentsByID["att_fail"].ScanStatus; got != "scan_failed" {
		t.Fatalf("expected attachment scan status scan_failed instead of pending, got %q", got)
	}
	if got := s.attachmentsByID["att_fail"].Risk; got != "object_storage_unavailable" {
		t.Fatalf("expected object_storage_unavailable risk, got %q", got)
	}
	if got := s.pastesByID[paste.ID].ScanStatus; got != "scan_failed" {
		t.Fatalf("expected paste scan status scan_failed, got %q", got)
	}
	if len(s.scanFailures) != 1 {
		t.Fatalf("expected scan failure queue entry, got %d", len(s.scanFailures))
	}

	store.fail = false
	if err := s.RunAttachmentScanWithContext(context.Background(), &streamingTestScanner{}, "att_fail"); err != nil {
		t.Fatalf("expected recovery scan to succeed, got %v", err)
	}
	if got := s.attachmentsByID["att_fail"].ScanStatus; got != "clean" {
		t.Fatalf("expected recovered attachment scan status clean, got %q", got)
	}
	if len(s.scanFailures) != 0 {
		t.Fatalf("expected scan failure entry cleared after recovery, got %d", len(s.scanFailures))
	}
}

type fakeWorkerHeartbeatStore struct {
	hb  WorkerHeartbeat
	err error
}

func (f *fakeWorkerHeartbeatStore) LastWorkerHeartbeat(context.Context) (WorkerHeartbeat, error) {
	if f.err != nil {
		return WorkerHeartbeat{}, f.err
	}
	return f.hb, nil
}

func TestAdminProviderTestScannerAndWorkerStatusAndScopedProductionSave(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	root := config.FromEnv()
	root.AppEnv = "production"
	root.PublicURL = "https://paste.example.org"
	root.SupportEmail = "support@paste.example.org"
	root.AbuseEmail = "abuse@paste.example.org"
	root.CORSAllowedOrigins = []string{"https://paste.example.org"}
	root.S3.Endpoint = "https://s3.paste.example.org"
	root.SMTP.FromEmail = "noreply@paste.example.org"

	hbStore := &fakeWorkerHeartbeatStore{err: ErrStoreNotFound}
	rtStore := &memoryRuntimeConfigStore{}
	svc, err := NewWithStorage(context.Background(), root, Stores{
		RuntimeConfigs:   rtStore,
		WorkerHeartbeats: hbStore,
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	svc.now = func() time.Time { return now }
	admin := seedAdminTestUser(t, svc, "prod-scanner-admin@paste.example.org")

	// Scoped save of scanner in production succeeds without requiring SMTP to be saved first.
	view, err := svc.AdminManagedConfig(admin.ID)
	if err != nil {
		t.Fatalf("managed config: %v", err)
	}
	view.Config.Scanner.Provider = "clamav"
	view.Config.Scanner.ClamAV.Addr = "clamav:3310"
	view.Config.Scanner.ClamAV.Timeout = 30
	if _, err := svc.AdminUpdateManagedConfig(admin.ID, ManagedConfigUpdate{
		Fields: []string{"scanner", "telegram"},
		Config: view.Config,
	}); err != nil {
		t.Fatalf("expected scoped production scanner save to succeed, got %v", err)
	}

	// Worker RefreshRuntimeConfig applies persisted snapshot even before SMTP is set,
	// and skips redundant hook invocations when nothing changed.
	hookCalls := 0
	if err := svc.SetRuntimeConfigChangeHook(func(RuntimeConfig, config.Config) error {
		hookCalls++
		return nil
	}); err != nil {
		t.Fatalf("set hook: %v", err)
	}
	if _, err := svc.RefreshRuntimeConfig(context.Background()); err != nil {
		t.Fatalf("refresh unchanged runtime config: %v", err)
	}
	if hookCalls != 1 {
		t.Fatalf("expected unchanged refresh not to re-run hook, got %d calls", hookCalls)
	}

	// Scanner provider test runs real health check and preserves other test statuses.
	var checkErr error
	svc.SetScannerHealthCheck(func(_ context.Context, cfg config.ScannerConfig) error {
		if cfg.ClamAV.Addr != "clamav:3310" {
			t.Fatalf("unexpected clamav addr %q", cfg.ClamAV.Addr)
		}
		return checkErr
	})
	tested, err := svc.AdminProviderTest(admin.ID, "scanner")
	if err != nil {
		t.Fatalf("scanner provider test: %v", err)
	}
	if tested.ProviderStatus.Scanner.LastTestStatus != "ok" {
		t.Fatalf("expected ok scanner status, got %#v", tested.ProviderStatus.Scanner)
	}
	checkErr = errors.New("connection refused")
	tested, err = svc.AdminProviderTest(admin.ID, "clamav")
	if err != nil {
		t.Fatalf("scanner unreachable test: %v", err)
	}
	if tested.ProviderStatus.Scanner.LastTestStatus != "clamav_unreachable" {
		t.Fatalf("expected clamav_unreachable status, got %#v", tested.ProviderStatus.Scanner)
	}

	// Runtime panel surfaces worker heartbeat status: missing -> ok -> stale.
	panel, err := svc.AdminRuntimePanel(admin.ID)
	if err != nil {
		t.Fatalf("runtime panel missing worker: %v", err)
	}
	if panel.Worker.Status != "missing" || panel.Worker.Online {
		t.Fatalf("expected missing worker status, got %#v", panel.Worker)
	}
	hbStore.err = nil
	hbStore.hb = WorkerHeartbeat{WorkerID: "worker-1", LastSeenAt: now.Add(-10 * time.Second), UpdatedAt: now.Add(-10 * time.Second)}
	panel, err = svc.AdminRuntimePanel(admin.ID)
	if err != nil {
		t.Fatalf("runtime panel online worker: %v", err)
	}
	if panel.Worker.Status != "ok" || !panel.Worker.Online || panel.Worker.WorkerID != "worker-1" {
		t.Fatalf("expected online worker status, got %#v", panel.Worker)
	}
	hbStore.hb = WorkerHeartbeat{WorkerID: "worker-1", LastSeenAt: now.Add(-10 * time.Minute), UpdatedAt: now.Add(-10 * time.Minute)}
	panel, err = svc.AdminRuntimePanel(admin.ID)
	if err != nil {
		t.Fatalf("runtime panel stale worker: %v", err)
	}
	if panel.Worker.Status != "stale" || panel.Worker.Online {
		t.Fatalf("expected stale worker status, got %#v", panel.Worker)
	}
}
