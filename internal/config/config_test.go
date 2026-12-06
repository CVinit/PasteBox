package config

import (
	"encoding/base64"
	"log/slog"
	"testing"
)

func TestDecodeConfigEncryptionKey(t *testing.T) {
	raw := []byte("01234567890123456789012345678901")
	cfg := Config{AppEnv: "production", ConfigEncryptionKey: base64.StdEncoding.EncodeToString(raw)}
	decoded, err := cfg.DecodeConfigEncryptionKey()
	if err != nil {
		t.Fatalf("decode config key: %v", err)
	}
	if string(decoded) != string(raw) {
		t.Fatal("unexpected decoded key")
	}
	cfg.ConfigEncryptionKey = "short"
	if _, err := cfg.DecodeConfigEncryptionKey(); err == nil {
		t.Fatal("expected invalid production key to fail")
	}
	cfg.ConfigEncryptionKey = ""
	if _, err := cfg.DecodeConfigEncryptionKey(); err == nil {
		t.Fatal("expected missing production key to fail")
	}
}

func TestFromEnvUsesPasteBoxDefaults(t *testing.T) {
	t.Setenv("PASTEBOX_APP_NAME", "")
	t.Setenv("PASTEBOX_HTTP_ADDR", "")
	t.Setenv("PASTEBOX_STRIPE_ENABLED", "")

	cfg := FromEnv()

	if cfg.AppName != "PasteBox" {
		t.Fatalf("expected PasteBox app name, got %q", cfg.AppName)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("expected default HTTP address, got %q", cfg.HTTPAddr)
	}
	if cfg.HTTPReadTimeoutSeconds != 0 || cfg.HTTPWriteTimeoutSeconds != 0 {
		t.Fatalf("expected streaming HTTP timeouts to default to 0, got read=%d write=%d", cfg.HTTPReadTimeoutSeconds, cfg.HTTPWriteTimeoutSeconds)
	}
	if cfg.StripeEnabled {
		t.Fatal("expected Stripe to be disabled by default")
	}
}

