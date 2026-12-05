package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"pastebox/internal/app"
	"pastebox/internal/postgres"
)

type Service interface {
	RunCleanupWithContext(ctx context.Context, actorID string) (map[string]int, error)
	RunBillingReconciliationWithContext(ctx context.Context, actorID string) (map[string]int, error)
	RunAttachmentScanWithContext(ctx context.Context, scanner app.Scanner, attachmentID string) error
	// RunTransferBurnSweepWithContext destroys the burn-after-reading sends
	// that are due. The worker runs it on every poll, so a send whose last
	// session expired — or whose lifetime ran out — is still destroyed when
	// nobody touches it again.
	RunTransferBurnSweepWithContext(ctx context.Context) (int, error)
}

type JobStore interface {
	ClaimRunnableJobs(ctx context.Context, workerID string, limit int, now time.Time, leaseExpiresAt time.Time) ([]postgres.JobRecord, error)
	UpdateJob(ctx context.Context, job postgres.JobRecord) error
}

type MailStore interface {
	ClaimRunnableMail(ctx context.Context, workerID string, limit int, now time.Time, leaseExpiresAt time.Time) ([]postgres.MailRecord, error)
	UpdateMail(ctx context.Context, mail postgres.MailRecord) error
}

type MailSender interface {
	Send(ctx context.Context, to string, subject string, body string) error
}

type HeartbeatStore interface {
	RecordWorkerHeartbeat(ctx context.Context, workerID string, seenAt time.Time) error
}

type ScheduledAccountDeletionService interface {
	RunScheduledAccountDeletionsWithContext(ctx context.Context) (int, error)
}

type Config struct {
	BatchSize           int
	MaxAttempts         int
	PollInterval        time.Duration
	LeaseDuration       time.Duration
	MaintenanceInterval time.Duration
	Now                 func() time.Time
	Logger              *slog.Logger
	Scanner             app.Scanner
	WorkerID            string
	Heartbeats          HeartbeatStore
}

type Summary struct {
	Seen            int
	Completed       int
	Retried         int
	Failed          int
	MailSeen        int
	MailSent        int
	MailRetried     int
	MailFailed      int
	AccountsDeleted int
	// Destroyed counts the burn-after-reading sends this run destroyed. A
	// failure here is reported on the sweep itself, not as a job failure,
	// because the next poll retries it.
	Destroyed int
}

type Runner struct {
	jobs              JobStore
	mails             MailStore
	mailSender        MailSender
	service           Service
	cfg               Config
	nextMaintenanceAt time.Time
}

func NewRunner(jobs JobStore, service Service, cfg Config) *Runner {
	return NewRunnerWithMail(jobs, nil, nil, service, cfg)
}

func NewRunnerWithMail(jobs JobStore, mails MailStore, mailSender MailSender, service Service, cfg Config) *Runner {
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 25
	}
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 5
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 3 * time.Second
	}
	if cfg.LeaseDuration <= 0 {
		cfg.LeaseDuration = 15 * time.Minute
	}
	if cfg.Now == nil {
		cfg.Now = func() time.Time { return time.Now().UTC() }
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	return &Runner{jobs: jobs, mails: mails, mailSender: mailSender, service: service, cfg: cfg}
}

