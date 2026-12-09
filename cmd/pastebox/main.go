package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/mail"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pastebox/internal/app"
	"pastebox/internal/config"
	"pastebox/internal/configcrypto"
	"pastebox/internal/httpserver"
	"pastebox/internal/mailer"
	"pastebox/internal/objectstore"
	"pastebox/internal/postgres"
	"pastebox/internal/redisstore"
	"pastebox/internal/scanner"
	"pastebox/internal/worker"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "api":
			return runAPI(stdout)
		case "admin":
			return runAdmin(args[1:], stdout, stderr)
		case "migrate":
			return runMigrate(args[1:], stdout, stderr)
		case "preflight":
			return runPreflight(args[1:], stdout, stderr)
		case "worker":
			return runWorker(args[1:], stdout, stderr)
		case "send":
			return runSend(args[1:], stdout, stderr)
		case "help", "-h", "--help":
			printUsage(stdout)
			return 0
		default:
			fmt.Fprintf(stderr, "unknown command %q\n", args[0])
			printUsage(stderr)
			return 2
		}
	}

	return runAPI(stdout)
}

func runAPI(stdout io.Writer) int {
	cfg := config.FromEnv()
	logLevel := newLogLevelVar(cfg.LogLevel)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))

	startupCtx, startupCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer startupCancel()
	service, pool, objects, err := newProductionService(startupCtx, cfg)
	if err != nil {
		logger.Error("service setup failed", "error", err)
		return 1
	}
	defer pool.Close()
	if err := service.SetRuntimeConfigChangeHook(func(runtimeCfg app.RuntimeConfig, effective config.Config) error {
		applyRuntimeLogLevel(runtimeCfg.LogLevel, logLevel, logger)
		if err := objects.Update(effective.S3); err != nil {
			return fmt.Errorf("update object storage config: %w", err)
		}
		return nil
	}); err != nil {
		logger.Error("runtime config hook setup failed", "error", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	redisClient := newRedisClient(cfg)
	defer redisClient.Close()

	apiHandler := httpserver.NewWithServiceAndReadiness(cfg, logger, service, productionReadinessChecker(cfg, service, pool, objects, redisClient))
	apiHandler.AttachRedis(ctx, redisClient)
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           apiHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       httpServerTimeout(cfg.HTTPReadTimeoutSeconds),
		WriteTimeout:      httpServerTimeout(cfg.HTTPWriteTimeoutSeconds),
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("pastebox api listening", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	go runRuntimeLogLevelSyncLoop(ctx, service, logLevel, logger, 10*time.Second)
	go runRuntimeAlertLoop(ctx, service, logger, time.Minute)

	select {
	case <-ctx.Done():
	case err := <-errCh:
		logger.Error("api server failed", "error", err)
		return 1
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// The open status subscriptions end with the process, so a restart does not
	// wait out the shutdown timeout on a page that is watching a send.
	apiHandler.ShutdownStatusStreams()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("api server shutdown failed", "error", err)
		return 1
	}

	logger.Info("api server stopped")
	return 0
}

func httpServerTimeout(seconds int) time.Duration {
	if seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

func newLogLevelVar(level slog.Level) *slog.LevelVar {
	var levelVar slog.LevelVar
	levelVar.Set(level)
	return &levelVar
}

func runtimeSlogLevel(levelName string) (slog.Level, string, bool) {
	normalized, ok := app.NormalizeRuntimeLogLevel(levelName)
	if !ok {
		return slog.LevelInfo, "", false
	}
	switch normalized {
	case app.RuntimeLogLevelDebug:
		return slog.LevelDebug, normalized, true
	case app.RuntimeLogLevelInfo:
		return slog.LevelInfo, normalized, true
	case app.RuntimeLogLevelWarn:
		return slog.LevelWarn, normalized, true
	case app.RuntimeLogLevelError:
		return slog.LevelError, normalized, true
	default:
		return slog.LevelInfo, "", false
	}
}

func applyRuntimeLogLevel(levelName string, levelVar *slog.LevelVar, logger *slog.Logger) {
	if levelVar == nil {
		return
	}
	level, normalized, ok := runtimeSlogLevel(levelName)
	if !ok {
		if logger != nil {
			logger.Warn("runtime log level ignored", "level", levelName)
		}
		return
	}
	if levelVar.Level() == level {
		return
	}
	oldLevel := strings.ToLower(levelVar.Level().String())
	levelVar.Set(level)
	if logger != nil {
		logger.Info("runtime log level changed", "old_level", oldLevel, "new_level", normalized)
	}
}

type objectHealthChecker interface {
	Health(ctx context.Context) error
}

func newRedisClient(cfg config.Config) *redisstore.Client {
	if strings.TrimSpace(cfg.RedisAddr) == "" {
		return nil
	}
	return redisstore.New(redisstore.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
	})
}

func productionReadinessChecker(root config.Config, service *app.Service, pool *pgxpool.Pool, objects objectHealthChecker, redisClient *redisstore.Client) httpserver.ReadinessChecker {
	return func(ctx context.Context) []httpserver.ReadinessComponent {
		cfg := root
		if service != nil {
			cfg = service.EffectiveConfig()
		}
		components := []httpserver.ReadinessComponent{
			readinessCheck(ctx, "database", func(checkCtx context.Context) error {
				return pool.Ping(checkCtx)
			}),
			readinessCheck(ctx, "object_storage", func(checkCtx context.Context) error {
				if objects == nil {
					return errors.New("object storage health check is not configured")
				}
				return objects.Health(checkCtx)
			}),
			readinessCheck(ctx, "redis", func(checkCtx context.Context) error {
				if redisClient != nil && redisClient.Addr() == strings.TrimSpace(cfg.RedisAddr) {
					return redisClient.Ping(checkCtx)
				}
				temp := redisstore.New(redisstore.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword})
				defer temp.Close()
				return temp.Ping(checkCtx)
			}),
			scannerReadinessComponent(ctx, cfg),
			readinessCheck(ctx, "worker_queue", func(checkCtx context.Context) error {
				_, err := postgres.NewJobStore(pool).ListRunnableJobs(checkCtx, 1, time.Now().UTC())
				return err
			}),
		}
		components = append(components, workerReadinessComponent(ctx, cfg, postgres.NewWorkerHeartbeatStore(pool), time.Now().UTC()))
		if strings.EqualFold(strings.TrimSpace(cfg.MailerProvider), "smtp") {
			components = append(components, readinessCheck(ctx, "mail", func(checkCtx context.Context) error {
				return tcpReadiness(checkCtx, net.JoinHostPort(cfg.SMTP.Host, strconv.Itoa(cfg.SMTP.Port)))
			}))
		} else {
			components = append(components, mailReadinessNotConfigured(cfg))
		}
		return components
	}
}

type workerHeartbeatReader interface {
	LastWorkerHeartbeat(ctx context.Context) (postgres.WorkerHeartbeat, error)
}

func workerReadinessComponent(ctx context.Context, cfg config.Config, heartbeats workerHeartbeatReader, now time.Time) httpserver.ReadinessComponent {
	if cfg.AppEnv != "production" {
		return httpserver.ReadinessComponent{Name: "worker", Status: "skipped", Message: "worker heartbeat is required in production"}
	}
	return readinessCheck(ctx, "worker", func(checkCtx context.Context) error {
		return validateWorkerHeartbeat(checkCtx, cfg, heartbeats, now)
	})
}

func validateWorkerHeartbeat(ctx context.Context, cfg config.Config, heartbeats workerHeartbeatReader, now time.Time) error {
	if heartbeats == nil {
		return errors.New("worker heartbeat store is not configured")
	}
	maxAge := time.Duration(cfg.WorkerHeartbeatMaxAgeSeconds) * time.Second
	if maxAge <= 0 {
		return errors.New("worker heartbeat max age must be positive")
	}
	heartbeat, err := heartbeats.LastWorkerHeartbeat(ctx)
	if err != nil {
		if errors.Is(err, app.ErrStoreNotFound) {
			return errors.New("worker heartbeat is missing")
		}
		return err
	}
	age := now.Sub(heartbeat.LastSeenAt)
	if age < 0 {
		age = 0
	}
	if age > maxAge {
		return fmt.Errorf("worker heartbeat stale: last seen %s ago by %s", age.Round(time.Second), heartbeat.WorkerID)
	}
	return nil
}

func mailReadinessNotConfigured(cfg config.Config) httpserver.ReadinessComponent {
	if cfg.AppEnv == "production" {
		return httpserver.ReadinessComponent{Name: "mail", Status: "fail", Message: "smtp provider is required in production"}
	}
	return httpserver.ReadinessComponent{Name: "mail", Status: "skipped", Message: "smtp provider is not configured"}
}

func scannerReadinessComponent(ctx context.Context, cfg config.Config) httpserver.ReadinessComponent {
	if strings.EqualFold(strings.TrimSpace(cfg.Scanner.Provider), "clamav") {
		return readinessCheck(ctx, "scanner", func(checkCtx context.Context) error {
			return tcpReadiness(checkCtx, cfg.Scanner.ClamAV.Addr)
		})
	}
	if cfg.AppEnv == "production" {
		return httpserver.ReadinessComponent{Name: "scanner", Status: "fail", Message: "clamav scanner is required in production"}
	}
	return httpserver.ReadinessComponent{Name: "scanner", Status: "skipped", Message: "clamav scanner is not configured"}
}

func readinessCheck(ctx context.Context, name string, check func(context.Context) error) httpserver.ReadinessComponent {
	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := check(checkCtx); err != nil {
		return httpserver.ReadinessComponent{Name: name, Status: "fail", Message: err.Error()}
	}
	return httpserver.ReadinessComponent{Name: name, Status: "ok"}
}

func tcpReadiness(ctx context.Context, address string) error {
	if strings.TrimSpace(address) == "" {
		return errors.New("address is not configured")
	}
	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}
	return conn.Close()
}

