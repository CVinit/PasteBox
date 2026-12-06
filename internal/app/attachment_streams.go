package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"pastebox/internal/plans"
)

const (
	maxAttachmentUploadBytes int64 = 5 << 30
	defaultMaxStagingUploads       = 32
	defaultMaxStagingBytes   int64 = 8 << 30
)

type uploadStagingLimiter struct {
	mu         sync.Mutex
	maxUploads int
	maxBytes   int64
	uploads    int
	bytes      int64
}

var defaultUploadStaging = &uploadStagingLimiter{
	maxUploads: defaultMaxStagingUploads,
	maxBytes:   defaultMaxStagingBytes,
}

func (l *uploadStagingLimiter) acquireUpload() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.maxUploads > 0 && l.uploads >= l.maxUploads {
		return false
	}
	l.uploads++
	return true
}

func (l *uploadStagingLimiter) reserveBytes(n int64) bool {
	if n <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.maxBytes > 0 && l.bytes+n > l.maxBytes {
		return false
	}
	l.bytes += n
	return true
}

func (l *uploadStagingLimiter) release(bytes int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.uploads > 0 {
		l.uploads--
	}
	l.bytes -= bytes
	if l.bytes < 0 {
		l.bytes = 0
	}
}

func setUploadStagingLimitsForTest(maxUploads int, maxBytes int64) func() {
	defaultUploadStaging.mu.Lock()
	prevUploads := defaultUploadStaging.maxUploads
	prevBytes := defaultUploadStaging.maxBytes
	defaultUploadStaging.maxUploads = maxUploads
	defaultUploadStaging.maxBytes = maxBytes
	defaultUploadStaging.mu.Unlock()
	return func() {
		defaultUploadStaging.mu.Lock()
		defaultUploadStaging.maxUploads = prevUploads
		defaultUploadStaging.maxBytes = prevBytes
		defaultUploadStaging.mu.Unlock()
	}
}

func uploadBusyError() *Error {
	return &Error{
		Status:            http.StatusServiceUnavailable,
		Code:              "upload_busy",
		Message:           "upload staging capacity reached",
		RetryAfterSeconds: 5,
	}
}

type PreparedAttachmentUpload struct {
	FileName    string
	ContentType string
	Size        int64
	SHA256      string
	ImageWidth  int
	ImageHeight int

	file            *os.File
	path            string
	staging         *uploadStagingLimiter
	stagedBytes     int64
	stagingReleased bool
}

type AttachmentUploadPreflight struct {
	MaxBytes int64

	guestToken string
	pasteID    string
}

type AttachmentDownload struct {
	Attachment   AttachmentView
	Body         io.ReadCloser
	Size         int64
	TotalSize    int64
	ContentRange string
	ETag         string
	Partial      bool
	RedirectURL  string
}

type RangeNotSatisfiableError struct {
	TotalSize int64
}

func (e *RangeNotSatisfiableError) Error() string {
	return "range_not_satisfiable: requested byte range is not satisfiable"
}

func rangeNotSatisfiable(totalSize int64) error {
	if totalSize < 0 {
		totalSize = 0
	}
	return errors.Join(
		E(http.StatusRequestedRangeNotSatisfiable, "range_not_satisfiable", "requested byte range is not satisfiable"),
		&RangeNotSatisfiableError{TotalSize: totalSize},
	)
}

type byteRangeSpec struct {
	valid     bool
	start     int64
	end       int64
	length    int64
	totalSize int64
}

func (r byteRangeSpec) headerValue() string {
	if !r.valid {
		return ""
	}
	return fmt.Sprintf("bytes=%d-%d", r.start, r.end)
}

func (r byteRangeSpec) contentRangeValue() string {
	if !r.valid {
		return ""
	}
	return fmt.Sprintf("bytes %d-%d/%d", r.start, r.end, r.totalSize)
}

func parseByteRange(rangeHeader string, totalSize int64) (byteRangeSpec, error) {
	trimmed := strings.TrimSpace(rangeHeader)
	if trimmed == "" || !strings.HasPrefix(trimmed, "bytes=") {
		return byteRangeSpec{}, nil
	}
	rawSpec := strings.TrimSpace(strings.TrimPrefix(trimmed, "bytes="))
	if rawSpec == "" {
		return byteRangeSpec{}, rangeNotSatisfiable(totalSize)
	}
	if strings.Contains(rawSpec, ",") {
		return byteRangeSpec{}, nil
	}
	parts := strings.SplitN(rawSpec, "-", 2)
	if len(parts) != 2 {
		return byteRangeSpec{}, rangeNotSatisfiable(totalSize)
	}
	startStr := strings.TrimSpace(parts[0])
	endStr := strings.TrimSpace(parts[1])
	if startStr == "" && endStr == "" {
		return byteRangeSpec{}, rangeNotSatisfiable(totalSize)
	}
	if totalSize <= 0 {
		return byteRangeSpec{}, rangeNotSatisfiable(0)
	}
	if startStr == "" {
		suffix, err := strconv.ParseInt(endStr, 10, 64)
		if err != nil || suffix <= 0 {
			return byteRangeSpec{}, rangeNotSatisfiable(totalSize)
		}
		start := totalSize - suffix
		if start < 0 {
			start = 0
		}
		end := totalSize - 1
		return byteRangeSpec{valid: true, start: start, end: end, length: end - start + 1, totalSize: totalSize}, nil
	}
	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil || start < 0 || start >= totalSize {
		return byteRangeSpec{}, rangeNotSatisfiable(totalSize)
	}
	end := totalSize - 1
	if endStr != "" {
		parsedEnd, err := strconv.ParseInt(endStr, 10, 64)
		if err != nil || parsedEnd < start {
			return byteRangeSpec{}, rangeNotSatisfiable(totalSize)
		}
		if parsedEnd < end {
			end = parsedEnd
		}
	}
	return byteRangeSpec{valid: true, start: start, end: end, length: end - start + 1, totalSize: totalSize}, nil
}

type preparedObjectStorage struct {
	objectKey   string
	inMemory    bool
	content     []byte
	refReserved bool
}

func PrepareAttachmentUpload(fileName string, contentType string, body io.Reader) (*PreparedAttachmentUpload, error) {
	return PrepareAttachmentUploadWithLimit(fileName, contentType, body, maxAttachmentUploadBytes)
}

func PrepareAttachmentUploadWithLimit(fileName string, contentType string, body io.Reader, maxBytes int64) (*PreparedAttachmentUpload, error) {
	if body == nil {
		return nil, E(http.StatusBadRequest, "missing_file", "file is required")
	}
	if maxBytes < 0 {
		maxBytes = 0
	}
	if maxBytes > maxAttachmentUploadBytes {
		maxBytes = maxAttachmentUploadBytes
	}
	if !defaultUploadStaging.acquireUpload() {
		return nil, uploadBusyError()
	}
	tmp, err := os.CreateTemp("", "pastebox-upload-*")
	if err != nil {
		defaultUploadStaging.release(0)
		return nil, fmt.Errorf("create upload temp file: %w", err)
	}
	upload := &PreparedAttachmentUpload{
		FileName: strings.TrimSpace(fileName),
		file:     tmp,
		path:     tmp.Name(),
		staging:  defaultUploadStaging,
	}
	if upload.FileName == "" {
		upload.FileName = "attachment"
	}
	defer func() {
		if err != nil {
			_ = upload.Close()
		}
	}()

	hash := sha256.New()
	prefix := &prefixBuffer{limit: 512}
	size, err := copyAttachmentUpload(tmp, body, hash, prefix, maxBytes, upload)
	if err != nil {
		return nil, err
	}
	upload.Size = size
	upload.SHA256 = hex.EncodeToString(hash.Sum(nil))
	upload.ContentType = normalizeAttachmentContentType(upload.FileName, contentType, prefix.Bytes())
	upload.ImageWidth, upload.ImageHeight = imageDimensionsFromFile(upload.ContentType, tmp)
	if _, err = tmp.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewind upload temp file: %w", err)
	}
	return upload, nil
}

