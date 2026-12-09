package httpserver

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"time"

	"pastebox/internal/app"
	"pastebox/internal/config"
)

type frontendRouteKind int

const (
	routeIndexable frontendRouteKind = iota
	routePrivateSPA
	routeRedirect301
	routeNotFound
)

type classifiedFrontendRoute struct {
	Kind           frontendRouteKind
	Locale         seoLocaleSpec
	BasePath       string
	CanonicalPath  string
	RedirectTarget string
	Entry          *seoRouteEntry
}

var (
	seoRouteByBasePath = func() map[string]*seoRouteEntry {
		m := make(map[string]*seoRouteEntry, len(seoRoutes))
		for i := range seoRoutes {
			m[seoRoutes[i].BasePath] = &seoRoutes[i]
		}
		return m
	}()

	privateWorkspaceSegments = map[string]struct{}{
		"inbox":    {},
		"sends":    {},
		"shared":   {},
		"billing":  {},
		"settings": {},
		"admin":    {},
	}
)

func seoIndexedURLCount() int {
	return len(seoRoutes) * len(seoLocales)
}

func defaultSEOLocale() seoLocaleSpec {
	return seoLocales[0]
}

func seoLocaleByCode(code string) seoLocaleSpec {
	for _, loc := range seoLocales {
		if loc.Code == code {
			return loc
		}
	}
	return defaultSEOLocale()
}

func localizedRoutePath(loc seoLocaleSpec, basePath string) string {
	if loc.PathPrefix == "" {
		if basePath == "" {
			return "/"
		}
		return basePath
	}
	if basePath == "" || basePath == "/" {
		return loc.PathPrefix
	}
	return loc.PathPrefix + basePath
}

func canonicalPublicBaseURL(cfg config.Config) string {
	base := strings.TrimRight(strings.TrimSpace(cfg.PublicURL), "/")
	if base == "" {
		return "https://www.pastebox.org"
	}
	return base
}

func splitLocalePrefix(cleanPath string) (seoLocaleSpec, string, bool) {
	lower := strings.ToLower(cleanPath)
	for _, loc := range seoLocales {
		if loc.PathPrefix == "" {
			continue
		}
		if lower == loc.PathPrefix {
			exactCase := cleanPath == loc.PathPrefix
			return loc, "/", exactCase
		}
		if strings.HasPrefix(lower, loc.PathPrefix+"/") {
			exactCase := strings.HasPrefix(cleanPath, loc.PathPrefix+"/")
			rest := cleanPath[len(loc.PathPrefix):]
			if rest == "" {
				rest = "/"
			}
			return loc, rest, exactCase
		}
	}
	return defaultSEOLocale(), cleanPath, true
}

func isValidPrivateSPAPath(rawPath string, basePath string) bool {
	if basePath == "/login" || basePath == "/register" {
		return true
	}
	// Workspace, share tokens, and email/password action links are unprefixed only.
	if rawPath != basePath {
		return false
	}
	switch rawPath {
	case "/email-verification", "/password-reset", "/app":
		return true
	}
	if strings.HasPrefix(rawPath, "/app/") {
		seg := strings.TrimPrefix(rawPath, "/app/")
		_, ok := privateWorkspaceSegments[seg]
		return ok
	}
	if strings.HasPrefix(rawPath, "/s/") {
		token := strings.TrimPrefix(rawPath, "/s/")
		return token != "" && !strings.Contains(token, "/")
	}
	return false
}

func classifyFrontendPath(rawPath string) classifiedFrontendRoute {
	if rawPath == "" {
		rawPath = "/"
	}

	hasTrailingSlash := rawPath != "/" && strings.HasSuffix(rawPath, "/")
	trimmed := rawPath
	if hasTrailingSlash {
		trimmed = strings.TrimRight(rawPath, "/")
		if trimmed == "" {
			trimmed = "/"
		}
	}

	loc, basePath, exactLocaleCase := splitLocalePrefix(trimmed)

	if entry, ok := seoRouteByBasePath[basePath]; ok {
		canonicalPath := localizedRoutePath(loc, entry.BasePath)
		if hasTrailingSlash || !exactLocaleCase || rawPath != canonicalPath {
			return classifiedFrontendRoute{
				Kind:           routeRedirect301,
				Locale:         loc,
				BasePath:       entry.BasePath,
				CanonicalPath:  canonicalPath,
				RedirectTarget: canonicalPath,
				Entry:          entry,
			}
		}
		return classifiedFrontendRoute{
			Kind:          routeIndexable,
			Locale:        loc,
			BasePath:      entry.BasePath,
			CanonicalPath: canonicalPath,
			Entry:         entry,
		}
	}

	if isValidPrivateSPAPath(trimmed, basePath) {
		target := trimmed
		if basePath == "/login" || basePath == "/register" {
			target = localizedRoutePath(loc, basePath)
		}
		if hasTrailingSlash || !exactLocaleCase {
			return classifiedFrontendRoute{
				Kind:           routeRedirect301,
				Locale:         loc,
				BasePath:       basePath,
				CanonicalPath:  target,
				RedirectTarget: target,
			}
		}
		return classifiedFrontendRoute{
			Kind:          routePrivateSPA,
			Locale:        loc,
			BasePath:      basePath,
			CanonicalPath: target,
		}
	}

	return classifiedFrontendRoute{
		Kind:          routeNotFound,
		Locale:        loc,
		BasePath:      basePath,
		CanonicalPath: trimmed,
	}
}

