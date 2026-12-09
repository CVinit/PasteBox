# Deep SEO & Organic Growth Engine for pastebox.org

## Goal

Build an architecture-native, full-stack SEO and organic traffic growth system for `https://www.pastebox.org` that eliminates SPA crawlability/Soft-404 blockers, unlocks 4-language search indexing (`en`, `zh-CN`, `zh-TW`, `es`), expands high-intent interactive tool landing pages to grow Google organic visits (GV) and site pageviews (PV), and provides privacy-safe first-party PV/UV/GV telemetry plus webmaster verification controls.

## Requirements

1. **R1: Go Server-Side HTML, OpenGraph & JSON-LD Pre-rendering (`internal/httpserver`)**
   * For every indexable public route across all 4 locales, dynamically render route- and locale-specific `<html lang>`, `<title>`, `<meta name="description">`, `<link rel="canonical">`, and full bidirectional `<link rel="alternate" hreflang="...">` (`en`, `zh-CN`, `zh-TW`, `es`, plus `x-default` pointing to the English root URL).
   * Inject complete Open Graph and Twitter Card (`summary_large_image`) tags backed by a 1200×630 raster PNG `/og-image.png` generated via Go's standard library `image/png` (cached in memory, zero external binary/npm dependencies).
   * Inject valid Schema.org JSON-LD (`<script type="application/ld+json">`) covering `Organization`, `WebSite`, `WebApplication` (derived from truthful runtime capabilities), `BreadcrumbList`, and `FAQPage` (on homepage and scenario tool pages).
   * Pre-render crawlable semantic HTML inside `<div id="root">` (`<h1>`, summary, capability highlights, workflow steps, FAQ, and internal links) so non-JS crawlers, social unfurlers, and AI search bots receive complete content on first byte, while React mounts seamlessly over `#root`.

2. **R2: Canonical URL Policy, Crawl Hardening & Discovery Endpoints**
   * Production canonical base URL defaults/normalizes to `https://www.pastebox.org` (driven by `PASTEBOX_PUBLIC_URL` / `ManagedConfig.Site.PublicURL`); trailing slashes on public SEO routes `301` redirect to canonical slashless URLs.
   * English (`en`) uses clean root paths (`/`, `/send-files`, `/pickup`, ...); Simplified Chinese, Traditional Chinese, and Spanish use lowercase subdirectory prefixes (`/zh-cn/...`, `/zh-tw/...`, `/es/...`).
   * Unknown non-API routes return real **`HTTP 404 Not Found`** (with `X-Robots-Tag: noindex, nofollow` and a localized 404 UI) instead of `HTTP 200` SPA shells, eliminating Soft-404 penalties.
   * Private and token-gated routes (`/s/*`, `/app`, `/app/*`, `/email-verification`, `/password-reset`) remain unprefixed and emit `X-Robots-Tag: noindex, nofollow, noarchive`.
   * Serve dynamic `/sitemap.xml` (with `xhtml:link` `hreflang` clusters across all indexable routes × 4 locales), dynamic `/robots.txt` (with `Sitemap:` directive and private route disallows), and `/llms.txt` (structured capability & route guide for AI search / answer engines).

3. **R3: 6 High-Intent Interactive Scenario Tool Pages & Multilingual Internal Link Graph (`web/src`)**
   * Ship 6 dedicated, localized (`en`, `zh-CN`, `zh-TW`, `es`) scenario landing routes—each keeping a real, actionable PasteBox tool in the first viewport (never a marketing-only wall):
     1. `/send-files` — Online File Transfer & Multi-File Streaming ZIP (`GuestWorkbench` in `file` mode)
     2. `/pickup` — 6-Digit Pickup Code Receiver (`PickupEntry` focused workflow)
     3. `/clipboard` — Online Cloud Clipboard & Code/Markdown Snippet Share (`GuestWorkbench` in `text` mode)
     4. `/image-share` — Clipboard Screenshot & Image Quick Share (`GuestWorkbench` in `image` mode)
     5. `/burn-after-reading` — Self-Destructing & Password-Protected File/Text Share (`GuestWorkbench` with `burnAfterReading` pre-enabled)
     6. `/cli` — Terminal File Upload & Pipe Sharing (`pastebox send` interactive CLI command builder + `GuestWorkbench`)
   * Below the first-viewport workbench, render localized How-To steps, truthful security/limit facts, scenario-specific FAQ items (matching `FAQPage` JSON-LD), and an internal "Explore Workflows" cross-link section + footer navigation links to maximize crawl depth and user PV/session.
   * Synchronize frontend routing and `AppearanceControls` locale switcher so public pages read locale from URL path prefix first, update URLs cleanly when switching languages, and set unique per-page `document.title` across all homepage, scenario, and 12 legal/support/status routes.

