package app

import (
	"context"
	"errors"
	"io"
	"time"
)

var ErrObjectNotFound = errors.New("object not found")

type ContentStores struct {
	Pastes      PasteStore
	Attachments AttachmentStore
	ObjectRefs  ObjectRefStore
	Shares      ShareStore
	Transfers   TransferStore
	// PickupAttempts is the shared pickup-code guess counter. It is optional:
	// without it the service keeps a process-local counter, which is only
	// correct for a single API instance.
	PickupAttempts PickupAttemptStore
	// AccountStatus reads the compact account snapshot behind the status
	// stream. It is optional: without it the service answers from its own maps,
	// which is correct for the single-process in-memory mode.
	AccountStatus AccountStatusStore
}

// AccountStatusStore reads the compact account state behind the status stream.
type AccountStatusStore interface {
	AccountStatus(ctx context.Context, userID string, options ...AccountStatusOptions) (AccountStatus, error)
}

// TransferItemAttachmentStore commits the manifest binding, attachment, scan
// job and upload charge together. RetainReference is true only for a new
// attachment (or an uncertain commit); losing contenders release their reserve.
type TransferItemAttachmentStore interface {
	CommitTransferItemAttachment(context.Context, TransferItemAttachmentInput) (TransferItemAttachmentResult, error)
}

type TransferItemAttachmentInput struct {
	TransferID string
	ItemID     string
	Attachment Attachment
	ScanJob    QueueItem
}

type TransferItemAttachmentResult struct {
	Attachment      Attachment
	RetainReference bool
}

type ObjectStore interface {
	PutObject(ctx context.Context, key string, content []byte, contentType string) error
	GetObject(ctx context.Context, key string) ([]byte, error)
	DeleteObject(ctx context.Context, key string) error
}

type ObjectStream struct {
	Body         io.ReadCloser
	Size         int64
	TotalSize    int64
	ContentType  string
	ContentRange string
	ETag         string
	Partial      bool
}

type StreamingObjectStore interface {
	PutObjectStream(ctx context.Context, key string, content io.Reader, size int64, contentType string) error
	OpenObject(ctx context.Context, key string) (ObjectStream, error)
}

type StatObjectStore interface {
	ObjectExists(ctx context.Context, key string) (bool, error)
}

type RangedObjectStore interface {
	OpenObjectRange(ctx context.Context, key string, byteRange string) (ObjectStream, error)
}

type PresignedObjectStore interface {
	PresignGetObject(ctx context.Context, key string, contentDisposition string, contentType string, ttl time.Duration) (string, error)
}

type ScanResult struct {
	Status string
	Risk   string
}

type Scanner interface {
	Scan(ctx context.Context, fileName string, contentType string, content []byte) (ScanResult, error)
}

// StreamingScanner avoids buffering large attachment objects in worker memory.
// Legacy Scanner implementations remain supported for tests and small local fixtures.
type StreamingScanner interface {
	ScanStream(ctx context.Context, fileName string, contentType string, content io.Reader, size int64) (ScanResult, error)
}

type PasteStore interface {
	CreatePaste(ctx context.Context, paste Paste) error
	PasteByID(ctx context.Context, id string) (Paste, error)
	ListPastes(ctx context.Context) ([]Paste, error)
	ListPastesByUser(ctx context.Context, userID string) ([]Paste, error)
	UpdatePaste(ctx context.Context, paste Paste) error
}

type PagedPasteStore interface {
	ListPastesByUserPage(ctx context.Context, userID string, limit int, offset int) ([]Paste, error)
}

type PagedAllPasteStore interface {
	ListPastesPage(ctx context.Context, limit int, offset int) ([]Paste, error)
}

type CleanupPasteStore interface {
	ListPastesForCleanup(ctx context.Context, limit int) ([]Paste, error)
}

type CleanupCoordinator interface {
	WithCleanupLock(ctx context.Context, fn func(context.Context) error) error
}

type UserContentMetrics struct {
	ActivePasteCount   int
	ActiveStorageBytes int64
}

type UserContentMetricsStore interface {
	UserContentMetrics(ctx context.Context, userID string) (UserContentMetrics, error)
}

type PasteSummary struct {
	ID        string
	Title     string
	Status    string
	UpdatedAt time.Time
}

type PasteSummaryStore interface {
	PasteSummaryByID(ctx context.Context, id string) (PasteSummary, error)
	PasteSummariesByIDs(ctx context.Context, ids []string) (map[string]PasteSummary, error)
}

// FilteredPagedPasteStore applies the list filters before database pagination.
// Stores that do not implement it fall back to a user-scoped full list so
// filters do not silently skip matching records.
type FilteredPagedPasteStore interface {
	ListPastesByUserPageWithOptions(ctx context.Context, userID string, opts ListOptions, limit int, offset int) ([]Paste, error)
}

