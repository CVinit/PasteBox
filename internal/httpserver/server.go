package httpserver

import (
	"bytes"
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math/big"
	"mime/multipart"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"pastebox/internal/app"
	"pastebox/internal/config"
	"pastebox/internal/plans"
	"pastebox/internal/redisstore"
)

const (
	sessionCookieName          = "pastebox_session"
	googleOAuthStateCookieName = "pastebox_google_oauth_state"
	githubOAuthStateCookieName = "pastebox_github_oauth_state"
	csrfCookieName             = "pastebox_csrf"
	shareAccessCookieName      = "pastebox_share_access"
	csrfHeaderName             = "X-CSRF-Token"
	guestTokenHeaderName       = "X-PasteBox-Guest-Token"
	turnstileTokenHeaderName   = "X-PasteBox-Turnstile-Token"
	shareAccessCookieTTL       = 15 * time.Minute
	// senderShareGrantTTL caps the page grant a sender gets when it publishes,
	// so a success page can watch its own send over the same status channel a
	// recipient uses without the grant outliving the page by much.
	senderShareGrantTTL = time.Hour
	// senderShareGrantGrace is how long a sender's grant outlives the send
	// itself, so a short-lived send can still be watched as it ends. The grant
	// only authorizes status reads, which never hand out content.
	senderShareGrantGrace     = 15 * time.Minute
	shareAccessBodyLimitBytes = 64 << 10
)

type shareAccessGrant struct {
	ViewerID  string `json:"viewerId,omitempty"`
	ExpiresAt int64  `json:"exp"`
}

var (
	googleOAuthAuthorizeURL = "https://accounts.google.com/o/oauth2/v2/auth"
	googleOAuthTokenURL     = "https://oauth2.googleapis.com/token"
	googleOAuthJWKSURL      = "https://www.googleapis.com/oauth2/v3/certs"
	googleOAuthHTTPClient   = &http.Client{Timeout: 10 * time.Second}
	githubOAuthAuthorizeURL = "https://github.com/login/oauth/authorize"
	githubOAuthTokenURL     = "https://github.com/login/oauth/access_token"
	githubOAuthUserURL      = "https://api.github.com/user"
	githubOAuthEmailsURL    = "https://api.github.com/user/emails"
	githubOAuthHTTPClient   = &http.Client{Timeout: 10 * time.Second}
)

//go:embed static
var staticFS embed.FS

type Server struct {
	cfg          config.Config
	logger       *slog.Logger
	app          *app.Service
	readiness    ReadinessChecker
	rateLimiter  *rateLimiter
	trustedProxy []netip.Prefix
	metricsMu    sync.Mutex
	httpRequests map[httpMetricKey]int64
	// statusStreams bounds the open status subscriptions, so the live channel
	// cannot be turned into an unbounded number of goroutines and store reads.
	statusStreams statusStreamLimiter
	statusHub     statusBroadcaster
	redisMu       sync.RWMutex
	redis         *redisstore.Client
	redisPubCh    chan string
	// router is the built handler. The server serves it itself so the process
	// can reach the open subscriptions at shutdown.
	router http.Handler
	// statusSyncInterval is how often one status subscription re-reads the
	// store. It is set before the server starts serving, so a test can shorten
	// it without changing production behaviour.
	statusSyncInterval time.Duration
	// streamShutdown is closed once when the process stops listening, so an open
	// subscription ends instead of holding the shutdown open until it times out.
	streamShutdown       chan struct{}
	streamShutdownOnce   sync.Once
	readinessCacheMu     sync.Mutex
	cachedReadiness      []ReadinessComponent
	cachedReadinessUntil time.Time
	readinessCacheTTL    time.Duration
}

// ServeHTTP makes the built routes the server's own handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

// ShutdownStatusStreams ends every open status subscription. It is safe to call
// more than once: a page that is watching a send reconnects on its own and
// re-reads the authoritative snapshot, which is the same recovery a dropped
// connection uses.
func (s *Server) ShutdownStatusStreams() {
	s.streamShutdownOnce.Do(func() {
		close(s.streamShutdown)
	})
}

type httpMetricKey struct {
	Method string
	Path   string
	Status int
}

type rateLimiter struct {
	mu          sync.Mutex
	buckets     map[string]rateLimitBucket
	lastCleanup time.Time
}

type rateLimitBucket struct {
	WindowStart time.Time
	Count       int
}

type rateLimitRule struct {
	Category string
	Limit    int
	Window   time.Duration
}

type ReadinessChecker func(ctx context.Context) []ReadinessComponent

type ReadinessComponent struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

type ReadinessReport struct {
	App        string               `json:"app"`
	Env        string               `json:"env"`
	Status     string               `json:"status"`
	Components []ReadinessComponent `json:"components"`
}

type PublicSupportContacts struct {
	SupportEmail string `json:"supportEmail"`
	AbuseEmail   string `json:"abuseEmail"`
}

type PublicPlanCatalog struct {
	PricingVisible bool                   `json:"pricingVisible"`
	Plans          []plans.Plan           `json:"plans"`
	Prices         []app.BillingPrice     `json:"prices"`
	GuestUploads   app.GuestUploadConfig  `json:"guestUploads"`
	Registration   app.RegistrationConfig `json:"registration"`
	Transfers      PublicTransferConfig   `json:"transfers"`
}

// PublicTransferConfig publishes the bounds a send form has to respect, so the
// client derives them from the server instead of copying the numbers.
type PublicTransferConfig struct {
	MaxClaimQuota int `json:"maxClaimQuota"`
}

func New(cfg config.Config, logger *slog.Logger) *Server {
	return NewWithService(cfg, logger, app.New(cfg))
}

func NewWithService(cfg config.Config, logger *slog.Logger, service *app.Service) *Server {
	return NewWithServiceAndReadiness(cfg, logger, service, nil)
}

func NewWithServiceAndReadiness(cfg config.Config, logger *slog.Logger, service *app.Service, readiness ReadinessChecker) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	if service == nil {
		service = app.New(cfg)
	}
	if readiness == nil {
		readiness = func(context.Context) []ReadinessComponent {
			return []ReadinessComponent{{Name: "application", Status: "ok"}}
		}
	}

	server := &Server{
		cfg:          cfg,
		logger:       logger,
		app:          service,
		readiness:    readiness,
		rateLimiter:  newRateLimiter(),
		trustedProxy: trustedProxyPrefixes(cfg.TrustedProxyCIDRs, logger),
		httpRequests: map[httpMetricKey]int64{},
		statusStreams: statusStreamLimiter{
			scopes: map[string]int{},
		},
		statusHub: statusBroadcaster{
			subs: map[string]map[chan struct{}]struct{}{},
		},
		statusSyncInterval: DefaultStatusSyncInterval,
		streamShutdown:     make(chan struct{}),
		readinessCacheTTL:  3 * time.Second,
	}
	service.AddStatusNotifier(server.NotifyStatusScopes)
	server.router = server.routes()
	return server
}

func (s *Server) AttachRedis(ctx context.Context, client *redisstore.Client) {
	if s == nil || client == nil || !client.Configured() {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	pubCh := make(chan string, 256)
	s.redisMu.Lock()
	s.redis = client
	s.redisPubCh = pubCh
	s.redisMu.Unlock()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.streamShutdown:
				return
			case payload := <-pubCh:
				pubCtx, cancel := context.WithTimeout(ctx, time.Second)
				if err := client.Publish(pubCtx, redisstore.StatusChannel, payload); err != nil && s.logger != nil {
					s.logger.Debug("redis status publish skipped", "error", err)
				}
				cancel()
			}
		}
	}()

	go func() {
		subCtx, cancel := context.WithCancel(ctx)
		go func() {
			select {
			case <-ctx.Done():
			case <-s.streamShutdown:
			}
			cancel()
		}()
		_ = client.Subscribe(subCtx, redisstore.StatusChannel, func(msg string) {
			scopes := strings.Split(msg, "\n")
			s.statusHub.notifyLocal(scopes...)
		})
	}()
}

func (s *Server) currentConfig() config.Config {
	if s.app != nil {
		return s.app.EffectiveConfig()
	}
	return s.cfg
}

func (s *Server) routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(s.secureHeaders)
	r.Use(s.cors)
	r.Use(s.logRequests)
	r.Use(s.withRequestSessionCache)
	r.Use(s.rateLimit)

	r.Get("/healthz", s.healthz)
	r.Get("/readyz", s.readyz)
	r.Get("/metrics", s.metrics)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(s.csrfProtection)
		r.Get("/health", s.apiHealth)
		r.Get("/ready", s.apiReady)
		r.Get("/csrf", s.csrf)
		r.Get("/plans", s.planCatalog)
		r.Get("/support/contacts", s.supportContacts)

		r.Route("/guest", func(r chi.Router) {
			r.Post("/pastes", s.createGuestPaste)
			r.Post("/pastes/{pasteID}/attachments", s.uploadGuestAttachment)
			r.Post("/pastes/{pasteID}/shares", s.createGuestShare)
			r.Post("/transfers", s.createGuestTransfer)
			r.Post("/transfers/{transferID}/items/{itemID}", s.uploadGuestTransferItem)
			r.Post("/transfers/{transferID}/publish", s.publishGuestTransfer)
			r.Post("/transfers/{transferID}/cancel", s.cancelGuestTransfer)
		})

		r.Route("/auth", func(r chi.Router) {
			r.Post("/registration/email-verification/start", s.startRegistrationEmailVerification)
			r.Post("/register", s.register)
			r.Post("/login", s.login)
			r.Post("/logout", s.logout)
			r.Post("/logout-all", s.logoutAll)
			r.Get("/google/start", s.googleOAuthStart)
			r.Get("/google/callback", s.googleOAuthCallback)
			r.Post("/google", s.googleOAuth)
			r.Get("/github/start", s.githubOAuthStart)
			r.Get("/github/callback", s.githubOAuthCallback)
			r.Post("/email-verification/start", s.startEmailVerification)
			r.Post("/email-verification/finish", s.finishEmailVerification)
			r.Post("/password-reset/start", s.startPasswordReset)
			r.Post("/password-reset/finish", s.finishPasswordReset)
		})

		// The account status stream is the live channel behind the workspace:
		// send records, claim counts and record changes arrive without the page
		// polling the content API. It sits with the other routes of the
		// signed-in account, because that is the scope it answers for.
		r.Get("/me/events", s.streamAccountStatus)

		r.Get("/me", s.me)
		r.Patch("/me", s.updateMe)
		r.Delete("/me/oauth/{provider}", s.unlinkOAuthIdentity)
		r.Post("/me/delete-request", s.requestAccountDeletion)
		r.Post("/me/delete-cancel", s.cancelAccountDeletion)
		r.Post("/me/delete-now", s.executeAccountDeletion)
		r.Get("/me/export", s.exportMe)

		r.Get("/quota", s.quota)
		r.Post("/redemptions/redeem", s.redeemCode)

		r.Route("/pastes", func(r chi.Router) {
			r.Get("/", s.listPastes)
			r.Post("/", s.createPaste)
			r.Get("/{pasteID}", s.getPaste)
			r.Patch("/{pasteID}", s.updatePaste)
			r.Delete("/{pasteID}", s.deletePaste)
			r.Post("/{pasteID}/extend", s.extendPaste)
			r.Post("/{pasteID}/attachments", s.uploadAttachment)
			r.Post("/{pasteID}/shares", s.createShare)
		})

		r.Get("/attachments/{attachmentID}/download", s.downloadAttachment)

		// A pickup code is a public credential, so resolving it sits beside the
		// other credential entry points instead of behind a session.
		r.Post("/pickups", s.resolvePickupCode)

		r.Route("/shares", func(r chi.Router) {
			r.Get("/", s.listShares)
			r.Delete("/{shareID}", s.revokeShare)
			r.Post("/{token}/access", s.accessShare)
			// The status stream answers for a share the caller already opened
			// or holds a live claim on. It never spends a visit or a claim, so
			// a page that watches a send cannot change it.
			r.Get("/{token}/events", s.streamShareStatus)
			// A claim is a recipient action, so it is scoped to the share the
			// recipient already holds rather than to a transfer they cannot see.
			r.Post("/{token}/claims", s.claimTransferShare)
			r.Post("/{token}/claims/{claimID}/complete", s.completeTransferClaim)
			r.Get("/{token}/attachments/{attachmentID}/download", s.downloadSharedAttachment)
		})

		r.Route("/transfers", func(r chi.Router) {
			r.Get("/", s.listTransfers)
			r.Post("/", s.createTransfer)
			r.Get("/{transferID}", s.getTransfer)
			r.Post("/{transferID}/items/{itemID}", s.uploadTransferItem)
			r.Post("/{transferID}/publish", s.publishTransfer)
			r.Post("/{transferID}/cancel", s.cancelTransfer)
		})

		r.Route("/billing", func(r chi.Router) {
			r.Get("/prices", s.prices)
			r.Get("/orders", s.listOrders)
			r.Post("/orders", s.createOrder)
			r.Post("/webhooks/{provider}", s.billingWebhook)
		})

		r.Post("/reports", s.report)

		r.Route("/admin", func(r chi.Router) {
			r.Get("/dashboard", s.adminDashboard)
			r.Get("/runtime-config", s.adminRuntimeConfig)
			r.Patch("/runtime-config", s.adminUpdateRuntimeConfig)
			r.Get("/managed-config", s.adminManagedConfig)
			r.Put("/managed-config", s.adminUpdateManagedConfig)
			r.Get("/runtime-panel", s.adminRuntimePanel)
			r.Get("/manual-work-items", s.adminManualWorkItems)
			r.Patch("/catalog", s.adminUpdateCatalog)
			r.Patch("/catalog/entries", s.adminUpdateCatalogEntries)
			r.Post("/providers/{provider}/test", s.adminProviderTest)
			r.Get("/redemption-batches", s.adminRedemptionBatches)
			r.Post("/redemption-batches", s.adminCreateRedemptionBatch)
			r.Patch("/redemption-batches/{batchID}", s.adminUpdateRedemptionBatch)
			r.Get("/alerts", s.adminAlertEvents)
			r.Post("/alerts/test", s.adminSendTestAlert)
			r.Get("/users", s.adminUsers)
			r.Patch("/users/{userID}/plan", s.adminSetUserPlan)
			r.Patch("/users/{userID}/freeze", s.adminFreezeUser)
			r.Get("/pastes", s.adminPastes)
			r.Post("/pastes/{pasteID}/takedown", s.adminTakedownPaste)
			r.Get("/attachments", s.adminAttachments)
			r.Patch("/attachments/{attachmentID}/freeze", s.adminFreezeAttachment)
			r.Post("/attachments/{attachmentID}/retry-scan", s.adminRetryScan)
			r.Get("/shares", s.adminShares)
			r.Post("/shares/{shareID}/revoke", s.adminRevokeShare)
			r.Get("/orders", s.adminOrders)
			r.Get("/webhook-events", s.adminWebhookEvents)
			r.Post("/webhook-events/{eventID}/replay", s.adminReplayWebhookEvent)
			r.Get("/audit-logs", s.adminAuditLogs)
			r.Get("/queues", s.adminQueues)
			r.Post("/reports/{reportID}/status", s.adminResolveReport)
			r.Post("/billing/reconcile", s.adminRunBillingReconciliation)
			r.Post("/cleanup/run", s.adminRunCleanup)
			r.Post("/orders/{orderID}/mark-paid", s.adminMarkOrderPaid)
		})
	})

	r.NotFound(s.staticFallback)

	return r
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	s.writeReadiness(w, r)
}

