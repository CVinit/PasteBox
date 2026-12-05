package worker

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"pastebox/internal/app"
	"pastebox/internal/postgres"
)

func TestRunnerCompletesCleanupJob(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	jobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_cleanup",
		Kind:      "cleanup",
		Status:    "pending",
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}
	service := &fakeCleanupService{}

	runner := NewRunner(jobs, service, Config{Now: func() time.Time { return now }, Logger: slog.Default()})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if summary.Seen != 1 || summary.Completed != 1 || summary.Retried != 0 || summary.Failed != 0 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	if service.cleanupCalls != 1 {
		t.Fatalf("expected cleanup call, got %d", service.cleanupCalls)
	}
	updated := jobs.updated[0]
	if updated.Status != "completed" || updated.Attempts != 1 || updated.LastError != "" {
		t.Fatalf("expected completed job update, got %#v", updated)
	}
}

// TestRunnerSweepsBurnTransfersOnEveryRun is the reliability half of the
// burn-after-reading promise: the worker looks for sends that are due even when
// nobody touched them, so a session that simply expired still ends with the
// content released.
func TestRunnerSweepsBurnTransfersOnEveryRun(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	service := &fakeCleanupService{burnDestroyed: 2}

	runner := NewRunner(&fakeJobStore{}, service, Config{Now: func() time.Time { return now }, Logger: slog.Default()})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if service.burnSweepCalls != 1 {
		t.Fatalf("expected one burn sweep per run, got %d", service.burnSweepCalls)
	}
	if summary.Destroyed != 2 {
		t.Fatalf("expected the sweep count in the summary, got %#v", summary)
	}
}

// TestRunnerKeepsWorkingWhenTheBurnSweepFails proves a failing sweep is not
// fatal: the next poll retries it, and the jobs in the same batch still run.
func TestRunnerKeepsWorkingWhenTheBurnSweepFails(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	jobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_cleanup",
		Kind:      "cleanup",
		Status:    "pending",
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}
	service := &fakeCleanupService{burnSweepErr: errors.New("postgres unavailable")}

	runner := NewRunner(jobs, service, Config{Now: func() time.Time { return now }, Logger: slog.Default()})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("expected a failed sweep to be reported, not fatal: %v", err)
	}
	if summary.Destroyed != 0 || service.burnSweepCalls != 1 {
		t.Fatalf("expected one failed sweep, got %#v with %d call(s)", summary, service.burnSweepCalls)
	}
	if summary.Completed != 1 || service.cleanupCalls != 1 {
		t.Fatalf("expected the batch to keep running after a failed sweep, got %#v", summary)
	}
}

func TestRunnerRecordsWorkerHeartbeat(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	heartbeats := &fakeHeartbeatStore{}

	runner := NewRunner(&fakeJobStore{}, &fakeCleanupService{}, Config{
		Now:        func() time.Time { return now },
		Logger:     slog.Default(),
		WorkerID:   "worker-test",
		Heartbeats: heartbeats,
	})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if summary.Seen != 0 || summary.MailSeen != 0 {
		t.Fatalf("unexpected summary for idle heartbeat: %#v", summary)
	}
	if len(heartbeats.records) != 1 || heartbeats.records[0].workerID != "worker-test" || !heartbeats.records[0].seenAt.Equal(now) {
		t.Fatalf("expected one worker heartbeat, got %#v", heartbeats.records)
	}
}

func TestRunnerFailsWhenWorkerHeartbeatCannotBeRecorded(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	heartbeatErr := errors.New("postgres unavailable")

	runner := NewRunner(&fakeJobStore{}, &fakeCleanupService{}, Config{
		Now:        func() time.Time { return now },
		Logger:     slog.Default(),
		WorkerID:   "worker-test",
		Heartbeats: &fakeHeartbeatStore{err: heartbeatErr},
	})
	if _, err := runner.RunOnce(context.Background()); err == nil || !strings.Contains(err.Error(), "record worker heartbeat") {
		t.Fatalf("expected heartbeat failure, got %v", err)
	}
}

