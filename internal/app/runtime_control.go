package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"pastebox/internal/config"
	"pastebox/internal/plans"
)

const (
	RuntimeLogLevelDebug = "debug"
	RuntimeLogLevelInfo  = "info"
	RuntimeLogLevelWarn  = "warn"
	RuntimeLogLevelError = "error"

	runtimeConfigID  = "default"
	guestEmailDomain = "guest.localhost"
)

type RuntimeConfig struct {
	ID             string                 `json:"id"`
	LogLevel       string                 `json:"logLevel"`
	PricingHidden  bool                   `json:"pricingHidden"`
	GuestUploads   GuestUploadConfig      `json:"guestUploads"`
	Registration   RegistrationConfig     `json:"registration"`
	RateLimits     RuntimeRateLimitConfig `json:"rateLimits"`
	Limits         LimitConfig            `json:"limits"`
	ProviderStatus ProviderStatus         `json:"providerStatus"`
	Alerts         AlertConfig            `json:"alerts"`
	Managed        config.ManagedConfig   `json:"managed"`
	UpdatedAt      time.Time              `json:"updatedAt"`
}

type GuestUploadConfig struct {
	Enabled                  bool  `json:"enabled"`
	RequireTurnstile         bool  `json:"requireTurnstile"`
	RetentionSeconds         int64 `json:"retentionSeconds"`
	ActivePasteLimit         int   `json:"activePasteLimit"`
	ActiveStorageBytes       int64 `json:"activeStorageBytes"`
	SingleTextBytes          int64 `json:"singleTextBytes"`
	SingleFileBytes          int64 `json:"singleFileBytes"`
	SinglePasteBytes         int64 `json:"singlePasteBytes"`
	AttachmentsPerPasteLimit int   `json:"attachmentsPerPasteLimit"`
	DailyUploadBytes         int64 `json:"dailyUploadBytes"`
	DailyShareDownloadBytes  int64 `json:"dailyShareDownloadBytes"`
	ShareDownloadsEnabled    bool  `json:"shareDownloadsEnabled"`
}

type LimitConfig struct {
	FreePlanID  string   `json:"freePlanId"`
	PaidPlanIDs []string `json:"paidPlanIds"`
}

type RegistrationConfig struct {
	AllowedDomains           []string `json:"allowedDomains"`
	RequireEmailVerification bool     `json:"requireEmailVerification"`
	RequireTurnstile         bool     `json:"requireTurnstile"`
	TurnstileSiteKey         string   `json:"turnstileSiteKey,omitempty"`
}

type RuntimeRateLimitConfig struct {
	Enabled                bool `json:"enabled"`
	WindowSeconds          int  `json:"windowSeconds"`
	EmailVerificationLimit int  `json:"emailVerificationLimit"`
	RegisterLimit          int  `json:"registerLimit"`
	LoginLimit             int  `json:"loginLimit"`
	WriteLimit             int  `json:"writeLimit"`
	UploadLimit            int  `json:"uploadLimit"`
	ShareCreateLimit       int  `json:"shareCreateLimit"`
	ShareAccessLimit       int  `json:"shareAccessLimit"`
	DownloadLimit          int  `json:"downloadLimit"`
	WebhookLimit           int  `json:"webhookLimit"`
}

type ProviderStatus struct {
	Mailer    ProviderConfigStatus `json:"mailer"`
	Scanner   ProviderConfigStatus `json:"scanner"`
	Google    ProviderConfigStatus `json:"google"`
	GitHub    ProviderConfigStatus `json:"github"`
	Turnstile ProviderConfigStatus `json:"turnstile"`
	Telegram  ProviderConfigStatus `json:"telegram"`
	S3        ProviderConfigStatus `json:"s3"`
	Stripe    ProviderConfigStatus `json:"stripe"`
	Epusdt    ProviderConfigStatus `json:"epusdt"`
}

type ProviderConfigStatus struct {
	Provider        string            `json:"provider"`
	Configured      bool              `json:"configured"`
	SecretManaged   bool              `json:"secretManaged"`
	RequiredEnv     []string          `json:"requiredEnv"`
	MissingEnv      []string          `json:"missingEnv"`
	NonSensitive    map[string]string `json:"nonSensitive,omitempty"`
	LastTestStatus  string            `json:"lastTestStatus,omitempty"`
	LastTestMessage string            `json:"lastTestMessage,omitempty"`
}

type AlertConfig struct {
	Enabled                     bool    `json:"enabled"`
	TelegramEnabled             bool    `json:"telegramEnabled"`
	Silent                      bool    `json:"silent"`
	CooldownSeconds             int64   `json:"cooldownSeconds"`
	CPUPercentThreshold         float64 `json:"cpuPercentThreshold"`
	MemoryPercentThreshold      float64 `json:"memoryPercentThreshold"`
	DiskPercentThreshold        float64 `json:"diskPercentThreshold"`
	ObjectStorageBytesThreshold int64   `json:"objectStorageBytesThreshold"`
	ScanFailureDepthThreshold   int     `json:"scanFailureDepthThreshold"`
	FailedJobDepthThreshold     int     `json:"failedJobDepthThreshold"`
	MailFailedDepthThreshold    int     `json:"mailFailedDepthThreshold"`
	ReportsOpenThreshold        int     `json:"reportsOpenThreshold"`
}

type RuntimeConfigStore interface {
	RuntimeConfig(ctx context.Context) (RuntimeConfig, config.ManagedSecrets, bool, error)
	SaveRuntimeConfig(ctx context.Context, cfg RuntimeConfig, secrets config.ManagedSecrets) error
}

type RuntimeConfigAuditStore interface {
	SaveRuntimeConfigWithAudit(ctx context.Context, cfg RuntimeConfig, secrets config.ManagedSecrets, audit AuditLog) error
}

type RuntimeConfigChangeHook func(RuntimeConfig, config.Config) error

type CatalogWriter interface {
	SaveCatalog(ctx context.Context, catalog plans.Catalog) error
}

type RuntimeConfigPatch struct {
	PricingHidden *bool                        `json:"pricingHidden,omitempty"`
	LogLevel      *string                      `json:"logLevel,omitempty"`
	GuestUploads  *GuestUploadConfigPatch      `json:"guestUploads,omitempty"`
	Registration  *RegistrationConfigPatch     `json:"registration,omitempty"`
	RateLimits    *RuntimeRateLimitConfigPatch `json:"rateLimits,omitempty"`
	Alerts        *AlertConfigPatch            `json:"alerts,omitempty"`
}