func (s *Server) apiHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"app":    s.currentConfig().AppName,
		"env":    s.currentConfig().AppEnv,
		"status": "ok",
	})
}

func (s *Server) apiReady(w http.ResponseWriter, r *http.Request) {
	s.writeReadiness(w, r)
}

func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	if !s.validMetricsToken(r) {
		w.Header().Set("WWW-Authenticate", `Bearer realm="pastebox metrics"`)
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "metrics_unauthorized", "message": "metrics token is missing or invalid"})
		return
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(s.prometheusMetrics(r.Context())))
}

func (s *Server) validMetricsToken(r *http.Request) bool {
	expected := strings.TrimSpace(s.currentConfig().MetricsToken)
	if expected == "" {
		return false
	}
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(strings.TrimSpace(token)), []byte(expected)) == 1
}

func (s *Server) cachedReadinessComponents(ctx context.Context) []ReadinessComponent {
	now := time.Now()
	s.readinessCacheMu.Lock()
	if len(s.cachedReadiness) > 0 && now.Before(s.cachedReadinessUntil) {
		cached := append([]ReadinessComponent(nil), s.cachedReadiness...)
		s.readinessCacheMu.Unlock()
		return cached
	}
	s.readinessCacheMu.Unlock()

	components := s.readiness(ctx)
	healthy := true
	for _, component := range components {
		if component.Status != "ok" && component.Status != "skipped" {
			healthy = false
			break
		}
	}
	ttl := s.readinessCacheTTL
	if ttl > 0 {
		if !healthy && ttl > time.Second {
			ttl = time.Second
		}
		s.readinessCacheMu.Lock()
		s.cachedReadiness = append([]ReadinessComponent(nil), components...)
		s.cachedReadinessUntil = time.Now().Add(ttl)
		s.readinessCacheMu.Unlock()
	}
	return components
}

func (s *Server) writeReadiness(w http.ResponseWriter, r *http.Request) {
	components := s.cachedReadinessComponents(r.Context())
	status := "ready"
	for _, component := range components {
		if component.Status != "ok" && component.Status != "skipped" {
			status = "not_ready"
			break
		}
	}
	code := http.StatusOK
	if status != "ready" {
		code = http.StatusServiceUnavailable
	}
	writeJSON(w, code, ReadinessReport{App: s.currentConfig().AppName, Env: s.currentConfig().AppEnv, Status: status, Components: components})
}

func (s *Server) prometheusMetrics(ctx context.Context) string {
	var b strings.Builder
	components := s.cachedReadinessComponents(ctx)
	ready := 1
	for _, component := range components {
		if component.Status != "ok" && component.Status != "skipped" {
			ready = 0
			break
		}
	}

	writeMetricHelp(&b, "pastebox_info", "PasteBox process information.")
	writeMetricType(&b, "pastebox_info", "gauge")
	writeMetric(&b, "pastebox_info", map[string]string{"app": s.currentConfig().AppName, "env": s.currentConfig().AppEnv}, 1)
	writeMetricHelp(&b, "pastebox_readiness_ready", "Overall readiness state, 1 when every component is ok or skipped.")
	writeMetricType(&b, "pastebox_readiness_ready", "gauge")
	writeMetric(&b, "pastebox_readiness_ready", nil, float64(ready))
	writeMetricHelp(&b, "pastebox_readiness_component_ready", "Readiness component state, 1 when the component is ok or skipped.")
	writeMetricType(&b, "pastebox_readiness_component_ready", "gauge")
	for _, component := range components {
		componentReady := 0
		if component.Status == "ok" || component.Status == "skipped" {
			componentReady = 1
		}
		writeMetric(&b, "pastebox_readiness_component_ready", map[string]string{
			"name":   component.Name,
			"status": component.Status,
		}, float64(componentReady))
	}

	writeMetricHelp(&b, "pastebox_http_requests_total", "HTTP requests handled by method, route pattern, and status code.")
	writeMetricType(&b, "pastebox_http_requests_total", "counter")
	for _, sample := range s.httpRequestSamples() {
		writeMetric(&b, "pastebox_http_requests_total", map[string]string{
			"method": sample.key.Method,
			"path":   sample.key.Path,
			"status": strconv.Itoa(sample.key.Status),
		}, float64(sample.count))
	}

	ops, err := s.app.OperationalMetricsWithContext(ctx)
	writeMetricHelp(&b, "pastebox_operational_metrics_available", "Whether aggregate operational metrics could be loaded.")
	writeMetricType(&b, "pastebox_operational_metrics_available", "gauge")
	if err != nil {
		writeMetric(&b, "pastebox_operational_metrics_available", nil, 0)
		return b.String()
	}
	writeMetric(&b, "pastebox_operational_metrics_available", nil, 1)
	writeOperationalMetrics(&b, ops)
	return b.String()
}

type httpRequestSample struct {
	key   httpMetricKey
	count int64
}

func (s *Server) httpRequestSamples() []httpRequestSample {
	s.metricsMu.Lock()
	defer s.metricsMu.Unlock()
	samples := make([]httpRequestSample, 0, len(s.httpRequests))
	for key, count := range s.httpRequests {
		samples = append(samples, httpRequestSample{key: key, count: count})
	}
	sort.Slice(samples, func(i, j int) bool {
		if samples[i].key.Method != samples[j].key.Method {
			return samples[i].key.Method < samples[j].key.Method
		}
		if samples[i].key.Path != samples[j].key.Path {
			return samples[i].key.Path < samples[j].key.Path
		}
		return samples[i].key.Status < samples[j].key.Status
	})
	return samples
}

func writeOperationalMetrics(b *strings.Builder, ops app.OperationalMetrics) {
	writeMetricHelp(b, "pastebox_users_total", "Total known PasteBox users.")
	writeMetricType(b, "pastebox_users_total", "gauge")
	writeMetric(b, "pastebox_users_total", nil, float64(ops.UserCount))
	writeMetricHelp(b, "pastebox_active_pastes", "Currently visible active pastes.")
	writeMetricType(b, "pastebox_active_pastes", "gauge")
	writeMetric(b, "pastebox_active_pastes", nil, float64(ops.ActivePastes))
	writeMetricHelp(b, "pastebox_active_storage_bytes", "Currently active paste and attachment bytes.")
	writeMetricType(b, "pastebox_active_storage_bytes", "gauge")
	writeMetric(b, "pastebox_active_storage_bytes", nil, float64(ops.ActiveStorageBytes))
	writeMetricHelp(b, "pastebox_reports_open", "Open abuse or support reports.")
	writeMetricType(b, "pastebox_reports_open", "gauge")
	writeMetric(b, "pastebox_reports_open", nil, float64(ops.ReportsOpen))
	writeMetricHelp(b, "pastebox_queue_depth", "Operational queue depth by kind and status.")
	writeMetricType(b, "pastebox_queue_depth", "gauge")
	writeMetric(b, "pastebox_queue_depth", map[string]string{"kind": "cleanup", "status": "pending"}, float64(ops.CleanupQueueDepth))
	writeMetric(b, "pastebox_queue_depth", map[string]string{"kind": "scan", "status": "pending"}, float64(ops.ScanQueueDepth))
	writeMetric(b, "pastebox_queue_depth", map[string]string{"kind": "scan", "status": "failed"}, float64(ops.ScanFailureDepth))
	writeMetric(b, "pastebox_queue_depth", map[string]string{"kind": "all", "status": "failed"}, float64(ops.FailedJobDepth))
	writeMetricHelp(b, "pastebox_mail_queue_depth", "Queued outbound mails waiting for delivery.")
	writeMetricType(b, "pastebox_mail_queue_depth", "gauge")
	writeMetric(b, "pastebox_mail_queue_depth", nil, float64(ops.MailQueueDepth))
	writeMetricHelp(b, "pastebox_mail_failed_depth", "Outbound mails that exhausted delivery retries or require operator review.")
	writeMetricType(b, "pastebox_mail_failed_depth", "gauge")
	writeMetric(b, "pastebox_mail_failed_depth", nil, float64(ops.MailFailedDepth))
	writeMetricHelp(b, "pastebox_webhook_events_total", "Stored provider webhook events.")
	writeMetricType(b, "pastebox_webhook_events_total", "gauge")
	writeMetric(b, "pastebox_webhook_events_total", nil, float64(ops.WebhookEvents))
	writeMetricHelp(b, "pastebox_billing_orders_total", "Stored billing orders by lifecycle status.")
	writeMetricType(b, "pastebox_billing_orders_total", "gauge")
	statuses := make([]string, 0, len(ops.OrdersByStatus))
	for status := range ops.OrdersByStatus {
		statuses = append(statuses, status)
	}
	sort.Strings(statuses)
	for _, status := range statuses {
		writeMetric(b, "pastebox_billing_orders_total", map[string]string{"status": status}, float64(ops.OrdersByStatus[status]))
	}
}

func writeMetricHelp(b *strings.Builder, name string, help string) {
	b.WriteString("# HELP ")
	b.WriteString(name)
	b.WriteByte(' ')
	b.WriteString(help)
	b.WriteByte('\n')
}

func writeMetricType(b *strings.Builder, name string, metricType string) {
	b.WriteString("# TYPE ")
	b.WriteString(name)
	b.WriteByte(' ')
	b.WriteString(metricType)
	b.WriteByte('\n')
}

func writeMetric(b *strings.Builder, name string, labels map[string]string, value float64) {
	b.WriteString(name)
	if len(labels) > 0 {
		keys := make([]string, 0, len(labels))
		for key := range labels {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		b.WriteByte('{')
		for i, key := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(key)
			b.WriteByte('=')
			b.WriteString(strconv.Quote(labels[key]))
		}
		b.WriteByte('}')
	}
	b.WriteByte(' ')
	b.WriteString(strconv.FormatFloat(value, 'f', -1, 64))
	b.WriteByte('\n')
}

func (s *Server) planCatalog(w http.ResponseWriter, _ *http.Request) {
	catalog := s.app.Prices()
	writeJSON(w, http.StatusOK, PublicPlanCatalog{
		Plans:          catalog.Plans,
		Prices:         catalog.Prices,
		PricingVisible: catalog.PricingVisible,
		GuestUploads:   s.app.PublicGuestUploadsConfig(),
		Registration:   s.app.PublicRegistrationConfig(),
		Transfers:      PublicTransferConfig{MaxClaimQuota: app.MaxTransferClaimQuota},
	})
}