func (s *Server) serveRobotsTxt(w http.ResponseWriter, r *http.Request) {
	baseURL := canonicalPublicBaseURL(s.currentConfig())
	var b strings.Builder
	b.WriteString("User-agent: *\n")
	b.WriteString("Allow: /\n")
	b.WriteString("Allow: /zh-cn\n")
	b.WriteString("Allow: /zh-tw\n")
	b.WriteString("Allow: /es\n")
	b.WriteString("Allow: /send-files\n")
	b.WriteString("Allow: /pickup\n")
	b.WriteString("Allow: /clipboard\n")
	b.WriteString("Allow: /image-share\n")
	b.WriteString("Allow: /burn-after-reading\n")
	b.WriteString("Allow: /cli\n")
	b.WriteString("Allow: /legal\n")
	b.WriteString("Allow: /support\n")
	b.WriteString("Allow: /status\n")
	b.WriteString("Allow: /og-image.png\n")
	b.WriteString("Allow: /llms.txt\n")
	b.WriteString("Disallow: /s/\n")
	b.WriteString("Disallow: /app\n")
	b.WriteString("Disallow: /api/\n")
	b.WriteString("Disallow: /email-verification\n")
	b.WriteString("Disallow: /password-reset\n")
	b.WriteString("\nSitemap: ")
	b.WriteString(baseURL)
	b.WriteString("/sitemap.xml\n")

	s.maybeRecordDiscoveryCrawl(r, "/robots.txt")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(b.String()))
	}
}

func (s *Server) serveSitemapXML(w http.ResponseWriter, r *http.Request) {
	baseURL := canonicalPublicBaseURL(s.currentConfig())
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">` + "\n")
	for _, route := range seoRoutes {
		defaultHref := baseURL + localizedRoutePath(defaultSEOLocale(), route.BasePath)
		for _, loc := range seoLocales {
			pageURL := baseURL + localizedRoutePath(loc, route.BasePath)
			b.WriteString("  <url>\n")
			b.WriteString("    <loc>" + html.EscapeString(pageURL) + "</loc>\n")
			for _, alt := range seoLocales {
				altHref := baseURL + localizedRoutePath(alt, route.BasePath)
				b.WriteString(`    <xhtml:link rel="alternate" hreflang="` + html.EscapeString(alt.Hreflang) + `" href="` + html.EscapeString(altHref) + `" />` + "\n")
			}
			b.WriteString(`    <xhtml:link rel="alternate" hreflang="x-default" href="` + html.EscapeString(defaultHref) + `" />` + "\n")
			b.WriteString("    <changefreq>" + route.ChangeFreq + "</changefreq>\n")
			b.WriteString("    <priority>" + route.Priority + "</priority>\n")
			b.WriteString("  </url>\n")
		}
	}
	b.WriteString("</urlset>\n")

	s.maybeRecordDiscoveryCrawl(r, "/sitemap.xml")
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(b.String()))
	}
}