type GuestUploadConfigPatch struct {
	Enabled                  *bool  `json:"enabled,omitempty"`
	RequireTurnstile         *bool  `json:"requireTurnstile,omitempty"`
	RetentionSeconds         *int64 `json:"retentionSeconds,omitempty"`
	ActivePasteLimit         *int   `json:"activePasteLimit,omitempty"`
	ActiveStorageBytes       *int64 `json:"activeStorageBytes,omitempty"`
	SingleTextBytes          *int64 `json:"singleTextBytes,omitempty"`
	SingleFileBytes          *int64 `json:"singleFileBytes,omitempty"`
	SinglePasteBytes         *int64 `json:"singlePasteBytes,omitempty"`
	AttachmentsPerPasteLimit *int   `json:"attachmentsPerPasteLimit,omitempty"`
	DailyUploadBytes         *int64 `json:"dailyUploadBytes,omitempty"`
	DailyShareDownloadBytes  *int64 `json:"dailyShareDownloadBytes,omitempty"`
	ShareDownloadsEnabled    *bool  `json:"shareDownloadsEnabled,omitempty"`
}

type RegistrationConfigPatch struct {
	AllowedDomains           *[]string `json:"allowedDomains,omitempty"`
	RequireEmailVerification *bool     `json:"requireEmailVerification,omitempty"`
	RequireTurnstile         *bool     `json:"requireTurnstile,omitempty"`
	TurnstileSiteKey         *string   `json:"turnstileSiteKey,omitempty"`
}

type RuntimeRateLimitConfigPatch struct {
	Enabled                *bool `json:"enabled,omitempty"`
	WindowSeconds          *int  `json:"windowSeconds,omitempty"`
	EmailVerificationLimit *int  `json:"emailVerificationLimit,omitempty"`
	RegisterLimit          *int  `json:"registerLimit,omitempty"`
	LoginLimit             *int  `json:"loginLimit,omitempty"`
	WriteLimit             *int  `json:"writeLimit,omitempty"`
	UploadLimit            *int  `json:"uploadLimit,omitempty"`
	ShareCreateLimit       *int  `json:"shareCreateLimit,omitempty"`
	ShareAccessLimit       *int  `json:"shareAccessLimit,omitempty"`
	DownloadLimit          *int  `json:"downloadLimit,omitempty"`
	WebhookLimit           *int  `json:"webhookLimit,omitempty"`
}

type AlertConfigPatch struct {
	Enabled                     *bool    `json:"enabled,omitempty"`
	TelegramEnabled             *bool    `json:"telegramEnabled,omitempty"`
	Silent                      *bool    `json:"silent,omitempty"`
	CooldownSeconds             *int64   `json:"cooldownSeconds,omitempty"`
	CPUPercentThreshold         *float64 `json:"cpuPercentThreshold,omitempty"`
	MemoryPercentThreshold      *float64 `json:"memoryPercentThreshold,omitempty"`
	DiskPercentThreshold        *float64 `json:"diskPercentThreshold,omitempty"`
	ObjectStorageBytesThreshold *int64   `json:"objectStorageBytesThreshold,omitempty"`
	ScanFailureDepthThreshold   *int     `json:"scanFailureDepthThreshold,omitempty"`
	FailedJobDepthThreshold     *int     `json:"failedJobDepthThreshold,omitempty"`
	MailFailedDepthThreshold    *int     `json:"mailFailedDepthThreshold,omitempty"`
	ReportsOpenThreshold        *int     `json:"reportsOpenThreshold,omitempty"`
}

type AdminPlanUpdate struct {
	Plans  []plans.Plan  `json:"plans"`
	Prices []plans.Price `json:"prices"`
}

func defaultRuntimeConfig(cfg config.Config) RuntimeConfig {
	turnstileConfigured := strings.TrimSpace(cfg.Turnstile.SiteKey) != "" && strings.TrimSpace(cfg.Turnstile.SecretKey) != ""
	managed, _ := config.ManagedFromConfig(cfg)
	return RuntimeConfig{
		ID:       runtimeConfigID,
		LogLevel: runtimeLogLevelFromConfig(cfg),
		GuestUploads: GuestUploadConfig{
			Enabled:                  true,
			RequireTurnstile:         false,
			RetentionSeconds:         6 * 60 * 60,
			ActivePasteLimit:         5,
			ActiveStorageBytes:       50 * 1024 * 1024,
			SingleTextBytes:          64 * 1024,
			SingleFileBytes:          10 * 1024 * 1024,
			SinglePasteBytes:         15 * 1024 * 1024,
			AttachmentsPerPasteLimit: 3,
			DailyUploadBytes:         100 * 1024 * 1024,
			DailyShareDownloadBytes:  100 * 1024 * 1024,
			ShareDownloadsEnabled:    true,
		},
		Registration: RegistrationConfig{
			AllowedDomains:           []string{"gmail.com", "outlook.com", "hotmail.com", "icloud.com", "qq.com", "163.com", "example.com", "example.org"},
			RequireEmailVerification: true,
			RequireTurnstile:         turnstileConfigured,
			TurnstileSiteKey:         strings.TrimSpace(cfg.Turnstile.SiteKey),
		},
		RateLimits: RuntimeRateLimitConfig{
			Enabled:                cfg.RateLimit.Enabled,
			WindowSeconds:          cfg.RateLimit.WindowSeconds,
			EmailVerificationLimit: max(5, cfg.RateLimit.AuthLimit/6),
			RegisterLimit:          max(5, cfg.RateLimit.AuthLimit/6),
			LoginLimit:             cfg.RateLimit.AuthLimit,
			WriteLimit:             cfg.RateLimit.WriteLimit,
			UploadLimit:            cfg.RateLimit.UploadLimit,
			ShareCreateLimit:       cfg.RateLimit.WriteLimit,
			ShareAccessLimit:       cfg.RateLimit.AuthLimit,
			DownloadLimit:          cfg.RateLimit.DownloadLimit,
			WebhookLimit:           cfg.RateLimit.WebhookLimit,
		},
		Limits:         LimitConfig{FreePlanID: "free", PaidPlanIDs: []string{"plus", "pro"}},
		ProviderStatus: providerStatusFromConfig(cfg, map[string]string{}),
		Alerts: AlertConfig{
			Enabled:                     true,
			TelegramEnabled:             false,
			Silent:                      false,
			CooldownSeconds:             15 * 60,
			CPUPercentThreshold:         90,
			MemoryPercentThreshold:      90,
			DiskPercentThreshold:        90,
			ObjectStorageBytesThreshold: 0,
			ScanFailureDepthThreshold:   1,
			FailedJobDepthThreshold:     1,
			MailFailedDepthThreshold:    1,
			ReportsOpenThreshold:        10,
		},
		Managed:   managed,
		UpdatedAt: time.Now().UTC(),
	}
}