func parsePostgresPoolConfig(cfg config.Config) (*pgxpool.Config, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if cfg.DatabaseMaxConns > 0 {
		poolCfg.MaxConns = int32(cfg.DatabaseMaxConns)
		if poolCfg.MinConns > poolCfg.MaxConns {
			poolCfg.MinConns = poolCfg.MaxConns
		}
	}
	return poolCfg, nil
}

func openPostgresPool(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	poolCfg, err := parsePostgresPoolConfig(cfg)
	if err != nil {
		return nil, err
	}
	return pgxpool.NewWithConfig(ctx, poolCfg)
}

func newProductionService(ctx context.Context, cfg config.Config) (*app.Service, *pgxpool.Pool, *objectstore.DynamicS3Store, error) {
	key, err := cfg.DecodeConfigEncryptionKey()
	if err != nil {
		return nil, nil, nil, err
	}
	cipher, err := configcrypto.New(key)
	if err != nil {
		return nil, nil, nil, err
	}
	pool, err := openPostgresPool(ctx, cfg)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("postgres pool setup: %w", err)
	}
	objects := objectstore.NewDynamicS3Store()
	attachmentStore := postgres.NewAttachmentStore(pool)
	service, err := app.NewWithStorage(ctx, cfg, app.Stores{
		Auth: app.AuthStores{
			Users:           postgres.NewUserStore(pool),
			Sessions:        postgres.NewSessionStore(pool),
			Tokens:          postgres.NewAuthTokenStore(pool),
			LoginFailures:   postgres.NewLoginFailureStore(pool),
			OAuthIdentities: postgres.NewOAuthIdentityStore(pool),
			APITokens:       postgres.NewAPITokenStore(pool),
		},
		Content: app.ContentStores{
			Pastes:         postgres.NewPasteStore(pool),
			Attachments:    attachmentStore,
			ObjectRefs:     attachmentStore,
			Shares:         postgres.NewShareStore(pool),
			Transfers:      postgres.NewTransferStore(pool),
			PickupAttempts: postgres.NewPickupAttemptStore(pool),
			AccountStatus:  postgres.NewAccountStatusStore(pool),
		},
		Objects: objects,
		Operational: app.OperationalStores{
			Orders:        postgres.NewOrderStore(pool),
			WebhookEvents: postgres.NewWebhookEventStore(pool),
			Reports:       postgres.NewReportStore(pool),
			Queues:        postgres.NewJobStore(pool),
			Mails:         postgres.NewMailStore(pool),
		},
		DailyMetrics:         postgres.NewDailyMetricStore(pool),
		SEOTraffic:           postgres.NewSEOTrafficStore(pool),
		Catalog:              postgres.NewCatalogStore(pool),
		AuditLogs:            postgres.NewAuditLogStore(pool),
		RuntimeConfigs:       postgres.NewRuntimeConfigStore(pool, cipher),
		Redemptions:          postgres.NewRedemptionStore(pool),
		BusinessTransactions: postgres.NewBusinessTransactionStore(pool),
		AlertEvents:          postgres.NewAlertEventStore(pool),
		WorkerHeartbeats:     postgresWorkerHeartbeatAdapter{store: postgres.NewWorkerHeartbeatStore(pool)},
	})
	if err != nil {
		pool.Close()
		return nil, nil, nil, err
	}
	service.SetScannerHealthCheck(func(checkCtx context.Context, scannerCfg config.ScannerConfig) error {
		timeout := time.Duration(scannerCfg.ClamAV.Timeout) * time.Second
		if timeout <= 0 || timeout > 5*time.Second {
			timeout = 5 * time.Second
		}
		return scanner.PingClamAV(checkCtx, scannerCfg.ClamAV.Addr, timeout)
	})
	if err := objects.Update(service.EffectiveConfig().S3); err != nil {
		pool.Close()
		return nil, nil, nil, fmt.Errorf("object store setup: %w", err)
	}
	return service, pool, objects, nil
}

type postgresWorkerHeartbeatAdapter struct {
	store *postgres.WorkerHeartbeatStore
}

func (a postgresWorkerHeartbeatAdapter) LastWorkerHeartbeat(ctx context.Context) (app.WorkerHeartbeat, error) {
	hb, err := a.store.LastWorkerHeartbeat(ctx)
	if err != nil {
		return app.WorkerHeartbeat{}, err
	}
	return app.WorkerHeartbeat{
		WorkerID:   hb.WorkerID,
		LastSeenAt: hb.LastSeenAt,
		UpdatedAt:  hb.UpdatedAt,
	}, nil
}