func (s *Server) serveLLMsTxt(w http.ResponseWriter, r *http.Request) {
	baseURL := canonicalPublicBaseURL(s.currentConfig())
	var b strings.Builder
	b.WriteString("# PasteBox\n\n")
	b.WriteString("> PasteBox is a cross-device file transfer workspace and private online clipboard. Users can send files, clipboard screenshots, code snippets, and Markdown notes with an instant share URL, QR code, and case-insensitive 6-digit pickup code—with optional passwords, burn-after-reading recipient claim quotas, automated malware scanning, streaming ZIP downloads, and a `pastebox send` CLI.\n\n")
	b.WriteString("## Core Interactive Tools\n\n")
	b.WriteString(fmt.Sprintf("- [PasteBox Workspace & File Transfer](%s/): Send files, images, or text immediately in the browser without installing software.\n", baseURL))
	b.WriteString(fmt.Sprintf("- [Send Files Online & Streaming ZIP](%s/send-files): Multi-file batch upload with per-file progress and one-click streaming ZIP download.\n", baseURL))
	b.WriteString(fmt.Sprintf("- [6-Digit Pickup Code Receiver](%s/pickup): Receive shared files or text on any device by entering a 6-character code.\n", baseURL))
	b.WriteString(fmt.Sprintf("- [Online Cloud Clipboard](%s/clipboard): Share code snippets, logs, and Markdown with syntax highlighting and line numbers.\n", baseURL))
	b.WriteString(fmt.Sprintf("- [Paste Image & Screenshot Share](%s/image-share): Press Ctrl+V / Cmd+V to share uncompressed screenshots via link or QR.\n", baseURL))
	b.WriteString(fmt.Sprintf("- [Burn After Reading Self-Destruct Links](%s/burn-after-reading): One-time or N-recipient claim quotas with physical storage wipe.\n", baseURL))
	b.WriteString(fmt.Sprintf("- [Terminal CLI & Developer API](%s/cli): Stream files or stdin pipes via `pastebox send` and scoped `pbx_` API tokens.\n\n", baseURL))
	b.WriteString("## Supported Locales\n\n")
	b.WriteString(fmt.Sprintf("- English: %s/\n", baseURL))
	b.WriteString(fmt.Sprintf("- Simplified Chinese (简体中文): %s/zh-cn\n", baseURL))
	b.WriteString(fmt.Sprintf("- Traditional Chinese (繁體中文): %s/zh-tw\n", baseURL))
	b.WriteString(fmt.Sprintf("- Spanish (Español): %s/es\n\n", baseURL))
	b.WriteString("## Policies & Trust\n\n")
	b.WriteString(fmt.Sprintf("- [Legal & Compliance Hub](%s/legal)\n", baseURL))
	b.WriteString(fmt.Sprintf("- [Privacy Policy](%s/legal/privacy)\n", baseURL))
	b.WriteString(fmt.Sprintf("- [Security, Abuse & DMCA](%s/legal/abuse)\n", baseURL))
	b.WriteString(fmt.Sprintf("- [Data Retention Matrix](%s/legal/data-retention)\n", baseURL))
	b.WriteString(fmt.Sprintf("- [Support Contact](%s/support)\n", baseURL))

	s.maybeRecordDiscoveryCrawl(r, "/llms.txt")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(b.String()))
	}
}

func (s *Server) serveOGImagePNG(w http.ResponseWriter, r *http.Request) {
	pngData := ogImagePNG()
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(pngData)
	}
}

func (s *Server) serveAnalyticsBootstrapJS(w http.ResponseWriter, r *http.Request) {
	gaID := strings.TrimSpace(s.currentConfig().SEO.GA4MeasurementID)
	if gaID == "" {
		http.NotFound(w, r)
		return
	}
	encodedID, _ := json.Marshal(gaID)
	body := fmt.Sprintf(
		"window.dataLayer=window.dataLayer||[];function gtag(){window.dataLayer.push(arguments);}gtag('js',new Date());gtag('config',%s,{anonymize_ip:true});\n",
		string(encodedID),
	)
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(body))
	}
}

