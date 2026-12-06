package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"

	"pastebox/internal/config"
)

type RuntimeResourceSnapshot struct {
	CollectedAt              time.Time `json:"collectedAt"`
	CPUPercent               float64   `json:"cpuPercent"`
	MemoryUsedBytes          uint64    `json:"memoryUsedBytes"`
	MemoryTotalBytes         uint64    `json:"memoryTotalBytes"`
	MemoryPercent            float64   `json:"memoryPercent"`
	DiskUsedBytes            uint64    `json:"diskUsedBytes"`
	DiskTotalBytes           uint64    `json:"diskTotalBytes"`
	DiskPercent              float64   `json:"diskPercent"`
	ObjectStorageBytes       int64     `json:"objectStorageBytes"`
	ObjectStorageObjectCount int       `json:"objectStorageObjectCount"`
}

type WorkerHeartbeat struct {
	WorkerID   string    `json:"workerId"`
	LastSeenAt time.Time `json:"lastSeenAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type WorkerHeartbeatStore interface {
	LastWorkerHeartbeat(ctx context.Context) (WorkerHeartbeat, error)
}

type WorkerStatus struct {
	Status        string     `json:"status"`
	Online        bool       `json:"online"`
	WorkerID      string     `json:"workerId,omitempty"`
	LastSeenAt    *time.Time `json:"lastSeenAt,omitempty"`
	AgeSeconds    int64      `json:"ageSeconds"`
	MaxAgeSeconds int        `json:"maxAgeSeconds"`
	Message       string     `json:"message,omitempty"`
}

type ScannerHealthCheck func(ctx context.Context, cfg config.ScannerConfig) error

type RuntimePanel struct {
	Config      RuntimeConfig           `json:"config"`
	Resources   RuntimeResourceSnapshot `json:"resources"`
	Operational OperationalMetrics      `json:"operational"`
	Worker      WorkerStatus            `json:"worker"`
	Alerts      []AlertEvent            `json:"alerts"`
}

type ManualWorkItem struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	TargetID  string    `json:"targetId"`
	Status    string    `json:"status"`
	Risk      string    `json:"risk,omitempty"`
	Summary   string    `json:"summary"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type AlertSender interface {
	SendAlert(ctx context.Context, message string, silent bool) error
}

type AlertEvent struct {
	ID          string     `json:"id"`
	Fingerprint string     `json:"fingerprint"`
	Level       string     `json:"level"`
	Message     string     `json:"message"`
	Status      string     `json:"status"`
	LastError   string     `json:"lastError,omitempty"`
	SentAt      *time.Time `json:"sentAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type AlertEventStore interface {
	CreateAlertEvent(ctx context.Context, event AlertEvent) error
	UpdateAlertEvent(ctx context.Context, event AlertEvent) error
	ListAlertEvents(ctx context.Context, limit int) ([]AlertEvent, error)
}

type TurnstileVerifier interface {
	Verify(ctx context.Context, token string, remoteIP string) error
}

type turnstileVerifier struct {
	cfg    config.TurnstileConfig
	client *http.Client
}

func NewTurnstileVerifier(cfg config.Config) TurnstileVerifier {
	if cfg.AppEnv == "production" {
		cfg.Turnstile.VerifyURL = config.DefaultTurnstileVerifyURL
	}
	return &turnstileVerifier{
		cfg:    cfg.Turnstile,
		client: newSensitiveHTTPClient(5 * time.Second),
	}
}

func (v *turnstileVerifier) Verify(ctx context.Context, token string, remoteIP string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return E(http.StatusForbidden, "turnstile_required", "Turnstile token is required")
	}
	if len(token) > 2048 {
		return E(http.StatusForbidden, "turnstile_invalid", "Turnstile token is invalid")
	}
	secret := strings.TrimSpace(v.cfg.SecretKey)
	if secret == "" {
		return E(http.StatusServiceUnavailable, "turnstile_not_configured", "Turnstile secret is not configured")
	}
	verifyURL := strings.TrimSpace(v.cfg.VerifyURL)
	if verifyURL == "" {
		verifyURL = config.DefaultTurnstileVerifyURL
	}
	payload := map[string]string{"secret": secret, "response": token}
	if ip := strings.TrimSpace(remoteIP); ip != "" && net.ParseIP(ip) != nil {
		payload["remoteip"] = ip
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, verifyURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := v.client.Do(req)
	if err != nil {
		return E(http.StatusGatewayTimeout, "turnstile_timeout", "Turnstile verification timed out")
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil {
		return err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return E(http.StatusForbidden, "turnstile_failed", "Turnstile verification failed")
	}
	var decoded struct {
		Success    bool     `json:"success"`
		ErrorCodes []string `json:"error-codes"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return E(http.StatusForbidden, "turnstile_failed", "Turnstile verification failed")
	}
	if !decoded.Success {
		code := "turnstile_failed"
		for _, item := range decoded.ErrorCodes {
			if item == "timeout-or-duplicate" {
				code = "turnstile_timeout_or_duplicate"
				break
			}
		}
		return E(http.StatusForbidden, code, "Turnstile verification failed")
	}
	return nil
}

