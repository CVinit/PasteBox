package httpserver

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pastebox/internal/app"
	"pastebox/internal/config"
)

func TestSEOPreRenderAllLocalesAndRoutes(t *testing.T) {
	cfg := config.FromEnv()
	cfg.PublicURL = "https://www.pastebox.org"
	handler := New(cfg, slog.New(slog.NewTextHandler(testWriter{t: t}, nil)))

	seenTitles := map[string]string{}
	count := 0

	for _, route := range seoRoutes {
		for _, loc := range seoLocales {
			path := localizedRoutePath(loc, route.BasePath)
			count++
			req := httptest.NewRequest(http.MethodGet, path, nil)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)

			if res.Code != http.StatusOK {
				t.Fatalf("GET %s: expected 200, got %d", path, res.Code)
			}
			if got := res.Header().Get("X-Robots-Tag"); got != "" {
				t.Fatalf("GET %s: indexable route must not carry X-Robots-Tag, got %q", path, got)
			}
			body := res.Body.String()
			wantLang := `<html lang="` + loc.Code + `">`
			if !strings.Contains(body, wantLang) {
				t.Fatalf("GET %s: expected %s in HTML", path, wantLang)
			}
			wantCanonical := `<link rel="canonical" href="https://www.pastebox.org` + path + `" />`
			if !strings.Contains(body, wantCanonical) {
				t.Fatalf("GET %s: expected canonical tag %s", path, wantCanonical)
			}
			for _, alt := range seoLocales {
				altHref := "https://www.pastebox.org" + localizedRoutePath(alt, route.BasePath)
				wantAlt := `<link rel="alternate" hreflang="` + alt.Hreflang + `" href="` + altHref + `" />`
				if !strings.Contains(body, wantAlt) {
					t.Fatalf("GET %s: missing hreflang tag %s", path, wantAlt)
				}
			}
			wantDefault := `<link rel="alternate" hreflang="x-default" href="https://www.pastebox.org` + route.BasePath + `" />`
			if !strings.Contains(body, wantDefault) {
				t.Fatalf("GET %s: missing x-default hreflang %s", path, wantDefault)
			}
			if !strings.Contains(body, `<meta property="og:image" content="https://www.pastebox.org/og-image.png" />`) {
				t.Fatalf("GET %s: missing og:image PNG tag", path)
			}

			pageCopy := route.Copy[loc.Code]
			if prev, exists := seenTitles[pageCopy.Title]; exists {
				t.Fatalf("duplicate title %q between %s and %s", pageCopy.Title, prev, path)
			}
			seenTitles[pageCopy.Title] = path

			if !strings.Contains(body, "<h1>") {
				t.Fatalf("GET %s: expected pre-rendered semantic <h1> in #root", path)
			}

			ldStart := strings.Index(body, `<script type="application/ld+json">`)
			if ldStart < 0 {
				t.Fatalf("GET %s: expected JSON-LD script block", path)
			}
			ldRest := body[ldStart+len(`<script type="application/ld+json">`):]
			ldEnd := strings.Index(ldRest, `</script>`)
			if ldEnd < 0 {
				t.Fatalf("GET %s: unclosed JSON-LD script block", path)
			}
			var ldPayload map[string]any
			if err := json.Unmarshal([]byte(ldRest[:ldEnd]), &ldPayload); err != nil {
				t.Fatalf("GET %s: invalid JSON-LD: %v", path, err)
			}
		}
	}

	if count != 76 {
		t.Fatalf("expected 76 localized indexable routes, checked %d", count)
	}
}