4. **R4: First-Party Cookie-less PV / UV / GV Telemetry + Webmaster & Optional Analytics Config**
   * Add PostgreSQL migration `000016_seo_traffic_metrics.sql` and non-blocking buffered traffic aggregation in Go to record:
     * Human **PV** (Page Views) and cookie-less daily **UV** (using a daily rotating HMAC hash in memory/DB without storing raw visitor IPs or setting tracking cookies).
     * Traffic source / Search Referrer breakdown: **Google Organic (GV)**, **Bing**, **Baidu**, **DuckDuckGo**, **AI Search** (`chatgpt.com`, `perplexity.ai`, `claude.ai`, `gemini.google.com`), **Social**, **Direct**, and **Other Referral**.
     * Separate **Search Bot Crawl** counter (`Googlebot`, `Bingbot`, `Baiduspider`, AI bots) so crawler hits never inflate human PV/GV while giving admins direct indexing visibility.
     * **Top Landing Pages** breakdown (7d / 30d / Today).
   * Expose an **SEO & Traffic** panel in the Admin Console (localized in all 4 languages, following `.admin-section` responsive grid rules).
   * Extend `Config` / `ManagedConfig` (and Admin runtime/managed config UI + env vars) with:
     * `GoogleSiteVerification` (`<meta name="google-site-verification">`), `BingSiteVerification` (`<meta name="msvalidate.01">`), and `IndexNowKey` (serves `/<IndexNowKey>.txt`).
     * Optional `GA4MeasurementID` (`G-...`) and `CloudflareBeaconToken`: when unset (default), strict `CSP: script-src 'self' https://challenges.cloudflare.com` remains untouched with zero external scripts; when set, loads external provider scripts cleanly via same-origin bootstrap (no `'unsafe-inline'` in `script-src`) and scopes CSP `script-src` / `connect-src` strictly to the configured analytics origin.

## Acceptance Criteria

* [x] Non-JS HTTP requests (`curl`) to `/`, `/zh-cn`, `/zh-tw`, `/es`, all 6 scenario routes (× 4 locales), and all 12 public legal/support/status routes (× 4 locales) return `HTTP 200` with unique localized `<html lang>`, `<title>`, `<meta name="description">`, `<link rel="canonical">`, `hreflang` links (`en`, `zh-CN`, `zh-TW`, `es`, `x-default`), OpenGraph/Twitter tags, JSON-LD, and crawlable `<h1>` + semantic HTML content.
* [x] `/og-image.png` returns `HTTP 200` (`image/png`, 1200×630); `/sitemap.xml`, `/robots.txt`, and `/llms.txt` return valid responses using `PublicURL`.
* [x] Unknown paths (e.g., `/this-page-does-not-exist`) return real `HTTP 404` with `X-Robots-Tag: noindex, nofollow`; trailing slashes on public SEO routes `301` redirect to canonical slashless paths; `/s/*` and `/app/*` emit `X-Robots-Tag: noindex, nofollow, noarchive`.
* [x] Each of the 6 scenario routes opens an immediately usable first-viewport workbench pre-configured for its mode (`file`, `pickup`, `text`, `image`, `burnAfterReading`, `cli`), and switching locale on any public route navigates to the matching localized URL.
* [x] Admin Console displays localized PV / UV / Google Organic (GV) & Search Referrer / Bot Crawl / Top Landing Page metrics, and supports configuring GSC, Bing, IndexNow, optional GA4, and optional Cloudflare Web Analytics without introducing `'unsafe-inline'` to `script-src`.
* [x] All existing + new Go tests, PostgreSQL migration checks, TypeScript/Vite builds, and `node scripts/check-web-launch-surfaces.mjs` pass with zero external npm dependencies added.

## Definition of Done

* Go unit & HTTP integration tests (`go test -race ./cmd/... ./internal/...`) and frontend test suites (`make test-web`) added and passing
* `make fmt`, `make build`, `node scripts/check-web-launch-surfaces.mjs`, and `sh scripts/check-production-preflight.sh` green
* Embedded static assets synced (`make sync-static`)
* `.trellis/spec/{backend,frontend}/` updated with new SEO routing, pre-rendering, and admin telemetry contracts

