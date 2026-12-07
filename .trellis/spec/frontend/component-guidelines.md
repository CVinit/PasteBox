# Component Guidelines

> How components are built, lazy-loaded, and verified in PasteBox.

---

## Overview

PasteBox uses functional React 19 components written in strict TypeScript (`web/src/features/*`). Route-level screens and heavy panels are split with `React.lazy` + `<Suspense>` so recipient share pages (`/s/<token>`) and public entry points stay fast and isolated from workspace and admin bundles.

---

## Component Structure & Code Splitting

- **Route-level lazy boundaries**:
  - `PublicPageRoute` (`features/legal/PublicPageScreen.tsx`)
  - `PublicShareScreen` (`features/share/PublicShareScreen.tsx`)
  - `AuthScreen` (`features/auth/AuthScreen.tsx`)
  - `LandingPage` (`features/landing/LandingPage.tsx`)
  - `WorkspaceView` (`features/workspace/WorkspaceView.tsx`)
  - `BillingPanel`, `SettingsPanel` (`features/workspace/`)
  - `AdminConsole` (`features/admin/AdminConsole.tsx`)
- Export both a named function (`export function PublicShareScreen(...)`) and `export default PublicShareScreen` on lazy route modules so `React.lazy` dynamic imports and offline AST/SSR tests (`scripts/test-web-*.cjs`) can both reference the component cleanly.
- Never import `AdminManagement.tsx`, `AdminSelect.tsx`, `legalPages.ts`, `landingCopy.ts`, or `guestCopy.ts` from `App.tsx` or `i18n/copy.ts`; keep those imports inside their owning lazy feature modules.

---

## Props Conventions

- Type component props explicitly with domain models from `src/api.ts` and `src/types.ts` (never `any`).
- Pass `locale: Locale` (`"en" | "zh-CN" | "zh-TW" | "es"`) to visual surfaces and derive `t = copyFor(locale)` (or `adminCopyFor(locale)` inside `features/admin/`).
- Keep mutation callbacks explicit (`onSave`, `onDelete`, `onSelect`) rather than mutating parent state implicitly. `selectedPaste` must only change on explicit user selection, deletion of the selected record, explicit close, or session change.

---

## Styling Patterns

- Styles live in `web/src/styles.css` using CSS custom properties (`--surface-card`, `--field-bg`, `--field-border`, `--brand-teal`) and CSS `@media` / `@container` queries (`@container admin (max-width: 900px)`, `@container admin-unit (max-width: 210px)`).
- Swiss Instrument Dark Mode (`light` / `dark` / `system`) is applied via `document.documentElement.dataset.theme` (`:root[data-theme="dark"]`). Keep dark-mode overrides scoped to `:root[data-theme="dark"]` variables and `[data-theme="dark"] ...` selectors so light-mode component rules and recessed form field boundaries (`--field-bg: #eef1f4` light / `#101317` dark, `--field-border`) stay intact.
- Keep `SendSettingsFields` collapsed to its live summary bar (`aria-expanded="false"`) by default across both `GuestWorkbench` and `WorkspaceView` so primary send/save actions remain above the fold while still exposing active expiry, claim slot count, and security flags at a glance.
- Zero-dependency rich previews (`RichContentView`, `QrCodeSvg`) must render pure React/SVG nodes and never inject untrusted HTML via `dangerouslySetInnerHTML`.
- Use semantic class names for layout spans (e.g., `.admin-section--wide`, `.admin-section--tiles`, `.content-grid--list-only`); never rely on `:nth-child(...)` for structural grid spans.

---

## Accessibility

- Interactive icon-only or compact controls must keep `min-height: 44px` touch targets, `type="button"` (unless submitting a form), and localized `aria-label` / `title`.
- Collapsible navigation (`mobile-menu-toggle`, `sidebar-toggle`, `admin-nav-toggle`) must expose `aria-expanded` and `aria-controls` pointing to existing region `id`s, and support `Escape` to close and restore focus.
- Async feedback banners and inline save results (`SaveFeedback`) must expose `role="status"` or `role="alert"`.

---

## Common Mistakes

- Importing `adminCopy` inside `i18n/copy.ts`, which pulls `AdminManagement.tsx` and `AdminSelect.tsx` into the main/share JS chunk.
- Calling all 11 `/api/v1/admin/*` endpoints in a single `Promise.allSettled` on admin view entry instead of using `fetchAdminTabSlice(client, tab)` per active `AdminTab`.
- Hardcoding single-file `web/src/App.tsx` reads in verification scripts instead of walking `web/src/**/*.{ts,tsx}`.
