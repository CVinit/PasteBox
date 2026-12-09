# PasteBox (`https://www.pastebox.org`) Deep SEO Audit & Technical Architecture Research

## 1. Current Baseline Audit (Repo + Search Index)

### 1.1 Search Index Status
- External search probe (`site:pastebox.org`) currently shows **no indexed pages** for `pastebox.org` (search results instead surface unrelated `pastebox.io` / `pastebox.to` pastebins).

### 1.2 Technical SEO Blockers Discovered in Codebase
1. **Empty SPA HTML Shell Across All Routes (`web/index.html`, `internal/httpserver/server.go:361-402`)**:
   - Every HTML route (`/`, `/login`, `/register`, `/legal/*`, `/support`, `/status`) returns the exact same static `index.html` containing only `<title>PasteBox</title>`, `<html lang="en">`, a single English meta description, and an empty `<div id="root"></div>`.
   - In `web/src/App.tsx:97-103`, `LandingPage` and `PublicPageRoute` are loaded via `React.lazy()` and `GuestWorkbench` waits on `GET /api/v1/plans`. Crawlers that do not execute JS (or defer JS rendering, including Bing/Baidu/DuckDuckGo/AI crawlers/social unfurlers) see zero headings (`<h1>`), zero internal links, and duplicate `<head>` metadata across all pages.
   - Even after JS executes, `web/src/App.tsx:411-413` assigns the identical generic title `${t("legalNavigation")} - PasteBox` to all 12 public legal, support, and status routes.
2. **Soft-404 Trap (`internal/httpserver/server.go:388-401`)**:
   - Any unknown path without a file extension (e.g., `/random-nonexistent-url`) returns `HTTP 200 OK` with `index.html`. Search engines classify SPA catch-all 200 responses on invalid URLs as **Soft 404**, harming crawl budget and site quality signals.
3. **Missing `sitemap.xml`, Canonical Tags, and Raster `og:image`**:
   - No `/sitemap.xml` exists, and `web/public/robots.txt` lacks a `Sitemap:` directive.
   - `web/index.html` has no `<link rel="canonical">` tag, leaving `pastebox.org` vs `www.pastebox.org`, query parameters (`?lang=`, `?utm_*`), and trailing slashes uncanonicalized.
   - `web/index.html` declares `<meta name="twitter:card" content="summary_large_image" />` without `og:image` or `twitter:image`. Major social/chat unfurlers (X/Twitter, Discord, Telegram, Slack, Facebook, WeChat) require PNG/JPEG/WebP (SVG is ignored by most unfurlers).
4. **Private/Auth Route Indexing Hardening**:
   - `robots.txt` disallows `/s/`, `/app`, `/api/`, which prevents crawling—but if an external forum links to `/s/<token>`, Google can still index the URL stub unless `/s/*` (and `/app/*`, `/email-verification`, `/password-reset`) also emits `X-Robots-Tag: noindex, nofollow, noarchive` HTTP headers.
5. **100% Invisible Multilingual Content (`web/src/i18n/locale.ts`)**:
   - PasteBox already ships complete copy in 4 locales (`en`, `zh-CN`, `zh-TW`, `es`), including idiomatic Simplified & Traditional Chinese polish (`12-08-chinese-copy-polish`).
   - However, locale selection relies on `navigator.language`, `localStorage`, or unlinked `?lang=` query parameters. Because Googlebot crawls primarily from US IPs with English/empty locale headers and no `hreflang` annotations exist, **Simplified Chinese, Traditional Chinese, and Spanish pages receive zero search indexing**.
6. **Single-Page Keyword Bottleneck**:
   - Only `/` targets commercial/tool search queries. High-intent queries across PasteBox's actual features—cross-device file transfer, 6-digit pickup code, online cloud clipboard/code paste, screenshot/image paste, burn-after-reading links, and `pastebox send` CLI upload—cannot all rank on a single generic homepage URL.

---

## 2. Competitive & Industry Conventions (Mapped from Existing Repo Research)

From `docs/online-clipboard-file-transfer-ui-research.zh-CN.md`:
- **Category Search Ceiling**: File-transfer queries (`WeTransfer` 18.7M/mo, `TransferNow` 2.5M/mo, `Send Anywhere` 1.2M/mo, `SwissTransfer` 820K/mo) carry significantly larger organic search demand than pure pastebin/clipboard queries (`Pastebin` 181K/mo, `cl1p` 18.5K/mo), while developer/clipboard/burn-after-reading queries provide high-intent long-tail traffic with lower competition.
- **Subdomain vs Subdirectory Localization Lesson**: `cloudpaste.io` deployed 99 language subdomains and stalled at AuthorityScore 2 / ~140 organic visits/mo because subdomains fragment domain authority and look like doorway farms. Standard SaaS SEO best practice (`swisstransfer.com/en`, `transfernow.net/en`, `send-anywhere.com`) uses **subdirectories on one canonical host** (`https://www.pastebox.org/`, `/zh-cn/`, `/zh-tw/`, `/es/`) with strict bidirectional `<link rel="alternate" hreflang="...">` + `x-default`.
- **Interactive Tool First (No Thin Doorway Pages)**: Top-converting utility tools (`SwissTransfer`, `Send Anywhere`, `PrivateBin`, `Wormhole`) put the live working uploader/pickup input in the first viewport, paired with concise below-the-fold step guides, real configuration limits, and FAQ schema.