func (s *Server) supportContacts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, PublicSupportContacts{
		SupportEmail: s.currentConfig().SupportEmail,
		AbuseEmail:   s.currentConfig().AbuseEmail,
	})
}

func (s *Server) csrf(w http.ResponseWriter, r *http.Request) {
	token, signed, err := s.newCSRFToken()
	if err != nil {
		s.handleErr(w, err)
		return
	}
	s.setCSRFCookie(w, r, signed)
	writeJSON(w, http.StatusOK, map[string]string{"csrfToken": token})
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email                 string `json:"email"`
		Password              string `json:"password"`
		DisplayName           string `json:"displayName"`
		Language              string `json:"language"`
		EmailVerificationCode string `json:"emailVerificationCode"`
		TurnstileToken        string `json:"turnstileToken"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	result, err := s.app.Register(r.Context(), app.RegisterInput{
		Email:                 req.Email,
		Password:              req.Password,
		DisplayName:           req.DisplayName,
		Language:              req.Language,
		EmailVerificationCode: req.EmailVerificationCode,
		TurnstileToken:        req.TurnstileToken,
		RemoteIP:              s.clientIP(r),
	})
	if s.handleErr(w, err) {
		return
	}
	s.setSessionCookie(w, r, result.SessionID, result.ExpiresAt)
	s.logger.Debug("user registered", "user_id", result.User.ID, "plan_id", result.User.PlanID, "email_verified", result.User.EmailVerified)
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) startRegistrationEmailVerification(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	resp, err := s.app.StartRegistrationEmailVerification(r.Context(), req.Email)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	result, err := s.app.LoginFromIP(r.Context(), req.Email, req.Password, s.clientIP(r))
	if s.handleErr(w, err) {
		return
	}
	s.setSessionCookie(w, r, result.SessionID, result.ExpiresAt)
	s.logger.Debug("user logged in", "user_id", result.User.ID, "plan_id", result.User.PlanID, "role", result.User.Role)
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) googleOAuth(w http.ResponseWriter, r *http.Request) {
	if s.currentConfig().AppEnv == "production" {
		s.handleErr(w, app.E(http.StatusNotFound, "not_found", "use the Google OAuth redirect flow"))
		return
	}
	var req struct {
		Email         string `json:"email"`
		DisplayName   string `json:"displayName"`
		GoogleSubject string `json:"googleSubject"`
		Language      string `json:"language"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	result, err := s.app.GoogleOAuth(r.Context(), req.Email, req.DisplayName, req.GoogleSubject, req.Language)
	if s.handleErr(w, err) {
		return
	}
	s.setSessionCookie(w, r, result.SessionID, result.ExpiresAt)
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) googleOAuthStart(w http.ResponseWriter, r *http.Request) {
	if !s.googleOAuthConfigured() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "google_oauth_not_configured", "message": "Google OAuth is not configured"})
		return
	}
	state, err := randomURLToken(32)
	if err != nil {
		s.handleErr(w, err)
		return
	}
	nonce, err := randomURLToken(32)
	if err != nil {
		s.handleErr(w, err)
		return
	}
	returnTo := sanitizeOAuthReturnTo(r.URL.Query().Get("returnTo"))
	language := oauthLanguageFromRequest(r)
	cookieValue, err := s.signGoogleOAuthState(googleOAuthState{
		State:    state,
		Nonce:    nonce,
		ReturnTo: returnTo,
		Language: language,
		IssuedAt: time.Now().UTC().Unix(),
	})
	if err != nil {
		s.handleErr(w, err)
		return
	}
	s.setGoogleOAuthStateCookie(w, r, cookieValue, 10*time.Minute)

	params := url.Values{}
	params.Set("client_id", s.currentConfig().GoogleOAuth.ClientID)
	params.Set("redirect_uri", s.currentConfig().GoogleOAuth.RedirectURL)
	params.Set("response_type", "code")
	params.Set("scope", "openid email profile")
	params.Set("state", state)
	params.Set("nonce", nonce)
	params.Set("prompt", "select_account")
	http.Redirect(w, r, googleOAuthAuthorizeURL+"?"+params.Encode(), http.StatusSeeOther)
}

func (s *Server) googleOAuthCallback(w http.ResponseWriter, r *http.Request) {
	if !s.googleOAuthConfigured() {
		s.redirectGoogleOAuthError(w, r, "google_oauth_not_configured")
		return
	}
	if providerErr := strings.TrimSpace(r.URL.Query().Get("error")); providerErr != "" {
		s.redirectGoogleOAuthError(w, r, "google_"+providerErr)
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	if code == "" || state == "" {
		s.redirectGoogleOAuthError(w, r, "invalid_google_callback")
		return
	}
	statePayload, err := s.googleOAuthStateFromRequest(r)
	if err != nil || subtle.ConstantTimeCompare([]byte(statePayload.State), []byte(state)) != 1 {
		s.redirectGoogleOAuthError(w, r, "invalid_google_state")
		return
	}
	s.clearGoogleOAuthStateCookie(w, r)

	idToken, err := exchangeGoogleOAuthCode(r.Context(), s.currentConfig().GoogleOAuth, code)
	if err != nil {
		s.redirectGoogleOAuthError(w, r, "google_token_exchange_failed")
		return
	}
	identity, err := verifyGoogleIDToken(r.Context(), s.currentConfig().GoogleOAuth.ClientID, statePayload.Nonce, idToken)
	if err != nil {
		s.redirectGoogleOAuthError(w, r, "google_identity_failed")
		return
	}
	result, err := s.app.GoogleOAuth(r.Context(), identity.Email, identity.Name, identity.Subject, statePayload.Language)
	if err != nil {
		s.redirectGoogleOAuthError(w, r, "google_account_failed")
		return
	}
	s.setSessionCookie(w, r, result.SessionID, result.ExpiresAt)
	http.Redirect(w, r, statePayload.ReturnTo, http.StatusSeeOther)
}

func (s *Server) githubOAuthStart(w http.ResponseWriter, r *http.Request) {
	if !s.githubOAuthConfigured() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "github_oauth_not_configured", "message": "GitHub OAuth is not configured"})
		return
	}
	state, err := randomURLToken(32)
	if err != nil {
		s.handleErr(w, err)
		return
	}
	returnTo := sanitizeOAuthReturnTo(r.URL.Query().Get("returnTo"))
	language := oauthLanguageFromRequest(r)
	cookieValue, err := s.signOAuthState(googleOAuthState{
		State:    state,
		Nonce:    "-",
		ReturnTo: returnTo,
		Language: language,
		IssuedAt: time.Now().UTC().Unix(),
	}, s.currentConfig().GitHubOAuth.ClientSecret)
	if err != nil {
		s.handleErr(w, err)
		return
	}
	s.setOAuthStateCookie(w, r, githubOAuthStateCookieName, "/api/v1/auth/github", cookieValue, 10*time.Minute)

	params := url.Values{}
	params.Set("client_id", s.currentConfig().GitHubOAuth.ClientID)
	params.Set("redirect_uri", s.currentConfig().GitHubOAuth.RedirectURL)
	params.Set("scope", "read:user user:email")
	params.Set("state", state)
	http.Redirect(w, r, githubOAuthAuthorizeURL+"?"+params.Encode(), http.StatusSeeOther)
}

func (s *Server) githubOAuthCallback(w http.ResponseWriter, r *http.Request) {
	if !s.githubOAuthConfigured() {
		s.redirectGitHubOAuthError(w, r, "github_oauth_not_configured")
		return
	}
	if providerErr := strings.TrimSpace(r.URL.Query().Get("error")); providerErr != "" {
		s.redirectGitHubOAuthError(w, r, "github_"+providerErr)
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	if code == "" || state == "" {
		s.redirectGitHubOAuthError(w, r, "invalid_github_callback")
		return
	}
	statePayload, err := s.oauthStateFromRequest(r, githubOAuthStateCookieName, s.currentConfig().GitHubOAuth.ClientSecret)
	if err != nil || subtle.ConstantTimeCompare([]byte(statePayload.State), []byte(state)) != 1 {
		s.redirectGitHubOAuthError(w, r, "invalid_github_state")
		return
	}
	s.clearOAuthStateCookie(w, r, githubOAuthStateCookieName, "/api/v1/auth/github")

	accessToken, err := exchangeGitHubOAuthCode(r.Context(), s.currentConfig().GitHubOAuth, code)
	if err != nil {
		s.redirectGitHubOAuthError(w, r, "github_token_exchange_failed")
		return
	}
	identity, err := fetchGitHubIdentity(r.Context(), accessToken)
	if err != nil {
		s.redirectGitHubOAuthError(w, r, "github_identity_failed")
		return
	}
	result, err := s.app.GitHubOAuth(r.Context(), identity.Email, identity.Name, identity.Subject, statePayload.Language)
	if err != nil {
		s.redirectGitHubOAuthError(w, r, "github_account_failed")
		return
	}
	s.setSessionCookie(w, r, result.SessionID, result.ExpiresAt)
	http.Redirect(w, r, statePayload.ReturnTo, http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		if s.handleErr(w, s.app.Logout(r.Context(), cookie.Value)) {
			return
		}
	}
	s.clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) logoutAll(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if s.handleErr(w, s.app.LogoutAll(r.Context(), user.ID)) {
		return
	}
	s.clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) startEmailVerification(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	resp, err := s.app.StartEmailVerificationWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) finishEmailVerification(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	user, err := s.app.FinishEmailVerificationWithContext(r.Context(), req.Token)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (s *Server) startPasswordReset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	resp, err := s.app.StartPasswordReset(r.Context(), req.Email)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) finishPasswordReset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	err := s.app.FinishPasswordReset(r.Context(), req.Token, req.Password)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (s *Server) updateMe(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		DisplayName string `json:"displayName"`
		Language    string `json:"language"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	updated, err := s.app.UpdateProfileWithContext(r.Context(), user.ID, req.DisplayName, req.Language)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) unlinkOAuthIdentity(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	updated, err := s.app.UnlinkOAuthIdentityWithContext(r.Context(), user.ID, chi.URLParam(r, "provider"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) requestAccountDeletion(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	updated, err := s.app.RequestAccountDeletionWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) cancelAccountDeletion(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	updated, err := s.app.CancelAccountDeletionWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) executeAccountDeletion(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	err := s.app.ExecuteAccountDeletionWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	s.clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) exportMe(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	payload, err := s.app.ExportUserWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="pastebox-export.json"`)
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) quota(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	quota, err := s.app.QuotaWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, quota)
}

func (s *Server) redeemCode(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	updated, err := s.app.RedeemCodeWithContext(r.Context(), user.ID, req.Code)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) listPastes(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	items, err := s.app.ListPastesWithContext(r.Context(), user.ID, app.ListOptions{
		Query:  r.URL.Query().Get("query"),
		Filter: r.URL.Query().Get("filter"),
		Tag:    r.URL.Query().Get("tag"),
		Limit:  parseListQueryInt(r.URL.Query().Get("limit")),
		Offset: parseListQueryInt(r.URL.Query().Get("offset")),
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pastes": items})
}

func parseListQueryInt(value string) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed < 0 {
		return 0
	}
	return parsed
}

func (s *Server) createPaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req pasteRequest
	if !s.decodePasteBody(w, r, &req) {
		return
	}
	paste, err := s.app.CreatePasteWithContext(r.Context(), user.ID, app.PasteInput{
		Title:            req.Title,
		Text:             req.Text,
		Tags:             req.Tags,
		Pinned:           req.Pinned,
		Favorite:         req.Favorite,
		ExpiresInSeconds: req.ExpiresInSeconds,
	})
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("paste created", "user_id", user.ID, "paste_id", paste.ID, "text_bytes", len([]byte(req.Text)), "tag_count", len(paste.Tags), "attachment_count", len(paste.Attachments))
	writeJSON(w, http.StatusCreated, paste)
}

func (s *Server) createGuestPaste(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GuestToken       string   `json:"guestToken"`
		Title            string   `json:"title"`
		Text             string   `json:"text"`
		Tags             []string `json:"tags"`
		ExpiresInSeconds int64    `json:"expiresInSeconds"`
		TurnstileToken   string   `json:"turnstileToken"`
	}
	if !s.decodePasteBody(w, r, &req) {
		return
	}
	token, paste, err := s.app.CreateGuestPasteWithContext(r.Context(), app.GuestCreatePasteInput{
		Token:            firstNonEmpty(req.GuestToken, guestTokenFromRequest(r)),
		Title:            req.Title,
		Text:             req.Text,
		Tags:             req.Tags,
		ExpiresInSeconds: req.ExpiresInSeconds,
		TurnstileToken:   req.TurnstileToken,
		RemoteIP:         s.clientIP(r),
	})
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("guest paste created", "paste_id", paste.ID, "text_bytes", len([]byte(req.Text)), "tag_count", len(paste.Tags), "attachment_count", len(paste.Attachments))
	writeJSON(w, http.StatusCreated, map[string]any{"guestToken": token, "paste": paste})
}

func (s *Server) getPaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	paste, err := s.app.GetPasteWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, paste)
}

