package objectstore

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"pastebox/internal/app"
	"pastebox/internal/config"
)

func TestNewS3StoreValidatesConfig(t *testing.T) {
	valid := config.S3Config{
		Endpoint:     "https://objects.example.com",
		Bucket:       "pastebox",
		Region:       "us-east-1",
		AccessKey:    "access",
		SecretKey:    "secret",
		UsePathStyle: true,
	}
	for _, tt := range []struct {
		name   string
		mutate func(*config.S3Config)
		want   string
	}{
		{name: "endpoint", mutate: func(cfg *config.S3Config) { cfg.Endpoint = "" }, want: "s3 endpoint is required"},
		{name: "bucket", mutate: func(cfg *config.S3Config) { cfg.Bucket = "" }, want: "s3 bucket is required"},
		{name: "region", mutate: func(cfg *config.S3Config) { cfg.Region = "" }, want: "s3 region is required"},
		{name: "credentials", mutate: func(cfg *config.S3Config) { cfg.AccessKey = "" }, want: "s3 access key and secret key are required"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid
			tt.mutate(&cfg)
			_, err := NewS3Store(cfg)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected %q error, got %v", tt.want, err)
			}
		})
	}
}

func TestS3StoreRoundTripHealthAndNotFoundMapping(t *testing.T) {
	fake := newFakeS3Server(t, "pastebox")
	store, err := NewS3Store(config.S3Config{
		Endpoint:     fake.URL,
		Bucket:       "pastebox",
		Region:       "us-east-1",
		AccessKey:    "access",
		SecretKey:    "secret",
		UsePathStyle: true,
	})
	if err != nil {
		t.Fatalf("new s3 store: %v", err)
	}

	ctx := context.Background()
	if err := store.Health(ctx); err != nil {
		t.Fatalf("health: %v", err)
	}
	if err := store.PutObjectStream(ctx, "objects/paste.txt", strings.NewReader("stored payload"), int64(len("stored payload")), "text/plain"); err != nil {
		t.Fatalf("put object: %v", err)
	}
	if got := fake.contentType("objects/paste.txt"); got != "text/plain" {
		t.Fatalf("expected content type to be forwarded, got %q", got)
	}
	object, err := store.OpenObject(ctx, "objects/paste.txt")
	if err != nil {
		t.Fatalf("open object: %v", err)
	}
	content, err := io.ReadAll(object.Body)
	_ = object.Body.Close()
	if err != nil {
		t.Fatalf("read object: %v", err)
	}
	if string(content) != "stored payload" {
		t.Fatalf("expected stored payload, got %q", string(content))
	}
	content, err = store.GetObject(ctx, "objects/paste.txt")
	if err != nil {
		t.Fatalf("legacy get object: %v", err)
	}
	if string(content) != "stored payload" {
		t.Fatalf("expected stored payload from legacy get, got %q", string(content))
	}
	if err := store.DeleteObject(ctx, "objects/paste.txt"); err != nil {
		t.Fatalf("delete object: %v", err)
	}
	if _, err := store.GetObject(ctx, "objects/paste.txt"); !errors.Is(err, app.ErrObjectNotFound) {
		t.Fatalf("expected missing object to map to ErrObjectNotFound, got %v", err)
	}
	if err := store.DeleteObject(ctx, "objects/missing.txt"); !errors.Is(err, app.ErrObjectNotFound) {
		t.Fatalf("expected missing delete to map to ErrObjectNotFound, got %v", err)
	}
}