func runRuntimeAlertLoop(ctx context.Context, service *app.Service, logger *slog.Logger, interval time.Duration) {
	if service == nil {
		return
	}
	if interval <= 0 {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := service.EvaluateRuntimeAlerts(ctx); err != nil && logger != nil {
				logger.Warn("runtime alert evaluation failed", "error", err)
			}
		}
	}
}

func runRuntimeLogLevelSyncLoop(ctx context.Context, service *app.Service, levelVar *slog.LevelVar, logger *slog.Logger, interval time.Duration) {
	if interval <= 0 {
		interval = 10 * time.Second
	}
	syncRuntimeLogLevel(ctx, service, levelVar, logger)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			syncRuntimeLogLevel(ctx, service, levelVar, logger)
		}
	}
}

func syncRuntimeLogLevel(ctx context.Context, service *app.Service, levelVar *slog.LevelVar, logger *slog.Logger) {
	if service == nil {
		return
	}
	cfg, err := service.RefreshRuntimeConfig(ctx)
	if err != nil {
		if logger != nil {
			logger.Warn("runtime log level sync failed", "error", err)
		}
		return
	}
	applyRuntimeLogLevel(cfg.LogLevel, levelVar, logger)
}

func runAdmin(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		printAdminUsage(stderr)
		return 2
	}
	switch args[0] {
	case "create":
		return runAdminCreate(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		printAdminUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown admin command %q\n", args[0])
		printAdminUsage(stderr)
		return 2
	}
}

func runMigrate(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "status":
			return runMigrateStatus(stdout, stderr)
		case "up":
			return runMigrateUp(stdout, stderr)
		case "help", "-h", "--help":
			printMigrateUsage(stdout)
			return 0
		default:
			fmt.Fprintf(stderr, "unknown migrate command %q\n", args[0])
			printMigrateUsage(stderr)
			return 2
		}
	}
	printMigrateUsage(stderr)
	return 2
}

func runMigrateStatus(stdout io.Writer, stderr io.Writer) int {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	statuses, err := postgres.MigrationStatuses(ctx, config.FromEnv().DatabaseURL)
	if err != nil {
		fmt.Fprintf(stderr, "migrate status failed: %v\n", err)
		return 1
	}
	for _, status := range statuses {
		state := "pending"
		if status.Dirty {
			state = "dirty"
		} else if status.Applied {
			state = "applied"
		}
		fmt.Fprintf(stdout, "%06d %s %s\n", status.Migration.Version, state, status.Migration.Name)
	}
	return 0
}

func runMigrateUp(stdout io.Writer, stderr io.Writer) int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	applied, err := postgres.ApplyMigrations(ctx, config.FromEnv().DatabaseURL)
	if err != nil {
		fmt.Fprintf(stderr, "migrate up failed: %v\n", err)
		return 1
	}
	if len(applied) == 0 {
		fmt.Fprintln(stdout, "database migrations already up to date")
		return 0
	}
	for _, migration := range applied {
		fmt.Fprintf(stdout, "applied %06d %s\n", migration.Version, migration.Name)
	}
	return 0
}

func runPreflight(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "production":
			return runProductionPreflight(stdout, stderr)
		case "help", "-h", "--help":
			printPreflightUsage(stdout)
			return 0
		default:
			fmt.Fprintf(stderr, "unknown preflight command %q\n", args[0])
			printPreflightUsage(stderr)
			return 2
		}
	}
	printPreflightUsage(stderr)
	return 2
}

func runProductionPreflight(stdout io.Writer, stderr io.Writer) int {
	cfg := config.FromEnv()
	var missing []string
	var placeholders []string
	for _, key := range []string{
		"PASTEBOX_IMAGE",
		"PASTEBOX_APP_ENV",
		"PASTEBOX_CONFIG_ENCRYPTION_KEY",
		"PASTEBOX_METRICS_TOKEN",
		"PASTEBOX_TRUSTED_PROXY_CIDRS",
		"PASTEBOX_DOMAIN",
		"PASTEBOX_ADMIN_EMAIL",
		"PASTEBOX_POSTGRES_PASSWORD",
		"PASTEBOX_DATABASE_URL",
		"PASTEBOX_REDIS_ADDR",
		"PASTEBOX_RESTIC_REPOSITORY",
		"PASTEBOX_RESTIC_PASSWORD",
		"PASTEBOX_BACKUP_S3_ACCESS_KEY",
		"PASTEBOX_BACKUP_S3_SECRET_KEY",
		"PASTEBOX_WAL_ARCHIVE_TIMEOUT_SECONDS",
		"PASTEBOX_WAL_ARCHIVE_MAX_AGE_SECONDS",
		"PASTEBOX_WAL_ARCHIVE_WAIT_SECONDS",
	} {
		value := strings.TrimSpace(os.Getenv(key))
		if value == "" {
			missing = append(missing, key)
			continue
		}
		if strings.Contains(value, "CHANGE_ME") {
			placeholders = append(placeholders, key)
		}
	}
	if len(missing) > 0 {
		fmt.Fprintf(stderr, "production preflight failed: missing %s\n", strings.Join(missing, ", "))
		return 1
	}
	if len(placeholders) > 0 {
		fmt.Fprintf(stderr, "production preflight failed: placeholder values remain in %s\n", strings.Join(placeholders, ", "))
		return 1
	}
	if cfg.AppEnv != "production" {
		fmt.Fprintf(stderr, "production preflight failed: PASTEBOX_APP_ENV must be production, got %q\n", cfg.AppEnv)
		return 1
	}
	if _, err := cfg.DecodeConfigEncryptionKey(); err != nil {
		fmt.Fprintf(stderr, "production preflight failed: %v\n", err)
		return 1
	}
	if len(strings.TrimSpace(cfg.MetricsToken)) < 32 {
		fmt.Fprintln(stderr, "production preflight failed: PASTEBOX_METRICS_TOKEN must be a production random token at least 32 characters long")
		return 1
	}
	if image := strings.TrimSpace(os.Getenv("PASTEBOX_IMAGE")); !isPinnedImage(image) && !allowLatestImage() {
		fmt.Fprintf(stderr, "production preflight failed: PASTEBOX_IMAGE must be a sha-* tag or digest, got %q (set PASTEBOX_ALLOW_LATEST_IMAGE=true to skip this pinned-image check)\n", image)
		return 1
	}
	if err := validateResticRepository(strings.TrimSpace(os.Getenv("PASTEBOX_RESTIC_REPOSITORY"))); err != nil {
		fmt.Fprintf(stderr, "production preflight failed: %v\n", err)
		return 1
	}
	if err := validateWALArchiveConfig(); err != nil {
		fmt.Fprintf(stderr, "production preflight failed: %v\n", err)
		return 1
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("PASTEBOX_PREFLIGHT_ROOT_ONLY")), "true") {
		if strings.TrimSpace(os.Getenv("PASTEBOX_PUBLIC_URL")) != "" {
			if err := validateLegacyManagedProductionConfig(cfg); err != nil {
				fmt.Fprintf(stderr, "production preflight failed: %v\n", err)
				return 1
			}
		} else {
			domain := strings.TrimSpace(os.Getenv("PASTEBOX_DOMAIN"))
			if strings.Contains(domain, "://") || strings.ContainsAny(domain, "/?#") || !isProductionHost(domain) || !strings.Contains(domain, ".") {
				fmt.Fprintf(stderr, "production preflight failed: PASTEBOX_DOMAIN must be a real production hostname, got %q\n", domain)
				return 1
			}
			if err := validatePublicEmail("PASTEBOX_ADMIN_EMAIL", strings.TrimSpace(os.Getenv("PASTEBOX_ADMIN_EMAIL"))); err != nil {
				fmt.Fprintf(stderr, "production preflight failed: %v\n", err)
				return 1
			}
		}
		fmt.Fprintln(stdout, "production preflight passed (startup roots only)")
		return 0
	}
	effective, err := loadManagedProductionConfig(cfg)
	if err != nil {
		fmt.Fprintf(stderr, "production preflight failed: %v\n", err)
		return 1
	}
	checks := []func() error{
		func() error { return validateProductionPublicURL(effective.PublicURL) },
		func() error { return validateProductionDomainConfig(effective.PublicURL) },
		func() error { return validatePublicContactEmails(effective) },
		func() error { return validateCORSOrigins(effective) },
		func() error { return validateTrustedProxyCIDRs(effective.TrustedProxyCIDRs) },
		func() error { return validateRateLimitConfig(effective) },
		func() error { return validateWorkerHeartbeatConfig(effective) },
		func() error {
			return validateGoogleOAuthRedirectURL(effective.GoogleOAuth.RedirectURL, effective.PublicURL)
		},
		func() error { return validateSMTPConfig(effective) },
		func() error { return validateRemoteHTTPSEndpoint(effective.S3.Endpoint, "s3.endpoint") },
		func() error { return validateBackupCredentialSeparation(effective.S3) },
		func() error { return validateScannerConfig(effective) },
		func() error { return validateBillingConfig(effective) },
	}
	for _, check := range checks {
		if err := check(); err != nil {
			fmt.Fprintf(stderr, "production preflight failed: %v\n", err)
			return 1
		}
	}

	fmt.Fprintln(stdout, "production preflight passed")
	return 0
}

