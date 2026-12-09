package httpserver

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"pastebox/internal/app"
	"pastebox/internal/config"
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
	seoTrafficMu         sync.Mutex
	seoTrafficFlushMu    sync.Mutex
	seoTrafficPending    []app.SEOTrafficEvent
	seoTrafficWake       chan struct{}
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
	s.flushSEOTraffic(context.Background())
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
		seoTrafficWake:     make(chan struct{}, 1),
	}
	service.AddStatusNotifier(server.NotifyStatusScopes)
	server.startSEOTrafficWorker()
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
		r.Get("/me/tokens", s.listAPITokens)
		r.Post("/me/tokens", s.createAPIToken)
		r.Delete("/me/tokens/{tokenID}", s.revokeAPIToken)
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
			r.Get("/{pasteID}/attachments/archive.zip", s.downloadPasteArchive)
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
			r.Get("/{token}/attachments/archive.zip", s.downloadSharedArchive)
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
			r.Get("/seo-traffic", s.adminSEOTraffic)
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

func (s *Server) staticFallback(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
		return
	}

	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		switch r.URL.Path {
		case "/robots.txt":
			s.serveRobotsTxt(w, r)
			return
		case "/sitemap.xml":
			s.serveSitemapXML(w, r)
			return
		case "/llms.txt":
			s.serveLLMsTxt(w, r)
			return
		case "/og-image.png":
			s.serveOGImagePNG(w, r)
			return
		case "/seo-analytics.js":
			s.serveAnalyticsBootstrapJS(w, r)
			return
		}
		if key := strings.TrimSpace(s.currentConfig().SEO.IndexNowKey); key != "" && r.URL.Path == "/"+key+".txt" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Cache-Control", "public, max-age=3600")
			w.WriteHeader(http.StatusOK)
			if r.Method != http.MethodHead {
				_, _ = w.Write([]byte(key))
			}
			return
		}
	}

	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "static_unavailable"})
		return
	}

	filePath := strings.TrimPrefix(r.URL.Path, "/")
	if filePath != "" && filePath != "index.html" {
		if info, err := fs.Stat(sub, filePath); err == nil && !info.IsDir() {
			if strings.HasPrefix(filePath, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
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
	}

	classified := classifyFrontendPath(r.URL.Path)
	if classified.Kind == routeRedirect301 && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		target := classified.RedirectTarget
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently)
		return
	}

	rawIndex, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "static_unavailable"})
		return
	}

	statusCode := http.StatusOK
	switch classified.Kind {
	case routeIndexable:
		s.maybeRecordIndexablePageview(r, classified.CanonicalPath)
	case routePrivateSPA:
		w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
	default:
		statusCode = http.StatusNotFound
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	}

	rendered := s.renderFrontendHTML(rawIndex, classified)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	if r.Method != http.MethodHead {
		_, _ = w.Write(rendered)
	}
}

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
