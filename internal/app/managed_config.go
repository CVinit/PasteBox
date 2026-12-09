package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"sort"
	"strings"
	"time"

	"pastebox/internal/config"
)

type ManagedConfigView struct {
	Config    config.ManagedConfig `json:"config"`
	Secrets   ManagedSecretStatus  `json:"secrets"`
	UpdatedAt time.Time            `json:"updatedAt"`
}

type ManagedConfigUpdate struct {
	Fields  []string             `json:"fields,omitempty"`
	Config  config.ManagedConfig `json:"config"`
	Secrets ManagedSecretPatch   `json:"secrets"`
}

type ManagedSecretStatus struct {
	S3AccessKey         bool `json:"s3AccessKey"`
	S3SecretKey         bool `json:"s3SecretKey"`
	GoogleClientSecret  bool `json:"googleClientSecret"`
	GitHubClientSecret  bool `json:"githubClientSecret"`
	TurnstileSecretKey  bool `json:"turnstileSecretKey"`
	TelegramBotToken    bool `json:"telegramBotToken"`
	SMTPPassword        bool `json:"smtpPassword"`
	StripeSecretKey     bool `json:"stripeSecretKey"`
	StripeWebhookSecret bool `json:"stripeWebhookSecret"`
	EpusdtSecretKey     bool `json:"epusdtSecretKey"`
}

type ManagedSecretPatch struct {
	S3AccessKey         *string `json:"s3AccessKey,omitempty"`
	S3SecretKey         *string `json:"s3SecretKey,omitempty"`
	GoogleClientSecret  *string `json:"googleClientSecret,omitempty"`
	GitHubClientSecret  *string `json:"githubClientSecret,omitempty"`
	TurnstileSecretKey  *string `json:"turnstileSecretKey,omitempty"`
	TelegramBotToken    *string `json:"telegramBotToken,omitempty"`
	SMTPPassword        *string `json:"smtpPassword,omitempty"`
	StripeSecretKey     *string `json:"stripeSecretKey,omitempty"`
	StripeWebhookSecret *string `json:"stripeWebhookSecret,omitempty"`
	EpusdtSecretKey     *string `json:"epusdtSecretKey,omitempty"`
}

func (s *Service) AdminManagedConfigWithContext(ctx context.Context, actorID string) (ManagedConfigView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.requireAdminLocked(ctx, actorID); err != nil {
		return ManagedConfigView{}, err
	}
	return s.managedConfigViewLocked(), nil
}