func validateLegacyManagedProductionConfig(cfg config.Config) error {
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if ok && strings.HasPrefix(key, "PASTEBOX_") && strings.Contains(value, "CHANGE_ME") {
			return fmt.Errorf("placeholder values remain in %s", key)
		}
	}
	if len(strings.TrimSpace(cfg.CSRFSecret)) < 32 || cfg.CSRFSecret == "development-csrf-secret" {
		return fmt.Errorf("PASTEBOX_CSRF_SECRET must be a production random secret at least 32 characters long")
	}
	checks := []func() error{
		func() error { return validateProductionPublicURL(cfg.PublicURL) },
		func() error { return validateProductionDomainConfig(cfg.PublicURL) },
		func() error { return validatePublicContactEmails(cfg) },
		func() error { return validateBootstrapAdminConfig(cfg) },
		func() error { return validateCORSOrigins(cfg) },
		func() error { return validateTrustedProxyCIDRs(cfg.TrustedProxyCIDRs) },
		func() error { return validateRateLimitConfig(cfg) },
		func() error { return validateLegacyWorkerHeartbeatConfig(cfg) },
		func() error { return validateGoogleOAuthRedirectURL(cfg.GoogleOAuth.RedirectURL, cfg.PublicURL) },
		func() error { return validateSMTPConfig(cfg) },
		func() error { return validateRemoteHTTPSEndpoint(cfg.S3.Endpoint, "PASTEBOX_S3_ENDPOINT") },
		func() error { return validateBackupCredentialSeparation(cfg.S3) },
		func() error { return validateScannerConfig(cfg) },
		func() error { return validateBillingConfig(cfg) },
	}
	for _, check := range checks {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

func validateTrustedProxyCIDRs(values []string) error {
	if len(values) == 0 {
		return fmt.Errorf("PASTEBOX_TRUSTED_PROXY_CIDRS must include the production reverse proxy network")
	}
	for _, value := range values {
		prefix, err := netip.ParsePrefix(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("PASTEBOX_TRUSTED_PROXY_CIDRS contains invalid CIDR %q", value)
		}
		if prefix.Bits() == 0 {
			return fmt.Errorf("PASTEBOX_TRUSTED_PROXY_CIDRS must not trust every address")
		}
	}
	return nil
}

func validateLegacyWorkerHeartbeatConfig(cfg config.Config) error {
	if _, err := positiveIntEnv("PASTEBOX_WORKER_HEARTBEAT_MAX_AGE_SECONDS"); err != nil {
		return err
	}
	if cfg.WorkerHeartbeatMaxAgeSeconds > 300 {
		return fmt.Errorf("PASTEBOX_WORKER_HEARTBEAT_MAX_AGE_SECONDS must be <= 300")
	}
	return validateWorkerHeartbeatConfig(cfg)
}

func loadManagedProductionConfig(root config.Config) (config.Config, error) {
	key, err := root.DecodeConfigEncryptionKey()
	if err != nil {
		return config.Config{}, err
	}
	cipher, err := configcrypto.New(key)
	if err != nil {
		return config.Config{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := openPostgresPool(ctx, root)
	if err != nil {
		return config.Config{}, fmt.Errorf("connect to managed config database: %w", err)
	}
	defer pool.Close()
	runtimeCfg, secrets, ok, err := postgres.NewRuntimeConfigStore(pool, cipher).RuntimeConfig(ctx)
	if err != nil {
		return config.Config{}, err
	}
	if !ok || runtimeCfg.Managed.Version == 0 {
		return config.Config{}, fmt.Errorf("managed application config is missing; sign in as an administrator and save Application config")
	}
	effective := config.ApplyManaged(root, runtimeCfg.Managed, secrets)
	effective.RateLimit = config.RateLimitConfig{
		Enabled: runtimeCfg.RateLimits.Enabled, WindowSeconds: runtimeCfg.RateLimits.WindowSeconds,
		AuthLimit: runtimeCfg.RateLimits.LoginLimit, WriteLimit: runtimeCfg.RateLimits.WriteLimit,
		UploadLimit: runtimeCfg.RateLimits.UploadLimit, DownloadLimit: runtimeCfg.RateLimits.DownloadLimit,
		WebhookLimit: runtimeCfg.RateLimits.WebhookLimit,
	}
	return effective, nil
}

// allowLatestImage reports whether the operator explicitly opted out of the
// pinned-image check via PASTEBOX_ALLOW_LATEST_IMAGE=true. This is an escape
// hatch: the default remains that production requires a sha-* tag or digest.
func allowLatestImage() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("PASTEBOX_ALLOW_LATEST_IMAGE")), "true")
}