func (r *Runner) Run(ctx context.Context) error {
	for {
		summary, err := r.RunOnce(ctx)
		if err != nil {
			return err
		}
		if summary.Seen > 0 || summary.MailSeen > 0 || summary.Destroyed > 0 {
			r.cfg.Logger.Info(
				"worker batch processed",
				"seen", summary.Seen,
				"completed", summary.Completed,
				"retried", summary.Retried,
				"failed", summary.Failed,
				"mailSeen", summary.MailSeen,
				"mailSent", summary.MailSent,
				"mailRetried", summary.MailRetried,
				"mailFailed", summary.MailFailed,
				"destroyed", summary.Destroyed,
			)
		}

		timer := time.NewTimer(r.cfg.PollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

func (r *Runner) RunOnce(ctx context.Context) (Summary, error) {
	now := r.cfg.Now().UTC()
	if err := r.recordHeartbeat(ctx, now); err != nil {
		return Summary{}, err
	}
	lastHeartbeat := now
	summary := Summary{}
	// A sweep failure must not stop the worker: the next poll retries it, and
	// every send it already destroyed stays refused meanwhile.
	if destroyed, err := r.runTransferBurnSweep(ctx); err != nil {
		r.cfg.Logger.Warn("transfer burn sweep failed", "error", err)
	} else {
		summary.Destroyed = destroyed
	}
	if r.cfg.MaintenanceInterval > 0 && (r.nextMaintenanceAt.IsZero() || !now.Before(r.nextMaintenanceAt)) {
		deletedAccounts := r.runScheduledMaintenance(ctx)
		summary.AccountsDeleted = deletedAccounts
		r.nextMaintenanceAt = r.cfg.Now().UTC().Add(r.cfg.MaintenanceInterval)
	}
	if err := ctx.Err(); err != nil {
		return summary, nil
	}
	workerID := r.workerID()
	jobs, err := r.jobs.ClaimRunnableJobs(ctx, workerID, r.cfg.BatchSize, now, now.Add(r.cfg.LeaseDuration))
	if err != nil {
		return Summary{}, fmt.Errorf("claim runnable jobs: %w", err)
	}
	r.cfg.Logger.Debug("worker jobs polled", "count", len(jobs), "batch_size", r.cfg.BatchSize)

	summary.Seen = len(jobs)
	for _, job := range jobs {
		if ctx.Err() != nil {
			_ = r.releaseInterruptedJob(ctx, job)
			continue
		}
		if cur := r.cfg.Now().UTC(); cur.Sub(lastHeartbeat) >= 15*time.Second {
			if err := r.recordHeartbeat(ctx, cur); err == nil {
				lastHeartbeat = cur
			}
		}
		r.cfg.Logger.Debug("worker job started", "jobId", job.ID, "kind", job.Kind, "targetId", job.TargetID, "attempts", job.Attempts)
		if err := r.handleJob(ctx, job); err != nil {
			if ctx.Err() != nil && errors.Is(err, context.Canceled) {
				if releaseErr := r.releaseInterruptedJob(ctx, job); releaseErr != nil {
					return summary, releaseErr
				}
				r.cfg.Logger.Info("worker job interrupted by shutdown; returned to pending", "jobId", job.ID, "kind", job.Kind, "targetId", job.TargetID)
				continue
			}
			permanent, updateErr := r.markJobFailedOrRetry(ctx, job, err)
			if updateErr != nil {
				return summary, updateErr
			}
			if permanent {
				r.cfg.Logger.Error("worker job failed permanently", "jobId", job.ID, "kind", job.Kind, "targetId", job.TargetID, "attempts", job.Attempts+1, "error", err)
				summary.Failed++
			} else {
				r.cfg.Logger.Warn("worker job retry scheduled", "jobId", job.ID, "kind", job.Kind, "targetId", job.TargetID, "attempts", job.Attempts+1, "error", err)
				summary.Retried++
			}
			continue
		}
		if err := r.markJobCompleted(ctx, job); err != nil {
			return summary, err
		}
		r.cfg.Logger.Debug("worker job completed", "jobId", job.ID, "kind", job.Kind, "targetId", job.TargetID, "attempts", job.Attempts+1)
		summary.Completed++
	}
	if r.mails == nil || r.mailSender == nil || ctx.Err() != nil {
		if summary.Seen > 0 && ctx.Err() == nil {
			if err := r.recordHeartbeat(ctx, r.cfg.Now().UTC()); err != nil {
				return summary, err
			}
		}
		return summary, nil
	}
	mailClaimedAt := r.cfg.Now().UTC()
	mails, err := r.mails.ClaimRunnableMail(ctx, workerID, r.cfg.BatchSize, mailClaimedAt, mailClaimedAt.Add(r.cfg.LeaseDuration))
	if err != nil {
		return summary, fmt.Errorf("claim runnable mail: %w", err)
	}
	r.cfg.Logger.Debug("worker mail polled", "count", len(mails), "batch_size", r.cfg.BatchSize)
	summary.MailSeen = len(mails)
	for _, mail := range mails {
		if ctx.Err() != nil {
			_ = r.releaseInterruptedMail(ctx, mail)
			continue
		}
		if cur := r.cfg.Now().UTC(); cur.Sub(lastHeartbeat) >= 15*time.Second {
			if err := r.recordHeartbeat(ctx, cur); err == nil {
				lastHeartbeat = cur
			}
		}
		r.cfg.Logger.Debug("worker mail started", "mailId", mail.ID, "attempts", mail.Attempts)
		if err := r.mailSender.Send(ctx, mail.To, mail.Subject, mail.Body); err != nil {
			if ctx.Err() != nil && errors.Is(err, context.Canceled) {
				if releaseErr := r.releaseInterruptedMail(ctx, mail); releaseErr != nil {
					return summary, releaseErr
				}
				r.cfg.Logger.Info("worker mail interrupted by shutdown; returned to queued", "mailId", mail.ID)
				continue
			}
			permanent, updateErr := r.markMailFailedOrRetry(ctx, mail, err)
			if updateErr != nil {
				return summary, updateErr
			}
			if permanent {
				r.cfg.Logger.Error("worker mail failed permanently", "mailId", mail.ID, "attempts", mail.Attempts+1, "error", err)
				summary.MailFailed++
			} else {
				r.cfg.Logger.Warn("worker mail retry scheduled", "mailId", mail.ID, "attempts", mail.Attempts+1, "error", err)
				summary.MailRetried++
			}
			continue
		}
		if err := r.markMailSent(ctx, mail); err != nil {
			return summary, err
		}
		r.cfg.Logger.Debug("worker mail sent", "mailId", mail.ID, "attempts", mail.Attempts+1)
		summary.MailSent++
	}
	if (summary.Seen > 0 || summary.MailSeen > 0) && ctx.Err() == nil {
		if err := r.recordHeartbeat(ctx, r.cfg.Now().UTC()); err != nil {
			return summary, err
		}
	}
	return summary, nil
}

func (r *Runner) runScheduledMaintenance(ctx context.Context) int {
	if r.service == nil || ctx.Err() != nil {
		return 0
	}
	deletedAccounts := 0
	if accountSvc, ok := r.service.(ScheduledAccountDeletionService); ok {
		deleted, err := accountSvc.RunScheduledAccountDeletionsWithContext(ctx)
		if err != nil {
			r.cfg.Logger.Warn("scheduled account deletion sweep failed", "error", err)
		} else if deleted > 0 {
			deletedAccounts = deleted
			r.cfg.Logger.Info("scheduled account deletions executed", "count", deleted)
		}
	}
	if _, err := r.service.RunCleanupWithContext(ctx, ""); err != nil {
		r.cfg.Logger.Warn("scheduled cleanup sweep failed", "error", err)
	}
	if _, err := r.service.RunBillingReconciliationWithContext(ctx, ""); err != nil {
		r.cfg.Logger.Warn("scheduled billing reconciliation failed", "error", err)
	}
	return deletedAccounts
}

func (r *Runner) recordHeartbeat(ctx context.Context, now time.Time) error {
	if r.cfg.Heartbeats == nil {
		return nil
	}
	workerID := r.workerID()
	if err := r.cfg.Heartbeats.RecordWorkerHeartbeat(ctx, workerID, now.UTC()); err != nil {
		return fmt.Errorf("record worker heartbeat: %w", err)
	}
	return nil
}

func (r *Runner) workerID() string {
	workerID := strings.TrimSpace(r.cfg.WorkerID)
	if workerID == "" {
		return "worker"
	}
	return workerID
}

// runTransferBurnSweep destroys the burn-after-reading sends that are due.
// Running it on every poll is what keeps destruction reliable without traffic:
// a session that simply expired, or a lifetime that ran out, still ends with
// the content marked for deletion and its cleanup job queued.
func (r *Runner) runTransferBurnSweep(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	destroyed, err := r.service.RunTransferBurnSweepWithContext(ctx)
	if err != nil {
		return 0, fmt.Errorf("transfer burn sweep: %w", err)
	}
	if destroyed > 0 {
		r.cfg.Logger.Info("burn-after-reading transfers destroyed", "count", destroyed)
	}
	return destroyed, nil
}

func (r *Runner) handleJob(ctx context.Context, job postgres.JobRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	switch job.Kind {
	case "billing_reconcile":
		_, err := r.service.RunBillingReconciliationWithContext(ctx, "")
		return err
	case "cleanup":
		_, err := r.service.RunCleanupWithContext(ctx, "")
		return err
	case "scan":
		if r.cfg.Scanner == nil {
			return errors.New("scanner is not configured")
		}
		return r.service.RunAttachmentScanWithContext(ctx, r.cfg.Scanner, job.TargetID)
	default:
		return fmt.Errorf("unsupported job kind %q", job.Kind)
	}
}

func (r *Runner) markJobCompleted(ctx context.Context, job postgres.JobRecord) error {
	now := r.cfg.Now().UTC()
	job.Status = "completed"
	job.Attempts++
	job.LastError = ""
	job.RunAfter = now
	job.UpdatedAt = now
	if err := r.jobs.UpdateJob(ctx, job); err != nil {
		return fmt.Errorf("mark job completed %s: %w", job.ID, err)
	}
	return nil
}

func (r *Runner) markJobFailedOrRetry(ctx context.Context, job postgres.JobRecord, cause error) (bool, error) {
	now := r.cfg.Now().UTC()
	job.Attempts++
	job.LastError = errorString(cause)
	job.UpdatedAt = now
	permanent := job.Attempts >= r.cfg.MaxAttempts
	if permanent {
		job.Status = "failed"
		job.RunAfter = now
	} else {
		job.Status = "pending"
		job.RunAfter = now.Add(retryBackoff(job.Attempts))
	}
	if err := r.jobs.UpdateJob(ctx, job); err != nil {
		return permanent, fmt.Errorf("mark job failed %s: %w", job.ID, err)
	}
	return permanent, nil
}

func (r *Runner) releaseInterruptedJob(ctx context.Context, job postgres.JobRecord) error {
	releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	now := r.cfg.Now().UTC()
	job.Status = "pending"
	job.RunAfter = now
	job.UpdatedAt = now
	if err := r.jobs.UpdateJob(releaseCtx, job); err != nil {
		return fmt.Errorf("release interrupted job %s: %w", job.ID, err)
	}
	return nil
}

func (r *Runner) markMailSent(ctx context.Context, mail postgres.MailRecord) error {
	now := r.cfg.Now().UTC()
	mail.Status = "sent"
	mail.Attempts++
	mail.LastError = ""
	mail.RunAfter = now
	mail.SentAt = &now
	if err := r.mails.UpdateMail(ctx, mail); err != nil {
		return fmt.Errorf("mark mail sent %s: %w", mail.ID, err)
	}
	return nil
}

func (r *Runner) markMailFailedOrRetry(ctx context.Context, mail postgres.MailRecord, cause error) (bool, error) {
	now := r.cfg.Now().UTC()
	mail.Attempts++
	mail.LastError = errorString(cause)
	mail.SentAt = nil
	permanent := mail.Attempts >= r.cfg.MaxAttempts
	if permanent {
		mail.Status = "failed"
		mail.RunAfter = now
	} else {
		mail.Status = "queued"
		mail.RunAfter = now.Add(retryBackoff(mail.Attempts))
	}
	if err := r.mails.UpdateMail(ctx, mail); err != nil {
		return permanent, fmt.Errorf("mark mail failed %s: %w", mail.ID, err)
	}
	return permanent, nil
}

func (r *Runner) releaseInterruptedMail(ctx context.Context, mail postgres.MailRecord) error {
	releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	now := r.cfg.Now().UTC()
	mail.Status = "queued"
	mail.RunAfter = now
	mail.SentAt = nil
	if err := r.mails.UpdateMail(releaseCtx, mail); err != nil {
		return fmt.Errorf("release interrupted mail %s: %w", mail.ID, err)
	}
	return nil
}

func retryBackoff(attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	delay := time.Minute
	for i := 1; i < attempts && delay < 30*time.Minute; i++ {
		delay *= 2
	}
	if delay > 30*time.Minute {
		return 30 * time.Minute
	}
	return delay
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	message := err.Error()
	const maxLen = 500
	if len(message) > maxLen {
		return message[:maxLen]
	}
	return message
}