func (s *Service) AdminUpdateManagedConfigWithContext(ctx context.Context, actorID string, update ManagedConfigUpdate) (ManagedConfigView, error) {
	s.configWriteMu.Lock()
	defer s.configWriteMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.requireAdminLocked(ctx, actorID); err != nil {
		return ManagedConfigView{}, err
	}

	if len(update.Fields) > 0 {
		merged := cloneRuntimeConfig(s.runtimeConfig).Managed
		for _, field := range update.Fields {
			switch field {
			case "site":
				merged.Site = update.Config.Site
			case "workerHeartbeatMaxAgeSeconds":
				merged.WorkerHeartbeatMaxAgeSeconds = update.Config.WorkerHeartbeatMaxAgeSeconds
			case "s3":
				merged.S3 = update.Config.S3
			case "scanner":
				merged.Scanner = update.Config.Scanner
			case "googleOAuth":
				merged.GoogleOAuth = update.Config.GoogleOAuth
			case "githubOAuth":
				merged.GitHubOAuth = update.Config.GitHubOAuth
			case "turnstile":
				merged.Turnstile = update.Config.Turnstile
			case "telegram":
				merged.Telegram = update.Config.Telegram
			case "mailerProvider":
				merged.MailerProvider = update.Config.MailerProvider
			case "smtp":
				merged.SMTP = update.Config.SMTP
			case "devAuthTokens":
				merged.DevAuthTokens = update.Config.DevAuthTokens
			case "stripeEnabled":
				merged.StripeEnabled = update.Config.StripeEnabled
			case "epusdtEnabled":
				merged.EpusdtEnabled = update.Config.EpusdtEnabled
			case "stripe":
				merged.Stripe = update.Config.Stripe
			case "epusdt":
				merged.Epusdt = update.Config.Epusdt
			case "seo":
				merged.SEO = update.Config.SEO
			default:
				return ManagedConfigView{}, E(http.StatusBadRequest, "invalid_managed_config_field", "unknown application configuration field")
			}
		}
		update.Config = merged
	}
	managed, err := normalizeManagedConfigForFields(update.Config, s.rootConfig.AppEnv, update.Fields)
	if err != nil {
		return ManagedConfigView{}, err
	}
	if err := validateManagedSecretRebinding(s.runtimeConfig.Managed, managed, s.managedSecrets, update.Secrets); err != nil {
		return ManagedConfigView{}, err
	}
	secrets := applyManagedSecretPatch(s.managedSecrets, update.Secrets)
	if err := validateManagedConfigActivationForFields(managed, secrets, s.rootConfig.AppEnv, update.Fields); err != nil {
		return ManagedConfigView{}, err
	}
	next := cloneRuntimeConfig(s.runtimeConfig)
	next.Managed = managed
	next.Registration.TurnstileSiteKey = managed.Turnstile.SiteKey
	next.UpdatedAt = s.nextRuntimeConfigUpdatedAtLocked()
	audit := AuditLog{
		ID: s.newID("aud"), ActorID: actorID, Action: "admin.managed_config_update", Target: runtimeConfigID,
		Metadata: managedConfigAuditMetadata(managed, secrets), CreatedAt: next.UpdatedAt,
	}
	if err := s.commitRuntimeConfigLocked(ctx, next, secrets, audit, true); err != nil {
		return ManagedConfigView{}, err
	}
	return s.managedConfigViewLocked(), nil
}

func (s *Service) managedConfigViewLocked() ManagedConfigView {
	managed := cloneRuntimeConfig(s.runtimeConfig).Managed
	return ManagedConfigView{
		Config:    managed,
		Secrets:   managedSecretStatus(s.managedSecrets),
		UpdatedAt: s.runtimeConfig.UpdatedAt,
	}
}

func managedSecretStatus(secrets config.ManagedSecrets) ManagedSecretStatus {
	return ManagedSecretStatus{
		S3AccessKey: strings.TrimSpace(secrets.S3AccessKey) != "", S3SecretKey: strings.TrimSpace(secrets.S3SecretKey) != "",
		GoogleClientSecret: strings.TrimSpace(secrets.GoogleClientSecret) != "", GitHubClientSecret: strings.TrimSpace(secrets.GitHubClientSecret) != "",
		TurnstileSecretKey: strings.TrimSpace(secrets.TurnstileSecretKey) != "", TelegramBotToken: strings.TrimSpace(secrets.TelegramBotToken) != "",
		SMTPPassword: strings.TrimSpace(secrets.SMTPPassword) != "", StripeSecretKey: strings.TrimSpace(secrets.StripeSecretKey) != "",
		StripeWebhookSecret: strings.TrimSpace(secrets.StripeWebhookSecret) != "", EpusdtSecretKey: strings.TrimSpace(secrets.EpusdtSecretKey) != "",
	}
}

func applyManagedSecretPatch(current config.ManagedSecrets, patch ManagedSecretPatch) config.ManagedSecrets {
	apply := func(target *string, value *string) {
		if value != nil {
			*target = strings.TrimSpace(*value)
		}
	}
	apply(&current.S3AccessKey, patch.S3AccessKey)
	apply(&current.S3SecretKey, patch.S3SecretKey)
	apply(&current.GoogleClientSecret, patch.GoogleClientSecret)
	apply(&current.GitHubClientSecret, patch.GitHubClientSecret)
	apply(&current.TurnstileSecretKey, patch.TurnstileSecretKey)
	apply(&current.TelegramBotToken, patch.TelegramBotToken)
	apply(&current.SMTPPassword, patch.SMTPPassword)
	apply(&current.StripeSecretKey, patch.StripeSecretKey)
	apply(&current.StripeWebhookSecret, patch.StripeWebhookSecret)
	apply(&current.EpusdtSecretKey, patch.EpusdtSecretKey)
	return current
}