type TelegramSender struct {
	cfg    config.TelegramConfig
	client *http.Client
}

func NewTelegramSender(cfg config.Config) AlertSender {
	if cfg.AppEnv == "production" {
		cfg.Telegram.APIBaseURL = config.DefaultTelegramAPIBaseURL
	}
	return &TelegramSender{cfg: cfg.Telegram, client: newSensitiveHTTPClient(10 * time.Second)}
}

func (s *TelegramSender) SendAlert(ctx context.Context, message string, silent bool) error {
	token := strings.TrimSpace(s.cfg.BotToken)
	chatID := strings.TrimSpace(s.cfg.ChatID)
	if token == "" || chatID == "" {
		return E(http.StatusServiceUnavailable, "telegram_not_configured", "Telegram bot token and chat ID are required")
	}
	base := strings.TrimRight(strings.TrimSpace(s.cfg.APIBaseURL), "/")
	if base == "" {
		base = config.DefaultTelegramAPIBaseURL
	}
	payload := map[string]any{
		"chat_id":              chatID,
		"text":                 sanitizeAlertMessage(message, token),
		"disable_notification": silent,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/bot"+token+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("telegram sendMessage returned HTTP %d", res.StatusCode)
	}
	return nil
}

func newSensitiveHTTPClient(timeout time.Duration) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func defaultRuntimeResourceSnapshot() RuntimeResourceSnapshot {
	now := time.Now().UTC()
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	totalMemory := mem.Sys
	if totalMemory == 0 {
		totalMemory = mem.Alloc
	}
	var stat syscall.Statfs_t
	diskTotal := uint64(0)
	diskUsed := uint64(0)
	if err := syscall.Statfs(".", &stat); err == nil {
		diskTotal = stat.Blocks * uint64(stat.Bsize)
		diskFree := stat.Bavail * uint64(stat.Bsize)
		if diskTotal >= diskFree {
			diskUsed = diskTotal - diskFree
		}
	}
	return RuntimeResourceSnapshot{
		CollectedAt:      now,
		CPUPercent:       0,
		MemoryUsedBytes:  mem.Alloc,
		MemoryTotalBytes: totalMemory,
		MemoryPercent:    percentFloat(float64(mem.Alloc), float64(totalMemory)),
		DiskUsedBytes:    diskUsed,
		DiskTotalBytes:   diskTotal,
		DiskPercent:      percentFloat(float64(diskUsed), float64(diskTotal)),
	}
}

func percentFloat(value float64, total float64) float64 {
	if total <= 0 || value <= 0 {
		return 0
	}
	return math.Round((value/total)*1000) / 10
}