func (s *Server) updatePaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req pastePatchRequest
	if !s.decodePasteBody(w, r, &req) {
		return
	}
	paste, err := s.app.UpdatePasteWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"), app.PastePatch{
		Title:    req.Title,
		Text:     req.Text,
		Tags:     req.Tags,
		HasTags:  req.Tags != nil,
		Pinned:   req.Pinned,
		Favorite: req.Favorite,
	})
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("paste updated", "user_id", user.ID, "paste_id", paste.ID, "text_changed", req.Text != nil, "tag_count", len(paste.Tags), "attachment_count", len(paste.Attachments))
	writeJSON(w, http.StatusOK, paste)
}

func (s *Server) deletePaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if s.handleErr(w, s.app.DeletePasteWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"))) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) extendPaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		ExpiresInSeconds int64 `json:"expiresInSeconds"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	paste, err := s.app.ExtendPasteWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"), req.ExpiresInSeconds)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, paste)
}

func (s *Server) uploadAttachment(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	pasteID := chi.URLParam(r, "pasteID")
	preflight, err := s.app.PreflightAttachmentUploadWithContext(r.Context(), user.ID, pasteID)
	if s.handleErr(w, err) {
		return
	}
	upload, _, err := readAttachmentMultipart(r, preflight.MaxBytes)
	if err != nil {
		if s.handleErr(w, err) {
			return
		}
		return
	}
	defer upload.Close()
	attachment, err := s.app.AddPreparedAttachmentWithContext(r.Context(), user.ID, pasteID, upload)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("attachment uploaded", "user_id", user.ID, "paste_id", attachment.PasteID, "attachment_id", attachment.ID, "size", attachment.Size, "content_type", attachment.ContentType)
	writeJSON(w, http.StatusCreated, attachment)
}

func (s *Server) uploadGuestAttachment(w http.ResponseWriter, r *http.Request) {
	pasteID := chi.URLParam(r, "pasteID")
	var preflight app.AttachmentUploadPreflight
	upload, err := guestUploadMultipart(r, func(token string, turnstileToken string) (int64, error) {
		resolved, resolveErr := s.app.PreflightGuestAttachmentUpload(r.Context(), token, pasteID, turnstileToken, s.clientIP(r))
		if resolveErr != nil {
			return 0, resolveErr
		}
		preflight = resolved
		return resolved.MaxBytes, nil
	})
	if err != nil {
		if s.handleErr(w, err) {
			return
		}
		return
	}
	defer upload.Close()
	attachment, err := s.app.AddPreflightedGuestAttachmentWithContext(r.Context(), preflight, upload)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("guest attachment uploaded", "paste_id", attachment.PasteID, "attachment_id", attachment.ID, "size", attachment.Size, "content_type", attachment.ContentType)
	writeJSON(w, http.StatusCreated, attachment)
}

func (s *Server) createGuestShare(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GuestToken       string `json:"guestToken"`
		Password         string `json:"password"`
		MaxVisits        int    `json:"maxVisits"`
		MaxDownloads     int    `json:"maxDownloads"`
		ExpiresInSeconds int64  `json:"expiresInSeconds"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	share, err := s.app.CreateGuestShareWithContext(r.Context(),
		firstNonEmpty(req.GuestToken, guestTokenFromRequest(r)),
		chi.URLParam(r, "pasteID"),
		app.ShareInput{
			Password:         req.Password,
			LoginRequired:    false,
			MaxVisits:        req.MaxVisits,
			MaxDownloads:     req.MaxDownloads,
			ExpiresInSeconds: req.ExpiresInSeconds,
		},
	)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, share)
}

func (s *Server) downloadAttachment(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	download, err := s.app.OpenAttachmentRangeWithContext(r.Context(), user.ID, chi.URLParam(r, "attachmentID"), r.Header.Get("Range"), true)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("attachment download opened", "user_id", user.ID, "attachment_id", download.Attachment.ID, "size", download.Size, "partial", download.Partial, "redirected", download.RedirectURL != "", "content_type", download.Attachment.ContentType)
	s.writeDownloadStream(w, download)
}

func (s *Server) createShare(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Password         string `json:"password"`
		LoginRequired    bool   `json:"loginRequired"`
		MaxVisits        int    `json:"maxVisits"`
		MaxDownloads     int    `json:"maxDownloads"`
		ExpiresInSeconds int64  `json:"expiresInSeconds"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	share, err := s.app.CreateShareWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"), app.ShareInput{
		Password:         req.Password,
		LoginRequired:    req.LoginRequired,
		MaxVisits:        req.MaxVisits,
		MaxDownloads:     req.MaxDownloads,
		ExpiresInSeconds: req.ExpiresInSeconds,
	})
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("share created", "user_id", user.ID, "paste_id", share.PasteID, "share_id", share.ID, "login_required", share.LoginRequired, "has_password", share.HasPassword)
	writeJSON(w, http.StatusCreated, share)
}

func (s *Server) listShares(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	shares, err := s.app.ListSharesWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shares": shares})
}

func (s *Server) revokeShare(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if s.handleErr(w, s.app.RevokeShareWithContext(r.Context(), user.ID, chi.URLParam(r, "shareID"))) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

func (s *Server) accessShare(w http.ResponseWriter, r *http.Request) {
	viewerID := s.optionalUserID(r)
	token := chi.URLParam(r, "token")
	var req struct {
		Password string `json:"password"`
	}
	if !s.decodeOptionalLimited(w, r, &req, shareAccessBodyLimitBytes) {
		return
	}
	paste, share, transfer, err := s.app.AccessShareWithTransferContext(r.Context(), token, req.Password, viewerID, s.transferClaimToken(r))
	if s.handleErr(w, err) {
		return
	}
	grantViewerID := ""
	if share.LoginRequired {
		grantViewerID = viewerID
	}
	s.setShareAccessCookie(w, r, token, grantViewerID)
	s.logger.Debug("share access granted", "share_id", share.ID, "paste_id", share.PasteID, "viewer_authenticated", viewerID != "", "login_required", share.LoginRequired, "has_password", share.HasPassword, "transfer_backed", transfer != nil)
	body := map[string]any{"paste": paste, "share": share}
	if transfer != nil {
		// The claim state travels with the page so the recipient can see how
		// many claims are left without any read spending one.
		body["transfer"] = transfer
	}
	writeJSON(w, http.StatusOK, body)
}

func (s *Server) downloadSharedAttachment(w http.ResponseWriter, r *http.Request) {
	viewerID := s.optionalUserID(r)
	token := chi.URLParam(r, "token")
	// A transfer-backed share is served only to a live claim session; a legacy
	// share keeps the short-lived page-access grant. The app decides which one
	// applies, so the 15-minute grant is never a way around the claim quota.
	download, err := s.app.OpenSharedAttachmentRangeWithClaimOrAccessGrantContext(
		r.Context(),
		token,
		s.transferClaimToken(r),
		s.validShareAccessCookie(r, token, viewerID),
		chi.URLParam(r, "attachmentID"),
		viewerID,
		r.Header.Get("Range"),
		true,
	)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("shared attachment download opened", "attachment_id", download.Attachment.ID, "share_token_route", "/api/v1/shares/{token}/attachments/{attachmentID}/download", "viewer_authenticated", viewerID != "", "size", download.Size, "partial", download.Partial, "redirected", download.RedirectURL != "")
	s.writeDownloadStream(w, download)
}

func (s *Server) prices(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Prices())
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Provider string `json:"provider"`
		PlanID   string `json:"planId"`
		Period   string `json:"period"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	order, err := s.app.CreateOrderWithContext(r.Context(), user.ID, req.Provider, req.PlanID, req.Period)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	orders, err := s.app.ListOrdersWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": orders})
}

func (s *Server) billingWebhook(w http.ResponseWriter, r *http.Request) {
	provider := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "provider")))
	defer r.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_webhook", "message": "failed to read webhook body"})
		return
	}

	input, err := s.verifiedBillingWebhookInput(provider, raw, r.Header)
	if s.handleErr(w, err) {
		return
	}
	event, order, err := s.app.ProcessBillingWebhookWithContext(r.Context(), input)
	if s.handleErr(w, err) {
		return
	}
	if provider == "epusdt" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"webhookEvent": event, "order": order})
}

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Target string `json:"target"`
		Reason string `json:"reason"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	reporterID := s.optionalUserID(r)
	report, err := s.app.ReportWithContext(r.Context(), reporterID, req.Target, req.Reason)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, report)
}

func (s *Server) adminDashboard(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	payload, err := s.app.AdminDashboardWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) adminRuntimeConfig(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	cfg, err := s.app.AdminRuntimeConfigWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) adminUpdateRuntimeConfig(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req app.RuntimeConfigPatch
	if !s.decode(w, r, &req) {
		return
	}
	cfg, err := s.app.AdminUpdateRuntimeConfigWithContext(r.Context(), user.ID, req)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Debug("runtime config updated", "actor_id", user.ID, "log_level", cfg.LogLevel, "guest_uploads_enabled", cfg.GuestUploads.Enabled, "rate_limits_enabled", cfg.RateLimits.Enabled, "alerts_enabled", cfg.Alerts.Enabled)
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) adminManagedConfig(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	cfg, err := s.app.AdminManagedConfigWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) adminUpdateManagedConfig(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req app.ManagedConfigUpdate
	if !s.decode(w, r, &req) {
		return
	}
	cfg, err := s.app.AdminUpdateManagedConfigWithContext(r.Context(), user.ID, req)
	if s.handleErr(w, err) {
		return
	}
	s.logger.Info("managed application config updated", "actor_id", user.ID, "public_url", cfg.Config.Site.PublicURL)
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) adminRuntimePanel(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	panel, err := s.app.AdminRuntimePanelWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, panel)
}

func (s *Server) adminManualWorkItems(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	items, err := s.app.AdminManualWorkItemsWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) adminUpdateCatalog(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req app.AdminPlanUpdate
	if !s.decode(w, r, &req) {
		return
	}
	catalog, err := s.app.AdminUpdateCatalogWithContext(r.Context(), user.ID, req)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, catalog)
}

func (s *Server) adminUpdateCatalogEntries(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req app.AdminPlanUpdate
	if !s.decode(w, r, &req) {
		return
	}
	catalog, err := s.app.AdminUpdateCatalogEntries(r.Context(), user.ID, req)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, catalog)
}

func (s *Server) adminProviderTest(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	cfg, err := s.app.AdminProviderTestWithContext(r.Context(), user.ID, chi.URLParam(r, "provider"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) adminRedemptionBatches(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	batches, err := s.app.AdminListRedemptionBatchesWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"batches": batches})
}

func (s *Server) adminCreateRedemptionBatch(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		PlanID                string     `json:"planId"`
		DurationDays          int        `json:"durationDays"`
		Quantity              int        `json:"quantity"`
		ExpiresAt             *time.Time `json:"expiresAt"`
		MaxTotalRedemptions   int        `json:"maxTotalRedemptions"`
		MaxRedemptionsPerUser int        `json:"maxRedemptionsPerUser"`
		AllowedEmails         []string   `json:"allowedEmails"`
		AllowedDomains        []string   `json:"allowedDomains"`
		Note                  string     `json:"note"`
		Disabled              bool       `json:"disabled"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	batch, err := s.app.AdminCreateRedemptionBatchWithContext(r.Context(), user.ID, app.RedemptionBatchInput{
		PlanID:                req.PlanID,
		DurationDays:          req.DurationDays,
		Quantity:              req.Quantity,
		ExpiresAt:             req.ExpiresAt,
		MaxTotalRedemptions:   req.MaxTotalRedemptions,
		MaxRedemptionsPerUser: req.MaxRedemptionsPerUser,
		AllowedEmails:         req.AllowedEmails,
		AllowedDomains:        req.AllowedDomains,
		Note:                  req.Note,
		Disabled:              req.Disabled,
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusCreated, batch)
}

func (s *Server) adminUpdateRedemptionBatch(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Disabled bool   `json:"disabled"`
		Note     string `json:"note"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	batch, err := s.app.AdminUpdateRedemptionBatchWithContext(r.Context(), user.ID, chi.URLParam(r, "batchID"), req.Disabled, req.Note)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, batch)
}

func (s *Server) adminAlertEvents(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	events, err := s.app.AdminAlertEventsWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"alerts": events})
}