func validateManagedSecretRebinding(current, next config.ManagedConfig, secrets config.ManagedSecrets, patch ManagedSecretPatch) error {
	if normalizedEndpoint(current.S3.Endpoint) != normalizedEndpoint(next.S3.Endpoint) &&
		(strings.TrimSpace(secrets.S3AccessKey) != "" || strings.TrimSpace(secrets.S3SecretKey) != "") &&
		(patch.S3AccessKey == nil || patch.S3SecretKey == nil) {
		return E(http.StatusBadRequest, "secret_reentry_required", "S3 access key and secret key must be submitted again when the endpoint changes")
	}
	if (strings.TrimSpace(current.SMTP.Host) != strings.TrimSpace(next.SMTP.Host) || current.SMTP.Port != next.SMTP.Port ||
		strings.ToLower(strings.TrimSpace(current.SMTP.TLSMode)) != strings.ToLower(strings.TrimSpace(next.SMTP.TLSMode))) &&
		strings.TrimSpace(secrets.SMTPPassword) != "" && patch.SMTPPassword == nil {
		return E(http.StatusBadRequest, "secret_reentry_required", "SMTP password must be submitted again when the host, port, or TLS mode changes")
	}
	if normalizedEndpoint(current.Turnstile.VerifyURL) != normalizedEndpoint(next.Turnstile.VerifyURL) &&
		strings.TrimSpace(secrets.TurnstileSecretKey) != "" && patch.TurnstileSecretKey == nil {
		return E(http.StatusBadRequest, "secret_reentry_required", "Turnstile secret key must be submitted again when the verification URL changes")
	}
	if normalizedEndpoint(current.Telegram.APIBaseURL) != normalizedEndpoint(next.Telegram.APIBaseURL) &&
		strings.TrimSpace(secrets.TelegramBotToken) != "" && patch.TelegramBotToken == nil {
		return E(http.StatusBadRequest, "secret_reentry_required", "Telegram bot token must be submitted again when the API URL changes")
	}
	if normalizedEndpoint(current.Stripe.APIBaseURL) != normalizedEndpoint(next.Stripe.APIBaseURL) &&
		strings.TrimSpace(secrets.StripeSecretKey) != "" && patch.StripeSecretKey == nil {
		return E(http.StatusBadRequest, "secret_reentry_required", "Stripe secret key must be submitted again when the Stripe API URL changes")
	}
	if normalizedEndpoint(current.Epusdt.APIBaseURL) != normalizedEndpoint(next.Epusdt.APIBaseURL) &&
		strings.TrimSpace(secrets.EpusdtSecretKey) != "" && patch.EpusdtSecretKey == nil {
		return E(http.StatusBadRequest, "secret_reentry_required", "Epusdt secret key must be submitted again when the Epusdt API URL changes")
	}
	return nil
}

func normalizedEndpoint(value string) string {
	return strings.TrimRight(strings.TrimSpace(value), "/")
}

func (s *Service) nextRuntimeConfigUpdatedAtLocked() time.Time {
	next := s.now().UTC()
	if !next.After(s.runtimeConfig.UpdatedAt) {
		return s.runtimeConfig.UpdatedAt.Add(time.Nanosecond)
	}
	return next
}

func validateManagedConfigApplicable(managed config.ManagedConfig) error {
	scannerProvider := strings.ToLower(strings.TrimSpace(managed.Scanner.Provider))
	if scannerProvider == "clamav" && strings.TrimSpace(managed.Scanner.ClamAV.Addr) == "" {
		return E(http.StatusBadRequest, "invalid_scanner_config", "ClamAV address is required when scanner provider is clamav")
	}

	mailerProvider := strings.ToLower(strings.TrimSpace(managed.MailerProvider))
	if mailerProvider == "smtp" && strings.TrimSpace(managed.SMTP.Host) == "" {
		return E(http.StatusBadRequest, "invalid_mailer_config", "SMTP host is required when mailer provider is smtp")
	}
	return nil
}