func TestFromEnvParsesBooleansAndLogLevel(t *testing.T) {
	t.Setenv("PASTEBOX_S3_REGION", "auto")
	t.Setenv("PASTEBOX_S3_USE_PATH_STYLE", "false")
	t.Setenv("PASTEBOX_SCANNER_PROVIDER", "clamav")
	t.Setenv("PASTEBOX_CLAMAV_ADDR", "clamav:3310")
	t.Setenv("PASTEBOX_CLAMAV_TIMEOUT_SECONDS", "45")
	t.Setenv("PASTEBOX_EPUSDT_ENABLED", "true")
	t.Setenv("PASTEBOX_LOG_LEVEL", "DEBUG")
	t.Setenv("PASTEBOX_HTTP_READ_TIMEOUT_SECONDS", "120")
	t.Setenv("PASTEBOX_HTTP_WRITE_TIMEOUT_SECONDS", "300")
	t.Setenv("PASTEBOX_PUBLIC_URL", "https://pastebox.example.com")
	t.Setenv("PASTEBOX_CORS_ALLOWED_ORIGINS", "https://pastebox.example.com, https://admin.pastebox.example.com, https://pastebox.example.com")
	t.Setenv("PASTEBOX_TRUSTED_PROXY_CIDRS", "127.0.0.1/32, 172.16.0.0/12,127.0.0.1/32")
	t.Setenv("PASTEBOX_RATE_LIMIT_ENABLED", "true")
	t.Setenv("PASTEBOX_RATE_LIMIT_WINDOW_SECONDS", "120")
	t.Setenv("PASTEBOX_RATE_LIMIT_AUTH", "10")
	t.Setenv("PASTEBOX_RATE_LIMIT_WRITE", "20")
	t.Setenv("PASTEBOX_RATE_LIMIT_UPLOAD", "30")
	t.Setenv("PASTEBOX_RATE_LIMIT_DOWNLOAD", "40")
	t.Setenv("PASTEBOX_RATE_LIMIT_WEBHOOK", "50")
	t.Setenv("PASTEBOX_WORKER_ID", "worker-a")
	t.Setenv("PASTEBOX_WORKER_HEARTBEAT_MAX_AGE_SECONDS", "90")
	t.Setenv("PASTEBOX_SUPPORT_EMAIL", "support@pastebox.example.com")
	t.Setenv("PASTEBOX_ABUSE_EMAIL", "abuse@pastebox.example.com")
	t.Setenv("PASTEBOX_CSRF_SECRET", "test-csrf-secret")
	t.Setenv("PASTEBOX_METRICS_TOKEN", "metrics-token")
	t.Setenv("PASTEBOX_GOOGLE_OAUTH_CLIENT_ID", "google-client-id")
	t.Setenv("PASTEBOX_GOOGLE_OAUTH_CLIENT_SECRET", "google-client-secret")
	t.Setenv("PASTEBOX_GITHUB_OAUTH_CLIENT_ID", "github-client-id")
	t.Setenv("PASTEBOX_GITHUB_OAUTH_CLIENT_SECRET", "github-client-secret")
	t.Setenv("PASTEBOX_MAILER_PROVIDER", "smtp")
	t.Setenv("PASTEBOX_SMTP_HOST", "smtp.example.com")
	t.Setenv("PASTEBOX_SMTP_PORT", "587")
	t.Setenv("PASTEBOX_SMTP_USERNAME", "smtp-user")
	t.Setenv("PASTEBOX_SMTP_PASSWORD", "smtp-secret")
	t.Setenv("PASTEBOX_SMTP_FROM_EMAIL", "noreply@pastebox.example.com")
	t.Setenv("PASTEBOX_SMTP_FROM_NAME", "PasteBox Mail")
	t.Setenv("PASTEBOX_SMTP_TLS_MODE", "tls")
	t.Setenv("PASTEBOX_STRIPE_ENABLED", "true")
	t.Setenv("PASTEBOX_STRIPE_WEBHOOK_SECRET", "whsec_test")
	t.Setenv("PASTEBOX_STRIPE_CHECKOUT_URL_TEMPLATE", "https://checkout.stripe.test/session?order_id={order_id}")
	t.Setenv("PASTEBOX_EPUSDT_PID", "1000")
	t.Setenv("PASTEBOX_EPUSDT_SECRET_KEY", "epusdt-secret")
	t.Setenv("PASTEBOX_EPUSDT_CHECKOUT_URL_TEMPLATE", "https://epusdt.test/pay?order_id={order_id}")
	t.Setenv("PASTEBOX_EPUSDT_ADDRESS", "TREALUSDTADDRESS")
	t.Setenv("PASTEBOX_EPUSDT_CHAIN", "USDT-TRC20")

	cfg := FromEnv()

	if cfg.S3.UsePathStyle {
		t.Fatal("expected S3 path-style flag to parse as false")
	}
	if cfg.S3.Region != "auto" {
		t.Fatalf("expected S3 region from env, got %q", cfg.S3.Region)
	}
	if cfg.Scanner.Provider != "clamav" || cfg.Scanner.ClamAV.Addr != "clamav:3310" || cfg.Scanner.ClamAV.Timeout != 45 {
		t.Fatalf("expected scanner settings from env, got %#v", cfg.Scanner)
	}
	if !cfg.EpusdtEnabled {
		t.Fatal("expected Epusdt flag to parse as true")
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Fatalf("expected debug log level, got %s", cfg.LogLevel)
	}
	if cfg.HTTPReadTimeoutSeconds != 120 || cfg.HTTPWriteTimeoutSeconds != 300 {
		t.Fatalf("expected HTTP timeout settings from env, got read=%d write=%d", cfg.HTTPReadTimeoutSeconds, cfg.HTTPWriteTimeoutSeconds)
	}
	if cfg.CSRFSecret != "test-csrf-secret" {
		t.Fatalf("expected CSRF secret from env, got %q", cfg.CSRFSecret)
	}
	if cfg.MetricsToken != "metrics-token" {
		t.Fatalf("expected metrics token from env, got %q", cfg.MetricsToken)
	}
	if cfg.SupportEmail != "support@pastebox.example.com" || cfg.AbuseEmail != "abuse@pastebox.example.com" {
		t.Fatalf("expected public support contacts from env, got support=%q abuse=%q", cfg.SupportEmail, cfg.AbuseEmail)
	}
	if cfg.GoogleOAuth.ClientID != "google-client-id" || cfg.GoogleOAuth.ClientSecret != "google-client-secret" {
		t.Fatalf("expected Google OAuth credentials from env, got %#v", cfg.GoogleOAuth)
	}
	if cfg.GoogleOAuth.RedirectURL != "https://pastebox.example.com/api/v1/auth/google/callback" {
		t.Fatalf("expected default Google OAuth redirect URL from public URL, got %q", cfg.GoogleOAuth.RedirectURL)
	}
	if cfg.GitHubOAuth.ClientID != "github-client-id" || cfg.GitHubOAuth.ClientSecret != "github-client-secret" {
		t.Fatalf("expected GitHub OAuth credentials from env, got %#v", cfg.GitHubOAuth)
	}
	if cfg.GitHubOAuth.RedirectURL != "https://pastebox.example.com/api/v1/auth/github/callback" {
		t.Fatalf("expected default GitHub OAuth redirect URL from public URL, got %q", cfg.GitHubOAuth.RedirectURL)
	}
	if len(cfg.CORSAllowedOrigins) != 2 || cfg.CORSAllowedOrigins[0] != "https://pastebox.example.com" || cfg.CORSAllowedOrigins[1] != "https://admin.pastebox.example.com" {
		t.Fatalf("expected parsed CORS origins from env, got %#v", cfg.CORSAllowedOrigins)
	}
	if len(cfg.TrustedProxyCIDRs) != 2 || cfg.TrustedProxyCIDRs[0] != "127.0.0.1/32" || cfg.TrustedProxyCIDRs[1] != "172.16.0.0/12" {
		t.Fatalf("expected parsed trusted proxy CIDRs from env, got %#v", cfg.TrustedProxyCIDRs)
	}
	if !cfg.RateLimit.Enabled || cfg.RateLimit.WindowSeconds != 120 || cfg.RateLimit.AuthLimit != 10 || cfg.RateLimit.WriteLimit != 20 || cfg.RateLimit.UploadLimit != 30 || cfg.RateLimit.DownloadLimit != 40 || cfg.RateLimit.WebhookLimit != 50 {
		t.Fatalf("expected parsed rate limits from env, got %#v", cfg.RateLimit)
	}
	if cfg.WorkerID != "worker-a" || cfg.WorkerHeartbeatMaxAgeSeconds != 90 {
		t.Fatalf("expected worker heartbeat settings from env, got id=%q maxAge=%d", cfg.WorkerID, cfg.WorkerHeartbeatMaxAgeSeconds)
	}
	if cfg.MailerProvider != "smtp" || cfg.SMTP.Host != "smtp.example.com" || cfg.SMTP.Port != 587 {
		t.Fatalf("expected SMTP settings from env, got provider=%q smtp=%#v", cfg.MailerProvider, cfg.SMTP)
	}
	if cfg.SMTP.Username != "smtp-user" || cfg.SMTP.Password != "smtp-secret" || cfg.SMTP.FromEmail != "noreply@pastebox.example.com" || cfg.SMTP.FromName != "PasteBox Mail" || cfg.SMTP.TLSMode != "tls" {
		t.Fatalf("unexpected SMTP config: %#v", cfg.SMTP)
	}
	if !cfg.StripeEnabled || cfg.Stripe.WebhookSecret != "whsec_test" || cfg.Stripe.CheckoutURLTemplate != "https://checkout.stripe.test/session?order_id={order_id}" {
		t.Fatalf("expected Stripe settings from env, got enabled=%v stripe=%#v", cfg.StripeEnabled, cfg.Stripe)
	}
	if cfg.Epusdt.PID != "1000" || cfg.Epusdt.SecretKey != "epusdt-secret" || cfg.Epusdt.CheckoutURLTemplate != "https://epusdt.test/pay?order_id={order_id}" || cfg.Epusdt.Address != "TREALUSDTADDRESS" || cfg.Epusdt.Chain != "USDT-TRC20" {
		t.Fatalf("expected Epusdt settings from env, got %#v", cfg.Epusdt)
	}
}