## Technical Approach

1. **Shared SEO Route & Copy Registry**: Maintain an authoritative route catalog (`en` root + `/zh-cn`, `/zh-tw`, `/es` prefixes; homepage + 6 scenario pages + 12 public legal/support/status pages) mirrored cleanly between Go (`internal/httpserver/seo.go`) and TypeScript (`web/src/features/shared/routing.ts` + `web/src/i18n/seoCopy.ts`), verified by automated parity tests.
2. **Go Pre-rendering & Discovery Layer**: Intercept GET/HEAD HTML routes in `httpserver`, classify route (Indexable SEO route vs Private `noindex` SPA route vs Trailing-slash `301` vs Unknown `404`), inject localized `<head>` + JSON-LD + semantic `#root` fallback HTML, serve `/sitemap.xml`, `/robots.txt`, `/llms.txt`, `/og-image.png`, and `/<indexNowKey>.txt`, and dynamically scope CSP only when optional GA4/Cloudflare analytics tokens are configured.
3. **Privacy-Safe Traffic Telemetry**: Add `000016_seo_traffic_metrics.sql` (`seo_daily_metrics` + `seo_daily_landing_pages`), classify human vs bot User-Agents and search/AI `Referer` / `utm_source` headers in Go middleware, deduplicate daily UVs via rotating in-memory HMAC-SHA256 bloom/set without storing raw IPs, flush asynchronously in batches, and surface localized cards in `AdminConsole`.
4. **Frontend Scenario Workbench & Localized Navigation**: Extend `LandingPage` / `GuestWorkbench` to accept initial scenario mode (`file` | `text` | `image` | `pickup` | `burn` | `cli`), render localized scenario steps/FAQ/cross-links, add localized 404 state, and wire `AppearanceControls` + internal links to preserve/switch locale prefixes.

## Decision (ADR-lite)

* **Context**: `https://www.pastebox.org` runs as a single Go binary serving embedded React/Vite assets under strict CSP and zero-new-npm-dependency rules, currently invisible to search engines due to empty-shell SPA responses, Soft-404s, unindexed non-English locales, and a single-page keyword surface.
* **Decision**: Implement Go server-side HTML/JSON-LD pre-rendering, 4-locale subdirectory routing (`/` + `/zh-cn`, `/zh-tw`, `/es`) on canonical `https://www.pastebox.org`, 6 interactive tool-first scenario pages, raster PNG `og:image`, `/sitemap.xml` + `/robots.txt` + `/llms.txt`, and first-party cookie-less PV/UV/GV telemetry with Admin-configurable GSC/Bing/IndexNow + optional GA4/Cloudflare analytics.
* **Consequences**: Unlocks 76 canonical localized indexable URLs with zero Node.js SSR operational overhead, preserves strict XSS/CSP guarantees, and gives operators built-in PV/GV observability from day one.

## Out of Scope

* Adding external npm dependencies or Node.js production SSR containers
* Indexing user-generated pastes or `/s/<token>` share URLs (strictly `noindex` for privacy and anti-abuse)
* Unverified marketing promises (e.g., "unlimited storage/speed") divorced from actual server configuration

## Technical Notes

* Research artifact: [`research/seo-audit-and-architecture.md`](research/seo-audit-and-architecture.md)
* Key files impacted:
  * Backend: `internal/config/{config.go,managed.go}`, `internal/postgres/migrations/000016_seo_traffic_metrics.sql`, `internal/postgres/seo_metrics.go`, `internal/app/{models.go,seo_metrics.go,admin.go,managed_config.go}`, `internal/httpserver/{server.go,seo.go,og_image.go,middleware_security.go,seo_test.go}`
  * Frontend: `web/index.html`, `web/public/robots.txt`, `web/src/types.ts`, `web/src/api.ts`, `web/src/App.tsx`, `web/src/features/shared/{routing.ts,Footers.tsx}`, `web/src/features/landing/{LandingPage.tsx,GuestWorkbench.tsx,ScenarioSections.tsx}`, `web/src/features/admin/{AdminConsole.tsx,AdminRuntimeConfigSections.tsx,adminLabels.ts}`, `web/src/i18n/{locale.ts,seoCopy.ts,copy.ts}`