func validateManagedConfigActivation(managed config.ManagedConfig, secrets config.ManagedSecrets, appEnv string) error {
	return validateManagedConfigActivationForFields(managed, secrets, appEnv, nil)
}

func validateManagedConfigActivationForFields(managed config.ManagedConfig, secrets config.ManagedSecrets, appEnv string, fields []string) error {
	if err := validateManagedConfigApplicable(managed); err != nil {
		return err
	}

	if appEnv != "production" {
		return nil
	}
	scoped := len(fields) > 0
	checkMailer := !scoped || containsAnyString(fields, "mailerProvider", "smtp")
	checkScanner := !scoped || containsAnyString(fields, "scanner")
	checkS3 := !scoped || containsAnyString(fields, "s3")

	mailerProvider := strings.ToLower(strings.TrimSpace(managed.MailerProvider))
	scannerProvider := strings.ToLower(strings.TrimSpace(managed.Scanner.Provider))
	if checkMailer {
		if mailerProvider != "smtp" {
			return E(http.StatusBadRequest, "invalid_mailer_config", "production mailer provider must be smtp")
		}
		if strings.EqualFold(strings.TrimSpace(managed.SMTP.TLSMode), "none") {
			return E(http.StatusBadRequest, "invalid_mailer_config", "production SMTP must use TLS or STARTTLS")
		}
		if strings.TrimSpace(secrets.SMTPPassword) == "" {
			return E(http.StatusBadRequest, "invalid_mailer_config", "production SMTP password is required")
		}
	}
	if checkScanner && scannerProvider != "clamav" {
		return E(http.StatusBadRequest, "invalid_scanner_config", "production scanner provider must be clamav")
	}
	if checkS3 && strings.TrimSpace(managed.S3.Endpoint) != "" {
		if err := validateManagedProductionEndpoint(managed.S3.Endpoint); err != nil {
			return E(http.StatusBadRequest, "invalid_s3_config", err.Error())
		}
	}
	return nil
}

func containsAnyString(values []string, targets ...string) bool {
	for _, value := range values {
		for _, target := range targets {
			if value == target {
				return true
			}
		}
	}
	return false
}

func validateManagedProductionEndpoint(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return fmt.Errorf("production object storage endpoint must use an HTTPS URL")
	}
	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(parsed.Hostname())), ".")
	if isLocalHost(host) || net.ParseIP(host) != nil {
		return fmt.Errorf("production object storage endpoint must not target localhost or an IP address")
	}
	for _, suffix := range []string{"example.com", "example.net", "example.org", "example.edu", "invalid", "test", "localhost"} {
		if host == suffix || strings.HasSuffix(host, "."+suffix) {
			return fmt.Errorf("production object storage endpoint must use a real service hostname")
		}
	}
	return nil
}

func normalizeManagedConfig(managed config.ManagedConfig, appEnv string) (config.ManagedConfig, error) {
	return normalizeManagedConfigForFields(managed, appEnv, nil)
}