func isPinnedImage(image string) bool {
	image = strings.TrimSpace(image)
	if image == "" || strings.HasSuffix(image, ":latest") {
		return false
	}
	if strings.Contains(image, "@sha256:") {
		return true
	}

	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")
	if lastColon <= lastSlash {
		return false
	}
	return strings.HasPrefix(image[lastColon+1:], "sha-")
}

func validateProductionPublicURL(raw string) error {
	publicURL, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || publicURL.Scheme == "" || publicURL.Host == "" {
		return fmt.Errorf("PASTEBOX_PUBLIC_URL must be a valid https URL, got %q", raw)
	}
	if publicURL.Scheme != "https" {
		return fmt.Errorf("PASTEBOX_PUBLIC_URL must use https://, got %q", raw)
	}
	if publicURL.User != nil {
		return fmt.Errorf("PASTEBOX_PUBLIC_URL must not include userinfo, got %q", raw)
	}
	if !isProductionHost(publicURL.Hostname()) {
		return fmt.Errorf("PASTEBOX_PUBLIC_URL must use a real production domain, got %q", publicURL.Hostname())
	}
	if publicURL.Path != "" && publicURL.Path != "/" {
		return fmt.Errorf("PASTEBOX_PUBLIC_URL must be the production origin without a path, got %q", raw)
	}
	if publicURL.RawQuery != "" || publicURL.Fragment != "" {
		return fmt.Errorf("PASTEBOX_PUBLIC_URL must be the production origin without query or fragment, got %q", raw)
	}
	return nil
}

func validateGoogleOAuthRedirectURL(raw string, publicRaw string) error {
	redirectURL, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || redirectURL.Scheme == "" || redirectURL.Host == "" {
		return fmt.Errorf("PASTEBOX_GOOGLE_OAUTH_REDIRECT_URL must be a valid https URL, got %q", raw)
	}
	if redirectURL.Scheme != "https" {
		return fmt.Errorf("PASTEBOX_GOOGLE_OAUTH_REDIRECT_URL must use https://, got %q", raw)
	}
	if redirectURL.Path != "/api/v1/auth/google/callback" {
		return fmt.Errorf("PASTEBOX_GOOGLE_OAUTH_REDIRECT_URL must end with /api/v1/auth/google/callback, got %q", raw)
	}
	if !isProductionHost(redirectURL.Hostname()) {
		return fmt.Errorf("PASTEBOX_GOOGLE_OAUTH_REDIRECT_URL must use a real production domain, got %q", redirectURL.Hostname())
	}
	publicURL, err := url.Parse(strings.TrimSpace(publicRaw))
	if err != nil || publicURL.Host == "" {
		return fmt.Errorf("PASTEBOX_PUBLIC_URL must be valid before validating Google OAuth redirect URL, got %q", publicRaw)
	}
	if !strings.EqualFold(redirectURL.Hostname(), publicURL.Hostname()) {
		return fmt.Errorf("PASTEBOX_GOOGLE_OAUTH_REDIRECT_URL host must match PASTEBOX_PUBLIC_URL host, got %q", redirectURL.Hostname())
	}
	return nil
}

func validateCORSOrigins(cfg config.Config) error {
	if len(cfg.CORSAllowedOrigins) == 0 {
		return fmt.Errorf("PASTEBOX_CORS_ALLOWED_ORIGINS must include the production UI origin")
	}
	publicURL, err := url.Parse(strings.TrimSpace(cfg.PublicURL))
	if err != nil || publicURL.Scheme == "" || publicURL.Host == "" {
		return fmt.Errorf("PASTEBOX_PUBLIC_URL must be valid before validating CORS origins, got %q", cfg.PublicURL)
	}
	publicOrigin := publicURL.Scheme + "://" + publicURL.Host
	hasPublicOrigin := false
	for _, origin := range cfg.CORSAllowedOrigins {
		parsed, err := url.Parse(strings.TrimSpace(origin))
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return fmt.Errorf("PASTEBOX_CORS_ALLOWED_ORIGINS contains invalid origin %q", origin)
		}
		if parsed.Scheme != "https" {
			return fmt.Errorf("PASTEBOX_CORS_ALLOWED_ORIGINS origins must use https:// in production, got %q", origin)
		}
		if parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" || strings.Contains(origin, "*") {
			return fmt.Errorf("PASTEBOX_CORS_ALLOWED_ORIGINS entries must be exact origins without paths, queries, fragments, or wildcards, got %q", origin)
		}
		if !isProductionHost(parsed.Hostname()) {
			return fmt.Errorf("PASTEBOX_CORS_ALLOWED_ORIGINS must use real production domains, got %q", origin)
		}
		if strings.EqualFold(parsed.Scheme+"://"+parsed.Host, publicOrigin) {
			hasPublicOrigin = true
		}
	}
	if !hasPublicOrigin {
		return fmt.Errorf("PASTEBOX_CORS_ALLOWED_ORIGINS must include PASTEBOX_PUBLIC_URL origin %q", publicOrigin)
	}
	return nil
}

func validateRateLimitConfig(cfg config.Config) error {
	if !cfg.RateLimit.Enabled {
		return fmt.Errorf("PASTEBOX_RATE_LIMIT_ENABLED must be true in production")
	}
	if cfg.RateLimit.WindowSeconds <= 0 {
		return fmt.Errorf("PASTEBOX_RATE_LIMIT_WINDOW_SECONDS must be positive")
	}
	limits := map[string]int{
		"PASTEBOX_RATE_LIMIT_AUTH":     cfg.RateLimit.AuthLimit,
		"PASTEBOX_RATE_LIMIT_WRITE":    cfg.RateLimit.WriteLimit,
		"PASTEBOX_RATE_LIMIT_UPLOAD":   cfg.RateLimit.UploadLimit,
		"PASTEBOX_RATE_LIMIT_DOWNLOAD": cfg.RateLimit.DownloadLimit,
		"PASTEBOX_RATE_LIMIT_WEBHOOK":  cfg.RateLimit.WebhookLimit,
	}
	for key, value := range limits {
		if value <= 0 {
			return fmt.Errorf("%s must be positive", key)
		}
	}
	return nil
}

func validateWorkerHeartbeatConfig(cfg config.Config) error {
	maxAge := cfg.WorkerHeartbeatMaxAgeSeconds
	if maxAge <= 0 {
		return fmt.Errorf("worker heartbeat max age must be positive")
	}
	if maxAge > 300 {
		return fmt.Errorf("worker heartbeat max age must be <= 300")
	}
	return nil
}

func validateProductionDomainConfig(publicRaw string) error {
	domain := strings.TrimSpace(os.Getenv("PASTEBOX_DOMAIN"))
	if strings.Contains(domain, "://") || strings.ContainsAny(domain, "/?#") {
		return fmt.Errorf("PASTEBOX_DOMAIN must be a hostname without scheme, path, query, or fragment, got %q", domain)
	}
	if !isProductionHost(domain) || !strings.Contains(domain, ".") {
		return fmt.Errorf("PASTEBOX_DOMAIN must be a production hostname, got %q", domain)
	}
	publicURL, err := url.Parse(strings.TrimSpace(publicRaw))
	if err != nil || publicURL.Hostname() == "" {
		return fmt.Errorf("PASTEBOX_PUBLIC_URL must be valid before validating PASTEBOX_DOMAIN, got %q", publicRaw)
	}
	if !strings.EqualFold(domain, publicURL.Hostname()) {
		return fmt.Errorf("PASTEBOX_DOMAIN must match PASTEBOX_PUBLIC_URL host %q, got %q", publicURL.Hostname(), domain)
	}
	if err := validatePublicEmail("PASTEBOX_ADMIN_EMAIL", os.Getenv("PASTEBOX_ADMIN_EMAIL")); err != nil {
		return err
	}
	return nil
}