func (s *Service) PreflightAttachmentUploadWithContext(ctx context.Context, userID string, pasteID string) (AttachmentUploadPreflight, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	paste, err := s.ownerPasteLocked(ctx, userID, pasteID)
	if err != nil {
		return AttachmentUploadPreflight{}, err
	}
	user := s.usersByID[userID]
	plan, _ := s.planForUserLocked(user)
	limit, err := s.attachmentUploadLimitLocked(ctx, user, paste, plan)
	if err != nil {
		return AttachmentUploadPreflight{}, err
	}
	return AttachmentUploadPreflight{MaxBytes: limit.maxBytes, pasteID: pasteID}, nil
}

func (s *Service) PreflightGuestAttachmentUpload(ctx context.Context, token string, pasteID string, turnstileToken string, remoteIP string) (AttachmentUploadPreflight, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg := s.runtimeConfig.GuestUploads
	if !cfg.Enabled {
		return AttachmentUploadPreflight{}, E(http.StatusForbidden, "guest_uploads_disabled", "guest uploads are disabled")
	}
	if cfg.RequireTurnstile {
		if err := s.verifyTurnstileLocked(ctx, turnstileToken, remoteIP); err != nil {
			return AttachmentUploadPreflight{}, err
		}
	}
	token = strings.TrimSpace(token)
	user, err := s.guestUserForTokenLocked(ctx, token)
	if err != nil {
		return AttachmentUploadPreflight{}, err
	}
	paste, err := s.pasteByIDLocked(ctx, pasteID)
	if err != nil || paste.UserID != user.ID {
		return AttachmentUploadPreflight{}, E(http.StatusNotFound, "paste_not_found", "paste not found")
	}
	limit, err := s.attachmentUploadLimitLocked(ctx, user, paste, guestPlan(cfg))
	if err != nil {
		return AttachmentUploadPreflight{}, err
	}
	return AttachmentUploadPreflight{MaxBytes: limit.maxBytes, guestToken: token, pasteID: pasteID}, nil
}

func (u *PreparedAttachmentUpload) Close() error {
	if u == nil {
		return nil
	}
	if u.staging != nil && !u.stagingReleased {
		u.stagingReleased = true
		u.staging.release(u.stagedBytes)
		u.stagedBytes = 0
	}
	var closeErr error
	if u.file != nil {
		closeErr = u.file.Close()
		u.file = nil
	}
	if u.path != "" {
		removeErr := os.Remove(u.path)
		u.path = ""
		if removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return errors.Join(closeErr, removeErr)
		}
	}
	return closeErr
}

func (u *PreparedAttachmentUpload) reader() (io.Reader, error) {
	if u == nil || u.file == nil {
		return nil, errors.New("prepared attachment upload is closed")
	}
	if _, err := u.file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewind upload temp file: %w", err)
	}
	return u.file, nil
}

func (s *Service) AddAttachmentStreamWithContext(ctx context.Context, userID string, pasteID string, fileName string, contentType string, body io.Reader) (AttachmentView, error) {
	preflight, err := s.PreflightAttachmentUploadWithContext(ctx, userID, pasteID)
	if err != nil {
		return AttachmentView{}, err
	}
	upload, err := PrepareAttachmentUploadWithLimit(fileName, contentType, body, preflight.MaxBytes)
	if err != nil {
		return AttachmentView{}, err
	}
	defer upload.Close()
	return s.AddPreparedAttachmentWithContext(ctx, userID, pasteID, upload)
}

func (s *Service) AddPreparedAttachment(userID string, pasteID string, upload *PreparedAttachmentUpload) (AttachmentView, error) {
	return s.AddPreparedAttachmentWithContext(context.Background(), userID, pasteID, upload)
}

func (s *Service) AddPreparedAttachmentWithContext(ctx context.Context, userID string, pasteID string, upload *PreparedAttachmentUpload) (AttachmentView, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	objectKey, err := s.preflightPreparedAttachment(ctx, userID, pasteID, upload)
	if err != nil {
		return AttachmentView{}, err
	}
	releaseObjectKey := s.lockObjectKey(objectKey)
	defer releaseObjectKey()
	stored, err := s.reserveAndStorePreparedObject(ctx, objectKey, upload)
	if err != nil {
		return AttachmentView{}, err
	}
	view, err := s.finalizePreparedAttachment(ctx, userID, pasteID, upload, stored)
	if err != nil && stored.refReserved {
		if cleanupErr := s.releaseReservedObjectRef(ctx, stored); cleanupErr != nil {
			err = errors.Join(err, cleanupErr)
		}
	}
	return view, err
}

func (s *Service) AddGuestAttachmentStreamWithContext(ctx context.Context, token string, pasteID string, fileName string, contentType string, body io.Reader, turnstileToken string, remoteIP string) (AttachmentView, error) {
	preflight, err := s.PreflightGuestAttachmentUpload(ctx, token, pasteID, turnstileToken, remoteIP)
	if err != nil {
		return AttachmentView{}, err
	}
	upload, err := PrepareAttachmentUploadWithLimit(fileName, contentType, body, preflight.MaxBytes)
	if err != nil {
		return AttachmentView{}, err
	}
	defer upload.Close()
	return s.AddPreflightedGuestAttachmentWithContext(ctx, preflight, upload)
}

func (s *Service) AddPreparedGuestAttachment(token string, pasteID string, upload *PreparedAttachmentUpload, turnstileToken string, remoteIP string) (AttachmentView, error) {
	return s.AddPreparedGuestAttachmentWithContext(context.Background(), token, pasteID, upload, turnstileToken, remoteIP)
}

func (s *Service) AddPreparedGuestAttachmentWithContext(ctx context.Context, token string, pasteID string, upload *PreparedAttachmentUpload, turnstileToken string, remoteIP string) (AttachmentView, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	objectKey, err := s.preflightPreparedGuestAttachment(ctx, token, pasteID, upload, turnstileToken, remoteIP, true)
	if err != nil {
		return AttachmentView{}, err
	}
	releaseObjectKey := s.lockObjectKey(objectKey)
	defer releaseObjectKey()
	stored, err := s.reserveAndStorePreparedObject(ctx, objectKey, upload)
	if err != nil {
		return AttachmentView{}, err
	}
	view, err := s.finalizePreparedGuestAttachment(ctx, token, pasteID, upload, stored)
	if err != nil && stored.refReserved {
		if cleanupErr := s.releaseReservedObjectRef(ctx, stored); cleanupErr != nil {
			err = errors.Join(err, cleanupErr)
		}
	}
	return view, err
}