func (s *Server) renderFrontendHTML(rawIndex []byte, classified classifiedFrontendRoute) []byte {
	cfg := s.currentConfig()
	baseURL := canonicalPublicBaseURL(cfg)
	ogImageURL := baseURL + "/og-image.png"
	loc := classified.Locale

	var (
		title        string
		description  string
		robotsMeta   string
		canonicalURL string
		includeAlts  bool
		jsonLD       string
		bodyShell    string
	)

	switch classified.Kind {
	case routeIndexable:
		entry := classified.Entry
		pageCopy, ok := entry.Copy[loc.Code]
		if !ok {
			pageCopy = entry.Copy["en"]
		}
		title = pageCopy.Title
		description = pageCopy.Description
		robotsMeta = "index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1"
		canonicalURL = baseURL + classified.CanonicalPath
		includeAlts = true
		jsonLD = buildRouteJSONLD(baseURL, ogImageURL, loc, entry, pageCopy)
		bodyShell = buildSemanticBodyShell(loc, entry, pageCopy)

	case routePrivateSPA:
		title, description = privateRouteTitleDesc(loc.Code, classified.BasePath)
		robotsMeta = "noindex, nofollow, noarchive"
		canonicalURL = ""
		includeAlts = false

	default: // routeNotFound
		title, description, bodyShell = notFoundCopyAndShell(loc)
		robotsMeta = "noindex, nofollow"
	}

	var head strings.Builder
	head.WriteString(`    <meta name="description" content="` + html.EscapeString(description) + `" />` + "\n")
	head.WriteString(`    <meta name="robots" content="` + html.EscapeString(robotsMeta) + `" />` + "\n")
	if canonicalURL != "" {
		head.WriteString(`    <link rel="canonical" href="` + html.EscapeString(canonicalURL) + `" />` + "\n")
	}
	if includeAlts && classified.Entry != nil {
		defaultHref := baseURL + localizedRoutePath(defaultSEOLocale(), classified.Entry.BasePath)
		for _, alt := range seoLocales {
			altHref := baseURL + localizedRoutePath(alt, classified.Entry.BasePath)
			head.WriteString(`    <link rel="alternate" hreflang="` + html.EscapeString(alt.Hreflang) + `" href="` + html.EscapeString(altHref) + `" />` + "\n")
		}
		head.WriteString(`    <link rel="alternate" hreflang="x-default" href="` + html.EscapeString(defaultHref) + `" />` + "\n")
	}

	if gsc := strings.TrimSpace(cfg.SEO.GoogleSiteVerification); gsc != "" {
		head.WriteString(`    <meta name="google-site-verification" content="` + html.EscapeString(gsc) + `" />` + "\n")
	}
	if bing := strings.TrimSpace(cfg.SEO.BingSiteVerification); bing != "" {
		head.WriteString(`    <meta name="msvalidate.01" content="` + html.EscapeString(bing) + `" />` + "\n")
	}

	head.WriteString(`    <meta property="og:site_name" content="PasteBox" />` + "\n")
	head.WriteString(`    <meta property="og:title" content="` + html.EscapeString(title) + `" />` + "\n")
	head.WriteString(`    <meta property="og:description" content="` + html.EscapeString(description) + `" />` + "\n")
	head.WriteString(`    <meta property="og:type" content="website" />` + "\n")
	head.WriteString(`    <meta property="og:locale" content="` + html.EscapeString(loc.OGLocale) + `" />` + "\n")
	if includeAlts {
		for _, alt := range seoLocales {
			if alt.Code != loc.Code {
				head.WriteString(`    <meta property="og:locale:alternate" content="` + html.EscapeString(alt.OGLocale) + `" />` + "\n")
			}
		}
	}
	if canonicalURL != "" {
		head.WriteString(`    <meta property="og:url" content="` + html.EscapeString(canonicalURL) + `" />` + "\n")
	}
	head.WriteString(`    <meta property="og:image" content="` + html.EscapeString(ogImageURL) + `" />` + "\n")
	head.WriteString(`    <meta property="og:image:width" content="1200" />` + "\n")
	head.WriteString(`    <meta property="og:image:height" content="630" />` + "\n")
	head.WriteString(`    <meta property="og:image:type" content="image/png" />` + "\n")
	head.WriteString(`    <meta property="og:image:alt" content="PasteBox — Cross-Device File &amp; Text Transfer Workspace" />` + "\n")
	head.WriteString(`    <meta name="twitter:card" content="summary_large_image" />` + "\n")
	head.WriteString(`    <meta name="twitter:title" content="` + html.EscapeString(title) + `" />` + "\n")
	head.WriteString(`    <meta name="twitter:description" content="` + html.EscapeString(description) + `" />` + "\n")
	head.WriteString(`    <meta name="twitter:image" content="` + html.EscapeString(ogImageURL) + `" />` + "\n")
	head.WriteString(`    <title>` + html.EscapeString(title) + `</title>`)

	if jsonLD != "" {
		head.WriteString("\n" + `    <script type="application/ld+json">` + jsonLD + `</script>`)
	}

	if classified.Kind == routeIndexable {
		if gaID := strings.TrimSpace(cfg.SEO.GA4MeasurementID); gaID != "" {
			head.WriteString("\n" + `    <script async src="https://www.googletagmanager.com/gtag/js?id=` + html.EscapeString(url.QueryEscape(gaID)) + `"></script>`)
			head.WriteString("\n" + `    <script defer src="/seo-analytics.js"></script>`)
		}
		if cfToken := strings.TrimSpace(cfg.SEO.CloudflareBeaconToken); cfToken != "" {
			beaconCfg, _ := json.Marshal(map[string]string{"token": cfToken})
			head.WriteString("\n" + `    <script defer src="https://static.cloudflareinsights.com/beacon.min.js" data-cf-beacon='` + string(beaconCfg) + `'></script>`)
		}
	}

	doc := string(rawIndex)
	doc = strings.Replace(doc, `<html lang="en">`, `<html lang="`+html.EscapeString(loc.Code)+`">`, 1)

	const startMarker = `    <meta name="description"`
	const endMarker = `</title>`
	startIdx := strings.Index(doc, startMarker)
	endIdx := strings.Index(doc, endMarker)
	if startIdx >= 0 && endIdx > startIdx {
		doc = doc[:startIdx] + head.String() + doc[endIdx+len(endMarker):]
	} else {
		doc = strings.Replace(doc, "<title>PasteBox</title>", head.String(), 1)
	}

	if bodyShell != "" {
		doc = strings.Replace(doc, `<div id="root"></div>`, `<div id="root">`+bodyShell+`</div>`, 1)
	}

	return []byte(doc)
}