func validatePublicContactEmails(cfg config.Config) error {
	if err := validatePublicEmail("PASTEBOX_SUPPORT_EMAIL", cfg.SupportEmail); err != nil {
		return err
	}
	return validatePublicEmail("PASTEBOX_ABUSE_EMAIL", cfg.AbuseEmail)
}

func validateBootstrapAdminConfig(cfg config.Config) error {
	if err := validatePublicEmail("PASTEBOX_BOOTSTRAP_ADMIN_EMAIL", cfg.BootstrapAdminEmail); err != nil {
		return err
	}
	password := strings.TrimSpace(cfg.BootstrapAdminPassword)
	if len(password) < 16 {
		return fmt.Errorf("PASTEBOX_BOOTSTRAP_ADMIN_PASSWORD must be a production random password at least 16 characters long")
	}
	lowered := strings.ToLower(password)
	for _, token := range []string{"change", "password", "admin", "pastebox", "example"} {
		if strings.Contains(lowered, token) {
			return fmt.Errorf("PASTEBOX_BOOTSTRAP_ADMIN_PASSWORD must not contain placeholder or service-specific words")
		}
	}
	return nil
}

func validatePublicEmail(key string, value string) error {
	trimmed := strings.TrimSpace(value)
	address, err := mail.ParseAddress(trimmed)
	if err != nil || address.Address != trimmed {
		return fmt.Errorf("%s must be a valid public email address, got %q", key, value)
	}
	_, domain, ok := strings.Cut(address.Address, "@")
	if !ok || !isProductionHost(domain) || !strings.Contains(domain, ".") {
		return fmt.Errorf("%s must use a production email domain, got %q", key, value)
	}
	return nil
}

func validateSMTPConfig(cfg config.Config) error {
	if strings.ToLower(strings.TrimSpace(cfg.MailerProvider)) != "smtp" {
		return fmt.Errorf("PASTEBOX_MAILER_PROVIDER must be smtp in production, got %q", cfg.MailerProvider)
	}
	if strings.TrimSpace(cfg.SMTP.Host) == "" {
		return fmt.Errorf("PASTEBOX_SMTP_HOST is required")
	}
	if !isProductionHost(cfg.SMTP.Host) {
		return fmt.Errorf("PASTEBOX_SMTP_HOST must point to a real production SMTP service, got %q", cfg.SMTP.Host)
	}
	if cfg.SMTP.Port <= 0 || cfg.SMTP.Port > 65535 {
		return fmt.Errorf("SMTP port must be a valid TCP port, got %d", cfg.SMTP.Port)
	}
	if strings.TrimSpace(cfg.SMTP.Username) == "" || strings.TrimSpace(cfg.SMTP.Password) == "" {
		return fmt.Errorf("PASTEBOX_SMTP_USERNAME and PASTEBOX_SMTP_PASSWORD are required")
	}
	if err := validatePublicEmail("PASTEBOX_SMTP_FROM_EMAIL", cfg.SMTP.FromEmail); err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(cfg.SMTP.TLSMode)) {
	case "starttls", "tls":
		return nil
	case "none":
		return fmt.Errorf("PASTEBOX_SMTP_TLS_MODE must be starttls or tls in production, got %q", cfg.SMTP.TLSMode)
	default:
		return fmt.Errorf("PASTEBOX_SMTP_TLS_MODE must be starttls or tls, got %q", cfg.SMTP.TLSMode)
	}
}

func validateRemoteHTTPSEndpoint(raw string, envKey string) error {
	endpoint, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || endpoint.Scheme == "" || endpoint.Host == "" {
		return fmt.Errorf("%s must be a valid https URL, got %q", envKey, raw)
	}
	if endpoint.Scheme != "https" {
		return fmt.Errorf("%s must use https:// managed object storage, got %q", envKey, raw)
	}
	host := endpoint.Hostname()
	if !isProductionHost(host) {
		return fmt.Errorf("%s must point to real off-host managed object storage, got %q", envKey, host)
	}
	return nil
}

func validateResticRepository(repository string) error {
	if !strings.HasPrefix(repository, "s3:https://") {
		return fmt.Errorf("PASTEBOX_RESTIC_REPOSITORY must use an off-host S3 HTTPS repository, got %q", repository)
	}
	rawEndpoint := strings.TrimPrefix(repository, "s3:")
	if slash := strings.Index(rawEndpoint[len("https://"):], "/"); slash >= 0 {
		rawEndpoint = rawEndpoint[:len("https://")+slash]
	}
	return validateRemoteHTTPSEndpoint(rawEndpoint, "PASTEBOX_RESTIC_REPOSITORY")
}

func validateBackupCredentialSeparation(s3Config config.S3Config) error {
	objectAccessKey := strings.TrimSpace(s3Config.AccessKey)
	backupAccessKey := strings.TrimSpace(os.Getenv("PASTEBOX_BACKUP_S3_ACCESS_KEY"))
	if objectAccessKey != "" && backupAccessKey != "" && objectAccessKey == backupAccessKey {
		return fmt.Errorf("PASTEBOX_BACKUP_S3_ACCESS_KEY must be separate from PASTEBOX_S3_ACCESS_KEY")
	}
	objectSecretKey := strings.TrimSpace(s3Config.SecretKey)
	backupSecretKey := strings.TrimSpace(os.Getenv("PASTEBOX_BACKUP_S3_SECRET_KEY"))
	if objectSecretKey != "" && backupSecretKey != "" && objectSecretKey == backupSecretKey {
		return fmt.Errorf("PASTEBOX_BACKUP_S3_SECRET_KEY must be separate from PASTEBOX_S3_SECRET_KEY")
	}
	return nil
}

func validateScannerConfig(cfg config.Config) error {
	switch strings.ToLower(strings.TrimSpace(cfg.Scanner.Provider)) {
	case "clamav":
		if strings.TrimSpace(cfg.Scanner.ClamAV.Addr) == "" {
			return fmt.Errorf("PASTEBOX_CLAMAV_ADDR is required when PASTEBOX_SCANNER_PROVIDER=clamav")
		}
		host, port, err := net.SplitHostPort(cfg.Scanner.ClamAV.Addr)
		if err != nil || strings.TrimSpace(host) == "" || strings.TrimSpace(port) == "" {
			return fmt.Errorf("PASTEBOX_CLAMAV_ADDR must be host:port, got %q", cfg.Scanner.ClamAV.Addr)
		}
		if cfg.Scanner.ClamAV.Timeout <= 0 {
			return fmt.Errorf("PASTEBOX_CLAMAV_TIMEOUT_SECONDS must be positive")
		}
		return nil
	default:
		return fmt.Errorf("PASTEBOX_SCANNER_PROVIDER must be clamav in production, got %q", cfg.Scanner.Provider)
	}
}

