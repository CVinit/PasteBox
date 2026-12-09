package httpserver

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"pastebox/internal/app"
	"pastebox/internal/config"
)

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

func (s *Server) csrf(w http.ResponseWriter, r *http.Request) {
	token, signed, err := s.newCSRFToken()
	if err != nil {
		s.handleErr(w, err)
		return
	}
	s.setCSRFCookie(w, r, signed)
	writeJSON(w, http.StatusOK, map[string]string{"csrfToken": token})
}

func (s *Server) secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg := s.currentConfig()
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		header.Set("Content-Security-Policy", buildContentSecurityPolicy(cfg))
		if cfg.AppEnv == "production" && strings.HasPrefix(strings.ToLower(strings.TrimSpace(cfg.PublicURL)), "https://") {
			header.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func buildContentSecurityPolicy(cfg config.Config) string {
	scriptSrc := "'self' https://challenges.cloudflare.com"
	imgSrc := "'self' data:"
	connectSrc := "'self'"

	if strings.TrimSpace(cfg.SEO.GA4MeasurementID) != "" {
		scriptSrc += " https://www.googletagmanager.com"
		imgSrc += " https://www.google-analytics.com https://www.googletagmanager.com"
		connectSrc += " https://www.google-analytics.com https://analytics.google.com https://region1.google-analytics.com"
	}
	if strings.TrimSpace(cfg.SEO.CloudflareBeaconToken) != "" {
		scriptSrc += " https://static.cloudflareinsights.com"
		connectSrc += " https://cloudflareinsights.com"
	}

	return fmt.Sprintf(
		"default-src 'self'; script-src %s; frame-src https://challenges.cloudflare.com; style-src 'self' 'unsafe-inline'; img-src %s; font-src 'self' data:; connect-src %s; base-uri 'self'; object-src 'none'; frame-ancestors 'none'; form-action 'self'",
		scriptSrc,
		imgSrc,
		connectSrc,
	)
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
			header.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-CSRF-Token, "+guestTokenHeaderName+", "+turnstileTokenHeaderName)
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
	case r.Method == http.MethodGet && (strings.HasSuffix(path, "/download") || strings.HasSuffix(path, "/archive.zip")):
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
	apiScope string
	isBearer bool
	err      error
}

func bearerTokenFromRequest(r *http.Request) (string, bool) {
	if r == nil {
		return "", false
	}
	raw := strings.TrimSpace(r.Header.Get("Authorization"))
	if raw == "" {
		return "", false
	}
	if len(raw) < 7 || !strings.EqualFold(raw[:7], "Bearer ") {
		return "", true
	}
	return strings.TrimSpace(raw[7:]), true
}

func apiTokenAllowsRequest(scope string, method string, path string) bool {
	if strings.HasPrefix(path, "/api/v1/admin/") ||
		strings.HasPrefix(path, "/api/v1/auth/") ||
		strings.HasPrefix(path, "/api/v1/me/tokens") ||
		strings.HasPrefix(path, "/api/v1/me/delete") ||
		strings.HasPrefix(path, "/api/v1/me/oauth") ||
		path == "/api/v1/me/export" ||
		(method == http.MethodPatch && path == "/api/v1/me") ||
		strings.HasPrefix(path, "/api/v1/billing/") ||
		path == "/api/v1/redemptions/redeem" {
		return false
	}

	switch scope {
	case "full":
		return strings.HasPrefix(path, "/api/v1/")
	case "read":
		return (method == http.MethodGet || method == http.MethodHead) && strings.HasPrefix(path, "/api/v1/")
	case "send":
		if method == http.MethodGet || method == http.MethodHead {
			return path == "/api/v1/me" ||
				path == "/api/v1/quota" ||
				(strings.HasPrefix(path, "/api/v1/transfers/") && len(path) > len("/api/v1/transfers/"))
		}
		if method == http.MethodPost {
			return path == "/api/v1/transfers" ||
				strings.HasPrefix(path, "/api/v1/transfers/") ||
				path == "/api/v1/pastes" ||
				(strings.HasPrefix(path, "/api/v1/pastes/") && (strings.HasSuffix(path, "/attachments") || strings.HasSuffix(path, "/shares"))) ||
				path == "/api/v1/pickups"
		}
		return false
	default:
		return false
	}
}

func (s *Server) withRequestSessionCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), requestSessionContextKey{}, &requestSessionState{})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) sessionUser(r *http.Request) (app.UserView, bool, error) {
	if rawBearer, hasAuth := bearerTokenFromRequest(r); hasAuth {
		if rawBearer == "" {
			return app.UserView{}, true, app.E(http.StatusUnauthorized, "invalid_api_token", "Authorization header must use Bearer <token>")
		}
		cacheKey := "bearer:" + rawBearer
		var (
			user     app.UserView
			apiScope string
			authErr  error
		)
		if state, ok := r.Context().Value(requestSessionContextKey{}).(*requestSessionState); ok && state != nil {
			state.mu.Lock()
			if state.resolved && state.isBearer && state.token == cacheKey {
				user, apiScope, authErr = state.user, state.apiScope, state.err
				state.mu.Unlock()
			} else {
				state.mu.Unlock()
				u, tokenView, lookupErr := s.app.UserForAPITokenWithContext(r.Context(), rawBearer)
				state.mu.Lock()
				state.resolved = true
				state.isBearer = true
				state.token = cacheKey
				state.user = u
				state.apiScope = tokenView.Scope
				state.err = lookupErr
				state.mu.Unlock()
				user, apiScope, authErr = u, tokenView.Scope, lookupErr
			}
		} else {
			u, tokenView, lookupErr := s.app.UserForAPITokenWithContext(r.Context(), rawBearer)
			user, apiScope, authErr = u, tokenView.Scope, lookupErr
		}
		if authErr != nil {
			return app.UserView{}, true, authErr
		}
		if !apiTokenAllowsRequest(apiScope, r.Method, r.URL.Path) {
			return app.UserView{}, true, app.E(http.StatusForbidden, "api_token_scope_denied", "API token scope does not permit this operation")
		}
		return user, true, nil
	}

	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return app.UserView{}, false, nil
	}
	if state, ok := r.Context().Value(requestSessionContextKey{}).(*requestSessionState); ok && state != nil {
		state.mu.Lock()
		if state.resolved && !state.isBearer && state.token == cookie.Value {
			user, cachedErr := state.user, state.err
			state.mu.Unlock()
			return user, true, cachedErr
		}
		state.mu.Unlock()

		user, lookupErr := s.app.UserForSessionWithContext(r.Context(), cookie.Value)
		state.mu.Lock()
		state.resolved = true
		state.isBearer = false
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
	if _, hasAuth := bearerTokenFromRequest(r); hasAuth {
		return false
	}
	return !strings.HasPrefix(r.URL.Path, "/api/v1/billing/webhooks/")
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

func randomURLToken(bytesN int) (string, error) {
	buf := make([]byte, bytesN)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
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