func buildRouteJSONLD(baseURL string, ogImageURL string, loc seoLocaleSpec, entry *seoRouteEntry, pageCopy seoPageLocalizedCopy) string {
	canonicalURL := baseURL + localizedRoutePath(loc, entry.BasePath)
	homeURL := baseURL + localizedRoutePath(loc, "/")

	graph := make([]map[string]any, 0, 4)
	graph = append(graph, map[string]any{
		"@type": "Organization",
		"@id":   baseURL + "/#organization",
		"name":  "PasteBox",
		"url":   baseURL + "/",
		"logo":  ogImageURL,
	})
	graph = append(graph, map[string]any{
		"@type":      "WebSite",
		"@id":        baseURL + "/#website",
		"url":        baseURL + "/",
		"name":       "PasteBox",
		"inLanguage": loc.Code,
		"publisher":  map[string]any{"@id": baseURL + "/#organization"},
	})

	if entry.IsToolPage {
		graph = append(graph, map[string]any{
			"@type":               "WebApplication",
			"@id":                 canonicalURL + "#webapp",
			"name":                pageCopy.Title,
			"url":                 canonicalURL,
			"description":         pageCopy.Description,
			"applicationCategory": "UtilitiesApplication",
			"operatingSystem":     "Any (Web Browser, Linux, macOS, Windows, iOS, Android)",
			"inLanguage":          loc.Code,
			"image":               ogImageURL,
			"isAccessibleForFree": true,
			"offers": map[string]any{
				"@type":         "Offer",
				"price":         "0",
				"priceCurrency": "USD",
			},
			"featureList": pageCopy.Highlights,
		})
	}

	homeName := seoRoutes[0].Copy[loc.Code].Breadcrumb
	if homeName == "" {
		homeName = "Home"
	}
	breadcrumbItems := []map[string]any{
		{
			"@type":    "ListItem",
			"position": 1,
			"name":     "PasteBox " + homeName,
			"item":     homeURL,
		},
	}
	if entry.BasePath != "/" {
		breadcrumbItems = append(breadcrumbItems, map[string]any{
			"@type":    "ListItem",
			"position": 2,
			"name":     pageCopy.Breadcrumb,
			"item":     canonicalURL,
		})
	}
	graph = append(graph, map[string]any{
		"@type":           "BreadcrumbList",
		"itemListElement": breadcrumbItems,
	})

	if len(pageCopy.FAQs) > 0 {
		faqEntities := make([]map[string]any, 0, len(pageCopy.FAQs))
		for _, faq := range pageCopy.FAQs {
			faqEntities = append(faqEntities, map[string]any{
				"@type": "Question",
				"name":  faq.Question,
				"acceptedAnswer": map[string]any{
					"@type": "Answer",
					"text":  faq.Answer,
				},
			})
		}
		graph = append(graph, map[string]any{
			"@type":      "FAQPage",
			"mainEntity": faqEntities,
		})
	}

	payload := map[string]any{
		"@context": "https://schema.org",
		"@graph":   graph,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return string(raw)
}

func buildSemanticBodyShell(loc seoLocaleSpec, entry *seoRouteEntry, pageCopy seoPageLocalizedCopy) string {
	var b strings.Builder
	b.WriteString(`<main class="seo-prerender-shell">`)
	b.WriteString(`<header><a href="` + html.EscapeString(localizedRoutePath(loc, "/")) + `"><strong>PasteBox</strong></a></header>`)
	b.WriteString(`<article>`)
	b.WriteString(`<h1>` + html.EscapeString(pageCopy.H1) + `</h1>`)
	b.WriteString(`<p>` + html.EscapeString(pageCopy.Summary) + `</p>`)
	if len(pageCopy.Highlights) > 0 {
		b.WriteString(`<ul>`)
		for _, item := range pageCopy.Highlights {
			b.WriteString(`<li>` + html.EscapeString(item) + `</li>`)
		}
		b.WriteString(`</ul>`)
	}
	if len(pageCopy.FAQs) > 0 {
		b.WriteString(`<section>`)
		for _, faq := range pageCopy.FAQs {
			b.WriteString(`<h2>` + html.EscapeString(faq.Question) + `</h2>`)
			b.WriteString(`<p>` + html.EscapeString(faq.Answer) + `</p>`)
		}
		b.WriteString(`</section>`)
	}
	b.WriteString(`</article>`)
	b.WriteString(`<nav aria-label="PasteBox workflows"><ul>`)
	for _, r := range seoRoutes {
		if !r.IsToolPage {
			continue
		}
		rc := r.Copy[loc.Code]
		href := localizedRoutePath(loc, r.BasePath)
		b.WriteString(`<li><a href="` + html.EscapeString(href) + `">` + html.EscapeString(rc.Breadcrumb) + `</a></li>`)
	}
	b.WriteString(`</ul></nav>`)
	b.WriteString(`<nav aria-label="Languages"><ul>`)
	for _, alt := range seoLocales {
		href := localizedRoutePath(alt, entry.BasePath)
		b.WriteString(`<li><a href="` + html.EscapeString(href) + `" hreflang="` + html.EscapeString(alt.Hreflang) + `">` + html.EscapeString(alt.NavLabel) + `</a></li>`)
	}
	b.WriteString(`</ul></nav>`)
	b.WriteString(`<footer><a href="` + html.EscapeString(localizedRoutePath(loc, "/legal")) + `">Legal</a> · <a href="` + html.EscapeString(localizedRoutePath(loc, "/legal/privacy")) + `">Privacy</a> · <a href="` + html.EscapeString(localizedRoutePath(loc, "/support")) + `">Support</a> · <a href="` + html.EscapeString(localizedRoutePath(loc, "/status")) + `">Status</a></footer>`)
	b.WriteString(`</main>`)
	return b.String()
}

func privateRouteTitleDesc(localeCode string, basePath string) (string, string) {
	switch localeCode {
	case "zh-CN":
		switch {
		case basePath == "/login":
			return "登录 — PasteBox", "登录 PasteBox 跨设备文件传输与在线剪贴板工作区。"
		case basePath == "/register":
			return "免费注册 — PasteBox", "注册 PasteBox 账号，解锁传输历史、更大单文件额度与外链管理。"
		case strings.HasPrefix(basePath, "/s/"):
			return "提取分享内容 — PasteBox", "查看或领取通过 PasteBox 发送的私密分享内容。"
		default:
			return "工作区 — PasteBox", "PasteBox 私密跨设备传输与内容管理工作区。"
		}
	case "zh-TW":
		switch {
		case basePath == "/login":
			return "登入 — PasteBox", "登入 PasteBox 跨裝置檔案快傳與線上剪貼簿工作區。"
		case basePath == "/register":
			return "免費註冊 — PasteBox", "註冊 PasteBox 帳號，解鎖歷史紀錄、更大容量與外鏈管理。"
		case strings.HasPrefix(basePath, "/s/"):
			return "提取分享內容 — PasteBox", "檢視或領取透過 PasteBox 傳送的私密分享內容。"
		default:
			return "工作區 — PasteBox", "PasteBox 私密跨裝置傳輸與內容管理工作區。"
		}
	case "es":
		switch {
		case basePath == "/login":
			return "Iniciar sesión — PasteBox", "Accede a tu espacio de transferencia de archivos y portapapeles PasteBox."
		case basePath == "/register":
			return "Registrarse gratis — PasteBox", "Crea una cuenta gratuita en PasteBox para guardar historial y ampliar límites."
		case strings.HasPrefix(basePath, "/s/"):
			return "Entrega compartida — PasteBox", "Abre y descarga una entrega privada compartida con PasteBox."
		default:
			return "Espacio de trabajo — PasteBox", "Espacio de trabajo privado de PasteBox."
		}
	default:
		switch {
		case basePath == "/login":
			return "Sign In — PasteBox", "Sign in to your PasteBox cross-device file transfer and cloud clipboard workspace."
		case basePath == "/register":
			return "Register Free — PasteBox", "Create a free PasteBox account for saved transfer history, larger limits, and link revocation."
		case strings.HasPrefix(basePath, "/s/"):
			return "Shared Transfer — PasteBox", "Access a private file or text transfer shared via PasteBox."
		default:
			return "Workspace — PasteBox", "PasteBox private file transfer and cloud clipboard workspace."
		}
	}
}

func notFoundCopyAndShell(loc seoLocaleSpec) (string, string, string) {
	homeHref := localizedRoutePath(loc, "/")
	var title, desc, h1, cta string
	switch loc.Code {
	case "zh-CN":
		title = "页面不存在 (404) — PasteBox"
		desc = "您访问的页面不存在或链接已输入错误。"
		h1 = "404 — 未找到该页面"
		cta = "返回 PasteBox 首页"
	case "zh-TW":
		title = "找不到頁面 (404) — PasteBox"
		desc = "您造訪的頁面不存在或網址輸入有誤。"
		h1 = "404 — 找不到此頁面"
		cta = "返回 PasteBox 首頁"
	case "es":
		title = "Página no encontrada (404) — PasteBox"
		desc = "La página solicitada no existe en PasteBox."
		h1 = "404 — Página no encontrada"
		cta = "Volver al inicio de PasteBox"
	default:
		title = "Page Not Found (404) — PasteBox"
		desc = "The requested page could not be found on PasteBox."
		h1 = "404 — Page not found"
		cta = "Back to PasteBox Home"
	}
	shell := `<main class="seo-prerender-shell"><h1>` + html.EscapeString(h1) + `</h1><p>` + html.EscapeString(desc) + `</p><p><a href="` + html.EscapeString(homeHref) + `">` + html.EscapeString(cta) + `</a></p></main>`
	return title, desc, shell
}

func isPrefetchRequest(r *http.Request) bool {
	for _, h := range []string{"Purpose", "Sec-Purpose", "X-Purpose", "X-Moz"} {
		val := strings.ToLower(strings.TrimSpace(r.Header.Get(h)))
		if strings.Contains(val, "prefetch") || strings.Contains(val, "preview") {
			return true
		}
	}
	return false
}

func classifyCrawlerUserAgent(ua string) (bool, string) {
	lower := strings.ToLower(strings.TrimSpace(ua))
	if lower == "" {
		return false, ""
	}
	switch {
	case strings.Contains(lower, "googlebot") || strings.Contains(lower, "adsbot-google") || strings.Contains(lower, "apis-google") || strings.Contains(lower, "mediapartners-google") || strings.Contains(lower, "google-inspectiontool"):
		return true, app.SEOBotGoogle
	case strings.Contains(lower, "bingbot") || strings.Contains(lower, "adidxbot") || strings.Contains(lower, "bingpreview") || strings.Contains(lower, "msnbot"):
		return true, app.SEOBotBing
	case strings.Contains(lower, "baiduspider"):
		return true, app.SEOBotBaidu
	case strings.Contains(lower, "gptbot") || strings.Contains(lower, "oai-searchbot") || strings.Contains(lower, "chatgpt-user") || strings.Contains(lower, "claudebot") || strings.Contains(lower, "anthropic-ai") || strings.Contains(lower, "perplexitybot") || strings.Contains(lower, "google-extended") || strings.Contains(lower, "applebot-extended") || strings.Contains(lower, "bytespider"):
		return true, app.SEOBotAI
	case strings.Contains(lower, "bot") || strings.Contains(lower, "spider") || strings.Contains(lower, "crawler") || strings.Contains(lower, "slurp") || strings.Contains(lower, "duckduckbot") || strings.Contains(lower, "yandex") || strings.Contains(lower, "facebookexternalhit") || strings.Contains(lower, "twitterbot") || strings.Contains(lower, "slackbot") || strings.Contains(lower, "discordbot") || strings.Contains(lower, "telegrambot") || strings.Contains(lower, "whatsapp") || strings.Contains(lower, "linkedinbot") || strings.HasPrefix(lower, "curl/") || strings.HasPrefix(lower, "wget/") || strings.Contains(lower, "go-http-client") || strings.Contains(lower, "headlesschrome"):
		return true, app.SEOBotOther
	default:
		return false, ""
	}
}

func classifyTrafficSource(r *http.Request, publicBaseURL string) string {
	utm := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("utm_source")))
	switch {
	case utm == "google":
		return app.SEOSourceGoogle
	case utm == "bing":
		return app.SEOSourceBing
	case utm == "baidu":
		return app.SEOSourceBaidu
	case utm == "duckduckgo":
		return app.SEOSourceDuckDuckGo
	case utm == "chatgpt" || utm == "openai" || utm == "perplexity" || utm == "claude" || utm == "gemini":
		return app.SEOSourceAISearch
	}

	ref := strings.TrimSpace(r.Header.Get("Referer"))
	if ref == "" {
		return app.SEOSourceDirect
	}
	if strings.HasPrefix(strings.ToLower(ref), "android-app://com.google.android.googlequicksearchbox") {
		return app.SEOSourceGoogle
	}
	parsedRef, err := url.Parse(ref)
	if err != nil || parsedRef.Host == "" {
		return app.SEOSourceDirect
	}
	refHost := strings.ToLower(parsedRef.Hostname())

	if parsedPub, pubErr := url.Parse(publicBaseURL); pubErr == nil && parsedPub.Host != "" {
		pubHost := strings.ToLower(parsedPub.Hostname())
		if refHost == pubHost || strings.TrimPrefix(refHost, "www.") == strings.TrimPrefix(pubHost, "www.") {
			return app.SEOSourceDirect
		}
	}
	if reqHost := strings.ToLower(strings.Split(r.Host, ":")[0]); reqHost != "" && refHost == reqHost {
		return app.SEOSourceDirect
	}

	switch {
	case refHost == "gemini.google.com" || strings.HasSuffix(refHost, ".chatgpt.com") || refHost == "chatgpt.com" || refHost == "chat.openai.com" || strings.HasSuffix(refHost, ".perplexity.ai") || refHost == "perplexity.ai" || strings.HasSuffix(refHost, ".claude.ai") || refHost == "claude.ai" || refHost == "copilot.microsoft.com":
		return app.SEOSourceAISearch
	case isGoogleSearchHost(refHost):
		return app.SEOSourceGoogle
	case refHost == "bing.com" || strings.HasSuffix(refHost, ".bing.com"):
		return app.SEOSourceBing
	case refHost == "baidu.com" || strings.HasSuffix(refHost, ".baidu.com"):
		return app.SEOSourceBaidu
	case refHost == "duckduckgo.com" || strings.HasSuffix(refHost, ".duckduckgo.com"):
		return app.SEOSourceDuckDuckGo
	case isSocialHost(refHost):
		return app.SEOSourceSocial
	default:
		return app.SEOSourceReferral
	}
}