func providerStatusFromConfig(cfg config.Config, tests map[string]string) ProviderStatus {
	scannerProvider := strings.ToLower(strings.TrimSpace(cfg.Scanner.Provider))
	if scannerProvider == "" {
		scannerProvider = "heuristic"
	}
	scannerStatus := ProviderConfigStatus{
		Provider:      scannerProvider,
		SecretManaged: false,
		RequiredEnv:   []string{"scanner.provider"},
		NonSensitive:  map[string]string{"provider": scannerProvider},
	}
	if scannerProvider == "clamav" {
		scannerStatus.RequiredEnv = []string{"scanner.provider", "scanner.clamav_addr"}
		scannerStatus.NonSensitive["addr"] = strings.TrimSpace(cfg.Scanner.ClamAV.Addr)
		scannerStatus.NonSensitive["timeoutSeconds"] = strconv.Itoa(cfg.Scanner.ClamAV.Timeout)
	}
	status := ProviderStatus{
		Mailer: ProviderConfigStatus{
			Provider:      cfg.MailerProvider,
			SecretManaged: true,
			RequiredEnv:   []string{"mailer.provider", "smtp.host", "smtp.from_email", "smtp.password"},
			NonSensitive:  map[string]string{"fromEmail": cfg.SMTP.FromEmail, "host": cfg.SMTP.Host, "tlsMode": cfg.SMTP.TLSMode},
		},
		Scanner: scannerStatus,
		Google: ProviderConfigStatus{
			Provider:      "google",
			SecretManaged: true,
			RequiredEnv:   []string{"google.client_id", "google.client_secret", "google.redirect_url"},
			NonSensitive:  map[string]string{"clientIdConfigured": strconv.FormatBool(strings.TrimSpace(cfg.GoogleOAuth.ClientID) != ""), "redirectUrl": cfg.GoogleOAuth.RedirectURL},
		},
		GitHub: ProviderConfigStatus{
			Provider:      "github",
			SecretManaged: true,
			RequiredEnv:   []string{"github.client_id", "github.client_secret", "github.redirect_url"},
			NonSensitive:  map[string]string{"clientIdConfigured": strconv.FormatBool(strings.TrimSpace(cfg.GitHubOAuth.ClientID) != ""), "redirectUrl": cfg.GitHubOAuth.RedirectURL},
		},
		Turnstile: ProviderConfigStatus{
			Provider:      "cloudflare_turnstile",
			SecretManaged: true,
			RequiredEnv:   []string{"turnstile.site_key", "turnstile.secret_key"},
			NonSensitive:  map[string]string{"siteKeyConfigured": strconv.FormatBool(strings.TrimSpace(cfg.Turnstile.SiteKey) != "")},
		},
		Telegram: ProviderConfigStatus{
			Provider:      "telegram",
			SecretManaged: true,
			RequiredEnv:   []string{"telegram.bot_token", "telegram.chat_id"},
			NonSensitive:  map[string]string{"chatIdConfigured": strconv.FormatBool(strings.TrimSpace(cfg.Telegram.ChatID) != "")},
		},
		S3: ProviderConfigStatus{
			Provider:      "s3",
			SecretManaged: true,
			RequiredEnv:   []string{"s3.endpoint", "s3.bucket", "s3.access_key", "s3.secret_key"},
			NonSensitive:  map[string]string{"endpoint": cfg.S3.Endpoint, "bucket": cfg.S3.Bucket, "region": cfg.S3.Region},
		},
		Stripe: ProviderConfigStatus{
			Provider:      "stripe",
			SecretManaged: true,
			RequiredEnv:   []string{"stripe.enabled", "stripe.webhook_secret", "stripe.checkout_url_template"},
			NonSensitive:  map[string]string{"enabled": strconv.FormatBool(cfg.StripeEnabled), "checkoutUrlConfigured": strconv.FormatBool(strings.TrimSpace(cfg.Stripe.CheckoutURLTemplate) != "")},
		},
		Epusdt: ProviderConfigStatus{
			Provider:      "epusdt",
			SecretManaged: true,
			RequiredEnv:   []string{"epusdt.enabled", "epusdt.pid", "epusdt.secret_key", "epusdt.checkout_url_template", "epusdt.address"},
			NonSensitive:  map[string]string{"enabled": strconv.FormatBool(cfg.EpusdtEnabled), "chain": cfg.Epusdt.Chain},
		},
	}
	fillProviderConfigured(&status.Mailer, map[string]string{
		"mailer.provider": cfg.MailerProvider,
		"smtp.host":       cfg.SMTP.Host,
		"smtp.from_email": cfg.SMTP.FromEmail,
		"smtp.password":   cfg.SMTP.Password,
	})
	fillProviderConfigured(&status.Scanner, map[string]string{
		"scanner.provider":    scannerProvider,
		"scanner.clamav_addr": cfg.Scanner.ClamAV.Addr,
	})
	fillProviderConfigured(&status.Google, map[string]string{
		"google.client_id":     cfg.GoogleOAuth.ClientID,
		"google.client_secret": cfg.GoogleOAuth.ClientSecret,
		"google.redirect_url":  cfg.GoogleOAuth.RedirectURL,
	})
	fillProviderConfigured(&status.GitHub, map[string]string{
		"github.client_id":     cfg.GitHubOAuth.ClientID,
		"github.client_secret": cfg.GitHubOAuth.ClientSecret,
		"github.redirect_url":  cfg.GitHubOAuth.RedirectURL,
	})
	fillProviderConfigured(&status.Turnstile, map[string]string{
		"turnstile.site_key":   cfg.Turnstile.SiteKey,
		"turnstile.secret_key": cfg.Turnstile.SecretKey,
	})
	fillProviderConfigured(&status.Telegram, map[string]string{
		"telegram.bot_token": cfg.Telegram.BotToken,
		"telegram.chat_id":   cfg.Telegram.ChatID,
	})
	fillProviderConfigured(&status.S3, map[string]string{
		"s3.endpoint":   cfg.S3.Endpoint,
		"s3.bucket":     cfg.S3.Bucket,
		"s3.access_key": cfg.S3.AccessKey,
		"s3.secret_key": cfg.S3.SecretKey,
	})
	stripeEnabled := ""
	if cfg.StripeEnabled {
		stripeEnabled = "true"
	}
	stripeCheckoutConfigured := cfg.Stripe.CheckoutURLTemplate
	if strings.TrimSpace(stripeCheckoutConfigured) == "" && strings.TrimSpace(cfg.Stripe.SecretKey) != "" {
		stripeCheckoutConfigured = "live_api"
	}
	fillProviderConfigured(&status.Stripe, map[string]string{
		"stripe.enabled":               stripeEnabled,
		"stripe.webhook_secret":        cfg.Stripe.WebhookSecret,
		"stripe.checkout_url_template": stripeCheckoutConfigured,
	})
	epusdtEnabled := ""
	if cfg.EpusdtEnabled {
		epusdtEnabled = "true"
	}
	epusdtCheckoutConfigured := cfg.Epusdt.CheckoutURLTemplate
	epusdtAddressConfigured := cfg.Epusdt.Address
	if strings.TrimSpace(cfg.Epusdt.APIBaseURL) != "" {
		if strings.TrimSpace(epusdtCheckoutConfigured) == "" {
			epusdtCheckoutConfigured = cfg.Epusdt.APIBaseURL
		}
		if strings.TrimSpace(epusdtAddressConfigured) == "" {
			epusdtAddressConfigured = cfg.Epusdt.APIBaseURL
		}
	}
	fillProviderConfigured(&status.Epusdt, map[string]string{
		"epusdt.enabled":               epusdtEnabled,
		"epusdt.pid":                   cfg.Epusdt.PID,
		"epusdt.secret_key":            cfg.Epusdt.SecretKey,
		"epusdt.checkout_url_template": epusdtCheckoutConfigured,
		"epusdt.address":               epusdtAddressConfigured,
	})
	applyProviderTestStatus(&status.Mailer, tests["mailer"])
	applyProviderTestStatus(&status.Scanner, tests["scanner"])
	applyProviderTestStatus(&status.Google, tests["google"])
	applyProviderTestStatus(&status.GitHub, tests["github"])
	applyProviderTestStatus(&status.Turnstile, tests["turnstile"])
	applyProviderTestStatus(&status.Telegram, tests["telegram"])
	applyProviderTestStatus(&status.S3, tests["s3"])
	applyProviderTestStatus(&status.Stripe, tests["stripe"])
	applyProviderTestStatus(&status.Epusdt, tests["epusdt"])
	return status
}