func TestRunnerCompletesBillingReconcileJob(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	jobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_billing_reconcile",
		Kind:      "billing_reconcile",
		Status:    "pending",
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}
	service := &fakeCleanupService{}

	runner := NewRunner(jobs, service, Config{Now: func() time.Time { return now }, Logger: slog.Default()})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if summary.Seen != 1 || summary.Completed != 1 || summary.Retried != 0 || summary.Failed != 0 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	if service.billingCalls != 1 {
		t.Fatalf("expected billing reconcile call, got %d", service.billingCalls)
	}
	updated := jobs.updated[0]
	if updated.Status != "completed" || updated.Attempts != 1 || updated.LastError != "" {
		t.Fatalf("expected completed billing reconcile job update, got %#v", updated)
	}
}

func TestRunnerRetriesFailedJobWithBackoff(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	jobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_cleanup_retry",
		Kind:      "cleanup",
		Status:    "pending",
		Attempts:  1,
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}
	service := &fakeCleanupService{err: errors.New("object cleanup unavailable")}

	runner := NewRunner(jobs, service, Config{Now: func() time.Time { return now }, Logger: slog.Default()})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if summary.Seen != 1 || summary.Completed != 0 || summary.Retried != 1 || summary.Failed != 0 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	updated := jobs.updated[0]
	if updated.Status != "pending" || updated.Attempts != 2 || updated.LastError != "object cleanup unavailable" {
		t.Fatalf("expected retry job update, got %#v", updated)
	}
	if !updated.RunAfter.Equal(now.Add(2 * time.Minute)) {
		t.Fatalf("expected second-attempt backoff, got %s", updated.RunAfter)
	}
}

func TestRunnerMarksUnsupportedJobFailedAfterMaxAttempts(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	jobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_unknown",
		Kind:      "unknown",
		Status:    "pending",
		Attempts:  4,
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}

	runner := NewRunner(jobs, &fakeCleanupService{}, Config{Now: func() time.Time { return now }, MaxAttempts: 5, Logger: slog.Default()})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if summary.Seen != 1 || summary.Completed != 0 || summary.Retried != 0 || summary.Failed != 1 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	updated := jobs.updated[0]
	if updated.Status != "failed" || updated.Attempts != 5 || updated.LastError != `unsupported job kind "unknown"` {
		t.Fatalf("expected failed job update, got %#v", updated)
	}
}

func TestRunnerCompletesScanJob(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	jobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_scan",
		Kind:      "scan",
		TargetID:  "att_scan",
		Status:    "pending",
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}
	service := &fakeCleanupService{}

	runner := NewRunner(jobs, service, Config{Now: func() time.Time { return now }, Logger: slog.Default(), Scanner: fakeScanner{}})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if summary.Seen != 1 || summary.Completed != 1 || summary.Retried != 0 || summary.Failed != 0 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	if service.scanCalls != 1 || service.scannedAttachmentID != "att_scan" {
		t.Fatalf("expected scan call for attachment, calls=%d id=%q", service.scanCalls, service.scannedAttachmentID)
	}
	updated := jobs.updated[0]
	if updated.Status != "completed" || updated.Attempts != 1 || updated.LastError != "" {
		t.Fatalf("expected completed scan job update, got %#v", updated)
	}
}

func TestRunnerPassesContextToScanService(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	jobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_scan_context",
		Kind:      "scan",
		TargetID:  "att_scan_context",
		Status:    "pending",
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}
	service := &fakeCleanupService{}
	ctx := context.WithValue(context.Background(), scanContextKey{}, "scan-context")

	runner := NewRunner(jobs, service, Config{Now: func() time.Time { return now }, Logger: slog.Default(), Scanner: fakeScanner{}})
	if _, err := runner.RunOnce(ctx); err != nil {
		t.Fatalf("run once: %v", err)
	}
	if service.scanContext == nil || service.scanContext.Value(scanContextKey{}) != "scan-context" {
		t.Fatalf("expected scan context to reach service, got %#v", service.scanContext)
	}
}

func TestRunnerRetriesScanWhenScannerIsMissing(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	jobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_scan_missing",
		Kind:      "scan",
		TargetID:  "att_scan",
		Status:    "pending",
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}

	runner := NewRunner(jobs, &fakeCleanupService{}, Config{Now: func() time.Time { return now }, Logger: slog.Default()})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if summary.Seen != 1 || summary.Completed != 0 || summary.Retried != 1 || summary.Failed != 0 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	updated := jobs.updated[0]
	if updated.Status != "pending" || updated.Attempts != 1 || updated.LastError != "scanner is not configured" {
		t.Fatalf("expected retry scan job update, got %#v", updated)
	}
}