func (s *Server) adminSendTestAlert(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Message string `json:"message"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	event, err := s.app.AdminSendTestAlertWithContext(r.Context(), user.ID, req.Message)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, event)
}

func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	users, err := s.app.AdminUsersWithContext(r.Context(), user.ID, app.ListOptions{
		Query:  r.URL.Query().Get("query"),
		Limit:  parseListQueryInt(r.URL.Query().Get("limit")),
		Offset: parseListQueryInt(r.URL.Query().Get("offset")),
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (s *Server) adminSetUserPlan(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		PlanID    string     `json:"planId"`
		ExpiresAt *time.Time `json:"expiresAt"`
		Reason    string     `json:"reason"`
		TicketID  string     `json:"ticketId"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	updated, err := s.app.AdminSetUserPlanWithContext(r.Context(), user.ID, chi.URLParam(r, "userID"), req.PlanID, req.ExpiresAt, req.Reason, req.TicketID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) adminFreezeUser(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Frozen bool `json:"frozen"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	updated, err := s.app.AdminFreezeUserWithContext(r.Context(), user.ID, chi.URLParam(r, "userID"), req.Frozen)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) adminPastes(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	pastes, err := s.app.AdminPastesWithContext(r.Context(), user.ID, app.ListOptions{
		Limit:  parseListQueryInt(r.URL.Query().Get("limit")),
		Offset: parseListQueryInt(r.URL.Query().Get("offset")),
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pastes": pastes})
}

func (s *Server) adminTakedownPaste(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if s.handleErr(w, s.app.AdminTakedownPasteWithContext(r.Context(), user.ID, chi.URLParam(r, "pasteID"))) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "taken_down"})
}

func (s *Server) adminAttachments(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	attachments, err := s.app.AdminAttachmentsWithContext(r.Context(), user.ID, app.ListOptions{
		Query:  r.URL.Query().Get("query"),
		Limit:  parseListQueryInt(r.URL.Query().Get("limit")),
		Offset: parseListQueryInt(r.URL.Query().Get("offset")),
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"attachments": attachments})
}

func (s *Server) adminFreezeAttachment(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Frozen bool `json:"frozen"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	attachment, err := s.app.AdminFreezeAttachmentWithContext(r.Context(), user.ID, chi.URLParam(r, "attachmentID"), req.Frozen)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, attachment)
}

func (s *Server) adminRetryScan(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	attachment, err := s.app.AdminRetryScanWithContext(r.Context(), user.ID, chi.URLParam(r, "attachmentID"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, attachment)
}

func (s *Server) adminShares(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	shares, err := s.app.AdminSharesWithContext(r.Context(), user.ID, app.ListOptions{
		Limit:  parseListQueryInt(r.URL.Query().Get("limit")),
		Offset: parseListQueryInt(r.URL.Query().Get("offset")),
	})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shares": shares})
}

func (s *Server) adminRevokeShare(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	share, err := s.app.AdminRevokeShareWithContext(r.Context(), user.ID, chi.URLParam(r, "shareID"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, share)
}

func (s *Server) adminOrders(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	orders, err := s.app.AdminOrdersPage(r.Context(), user.ID, app.ListOptions{Limit: parseListQueryInt(r.URL.Query().Get("limit")), Offset: parseListQueryInt(r.URL.Query().Get("offset"))})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": orders})
}

func (s *Server) adminWebhookEvents(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	events, err := s.app.AdminWebhookEventsPage(r.Context(), user.ID, app.ListOptions{Limit: parseListQueryInt(r.URL.Query().Get("limit")), Offset: parseListQueryInt(r.URL.Query().Get("offset"))})
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"webhookEvents": events})
}

func (s *Server) adminReplayWebhookEvent(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	event, err := s.app.ReplayWebhookEventWithContext(r.Context(), user.ID, chi.URLParam(r, "eventID"))
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, event)
}

func (s *Server) adminAuditLogs(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	logs, err := s.app.AdminAuditLogsWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"auditLogs": logs})
}

func (s *Server) adminQueues(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	queues, err := s.app.AdminQueuesWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, queues)
}