func TestS3StoreExternalEndpoint(t *testing.T) {
	endpoint := os.Getenv("PASTEBOX_TEST_S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("set PASTEBOX_TEST_S3_ENDPOINT to run external S3-compatible endpoint test")
	}
	bucket := os.Getenv("PASTEBOX_TEST_S3_BUCKET")
	accessKey := os.Getenv("PASTEBOX_TEST_S3_ACCESS_KEY")
	secretKey := os.Getenv("PASTEBOX_TEST_S3_SECRET_KEY")
	if bucket == "" || accessKey == "" || secretKey == "" {
		t.Skip("set PASTEBOX_TEST_S3_BUCKET, PASTEBOX_TEST_S3_ACCESS_KEY, and PASTEBOX_TEST_S3_SECRET_KEY")
	}
	region := os.Getenv("PASTEBOX_TEST_S3_REGION")
	if region == "" {
		region = "us-east-1"
	}
	store, err := NewS3Store(config.S3Config{
		Endpoint:     endpoint,
		Bucket:       bucket,
		Region:       region,
		AccessKey:    accessKey,
		SecretKey:    secretKey,
		UsePathStyle: true,
	})
	if err != nil {
		t.Fatalf("new s3 store: %v", err)
	}

	ctx := context.Background()
	if err := store.Health(ctx); err != nil {
		t.Fatalf("health: %v", err)
	}
	key := "pastebox-external-test/" + strings.ReplaceAll(t.Name(), "/", "-") + "-" + time.Now().UTC().Format("20060102150405.000000000")
	payload := "streamed payload through external s3 endpoint"
	if err := store.PutObjectStream(ctx, key, strings.NewReader(payload), int64(len(payload)), "text/plain"); err != nil {
		t.Fatalf("put object stream: %v", err)
	}
	t.Cleanup(func() {
		_ = store.DeleteObject(context.Background(), key)
	})
	object, err := store.OpenObject(ctx, key)
	if err != nil {
		t.Fatalf("open object: %v", err)
	}
	content, err := io.ReadAll(object.Body)
	_ = object.Body.Close()
	if err != nil {
		t.Fatalf("read object: %v", err)
	}
	if string(content) != payload {
		t.Fatalf("expected %q, got %q", payload, string(content))
	}
	if err := store.DeleteObject(ctx, key); err != nil {
		t.Fatalf("delete object: %v", err)
	}
	if _, err := store.OpenObject(ctx, key); !errors.Is(err, app.ErrObjectNotFound) {
		t.Fatalf("expected missing object to map to ErrObjectNotFound, got %v", err)
	}
}

type fakeMultipartState struct {
	contentType string
	parts       map[int][]byte
}

type fakeS3Server struct {
	*httptest.Server
	bucket             string
	mu                 sync.Mutex
	objects            map[string][]byte
	contentTypes       map[string]string
	multipartUploads   map[string]*fakeMultipartState
	abortedUploads     []string
	completedUploads   []string
	failPartOnceNumber int
	failAlwaysPartNum  int
	nextUploadSeq      int
}

func newFakeS3Server(t *testing.T, bucket string) *fakeS3Server {
	t.Helper()
	fake := &fakeS3Server{
		bucket:           bucket,
		objects:          map[string][]byte{},
		contentTypes:     map[string]string{},
		multipartUploads: map[string]*fakeMultipartState{},
	}
	fake.Server = httptest.NewServer(http.HandlerFunc(fake.handle))
	t.Cleanup(fake.Close)
	return fake
}

func (s *fakeS3Server) contentType(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.contentTypes[key]
}