func (s *Service) AdminProviderTestWithContext(ctx context.Context, actorID string, provider string) (RuntimeConfig, error) {
	s.configWriteMu.Lock()
	defer s.configWriteMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.requireAdminLocked(ctx, actorID); err != nil {
		return RuntimeConfig{}, err
	}
	provider = normalizeProvider(provider)
	if provider == "clamav" {
		provider = "scanner"
	}
	next := cloneRuntimeConfig(s.runtimeConfig)
	status := "ok"
	switch provider {
	case "mailer":
		if strings.TrimSpace(s.cfg.MailerProvider) == "smtp" && (strings.TrimSpace(s.cfg.SMTP.Host) == "" || strings.TrimSpace(s.cfg.SMTP.FromEmail) == "") {
			status = "missing_smtp_config"
		}
	case "scanner":
		scannerCfg := s.cfg.Scanner
		if strings.EqualFold(strings.TrimSpace(scannerCfg.Provider), "clamav") {
			if strings.TrimSpace(scannerCfg.ClamAV.Addr) == "" {
				status = "missing_clamav_config"
			} else {
				check := s.scannerHealthCheck
				if check == nil {
					check = defaultScannerHealthCheck
				}
				s.mu.Unlock()
				checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				err := check(checkCtx, scannerCfg)
				cancel()
				s.mu.Lock()
				if err != nil {
					status = "clamav_unreachable"
				}
			}
		}
	case "google":
		if strings.TrimSpace(s.cfg.GoogleOAuth.ClientID) == "" || strings.TrimSpace(s.cfg.GoogleOAuth.ClientSecret) == "" {
			status = "missing_google_oauth_config"
		}
	case "github":
		if strings.TrimSpace(s.cfg.GitHubOAuth.ClientID) == "" || strings.TrimSpace(s.cfg.GitHubOAuth.ClientSecret) == "" {
			status = "missing_github_oauth_config"
		}
	case "turnstile":
		if strings.TrimSpace(s.cfg.Turnstile.SecretKey) == "" {
			status = "missing_turnstile_secret"
		}
	case "telegram":
		if strings.TrimSpace(s.cfg.Telegram.BotToken) == "" || strings.TrimSpace(s.cfg.Telegram.ChatID) == "" {
			status = "missing_telegram_config"
		} else if s.alertSender != nil {
			sender := s.alertSender
			s.mu.Unlock()
			err := sender.SendAlert(ctx, "PasteBox Telegram provider test", true)
			s.mu.Lock()
			if err != nil {
				status = "send_failed"
			}
		}
	case "s3":
		if strings.TrimSpace(s.cfg.S3.Endpoint) == "" || strings.TrimSpace(s.cfg.S3.Bucket) == "" || strings.TrimSpace(s.cfg.S3.AccessKey) == "" || strings.TrimSpace(s.cfg.S3.SecretKey) == "" {
			status = "missing_s3_config"
		} else if healthStore, ok := s.objectStore.(interface{ Health(context.Context) error }); ok {
			s.mu.Unlock()
			checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := healthStore.Health(checkCtx)
			cancel()
			s.mu.Lock()
			if err != nil {
				status = "s3_unreachable"
			}
		}
	case "stripe":
		hasStripeCheckout := strings.TrimSpace(s.cfg.Stripe.CheckoutURLTemplate) != "" || strings.TrimSpace(s.cfg.Stripe.SecretKey) != ""
		if !s.cfg.StripeEnabled || strings.TrimSpace(s.cfg.Stripe.WebhookSecret) == "" || !hasStripeCheckout {
			status = "missing_stripe_config"
		}
	case "epusdt":
		hasEpusdtAPI := strings.TrimSpace(s.cfg.Epusdt.APIBaseURL) != ""
		hasEpusdtTemplate := strings.TrimSpace(s.cfg.Epusdt.CheckoutURLTemplate) != "" && strings.TrimSpace(s.cfg.Epusdt.Address) != ""
		if !s.cfg.EpusdtEnabled || strings.TrimSpace(s.cfg.Epusdt.PID) == "" || strings.TrimSpace(s.cfg.Epusdt.SecretKey) == "" || (!hasEpusdtAPI && !hasEpusdtTemplate) {
			status = "missing_epusdt_config"
		}
	default:
		return RuntimeConfig{}, E(http.StatusBadRequest, "invalid_provider", "provider is not supported")
	}
	tests := providerTestStatuses(next.ProviderStatus)
	tests[provider] = status
	next.ProviderStatus = providerStatusFromConfig(s.cfg, tests)
	next.UpdatedAt = s.nextRuntimeConfigUpdatedAtLocked()
	audit := AuditLog{
		ID: s.newID("aud"), ActorID: actorID, Action: "admin.provider_test", Target: provider,
		Metadata: map[string]any{"status": status}, CreatedAt: next.UpdatedAt,
	}
	if err := s.commitRuntimeConfigLocked(ctx, next, s.managedSecrets, audit, false); err != nil {
		return RuntimeConfig{}, err
	}
	return cloneRuntimeConfig(s.runtimeConfig), nil
}