func validateBillingConfig(cfg config.Config) error {
	if !cfg.StripeEnabled {
		return fmt.Errorf("PASTEBOX_STRIPE_ENABLED must be true for first production launch")
	}
	if strings.TrimSpace(cfg.Stripe.WebhookSecret) == "" {
		return fmt.Errorf("PASTEBOX_STRIPE_WEBHOOK_SECRET is required")
	}
	if !strings.HasPrefix(strings.TrimSpace(cfg.Stripe.WebhookSecret), "whsec_") {
		return fmt.Errorf("PASTEBOX_STRIPE_WEBHOOK_SECRET must be a Stripe webhook signing secret")
	}
	if strings.TrimSpace(cfg.Stripe.SecretKey) != "" && strings.TrimSpace(cfg.Stripe.CheckoutURLTemplate) == "" {
		secret := strings.TrimSpace(cfg.Stripe.SecretKey)
		if !strings.HasPrefix(secret, "sk_") && !strings.HasPrefix(secret, "rk_") {
			return fmt.Errorf("PASTEBOX_STRIPE_SECRET_KEY must be a Stripe secret or restricted key")
		}
		if err := validatePaymentURLTemplate(cfg.Stripe.APIBaseURL, "PASTEBOX_STRIPE_API_BASE_URL"); err != nil {
			return err
		}
	} else if err := validatePaymentURLTemplate(cfg.Stripe.CheckoutURLTemplate, "PASTEBOX_STRIPE_CHECKOUT_URL_TEMPLATE"); err != nil {
		return err
	}
	if !cfg.EpusdtEnabled {
		return fmt.Errorf("PASTEBOX_EPUSDT_ENABLED must be true for first production launch")
	}
	if strings.TrimSpace(cfg.Epusdt.PID) == "" {
		return fmt.Errorf("PASTEBOX_EPUSDT_PID is required")
	}
	if strings.TrimSpace(cfg.Epusdt.SecretKey) == "" {
		return fmt.Errorf("PASTEBOX_EPUSDT_SECRET_KEY is required")
	}
	if strings.TrimSpace(cfg.Epusdt.APIBaseURL) != "" && strings.TrimSpace(cfg.Epusdt.CheckoutURLTemplate) == "" {
		if err := validatePaymentURLTemplate(cfg.Epusdt.APIBaseURL, "PASTEBOX_EPUSDT_API_BASE_URL"); err != nil {
			return err
		}
	} else {
		if err := validatePaymentURLTemplate(cfg.Epusdt.CheckoutURLTemplate, "PASTEBOX_EPUSDT_CHECKOUT_URL_TEMPLATE"); err != nil {
			return err
		}
		if strings.TrimSpace(cfg.Epusdt.Address) == "" {
			return fmt.Errorf("PASTEBOX_EPUSDT_ADDRESS is required")
		}
	}
	if strings.TrimSpace(cfg.Epusdt.Chain) == "" {
		return fmt.Errorf("PASTEBOX_EPUSDT_CHAIN is required")
	}
	return nil
}

func validatePaymentURLTemplate(template string, envKey string) error {
	rendered := strings.NewReplacer(
		"{order_id}", "ord_preflight",
		"{orderId}", "ord_preflight",
		"{plan_id}", "plus",
		"{planId}", "plus",
		"{period}", "monthly",
		"{price_id}", "price_plus_monthly",
		"{priceId}", "price_plus_monthly",
		"{amount_cents}", "900",
		"{amountCents}", "900",
		"{currency}", "USD",
		"{provider}", "stripe",
		"{success_url}", "https%3A%2F%2Fpastebox.example.com%2F%3Fview%3Dbilling",
		"{successUrl}", "https%3A%2F%2Fpastebox.example.com%2F%3Fview%3Dbilling",
		"{cancel_url}", "https%3A%2F%2Fpastebox.example.com%2F%3Fview%3Dbilling%26status%3Dcancelled",
		"{cancelUrl}", "https%3A%2F%2Fpastebox.example.com%2F%3Fview%3Dbilling%26status%3Dcancelled",
	).Replace(strings.TrimSpace(template))
	endpoint, err := url.Parse(rendered)
	if err != nil || endpoint.Scheme == "" || endpoint.Host == "" {
		return fmt.Errorf("%s must be a valid https payment checkout URL template, got %q", envKey, template)
	}
	if endpoint.Scheme != "https" {
		return fmt.Errorf("%s must use https:// payment checkout URLs, got %q", envKey, template)
	}
	if !isProductionHost(endpoint.Hostname()) {
		return fmt.Errorf("%s must point to a real production payment checkout service, got %q", envKey, endpoint.Hostname())
	}
	return nil
}

func validateWALArchiveConfig() error {
	timeout, err := positiveIntEnv("PASTEBOX_WAL_ARCHIVE_TIMEOUT_SECONDS")
	if err != nil {
		return err
	}
	if timeout > 900 {
		return fmt.Errorf("PASTEBOX_WAL_ARCHIVE_TIMEOUT_SECONDS must be <= 900 to meet the 15 minute RPO target")
	}
	maxAge, err := positiveIntEnv("PASTEBOX_WAL_ARCHIVE_MAX_AGE_SECONDS")
	if err != nil {
		return err
	}
	if maxAge > 900 {
		return fmt.Errorf("PASTEBOX_WAL_ARCHIVE_MAX_AGE_SECONDS must be <= 900 to meet the 15 minute RPO target")
	}
	wait, err := positiveIntEnv("PASTEBOX_WAL_ARCHIVE_WAIT_SECONDS")
	if err != nil {
		return err
	}
	if wait > 900 {
		return fmt.Errorf("PASTEBOX_WAL_ARCHIVE_WAIT_SECONDS must be <= 900 to meet the 15 minute RPO target")
	}
	return nil
}

func positiveIntEnv(key string) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer, got %q", key, raw)
	}
	return value, nil
}

func isLocalHost(host string) bool {
	normalized := strings.ToLower(strings.Trim(host, "[]"))
	switch normalized {
	case "", "localhost", "host.docker.internal", "minio":
		return true
	}
	ip := net.ParseIP(normalized)
	return ip != nil && ip.IsLoopback()
}

func isProductionHost(host string) bool {
	normalized := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(strings.Trim(host, "[]"))), ".")
	if isLocalHost(normalized) {
		return false
	}
	switch normalized {
	case "example.com", "example.net", "example.org", "example.edu", "invalid", "test":
		return false
	}
	for _, suffix := range []string{".example.com", ".example.net", ".example.org", ".example.edu", ".invalid", ".test", ".localhost"} {
		if strings.HasSuffix(normalized, suffix) {
			return false
		}
	}
	return net.ParseIP(normalized) == nil && strings.Contains(normalized, ".")
}