func TestRunnerSendsRunnableMail(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	mails := &fakeMailStore{runnable: []postgres.MailRecord{{
		ID:        "mail_verify",
		To:        "user@example.com",
		Subject:   "Verify",
		Body:      "Token",
		Status:    "queued",
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
	}}}
	sender := &fakeMailSender{}

	runner := NewRunnerWithMail(&fakeJobStore{}, mails, sender, &fakeCleanupService{}, Config{Now: func() time.Time { return now }, Logger: slog.Default()})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if summary.MailSeen != 1 || summary.MailSent != 1 || summary.MailRetried != 0 || summary.MailFailed != 0 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	if len(sender.sent) != 1 || sender.sent[0].to != "user@example.com" || sender.sent[0].subject != "Verify" {
		t.Fatalf("expected mail delivery, got %#v", sender.sent)
	}
	updated := mails.updated[0]
	if updated.Status != "sent" || updated.Attempts != 1 || updated.LastError != "" || updated.SentAt == nil || !updated.SentAt.Equal(now) {
		t.Fatalf("expected sent mail update, got %#v", updated)
	}
}

func TestRunnerRetriesFailedMailWithBackoff(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	mails := &fakeMailStore{runnable: []postgres.MailRecord{{
		ID:        "mail_retry",
		To:        "user@example.com",
		Subject:   "Verify",
		Body:      "Token",
		Status:    "queued",
		Attempts:  1,
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
	}}}
	sender := &fakeMailSender{err: errors.New("smtp unavailable")}

	runner := NewRunnerWithMail(&fakeJobStore{}, mails, sender, &fakeCleanupService{}, Config{Now: func() time.Time { return now }, Logger: slog.Default()})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if summary.MailSeen != 1 || summary.MailSent != 0 || summary.MailRetried != 1 || summary.MailFailed != 0 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	updated := mails.updated[0]
	if updated.Status != "queued" || updated.Attempts != 2 || updated.LastError != "smtp unavailable" {
		t.Fatalf("expected retry mail update, got %#v", updated)
	}
	if !updated.RunAfter.Equal(now.Add(2 * time.Minute)) {
		t.Fatalf("expected second-attempt mail backoff, got %s", updated.RunAfter)
	}
}

func TestRunnerMarksMailFailedAfterMaxAttempts(t *testing.T) {
	now := time.Date(2026, 5, 25, 10, 0, 0, 0, time.UTC)
	mails := &fakeMailStore{runnable: []postgres.MailRecord{{
		ID:        "mail_failed",
		To:        "user@example.com",
		Subject:   "Verify",
		Body:      "Token",
		Status:    "queued",
		Attempts:  4,
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
	}}}
	sender := &fakeMailSender{err: errors.New("smtp unavailable")}

	runner := NewRunnerWithMail(&fakeJobStore{}, mails, sender, &fakeCleanupService{}, Config{Now: func() time.Time { return now }, MaxAttempts: 5, Logger: slog.Default()})
	summary, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if summary.MailSeen != 1 || summary.MailSent != 0 || summary.MailRetried != 0 || summary.MailFailed != 1 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	updated := mails.updated[0]
	if updated.Status != "failed" || updated.Attempts != 5 || updated.LastError != "smtp unavailable" || !updated.RunAfter.Equal(now) {
		t.Fatalf("expected failed mail update, got %#v", updated)
	}
}

type fakeCleanupService struct {
	cleanupCalls        int
	billingCalls        int
	scheduledDeletions  int
	scheduledDeleted    int
	scanCalls           int
	scannedAttachmentID string
	scanContext         context.Context
	err                 error
	scanErr             error
	burnSweepCalls      int
	burnDestroyed       int
	burnSweepErr        error
}

func (s *fakeCleanupService) RunScheduledAccountDeletionsWithContext(_ context.Context) (int, error) {
	s.scheduledDeletions++
	if s.err != nil {
		return 0, s.err
	}
	return s.scheduledDeleted, nil
}

func (s *fakeCleanupService) RunTransferBurnSweepWithContext(_ context.Context) (int, error) {
	s.burnSweepCalls++
	if s.burnSweepErr != nil {
		return 0, s.burnSweepErr
	}
	return s.burnDestroyed, nil
}