func fillProviderConfigured(status *ProviderConfigStatus, values map[string]string) {
	status.MissingEnv = make([]string, 0, len(status.RequiredEnv))
	for _, key := range status.RequiredEnv {
		if strings.TrimSpace(values[key]) == "" {
			status.MissingEnv = append(status.MissingEnv, key)
		}
	}
	status.Configured = len(status.MissingEnv) == 0
}

func applyProviderTestStatus(status *ProviderConfigStatus, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	status.LastTestStatus = value
	status.LastTestMessage = value
}

func cloneRuntimeConfig(cfg RuntimeConfig) RuntimeConfig {
	if cfg.Registration.AllowedDomains != nil {
		cfg.Registration.AllowedDomains = append([]string{}, cfg.Registration.AllowedDomains...)
	}
	cfg.Limits.PaidPlanIDs = append([]string(nil), cfg.Limits.PaidPlanIDs...)
	cfg.ProviderStatus = cloneProviderStatus(cfg.ProviderStatus)
	cfg.Managed.Site.CORSAllowedOrigins = append([]string(nil), cfg.Managed.Site.CORSAllowedOrigins...)
	return cfg
}

func NormalizeRuntimeLogLevel(value string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case RuntimeLogLevelDebug:
		return RuntimeLogLevelDebug, true
	case RuntimeLogLevelInfo:
		return RuntimeLogLevelInfo, true
	case RuntimeLogLevelWarn, "warning":
		return RuntimeLogLevelWarn, true
	case RuntimeLogLevelError:
		return RuntimeLogLevelError, true
	default:
		return "", false
	}
}

func runtimeLogLevelFromConfig(cfg config.Config) string {
	if level, ok := NormalizeRuntimeLogLevel(cfg.LogLevel.String()); ok {
		return level
	}
	return RuntimeLogLevelInfo
}

func cloneProviderStatus(status ProviderStatus) ProviderStatus {
	status.Mailer = cloneProviderConfigStatus(status.Mailer)
	status.Scanner = cloneProviderConfigStatus(status.Scanner)
	status.Google = cloneProviderConfigStatus(status.Google)
	status.GitHub = cloneProviderConfigStatus(status.GitHub)
	status.Turnstile = cloneProviderConfigStatus(status.Turnstile)
	status.Telegram = cloneProviderConfigStatus(status.Telegram)
	status.S3 = cloneProviderConfigStatus(status.S3)
	status.Stripe = cloneProviderConfigStatus(status.Stripe)
	status.Epusdt = cloneProviderConfigStatus(status.Epusdt)
	return status
}

func cloneProviderConfigStatus(status ProviderConfigStatus) ProviderConfigStatus {
	status.RequiredEnv = append([]string{}, status.RequiredEnv...)
	status.MissingEnv = append([]string{}, status.MissingEnv...)
	if status.NonSensitive != nil {
		out := map[string]string{}
		for k, v := range status.NonSensitive {
			out[k] = v
		}
		status.NonSensitive = out
	}
	return status
}

func (s *Service) PublicGuestUploadsConfig() GuestUploadConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runtimeConfig.GuestUploads
}

func (s *Service) PublicRegistrationConfig() RegistrationConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneRuntimeConfig(s.runtimeConfig).Registration
}

func (s *Service) PublicRateLimitsConfig() RuntimeRateLimitConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runtimeConfig.RateLimits
}

func (s *Service) loadRuntimeConfig(ctx context.Context) error {
	if s.runtime == nil {
		return nil
	}
	loaded, secrets, ok, err := s.runtime.RuntimeConfig(ctx)
	if err != nil {
		return fmt.Errorf("load runtime config: %w", err)
	}
	if ok {
		legacyImport := loaded.Managed.Version == 0
		if legacyImport {
			loaded.Managed, secrets = config.ManagedFromConfig(s.rootConfig)
		}
		s.applyLoadedRuntimeConfigLocked(loaded, secrets)
		if legacyImport {
			return s.runtime.SaveRuntimeConfig(ctx, s.runtimeConfig, s.managedSecrets)
		}
		return nil
	}
	return s.runtime.SaveRuntimeConfig(ctx, s.runtimeConfig, s.managedSecrets)
}