func defaultScannerHealthCheck(ctx context.Context, cfg config.ScannerConfig) error {
	addr := strings.TrimSpace(cfg.ClamAV.Addr)
	if addr == "" {
		return errors.New("clamav address is required")
	}
	timeout := time.Duration(cfg.ClamAV.Timeout) * time.Second
	if timeout <= 0 || timeout > 5*time.Second {
		timeout = 5 * time.Second
	}
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err := io.WriteString(conn, "zPING\x00"); err != nil {
		return err
	}
	reply, err := io.ReadAll(io.LimitReader(conn, 128))
	if err != nil {
		return err
	}
	if strings.Trim(string(reply), " \t\r\n\x00") != "PONG" {
		return fmt.Errorf("unexpected clamav ping response %q", strings.Trim(string(reply), " \t\r\n\x00"))
	}
	return nil
}

func (s *Service) AdminRuntimePanelWithContext(ctx context.Context, actorID string) (RuntimePanel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.requireAdminLocked(ctx, actorID); err != nil {
		return RuntimePanel{}, err
	}
	ops, err := s.operationalMetricsLocked(ctx)
	if err != nil {
		return RuntimePanel{}, err
	}
	workerStatus := s.workerStatusLocked(ctx)
	resources := s.resourceSnapshot()
	resources.ObjectStorageBytes, resources.ObjectStorageObjectCount = s.objectStorageUsageLocked()
	alerts := s.alertEventsNewestLocked(20)
	return RuntimePanel{Config: cloneRuntimeConfig(s.runtimeConfig), Resources: resources, Operational: ops, Worker: workerStatus, Alerts: alerts}, nil
}

func (s *Service) workerStatusLocked(ctx context.Context) WorkerStatus {
	maxAge := s.cfg.WorkerHeartbeatMaxAgeSeconds
	if maxAge <= 0 {
		maxAge = 120
	}
	store := s.workerHeartbeats
	if store == nil {
		return WorkerStatus{Status: "unknown", MaxAgeSeconds: maxAge}
	}
	s.mu.Unlock()
	heartbeat, err := store.LastWorkerHeartbeat(ctx)
	s.mu.Lock()
	if err != nil {
		if isStoreNotFound(err) {
			return WorkerStatus{Status: "missing", Online: false, MaxAgeSeconds: maxAge, Message: "worker heartbeat is missing"}
		}
		return WorkerStatus{Status: "unknown", Online: false, MaxAgeSeconds: maxAge, Message: err.Error()}
	}
	lastSeen := heartbeat.LastSeenAt.UTC()
	age := s.now().UTC().Sub(lastSeen)
	if age < 0 {
		age = 0
	}
	ageSeconds := int64(age.Seconds())
	if age > time.Duration(maxAge)*time.Second {
		return WorkerStatus{
			Status:        "stale",
			Online:        false,
			WorkerID:      heartbeat.WorkerID,
			LastSeenAt:    &lastSeen,
			AgeSeconds:    ageSeconds,
			MaxAgeSeconds: maxAge,
			Message:       fmt.Sprintf("worker heartbeat stale (%ds ago)", ageSeconds),
		}
	}
	return WorkerStatus{
		Status:        "ok",
		Online:        true,
		WorkerID:      heartbeat.WorkerID,
		LastSeenAt:    &lastSeen,
		AgeSeconds:    ageSeconds,
		MaxAgeSeconds: maxAge,
	}
}