func TestSEORedirectsHard404AndPrivateNoIndex(t *testing.T) {
	cfg := config.FromEnv()
	cfg.PublicURL = "https://www.pastebox.org"
	handler := New(cfg, slog.New(slog.NewTextHandler(testWriter{t: t}, nil)))

	for src, wantTarget := range map[string]string{
		"/zh-cn/":                        "/zh-cn",
		"/clipboard/":                    "/clipboard",
		"/zh-tw/burn-after-reading/":     "/zh-tw/burn-after-reading",
		"/ZH-CN/clipboard":               "/zh-cn/clipboard",
		"/legal/privacy/?utm_source=gsc": "/legal/privacy?utm_source=gsc",
	} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, src, nil))
		if res.Code != http.StatusMovedPermanently {
			t.Fatalf("GET %s: expected 301 redirect, got %d", src, res.Code)
		}
		if loc := res.Header().Get("Location"); loc != wantTarget {
			t.Fatalf("GET %s: expected Location %q, got %q", src, wantTarget, loc)
		}
	}

	for _, unknown := range []string{"/nonexistent-page", "/zh-cn/unknown-tool", "/s/", "/s/tok/extra", "/app/unknown-tab"} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, unknown, nil))
		if res.Code != http.StatusNotFound {
			t.Fatalf("GET %s: expected real HTTP 404 (not Soft-404), got %d", unknown, res.Code)
		}
		if got := res.Header().Get("X-Robots-Tag"); !strings.Contains(got, "noindex") {
			t.Fatalf("GET %s: expected X-Robots-Tag noindex on 404, got %q", unknown, got)
		}
		if !strings.Contains(res.Body.String(), "404") {
			t.Fatalf("GET %s: expected 404 HTML copy", unknown)
		}
	}

	for _, priv := range []string{"/s/shr_secret123", "/app", "/app/inbox", "/app/admin", "/login", "/register", "/zh-cn/login", "/email-verification", "/password-reset"} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, priv, nil))
		if res.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200 SPA shell, got %d", priv, res.Code)
		}
		if got := res.Header().Get("X-Robots-Tag"); got != "noindex, nofollow, noarchive" {
			t.Fatalf("GET %s: expected X-Robots-Tag noindex, nofollow, noarchive, got %q", priv, got)
		}
		if strings.Contains(res.Body.String(), `rel="canonical"`) {
			t.Fatalf("GET %s: private/auth route must not emit canonical tag", priv)
		}
	}
}