func isGoogleSearchHost(host string) bool {
	for _, nonSearch := range []string{"mail.google.", "tagmanager.google.", "analytics.google.", "accounts.google.", "docs.google.", "drive.google."} {
		if strings.HasPrefix(host, nonSearch) {
			return false
		}
	}
	return host == "google.com" || strings.HasPrefix(host, "www.google.") || strings.HasPrefix(host, "google.") || strings.Contains(host, ".google.")
}

func isSocialHost(host string) bool {
	for _, social := range []string{
		"t.co", "x.com", "twitter.com", "reddit.com", "news.ycombinator.com",
		"v2ex.com", "linux.do", "github.com", "linkedin.com", "facebook.com",
		"instagram.com", "youtube.com", "t.me", "weibo.com", "zhihu.com", "juejin.cn",
	} {
		if host == social || strings.HasSuffix(host, "."+social) {
			return true
		}
	}
	return false
}

func normalizeUAFamily(ua string) string {
	lower := strings.ToLower(ua)
	switch {
	case strings.Contains(lower, "edg/"):
		return "edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		return "opera"
	case strings.Contains(lower, "firefox/"):
		return "firefox"
	case strings.Contains(lower, "crios/") || strings.Contains(lower, "chrome/"):
		return "chrome"
	case strings.Contains(lower, "safari/"):
		return "safari"
	default:
		return "other"
	}
}