func (s *fakeS3Server) handle(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.EscapedPath(), "/")
	if path == s.bucket && r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	prefix := s.bucket + "/"
	if !strings.HasPrefix(path, prefix) {
		writeS3Error(w, http.StatusNotFound, "NoSuchBucket")
		return
	}
	key := strings.TrimPrefix(path, prefix)
	query := r.URL.Query()
	_, isUploadsInit := query["uploads"]
	uploadID := query.Get("uploadId")
	partNumberRaw := query.Get("partNumber")

	switch r.Method {
	case http.MethodPost:
		if isUploadsInit {
			s.mu.Lock()
			s.nextUploadSeq++
			id := fmt.Sprintf("mpu-%d", s.nextUploadSeq)
			s.multipartUploads[id] = &fakeMultipartState{
				contentType: r.Header.Get("Content-Type"),
				parts:       map[int][]byte{},
			}
			s.mu.Unlock()
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `<InitiateMultipartUploadResult><Bucket>`+s.bucket+`</Bucket><Key>`+key+`</Key><UploadId>`+id+`</UploadId></InitiateMultipartUploadResult>`)
			return
		}
		if uploadID != "" {
			var completeReq struct {
				Parts []struct {
					PartNumber int    `xml:"PartNumber"`
					ETag       string `xml:"ETag"`
				} `xml:"Part"`
			}
			bodyBytes, _ := io.ReadAll(r.Body)
			_ = xml.Unmarshal(bodyBytes, &completeReq)

			s.mu.Lock()
			state, ok := s.multipartUploads[uploadID]
			if !ok {
				s.mu.Unlock()
				writeS3Error(w, http.StatusNotFound, "NoSuchUpload")
				return
			}
			var combined []byte
			if len(completeReq.Parts) > 0 {
				for _, part := range completeReq.Parts {
					combined = append(combined, state.parts[part.PartNumber]...)
				}
			} else {
				nums := make([]int, 0, len(state.parts))
				for num := range state.parts {
					nums = append(nums, num)
				}
				sort.Ints(nums)
				for _, num := range nums {
					combined = append(combined, state.parts[num]...)
				}
			}
			s.objects[key] = combined
			s.contentTypes[key] = state.contentType
			delete(s.multipartUploads, uploadID)
			s.completedUploads = append(s.completedUploads, uploadID)
			s.mu.Unlock()

			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `<CompleteMultipartUploadResult><Bucket>`+s.bucket+`</Bucket><Key>`+key+`</Key><ETag>"mpu-etag"</ETag></CompleteMultipartUploadResult>`)
			return
		}
		writeS3Error(w, http.StatusBadRequest, "InvalidRequest")
	case http.MethodPut:
		content, err := io.ReadAll(r.Body)
		if err != nil {
			writeS3Error(w, http.StatusInternalServerError, "InternalError")
			return
		}
		if uploadID != "" && partNumberRaw != "" {
			partNumber, convErr := strconv.Atoi(partNumberRaw)
			if convErr != nil || partNumber <= 0 {
				writeS3Error(w, http.StatusBadRequest, "InvalidArgument")
				return
			}
			s.mu.Lock()
			if s.failAlwaysPartNum == partNumber {
				s.mu.Unlock()
				writeS3Error(w, http.StatusInternalServerError, "InternalError")
				return
			}
			if s.failPartOnceNumber == partNumber {
				s.failPartOnceNumber = 0
				s.mu.Unlock()
				writeS3Error(w, http.StatusInternalServerError, "InternalError")
				return
			}
			state, ok := s.multipartUploads[uploadID]
			if !ok {
				s.mu.Unlock()
				writeS3Error(w, http.StatusNotFound, "NoSuchUpload")
				return
			}
			state.parts[partNumber] = append([]byte(nil), content...)
			s.mu.Unlock()
			w.Header().Set("ETag", fmt.Sprintf(`"part-%d"`, partNumber))
			w.WriteHeader(http.StatusOK)
			return
		}
		s.mu.Lock()
		s.objects[key] = append([]byte(nil), content...)
		s.contentTypes[key] = r.Header.Get("Content-Type")
		s.mu.Unlock()
		w.Header().Set("ETag", `"single-etag"`)
		w.WriteHeader(http.StatusOK)
	case http.MethodHead:
		s.mu.Lock()
		content, ok := s.objects[key]
		contentType := s.contentTypes[key]
		s.mu.Unlock()
		if !ok {
			writeS3Error(w, http.StatusNotFound, "NoSuchKey")
			return
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(content)))
		w.Header().Set("ETag", `"head-etag"`)
		w.WriteHeader(http.StatusOK)
	case http.MethodGet:
		s.mu.Lock()
		content, ok := s.objects[key]
		contentType := s.contentTypes[key]
		s.mu.Unlock()
		if !ok {
			writeS3Error(w, http.StatusNotFound, "NoSuchKey")
			return
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.Header().Set("ETag", `"obj-etag"`)
		if rangeHdr := strings.TrimPrefix(r.Header.Get("Range"), "bytes="); rangeHdr != "" && rangeHdr != r.Header.Get("Range") {
			parts := strings.SplitN(rangeHdr, "-", 2)
			start, _ := strconv.Atoi(parts[0])
			end := len(content) - 1
			if len(parts) == 2 && parts[1] != "" {
				if parsedEnd, err := strconv.Atoi(parts[1]); err == nil && parsedEnd < end {
					end = parsedEnd
				}
			}
			if start < 0 || start >= len(content) || end < start {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", len(content)))
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			slice := content[start : end+1]
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(content)))
			w.Header().Set("Content-Length", strconv.Itoa(len(slice)))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(slice)
			return
		}
		_, _ = w.Write(content)
	case http.MethodDelete:
		if uploadID != "" {
			s.mu.Lock()
			delete(s.multipartUploads, uploadID)
			s.abortedUploads = append(s.abortedUploads, uploadID)
			s.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
			return
		}
		s.mu.Lock()
		_, ok := s.objects[key]
		delete(s.objects, key)
		delete(s.contentTypes, key)
		s.mu.Unlock()
		if !ok {
			writeS3Error(w, http.StatusNotFound, "NoSuchKey")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeS3Error(w, http.StatusMethodNotAllowed, "MethodNotAllowed")
	}
}