func (s *Service) RefreshRuntimeConfig(ctx context.Context) (RuntimeConfig, error) {
	s.configWriteMu.Lock()
	defer s.configWriteMu.Unlock()
	s.mu.Lock()
	store := s.runtime
	catalogStore := s.catalogStore
	current := cloneRuntimeConfig(s.runtimeConfig)
	s.mu.Unlock()

	var (
		refreshedCatalog plans.Catalog
		hasCatalog       bool
	)
	if catalogStore != nil {
		loadedCatalog, err := catalogStore.Catalog(ctx)
		if err != nil {
			return RuntimeConfig{}, fmt.Errorf("refresh plan catalog: %w", err)
		}
		if len(loadedCatalog.Plans) > 0 {
			refreshedCatalog = loadedCatalog
			hasCatalog = true
		}
	}
	if store == nil {
		if hasCatalog {
			s.mu.Lock()
			s.catalog = cloneCatalog(refreshedCatalog)
			s.mu.Unlock()
		}
		return current, nil
	}

	loaded, secrets, ok, err := store.RuntimeConfig(ctx)
	if err != nil {
		return RuntimeConfig{}, fmt.Errorf("refresh runtime config: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if hasCatalog {
		s.catalog = cloneCatalog(refreshedCatalog)
	}
	if !ok {
		return cloneRuntimeConfig(s.runtimeConfig), nil
	}
	if !loaded.UpdatedAt.IsZero() && loaded.UpdatedAt.Before(s.runtimeConfig.UpdatedAt) {
		return cloneRuntimeConfig(s.runtimeConfig), nil
	}
	if !loaded.UpdatedAt.IsZero() && loaded.UpdatedAt.Equal(s.runtimeConfig.UpdatedAt) && secrets == s.managedSecrets {
		return cloneRuntimeConfig(s.runtimeConfig), nil
	}
	prepared, effective := s.prepareRuntimeConfigLocked(loaded, secrets)
	if err := validateManagedConfigApplicable(prepared.Managed); err != nil {
		return RuntimeConfig{}, err
	}
	if hook := s.runtimeConfigChange; hook != nil {
		if err := hook(prepared, effective); err != nil {
			rollbackErr := hook(cloneRuntimeConfig(s.runtimeConfig), cloneEffectiveConfig(s.cfg))
			return RuntimeConfig{}, errors.Join(fmt.Errorf("apply refreshed runtime config: %w", err), rollbackErr)
		}
	}
	s.applyPreparedRuntimeConfigLocked(prepared, secrets, effective)
	return cloneRuntimeConfig(s.runtimeConfig), nil
}

func (s *Service) SetScannerHealthCheck(check ScannerHealthCheck) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scannerHealthCheck = check
}

func (s *Service) SetRuntimeConfigChangeHook(hook RuntimeConfigChangeHook) error {
	s.configWriteMu.Lock()
	defer s.configWriteMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := cloneRuntimeConfig(s.runtimeConfig)
	effective := cloneEffectiveConfig(s.cfg)
	if hook != nil {
		if err := hook(cfg, effective); err != nil {
			return fmt.Errorf("apply initial runtime config: %w", err)
		}
	}
	s.runtimeConfigChange = hook
	return nil
}

func (s *Service) EffectiveConfig() config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneEffectiveConfig(s.cfg)
}

func (s *Service) applyLoadedRuntimeConfigLocked(loaded RuntimeConfig, secrets config.ManagedSecrets) {
	loaded, effective := s.prepareRuntimeConfigLocked(loaded, secrets)
	s.applyPreparedRuntimeConfigLocked(loaded, secrets, effective)
}

func (s *Service) prepareRuntimeConfigLocked(loaded RuntimeConfig, secrets config.ManagedSecrets) (RuntimeConfig, config.Config) {
	loaded = normalizeRuntimeConfig(loaded, s.rootConfig)
	effective := config.ApplyManaged(s.rootConfig, loaded.Managed, secrets)
	loaded.Registration.TurnstileSiteKey = strings.TrimSpace(effective.Turnstile.SiteKey)
	loaded.ProviderStatus = providerStatusFromConfig(effective, providerTestStatuses(loaded.ProviderStatus))
	return cloneRuntimeConfig(loaded), cloneEffectiveConfig(effective)
}

func (s *Service) applyPreparedRuntimeConfigLocked(loaded RuntimeConfig, secrets config.ManagedSecrets, effective config.Config) {
	s.managedSecrets = secrets
	s.cfg = effective
	if !s.turnstileVerifierCustom {
		s.turnstileVerifier = NewTurnstileVerifier(effective)
	}
	s.runtimeConfig = cloneRuntimeConfig(loaded)
}

func cloneEffectiveConfig(cfg config.Config) config.Config {
	cfg.CORSAllowedOrigins = append([]string(nil), cfg.CORSAllowedOrigins...)
	return cfg
}

func providerTestStatuses(status ProviderStatus) map[string]string {
	return map[string]string{
		"mailer":    status.Mailer.LastTestStatus,
		"scanner":   status.Scanner.LastTestStatus,
		"google":    status.Google.LastTestStatus,
		"github":    status.GitHub.LastTestStatus,
		"turnstile": status.Turnstile.LastTestStatus,
		"telegram":  status.Telegram.LastTestStatus,
		"s3":        status.S3.LastTestStatus,
		"stripe":    status.Stripe.LastTestStatus,
		"epusdt":    status.Epusdt.LastTestStatus,
	}
}