func (s *Service) AddPreflightedGuestAttachmentWithContext(ctx context.Context, preflight AttachmentUploadPreflight, upload *PreparedAttachmentUpload) (AttachmentView, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if preflight.guestToken == "" || preflight.pasteID == "" {
		return AttachmentView{}, E(http.StatusBadRequest, "invalid_upload_preflight", "guest attachment upload preflight is invalid")
	}
	objectKey, err := s.preflightPreparedGuestAttachment(ctx, preflight.guestToken, preflight.pasteID, upload, "", "", false)
	if err != nil {
		return AttachmentView{}, err
	}
	releaseObjectKey := s.lockObjectKey(objectKey)
	defer releaseObjectKey()
	stored, err := s.reserveAndStorePreparedObject(ctx, objectKey, upload)
	if err != nil {
		return AttachmentView{}, err
	}
	view, err := s.finalizePreparedGuestAttachment(ctx, preflight.guestToken, preflight.pasteID, upload, stored)
	if err != nil && stored.refReserved {
		if cleanupErr := s.releaseReservedObjectRef(ctx, stored); cleanupErr != nil {
			err = errors.Join(err, cleanupErr)
		}
	}
	return view, err
}

func (s *Service) lockObjectKey(objectKey string) func() {
	s.objectLocksMu.Lock()
	lock := s.objectLocks[objectKey]
	if lock == nil {
		lock = &objectKeyLock{}
		s.objectLocks[objectKey] = lock
	}
	lock.refs++
	s.objectLocksMu.Unlock()

	lock.mu.Lock()
	return func() {
		lock.mu.Unlock()
		s.objectLocksMu.Lock()
		lock.refs--
		if lock.refs == 0 {
			delete(s.objectLocks, objectKey)
		}
		s.objectLocksMu.Unlock()
	}
}

func (s *Service) preflightPreparedAttachment(ctx context.Context, userID string, pasteID string, upload *PreparedAttachmentUpload) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	paste, err := s.ownerPasteLocked(ctx, userID, pasteID)
	if err != nil {
		return "", err
	}
	user := s.usersByID[userID]
	plan, _ := s.planForUserLocked(user)
	if err := s.validatePreparedAttachmentLocked(ctx, user, paste, plan, upload); err != nil {
		return "", err
	}
	return preparedAttachmentObjectKey(user.ID, upload), nil
}

func (s *Service) preflightPreparedGuestAttachment(ctx context.Context, token string, pasteID string, upload *PreparedAttachmentUpload, turnstileToken string, remoteIP string, verifyTurnstile bool) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg := s.runtimeConfig.GuestUploads
	if !cfg.Enabled {
		return "", E(http.StatusForbidden, "guest_uploads_disabled", "guest uploads are disabled")
	}
	if verifyTurnstile && cfg.RequireTurnstile {
		if err := s.verifyTurnstileLocked(ctx, turnstileToken, remoteIP); err != nil {
			return "", err
		}
	}
	user, err := s.guestUserForTokenLocked(ctx, strings.TrimSpace(token))
	if err != nil {
		return "", err
	}
	paste, err := s.pasteByIDLocked(ctx, pasteID)
	if err != nil || paste.UserID != user.ID {
		return "", E(http.StatusNotFound, "paste_not_found", "paste not found")
	}
	plan := guestPlan(cfg)
	if err := s.validatePreparedAttachmentLocked(ctx, user, paste, plan, upload); err != nil {
		return "", err
	}
	return preparedAttachmentObjectKey(user.ID, upload), nil
}

// uploadLimit is the smallest size limit that applies to one upload, together
// with the error to report when the upload exceeds it.
type uploadLimit struct {
	maxBytes int64
	exceeded *Error
}

// attachmentUploadLimitLocked resolves how many bytes one upload may still use.
// A multi-file send makes several limits bind at once, so the limit carries the
// error for whichever one applied: a send that runs out of total size must not
// be reported as a single oversized file. Each error reuses the code, status
// and message of the single-upload path that enforces the same limit.
func (s *Service) attachmentUploadLimitLocked(ctx context.Context, user *User, paste *Paste, plan plans.Plan) (uploadLimit, error) {
	if err := s.validatePreparedAttachmentLocked(ctx, user, paste, plan, &PreparedAttachmentUpload{}); err != nil {
		return uploadLimit{}, err
	}
	quota, err := s.quotaLocked(ctx, user.ID, plan)
	if err != nil {
		return uploadLimit{}, err
	}
	limit := uploadLimit{
		maxBytes: maxAttachmentUploadBytes,
		exceeded: E(http.StatusRequestEntityTooLarge, "file_too_large", "file exceeds maximum upload limit"),
	}
	for _, candidate := range []uploadLimit{
		{maxBytes: plan.SingleFileBytes, exceeded: E(http.StatusRequestEntityTooLarge, "file_too_large", "file exceeds plan limit")},
		{maxBytes: plan.SinglePasteBytes - s.pasteSizeLocked(paste), exceeded: E(http.StatusRequestEntityTooLarge, "paste_too_large", "paste exceeds plan total size")},
		{maxBytes: plan.ActiveStorageBytes - quota.ActiveStorageBytes, exceeded: E(http.StatusForbidden, "storage_limit", "active storage exceeds plan limit")},
		{maxBytes: plan.DailyUploadBytes - quota.DailyUploadBytes, exceeded: E(http.StatusForbidden, "daily_upload_limit", "daily upload traffic exceeds plan limit")},
	} {
		if candidate.maxBytes < limit.maxBytes {
			limit = candidate
		}
	}
	if limit.maxBytes < 0 {
		limit.maxBytes = 0
	}
	return limit, nil
}

func (s *Service) finalizePreparedAttachment(ctx context.Context, userID string, pasteID string, upload *PreparedAttachmentUpload, stored preparedObjectStorage) (AttachmentView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	paste, err := s.ownerPasteLocked(ctx, userID, pasteID)
	if err != nil {
		s.rollbackPreparedObjectLocked(ctx, stored)
		return AttachmentView{}, err
	}
	user := s.usersByID[userID]
	plan, _ := s.planForUserLocked(user)
	if err := s.validatePreparedAttachmentLocked(ctx, user, paste, plan, upload); err != nil {
		s.rollbackPreparedObjectLocked(ctx, stored)
		return AttachmentView{}, err
	}
	return s.createPreparedAttachmentForPasteLocked(ctx, user.ID, paste, upload, stored)
}

func (s *Service) finalizePreparedGuestAttachment(ctx context.Context, token string, pasteID string, upload *PreparedAttachmentUpload, stored preparedObjectStorage) (AttachmentView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg := s.runtimeConfig.GuestUploads
	if !cfg.Enabled {
		s.rollbackPreparedObjectLocked(ctx, stored)
		return AttachmentView{}, E(http.StatusForbidden, "guest_uploads_disabled", "guest uploads are disabled")
	}
	user, err := s.guestUserForTokenLocked(ctx, strings.TrimSpace(token))
	if err != nil {
		s.rollbackPreparedObjectLocked(ctx, stored)
		return AttachmentView{}, err
	}
	paste, err := s.pasteByIDLocked(ctx, pasteID)
	if err != nil || paste.UserID != user.ID {
		s.rollbackPreparedObjectLocked(ctx, stored)
		return AttachmentView{}, E(http.StatusNotFound, "paste_not_found", "paste not found")
	}
	plan := guestPlan(cfg)
	if err := s.validatePreparedAttachmentLocked(ctx, user, paste, plan, upload); err != nil {
		s.rollbackPreparedObjectLocked(ctx, stored)
		return AttachmentView{}, err
	}
	return s.createPreparedAttachmentForPasteLocked(ctx, user.ID, paste, upload, stored)
}