func (s *Service) objectStorageUsageLocked() (int64, int) {
	objects := map[string]int64{}
	for _, attachment := range s.attachmentsByID {
		if attachment.ObjectKey == "" || attachment.Status == "deleted" {
			continue
		}
		objects[attachment.ObjectKey] = attachment.Size
	}
	var total int64
	for _, size := range objects {
		total += size
	}
	return total, len(objects)
}

func (s *Service) AdminManualWorkItemsWithContext(ctx context.Context, actorID string) ([]ManualWorkItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.requireAdminLocked(ctx, actorID); err != nil {
		return nil, err
	}
	if err := s.refreshQueueCachesLocked(ctx); err != nil {
		return nil, err
	}
	items := []ManualWorkItem{}
	for _, attachment := range s.attachmentsByID {
		if attachment.Status == "frozen" || attachment.ScanStatus == "malicious" || attachment.ScanStatus == "scan_failed" {
			items = append(items, ManualWorkItem{
				ID:        attachment.ID,
				Kind:      "attachment",
				TargetID:  attachment.ID,
				Status:    attachment.Status + "/" + attachment.ScanStatus,
				Risk:      attachment.Risk,
				Summary:   attachment.FileName,
				CreatedAt: attachment.CreatedAt,
				UpdatedAt: attachment.CreatedAt,
			})
		}
	}
	for _, job := range s.failedJobs {
		if job == nil {
			continue
		}
		items = append(items, ManualWorkItem{ID: job.ID, Kind: "failed_job", TargetID: job.TargetID, Status: job.Status, Risk: job.Error, Summary: job.Kind, CreatedAt: job.CreatedAt, UpdatedAt: job.UpdatedAt})
	}
	for _, job := range s.scanFailures {
		if job == nil {
			continue
		}
		items = append(items, ManualWorkItem{ID: job.ID, Kind: "scan_failure", TargetID: job.TargetID, Status: job.Status, Risk: job.Error, Summary: job.Kind, CreatedAt: job.CreatedAt, UpdatedAt: job.UpdatedAt})
	}
	failedMails, err := s.mailQueueItemsLocked(ctx, "failed", 100)
	if err != nil {
		return nil, err
	}
	for _, mail := range failedMails {
		updatedAt := mail.RunAfter
		if updatedAt.IsZero() {
			updatedAt = mail.CreatedAt
		}
		items = append(items, ManualWorkItem{ID: mail.ID, Kind: "failed_mail", TargetID: mail.ID, Status: mail.Status, Risk: mail.LastError, Summary: mail.Subject, CreatedAt: mail.CreatedAt, UpdatedAt: updatedAt})
	}
	for _, report := range s.reports {
		if report == nil || report.Status != "open" {
			continue
		}
		items = append(items, ManualWorkItem{ID: report.ID, Kind: "open_report", TargetID: report.Target, Status: report.Status, Summary: report.Reason, CreatedAt: report.CreatedAt, UpdatedAt: report.CreatedAt})
	}
	sortManualWorkItems(items)
	return items, nil
}

func sortManualWorkItems(items []ManualWorkItem) {
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
}