func runWorker(args []string, stdout io.Writer, stderr io.Writer) int {
	fs := flag.NewFlagSet("pastebox worker", flag.ContinueOnError)
	fs.SetOutput(stderr)
	once := fs.Bool("once", false, "process one runnable job batch and exit")
	batchSize := fs.Int("batch-size", 25, "maximum runnable jobs to process per batch")
	pollInterval := fs.Duration("poll-interval", 3*time.Second, "delay between worker polls")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	cfg := config.FromEnv()
	workerID := configuredWorkerID(cfg)
	cfg = workerServiceConfig(cfg)
	logLevel := newLogLevelVar(cfg.LogLevel)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))

	startupCtx, startupCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer startupCancel()
	service, pool, objects, err := newProductionService(startupCtx, cfg)
	if err != nil {
		logger.Error("worker service setup failed", "error", err)
		return 1
	}
	defer pool.Close()
	if workerRedis := newRedisClient(cfg); workerRedis != nil {
		defer workerRedis.Close()
		service.AddStatusNotifier(func(scopes ...string) {
			pubCtx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			_ = workerRedis.Publish(pubCtx, redisstore.StatusChannel, strings.Join(scopes, "\n"))
		})
	}
	mailSender := mailer.NewDynamicSender(logger)
	scan := scanner.NewDynamic()
	if err := service.SetRuntimeConfigChangeHook(func(runtimeCfg app.RuntimeConfig, effective config.Config) error {
		applyRuntimeLogLevel(runtimeCfg.LogLevel, logLevel, logger)
		var updateErrors []error
		if err := mailSender.Update(effective); err != nil {
			updateErrors = append(updateErrors, fmt.Errorf("update mailer config: %w", err))
		}
		if err := scan.Update(effective.Scanner); err != nil {
			updateErrors = append(updateErrors, fmt.Errorf("update scanner config: %w", err))
		}
		if err := objects.Update(effective.S3); err != nil {
			updateErrors = append(updateErrors, fmt.Errorf("update object storage config: %w", err))
		}
		if len(updateErrors) == 0 {
			logger.Info(
				"worker runtime config applied",
				"scannerProvider", effective.Scanner.Provider,
				"clamavAddr", effective.Scanner.ClamAV.Addr,
				"mailerProvider", effective.MailerProvider,
				"s3Configured", strings.TrimSpace(effective.S3.Endpoint) != "" && strings.TrimSpace(effective.S3.Bucket) != "",
			)
		}
		return errors.Join(updateErrors...)
	}); err != nil {
		logger.Error("worker runtime config hook setup failed", "error", err)
		return 1
	}

	runner := worker.NewRunnerWithMail(postgres.NewJobStore(pool), postgres.NewMailStore(pool), mailSender, service, worker.Config{
		BatchSize:           *batchSize,
		PollInterval:        *pollInterval,
		MaintenanceInterval: 5 * time.Minute,
		Logger:              logger,
		Scanner:             scan,
		WorkerID:            workerID,
		Heartbeats:          postgres.NewWorkerHeartbeatStore(pool),
	})

	if *once {
		syncRuntimeLogLevel(context.Background(), service, logLevel, logger)
		summary, err := runner.RunOnce(context.Background())
		if err != nil {
			fmt.Fprintf(stderr, "worker run once failed: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "worker processed seen=%d completed=%d retried=%d failed=%d mailSeen=%d mailSent=%d mailRetried=%d mailFailed=%d\n", summary.Seen, summary.Completed, summary.Retried, summary.Failed, summary.MailSeen, summary.MailSent, summary.MailRetried, summary.MailFailed)
		return 0
	}

	logger.Info("pastebox worker started", "env", cfg.AppEnv, "workerID", workerID, "batchSize", *batchSize, "pollInterval", pollInterval.String())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go runRuntimeLogLevelSyncLoop(ctx, service, logLevel, logger, 10*time.Second)
	if err := runner.Run(ctx); err != nil {
		logger.Error("pastebox worker failed", "error", err)
		return 1
	}

	logger.Info("pastebox worker stopped")
	return 0
}

func configuredWorkerID(cfg config.Config) string {
	if workerID := strings.TrimSpace(cfg.WorkerID); workerID != "" {
		return workerID
	}
	hostname, err := os.Hostname()
	if err == nil && strings.TrimSpace(hostname) != "" {
		return strings.TrimSpace(hostname) + "-" + strconv.Itoa(os.Getpid())
	}
	return "worker-" + strconv.Itoa(os.Getpid())
}

func workerServiceConfig(cfg config.Config) config.Config {
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	return cfg
}

func runAdminCreate(args []string, stdout io.Writer, stderr io.Writer) int {
	return runAdminCreateWith(args, stdout, stderr, createAdminInDatabase)
}

type adminCreator func(context.Context, string, string) (app.UserView, error)

func runAdminCreateWith(args []string, stdout io.Writer, stderr io.Writer, create adminCreator) int {
	fs := flag.NewFlagSet("pastebox admin create", flag.ContinueOnError)
	fs.SetOutput(stderr)
	email := fs.String("email", "", "admin email")
	password := fs.String("password", "", "admin password")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(*email) == "" || strings.TrimSpace(*password) == "" {
		fmt.Fprintln(stderr, "--email and --password are required")
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	admin, err := create(ctx, *email, *password)
	if err != nil {
		fmt.Fprintf(stderr, "admin create failed: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "admin account created or updated: %s\n", admin.Email)
	return 0
}

func createAdminInDatabase(ctx context.Context, email string, password string) (app.UserView, error) {
	cfg := config.FromEnv()
	cfg.BootstrapAdminEmail = ""
	cfg.BootstrapAdminPassword = ""
	pool, err := openPostgresPool(ctx, cfg)
	if err != nil {
		return app.UserView{}, fmt.Errorf("postgres pool setup: %w", err)
	}
	defer pool.Close()
	service, err := app.NewWithStorage(ctx, cfg, app.Stores{Auth: app.AuthStores{
		Users:           postgres.NewUserStore(pool),
		Sessions:        postgres.NewSessionStore(pool),
		Tokens:          postgres.NewAuthTokenStore(pool),
		LoginFailures:   postgres.NewLoginFailureStore(pool),
		OAuthIdentities: postgres.NewOAuthIdentityStore(pool),
	}})
	if err != nil {
		return app.UserView{}, err
	}
	return service.SeedAdminWithContext(ctx, email, password)
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  pastebox")
	fmt.Fprintln(w, "  pastebox api")
	fmt.Fprintln(w, "  pastebox admin create --email <email> --password <password>")
	fmt.Fprintln(w, "  pastebox migrate status|up")
	fmt.Fprintln(w, "  pastebox preflight production")
	fmt.Fprintln(w, "  pastebox worker")
	fmt.Fprintln(w, "  pastebox send [--url <url>] [--token <pbx_...>] [files...]")
}

func printAdminUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  pastebox admin create --email <email> --password <password>")
}

func printMigrateUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  pastebox migrate status")
	fmt.Fprintln(w, "  pastebox migrate up")
}

func printPreflightUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  pastebox preflight production")
}

func printWorkerUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  pastebox worker [--once] [--batch-size <n>] [--poll-interval <duration>]")
}