func normalizeRuntimeConfig(cfg RuntimeConfig, env config.Config) RuntimeConfig {
	base := defaultRuntimeConfig(env)
	if strings.TrimSpace(cfg.ID) == "" {
		cfg.ID = runtimeConfigID
	}
	if cfg.Managed.Version == 0 {
		cfg.Managed = base.Managed
	}
	if level, ok := NormalizeRuntimeLogLevel(cfg.LogLevel); ok {
		cfg.LogLevel = level
	} else {
		cfg.LogLevel = base.LogLevel
	}
	if cfg.GuestUploads.RetentionSeconds <= 0 {
		cfg.GuestUploads.RetentionSeconds = base.GuestUploads.RetentionSeconds
	}
	if cfg.GuestUploads.ActivePasteLimit <= 0 {
		cfg.GuestUploads.ActivePasteLimit = base.GuestUploads.ActivePasteLimit
	}
	if cfg.GuestUploads.ActiveStorageBytes <= 0 {
		cfg.GuestUploads.ActiveStorageBytes = base.GuestUploads.ActiveStorageBytes
	}
	if cfg.GuestUploads.SingleTextBytes <= 0 {
		cfg.GuestUploads.SingleTextBytes = base.GuestUploads.SingleTextBytes
	}
	if cfg.GuestUploads.SingleFileBytes <= 0 {
		cfg.GuestUploads.SingleFileBytes = base.GuestUploads.SingleFileBytes
	}
	if cfg.GuestUploads.SinglePasteBytes <= 0 {
		cfg.GuestUploads.SinglePasteBytes = base.GuestUploads.SinglePasteBytes
	}
	if cfg.GuestUploads.AttachmentsPerPasteLimit <= 0 {
		cfg.GuestUploads.AttachmentsPerPasteLimit = base.GuestUploads.AttachmentsPerPasteLimit
	}
	if cfg.GuestUploads.DailyUploadBytes <= 0 {
		cfg.GuestUploads.DailyUploadBytes = base.GuestUploads.DailyUploadBytes
	}
	registrationWasEmpty := cfg.Registration.AllowedDomains == nil &&
		!cfg.Registration.RequireEmailVerification &&
		!cfg.Registration.RequireTurnstile &&
		strings.TrimSpace(cfg.Registration.TurnstileSiteKey) == ""
	if cfg.Registration.AllowedDomains == nil {
		cfg.Registration.AllowedDomains = append([]string{}, base.Registration.AllowedDomains...)
	} else {
		cfg.Registration.AllowedDomains = normalizeDomainList(cfg.Registration.AllowedDomains)
	}
	if registrationWasEmpty {
		cfg.Registration.RequireEmailVerification = base.Registration.RequireEmailVerification
		cfg.Registration.RequireTurnstile = base.Registration.RequireTurnstile
	}
	cfg.Registration.TurnstileSiteKey = strings.TrimSpace(cfg.Managed.Turnstile.SiteKey)
	rateLimitsWereEmpty := cfg.RateLimits.WindowSeconds <= 0 &&
		cfg.RateLimits.EmailVerificationLimit <= 0 &&
		cfg.RateLimits.RegisterLimit <= 0 &&
		cfg.RateLimits.LoginLimit <= 0 &&
		cfg.RateLimits.WriteLimit <= 0 &&
		cfg.RateLimits.UploadLimit <= 0 &&
		cfg.RateLimits.ShareCreateLimit <= 0 &&
		cfg.RateLimits.ShareAccessLimit <= 0 &&
		cfg.RateLimits.DownloadLimit <= 0 &&
		cfg.RateLimits.WebhookLimit <= 0
	if rateLimitsWereEmpty {
		cfg.RateLimits.Enabled = base.RateLimits.Enabled
	}
	if cfg.RateLimits.WindowSeconds <= 0 {
		cfg.RateLimits.WindowSeconds = base.RateLimits.WindowSeconds
	}
	if cfg.RateLimits.EmailVerificationLimit <= 0 {
		cfg.RateLimits.EmailVerificationLimit = base.RateLimits.EmailVerificationLimit
	}
	if cfg.RateLimits.RegisterLimit <= 0 {
		cfg.RateLimits.RegisterLimit = base.RateLimits.RegisterLimit
	}
	if cfg.RateLimits.LoginLimit <= 0 {
		cfg.RateLimits.LoginLimit = base.RateLimits.LoginLimit
	}
	if cfg.RateLimits.WriteLimit <= 0 {
		cfg.RateLimits.WriteLimit = base.RateLimits.WriteLimit
	}
	if cfg.RateLimits.UploadLimit <= 0 {
		cfg.RateLimits.UploadLimit = base.RateLimits.UploadLimit
	}
	if cfg.RateLimits.ShareCreateLimit <= 0 {
		cfg.RateLimits.ShareCreateLimit = base.RateLimits.ShareCreateLimit
	}
	if cfg.RateLimits.ShareAccessLimit <= 0 {
		cfg.RateLimits.ShareAccessLimit = base.RateLimits.ShareAccessLimit
	}
	if cfg.RateLimits.DownloadLimit <= 0 {
		cfg.RateLimits.DownloadLimit = base.RateLimits.DownloadLimit
	}
	if cfg.RateLimits.WebhookLimit <= 0 {
		cfg.RateLimits.WebhookLimit = base.RateLimits.WebhookLimit
	}
	if strings.TrimSpace(cfg.Limits.FreePlanID) == "" {
		cfg.Limits.FreePlanID = base.Limits.FreePlanID
	}
	if len(cfg.Limits.PaidPlanIDs) == 0 {
		cfg.Limits.PaidPlanIDs = base.Limits.PaidPlanIDs
	}
	if cfg.Alerts.CooldownSeconds <= 0 {
		cfg.Alerts.CooldownSeconds = base.Alerts.CooldownSeconds
	}
	if cfg.Alerts.CPUPercentThreshold <= 0 {
		cfg.Alerts.CPUPercentThreshold = base.Alerts.CPUPercentThreshold
	}
	if cfg.Alerts.MemoryPercentThreshold <= 0 {
		cfg.Alerts.MemoryPercentThreshold = base.Alerts.MemoryPercentThreshold
	}
	if cfg.Alerts.DiskPercentThreshold <= 0 {
		cfg.Alerts.DiskPercentThreshold = base.Alerts.DiskPercentThreshold
	}
	if cfg.ProviderStatus.Mailer.Provider == "" {
		cfg.ProviderStatus = base.ProviderStatus
	}
	if cfg.UpdatedAt.IsZero() {
		cfg.UpdatedAt = time.Now().UTC()
	}
	return cloneRuntimeConfig(cfg)
}

func (s *Service) AdminRuntimeConfigWithContext(ctx context.Context, actorID string) (RuntimeConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.requireAdminLocked(ctx, actorID); err != nil {
		return RuntimeConfig{}, err
	}
	s.runtimeConfig.ProviderStatus = providerStatusFromConfig(s.cfg, providerTestStatuses(s.runtimeConfig.ProviderStatus))
	return cloneRuntimeConfig(s.runtimeConfig), nil
}

func (s *Service) AdminUpdateRuntimeConfigWithContext(ctx context.Context, actorID string, patch RuntimeConfigPatch) (RuntimeConfig, error) {
	s.configWriteMu.Lock()
	defer s.configWriteMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.adminUpdateRuntimeConfigLocked(ctx, actorID, patch)
}

func (s *Service) adminUpdateRuntimeConfigLocked(ctx context.Context, actorID string, patch RuntimeConfigPatch) (RuntimeConfig, error) {
	if err := s.requireAdminLocked(ctx, actorID); err != nil {
		return RuntimeConfig{}, err
	}
	next := cloneRuntimeConfig(s.runtimeConfig)
	if patch.PricingHidden != nil {
		next.PricingHidden = *patch.PricingHidden
	}
	if patch.LogLevel != nil {
		level, ok := NormalizeRuntimeLogLevel(*patch.LogLevel)
		if !ok {
			return RuntimeConfig{}, E(http.StatusBadRequest, "invalid_log_level", "log level must be debug, info, warn, or error")
		}
		next.LogLevel = level
	}
	if patch.GuestUploads != nil {
		next.GuestUploads = applyGuestUploadConfigPatch(next.GuestUploads, *patch.GuestUploads)
	}
	if patch.Registration != nil {
		next.Registration = applyRegistrationConfigPatch(next.Registration, *patch.Registration)
	}
	if patch.RateLimits != nil {
		next.RateLimits = applyRuntimeRateLimitConfigPatch(next.RateLimits, *patch.RateLimits)
	}
	if patch.Alerts != nil {
		next.Alerts = applyAlertConfigPatch(next.Alerts, *patch.Alerts)
	}
	next.ProviderStatus = providerStatusFromConfig(s.cfg, providerTestStatuses(next.ProviderStatus))
	next.UpdatedAt = s.nextRuntimeConfigUpdatedAtLocked()
	next = normalizeRuntimeConfig(next, s.rootConfig)
	audit := AuditLog{
		ID: s.newID("aud"), ActorID: actorID, Action: "admin.runtime_config_update", Target: runtimeConfigID,
		Metadata: runtimeConfigAuditMetadata(next), CreatedAt: next.UpdatedAt,
	}
	if err := s.commitRuntimeConfigLocked(ctx, next, s.managedSecrets, audit, true); err != nil {
		return RuntimeConfig{}, err
	}
	return cloneRuntimeConfig(s.runtimeConfig), nil
}