func normalizeManagedConfigForFields(managed config.ManagedConfig, appEnv string, fields []string) (config.ManagedConfig, error) {
	scoped := len(fields) > 0
	isProd := appEnv == "production"
	requireSiteHTTPS := isProd && (!scoped || containsAnyString(fields, "site"))
	requireS3HTTPS := isProd && (!scoped || containsAnyString(fields, "s3"))
	requireGoogleHTTPS := isProd && (!scoped || containsAnyString(fields, "googleOAuth"))
	requireGitHubHTTPS := isProd && (!scoped || containsAnyString(fields, "githubOAuth"))
	requireTurnstileHTTPS := isProd && (!scoped || containsAnyString(fields, "turnstile"))
	requireTelegramHTTPS := isProd && (!scoped || containsAnyString(fields, "telegram"))
	requireStripeHTTPS := isProd && (!scoped || containsAnyString(fields, "stripe"))
	requireEpusdtHTTPS := isProd && (!scoped || containsAnyString(fields, "epusdt"))

	managed.Version = config.ManagedConfigVersion
	managed.Site.AppName = strings.TrimSpace(managed.Site.AppName)
	managed.Site.PublicURL = strings.TrimRight(strings.TrimSpace(managed.Site.PublicURL), "/")
	managed.Site.SupportEmail = strings.TrimSpace(managed.Site.SupportEmail)
	managed.Site.AbuseEmail = strings.TrimSpace(managed.Site.AbuseEmail)
	if managed.Site.AppName == "" {
		return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_site_config", "application name is required")
	}
	if err := validateManagedHTTPURL(managed.Site.PublicURL, requireSiteHTTPS); err != nil {
		return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_public_url", err.Error())
	}
	for _, address := range []string{managed.Site.SupportEmail, managed.Site.AbuseEmail} {
		if _, err := mail.ParseAddress(address); err != nil {
			return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_support_email", "support and abuse email addresses must be valid")
		}
	}
	managed.Site.CORSAllowedOrigins = normalizeOrigins(managed.Site.CORSAllowedOrigins)
	if len(managed.Site.CORSAllowedOrigins) == 0 {
		managed.Site.CORSAllowedOrigins = []string{managed.Site.PublicURL}
	}
	if managed.WorkerHeartbeatMaxAgeSeconds <= 0 {
		return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_worker_config", "worker heartbeat max age must be positive")
	}
	managed.S3.Endpoint = strings.TrimRight(strings.TrimSpace(managed.S3.Endpoint), "/")
	managed.S3.Bucket = strings.TrimSpace(managed.S3.Bucket)
	managed.S3.Region = strings.TrimSpace(managed.S3.Region)
	if managed.S3.Endpoint != "" {
		if err := validateManagedHTTPURL(managed.S3.Endpoint, requireS3HTTPS); err != nil {
			return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_s3_config", err.Error())
		}
	}
	managed.Scanner.Provider = strings.ToLower(strings.TrimSpace(managed.Scanner.Provider))
	if managed.Scanner.Provider != "heuristic" && managed.Scanner.Provider != "clamav" {
		return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_scanner_config", "scanner provider must be heuristic or clamav")
	}
	if managed.Scanner.ClamAV.Timeout <= 0 {
		return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_scanner_config", "scanner timeout must be positive")
	}
	managed.MailerProvider = strings.ToLower(strings.TrimSpace(managed.MailerProvider))
	if managed.MailerProvider != "log" && managed.MailerProvider != "smtp" {
		return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_mailer_config", "mailer provider must be log or smtp")
	}
	managed.SMTP.TLSMode = strings.ToLower(strings.TrimSpace(managed.SMTP.TLSMode))
	managed.SMTP.Host = strings.TrimSpace(managed.SMTP.Host)
	managed.SMTP.Username = strings.TrimSpace(managed.SMTP.Username)
	managed.SMTP.FromEmail = strings.TrimSpace(managed.SMTP.FromEmail)
	managed.SMTP.FromName = strings.TrimSpace(managed.SMTP.FromName)
	if managed.SMTP.TLSMode != "none" && managed.SMTP.TLSMode != "starttls" && managed.SMTP.TLSMode != "tls" {
		return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_mailer_config", "SMTP TLS mode must be none, starttls, or tls")
	}
	if managed.SMTP.Port <= 0 || managed.SMTP.Port > 65535 {
		return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_mailer_config", "SMTP port is invalid")
	}
	if _, err := mail.ParseAddress(managed.SMTP.FromEmail); err != nil {
		return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_mailer_config", "SMTP from email is invalid")
	}
	managed.GoogleOAuth.RedirectURL = strings.TrimSpace(managed.GoogleOAuth.RedirectURL)
	managed.GitHubOAuth.RedirectURL = strings.TrimSpace(managed.GitHubOAuth.RedirectURL)
	managed.Turnstile.VerifyURL = strings.TrimRight(strings.TrimSpace(managed.Turnstile.VerifyURL), "/")
	managed.Telegram.APIBaseURL = strings.TrimRight(strings.TrimSpace(managed.Telegram.APIBaseURL), "/")
	managed.Stripe.APIBaseURL = strings.TrimRight(strings.TrimSpace(managed.Stripe.APIBaseURL), "/")
	managed.Epusdt.APIBaseURL = strings.TrimRight(strings.TrimSpace(managed.Epusdt.APIBaseURL), "/")
	if isProd {
		if managed.Turnstile.VerifyURL == "" {
			managed.Turnstile.VerifyURL = config.DefaultTurnstileVerifyURL
		}
		if requireTurnstileHTTPS && managed.Turnstile.VerifyURL != config.DefaultTurnstileVerifyURL {
			return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_provider_url", "production Turnstile verification URL must use the official Cloudflare endpoint")
		}
		if managed.Telegram.APIBaseURL == "" {
			managed.Telegram.APIBaseURL = config.DefaultTelegramAPIBaseURL
		}
		if requireTelegramHTTPS && managed.Telegram.APIBaseURL != config.DefaultTelegramAPIBaseURL {
			return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_provider_url", "production Telegram API URL must use the official endpoint")
		}
	}
	for _, candidate := range []struct {
		raw          string
		requireHTTPS bool
	}{
		{raw: managed.GoogleOAuth.RedirectURL, requireHTTPS: requireGoogleHTTPS},
		{raw: managed.GitHubOAuth.RedirectURL, requireHTTPS: requireGitHubHTTPS},
		{raw: managed.Turnstile.VerifyURL, requireHTTPS: requireTurnstileHTTPS},
		{raw: managed.Telegram.APIBaseURL, requireHTTPS: requireTelegramHTTPS},
		{raw: managed.Stripe.APIBaseURL, requireHTTPS: requireStripeHTTPS},
		{raw: managed.Epusdt.APIBaseURL, requireHTTPS: requireEpusdtHTTPS},
	} {
		if strings.TrimSpace(candidate.raw) != "" {
			if err := validateManagedHTTPURL(candidate.raw, candidate.requireHTTPS); err != nil {
				return config.ManagedConfig{}, E(http.StatusBadRequest, "invalid_provider_url", err.Error())
			}
		}
	}
	normalizedSEO, err := normalizeManagedSEOConfig(managed.SEO)
	if err != nil {
		return config.ManagedConfig{}, err
	}
	managed.SEO = normalizedSEO
	return managed, nil
}

