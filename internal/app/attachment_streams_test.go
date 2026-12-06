package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type trackingObjectRefCoordinator struct {
	*memoryContentStores
	inLock atomic.Int32
}

func (c *trackingObjectRefCoordinator) WithObjectRefLock(ctx context.Context, _ string, fn func(context.Context, AtomicObjectRefStore) error) error {
	c.inLock.Add(1)
	defer c.inLock.Add(-1)
	return fn(ctx, c.memoryContentStores)
}

type dedupCountingObjectStore struct {
	mu       sync.Mutex
	objects  map[string][]byte
	putCount atomic.Int32
	onPut    func()
}

func newDedupCountingObjectStore() *dedupCountingObjectStore {
	return &dedupCountingObjectStore{objects: map[string][]byte{}}
}

func (s *dedupCountingObjectStore) PutObject(ctx context.Context, key string, content []byte, contentType string) error {
	return s.PutObjectStream(ctx, key, bytes.NewReader(content), int64(len(content)), contentType)
}

func (s *dedupCountingObjectStore) PutObjectStream(_ context.Context, key string, content io.Reader, _ int64, _ string) error {
	s.putCount.Add(1)
	if s.onPut != nil {
		s.onPut()
	}
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.objects[key] = append([]byte(nil), data...)
	s.mu.Unlock()
	return nil
}

func (s *dedupCountingObjectStore) OpenObject(_ context.Context, key string) (ObjectStream, error) {
	s.mu.Lock()
	data, ok := s.objects[key]
	s.mu.Unlock()
	if !ok {
		return ObjectStream{}, ErrObjectNotFound
	}
	return ObjectStream{Body: io.NopCloser(bytes.NewReader(data)), Size: int64(len(data)), ContentType: "application/octet-stream"}, nil
}

func (s *dedupCountingObjectStore) GetObject(_ context.Context, key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.objects[key]
	if !ok {
		return nil, ErrObjectNotFound
	}
	return append([]byte(nil), data...), nil
}

func (s *dedupCountingObjectStore) DeleteObject(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.objects[key]; !ok {
		return ErrObjectNotFound
	}
	delete(s.objects, key)
	return nil
}

func (s *dedupCountingObjectStore) ObjectExists(_ context.Context, key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.objects[key]
	return ok, nil
}

func TestReserveAndStorePreparedObjectReleasesRefLockBeforeObjectUpload(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	baseContent := newMemoryContentStores()
	refCoordinator := &trackingObjectRefCoordinator{memoryContentStores: baseContent}
	objectStore := newDedupCountingObjectStore()
	var lockHeldDuringPut atomic.Int32
	objectStore.onPut = func() {
		lockHeldDuringPut.Store(refCoordinator.inLock.Load())
	}

	svc := newTestServiceWithStorage(t, &now, Stores{
		Content: ContentStores{
			Pastes:      baseContent,
			Attachments: baseContent,
			ObjectRefs:  refCoordinator,
			Shares:      baseContent,
		},
		Objects:      objectStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})

	owner := registerTestUser(t, svc, "decoupled-lock@example.com")
	paste := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "decoupled", Text: "hello", ExpiresInSeconds: 3600})
	if _, err := svc.AddAttachmentStream(owner.User.ID, paste.ID, "payload.bin", "application/octet-stream", strings.NewReader("lock-free-payload")); err != nil {
		t.Fatalf("upload attachment: %v", err)
	}
	if got := lockHeldDuringPut.Load(); got != 0 {
		t.Fatalf("expected object ref lock count during PutObjectStream to be 0, got %d", got)
	}
	if got := objectStore.putCount.Load(); got != 1 {
		t.Fatalf("expected 1 object store put, got %d", got)
	}
}

func TestReserveAndStorePreparedObjectSkipsDuplicateUploadWhenObjectExists(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	baseContent := newMemoryContentStores()
	refCoordinator := &trackingObjectRefCoordinator{memoryContentStores: baseContent}
	objectStore := newDedupCountingObjectStore()

	svc := newTestServiceWithStorage(t, &now, Stores{
		Content: ContentStores{
			Pastes:      baseContent,
			Attachments: baseContent,
			ObjectRefs:  refCoordinator,
			Shares:      baseContent,
		},
		Objects:      objectStore,
		DailyMetrics: newMemoryDailyMetricStore(),
	})

	owner := registerTestUser(t, svc, "dedup@example.com")
	pasteA := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "first", Text: "a", ExpiresInSeconds: 3600})
	pasteB := createTestPaste(t, svc, owner.User.ID, PasteInput{Title: "second", Text: "b", ExpiresInSeconds: 3600})

	attA, err := svc.AddAttachmentStream(owner.User.ID, pasteA.ID, "same.bin", "application/octet-stream", strings.NewReader("identical-content"))
	if err != nil {
		t.Fatalf("first upload: %v", err)
	}
	attB, err := svc.AddAttachmentStream(owner.User.ID, pasteB.ID, "copy.bin", "application/octet-stream", strings.NewReader("identical-content"))
	if err != nil {
		t.Fatalf("second upload: %v", err)
	}
	if got := objectStore.putCount.Load(); got != 1 {
		t.Fatalf("expected second identical upload to skip S3 put (putCount=1), got %d", got)
	}
	if attA.SHA256 != attB.SHA256 {
		t.Fatalf("expected matching sha256 digests, got %q vs %q", attA.SHA256, attB.SHA256)
	}

	if err := svc.DeletePaste(owner.User.ID, pasteA.ID); err != nil {
		t.Fatalf("delete first paste: %v", err)
	}
	_, content, err := svc.DownloadAttachmentWithContext(context.Background(), owner.User.ID, attB.ID)
	if err != nil {
		t.Fatalf("download second attachment after deleting first paste: %v", err)
	}
	if string(content) != "identical-content" {
		t.Fatalf("unexpected content %q", string(content))
	}
}

func TestPrepareAttachmentUploadEnforcesStagingCapacityAndReleasesOnClose(t *testing.T) {
	restore := setUploadStagingLimitsForTest(1, 16)
	defer restore()

	first, err := PrepareAttachmentUploadWithLimit("one.txt", "text/plain", strings.NewReader("0123456789"), 1024)
	if err != nil {
		t.Fatalf("first staged upload: %v", err)
	}

	_, err = PrepareAttachmentUploadWithLimit("two.txt", "text/plain", strings.NewReader("abc"), 1024)
	var appErr *Error
	if !errors.As(err, &appErr) || appErr.Status != http.StatusServiceUnavailable || appErr.Code != "upload_busy" || appErr.RetryAfterSeconds != 5 {
		t.Fatalf("expected 503 upload_busy with RetryAfterSeconds=5 on upload count limit, got %#v (%v)", appErr, err)
	}

	if err := first.Close(); err != nil {
		t.Fatalf("close first upload: %v", err)
	}

	_, err = PrepareAttachmentUploadWithLimit("oversized-stage.txt", "text/plain", strings.NewReader("0123456789abcdefX"), 1024)
	if !errors.As(err, &appErr) || appErr.Status != http.StatusServiceUnavailable || appErr.Code != "upload_busy" {
		t.Fatalf("expected 503 upload_busy on staged byte budget, got %#v (%v)", appErr, err)
	}

	afterRelease, err := PrepareAttachmentUploadWithLimit("fits.txt", "text/plain", strings.NewReader("0123456789abcdef"), 1024)
	if err != nil {
		t.Fatalf("expected capacity restored after failed staged upload, got %v", err)
	}
	_ = afterRelease.Close()
}