func (s *Service) OpenAttachment(userID string, attachmentID string) (AttachmentDownload, error) {
	return s.OpenAttachmentWithContext(context.Background(), userID, attachmentID)
}

func (s *Service) OpenAttachmentWithContext(ctx context.Context, userID string, attachmentID string) (AttachmentDownload, error) {
	return s.openAttachment(ctx, userID, attachmentID, "", false)
}

func (s *Service) OpenAttachmentRangeWithContext(ctx context.Context, userID string, attachmentID string, rangeHeader string, allowPresign bool) (AttachmentDownload, error) {
	return s.openAttachment(ctx, userID, attachmentID, rangeHeader, allowPresign)
}

func (s *Service) openAttachment(ctx context.Context, userID string, attachmentID string, rangeHeader string, allowPresign bool) (AttachmentDownload, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.mu.Lock()
	attachment, err := s.attachmentByIDLocked(ctx, attachmentID)
	if err != nil || attachment.UserID != userID {
		s.mu.Unlock()
		return AttachmentDownload{}, E(http.StatusNotFound, "attachment_not_found", "attachment not found")
	}
	paste, err := s.pasteByIDLocked(ctx, attachment.PasteID)
	if err != nil || !s.isPasteVisibleLocked(paste) || attachment.Status != "active" {
		s.mu.Unlock()
		return AttachmentDownload{}, E(http.StatusGone, "attachment_unavailable", "attachment is unavailable")
	}
	if attachment.ScanStatus == "malicious" {
		s.mu.Unlock()
		return AttachmentDownload{}, E(http.StatusForbidden, "malicious_file", "file is blocked")
	}
	spec, rangeErr := parseByteRange(rangeHeader, attachment.Size)
	if rangeErr != nil {
		s.mu.Unlock()
		return AttachmentDownload{}, rangeErr
	}
	canPresign := allowPresign && s.canPresignDownloadLocked()
	snapshot := *attachment
	s.mu.Unlock()

	countDownload := !spec.valid || spec.start == 0 || snapshot.DownloadN == 0
	if canPresign {
		if redirectURL, presignErr := s.presignAttachmentURL(ctx, &snapshot); presignErr == nil && redirectURL != "" {
			return s.finishOwnerDownload(ctx, userID, attachmentID, snapshot, ObjectStream{
				Body:      io.NopCloser(bytes.NewReader(nil)),
				Size:      downloadSliceSize(snapshot.Size, spec),
				TotalSize: snapshot.Size,
			}, spec, countDownload, redirectURL)
		}
	}

	object, err := s.objectStreamRange(ctx, &snapshot, spec)
	if err != nil {
		return AttachmentDownload{}, E(http.StatusGone, "attachment_unavailable", "attachment content is unavailable")
	}
	return s.finishOwnerDownload(ctx, userID, attachmentID, snapshot, object, spec, countDownload, "")
}