func applyGuestUploadConfigPatch(cfg GuestUploadConfig, patch GuestUploadConfigPatch) GuestUploadConfig {
	if patch.Enabled != nil {
		cfg.Enabled = *patch.Enabled
	}
	if patch.RequireTurnstile != nil {
		cfg.RequireTurnstile = *patch.RequireTurnstile
	}
	if patch.RetentionSeconds != nil {
		cfg.RetentionSeconds = *patch.RetentionSeconds
	}
	if patch.ActivePasteLimit != nil {
		cfg.ActivePasteLimit = *patch.ActivePasteLimit
	}
	if patch.ActiveStorageBytes != nil {
		cfg.ActiveStorageBytes = *patch.ActiveStorageBytes
	}
	if patch.SingleTextBytes != nil {
		cfg.SingleTextBytes = *patch.SingleTextBytes
	}
	if patch.SingleFileBytes != nil {
		cfg.SingleFileBytes = *patch.SingleFileBytes
	}
	if patch.SinglePasteBytes != nil {
		cfg.SinglePasteBytes = *patch.SinglePasteBytes
	}
	if patch.AttachmentsPerPasteLimit != nil {
		cfg.AttachmentsPerPasteLimit = *patch.AttachmentsPerPasteLimit
	}
	if patch.DailyUploadBytes != nil {
		cfg.DailyUploadBytes = *patch.DailyUploadBytes
	}
	if patch.DailyShareDownloadBytes != nil {
		cfg.DailyShareDownloadBytes = *patch.DailyShareDownloadBytes
	}
	if patch.ShareDownloadsEnabled != nil {
		cfg.ShareDownloadsEnabled = *patch.ShareDownloadsEnabled
	}
	return cfg
}

func applyRegistrationConfigPatch(cfg RegistrationConfig, patch RegistrationConfigPatch) RegistrationConfig {
	if patch.AllowedDomains != nil {
		cfg.AllowedDomains = append([]string{}, (*patch.AllowedDomains)...)
	}
	if patch.RequireEmailVerification != nil {
		cfg.RequireEmailVerification = *patch.RequireEmailVerification
	}
	if patch.RequireTurnstile != nil {
		cfg.RequireTurnstile = *patch.RequireTurnstile
	}
	if patch.TurnstileSiteKey != nil {
		cfg.TurnstileSiteKey = *patch.TurnstileSiteKey
	}
	return cfg
}

func applyRuntimeRateLimitConfigPatch(cfg RuntimeRateLimitConfig, patch RuntimeRateLimitConfigPatch) RuntimeRateLimitConfig {
	if patch.Enabled != nil {
		cfg.Enabled = *patch.Enabled
	}
	if patch.WindowSeconds != nil {
		cfg.WindowSeconds = *patch.WindowSeconds
	}
	if patch.EmailVerificationLimit != nil {
		cfg.EmailVerificationLimit = *patch.EmailVerificationLimit
	}
	if patch.RegisterLimit != nil {
		cfg.RegisterLimit = *patch.RegisterLimit
	}
	if patch.LoginLimit != nil {
		cfg.LoginLimit = *patch.LoginLimit
	}
	if patch.WriteLimit != nil {
		cfg.WriteLimit = *patch.WriteLimit
	}
	if patch.UploadLimit != nil {
		cfg.UploadLimit = *patch.UploadLimit
	}
	if patch.ShareCreateLimit != nil {
		cfg.ShareCreateLimit = *patch.ShareCreateLimit
	}
	if patch.ShareAccessLimit != nil {
		cfg.ShareAccessLimit = *patch.ShareAccessLimit
	}
	if patch.DownloadLimit != nil {
		cfg.DownloadLimit = *patch.DownloadLimit
	}
	if patch.WebhookLimit != nil {
		cfg.WebhookLimit = *patch.WebhookLimit
	}
	return cfg
}

func applyAlertConfigPatch(cfg AlertConfig, patch AlertConfigPatch) AlertConfig {
	if patch.Enabled != nil {
		cfg.Enabled = *patch.Enabled
	}
	if patch.TelegramEnabled != nil {
		cfg.TelegramEnabled = *patch.TelegramEnabled
	}
	if patch.Silent != nil {
		cfg.Silent = *patch.Silent
	}
	if patch.CooldownSeconds != nil {
		cfg.CooldownSeconds = *patch.CooldownSeconds
	}
	if patch.CPUPercentThreshold != nil {
		cfg.CPUPercentThreshold = *patch.CPUPercentThreshold
	}
	if patch.MemoryPercentThreshold != nil {
		cfg.MemoryPercentThreshold = *patch.MemoryPercentThreshold
	}
	if patch.DiskPercentThreshold != nil {
		cfg.DiskPercentThreshold = *patch.DiskPercentThreshold
	}
	if patch.ObjectStorageBytesThreshold != nil {
		cfg.ObjectStorageBytesThreshold = *patch.ObjectStorageBytesThreshold
	}
	if patch.ScanFailureDepthThreshold != nil {
		cfg.ScanFailureDepthThreshold = *patch.ScanFailureDepthThreshold
	}
	if patch.FailedJobDepthThreshold != nil {
		cfg.FailedJobDepthThreshold = *patch.FailedJobDepthThreshold
	}
	if patch.MailFailedDepthThreshold != nil {
		cfg.MailFailedDepthThreshold = *patch.MailFailedDepthThreshold
	}
	if patch.ReportsOpenThreshold != nil {
		cfg.ReportsOpenThreshold = *patch.ReportsOpenThreshold
	}
	return cfg
}

func runtimeConfigAuditMetadata(cfg RuntimeConfig) map[string]any {
	return map[string]any{
		"logLevel":                     cfg.LogLevel,
		"pricingHidden":                cfg.PricingHidden,
		"guestUploadsEnabled":          cfg.GuestUploads.Enabled,
		"guestRequireTurnstile":        cfg.GuestUploads.RequireTurnstile,
		"registrationDomains":          cfg.Registration.AllowedDomains,
		"registrationRequireEmail":     cfg.Registration.RequireEmailVerification,
		"registrationRequireTurnstile": cfg.Registration.RequireTurnstile,
		"rateLimitsEnabled":            cfg.RateLimits.Enabled,
		"alertsEnabled":                cfg.Alerts.Enabled,
		"telegramEnabled":              cfg.Alerts.TelegramEnabled,
	}
}