func (s *Service) verifyTurnstileLocked(ctx context.Context, token string, remoteIP string) error {
	now := s.now().UTC()
	for hash, seenAt := range s.turnstileTokenHashes {
		if now.Sub(seenAt) > 5*time.Minute {
			delete(s.turnstileTokenHashes, hash)
		}
	}
	hash := tokenHash(token)
	if _, exists := s.turnstileTokenHashes[hash]; exists {
		return E(http.StatusForbidden, "turnstile_timeout_or_duplicate", "Turnstile token was already used")
	}
	if s.turnstileVerifier == nil {
		return E(http.StatusServiceUnavailable, "turnstile_not_configured", "Turnstile verifier is not configured")
	}
	verifier := s.turnstileVerifier
	s.turnstileTokenHashes[hash] = now
	s.mu.Unlock()
	err := verifier.Verify(ctx, token, remoteIP)
	s.mu.Lock()
	if err != nil {
		delete(s.turnstileTokenHashes, hash)
		return err
	}
	return nil
}

func (s *Service) SetAlertSender(sender AlertSender) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alertSender = sender
}

func (s *Service) SetTurnstileVerifier(verifier TurnstileVerifier) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turnstileVerifier = verifier
	s.turnstileVerifierCustom = verifier != nil
}

func (s *Service) SetRuntimeResourceSnapshot(snapshot func() RuntimeResourceSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if snapshot == nil {
		s.resourceSnapshot = defaultRuntimeResourceSnapshot
		return
	}
	s.resourceSnapshot = snapshot
}

func (s *Service) loadAlertEvents(ctx context.Context) error {
	if s.alerts == nil {
		return nil
	}
	events, err := s.alerts.ListAlertEvents(ctx, 100)
	if err != nil {
		return fmt.Errorf("load alert events: %w", err)
	}
	s.alertEvents = s.alertEvents[:0]
	for _, event := range events {
		s.cacheAlertEventLocked(event)
	}
	return nil
}

func (s *Service) cacheAlertEventLocked(event AlertEvent) *AlertEvent {
	cached := event
	for i, existing := range s.alertEvents {
		if existing.ID == cached.ID {
			s.alertEvents[i] = &cached
			return &cached
		}
	}
	s.alertEvents = append(s.alertEvents, &cached)
	return &cached
}