func extractMetaContentToken(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if !strings.Contains(trimmed, "<") {
		return trimmed
	}
	lower := strings.ToLower(trimmed)
	idx := strings.Index(lower, "content=")
	if idx < 0 {
		return trimmed
	}
	rest := strings.TrimSpace(trimmed[idx+len("content="):])
	if len(rest) < 2 {
		return trimmed
	}
	quote := rest[0]
	if quote != '"' && quote != '\'' {
		return trimmed
	}
	end := strings.IndexByte(rest[1:], quote)
	if end < 0 {
		return trimmed
	}
	return strings.TrimSpace(rest[1 : 1+end])
}

func isSafeVerificationToken(value string) bool {
	if len(value) == 0 || len(value) > 128 {
		return false
	}
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' || ch == '.' {
			continue
		}
		return false
	}
	return true
}

func isSafeIndexNowKey(value string) bool {
	if len(value) < 8 || len(value) > 128 {
		return false
	}
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' {
			continue
		}
		return false
	}
	return true
}

func isSafeGA4MeasurementID(value string) bool {
	if !strings.HasPrefix(value, "G-") || len(value) < 6 || len(value) > 34 {
		return false
	}
	suffix := value[2:]
	for i := 0; i < len(suffix); i++ {
		ch := suffix[i]
		if (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
			continue
		}
		return false
	}
	return true
}

func isSafeHexToken(value string, minLen int, maxLen int) bool {
	if len(value) < minLen || len(value) > maxLen {
		return false
	}
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') {
			continue
		}
		return false
	}
	return true
}