type AttachmentStore interface {
	CreateAttachment(ctx context.Context, attachment Attachment) error
	AttachmentByID(ctx context.Context, id string) (Attachment, error)
	ListAttachments(ctx context.Context) ([]Attachment, error)
	ListAttachmentsByPaste(ctx context.Context, pasteID string) ([]Attachment, error)
	UpdateAttachment(ctx context.Context, attachment Attachment) error
	DeleteAttachment(ctx context.Context, id string) error
}

type PagedAttachmentStore interface {
	ListAttachmentsPage(ctx context.Context, query string, limit int, offset int) ([]Attachment, error)
}

type BatchAttachmentStore interface {
	ListAttachmentsByPastes(ctx context.Context, pasteIDs []string) (map[string][]Attachment, error)
}

// AtomicAttachmentDownloadStore increments a durable download counter without
// reading and writing the whole attachment record in the service cache.
type AtomicAttachmentDownloadStore interface {
	IncrementAttachmentDownload(ctx context.Context, id string) (Attachment, error)
}

type ObjectRef struct {
	ObjectKey string
	RefCount  int
	Size      int64
	SHA256    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ObjectRefStore interface {
	UpsertObjectRef(ctx context.Context, ref ObjectRef) error
	DeleteObjectRef(ctx context.Context, objectKey string) error
}

type AtomicObjectRefStore interface {
	IncrementObjectRef(ctx context.Context, ref ObjectRef) (ObjectRef, error)
	DecrementObjectRef(ctx context.Context, objectKey string) (ObjectRef, bool, error)
}

// ObjectRefCoordinator keeps an object-key lock while the caller updates the
// durable reference and the object store. PostgreSQL implementations use a
// database-backed lock so separate API and worker processes coordinate too.
type ObjectRefCoordinator interface {
	WithObjectRefLock(ctx context.Context, objectKey string, fn func(context.Context, AtomicObjectRefStore) error) error
}

type ShareStore interface {
	CreateShare(ctx context.Context, share Share) error
	ShareByID(ctx context.Context, id string) (Share, error)
	ShareByTokenHash(ctx context.Context, tokenHash string) (Share, error)
	ListShares(ctx context.Context) ([]Share, error)
	ListSharesByUser(ctx context.Context, userID string) ([]Share, error)
	UpdateShare(ctx context.Context, share Share) error
}

type PagedShareStore interface {
	ListSharesPage(ctx context.Context, limit int, offset int) ([]Share, error)
}

// PickupCodeShareStore resolves the 6-character pickup code of a share. Stores
// that do not implement it leave pickup codes unresolvable instead of guessing
// from a stale cache.
type PickupCodeShareStore interface {
	ShareByPickupCode(ctx context.Context, code string) (Share, error)
}

// PickupAttemptWindow is the counter state of one pickup-code client key: when
// its window started, and how many failed guesses landed in it.
type PickupAttemptWindow struct {
	Start time.Time
	Count int
}

// PickupAttemptStore counts failed pickup-code guesses per client key and
// window. The counter must be shared by every API instance, so a guesser cannot
// multiply their budget by spreading attempts across processes. Stores only
// count; how many guesses a client gets stays a service-level decision.
type PickupAttemptStore interface {
	PickupAttemptCount(ctx context.Context, key string, window time.Duration, now time.Time) (PickupAttemptWindow, error)
	RecordPickupFailure(ctx context.Context, key string, window time.Duration, now time.Time) (PickupAttemptWindow, error)
}

// PickupAttemptCoordinator serializes budget checking, lookup and failure
// accounting across instances. Lookup failures are normal outcomes: their
// counter writes must commit even when fn returns pickup_not_found.
type PickupAttemptCoordinator interface {
	WithPickupAttemptLock(ctx context.Context, key string, window time.Duration, fn func(context.Context) error) error
}

type SharesByPasteStore interface {
	ListSharesByPaste(ctx context.Context, pasteID string) ([]Share, error)
}

type BatchSharesByPasteStore interface {
	ListSharesByPastes(ctx context.Context, pasteIDs []string) (map[string][]Share, error)
}

type AtomicShareStore interface {
	ConsumeShareVisit(ctx context.Context, shareID string, now time.Time) (Share, error)
	ConsumeShareDownload(ctx context.Context, shareID string, attachmentID string, userID string, dailyLimit int64, now time.Time) (Share, Attachment, error)
}

type RangedAtomicShareStore interface {
	ConsumeShareDownloadSlice(ctx context.Context, shareID string, attachmentID string, userID string, chargedBytes int64, countDownload bool, dailyLimit int64, now time.Time) (Share, Attachment, error)
}

// ErrTransferStoreCanceled lets a store report that a publish lost to a
// concurrent cancel. It also satisfies ErrStoreConflict so callers that only
// care about the conflict still match it.
var ErrTransferStoreCanceled = errors.Join(errors.New("transfer was canceled"), ErrStoreConflict)

// ErrTransferClaimQuotaExhausted reports that every anonymous claim slot of a
// transfer has been spent, so a new claim is refused. It also satisfies
// ErrStoreConflict, so a caller that only distinguishes conflicts still matches.
var ErrTransferClaimQuotaExhausted = errors.Join(errors.New("transfer claim quota exhausted"), ErrStoreConflict)

// ErrTransferClaimNotFound reports an unknown claim credential.
var ErrTransferClaimNotFound = errors.Join(errors.New("transfer claim not found"), ErrStoreNotFound)

// ErrTransferClaimEnded reports that a claim was completed or is past its
// window, so it can no longer authorize a download.
var ErrTransferClaimEnded = errors.Join(errors.New("transfer claim ended"), ErrStoreConflict)

type TransferStore interface {
	CreateTransfer(ctx context.Context, transfer Transfer) error
	TransferByID(ctx context.Context, id string) (Transfer, error)
	TransferByIdempotencyKey(ctx context.Context, userID string, key string) (Transfer, error)
	TransferByShareID(ctx context.Context, shareID string) (Transfer, error)
	ListTransfersByUser(ctx context.Context, userID string) ([]Transfer, error)
	UpdateTransfer(ctx context.Context, transfer Transfer) error

	CreateTransferItem(ctx context.Context, item TransferItem) error
	TransferItem(ctx context.Context, transferID string, itemID string) (TransferItem, error)
	ListTransferItems(ctx context.Context, transferID string) ([]TransferItem, error)
	UpdateTransferItem(ctx context.Context, item TransferItem) error

	// AllocateTransferClaim spends one claim slot and stores the claim in one
	// atomic step, so concurrent claims and cross-instance requests can never
	// oversell the quota. A repeated operation id returns the claim that already
	// spent the slot instead of spending a second one; created reports which
	// happened. The store reads the quota from the transfer row it locks, and
	// returns ErrTransferClaimQuotaExhausted when no slot is left.
	AllocateTransferClaim(ctx context.Context, claim TransferClaim) (TransferClaim, bool, error)
	TransferClaimByTokenHash(ctx context.Context, tokenHash string) (TransferClaim, error)
	CompleteTransferClaim(ctx context.Context, id string, now time.Time) (TransferClaim, error)
	// CountLiveTransferClaims counts the claim sessions of a transfer that are
	// still open at now. A burn-after-reading send is only destroyed once this
	// reaches zero, so ending one session never takes the content away from
	// another claim that is still valid.
	CountLiveTransferClaims(ctx context.Context, transferID string, now time.Time) (int, error)
	// ListBurnableTransfers returns published burn-after-reading transfers that
	// are due to be destroyed, bounded by limit, so the sweep that keeps
	// destruction reliable without traffic stays a small query.
	ListBurnableTransfers(ctx context.Context, now time.Time, limit int) ([]Transfer, error)
}

// AtomicTransferStore publishes a transfer and its share in a single
// transaction. Concurrent publish retries must not mint two shares for the
// same transfer, and a transfer with unfinished items must never be published.
//
// allowNoItems carries the service's decision that this transfer has content
// even though it declares no items (a text send), so the rule about what counts
// as content stays in the service instead of being re-implemented here.
type AtomicTransferStore interface {
	PublishTransfer(ctx context.Context, transferID string, share Share, now time.Time, allowNoItems bool) (Transfer, error)
}

// AtomicTransferDestroyStore destroys a burn-after-reading send in one
// transaction: the transfer stops authorizing access, its share is revoked, its
// content is marked for deletion and the cleanup job is queued. A store that
// implements it guarantees a send can never be left half-destroyed — access
// refused but the bytes never scheduled for release — and the reverse order is
// impossible too, because the terminal state and the cleanup intent commit
// together.
type AtomicTransferDestroyStore interface {
	// DestroyTransfer moves a published transfer to its terminal destroyed
	// state and reports whether this call performed the transition. An already
	// destroyed transfer comes back unchanged with destroyed=false, which makes
	// a retry a no-op instead of a second cleanup.
	//
	// cleanupJobID is the identifier the caller wants the queued cleanup job to
	// have, so the service keeps owning identifier generation the way it does
	// for every other record it stores.
	DestroyTransfer(ctx context.Context, transferID string, cleanupJobID string, now time.Time, reason string) (Transfer, bool, error)
}