func (s *fakeCleanupService) RunCleanupWithContext(_ context.Context, _ string) (map[string]int, error) {
	s.cleanupCalls++
	if s.err != nil {
		return nil, s.err
	}
	return map[string]int{"expired": 1}, nil
}

func (s *fakeCleanupService) RunBillingReconciliationWithContext(_ context.Context, _ string) (map[string]int, error) {
	s.billingCalls++
	if s.err != nil {
		return nil, s.err
	}
	return map[string]int{"expiredOrders": 1}, nil
}

func (s *fakeCleanupService) RunAttachmentScan(_ app.Scanner, attachmentID string) error {
	return s.RunAttachmentScanWithContext(context.Background(), nil, attachmentID)
}

func (s *fakeCleanupService) RunAttachmentScanWithContext(ctx context.Context, _ app.Scanner, attachmentID string) error {
	s.scanCalls++
	s.scannedAttachmentID = attachmentID
	s.scanContext = ctx
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.scanErr
}

type scanContextKey struct{}

type fakeScanner struct{}

func (fakeScanner) Scan(_ context.Context, _ string, _ string, _ []byte) (app.ScanResult, error) {
	return app.ScanResult{Status: "clean"}, nil
}

type fakeJobStore struct {
	runnable []postgres.JobRecord
	updated  []postgres.JobRecord
}

func (s *fakeJobStore) ClaimRunnableJobs(_ context.Context, workerID string, _ int, _ time.Time, leaseExpiresAt time.Time) ([]postgres.JobRecord, error) {
	claimed := append([]postgres.JobRecord(nil), s.runnable...)
	for i := range claimed {
		claimed[i].ClaimedBy = workerID
		claimed[i].LeaseExpiresAt = &leaseExpiresAt
	}
	return claimed, nil
}

func (s *fakeJobStore) UpdateJob(_ context.Context, job postgres.JobRecord) error {
	s.updated = append(s.updated, job)
	return nil
}

type fakeMailStore struct {
	runnable []postgres.MailRecord
	updated  []postgres.MailRecord
}

func (s *fakeMailStore) ClaimRunnableMail(_ context.Context, workerID string, _ int, _ time.Time, leaseExpiresAt time.Time) ([]postgres.MailRecord, error) {
	claimed := append([]postgres.MailRecord(nil), s.runnable...)
	for i := range claimed {
		claimed[i].ClaimedBy = workerID
		claimed[i].LeaseExpiresAt = &leaseExpiresAt
	}
	return claimed, nil
}

func (s *fakeMailStore) UpdateMail(_ context.Context, mail postgres.MailRecord) error {
	s.updated = append(s.updated, mail)
	return nil
}

type fakeMailSender struct {
	err  error
	sent []sentMail
}

type fakeHeartbeatStore struct {
	err     error
	records []heartbeatRecord
}

type heartbeatRecord struct {
	workerID string
	seenAt   time.Time
}

func (s *fakeHeartbeatStore) RecordWorkerHeartbeat(_ context.Context, workerID string, seenAt time.Time) error {
	if s.err != nil {
		return s.err
	}
	s.records = append(s.records, heartbeatRecord{workerID: workerID, seenAt: seenAt})
	return nil
}

type sentMail struct {
	to      string
	subject string
	body    string
}

func (s *fakeMailSender) Send(_ context.Context, to string, subject string, body string) error {
	if s.err != nil {
		return s.err
	}
	s.sent = append(s.sent, sentMail{to: to, subject: subject, body: body})
	return nil
}

func TestRunnerLogsScanFailureDetailsAtInfoLevel(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	jobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_scan_fail",
		Kind:      "scan",
		TargetID:  "att_scan_fail",
		Status:    "pending",
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}
	service := &fakeCleanupService{scanErr: errors.New("connect clamav: connection refused")}

	runner := NewRunner(jobs, service, Config{
		Now:     func() time.Time { return now },
		Logger:  logger,
		Scanner: fakeScanner{},
	})
	if _, err := runner.RunOnce(context.Background()); err != nil {
		t.Fatalf("run once: %v", err)
	}
	logged := logBuf.String()
	if !strings.Contains(logged, "worker job retry scheduled") || !strings.Contains(logged, "connect clamav: connection refused") || !strings.Contains(logged, "att_scan_fail") {
		t.Fatalf("expected scan failure warning log with error details, got %q", logged)
	}
}