func (s *Service) commitRuntimeConfigLocked(ctx context.Context, cfg RuntimeConfig, secrets config.ManagedSecrets, audit AuditLog, applyHook bool) error {
	prepared, effective := s.prepareRuntimeConfigLocked(cfg, secrets)
	if s.runtime != nil && s.audit != nil {
		if _, ok := s.runtime.(RuntimeConfigAuditStore); !ok {
			return fmt.Errorf("runtime config store does not support atomic audit persistence")
		}
	}

	oldRuntime := cloneRuntimeConfig(s.runtimeConfig)
	oldEffective := cloneEffectiveConfig(s.cfg)
	hook := s.runtimeConfigChange
	hookApplied := false
	if applyHook && hook != nil {
		if err := hook(prepared, effective); err != nil {
			rollbackErr := hook(oldRuntime, oldEffective)
			return errors.Join(fmt.Errorf("apply runtime config: %w", err), rollbackErr)
		}
		hookApplied = true
	}

	var err error
	s.mu.Unlock()
	switch {
	case s.runtime != nil && s.audit != nil:
		err = s.runtime.(RuntimeConfigAuditStore).SaveRuntimeConfigWithAudit(ctx, prepared, secrets, audit)
	case s.runtime != nil:
		err = s.runtime.SaveRuntimeConfig(ctx, prepared, secrets)
	case s.audit != nil:
		err = s.audit.RecordAuditLog(ctx, audit)
	}
	s.mu.Lock()
	if err != nil {
		if hookApplied {
			rollbackErr := hook(oldRuntime, oldEffective)
			return errors.Join(err, rollbackErr)
		}
		return err
	}

	s.applyPreparedRuntimeConfigLocked(prepared, secrets, effective)
	s.cacheAuditLogLocked(audit)
	return nil
}

func (s *Service) AdminUpdateCatalogWithContext(ctx context.Context, actorID string, update AdminPlanUpdate) (plans.Catalog, error) {
	s.configWriteMu.Lock()
	defer s.configWriteMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.requireAdminLocked(ctx, actorID); err != nil {
		return plans.Catalog{}, err
	}
	catalog, err := validateCatalogUpdate(update)
	if err != nil {
		return plans.Catalog{}, err
	}
	originalCatalog := cloneCatalog(s.catalog)
	if writer, ok := s.catalogWriter(); ok {
		s.mu.Unlock()
		err := writer.SaveCatalog(ctx, catalog)
		s.mu.Lock()
		if err != nil {
			return plans.Catalog{}, err
		}
	}
	s.catalog = cloneCatalog(catalog)
	if err := s.auditLocked(ctx, actorID, "admin.catalog_update", "plans", map[string]any{"plans": len(catalog.Plans), "prices": len(catalog.Prices)}); err != nil {
		var rollbackErr error
		if writer, ok := s.catalogWriter(); ok {
			s.mu.Unlock()
			rollbackErr = writer.SaveCatalog(ctx, originalCatalog)
			s.mu.Lock()
		}
		s.catalog = originalCatalog
		return plans.Catalog{}, errors.Join(err, rollbackErr)
	}
	return cloneCatalog(s.catalog), nil
}

func (s *Service) catalogWriter() (CatalogWriter, bool) {
	writer, ok := any(s.catalogStore).(CatalogWriter)
	if ok {
		return writer, true
	}
	return nil, false
}

func validateCatalogUpdate(update AdminPlanUpdate) (plans.Catalog, error) {
	if len(update.Plans) == 0 {
		return plans.Catalog{}, E(http.StatusBadRequest, "plans_required", "at least one plan is required")
	}
	planIDs := map[string]struct{}{}
	for i := range update.Plans {
		plan := &update.Plans[i]
		plan.ID = strings.ToLower(strings.TrimSpace(plan.ID))
		plan.Name = strings.TrimSpace(plan.Name)
		if plan.ID == "" || plan.Name == "" {
			return plans.Catalog{}, E(http.StatusBadRequest, "invalid_plan", "plan ID and name are required")
		}
		if _, exists := planIDs[plan.ID]; exists {
			return plans.Catalog{}, E(http.StatusBadRequest, "duplicate_plan", "plan IDs must be unique")
		}
		planIDs[plan.ID] = struct{}{}
		if plan.ActivePasteLimit < 0 || plan.ActiveStorageBytes < 0 || plan.SingleTextBytes < 0 || plan.SingleFileBytes < 0 || plan.SinglePasteBytes < 0 || plan.AttachmentsPerPasteLimit < 0 || plan.TagsPerPasteLimit < 0 || plan.MaxRetentionSeconds <= 0 || plan.DailyUploadBytes < 0 || plan.DailyShareDownloadBytes < 0 {
			return plans.Catalog{}, E(http.StatusBadRequest, "invalid_plan_limits", "plan limits must be non-negative and retention must be positive")
		}
		if plan.SingleTextBytes > plan.SinglePasteBytes || plan.SingleFileBytes > plan.SinglePasteBytes {
			return plans.Catalog{}, E(http.StatusBadRequest, "invalid_plan_limits", "single item limits cannot exceed single paste limit")
		}
	}
	priceKeys := map[string]struct{}{}
	for i := range update.Prices {
		price := &update.Prices[i]
		price.ID = strings.TrimSpace(price.ID)
		price.PlanID = strings.ToLower(strings.TrimSpace(price.PlanID))
		price.Period = strings.ToLower(strings.TrimSpace(price.Period))
		price.Currency = strings.ToUpper(strings.TrimSpace(price.Currency))
		if price.ID == "" || price.PlanID == "" || price.Period == "" || price.Currency == "" {
			return plans.Catalog{}, E(http.StatusBadRequest, "invalid_price", "price ID, plan, period, and currency are required")
		}
		if _, ok := planIDs[price.PlanID]; !ok {
			return plans.Catalog{}, E(http.StatusBadRequest, "invalid_price_plan", "price references an unknown plan")
		}
		if price.AmountCents < 0 {
			return plans.Catalog{}, E(http.StatusBadRequest, "invalid_price", "price amount must be non-negative")
		}
		key := price.PlanID + "\x00" + price.Period
		if _, exists := priceKeys[key]; exists {
			return plans.Catalog{}, E(http.StatusBadRequest, "duplicate_price_period", "each plan can only have one price per period")
		}
		priceKeys[key] = struct{}{}
	}
	return plans.Catalog{Plans: append([]plans.Plan(nil), update.Plans...), Prices: append([]plans.Price(nil), update.Prices...)}, nil
}

func (s *Service) AdminUpdateCatalog(actorID string, update AdminPlanUpdate) (plans.Catalog, error) {
	return s.AdminUpdateCatalogWithContext(context.Background(), actorID, update)
}

func (s *Service) AdminUpdateRuntimeConfig(actorID string, patch RuntimeConfigPatch) (RuntimeConfig, error) {
	return s.AdminUpdateRuntimeConfigWithContext(context.Background(), actorID, patch)
}

func (s *Service) AdminRuntimeConfig(actorID string) (RuntimeConfig, error) {
	return s.AdminRuntimeConfigWithContext(context.Background(), actorID)
}