func (s *Server) adminResolveReport(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	report, err := s.app.AdminResolveReportWithContext(r.Context(), user.ID, chi.URLParam(r, "reportID"), req.Status)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) adminRunCleanup(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	result, err := s.app.RunCleanupWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) adminRunBillingReconciliation(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	result, err := s.app.RunBillingReconciliationWithContext(r.Context(), user.ID)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) adminMarkOrderPaid(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		TxID   string `json:"txId"`
		Reason string `json:"reason"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	order, err := s.app.MarkOrderPaidWithContext(r.Context(), user.ID, chi.URLParam(r, "orderID"), req.TxID, req.Reason)
	if s.handleErr(w, err) {
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *Server) staticFallback(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
		return
	}

	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "static_unavailable"})
		return
	}

	filePath := strings.TrimPrefix(r.URL.Path, "/")
	if filePath == "" {
		filePath = "index.html"
	}
	if info, err := fs.Stat(sub, filePath); err == nil && !info.IsDir() {
		if strings.HasPrefix(filePath, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if filePath == "index.html" {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		http.FileServer(http.FS(sub)).ServeHTTP(w, r)
		return
	}
	if strings.Contains(filePath, ".") {
		http.NotFound(w, r)
		return
	}

	index, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "static_unavailable"})
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(index)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		status := ww.Status()
		if status == 0 {
			status = http.StatusOK
		}
		routePath := requestRoutePath(r)
		s.recordHTTPRequest(r.Method, routePath, status)

		s.logger.Info(
			"http request",
			"method", r.Method,
			"path", routePath,
			"status", status,
			"bytes", ww.BytesWritten(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", middleware.GetReqID(r.Context()),
		)
	})
}

func (s *Server) secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		header.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' https://challenges.cloudflare.com; frame-src https://challenges.cloudflare.com; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'; base-uri 'self'; object-src 'none'; frame-ancestors 'none'; form-action 'self'")
		if cfg := s.currentConfig(); cfg.AppEnv == "production" && strings.HasPrefix(strings.ToLower(strings.TrimSpace(cfg.PublicURL)), "https://") {
			header.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}
		if s.corsOriginAllowed(origin) {
			header := w.Header()
			header.Add("Vary", "Origin")
			header.Set("Access-Control-Allow-Origin", origin)
			header.Set("Access-Control-Allow-Credentials", "true")
			header.Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token, "+guestTokenHeaderName+", "+turnstileTokenHeaderName)
			header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			header.Set("Access-Control-Max-Age", "600")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) corsOriginAllowed(origin string) bool {
	for _, allowed := range s.currentConfig().CORSAllowedOrigins {
		if strings.EqualFold(strings.TrimSpace(allowed), origin) {
			return true
		}
	}
	return false
}

func requestRoutePath(r *http.Request) string {
	if routePath := chi.RouteContext(r.Context()).RoutePattern(); routePath != "" {
		return routePath
	}
	path := r.URL.Path
	if path == "" || path == "/" {
		return "/"
	}
	if strings.HasPrefix(path, "/api/") {
		return "/api/{unmatched}"
	}
	if strings.Contains(strings.TrimPrefix(path, "/"), ".") {
		return "/{asset}"
	}
	return "/{frontend}"
}

func (s *Server) recordHTTPRequest(method string, routePath string, status int) {
	s.metricsMu.Lock()
	defer s.metricsMu.Unlock()
	s.httpRequests[httpMetricKey{Method: method, Path: routePath, Status: status}]++
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{buckets: map[string]rateLimitBucket{}}
}

func (s *Server) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rule, ok := s.rateLimitRule(r)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}

		keys := []string{rule.Category + ":ip:" + s.clientIP(r)}
		if userID := s.rateLimitUserID(r); userID != "" {
			keys = append(keys, rule.Category+":user:"+userID)
		}
		now := time.Now().UTC()
		allowed := true
		retryAfter := 0
		usedRedis := false
		s.redisMu.RLock()
		redisClient := s.redis
		s.redisMu.RUnlock()
		if redisClient != nil && redisClient.Configured() {
			rAllowed, rRetryAfter, rErr := redisClient.AllowFixedWindow(r.Context(), keys, rule.Limit, rule.Window, now)
			if rErr == nil {
				allowed = rAllowed
				retryAfter = rRetryAfter
				usedRedis = true
			} else if s.logger != nil {
				s.logger.Debug("redis rate limiter unavailable, falling back to local memory", "error", rErr)
			}
		}
		if !usedRedis {
			allowed, retryAfter = s.rateLimiter.allow(keys, rule.Limit, rule.Window, now)
		}
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited", "message": "too many requests"})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) rateLimitRule(r *http.Request) (rateLimitRule, bool) {
	cfg := s.app.PublicRateLimitsConfig()
	if !cfg.Enabled || cfg.WindowSeconds <= 0 || !strings.HasPrefix(r.URL.Path, "/api/v1/") {
		return rateLimitRule{}, false
	}
	switch r.Method {
	case http.MethodHead, http.MethodOptions:
		return rateLimitRule{}, false
	}

	window := time.Duration(cfg.WindowSeconds) * time.Second
	path := r.URL.Path
	switch {
	case strings.HasPrefix(path, "/api/v1/billing/webhooks/"):
		return rateLimitRule{Category: "webhook", Limit: cfg.WebhookLimit, Window: window}, cfg.WebhookLimit > 0
	case path == "/api/v1/auth/registration/email-verification/start" || path == "/api/v1/auth/email-verification/start":
		return rateLimitRule{Category: "email_verification", Limit: cfg.EmailVerificationLimit, Window: window}, cfg.EmailVerificationLimit > 0
	case path == "/api/v1/auth/register":
		return rateLimitRule{Category: "register", Limit: cfg.RegisterLimit, Window: window}, cfg.RegisterLimit > 0
	case path == "/api/v1/auth/login":
		return rateLimitRule{Category: "login", Limit: cfg.LoginLimit, Window: window}, cfg.LoginLimit > 0
	case strings.HasPrefix(path, "/api/v1/auth/"):
		return rateLimitRule{Category: "auth", Limit: cfg.LoginLimit, Window: window}, cfg.LoginLimit > 0
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/api/v1/shares/") && strings.Contains(path, "/claims"):
		return rateLimitRule{Category: "share_access", Limit: cfg.ShareAccessLimit, Window: window}, cfg.ShareAccessLimit > 0
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/api/v1/shares/") && strings.HasSuffix(path, "/access"):
		return rateLimitRule{Category: "share_access", Limit: cfg.ShareAccessLimit, Window: window}, cfg.ShareAccessLimit > 0
	case r.Method == http.MethodPost && path == "/api/v1/pickups":
		return rateLimitRule{Category: "pickup", Limit: cfg.ShareAccessLimit, Window: window}, cfg.ShareAccessLimit > 0
	case r.Method == http.MethodGet && strings.HasSuffix(path, "/download"):
		return rateLimitRule{Category: "download", Limit: cfg.DownloadLimit, Window: window}, cfg.DownloadLimit > 0
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/api/v1/pastes/") && strings.HasSuffix(path, "/attachments"):
		return rateLimitRule{Category: "upload", Limit: cfg.UploadLimit, Window: window}, cfg.UploadLimit > 0
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/api/v1/guest/pastes/") && strings.HasSuffix(path, "/attachments"):
		return rateLimitRule{Category: "upload", Limit: cfg.UploadLimit, Window: window}, cfg.UploadLimit > 0
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/api/v1/pastes/") && strings.HasSuffix(path, "/shares"):
		return rateLimitRule{Category: "share_create", Limit: cfg.ShareCreateLimit, Window: window}, cfg.ShareCreateLimit > 0
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/api/v1/guest/pastes/") && strings.HasSuffix(path, "/shares"):
		return rateLimitRule{Category: "share_create", Limit: cfg.ShareCreateLimit, Window: window}, cfg.ShareCreateLimit > 0
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/api/v1/transfers/") && strings.Contains(path, "/items/"):
		return rateLimitRule{Category: "upload", Limit: cfg.UploadLimit, Window: window}, cfg.UploadLimit > 0
	case r.Method == http.MethodPost && strings.HasPrefix(path, "/api/v1/guest/transfers/") && strings.Contains(path, "/items/"):
		return rateLimitRule{Category: "upload", Limit: cfg.UploadLimit, Window: window}, cfg.UploadLimit > 0
	case requiresCSRF(r):
		return rateLimitRule{Category: "write", Limit: cfg.WriteLimit, Window: window}, cfg.WriteLimit > 0
	default:
		return rateLimitRule{}, false
	}
}

type requestSessionContextKey struct{}

type requestSessionState struct {
	mu       sync.Mutex
	resolved bool
	token    string
	user     app.UserView
	err      error
}

func (s *Server) withRequestSessionCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), requestSessionContextKey{}, &requestSessionState{})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) sessionUser(r *http.Request) (app.UserView, bool, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return app.UserView{}, false, nil
	}
	if state, ok := r.Context().Value(requestSessionContextKey{}).(*requestSessionState); ok && state != nil {
		state.mu.Lock()
		if state.resolved && state.token == cookie.Value {
			user, cachedErr := state.user, state.err
			state.mu.Unlock()
			return user, true, cachedErr
		}
		state.mu.Unlock()

		user, lookupErr := s.app.UserForSessionWithContext(r.Context(), cookie.Value)
		state.mu.Lock()
		state.resolved = true
		state.token = cookie.Value
		state.user = user
		state.err = lookupErr
		state.mu.Unlock()
		return user, true, lookupErr
	}
	user, lookupErr := s.app.UserForSessionWithContext(r.Context(), cookie.Value)
	return user, true, lookupErr
}

func (s *Server) rateLimitUserID(r *http.Request) string {
	user, hasCookie, err := s.sessionUser(r)
	if !hasCookie || err != nil {
		return ""
	}
	return user.ID
}

func (rl *rateLimiter) allow(keys []string, limit int, window time.Duration, now time.Time) (bool, int) {
	if limit <= 0 || window <= 0 || len(keys) == 0 {
		return true, 0
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.pruneLocked(now, window)

	retryAfter := 0
	for _, key := range keys {
		bucket, ok := rl.buckets[key]
		if !ok || !bucket.WindowStart.Add(window).After(now) {
			continue
		}
		if bucket.Count >= limit {
			retryAfter = max(retryAfter, retryAfterSeconds(bucket.WindowStart.Add(window).Sub(now)))
		}
	}
	if retryAfter > 0 {
		return false, retryAfter
	}

	for _, key := range keys {
		bucket, ok := rl.buckets[key]
		if !ok || !bucket.WindowStart.Add(window).After(now) {
			bucket = rateLimitBucket{WindowStart: now}
		}
		bucket.Count++
		rl.buckets[key] = bucket
	}
	return true, 0
}

func (rl *rateLimiter) pruneLocked(now time.Time, window time.Duration) {
	if !rl.lastCleanup.IsZero() && now.Sub(rl.lastCleanup) < time.Minute {
		return
	}
	for key, bucket := range rl.buckets {
		if !bucket.WindowStart.Add(window).After(now) {
			delete(rl.buckets, key)
		}
	}
	rl.lastCleanup = now
}

func retryAfterSeconds(remaining time.Duration) int {
	if remaining <= 0 {
		return 1
	}
	seconds := int(remaining / time.Second)
	if remaining%time.Second != 0 {
		seconds++
	}
	if seconds < 1 {
		return 1
	}
	return seconds
}

func trustedProxyPrefixes(values []string, logger *slog.Logger) []netip.Prefix {
	prefixes := make([]netip.Prefix, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(value)
		if err != nil {
			if addr, addrErr := netip.ParseAddr(value); addrErr == nil {
				addr = addr.Unmap()
				prefix = netip.PrefixFrom(addr, addr.BitLen())
			} else {
				logger.Warn("invalid trusted proxy CIDR ignored", "cidr", value)
				continue
			}
		}
		prefixes = append(prefixes, prefix.Masked())
	}
	return prefixes
}

func (s *Server) clientIP(r *http.Request) string {
	peer, ok := remoteIP(r.RemoteAddr)
	if !ok {
		if strings.TrimSpace(r.RemoteAddr) == "" {
			return "unknown"
		}
		return strings.TrimSpace(r.RemoteAddr)
	}
	if !ipInPrefixes(peer, s.trustedProxy) {
		return peer.String()
	}

	forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if forwarded == "" {
		forwarded = strings.TrimSpace(r.Header.Get("X-Real-IP"))
	}
	if forwarded == "" {
		return peer.String()
	}
	hops := strings.Split(forwarded, ",")
	parsed := make([]netip.Addr, 0, len(hops))
	for _, hop := range hops {
		addr, err := netip.ParseAddr(strings.TrimSpace(hop))
		if err != nil {
			return peer.String()
		}
		parsed = append(parsed, addr.Unmap())
	}
	for i := len(parsed) - 1; i >= 0; i-- {
		if !ipInPrefixes(parsed[i], s.trustedProxy) {
			return parsed[i].String()
		}
	}
	return parsed[0].String()
}

func remoteIP(remoteAddr string) (netip.Addr, bool) {
	remoteAddr = strings.TrimSpace(remoteAddr)
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil {
		remoteAddr = host
	}
	addr, err := netip.ParseAddr(remoteAddr)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}

func ipInPrefixes(addr netip.Addr, prefixes []netip.Prefix) bool {
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func (s *Server) csrfProtection(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !requiresCSRF(r) {
			next.ServeHTTP(w, r)
			return
		}
		if !s.validCSRF(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "csrf_required", "message": "CSRF token is missing or invalid"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func requiresCSRF(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return !strings.HasPrefix(r.URL.Path, "/api/v1/billing/webhooks/")
}

type pasteRequest struct {
	Title            string   `json:"title"`
	Text             string   `json:"text"`
	Tags             []string `json:"tags"`
	Pinned           bool     `json:"pinned"`
	Favorite         bool     `json:"favorite"`
	ExpiresInSeconds int64    `json:"expiresInSeconds"`
}

type pastePatchRequest struct {
	Title    *string  `json:"title"`
	Text     *string  `json:"text"`
	Tags     []string `json:"tags"`
	Pinned   *bool    `json:"pinned"`
	Favorite *bool    `json:"favorite"`
}

const maxPasteBodyJSONBytes int64 = 12 << 20

func (s *Server) decode(w http.ResponseWriter, r *http.Request, target any) bool {
	return s.decodeLimited(w, r, target, 2<<20, false)
}

func (s *Server) decodePasteBody(w http.ResponseWriter, r *http.Request, target any) bool {
	return s.decodeLimited(w, r, target, maxPasteBodyJSONBytes, false)
}

func (s *Server) decodeOptionalLimited(w http.ResponseWriter, r *http.Request, target any, limit int64) bool {
	return s.decodeLimited(w, r, target, limit, true)
}

func (s *Server) decodeLimited(w http.ResponseWriter, r *http.Request, target any, limit int64, allowEmpty bool) bool {
	defer r.Body.Close()
	body, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json", "message": "request body is invalid"})
		return false
	}
	if int64(len(body)) > limit {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request_body_too_large", "message": "request body exceeds limit"})
		return false
	}
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		if allowEmpty {
			return true
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json", "message": "request body is invalid"})
		return false
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json", "message": "request body is invalid"})
		return false
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json", "message": "request body is invalid"})
		return false
	}
	return true
}

func (s *Server) requireUser(w http.ResponseWriter, r *http.Request) (app.UserView, bool) {
	user, hasCookie, err := s.sessionUser(r)
	if !hasCookie {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthenticated", "message": "login required"})
		return app.UserView{}, false
	}
	if s.handleErr(w, err) {
		return app.UserView{}, false
	}
	return user, true
}

func (s *Server) optionalUserID(r *http.Request) string {
	user, hasCookie, err := s.sessionUser(r)
	if !hasCookie || err != nil {
		return ""
	}
	return user.ID
}

type googleOAuthState struct {
	State    string `json:"state"`
	Nonce    string `json:"nonce"`
	ReturnTo string `json:"returnTo"`
	Language string `json:"language,omitempty"`
	IssuedAt int64  `json:"issuedAt"`
}

type googleTokenResponse struct {
	IDToken string `json:"id_token"`
	Error   string `json:"error"`
}

type googleIdentity struct {
	Subject string
	Email   string
	Name    string
}

type githubTokenResponse struct {
	AccessToken string `json:"access_token"`
	Error       string `json:"error"`
}

type githubUserResponse struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type githubEmailResponse struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

type googleIDTokenHeader struct {
	Algorithm string `json:"alg"`
	KeyID     string `json:"kid"`
}

type googleIDTokenClaims struct {
	Issuer        string `json:"iss"`
	Audience      string `json:"aud"`
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified any    `json:"email_verified"`
	Name          string `json:"name"`
	Nonce         string `json:"nonce"`
	ExpiresAt     int64  `json:"exp"`
	NotBefore     int64  `json:"nbf"`
}

type googleJWKS struct {
	Keys []googleJWK `json:"keys"`
}

type googleJWK struct {
	KeyType   string `json:"kty"`
	Use       string `json:"use"`
	Algorithm string `json:"alg"`
	KeyID     string `json:"kid"`
	Modulus   string `json:"n"`
	Exponent  string `json:"e"`
}

type stripeWebhookPayload struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Object map[string]any `json:"object"`
	} `json:"data"`
}

type epusdtWebhookPayload struct {
	PID          string         `json:"pid"`
	OrderID      string         `json:"order_id"`
	TradeID      string         `json:"trade_id"`
	TxID         string         `json:"txid"`
	Status       string         `json:"status"`
	Signature    string         `json:"signature"`
	Raw          map[string]any `json:"-"`
	Amount       any            `json:"amount,omitempty"`
	ActualAmount any            `json:"actual_amount,omitempty"`
}

func (s *Server) googleOAuthConfigured() bool {
	return strings.TrimSpace(s.currentConfig().GoogleOAuth.ClientID) != "" &&
		strings.TrimSpace(s.currentConfig().GoogleOAuth.ClientSecret) != "" &&
		strings.TrimSpace(s.currentConfig().GoogleOAuth.RedirectURL) != ""
}

func (s *Server) githubOAuthConfigured() bool {
	return strings.TrimSpace(s.currentConfig().GitHubOAuth.ClientID) != "" &&
		strings.TrimSpace(s.currentConfig().GitHubOAuth.ClientSecret) != "" &&
		strings.TrimSpace(s.currentConfig().GitHubOAuth.RedirectURL) != ""
}

func (s *Server) verifiedBillingWebhookInput(provider string, raw []byte, header http.Header) (app.BillingWebhookInput, error) {
	switch provider {
	case "stripe":
		return s.verifiedStripeWebhookInput(raw, header.Get("Stripe-Signature"))
	case "epusdt":
		return s.verifiedEpusdtWebhookInput(raw)
	default:
		return app.BillingWebhookInput{}, app.E(http.StatusBadRequest, "invalid_provider", "provider must be stripe or epusdt")
	}
}

func (s *Server) verifiedStripeWebhookInput(raw []byte, signatureHeader string) (app.BillingWebhookInput, error) {
	if strings.TrimSpace(s.currentConfig().Stripe.WebhookSecret) == "" {
		return app.BillingWebhookInput{}, app.E(http.StatusServiceUnavailable, "webhook_not_configured", "Stripe webhook secret is not configured")
	}
	if !validStripeSignature(raw, signatureHeader, s.currentConfig().Stripe.WebhookSecret, time.Now().UTC()) {
		return app.BillingWebhookInput{}, app.E(http.StatusBadRequest, "invalid_webhook_signature", "Stripe webhook signature is invalid")
	}
	var payload stripeWebhookPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return app.BillingWebhookInput{}, app.E(http.StatusBadRequest, "invalid_json", "request body is invalid")
	}
	orderID := stringFromObject(payload.Data.Object, "client_reference_id")
	if orderID == "" {
		orderID = stringFromObject(payload.Data.Object, "metadata.orderId")
	}
	txID := stringFromObject(payload.Data.Object, "payment_intent")
	if txID == "" {
		txID = stringFromObject(payload.Data.Object, "id")
	}
	return app.BillingWebhookInput{
		Provider:       "stripe",
		EventType:      strings.TrimSpace(payload.Type),
		OrderID:        orderID,
		TxID:           txID,
		IdempotencyKey: firstNonEmpty(payload.ID, stringFromObject(payload.Data.Object, "id")),
		Metadata: map[string]any{
			"stripeObject": payload.Data.Object,
		},
	}, nil
}

func (s *Server) verifiedEpusdtWebhookInput(raw []byte) (app.BillingWebhookInput, error) {
	if strings.TrimSpace(s.currentConfig().Epusdt.SecretKey) == "" {
		return app.BillingWebhookInput{}, app.E(http.StatusServiceUnavailable, "webhook_not_configured", "Epusdt webhook secret is not configured")
	}
	var payload epusdtWebhookPayload
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&payload.Raw); err != nil {
		return app.BillingWebhookInput{}, app.E(http.StatusBadRequest, "invalid_json", "request body is invalid")
	}
	payload.PID = stringFromObject(payload.Raw, "pid")
	payload.OrderID = stringFromObject(payload.Raw, "order_id")
	payload.TradeID = stringFromObject(payload.Raw, "trade_id")
	payload.TxID = stringFromObject(payload.Raw, "txid")
	payload.Status = stringFromObject(payload.Raw, "status")
	payload.Signature = stringFromObject(payload.Raw, "signature")
	payload.Amount = payload.Raw["amount"]
	payload.ActualAmount = payload.Raw["actual_amount"]

	if strings.TrimSpace(s.currentConfig().Epusdt.PID) != "" && payload.PID != strings.TrimSpace(s.currentConfig().Epusdt.PID) {
		return app.BillingWebhookInput{}, app.E(http.StatusBadRequest, "invalid_webhook", "Epusdt merchant id is invalid")
	}
	if !validEpusdtSignature(payload.Raw, s.currentConfig().Epusdt.SecretKey) {
		return app.BillingWebhookInput{}, app.E(http.StatusBadRequest, "invalid_webhook_signature", "Epusdt webhook signature is invalid")
	}
	eventType := epusdtEventType(payload.Status)
	idempotencyKey := firstNonEmpty(payload.TradeID, payload.TxID, payload.OrderID)
	if eventType == "epusdt.payment.pending" && idempotencyKey != "" {
		idempotencyKey += ":pending"
	}
	return app.BillingWebhookInput{
		Provider:       "epusdt",
		EventType:      eventType,
		OrderID:        payload.OrderID,
		TxID:           firstNonEmpty(payload.TxID, payload.TradeID),
		IdempotencyKey: idempotencyKey,
		Metadata: map[string]any{
			"amount":       payload.Amount,
			"actualAmount": payload.ActualAmount,
			"tradeId":      payload.TradeID,
		},
	}, nil
}

func validStripeSignature(raw []byte, signatureHeader string, secret string, now time.Time) bool {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return false
	}
	values := map[string][]string{}
	for _, part := range strings.Split(signatureHeader, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		values[key] = append(values[key], value)
	}
	timestamp := ""
	if ts := values["t"]; len(ts) > 0 {
		timestamp = ts[0]
	}
	if timestamp == "" || len(values["v1"]) == 0 {
		return false
	}
	parsed, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	signedAt := time.Unix(parsed, 0)
	if now.Sub(signedAt) > 5*time.Minute || signedAt.Sub(now) > 5*time.Minute {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(raw)
	want := hex.EncodeToString(mac.Sum(nil))
	for _, candidate := range values["v1"] {
		if subtle.ConstantTimeCompare([]byte(candidate), []byte(want)) == 1 {
			return true
		}
	}
	return false
}

func validEpusdtSignature(values map[string]any, secret string) bool {
	signature := stringFromObject(values, "signature")
	if signature == "" || strings.TrimSpace(secret) == "" {
		return false
	}
	keys := make([]string, 0, len(values))
	for key, value := range values {
		if key == "signature" || stringFromAny(value) == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+stringFromAny(values[key]))
	}
	base := strings.Join(parts, "&") + strings.TrimSpace(secret)
	sum := md5.Sum([]byte(base))
	want := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(signature)), []byte(want)) == 1
}

func epusdtEventType(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "success", "succeeded", "paid", "completed", "2":
		return "epusdt.payment.succeeded"
	case "pending", "waiting", "unpaid", "1":
		return "epusdt.payment.pending"
	case "expired", "timeout", "3":
		return "epusdt.payment.expired"
	case "canceled", "cancelled":
		return "epusdt.payment.canceled"
	case "failed":
		return "epusdt.payment.failed"
	default:
		normalized := strings.ToLower(strings.TrimSpace(status))
		if normalized == "" {
			return ""
		}
		return "epusdt." + normalized
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func guestTokenFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.Header.Get(guestTokenHeaderName))
}

func turnstileTokenFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.Header.Get(turnstileTokenHeaderName))
}

func stringFromObject(object map[string]any, key string) string {
	if object == nil {
		return ""
	}
	if strings.Contains(key, ".") {
		current := any(object)
		for _, part := range strings.Split(key, ".") {
			mapped, ok := current.(map[string]any)
			if !ok {
				return ""
			}
			current = mapped[part]
		}
		return stringFromAny(current)
	}
	return stringFromAny(object[key])
}

func stringFromAny(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	case json.Number:
		return typed.String()
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func randomURLToken(bytesN int) (string, error) {
	buf := make([]byte, bytesN)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (s *Server) signGoogleOAuthState(state googleOAuthState) (string, error) {
	return s.signOAuthState(state, s.currentConfig().GoogleOAuth.ClientSecret)
}

func (s *Server) signOAuthState(state googleOAuthState, secret string) (string, error) {
	payload, err := json.Marshal(state)
	if err != nil {
		return "", fmt.Errorf("marshal oauth state: %w", err)
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(encodedPayload))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return encodedPayload + "." + signature, nil
}

func (s *Server) googleOAuthStateFromRequest(r *http.Request) (googleOAuthState, error) {
	return s.oauthStateFromRequest(r, googleOAuthStateCookieName, s.currentConfig().GoogleOAuth.ClientSecret)
}

func (s *Server) oauthStateFromRequest(r *http.Request, cookieName string, secret string) (googleOAuthState, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil || cookie.Value == "" {
		return googleOAuthState{}, fmt.Errorf("missing oauth state cookie")
	}
	payload, signature, ok := strings.Cut(cookie.Value, ".")
	if !ok || payload == "" || signature == "" {
		return googleOAuthState{}, fmt.Errorf("invalid oauth state cookie")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(payload))
	want := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(signature), []byte(want)) != 1 {
		return googleOAuthState{}, fmt.Errorf("invalid oauth state signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return googleOAuthState{}, fmt.Errorf("decode oauth state: %w", err)
	}
	var state googleOAuthState
	if err := json.Unmarshal(raw, &state); err != nil {
		return googleOAuthState{}, fmt.Errorf("unmarshal oauth state: %w", err)
	}
	if state.State == "" || state.Nonce == "" || state.ReturnTo == "" {
		return googleOAuthState{}, fmt.Errorf("incomplete oauth state")
	}
	if time.Since(time.Unix(state.IssuedAt, 0)) > 10*time.Minute {
		return googleOAuthState{}, fmt.Errorf("expired oauth state")
	}
	return state, nil
}

func sanitizeOAuthReturnTo(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "/"
	}
	if strings.HasPrefix(value, "//") {
		return "/"
	}
	if parsed, err := url.Parse(value); err != nil || parsed.IsAbs() || !strings.HasPrefix(parsed.Path, "/") {
		return "/"
	}
	return value
}

func oauthLanguageFromRequest(r *http.Request) string {
	for _, key := range []string{"language", "locale", "lang", "hl"} {
		if value := strings.TrimSpace(r.URL.Query().Get(key)); value != "" {
			return app.NormalizeUserLanguage(value)
		}
	}
	return app.NormalizeUserLanguage(r.Header.Get("Accept-Language"))
}

func (s *Server) setGoogleOAuthStateCookie(w http.ResponseWriter, r *http.Request, value string, ttl time.Duration) {
	s.setOAuthStateCookie(w, r, googleOAuthStateCookieName, "/api/v1/auth/google", value, ttl)
}

func (s *Server) setOAuthStateCookie(w http.ResponseWriter, r *http.Request, name string, path string, value string, ttl time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Expires:  time.Now().UTC().Add(ttl),
		HttpOnly: true,
		Secure:   s.secureSessionCookie(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) newCSRFToken() (string, string, error) {
	token, err := randomURLToken(32)
	if err != nil {
		return "", "", err
	}
	return token, s.signCSRFToken(token), nil
}

func (s *Server) signCSRFToken(token string) string {
	mac := hmac.New(sha256.New, []byte(s.currentConfig().CSRFSecret))
	_, _ = mac.Write([]byte(token))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return token + "." + signature
}

func (s *Server) validCSRF(r *http.Request) bool {
	headerToken := strings.TrimSpace(r.Header.Get(csrfHeaderName))
	if headerToken == "" {
		return false
	}
	cookie, err := r.Cookie(csrfCookieName)
	if err != nil || cookie.Value == "" {
		return false
	}
	token, signature, ok := strings.Cut(cookie.Value, ".")
	if !ok || token == "" || signature == "" {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(headerToken), []byte(token)) != 1 {
		return false
	}
	want := s.signCSRFToken(token)
	return subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(want)) == 1
}

func (s *Server) setCSRFCookie(w http.ResponseWriter, r *http.Request, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    value,
		Path:     "/",
		Expires:  time.Now().UTC().Add(12 * time.Hour),
		HttpOnly: true,
		Secure:   s.secureSessionCookie(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) setShareAccessCookie(w http.ResponseWriter, r *http.Request, token string, viewerID string) {
	s.setShareAccessCookieUntil(w, r, token, viewerID, time.Now().UTC().Add(shareAccessCookieTTL))
}

// setShareAccessCookieUntil hands the page grant to a caller that already
// earned it, with an explicit expiry. The grant proves only that this browser
// may read the share's state and, for a legacy share, its attachments; it never
// authorizes a transfer-backed download, which still needs a live claim.
func (s *Server) setShareAccessCookieUntil(w http.ResponseWriter, r *http.Request, token string, viewerID string, expiresAt time.Time) {
	if token == "" || !expiresAt.After(time.Now().UTC()) {
		return
	}
	payload, err := json.Marshal(shareAccessGrant{ViewerID: viewerID, ExpiresAt: expiresAt.Unix()})
	if err != nil {
		return
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	http.SetCookie(w, &http.Cookie{
		Name:     shareAccessCookieName,
		Value:    encoded + "." + s.signShareAccessGrant(token, encoded),
		Path:     shareAccessCookiePath(token),
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   s.secureSessionCookie(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) validShareAccessCookie(r *http.Request, token string, viewerID string) bool {
	cookie, err := r.Cookie(shareAccessCookieName)
	if err != nil || cookie.Value == "" {
		return false
	}
	payload, signature, ok := strings.Cut(cookie.Value, ".")
	if !ok || payload == "" || signature == "" {
		return false
	}
	want := s.signShareAccessGrant(token, payload)
	if subtle.ConstantTimeCompare([]byte(signature), []byte(want)) != 1 {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return false
	}
	var grant shareAccessGrant
	if err := json.Unmarshal(raw, &grant); err != nil {
		return false
	}
	if grant.ExpiresAt <= time.Now().UTC().Unix() {
		return false
	}
	return grant.ViewerID == "" || grant.ViewerID == viewerID
}

func (s *Server) signShareAccessGrant(token string, payload string) string {
	mac := hmac.New(sha256.New, []byte(s.currentConfig().CSRFSecret))
	_, _ = mac.Write([]byte("share-access\n"))
	_, _ = mac.Write([]byte(token))
	_, _ = mac.Write([]byte("\n"))
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// shareAccessCookiePath scopes the page grant to the share it belongs to. The
// grant covers the share's whole subtree rather than only the download path, so
// the status stream of the same page is authorized by the grant the page
// already earned and no second credential has to be introduced.
func shareAccessCookiePath(token string) string {
	return "/api/v1/shares/" + url.PathEscape(token)
}

// grantSenderShareAccess hands a sender the same page grant a recipient earns
// by opening the link, so the success page watches its own send over the
// credential-scoped status stream instead of needing a second protocol. The
// grant is bounded by the send's own lifetime and by senderShareGrantTTL, and
// it grants nothing a recipient of the same link could not already read.
func (s *Server) grantSenderShareAccess(w http.ResponseWriter, r *http.Request, share app.ShareView, viewerID string) {
	grantViewerID := ""
	if share.LoginRequired {
		grantViewerID = viewerID
	}
	now := time.Now().UTC()
	expiresAt := now.Add(senderShareGrantTTL)
	// The grant outlives the send by a bounded grace period, so the sender can
	// still watch the terminal state of a send whose lifetime just ran out.
	if grace := share.ExpiresAt.Add(senderShareGrantGrace); grace.Before(expiresAt) {
		expiresAt = grace
	}
	if expiresAt.Before(now) {
		expiresAt = now
	}
	s.setShareAccessCookieUntil(w, r, share.Token, grantViewerID, expiresAt)
}

func (s *Server) clearGoogleOAuthStateCookie(w http.ResponseWriter, r *http.Request) {
	s.clearOAuthStateCookie(w, r, googleOAuthStateCookieName, "/api/v1/auth/google")
}

func (s *Server) clearOAuthStateCookie(w http.ResponseWriter, r *http.Request, name string, path string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     path,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.secureSessionCookie(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) redirectGoogleOAuthError(w http.ResponseWriter, r *http.Request, code string) {
	s.clearGoogleOAuthStateCookie(w, r)
	http.Redirect(w, r, "/?authError="+url.QueryEscape(code), http.StatusSeeOther)
}

func (s *Server) redirectGitHubOAuthError(w http.ResponseWriter, r *http.Request, code string) {
	s.clearOAuthStateCookie(w, r, githubOAuthStateCookieName, "/api/v1/auth/github")
	http.Redirect(w, r, "/?authError="+url.QueryEscape(code), http.StatusSeeOther)
}

func exchangeGoogleOAuthCode(ctx context.Context, cfg config.OAuthConfig, code string) (string, error) {
	body := url.Values{}
	body.Set("client_id", cfg.ClientID)
	body.Set("client_secret", cfg.ClientSecret)
	body.Set("code", code)
	body.Set("grant_type", "authorization_code")
	body.Set("redirect_uri", cfg.RedirectURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, googleOAuthTokenURL, strings.NewReader(body.Encode()))
	if err != nil {
		return "", fmt.Errorf("create google token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	res, err := googleOAuthHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("exchange google code: %w", err)
	}
	defer res.Body.Close()

	var token googleTokenResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&token); err != nil {
		return "", fmt.Errorf("decode google token response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 || token.Error != "" || token.IDToken == "" {
		return "", fmt.Errorf("google token exchange failed")
	}
	return token.IDToken, nil
}

func exchangeGitHubOAuthCode(ctx context.Context, cfg config.OAuthConfig, code string) (string, error) {
	body := url.Values{}
	body.Set("client_id", cfg.ClientID)
	body.Set("client_secret", cfg.ClientSecret)
	body.Set("code", code)
	body.Set("redirect_uri", cfg.RedirectURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, githubOAuthTokenURL, strings.NewReader(body.Encode()))
	if err != nil {
		return "", fmt.Errorf("create github token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	res, err := githubOAuthHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("exchange github code: %w", err)
	}
	defer res.Body.Close()

	var token githubTokenResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&token); err != nil {
		return "", fmt.Errorf("decode github token response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 || token.Error != "" || token.AccessToken == "" {
		return "", fmt.Errorf("github token exchange failed")
	}
	return token.AccessToken, nil
}

func fetchGitHubIdentity(ctx context.Context, accessToken string) (googleIdentity, error) {
	var user githubUserResponse
	if err := githubJSON(ctx, githubOAuthUserURL, accessToken, &user); err != nil {
		return googleIdentity{}, err
	}
	if user.ID <= 0 {
		return googleIdentity{}, fmt.Errorf("github user response is missing id")
	}
	email := strings.TrimSpace(user.Email)
	if email == "" {
		var emails []githubEmailResponse
		if err := githubJSON(ctx, githubOAuthEmailsURL, accessToken, &emails); err != nil {
			return googleIdentity{}, err
		}
		email = githubPrimaryEmail(emails)
	}
	if email == "" {
		return googleIdentity{}, fmt.Errorf("github account has no verified email")
	}
	return googleIdentity{
		Subject: strconv.FormatInt(user.ID, 10),
		Email:   email,
		Name:    firstNonEmpty(user.Name, user.Login, email),
	}, nil
}

func githubJSON(ctx context.Context, targetURL string, accessToken string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return fmt.Errorf("create github request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", "PasteBox")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	res, err := githubOAuthHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("fetch github profile: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("github profile request failed")
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out); err != nil {
		return fmt.Errorf("decode github profile response: %w", err)
	}
	return nil
}

func githubPrimaryEmail(emails []githubEmailResponse) string {
	for _, candidate := range emails {
		if candidate.Primary && candidate.Verified && strings.TrimSpace(candidate.Email) != "" {
			return strings.TrimSpace(candidate.Email)
		}
	}
	for _, candidate := range emails {
		if candidate.Verified && strings.TrimSpace(candidate.Email) != "" {
			return strings.TrimSpace(candidate.Email)
		}
	}
	return ""
}

func verifyGoogleIDToken(ctx context.Context, clientID string, nonce string, idToken string) (googleIdentity, error) {
	header, claims, signingInput, signature, err := parseGoogleIDToken(idToken)
	if err != nil {
		return googleIdentity{}, err
	}
	if header.Algorithm != "RS256" || header.KeyID == "" {
		return googleIdentity{}, fmt.Errorf("google id token uses unsupported signing header")
	}
	key, err := fetchGoogleJWKSKey(ctx, header.KeyID)
	if err != nil {
		return googleIdentity{}, err
	}
	digest := sha256.Sum256([]byte(signingInput))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature); err != nil {
		return googleIdentity{}, fmt.Errorf("google id token signature mismatch")
	}
	now := time.Now().UTC().Unix()
	if claims.ExpiresAt <= now || (claims.NotBefore != 0 && claims.NotBefore > now) {
		return googleIdentity{}, fmt.Errorf("google id token is outside its valid time window")
	}
	if claims.Issuer != "accounts.google.com" && claims.Issuer != "https://accounts.google.com" {
		return googleIdentity{}, fmt.Errorf("google id token issuer mismatch")
	}
	if claims.Audience != clientID || claims.Subject == "" || claims.Email == "" {
		return googleIdentity{}, fmt.Errorf("google id token claims mismatch")
	}
	if claims.Nonce != nonce {
		return googleIdentity{}, fmt.Errorf("google nonce mismatch")
	}
	if !googleEmailVerified(claims.EmailVerified) {
		return googleIdentity{}, fmt.Errorf("google email is not verified")
	}
	return googleIdentity{Subject: claims.Subject, Email: claims.Email, Name: claims.Name}, nil
}

func parseGoogleIDToken(token string) (googleIDTokenHeader, googleIDTokenClaims, string, []byte, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return googleIDTokenHeader{}, googleIDTokenClaims{}, "", nil, fmt.Errorf("invalid google id token")
	}
	headerRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return googleIDTokenHeader{}, googleIDTokenClaims{}, "", nil, fmt.Errorf("decode google id token header: %w", err)
	}
	var header googleIDTokenHeader
	if err := json.Unmarshal(headerRaw, &header); err != nil {
		return googleIDTokenHeader{}, googleIDTokenClaims{}, "", nil, fmt.Errorf("unmarshal google id token header: %w", err)
	}
	claimsRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return googleIDTokenHeader{}, googleIDTokenClaims{}, "", nil, fmt.Errorf("decode google id token claims: %w", err)
	}
	var claims googleIDTokenClaims
	if err := json.Unmarshal(claimsRaw, &claims); err != nil {
		return googleIDTokenHeader{}, googleIDTokenClaims{}, "", nil, fmt.Errorf("unmarshal google id token claims: %w", err)
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return googleIDTokenHeader{}, googleIDTokenClaims{}, "", nil, fmt.Errorf("decode google id token signature: %w", err)
	}
	return header, claims, parts[0] + "." + parts[1], signature, nil
}

func fetchGoogleJWKSKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleOAuthJWKSURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create google jwks request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	res, err := googleOAuthHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch google jwks: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("google jwks fetch failed")
	}
	var jwks googleJWKS
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&jwks); err != nil {
		return nil, fmt.Errorf("decode google jwks: %w", err)
	}
	for _, key := range jwks.Keys {
		if key.KeyID != kid {
			continue
		}
		publicKey, err := googleJWKPublicKey(key)
		if err != nil {
			return nil, err
		}
		return publicKey, nil
	}
	return nil, fmt.Errorf("google jwks key not found")
}

func googleJWKPublicKey(key googleJWK) (*rsa.PublicKey, error) {
	if key.KeyType != "RSA" || (key.Use != "" && key.Use != "sig") || (key.Algorithm != "" && key.Algorithm != "RS256") {
		return nil, fmt.Errorf("google jwks key is not an RSA signing key")
	}
	modulus, err := base64.RawURLEncoding.DecodeString(key.Modulus)
	if err != nil {
		return nil, fmt.Errorf("decode google jwks modulus: %w", err)
	}
	exponentBytes, err := base64.RawURLEncoding.DecodeString(key.Exponent)
	if err != nil {
		return nil, fmt.Errorf("decode google jwks exponent: %w", err)
	}
	exponent := new(big.Int).SetBytes(exponentBytes).Int64()
	if exponent <= 1 || exponent > int64(^uint(0)>>1) {
		return nil, fmt.Errorf("google jwks exponent is invalid")
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(modulus), E: int(exponent)}, nil
}

func googleEmailVerified(value any) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return typed == "true"
	default:
		return false
	}
}

func (s *Server) setSessionCookie(w http.ResponseWriter, r *http.Request, value string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   s.secureSessionCookie(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.secureSessionCookie(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) secureSessionCookie(r *http.Request) bool {
	return s.currentConfig().AppEnv != "development"
}

func (s *Server) handleErr(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	var rangeErr *app.RangeNotSatisfiableError
	if errors.As(err, &rangeErr) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", rangeErr.TotalSize))
	}
	var appErr *app.Error
	if errors.As(err, &appErr) && appErr.RetryAfterSeconds > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(appErr.RetryAfterSeconds))
	}
	status, payload := app.ErrorResponse(err)
	writeJSON(w, status, payload)
	return true
}

func (s *Server) writeDownloadStream(w http.ResponseWriter, download app.AttachmentDownload) {
	if download.Body != nil {
		defer download.Body.Close()
	}
	attachment := download.Attachment
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if download.ETag != "" {
		w.Header().Set("ETag", download.ETag)
	} else if attachment.SHA256 != "" {
		w.Header().Set("ETag", `"`+attachment.SHA256+`"`)
	}
	if download.RedirectURL != "" {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Location", download.RedirectURL)
		w.WriteHeader(http.StatusTemporaryRedirect)
		return
	}
	contentType := attachment.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", formatAttachmentDisposition(attachment.FileName))
	if download.Size >= 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(download.Size, 10))
	}
	if download.Partial {
		if download.ContentRange != "" {
			w.Header().Set("Content-Range", download.ContentRange)
		}
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	if download.Body != nil {
		_, _ = io.Copy(w, download.Body)
	}
}

func formatAttachmentDisposition(fileName string) string {
	return app.FormatAttachmentDisposition(fileName)
}

// guestUploadMultipart runs the guest credential handshake shared by guest
// attachment and guest transfer-item uploads. Credentials may arrive as headers
// or as multipart fields written before the file part, so resolve runs before
// any file bytes are read and the caller keeps the resolved preflight.
func guestUploadMultipart(r *http.Request, resolve func(token string, turnstileToken string) (int64, error)) (*app.PreparedAttachmentUpload, error) {
	headerToken := guestTokenFromRequest(r)
	headerTurnstileToken := turnstileTokenFromRequest(r)
	preflightReady := false
	var maxBytes int64
	if headerToken != "" {
		limit, err := resolve(headerToken, headerTurnstileToken)
		if err == nil {
			maxBytes, preflightReady = limit, true
		} else if appErr, ok := err.(*app.Error); !ok || appErr.Code != "turnstile_required" || headerTurnstileToken != "" {
			return nil, err
		}
	}
	upload, _, err := readAttachmentMultipartWithPreflight(r, func(fields map[string]string) (int64, error) {
		if preflightReady {
			return maxBytes, nil
		}
		token := firstNonEmpty(headerToken, fields["guestToken"])
		if token == "" {
			return 0, app.E(http.StatusBadRequest, "guest_upload_credentials_before_file", "guest token must be sent in X-PasteBox-Guest-Token or a multipart field before the file")
		}
		turnstileToken := firstNonEmpty(headerTurnstileToken, fields["turnstileToken"])
		limit, resolveErr := resolve(token, turnstileToken)
		if appErr, ok := resolveErr.(*app.Error); ok && appErr.Code == "turnstile_required" && turnstileToken == "" {
			return 0, app.E(http.StatusBadRequest, "guest_upload_credentials_before_file", "Turnstile token must be sent in X-PasteBox-Turnstile-Token or a multipart field before the file")
		}
		if resolveErr != nil {
			return 0, resolveErr
		}
		preflightReady = true
		maxBytes = limit
		return maxBytes, nil
	})
	if err != nil {
		return nil, err
	}
	return upload, nil
}

func readAttachmentMultipart(r *http.Request, maxBytes int64) (*app.PreparedAttachmentUpload, map[string]string, error) {
	return readAttachmentMultipartWithPreflight(r, func(map[string]string) (int64, error) {
		return maxBytes, nil
	})
}

// explainUploadLimit rewrites the streaming reader's generic size error into
// the limit that actually produced the byte budget, so a multi-file send that
// runs out of total size is not reported as a single oversized file.
func explainUploadLimit(limitExceeded *app.Error, err error) error {
	appErr, ok := err.(*app.Error)
	if !ok || appErr.Code != "file_too_large" || limitExceeded == nil || limitExceeded.Code == "file_too_large" {
		return err
	}
	return limitExceeded
}

func readAttachmentMultipartWithPreflight(r *http.Request, preflight func(map[string]string) (int64, error)) (*app.PreparedAttachmentUpload, map[string]string, error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, nil, app.E(http.StatusBadRequest, "invalid_multipart", "invalid multipart form")
	}
	fields := map[string]string{}
	var upload *app.PreparedAttachmentUpload
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			if upload != nil {
				_ = upload.Close()
			}
			return nil, nil, app.E(http.StatusBadRequest, "invalid_multipart", "invalid multipart form")
		}
		if part.FormName() == "file" && upload == nil {
			maxBytes, preflightErr := preflight(fields)
			if preflightErr != nil {
				_ = part.Close()
				return nil, nil, preflightErr
			}
			upload, err = app.PrepareAttachmentUploadWithLimit(part.FileName(), part.Header.Get("Content-Type"), part, maxBytes)
			_ = part.Close()
			if err != nil {
				return nil, nil, err
			}
			continue
		}
		if part.FormName() != "" && part.FileName() == "" {
			value, err := readMultipartField(part)
			_ = part.Close()
			if err != nil {
				if upload != nil {
					_ = upload.Close()
				}
				return nil, nil, err
			}
			fields[part.FormName()] = value
			continue
		}
		_ = part.Close()
	}
	if upload == nil {
		return nil, nil, app.E(http.StatusBadRequest, "missing_file", "file is required")
	}
	return upload, fields, nil
}

func readMultipartField(part *multipart.Part) (string, error) {
	const maxMultipartFieldBytes = 64 * 1024
	data, err := io.ReadAll(io.LimitReader(part, maxMultipartFieldBytes+1))
	if err != nil {
		return "", app.E(http.StatusBadRequest, "invalid_multipart", "invalid multipart form")
	}
	if len(data) > maxMultipartFieldBytes {
		return "", app.E(http.StatusBadRequest, "invalid_multipart", "invalid multipart form")
	}
	return string(data), nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		// Serialization happens before headers are written. Keep the writer
		// untouched when payload encoding fails.
		return
	}
	body = append(body, '\n')
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func sanitizeHeaderValue(value string) string {
	value = strings.ReplaceAll(value, `"`, "")
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	return value
}