func (s *Server) dailyVisitorHash(r *http.Request, day time.Time) string {
	secret := s.currentConfig().CSRFSecret
	if secret == "" {
		secret = "pastebox-seo-uv-salt"
	}
	mac := hmac.New(sha256.New, []byte(secret+":"+day.UTC().Format("2006-01-02")))
	_, _ = mac.Write([]byte(s.clientIP(r)))
	_, _ = mac.Write([]byte("|"))
	_, _ = mac.Write([]byte(normalizeUAFamily(r.Header.Get("User-Agent"))))
	sum := mac.Sum(nil)
	return hex.EncodeToString(sum[:16])
}

func (s *Server) currentNow() time.Time {
	if s != nil && s.app != nil {
		return s.app.Now()
	}
	return time.Now().UTC()
}

func (s *Server) maybeRecordIndexablePageview(r *http.Request, canonicalPath string) {
	if r.Method != http.MethodGet || isPrefetchRequest(r) {
		return
	}
	now := s.currentNow()
	isBot, botSource := classifyCrawlerUserAgent(r.Header.Get("User-Agent"))
	if isBot {
		s.enqueueSEOTraffic(app.SEOTrafficEvent{
			Day:    now,
			Path:   canonicalPath,
			Source: botSource,
			IsBot:  true,
		})
		return
	}
	baseURL := canonicalPublicBaseURL(s.currentConfig())
	src := classifyTrafficSource(r, baseURL)
	s.enqueueSEOTraffic(app.SEOTrafficEvent{
		Day:         now,
		Path:        canonicalPath,
		VisitorHash: s.dailyVisitorHash(r, now),
		Source:      src,
		IsBot:       false,
		IsGoogle:    src == app.SEOSourceGoogle,
		IsOrganic:   app.IsOrganicSEOSource(src),
	})
}