func writeS3Error(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, `<Error><Code>`+code+`</Code><Message>`+code+`</Message></Error>`)
}

func TestDynamicStorageReloadPreservesObjectsAndCanDisable(t *testing.T) {
	store := NewDynamicS3Store()
	ctx := context.Background()
	assertDisabled := func() {
		t.Helper()
		if err := store.Health(ctx); !errors.Is(err, ErrNotConfigured) {
			t.Fatalf("health while disabled: %v", err)
		}
		if _, err := store.GetObject(ctx, "file"); !errors.Is(err, ErrNotConfigured) {
			t.Fatal(err)
		}
		if _, err := store.OpenObject(ctx, "file"); !errors.Is(err, ErrNotConfigured) {
			t.Fatal(err)
		}
		if err := store.PutObject(ctx, "file", nil, "text/plain"); !errors.Is(err, ErrNotConfigured) {
			t.Fatal(err)
		}
		if err := store.PutObjectStream(ctx, "file", strings.NewReader(""), 0, "text/plain"); !errors.Is(err, ErrNotConfigured) {
			t.Fatal(err)
		}
		if err := store.DeleteObject(ctx, "file"); !errors.Is(err, ErrNotConfigured) {
			t.Fatal(err)
		}
	}
	assertDisabled()
	fake := newFakeS3Server(t, "pastebox")
	cfg := config.S3Config{Endpoint: fake.URL, Bucket: "pastebox", Region: "us-east-1", AccessKey: "access", SecretKey: "secret", UsePathStyle: true}
	if err := store.Update(cfg); err != nil {
		t.Fatal(err)
	}
	if err := store.PutObject(ctx, "file", []byte("before"), "text/plain"); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(cfg); err != nil {
		t.Fatal(err)
	}
	if got, err := store.GetObject(ctx, "file"); err != nil || string(got) != "before" {
		t.Fatalf("reload lost working store: %q %v", got, err)
	}
	if err := store.PutObjectStream(ctx, "file", strings.NewReader("after"), 5, "text/plain"); err != nil {
		t.Fatal(err)
	}
	object, err := store.OpenObject(ctx, "file")
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(object.Body)
	object.Body.Close()
	if err != nil || string(data) != "after" {
		t.Fatalf("stream: %q %v", data, err)
	}
	if err := store.Health(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteObject(ctx, "file"); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(config.S3Config{}); err != nil {
		t.Fatal(err)
	}
	assertDisabled()
}

func TestS3StoreMultipartUploadRetriesPartAndAbortsOnFailure(t *testing.T) {
	fake := newFakeS3Server(t, "pastebox")
	store, err := NewS3Store(config.S3Config{
		Endpoint:     fake.URL,
		Bucket:       "pastebox",
		Region:       "us-east-1",
		AccessKey:    "access",
		SecretKey:    "secret",
		UsePathStyle: true,
	})
	if err != nil {
		t.Fatalf("new s3 store: %v", err)
	}
	store.SetMultipartPartSize(16)

	ctx := context.Background()
	fake.mu.Lock()
	fake.failPartOnceNumber = 2
	fake.mu.Unlock()

	payload := "0123456789abcdefABCDEF0123456789tail"
	if err := store.PutObjectStream(ctx, "large/archive.bin", strings.NewReader(payload), int64(len(payload)), "application/octet-stream"); err != nil {
		t.Fatalf("multipart put with transient retry: %v", err)
	}

	fake.mu.Lock()
	completedCount := len(fake.completedUploads)
	fake.mu.Unlock()
	if completedCount != 1 {
		t.Fatalf("expected 1 completed multipart upload, got %d", completedCount)
	}
	got, err := store.GetObject(ctx, "large/archive.bin")
	if err != nil || string(got) != payload {
		t.Fatalf("expected reassembled multipart payload, got %q (%v)", string(got), err)
	}

	fake.mu.Lock()
	fake.failAlwaysPartNum = 2
	fake.mu.Unlock()
	if err := store.PutObjectStream(ctx, "large/failing.bin", strings.NewReader(payload), int64(len(payload)), "application/octet-stream"); err == nil {
		t.Fatal("expected multipart upload failure when part fails all attempts")
	}
	fake.mu.Lock()
	abortedCount := len(fake.abortedUploads)
	activeCount := len(fake.multipartUploads)
	fake.mu.Unlock()
	if abortedCount != 1 || activeCount != 0 {
		t.Fatalf("expected failed multipart upload to abort cleanly, aborted=%d active=%d", abortedCount, activeCount)
	}
}

func TestS3StoreObjectExistsOpenObjectRangeAndPresignGetObject(t *testing.T) {
	fake := newFakeS3Server(t, "pastebox")
	store, err := NewS3Store(config.S3Config{
		Endpoint:     fake.URL,
		Bucket:       "pastebox",
		Region:       "us-east-1",
		AccessKey:    "access",
		SecretKey:    "secret",
		UsePathStyle: true,
	})
	if err != nil {
		t.Fatalf("new s3 store: %v", err)
	}
	ctx := context.Background()

	exists, err := store.ObjectExists(ctx, "objects/range.txt")
	if err != nil || exists {
		t.Fatalf("expected missing object ObjectExists=false, got %v (%v)", exists, err)
	}
	if err := store.PutObject(ctx, "objects/range.txt", []byte("0123456789abcdef"), "text/plain"); err != nil {
		t.Fatalf("put object: %v", err)
	}
	exists, err = store.ObjectExists(ctx, "objects/range.txt")
	if err != nil || !exists {
		t.Fatalf("expected existing object ObjectExists=true, got %v (%v)", exists, err)
	}

	ranged, err := store.OpenObjectRange(ctx, "objects/range.txt", "bytes=4-9")
	if err != nil {
		t.Fatalf("open object range: %v", err)
	}
	slice, err := io.ReadAll(ranged.Body)
	_ = ranged.Body.Close()
	if err != nil {
		t.Fatalf("read ranged body: %v", err)
	}
	if string(slice) != "456789" || !ranged.Partial || ranged.ContentRange != "bytes 4-9/16" || ranged.TotalSize != 16 {
		t.Fatalf("unexpected ranged stream: slice=%q partial=%v contentRange=%q total=%d", string(slice), ranged.Partial, ranged.ContentRange, ranged.TotalSize)
	}

	presignedURL, err := store.PresignGetObject(ctx, "objects/range.txt", `attachment; filename="range.txt"`, "text/plain", 5*time.Minute)
	if err != nil {
		t.Fatalf("presign get object: %v", err)
	}
	if !strings.Contains(presignedURL, "X-Amz-Signature=") || !strings.Contains(presignedURL, "response-content-disposition=") {
		t.Fatalf("expected SigV4 presigned URL with disposition, got %q", presignedURL)
	}
}