func TestFromEnvDefaultsCORSOriginsToPublicOrigin(t *testing.T) {
	t.Setenv("PASTEBOX_PUBLIC_URL", "https://pastebox.example.com/app")
	t.Setenv("PASTEBOX_CORS_ALLOWED_ORIGINS", "")

	cfg := FromEnv()

	if len(cfg.CORSAllowedOrigins) != 1 || cfg.CORSAllowedOrigins[0] != "https://pastebox.example.com" {
		t.Fatalf("expected CORS default to use public origin only, got %#v", cfg.CORSAllowedOrigins)
	}
}

func TestFromEnvParsesPoolRedisAndS3PresignSettings(t *testing.T) {
	t.Setenv("PASTEBOX_DB_MAX_CONNS", "64")
	t.Setenv("PASTEBOX_REDIS_PASSWORD", "redis-secret")
	t.Setenv("PASTEBOX_S3_PRESIGN_DOWNLOADS", "true")

	cfg := FromEnv()
	if cfg.DatabaseMaxConns != 64 {
		t.Fatalf("expected DatabaseMaxConns=64, got %d", cfg.DatabaseMaxConns)
	}
	if cfg.RedisPassword != "redis-secret" {
		t.Fatalf("expected RedisPassword from env, got %q", cfg.RedisPassword)
	}
	if !cfg.S3.PresignDownloads {
		t.Fatal("expected S3.PresignDownloads to parse as true")
	}

	managed, secrets := ManagedFromConfig(cfg)
	if !managed.S3.PresignDownloads {
		t.Fatal("expected ManagedS3Config.PresignDownloads to preserve true")
	}
	applied := ApplyManaged(Config{}, managed, secrets)
	if !applied.S3.PresignDownloads {
		t.Fatal("expected ApplyManaged to preserve S3.PresignDownloads")
	}
}