func (s *Service) alertEventsNewestLocked(limit int) []AlertEvent {
	out := make([]AlertEvent, 0, len(s.alertEvents))
	for _, event := range s.alertEvents {
		out = append(out, *event)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func (s *Service) EvaluateRuntimeAlerts(ctx context.Context) ([]AlertEvent, error) {
	s.mu.Lock()
	cfg := s.runtimeConfig.Alerts
	if !cfg.Enabled {
		s.mu.Unlock()
		return nil, nil
	}
	resources := s.resourceSnapshot()
	resources.ObjectStorageBytes, resources.ObjectStorageObjectCount = s.objectStorageUsageLocked()
	ops, err := s.operationalMetricsLocked(ctx)
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}
	now := s.now().UTC()
	alerts := s.buildRuntimeAlertsLocked(cfg, resources, ops, now)
	sender := s.alertSender
	if sender == nil && cfg.TelegramEnabled {
		sender = NewTelegramSender(s.cfg)
	}
	s.mu.Unlock()

	for i := range alerts {
		event := alerts[i]
		sendErr := error(nil)
		if cfg.TelegramEnabled {
			if sender == nil {
				sendErr = E(http.StatusServiceUnavailable, "telegram_not_configured", "Telegram sender is not configured")
			} else {
				sendErr = sender.SendAlert(ctx, event.Message, cfg.Silent)
			}
		}
		s.mu.Lock()
		if sendErr != nil {
			event.Status = "failed"
			event.LastError = sanitizeAlertMessage(sendErr.Error(), managedSecretValues(s.managedSecrets)...)
		} else if cfg.TelegramEnabled {
			event.Status = "sent"
			sentAt := s.now().UTC()
			event.SentAt = &sentAt
			event.UpdatedAt = sentAt
		} else {
			event.Status = "suppressed"
		}
		if err := s.saveAlertEventLocked(ctx, event); err != nil {
			s.mu.Unlock()
			return nil, err
		}
		alerts[i] = event
		s.mu.Unlock()
	}
	return alerts, nil
}

func (s *Service) buildRuntimeAlertsLocked(cfg AlertConfig, resources RuntimeResourceSnapshot, ops OperationalMetrics, now time.Time) []AlertEvent {
	type candidate struct {
		fingerprint string
		message     string
		active      bool
	}
	candidates := []candidate{
		{"cpu_high", fmt.Sprintf("PasteBox CPU usage high: %.1f%%", resources.CPUPercent), resources.CPUPercent >= cfg.CPUPercentThreshold},
		{"memory_high", fmt.Sprintf("PasteBox memory usage high: %.1f%%", resources.MemoryPercent), resources.MemoryPercent >= cfg.MemoryPercentThreshold},
		{"disk_high", fmt.Sprintf("PasteBox disk usage high: %.1f%%", resources.DiskPercent), resources.DiskPercent >= cfg.DiskPercentThreshold},
		{"object_storage_high", fmt.Sprintf("PasteBox object storage usage high: %d bytes", resources.ObjectStorageBytes), cfg.ObjectStorageBytesThreshold > 0 && resources.ObjectStorageBytes >= cfg.ObjectStorageBytesThreshold},
		{"scan_failures_high", fmt.Sprintf("PasteBox scan failure queue depth: %d", ops.ScanFailureDepth), cfg.ScanFailureDepthThreshold > 0 && ops.ScanFailureDepth >= cfg.ScanFailureDepthThreshold},
		{"failed_jobs_high", fmt.Sprintf("PasteBox failed job depth: %d", ops.FailedJobDepth), cfg.FailedJobDepthThreshold > 0 && ops.FailedJobDepth >= cfg.FailedJobDepthThreshold},
		{"failed_mails_high", fmt.Sprintf("PasteBox failed mail depth: %d", ops.MailFailedDepth), cfg.MailFailedDepthThreshold > 0 && ops.MailFailedDepth >= cfg.MailFailedDepthThreshold},
		{"reports_open_high", fmt.Sprintf("PasteBox open report count: %d", ops.ReportsOpen), cfg.ReportsOpenThreshold > 0 && ops.ReportsOpen >= cfg.ReportsOpenThreshold},
	}
	out := []AlertEvent{}
	for _, item := range candidates {
		if !item.active || s.alertInCooldownLocked(item.fingerprint, now, time.Duration(cfg.CooldownSeconds)*time.Second) {
			continue
		}
		out = append(out, AlertEvent{
			ID:          s.newID("alrt"),
			Fingerprint: item.fingerprint,
			Level:       "warning",
			Message:     sanitizeAlertMessage(item.message, managedSecretValues(s.managedSecrets)...),
			Status:      "pending",
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}
	return out
}

func (s *Service) alertInCooldownLocked(fingerprint string, now time.Time, cooldown time.Duration) bool {
	if cooldown <= 0 {
		return false
	}
	for _, event := range s.alertEvents {
		if event == nil || event.Fingerprint != fingerprint {
			continue
		}
		if now.Sub(event.UpdatedAt) < cooldown {
			return true
		}
	}
	return false
}

func (s *Service) saveAlertEventLocked(ctx context.Context, event AlertEvent) error {
	if event.UpdatedAt.IsZero() {
		event.UpdatedAt = s.now().UTC()
	}
	if s.alerts != nil {
		if _, exists := s.alertEventByIDLocked(event.ID); exists {
			s.mu.Unlock()
			err := s.alerts.UpdateAlertEvent(ctx, event)
			s.mu.Lock()
			if err != nil {
				return err
			}
		} else {
			s.mu.Unlock()
			err := s.alerts.CreateAlertEvent(ctx, event)
			s.mu.Lock()
			if err != nil {
				return err
			}
		}
	}
	s.cacheAlertEventLocked(event)
	return nil
}

func (s *Service) alertEventByIDLocked(id string) (*AlertEvent, bool) {
	for _, event := range s.alertEvents {
		if event != nil && event.ID == id {
			return event, true
		}
	}
	return nil, false
}

func (s *Service) AdminSendTestAlertWithContext(ctx context.Context, actorID string, message string) (AlertEvent, error) {
	s.mu.Lock()
	if err := s.requireAdminLocked(ctx, actorID); err != nil {
		s.mu.Unlock()
		return AlertEvent{}, err
	}
	message = strings.TrimSpace(message)
	if message == "" {
		message = "PasteBox Telegram alert test"
	}
	cfg := s.runtimeConfig.Alerts
	sender := s.alertSender
	if sender == nil {
		sender = NewTelegramSender(s.cfg)
	}
	now := s.now().UTC()
	event := AlertEvent{ID: s.newID("alrt"), Fingerprint: "manual_test", Level: "info", Message: sanitizeAlertMessage(message, managedSecretValues(s.managedSecrets)...), Status: "pending", CreatedAt: now, UpdatedAt: now}
	s.mu.Unlock()

	err := sender.SendAlert(ctx, event.Message, cfg.Silent)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		event.Status = "failed"
		event.LastError = sanitizeAlertMessage(err.Error(), managedSecretValues(s.managedSecrets)...)
	} else {
		event.Status = "sent"
		sentAt := s.now().UTC()
		event.SentAt = &sentAt
		event.UpdatedAt = sentAt
	}
	if saveErr := s.saveAlertEventLocked(ctx, event); saveErr != nil {
		return AlertEvent{}, saveErr
	}
	if auditErr := s.auditLocked(ctx, actorID, "admin.alert_test", event.ID, map[string]any{"status": event.Status}); auditErr != nil {
		return AlertEvent{}, auditErr
	}
	return event, nil
}

func managedSecretValues(secrets config.ManagedSecrets) []string {
	return []string{
		secrets.S3AccessKey,
		secrets.S3SecretKey,
		secrets.GoogleClientSecret,
		secrets.GitHubClientSecret,
		secrets.TurnstileSecretKey,
		secrets.TelegramBotToken,
		secrets.SMTPPassword,
		secrets.StripeSecretKey,
		secrets.StripeWebhookSecret,
		secrets.EpusdtSecretKey,
	}
}

func sanitizeAlertMessage(message string, managedSecrets ...string) string {
	message = strings.TrimSpace(message)
	if len(message) > 1000 {
		message = message[:1000]
	}
	secrets := append([]string{
		os.Getenv("PASTEBOX_TELEGRAM_BOT_TOKEN"),
		os.Getenv("PASTEBOX_SMTP_PASSWORD"),
		os.Getenv("PASTEBOX_GOOGLE_OAUTH_CLIENT_SECRET"),
		os.Getenv("PASTEBOX_TURNSTILE_SECRET_KEY"),
	}, managedSecrets...)
	for _, secret := range secrets {
		secret = strings.TrimSpace(secret)
		if secret != "" {
			message = strings.ReplaceAll(message, secret, "[redacted]")
		}
	}
	return message
}

func (s *Service) AdminAlertEventsWithContext(ctx context.Context, actorID string) ([]AlertEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.requireAdminLocked(ctx, actorID); err != nil {
		return nil, err
	}
	return s.alertEventsNewestLocked(100), nil
}

func (s *Service) AdminAlertEvents(actorID string) ([]AlertEvent, error) {
	return s.AdminAlertEventsWithContext(context.Background(), actorID)
}

func (s *Service) AdminSendTestAlert(actorID string, message string) (AlertEvent, error) {
	return s.AdminSendTestAlertWithContext(context.Background(), actorID, message)
}

func (s *Service) AdminManualWorkItems(actorID string) ([]ManualWorkItem, error) {
	return s.AdminManualWorkItemsWithContext(context.Background(), actorID)
}

func (s *Service) AdminRuntimePanel(actorID string) (RuntimePanel, error) {
	return s.AdminRuntimePanelWithContext(context.Background(), actorID)
}

func (s *Service) AdminProviderTest(actorID string, provider string) (RuntimeConfig, error) {
	return s.AdminProviderTestWithContext(context.Background(), actorID, provider)
}