func (s *Service) finishOwnerDownload(ctx context.Context, userID string, attachmentID string, snapshot Attachment, object ObjectStream, spec byteRangeSpec, countDownload bool, redirectURL string) (AttachmentDownload, error) {
	s.mu.Lock()
	attachment, err := s.attachmentByIDLocked(ctx, attachmentID)
	paste, pasteErr := s.pasteByIDLocked(ctx, snapshot.PasteID)
	if err != nil || pasteErr != nil || !s.isPasteVisibleLocked(paste) || attachment.UserID != userID || attachment.Status != "active" || attachment.ScanStatus == "malicious" || attachment.ObjectKey != snapshot.ObjectKey {
		s.mu.Unlock()
		_ = object.Body.Close()
		return AttachmentDownload{}, E(http.StatusGone, "attachment_unavailable", "attachment is unavailable")
	}
	if countDownload {
		if atomicStore, ok := s.content.Attachments.(AtomicAttachmentDownloadStore); ok {
			s.mu.Unlock()
			updated, updateErr := atomicStore.IncrementAttachmentDownload(ctx, attachmentID)
			if updateErr != nil {
				_ = object.Body.Close()
				return AttachmentDownload{}, updateErr
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			attachment, err = s.attachmentByIDLocked(ctx, attachmentID)
			paste, pasteErr = s.pasteByIDLocked(ctx, snapshot.PasteID)
			if err != nil || pasteErr != nil || !s.isPasteVisibleLocked(paste) || attachment.UserID != userID || attachment.Status != "active" || attachment.ScanStatus == "malicious" || attachment.ObjectKey != snapshot.ObjectKey {
				_ = object.Body.Close()
				return AttachmentDownload{}, E(http.StatusGone, "attachment_unavailable", "attachment content is unavailable")
			}
			if updated.DownloadN > attachment.DownloadN {
				attachment = s.cacheAttachmentLocked(updated)
			}
			return buildAttachmentDownload(attachment, object.Body, object, spec, redirectURL), nil
		}
		defer s.mu.Unlock()
		attachment.DownloadN++
		if err := s.updateAttachmentLocked(ctx, attachment); err != nil {
			_ = object.Body.Close()
			return AttachmentDownload{}, err
		}
		return buildAttachmentDownload(attachment, object.Body, object, spec, redirectURL), nil
	}
	defer s.mu.Unlock()
	return buildAttachmentDownload(attachment, object.Body, object, spec, redirectURL), nil
}

// sharedDownloadAuth carries how a shared download was authorized. A
// transfer-backed share needs the claim session it was claimed with; a legacy
// share keeps its password or its short-lived access grant.
type sharedDownloadAuth struct {
	// verifyPassword asks this call to check the share password itself. It is
	// false when the caller already authorized the request with a grant cookie
	// or a claim credential.
	verifyPassword bool
	// accessGranted reports that the caller validated the short-lived page
	// access grant, which is what authorizes a legacy share download.
	accessGranted bool
	// claimToken is the credential of a claim session.
	claimToken   string
	rangeHeader  string
	allowPresign bool
}

func (s *Service) OpenSharedAttachment(token string, password string, attachmentID string, viewerUserID string) (AttachmentDownload, error) {
	return s.openSharedAttachment(context.Background(), token, password, attachmentID, viewerUserID, sharedDownloadAuth{verifyPassword: true})
}

func (s *Service) OpenSharedAttachmentWithAccessGrant(token string, attachmentID string, viewerUserID string) (AttachmentDownload, error) {
	return s.OpenSharedAttachmentWithAccessGrantContext(context.Background(), token, attachmentID, viewerUserID)
}

func (s *Service) OpenSharedAttachmentWithAccessGrantContext(ctx context.Context, token string, attachmentID string, viewerUserID string) (AttachmentDownload, error) {
	return s.openSharedAttachment(ctx, token, "", attachmentID, viewerUserID, sharedDownloadAuth{accessGranted: true})
}

// OpenSharedAttachmentWithClaimOrAccessGrantContext authorizes one shared
// download. A transfer-backed share is only served to a live claim session, so
// the 15-minute page-access grant is not a way around the claim quota; a legacy
// share keeps the access grant it has always used.
func (s *Service) OpenSharedAttachmentWithClaimOrAccessGrantContext(ctx context.Context, token string, claimToken string, accessGranted bool, attachmentID string, viewerUserID string) (AttachmentDownload, error) {
	return s.openSharedAttachment(ctx, token, "", attachmentID, viewerUserID, sharedDownloadAuth{accessGranted: accessGranted, claimToken: claimToken})
}

func (s *Service) OpenSharedAttachmentRangeWithClaimOrAccessGrantContext(ctx context.Context, token string, claimToken string, accessGranted bool, attachmentID string, viewerUserID string, rangeHeader string, allowPresign bool) (AttachmentDownload, error) {
	return s.openSharedAttachment(ctx, token, "", attachmentID, viewerUserID, sharedDownloadAuth{
		accessGranted: accessGranted,
		claimToken:    claimToken,
		rangeHeader:   rangeHeader,
		allowPresign:  allowPresign,
	})
}

func (s *Service) openSharedAttachment(ctx context.Context, token string, password string, attachmentID string, viewerUserID string, auth sharedDownloadAuth) (AttachmentDownload, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	// A grant cookie or a claim credential already proved access, so only the
	// direct password path checks the password here.
	passwordVerified := !auth.verifyPassword
	if auth.verifyPassword {
		verified, err := s.verifySharePasswordForAccess(ctx, token, password)
		if err != nil {
			return AttachmentDownload{}, err
		}
		passwordVerified = verified
	}
	s.mu.Lock()
	// A destroyed send is refused with its own code before the share and
	// content checks, so a download of burned content is answered with the
	// terminal state instead of the generic expiry its deleted record would
	// produce.
	if err := s.refuseDestroyedByTokenLocked(ctx, token); err != nil {
		s.mu.Unlock()
		return AttachmentDownload{}, err
	}
	share, paste, err := s.validShareAccessLocked(ctx, token, password, viewerUserID, false, passwordVerified)
	if err != nil {
		s.mu.Unlock()
		return AttachmentDownload{}, err
	}
	transfer, err := s.transferForShareLocked(ctx, share.ID)
	if err != nil {
		s.mu.Unlock()
		return AttachmentDownload{}, err
	}
	if transfer != nil {
		if _, _, _, err := s.validTransferClaimLocked(ctx, token, auth.claimToken, viewerUserID); err != nil {
			s.mu.Unlock()
			return AttachmentDownload{}, err
		}
	} else if !auth.accessGranted && !auth.verifyPassword {
		s.mu.Unlock()
		return AttachmentDownload{}, E(http.StatusUnauthorized, "share_access_required", "open this share before downloading attachments")
	}
	attachment, err := s.attachmentByIDLocked(ctx, attachmentID)
	if err != nil || attachment.PasteID != paste.ID || attachment.Status != "active" {
		s.mu.Unlock()
		return AttachmentDownload{}, E(http.StatusNotFound, "attachment_not_found", "attachment not found")
	}
	if attachment.ScanStatus != "clean" {
		s.mu.Unlock()
		return AttachmentDownload{}, E(http.StatusForbidden, "scan_not_clean", "public downloads require clean scan status")
	}
	spec, rangeErr := parseByteRange(auth.rangeHeader, attachment.Size)
	if rangeErr != nil {
		s.mu.Unlock()
		return AttachmentDownload{}, rangeErr
	}
	countDownload := !spec.valid || spec.start == 0 || share.DownloadCount == 0
	chargedBytes := downloadSliceSize(attachment.Size, spec)
	owner := s.usersByID[share.UserID]
	plan, _ := s.planForUserLocked(owner)
	atomicStore, atomic := s.content.Shares.(AtomicShareStore)
	if !atomic && share.MaxDownloads > 0 {
		if (countDownload && share.DownloadCount >= share.MaxDownloads) || (!countDownload && share.DownloadCount > share.MaxDownloads) {
			s.mu.Unlock()
			return AttachmentDownload{}, E(http.StatusGone, "download_limit_reached", "share download limit reached")
		}
	}
	canPresign := auth.allowPresign && transfer == nil && s.canPresignDownloadLocked()
	if atomic {
		shareID := share.ID
		ownerID := share.UserID
		now := s.now().UTC()
		snapshot := *attachment
		s.mu.Unlock()

		var (
			object      ObjectStream
			redirectURL string
		)
		if canPresign {
			if urlStr, presignErr := s.presignAttachmentURL(ctx, &snapshot); presignErr == nil && urlStr != "" {
				redirectURL = urlStr
				object = ObjectStream{
					Body:      io.NopCloser(bytes.NewReader(nil)),
					Size:      chargedBytes,
					TotalSize: snapshot.Size,
				}
			}
		}
		if redirectURL == "" {
			var openErr error
			object, openErr = s.objectStreamRange(ctx, &snapshot, spec)
			if openErr != nil {
				return AttachmentDownload{}, E(http.StatusGone, "attachment_unavailable", "attachment content is unavailable")
			}
		}
		var (
			consumed          Share
			updatedAttachment Attachment
			consumeErr        error
		)
		if rangedAtomic, ok := atomicStore.(RangedAtomicShareStore); ok {
			consumed, updatedAttachment, consumeErr = rangedAtomic.ConsumeShareDownloadSlice(ctx, shareID, snapshot.ID, ownerID, chargedBytes, countDownload, plan.DailyShareDownloadBytes, now)
		} else {
			consumed, updatedAttachment, consumeErr = atomicStore.ConsumeShareDownload(ctx, shareID, snapshot.ID, ownerID, plan.DailyShareDownloadBytes, now)
		}
		if consumeErr != nil {
			_ = object.Body.Close()
			if isStoreNotFound(consumeErr) {
				return AttachmentDownload{}, E(http.StatusNotFound, "attachment_not_found", "attachment not found")
			}
			return AttachmentDownload{}, consumeErr
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		share = s.cacheShareLocked(consumed)
		attachment = s.cacheAttachmentLocked(updatedAttachment)
		return buildAttachmentDownload(attachment, s.sharedDownloadBody(ctx, transfer, token, auth.claimToken, viewerUserID, object.Body), object, spec, redirectURL), nil
	}
	downloadBytes, err := s.dailyMetricLocked(ctx, share.UserID, "share_download")
	if err != nil {
		s.mu.Unlock()
		return AttachmentDownload{}, err
	}
	if downloadBytes+chargedBytes > plan.DailyShareDownloadBytes {
		s.mu.Unlock()
		return AttachmentDownload{}, E(http.StatusForbidden, "daily_download_limit", "daily share download traffic exceeds plan limit")
	}
	snapshot := *attachment
	s.mu.Unlock()

	var (
		object      ObjectStream
		redirectURL string
	)
	if canPresign {
		if urlStr, presignErr := s.presignAttachmentURL(ctx, &snapshot); presignErr == nil && urlStr != "" {
			redirectURL = urlStr
			object = ObjectStream{
				Body:      io.NopCloser(bytes.NewReader(nil)),
				Size:      chargedBytes,
				TotalSize: snapshot.Size,
			}
		}
	}
	if redirectURL == "" {
		var openErr error
		object, openErr = s.objectStreamRange(ctx, &snapshot, spec)
		if openErr != nil {
			return AttachmentDownload{}, E(http.StatusGone, "attachment_unavailable", "attachment content is unavailable")
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	share, paste, err = s.validShareAccessLocked(ctx, token, password, viewerUserID, false, passwordVerified)
	if err != nil {
		_ = object.Body.Close()
		return AttachmentDownload{}, err
	}
	countDownload = !spec.valid || spec.start == 0 || share.DownloadCount == 0
	if share.MaxDownloads > 0 {
		if (countDownload && share.DownloadCount >= share.MaxDownloads) || (!countDownload && share.DownloadCount > share.MaxDownloads) {
			_ = object.Body.Close()
			return AttachmentDownload{}, E(http.StatusGone, "download_limit_reached", "share download limit reached")
		}
	}
	attachment, err = s.attachmentByIDLocked(ctx, attachmentID)
	if err != nil || attachment.PasteID != paste.ID || attachment.Status != "active" || attachment.ScanStatus != "clean" || attachment.ObjectKey != snapshot.ObjectKey {
		_ = object.Body.Close()
		return AttachmentDownload{}, E(http.StatusGone, "attachment_unavailable", "attachment content is unavailable")
	}
	owner = s.usersByID[share.UserID]
	plan, _ = s.planForUserLocked(owner)
	downloadBytes, err = s.dailyMetricLocked(ctx, share.UserID, "share_download")
	if err != nil || downloadBytes+chargedBytes > plan.DailyShareDownloadBytes {
		_ = object.Body.Close()
		if err != nil {
			return AttachmentDownload{}, err
		}
		return AttachmentDownload{}, E(http.StatusForbidden, "daily_download_limit", "daily share download traffic exceeds plan limit")
	}
	if err := s.commitSharedDownloadSliceLocked(ctx, share, attachment, chargedBytes, countDownload, s.now().UTC()); err != nil {
		_ = object.Body.Close()
		return AttachmentDownload{}, err
	}
	return buildAttachmentDownload(attachment, s.sharedDownloadBody(ctx, transfer, token, auth.claimToken, viewerUserID, object.Body), object, spec, redirectURL), nil
}

// sharedDownloadBody wraps the bytes of a transfer-backed download so the
// stream stops at the next checkpoint once the claim session, the share or the
// send stops being valid. A legacy share has no session to lose, so its body is
// handed over untouched.
func (s *Service) sharedDownloadBody(ctx context.Context, transfer *Transfer, token string, claimToken string, viewerUserID string, body io.ReadCloser) io.ReadCloser {
	if transfer == nil {
		return body
	}
	return s.guardTransferStream(ctx, token, claimToken, viewerUserID, body)
}

func (s *Service) validatePreparedAttachmentLocked(ctx context.Context, user *User, paste *Paste, plan plans.Plan, upload *PreparedAttachmentUpload) error {
	if upload == nil {
		return E(http.StatusBadRequest, "missing_file", "file is required")
	}
	if !s.isPasteVisibleLocked(paste) {
		return E(http.StatusGone, "paste_expired", "cannot attach to expired paste")
	}
	if len(paste.AttachmentIDs)+1 > plan.AttachmentsPerPasteLimit {
		return E(http.StatusBadRequest, "too_many_attachments", "attachment count exceeds plan limit")
	}
	if upload.Size > plan.SingleFileBytes {
		return E(http.StatusRequestEntityTooLarge, "file_too_large", "file exceeds plan limit")
	}
	if s.pasteSizeLocked(paste)+upload.Size > plan.SinglePasteBytes {
		return E(http.StatusRequestEntityTooLarge, "paste_too_large", "paste exceeds plan total size")
	}
	if err := s.ensureCanCreatePasteLocked(ctx, user, plan, PasteInput{ExpiresInSeconds: int64(paste.ExpiresAt.Sub(s.now().UTC()).Seconds())}, upload.Size, 1); err != nil {
		return err
	}
	return nil
}

func preparedAttachmentObjectKey(userID string, upload *PreparedAttachmentUpload) string {
	return userID + "/" + upload.SHA256
}

func (s *Service) reserveAndStorePreparedObject(ctx context.Context, objectKey string, upload *PreparedAttachmentUpload) (preparedObjectStorage, error) {
	stored := preparedObjectStorage{objectKey: objectKey}
	atomicStore, ok := s.content.ObjectRefs.(AtomicObjectRefStore)
	if !ok {
		return s.storePreparedObject(ctx, objectKey, upload, stored)
	}
	reserveAt := s.now().UTC()
	var ref ObjectRef
	if err := s.withObjectRefLock(ctx, objectKey, func(lockCtx context.Context, lockedStore AtomicObjectRefStore) error {
		if lockedStore == nil {
			lockedStore = atomicStore
		}
		var incErr error
		ref, incErr = lockedStore.IncrementObjectRef(lockCtx, ObjectRef{
			ObjectKey: objectKey,
			Size:      upload.Size,
			SHA256:    upload.SHA256,
			CreatedAt: reserveAt,
			UpdatedAt: reserveAt,
		})
		if incErr != nil {
			return incErr
		}
		s.mu.Lock()
		s.objectRefs[objectKey] = ref.RefCount
		s.mu.Unlock()
		return nil
	}); err != nil {
		return stored, err
	}
	stored.refReserved = true

	if ref.RefCount > 1 {
		if exists, err := s.objectExistsWithContext(ctx, objectKey); err == nil && exists {
			return stored, nil
		}
	}

	var storeErr error
	stored, storeErr = s.storePreparedObject(ctx, objectKey, upload, stored)
	if storeErr == nil {
		return stored, nil
	}
	cleanupErr := s.releaseReservedObjectRef(ctx, stored)
	return stored, errors.Join(storeErr, cleanupErr)
}

func (s *Service) objectExistsWithContext(ctx context.Context, key string) (bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if s.objectStore != nil {
		if statStore, ok := s.objectStore.(StatObjectStore); ok {
			return statStore.ObjectExists(ctx, key)
		}
		return false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.objects[key]
	return ok, nil
}

func (s *Service) releaseReservedObjectRef(ctx context.Context, stored preparedObjectStorage) error {
	if !stored.refReserved {
		return nil
	}
	atomicStore, ok := s.content.ObjectRefs.(AtomicObjectRefStore)
	if !ok {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.withObjectRefLock(cleanupCtx, stored.objectKey, func(lockCtx context.Context, lockedStore AtomicObjectRefStore) error {
		if lockedStore == nil {
			lockedStore = atomicStore
		}
		return s.releaseReservedObjectRefWithStore(lockCtx, lockedStore, stored)
	})
}

func (s *Service) releaseReservedObjectRefWithStore(ctx context.Context, store AtomicObjectRefStore, stored preparedObjectStorage) error {
	ref, removed, err := store.DecrementObjectRef(ctx, stored.objectKey)
	if err != nil {
		return err
	}
	var deleteErr error
	if removed {
		deleteErr = s.deleteObjectWithContext(ctx, stored.objectKey)
	}
	s.mu.Lock()
	if removed {
		delete(s.objectRefs, stored.objectKey)
	} else {
		s.objectRefs[stored.objectKey] = ref.RefCount
	}
	s.mu.Unlock()
	return deleteErr
}

func (s *Service) withObjectRefLock(ctx context.Context, objectKey string, fn func(context.Context, AtomicObjectRefStore) error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if coordinator, ok := s.content.ObjectRefs.(ObjectRefCoordinator); ok {
		return coordinator.WithObjectRefLock(ctx, objectKey, fn)
	}
	store, ok := s.content.ObjectRefs.(AtomicObjectRefStore)
	if !ok {
		return fn(ctx, nil)
	}
	return fn(ctx, store)
}

func (s *Service) storePreparedObject(ctx context.Context, objectKey string, upload *PreparedAttachmentUpload, stored preparedObjectStorage) (preparedObjectStorage, error) {
	reader, err := upload.reader()
	if err != nil {
		return stored, err
	}
	if s.objectStore != nil {
		if streaming, ok := s.objectStore.(StreamingObjectStore); ok {
			if err := streaming.PutObjectStream(ctx, objectKey, reader, upload.Size, upload.ContentType); err != nil {
				return stored, fmt.Errorf("put object: %w", err)
			}
			return stored, nil
		}
		data, err := io.ReadAll(reader)
		if err != nil {
			return stored, fmt.Errorf("read object content: %w", err)
		}
		if err := s.objectStore.PutObject(ctx, objectKey, data, upload.ContentType); err != nil {
			return stored, fmt.Errorf("put object: %w", err)
		}
		return stored, nil
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return stored, fmt.Errorf("read object content: %w", err)
	}
	stored.inMemory = true
	stored.content = data
	return stored, nil
}

func (s *Service) createPreparedAttachmentForPasteLocked(ctx context.Context, userID string, paste *Paste, upload *PreparedAttachmentUpload, stored preparedObjectStorage) (AttachmentView, error) {
	now := s.now().UTC()
	objectKey := stored.objectKey
	if objectKey == "" {
		objectKey = preparedAttachmentObjectKey(userID, upload)
	}
	existingObjectRefs := s.objectRefs[objectKey]
	if stored.inMemory {
		s.objects[objectKey] = append([]byte(nil), stored.content...)
	}
	prepared := s.preparedAttachmentLocked(userID, paste.ID, upload, objectKey, now)
	attachment := &prepared
	if err := s.createAttachmentLocked(ctx, attachment); err != nil {
		s.rollbackUnreferencedStoredObjectLocked(ctx, attachment.ObjectKey, existingObjectRefs)
		return AttachmentView{}, err
	}
	attachmentCreated := true
	if !stored.refReserved {
		if err := s.incrementObjectRefLocked(ctx, attachment, existingObjectRefs, now); err != nil {
			_ = s.deleteAttachmentLocked(ctx, attachment)
			s.rollbackUnreferencedStoredObjectLocked(ctx, attachment.ObjectKey, existingObjectRefs)
			return AttachmentView{}, err
		}
	}
	previousPasteScanStatus := paste.ScanStatus
	previousPasteUpdatedAt := paste.UpdatedAt
	paste.ScanStatus = aggregateScanStatus(s.attachmentsForPasteLocked(paste))
	paste.UpdatedAt = now
	if err := s.updatePasteLocked(ctx, paste); err != nil {
		s.rollbackAttachmentCreateLocked(ctx, paste, previousPasteScanStatus, previousPasteUpdatedAt, attachment, stored, attachmentCreated, false, false)
		return AttachmentView{}, err
	}
	pasteUpdated := true
	scanQueueCreated := false
	if err := s.scheduleScanJobLocked(ctx, attachment.ID, now); err != nil {
		s.rollbackAttachmentCreateLocked(ctx, paste, previousPasteScanStatus, previousPasteUpdatedAt, attachment, stored, attachmentCreated, pasteUpdated, false)
		return AttachmentView{}, err
	}
	scanQueueCreated = true
	if err := s.recordDailyUploadLocked(ctx, userID, upload.Size); err != nil {
		s.rollbackAttachmentCreateLocked(ctx, paste, previousPasteScanStatus, previousPasteUpdatedAt, attachment, stored, attachmentCreated, pasteUpdated, scanQueueCreated)
		return AttachmentView{}, err
	}
	return viewAttachment(attachment), nil
}

func (s *Service) rollbackPreparedObjectLocked(ctx context.Context, stored preparedObjectStorage) {
	if stored.objectKey == "" {
		return
	}
	if stored.refReserved {
		return
	}
	previousRefs := s.objectRefs[stored.objectKey]
	if stored.inMemory {
		if previousRefs == 0 {
			delete(s.objects, stored.objectKey)
		}
		return
	}
	s.rollbackUnreferencedStoredObjectLocked(ctx, stored.objectKey, previousRefs)
}

func (s *Service) objectStream(ctx context.Context, attachment *Attachment) (ObjectStream, error) {
	return s.objectStreamRange(ctx, attachment, byteRangeSpec{})
}

func (s *Service) objectStreamRange(ctx context.Context, attachment *Attachment, spec byteRangeSpec) (ObjectStream, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if s.objectStore != nil {
		if spec.valid {
			if ranged, ok := s.objectStore.(RangedObjectStore); ok {
				stream, err := ranged.OpenObjectRange(ctx, attachment.ObjectKey, spec.headerValue())
				if err != nil {
					return ObjectStream{}, err
				}
				if stream.ContentRange == "" {
					stream.ContentRange = spec.contentRangeValue()
				}
				if stream.Size < 0 {
					stream.Size = spec.length
				}
				if stream.TotalSize <= 0 {
					stream.TotalSize = attachment.Size
				}
				stream.Partial = true
				return stream, nil
			}
		}
		if streaming, ok := s.objectStore.(StreamingObjectStore); ok {
			stream, err := streaming.OpenObject(ctx, attachment.ObjectKey)
			if err != nil {
				return ObjectStream{}, err
			}
			return sliceObjectStream(stream, spec, attachment.Size)
		}
		content, err := s.objectStore.GetObject(ctx, attachment.ObjectKey)
		if err != nil {
			return ObjectStream{}, err
		}
		return sliceBytesObjectStream(content, attachment.ContentType, spec), nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	content, ok := s.objects[attachment.ObjectKey]
	if !ok {
		return ObjectStream{}, ErrObjectNotFound
	}
	return sliceBytesObjectStream(content, attachment.ContentType, spec), nil
}

func sliceBytesObjectStream(content []byte, contentType string, spec byteRangeSpec) ObjectStream {
	total := int64(len(content))
	if !spec.valid {
		return ObjectStream{
			Body:        io.NopCloser(bytes.NewReader(content)),
			Size:        total,
			TotalSize:   total,
			ContentType: contentType,
		}
	}
	start := spec.start
	if start > total {
		start = total
	}
	end := spec.end + 1
	if end > total {
		end = total
	}
	sliced := content[start:end]
	return ObjectStream{
		Body:         io.NopCloser(bytes.NewReader(sliced)),
		Size:         int64(len(sliced)),
		TotalSize:    total,
		ContentType:  contentType,
		ContentRange: fmt.Sprintf("bytes %d-%d/%d", start, end-1, total),
		Partial:      true,
	}
}

func sliceObjectStream(stream ObjectStream, spec byteRangeSpec, totalSize int64) (ObjectStream, error) {
	if !spec.valid {
		if stream.TotalSize <= 0 {
			stream.TotalSize = totalSize
		}
		return stream, nil
	}
	if spec.start > 0 {
		if _, err := io.CopyN(io.Discard, stream.Body, spec.start); err != nil {
			_ = stream.Body.Close()
			return ObjectStream{}, err
		}
	}
	return ObjectStream{
		Body: &limitedReadCloser{
			Reader: io.LimitReader(stream.Body, spec.length),
			Closer: stream.Body,
		},
		Size:         spec.length,
		TotalSize:    totalSize,
		ContentType:  stream.ContentType,
		ContentRange: spec.contentRangeValue(),
		ETag:         stream.ETag,
		Partial:      true,
	}, nil
}

type limitedReadCloser struct {
	io.Reader
	io.Closer
}

func downloadSliceSize(totalSize int64, spec byteRangeSpec) int64 {
	if spec.valid {
		return spec.length
	}
	return totalSize
}

func buildAttachmentDownload(attachment *Attachment, body io.ReadCloser, object ObjectStream, spec byteRangeSpec, redirectURL string) AttachmentDownload {
	size := attachment.Size
	contentRange := object.ContentRange
	partial := object.Partial
	if spec.valid {
		size = spec.length
		partial = true
		if contentRange == "" {
			contentRange = spec.contentRangeValue()
		}
	} else if object.Size >= 0 {
		size = object.Size
	}
	etag := object.ETag
	if etag == "" && attachment.SHA256 != "" {
		etag = `"` + attachment.SHA256 + `"`
	}
	return AttachmentDownload{
		Attachment:   viewAttachment(attachment),
		Body:         body,
		Size:         size,
		TotalSize:    attachment.Size,
		ContentRange: contentRange,
		ETag:         etag,
		Partial:      partial,
		RedirectURL:  redirectURL,
	}
}

func (s *Service) canPresignDownloadLocked() bool {
	if !s.cfg.S3.PresignDownloads || s.objectStore == nil {
		return false
	}
	if _, ok := s.objectStore.(PresignedObjectStore); !ok {
		return false
	}
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(s.cfg.S3.Endpoint)), "https://")
}

func (s *Service) presignAttachmentURL(ctx context.Context, attachment *Attachment) (string, error) {
	if s.objectStore == nil {
		return "", ErrObjectNotFound
	}
	presigner, ok := s.objectStore.(PresignedObjectStore)
	if !ok {
		return "", errors.New("object store does not support presigned downloads")
	}
	contentType := attachment.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return presigner.PresignGetObject(ctx, attachment.ObjectKey, FormatAttachmentDisposition(attachment.FileName), contentType, 15*time.Minute)
}

func copyAttachmentUpload(dst *os.File, src io.Reader, hash io.Writer, prefix *prefixBuffer, limit int64, upload *PreparedAttachmentUpload) (int64, error) {
	buf := make([]byte, 128*1024)
	var total int64
	for {
		readBuf := buf
		if remaining := limit - total; remaining >= 0 && int64(len(readBuf)) > remaining+1 {
			readBuf = readBuf[:remaining+1]
		}
		n, readErr := src.Read(readBuf)
		if n > 0 {
			if total+int64(n) > limit {
				return total, E(http.StatusRequestEntityTooLarge, "file_too_large", "file exceeds maximum upload limit")
			}
			if upload != nil && upload.staging != nil {
				if !upload.staging.reserveBytes(int64(n)) {
					return total, uploadBusyError()
				}
				upload.stagedBytes += int64(n)
			}
			chunk := buf[:n]
			if _, err := dst.Write(chunk); err != nil {
				return total, fmt.Errorf("write upload temp file: %w", err)
			}
			if _, err := hash.Write(chunk); err != nil {
				return total, fmt.Errorf("hash upload content: %w", err)
			}
			if _, err := prefix.Write(chunk); err != nil {
				return total, fmt.Errorf("buffer upload prefix: %w", err)
			}
			total += int64(n)
		}
		if readErr == io.EOF {
			return total, nil
		}
		if readErr != nil {
			return total, E(http.StatusBadRequest, "read_failed", "failed to read file")
		}
	}
}

func normalizeAttachmentContentType(fileName string, contentType string, prefix []byte) string {
	normalized := strings.TrimSpace(contentType)
	if normalized == "" || normalized == "application/octet-stream" {
		normalized = http.DetectContentType(prefix)
	}
	if ext := strings.ToLower(filepath.Ext(fileName)); normalized == "application/octet-stream" && ext != "" {
		if guessed := mime.TypeByExtension(ext); guessed != "" {
			normalized = guessed
		}
	}
	return normalized
}

func imageDimensionsFromFile(contentType string, file *os.File) (int, int) {
	if !strings.HasPrefix(strings.ToLower(contentType), "image/") {
		return 0, 0
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return 0, 0
	}
	cfg, _, err := image.DecodeConfig(file)
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

type prefixBuffer struct {
	buf   []byte
	limit int
}

func (w *prefixBuffer) Write(p []byte) (int, error) {
	remaining := w.limit - len(w.buf)
	if remaining > 0 {
		if len(p) < remaining {
			remaining = len(p)
		}
		w.buf = append(w.buf, p[:remaining]...)
	}
	return len(p), nil
}

func (w *prefixBuffer) Bytes() []byte {
	return w.buf
}

func (s *Service) AddGuestAttachmentStream(token string, pasteID string, fileName string, contentType string, body io.Reader, turnstileToken string, remoteIP string) (AttachmentView, error) {
	return s.AddGuestAttachmentStreamWithContext(context.Background(), token, pasteID, fileName, contentType, body, turnstileToken, remoteIP)
}

func (s *Service) AddAttachmentStream(userID string, pasteID string, fileName string, contentType string, body io.Reader) (AttachmentView, error) {
	return s.AddAttachmentStreamWithContext(context.Background(), userID, pasteID, fileName, contentType, body)
}

func (s *Service) PreflightAttachmentUpload(userID string, pasteID string) (AttachmentUploadPreflight, error) {
	return s.PreflightAttachmentUploadWithContext(context.Background(), userID, pasteID)
}

func (s *Service) preparedAttachmentLocked(userID, pasteID string, upload *PreparedAttachmentUpload, objectKey string, now time.Time) Attachment {
	return Attachment{
		ID:          s.newID("att"),
		UserID:      userID,
		PasteID:     pasteID,
		FileName:    sanitizeFileName(upload.FileName),
		ContentType: upload.ContentType,
		Size:        upload.Size,
		SHA256:      upload.SHA256,
		ObjectKey:   objectKey,
		Status:      "active",
		ScanStatus:  "pending",
		Risk:        classifyAttachmentRisk(upload.FileName, upload.ContentType),
		ImageWidth:  upload.ImageWidth,
		ImageHeight: upload.ImageHeight,
		CreatedAt:   now,
	}
}