func TestRunnerRetriesDeadlineExceededAndReleasesShutdownCanceledJobs(t *testing.T) {
	now := time.Date(2026, 12, 6, 1, 0, 0, 0, time.UTC)
	timeoutJobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_scan_timeout",
		Kind:      "scan",
		TargetID:  "att_timeout",
		Status:    "pending",
		Attempts:  0,
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}
	timeoutRunner := NewRunner(timeoutJobs, &fakeCleanupService{scanErr: context.DeadlineExceeded}, Config{
		Now:         func() time.Time { return now },
		MaxAttempts: 5,
		Logger:      slog.Default(),
		Scanner:     fakeScanner{},
	})
	summary, err := timeoutRunner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once on timeout: %v", err)
	}
	if summary.Retried != 1 || summary.Failed != 0 {
		t.Fatalf("expected timeout to schedule retry instead of permanent failure, got %#v", summary)
	}
	if len(timeoutJobs.updated) != 1 || timeoutJobs.updated[0].Status != "pending" || timeoutJobs.updated[0].Attempts != 1 {
		t.Fatalf("expected pending retry update after timeout, got %#v", timeoutJobs.updated)
	}

	// Shutdown cancellation returns an in-flight job to pending without marking it permanently failed.
	shutdownCtx, cancel := context.WithCancel(context.Background())
	shutdownJobs := &fakeJobStore{runnable: []postgres.JobRecord{{
		ID:        "job_shutdown",
		Kind:      "scan",
		TargetID:  "att_shutdown",
		Status:    "pending",
		Attempts:  0,
		RunAfter:  now.Add(-time.Minute),
		CreatedAt: now.Add(-time.Minute),
		UpdatedAt: now.Add(-time.Minute),
	}}}
	cancelService := &cancelingScanService{cancel: cancel}
	shutdownRunner := NewRunner(shutdownJobs, cancelService, Config{
		Now:         func() time.Time { return now },
		MaxAttempts: 5,
		Logger:      slog.Default(),
		Scanner:     fakeScanner{},
	})
	shutdownSummary, err := shutdownRunner.RunOnce(shutdownCtx)
	if err != nil {
		t.Fatalf("run once on shutdown: %v", err)
	}
	if shutdownSummary.Failed != 0 {
		t.Fatalf("expected zero permanent failures on graceful shutdown, got %#v", shutdownSummary)
	}
	if len(shutdownJobs.updated) != 1 || shutdownJobs.updated[0].Status != "pending" || shutdownJobs.updated[0].Attempts != 0 {
		t.Fatalf("expected interrupted job returned to pending with attempts preserved, got %#v", shutdownJobs.updated)
	}
}

func TestRunnerExecutesScheduledMaintenanceOnInterval(t *testing.T) {
	now := time.Date(2026, 12, 6, 2, 0, 0, 0, time.UTC)
	svc := &fakeCleanupService{scheduledDeleted: 1}
	runner := NewRunner(&fakeJobStore{}, svc, Config{
		Now:                 func() time.Time { return now },
		MaintenanceInterval: 5 * time.Minute,
		Logger:              slog.Default(),
	})

	first, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	if first.AccountsDeleted != 1 || svc.scheduledDeletions != 1 || svc.cleanupCalls != 1 || svc.billingCalls != 1 {
		t.Fatalf("expected initial scheduled maintenance sweep, got summary=%#v svc=%#v", first, svc)
	}

	now = now.Add(2 * time.Minute)
	if _, err := runner.RunOnce(context.Background()); err != nil {
		t.Fatalf("second run before interval: %v", err)
	}
	if svc.scheduledDeletions != 1 || svc.cleanupCalls != 1 || svc.billingCalls != 1 {
		t.Fatalf("expected maintenance to wait for interval, got %#v", svc)
	}

	now = now.Add(3 * time.Minute)
	if _, err := runner.RunOnce(context.Background()); err != nil {
		t.Fatalf("third run at interval: %v", err)
	}
	if svc.scheduledDeletions != 2 || svc.cleanupCalls != 2 || svc.billingCalls != 2 {
		t.Fatalf("expected maintenance to run again after interval, got %#v", svc)
	}
}

type cancelingScanService struct {
	fakeCleanupService
	cancel context.CancelFunc
}

func (s *cancelingScanService) RunAttachmentScanWithContext(_ context.Context, _ app.Scanner, _ string) error {
	s.cancel()
	return context.Canceled
}