func normalizeManagedSEOConfig(seo config.SEOConfig) (config.SEOConfig, error) {
	seo.GoogleSiteVerification = extractMetaContentToken(seo.GoogleSiteVerification)
	if seo.GoogleSiteVerification != "" && !isSafeVerificationToken(seo.GoogleSiteVerification) {
		return config.SEOConfig{}, E(http.StatusBadRequest, "invalid_seo_config", "Google site verification token must contain only letters, numbers, hyphens, underscores, or dots")
	}
	seo.BingSiteVerification = extractMetaContentToken(seo.BingSiteVerification)
	if seo.BingSiteVerification != "" && !isSafeVerificationToken(seo.BingSiteVerification) {
		return config.SEOConfig{}, E(http.StatusBadRequest, "invalid_seo_config", "Bing site verification token must contain only letters, numbers, hyphens, underscores, or dots")
	}
	seo.IndexNowKey = strings.TrimSpace(seo.IndexNowKey)
	if seo.IndexNowKey != "" && !isSafeIndexNowKey(seo.IndexNowKey) {
		return config.SEOConfig{}, E(http.StatusBadRequest, "invalid_seo_config", "IndexNow key must be 8-128 characters using letters, numbers, or hyphens")
	}
	seo.GA4MeasurementID = strings.ToUpper(strings.TrimSpace(seo.GA4MeasurementID))
	if seo.GA4MeasurementID != "" && !isSafeGA4MeasurementID(seo.GA4MeasurementID) {
		return config.SEOConfig{}, E(http.StatusBadRequest, "invalid_seo_config", "GA4 Measurement ID must match G-XXXXXXXXXX")
	}
	seo.CloudflareBeaconToken = strings.ToLower(strings.TrimSpace(seo.CloudflareBeaconToken))
	if seo.CloudflareBeaconToken != "" && !isSafeHexToken(seo.CloudflareBeaconToken, 16, 64) {
		return config.SEOConfig{}, E(http.StatusBadRequest, "invalid_seo_config", "Cloudflare Web Analytics token must be a 16-64 character hexadecimal token")
	}
	return seo, nil
}

func validateManagedHTTPURL(raw string, requireHTTPS bool) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("URL must be an absolute HTTP or HTTPS URL")
	}
	if requireHTTPS && parsed.Scheme != "https" {
		return fmt.Errorf("production URL must use HTTPS")
	}
	if parsed.User != nil {
		return fmt.Errorf("URL must not contain embedded credentials")
	}
	if parsed.Fragment != "" {
		return fmt.Errorf("URL must not contain a fragment")
	}
	return nil
}

func normalizeOrigins(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimRight(strings.TrimSpace(value), "/")
		parsed, err := url.Parse(value)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.Path != "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func managedConfigAuditMetadata(managed config.ManagedConfig, secrets config.ManagedSecrets) map[string]any {
	status := managedSecretStatus(secrets)
	return map[string]any{
		"publicUrl":         managed.Site.PublicURL,
		"mailerProvider":    managed.MailerProvider,
		"scannerProvider":   managed.Scanner.Provider,
		"stripeEnabled":     managed.StripeEnabled,
		"epusdtEnabled":     managed.EpusdtEnabled,
		"gscVerified":       managed.SEO.GoogleSiteVerification != "",
		"bingVerified":      managed.SEO.BingSiteVerification != "",
		"indexNowEnabled":   managed.SEO.IndexNowKey != "",
		"ga4Enabled":        managed.SEO.GA4MeasurementID != "",
		"cfAnalytics":       managed.SEO.CloudflareBeaconToken != "",
		"secretsConfigured": status,
	}
}

func (s *Service) AdminUpdateManagedConfig(actorID string, update ManagedConfigUpdate) (ManagedConfigView, error) {
	return s.AdminUpdateManagedConfigWithContext(context.Background(), actorID, update)
}

func (s *Service) AdminManagedConfig(actorID string) (ManagedConfigView, error) {
	return s.AdminManagedConfigWithContext(context.Background(), actorID)
}