func (s *Server) maybeRecordDiscoveryCrawl(r *http.Request, path string) {
	if r.Method != http.MethodGet {
		return
	}
	isBot, botSource := classifyCrawlerUserAgent(r.Header.Get("User-Agent"))
	if !isBot {
		return
	}
	s.enqueueSEOTraffic(app.SEOTrafficEvent{
		Day:    s.currentNow(),
		Path:   path,
		Source: botSource,
		IsBot:  true,
	})
}

func (s *Server) startSEOTrafficWorker() {
	go func() {
		for {
			select {
			case <-s.streamShutdown:
				s.flushSEOTraffic(context.Background())
				return
			case <-s.seoTrafficWake:
				s.flushSEOTraffic(context.Background())
			}
		}
	}()
}

func (s *Server) enqueueSEOTraffic(event app.SEOTrafficEvent) {
	if s == nil || s.app == nil {
		return
	}
	s.seoTrafficMu.Lock()
	if len(s.seoTrafficPending) < 4096 {
		s.seoTrafficPending = append(s.seoTrafficPending, event)
	}
	s.seoTrafficMu.Unlock()

	select {
	case s.seoTrafficWake <- struct{}{}:
	default:
	}
}

func (s *Server) flushSEOTraffic(ctx context.Context) {
	if s == nil || s.app == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	s.seoTrafficFlushMu.Lock()
	defer s.seoTrafficFlushMu.Unlock()

	for {
		s.seoTrafficMu.Lock()
		if len(s.seoTrafficPending) == 0 {
			s.seoTrafficMu.Unlock()
			return
		}
		batch := s.seoTrafficPending
		s.seoTrafficPending = nil
		s.seoTrafficMu.Unlock()

		writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		for _, event := range batch {
			if err := s.app.RecordSEOTrafficWithContext(writeCtx, event); err != nil && s.logger != nil {
				s.logger.Debug("seo traffic record skipped", "error", err)
			}
		}
		cancel()
	}
}