func TestSEODiscoveryEndpointsAndOGImagePNG(t *testing.T) {
	cfg := config.FromEnv()
	cfg.PublicURL = "https://www.pastebox.org"
	handler := New(cfg, slog.New(slog.NewTextHandler(testWriter{t: t}, nil)))

	// /robots.txt
	robotsRes := httptest.NewRecorder()
	handler.ServeHTTP(robotsRes, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	assertStatus(t, robotsRes, http.StatusOK)
	robotsBody := robotsRes.Body.String()
	for _, want := range []string{
		"Allow: /zh-cn",
		"Allow: /clipboard",
		"Disallow: /s/",
		"Disallow: /app",
		"Disallow: /api/",
		"Sitemap: https://www.pastebox.org/sitemap.xml",
	} {
		if !strings.Contains(robotsBody, want) {
			t.Fatalf("robots.txt missing %q:\n%s", want, robotsBody)
		}
	}

	// /sitemap.xml
	sitemapRes := httptest.NewRecorder()
	handler.ServeHTTP(sitemapRes, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	assertStatus(t, sitemapRes, http.StatusOK)
	var urlset struct {
		XMLName xml.Name `xml:"urlset"`
		URLs    []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(sitemapRes.Body.Bytes(), &urlset); err != nil {
		t.Fatalf("invalid sitemap.xml: %v", err)
	}
	if len(urlset.URLs) != 76 {
		t.Fatalf("expected 76 URLs in sitemap.xml, got %d", len(urlset.URLs))
	}
	if !strings.Contains(sitemapRes.Body.String(), `hreflang="zh-CN"`) || !strings.Contains(sitemapRes.Body.String(), `hreflang="x-default"`) {
		t.Fatalf("expected xhtml:link hreflang alternates in sitemap.xml")
	}

	// /llms.txt
	llmsRes := httptest.NewRecorder()
	handler.ServeHTTP(llmsRes, httptest.NewRequest(http.MethodGet, "/llms.txt", nil))
	assertStatus(t, llmsRes, http.StatusOK)
	for _, want := range []string{"# PasteBox", "https://www.pastebox.org/burn-after-reading", "https://www.pastebox.org/zh-cn", "pastebox send"} {
		if !strings.Contains(llmsRes.Body.String(), want) {
			t.Fatalf("llms.txt missing %q", want)
		}
	}

	// /og-image.png
	ogRes := httptest.NewRecorder()
	handler.ServeHTTP(ogRes, httptest.NewRequest(http.MethodGet, "/og-image.png", nil))
	assertStatus(t, ogRes, http.StatusOK)
	if ct := ogRes.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("expected image/png, got %q", ct)
	}
	img, err := png.Decode(bytes.NewReader(ogRes.Body.Bytes()))
	if err != nil {
		t.Fatalf("decode og-image.png: %v", err)
	}
	if img.Bounds().Dx() != 1200 || img.Bounds().Dy() != 630 {
		t.Fatalf("expected 1200x630 og-image.png, got %dx%d", img.Bounds().Dx(), img.Bounds().Dy())
	}
}

func TestManagedSEOConfigVerificationIndexNowAndScopedCSP(t *testing.T) {
	cfg := config.FromEnv()
	cfg.PublicURL = "https://www.pastebox.org"
	service := app.New(cfg)
	if _, err := service.SeedAdmin("seo-admin@example.com", "AdminPass123!"); err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	handler := NewWithService(cfg, slog.New(slog.NewTextHandler(testWriter{t: t}, nil)), service)
	admin := newHTTPTestClient(t, handler)
	assertStatus(t, admin.json(http.MethodPost, "/api/v1/auth/login", `{"email":"seo-admin@example.com","password":"AdminPass123!"}`), http.StatusOK)

	// Default: analytics bootstrap is 404 and CSP has no third-party analytics domains.
	boot404 := httptest.NewRecorder()
	handler.ServeHTTP(boot404, httptest.NewRequest(http.MethodGet, "/seo-analytics.js", nil))
	assertStatus(t, boot404, http.StatusNotFound)
	if strings.Contains(boot404.Header().Get("Content-Security-Policy"), "googletagmanager") {
		t.Fatalf("default CSP must not include googletagmanager")
	}

	// Reject XSS attempt in SEO config.
	badPayload := `{"fields":["seo"],"config":{"seo":{"googleSiteVerification":"bad\"/><script>alert(1)</script>"}}}`
	assertStatus(t, admin.json(http.MethodPut, "/api/v1/admin/managed-config", badPayload), http.StatusBadRequest)

	// Save valid GSC meta tag (auto-extracts content="..."), Bing token, IndexNow key, GA4 ID, and CF Beacon token.
	goodPayload := `{
		"fields": ["seo"],
		"config": {
			"seo": {
				"googleSiteVerification": "<meta name=\"google-site-verification\" content=\"GSC_Verify_Token-2026\" />",
				"bingSiteVerification": "BING_TOKEN_987654",
				"indexNowKey": "pastebox-indexnow-2026key",
				"ga4MeasurementId": "g-abc123xyz9",
				"cloudflareBeaconToken": "0123456789abcdef0123456789abcdef"
			}
		}
	}`
	updateRes := admin.json(http.MethodPut, "/api/v1/admin/managed-config", goodPayload)
	assertStatus(t, updateRes, http.StatusOK)

	homeRes := httptest.NewRecorder()
	handler.ServeHTTP(homeRes, httptest.NewRequest(http.MethodGet, "/", nil))
	assertStatus(t, homeRes, http.StatusOK)
	homeHTML := homeRes.Body.String()
	for _, want := range []string{
		`<meta name="google-site-verification" content="GSC_Verify_Token-2026" />`,
		`<meta name="msvalidate.01" content="BING_TOKEN_987654" />`,
		`https://www.googletagmanager.com/gtag/js?id=G-ABC123XYZ9`,
		`<script defer src="/seo-analytics.js"></script>`,
		`https://static.cloudflareinsights.com/beacon.min.js`,
	} {
		if !strings.Contains(homeHTML, want) {
			t.Fatalf("expected configured SEO snippet %q in home HTML:\n%s", want, homeHTML)
		}
	}

	csp := homeRes.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "https://www.googletagmanager.com") || !strings.Contains(csp, "https://static.cloudflareinsights.com") {
		t.Fatalf("expected scoped analytics origins in CSP, got %q", csp)
	}
	scriptDirective := strings.Split(strings.Split(csp, "script-src ")[1], ";")[0]
	if strings.Contains(scriptDirective, "unsafe-inline") {
		t.Fatalf("script-src must never enable unsafe-inline, got %q", scriptDirective)
	}

	// Same-origin GA4 bootstrap JS & IndexNow key endpoint.
	bootRes := httptest.NewRecorder()
	handler.ServeHTTP(bootRes, httptest.NewRequest(http.MethodGet, "/seo-analytics.js", nil))
	assertStatus(t, bootRes, http.StatusOK)
	if !strings.Contains(bootRes.Body.String(), `"G-ABC123XYZ9"`) {
		t.Fatalf("expected normalized GA4 ID in bootstrap JS, got %q", bootRes.Body.String())
	}

	indexNowRes := httptest.NewRecorder()
	handler.ServeHTTP(indexNowRes, httptest.NewRequest(http.MethodGet, "/pastebox-indexnow-2026key.txt", nil))
	assertStatus(t, indexNowRes, http.StatusOK)
	if indexNowRes.Body.String() != "pastebox-indexnow-2026key" {
		t.Fatalf("unexpected IndexNow key body: %q", indexNowRes.Body.String())
	}
}

func TestFirstPartySEOTrafficPVUVGVAndBotSeparation(t *testing.T) {
	cfg := config.FromEnv()
	cfg.PublicURL = "https://www.pastebox.org"
	service := app.New(cfg)
	if _, err := service.SeedAdmin("traffic-admin@example.com", "AdminPass123!"); err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	handler := NewWithService(cfg, slog.New(slog.NewTextHandler(testWriter{t: t}, nil)), service)
	t.Cleanup(handler.ShutdownStatusStreams)

	// Visitor 1 arrives from Google Search onto / and then navigates internally to /clipboard (2 PV, 1 UV, 1 GV).
	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	req1.RemoteAddr = "198.51.100.10:54321"
	req1.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/537.36 Chrome/128.0.0.0 Safari/537.36")
	req1.Header.Set("Referer", "https://www.google.com/search?q=cross+device+file+transfer")
	handler.ServeHTTP(httptest.NewRecorder(), req1)

	req2 := httptest.NewRequest(http.MethodGet, "/clipboard", nil)
	req2.RemoteAddr = "198.51.100.10:54322"
	req2.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/537.36 Chrome/128.0.0.0 Safari/537.36")
	req2.Header.Set("Referer", "https://www.pastebox.org/")
	handler.ServeHTTP(httptest.NewRecorder(), req2)

	// Visitor 2 arrives from ChatGPT Search onto /zh-cn/send-files (1 PV, +1 UV, +1 organic AI visit).
	req3 := httptest.NewRequest(http.MethodGet, "/zh-cn/send-files", nil)
	req3.RemoteAddr = "203.0.113.42:51000"
	req3.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Safari/604.1")
	req3.Header.Set("Referer", "https://chatgpt.com/")
	handler.ServeHTTP(httptest.NewRecorder(), req3)

	// Googlebot crawls / and /sitemap.xml (2 bot crawls, 0 human PV/UV/GV).
	for _, botPath := range []string{"/", "/sitemap.xml"} {
		botReq := httptest.NewRequest(http.MethodGet, botPath, nil)
		botReq.RemoteAddr = "66.249.66.1:40000"
		botReq.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)")
		handler.ServeHTTP(httptest.NewRecorder(), botReq)
	}

	// Browser prefetch and private share route must NOT increment SEO public PV or leak share tokens.
	prefetchReq := httptest.NewRequest(http.MethodGet, "/pickup", nil)
	prefetchReq.RemoteAddr = "198.51.100.99:40001"
	prefetchReq.Header.Set("Sec-Purpose", "prefetch")
	handler.ServeHTTP(httptest.NewRecorder(), prefetchReq)

	shareReq := httptest.NewRequest(http.MethodGet, "/s/shr_private_never_logged", nil)
	shareReq.RemoteAddr = "198.51.100.88:40002"
	handler.ServeHTTP(httptest.NewRecorder(), shareReq)

	admin := newHTTPTestClient(t, handler)
	assertStatus(t, admin.json(http.MethodPost, "/api/v1/auth/login", `{"email":"traffic-admin@example.com","password":"AdminPass123!"}`), http.StatusOK)
	trafficRes := admin.json(http.MethodGet, "/api/v1/admin/seo-traffic", "")
	assertStatus(t, trafficRes, http.StatusOK)

	var summary app.SEOTrafficSummary
	decodeResponse(t, trafficRes, &summary)
	if summary.Today.PV != 3 || summary.Today.UV != 2 || summary.Today.GoogleVisits != 1 || summary.Today.OrganicVisits != 2 || summary.Today.BotCrawls != 2 {
		t.Fatalf("unexpected today SEO traffic summary: %#v", summary.Today)
	}
	if summary.IndexedRoutes != 76 {
		t.Fatalf("expected 76 indexed routes, got %d", summary.IndexedRoutes)
	}
	for _, page := range summary.TopPages {
		if strings.Contains(page.Path, "shr_private") {
			t.Fatalf("private share route leaked into topPages: %#v", page)
		}
	}
}