---

## 3. Repo Constraints That Shape Technical Design

1. **Single Go Binary with Embedded Vite Assets (`Dockerfile`, `Makefile`, `internal/httpserver/server.go`)**:
   - Production runs the compiled Go binary (`cmd/pastebox`) serving embedded `internal/httpserver/static/*`—no Node.js server exists in production containers.
2. **Zero External npm Dependencies Policy**:
   - `web/package.json` intentionally keeps runtime dependencies restricted to `react`, `react-dom`, and `lucide-react`. Introducing Next.js/Remix or heavy third-party packages violates project architecture.
3. **Strict Content-Security-Policy (`internal/httpserver/middleware_security.go:57`)**:
   - `script-src 'self' https://challenges.cloudflare.com; connect-src 'self'`. Inline `<script>` blocks (except `<script type="application/ld+json">`, which browsers do not execute and CSP `script-src` does not block!) or third-party analytics JS (`googletagmanager.com`) would either be blocked by CSP or require relaxing security headers.
4. **Truthful Capacity & Launch Surface Guard (`scripts/check-web-launch-surfaces.mjs`, `.trellis/spec/frontend/quality-guidelines.md`)**:
   - First screen must remain an actionable PasteBox workbench (never a marketing-only wall).
   - Any numbers shown must come from actual runtime config / plan catalog (no invented "unlimited" claims, and never restate internal research traffic estimates).
   - Existing launch surface assertions (`check-web-launch-surfaces.mjs` and `make test`) must stay 100% green.

---

## 4. Feasible Technical Approaches

### Approach A: Go Server-Side HTML Pre-rendering + 4-Locale Subdirectory Matrix + Interactive Scenario Tool Pages + First-Party PV/Organic Telemetry (Recommended)
- **How it works**:
  1. **Go SEO Pre-renderer (`internal/httpserver/seo.go`)**: Recognizes all valid public routes (across `/`, `/zh-cn`, `/zh-tw`, `/es`) and dynamically injects localized `<html lang>`, `<title>`, `<meta name="description">`, `<link rel="canonical">`, full `<link rel="alternate" hreflang="...">` cluster, Open Graph / Twitter tags with raster `/og-image.png` (generated cleanly via Go `image/png` or static PNG asset), `<script type="application/ld+json">` (`WebApplication`, `Organization`, `BreadcrumbList`, `FAQPage`), optional webmaster verification meta tags, and crawlable semantic HTML summary inside `<div id="root">` that React smoothly replaces/hydrates on mount. Unknown routes return real **HTTP 404**. Private/auth-token routes emit `X-Robots-Tag: noindex, nofollow, noarchive`.
  2. **Dynamic `/sitemap.xml`, `/robots.txt`, `/llms.txt`**: Served directly by Go using `cfg.PublicURL` (`https://www.pastebox.org`) with `xhtml:link rel="alternate" hreflang` entries for every public route × 4 locales.
  3. **High-Intent Interactive Scenario Pages**: Dedicated routes (e.g., `/send-files`, `/pickup`, `/clipboard`, `/image-share`, `/burn-after-reading`, `/cli`, localized across all 4 languages) that render the live `GuestWorkbench` / `PickupEntry` pre-selected to that exact mode in the first viewport, plus intent-matched H1, How-To steps, FAQ, and internal cross-links in the footer/feature grid.
  4. **Webmaster Verification & Privacy-Safe First-Party PV/GV Metrics**: Support Google Search Console / Bing verification tags in runtime config, plus cookie-less server-side public pageview & organic search referrer (`google`, `bing`, `baidu`, `ai`, `direct`, `referral`) daily counters surfaced in Admin Dashboard.
- **Pros**: Solves 100% of crawlability, multilingual indexing, keyword surface width, social CTR, and PV/GV measurement while keeping the single Go binary, strict CSP, and zero npm bloat.
- **Cons**: Largest scope (spans Go HTTP server, React router/i18n path sync, localized scenario copy, and tests).

### Approach B: Go Server-Side Technical SEO + 4-Locale Subdirectory URLs Only (Existing Pages Only)
- **How it works**: Implements Go HTML `<head>` + semantic pre-rendering, `/sitemap.xml`, `/robots.txt`, `/og-image.png`, HTTP 404 fix, and `/zh-cn`, `/zh-tw`, `/es` locale prefixes for existing pages (`/`, `/legal/*`, `/support`, `/status`), without new scenario tool pages or first-party PV/organic referrer analytics.
- **Pros**: Smaller scope; fixes indexing and unlocks 4 languages for the homepage.
- **Cons**: Leaves high-intent non-brand keyword clusters (`online clipboard`, `pickup code file transfer`, `burn after reading`, `paste screenshot`, `cli file upload`) uncaptured on dedicated URLs, limiting long-term PV & Google organic impression (GV) ceiling.

### Approach C: Minimal Static/Go Technical SEO Baseline Only
- **How it works**: Adds `/sitemap.xml`, updates `robots.txt`, adds `/og-image.png`, fixes Soft-404 status codes, and injects per-route metadata on existing English paths only (no locale URL prefixes, no new scenario pages, no telemetry).
- **Pros**: Fastest to ship.
- **Cons**: Wastes 75% of PasteBox's existing 4-language copy (`zh-CN`, `zh-TW`, `es` remain unindexed by Googlebot) and adds no new keyword landing surfaces.
