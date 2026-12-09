# Quality Guidelines

> Code quality standards for frontend development.

---

## Overview

Frontend changes must preserve a usable PasteBox application screen, keep
TypeScript strict, and build with Vite.

---

## Forbidden Patterns

- Do not turn the first screen into a marketing-only landing page unless the
  active task explicitly requests a public product introduction page. When that
  exception applies, keep a stable product workspace route such as `/app`.
- Do not duplicate backend plan limits in UI code except for the documented
  local development fallback in `src/api.ts`.
- Do not use `any` for backend API response types.
- Do not render user paste or Markdown content with `dangerouslySetInnerHTML`,
  and never allow `javascript:`, `vbscript:`, or `data:` URLs in rendered links.
- Do not add visible instructional text explaining UI mechanics unless it is a
  real product label or placeholder.

---

## Required Patterns

- Use TypeScript strict mode.
- Use lucide-react icons for recognizable UI actions when an icon exists.
- Keep interactive controls stable across responsive layouts with explicit
  grid/flex constraints.
- Keep API data formatting in helper functions instead of inline string
  concatenation spread across components.
- Keep editable form controls visually distinct from card and page surfaces.
  If a wrapper and the real `input`/`textarea`/`select` are both styled, verify
  later reset selectors do not remove the control's border, fill, or focus ring.

---

## Testing Requirements

- Run `make test-web` before reporting frontend work complete.
- `make test-web` runs `tsc -b --pretty false` and `vite build`.
- Run full `make test` when the frontend consumes changed backend API fields.

## Scenario: Form Control Visual Boundaries

### 1. Scope / Trigger

- Trigger: Any frontend change that touches global form CSS, compose forms,
  side panels, auth forms, settings forms, or select/search wrappers.

### 2. Signatures

- Primary stylesheet: `web/src/styles.css`.
- Common controls: `.title-input`, `.composer textarea`, `.composer-controls
  input`, `.form-grid input`, `.form-grid select`, `.panel input`, `.panel
  select`, and `.panel textarea`.

### 3. Contracts

- Editable controls must have visible fill, border, and focus treatment against
  the current warm card surface.
- Wrapper-only controls, such as search boxes and select boxes, may keep the
  inner input/select transparent only when the wrapper itself provides the
  visible field boundary.
- Disabled controls must look non-interactive without disappearing into the
  panel background.

### 4. Validation & Error Matrix

- Light panel + editable input -> visible field boundary.
- Focused editable input -> stronger brand-colored border/ring.
- Disabled editable input -> muted non-interactive surface.
- Hidden file input inside drop zone -> remains hidden and does not gain visible
  field chrome.

### 5. Good/Base/Bad Cases

- Good: The compose title, body, tag input, edit textarea, share inputs, and
  settings language select all read as editable fields before focus.
- Base: Search and filter controls still preserve their wrapper-based styling.
- Bad: A later reset selector sets `border: 0` and `background: transparent` on
  real editable fields that need their own boundary.

### 6. Tests Required

- Run `make test-web` after changing form styles.
- Browser-check the compose, edit/share side panel, and settings form when the
  change is visually substantial.

### 7. Wrong vs Correct

#### Wrong

```css
.form-grid input {
  border: 1px solid var(--line);
  background: var(--panel);
}

.form-grid input {
  border: 0;
  background: transparent;
}
```

#### Correct

```css
.form-grid input {
  border: 1px solid var(--field-border);
  background: var(--field-bg);
  box-shadow: var(--field-shadow);
}
```

---

## Scenario: Admin Dashboard Responsive Layout

### 1. Scope / Trigger

- Trigger: Any frontend change that touches the admin dashboard panel, admin
  card layout, runtime controls, queues, orders, or admin-only form grids.

### 2. Signatures

- Primary components: admin navigation in `web/src/App.tsx`, management
  lists/audit table in `web/src/AdminManagement.tsx`, and the shared
  `AdminSelect<T extends string>` in `web/src/AdminSelect.tsx` (label, value,
  options, onChange, optional disabled).
- Primary stylesheet: admin-scoped selectors in `web/src/styles.css`.
- Required layout classes: `.admin-panel`, `.admin-console`, `.admin-grid`,
  `.admin-section`, `.admin-section--wide`, `.admin-section--compact`, and
  `.admin-audit-section`.

### 3. Contracts

- Desktop navigation occupies column 1 across the page heading/content rows;
  the heading and content occupy column 2. Use `auto 1fr` row sizing to avoid
  empty space when navigation is taller than content.
- Set `.admin-panel` as the named `admin` inline-size container. Hide
  `.admin-panel .admin-nav-toggle` in wide content areas and show it through
  `@container admin (max-width: 900px)`. Both workspace sidebar states must
  affect this decision: a 1024px viewport with its 300px sidebar open leaves
  too little space for a second sidebar. Keep selector specificity at least
  as strong as `.panel button`; a weaker `display: none` is overridden by the
  global button rule. Collapsed navigation starts closed and closes after
  selecting an item.
- All admin select fields use `AdminSelect`, including unit, log level, plan,
  price, redemption and managed-config controls. Keep existing typed values and
  change callbacks; label the combobox explicitly. The page-level listbox must
  escape card/column clipping, stay within the viewport, scroll long options,
  reposition on resize/scroll, and close when its trigger leaves the viewport.
  Arrow keys, Home/End and typeahead move the active option; Enter/Space commit;
  Escape/Tab and outside clicks close it. Keep focus on the trigger for option
  selection, and block disabled controls/options. Do not replace unrelated
  workspace selects as a side effect.
- Users/files/shares request 21 records, render 20, and use the extra record to
  enable Next. User/file search resets offset and reaches the server before
  pagination. Abort older requests on new searches, reloads and unmount; failed
  loads clear old rows and display the error.
- Successful management actions refresh the current list, admin metrics and
  workspace quota/content. The current account's freeze control is disabled.
- Keep attachment status separate from optional parent `pasteStatus`. A parent
  marked `taken_down` is displayed as taken down and disables file actions;
  never render it as available based only on `attachment.status === "active"`.
- Share badges localize revoked/expired/active states. Audit rows use a table
  with local 20-row pagination over the latest 100 returned records; known
  action names are localized and full IDs remain expandable.
- `pricingVisible === false` hides public pricing and the workspace membership
  entry/plan grid. Missing visibility in older API responses defaults to
  visible. Keep current entitlements and existing order handling available.
  Saving the switch merges only `pricingHidden` into any runtime form draft.
- Admin sections must use explicit semantic classes for grid span decisions;
  do not rely on `section:nth-child(...)` because adding or reordering admin
  sections silently breaks layout.
- API-provided metric names, provider fields, queue kinds, and statuses must go
  through locale-aware label helpers; never render raw camelCase, snake_case,
  or dotted config keys as visible admin copy.
- Sections with independently sized card groups must use a full-width content
  flow and an internal tile/column layout. Do not place unrelated sections in
  one equal-height grid row, because the tallest section creates large empty
  areas below shorter sections.
- Admin list cards that mix text, status badges, inputs, and action buttons
  must use admin-scoped grid constraints so content wraps instead of clipping.
- Admin form controls and action buttons must keep at least 44px touch/click
  height and visible focus/disabled states.
- The admin panel and `.admin-grid` must not make the page horizontally
  scrollable at 320px, 375px or desktop widths. Inside `.admin-panel`
  (`container-type: inline-size`), NEVER use `repeat(auto-fit, ...)` on
  `.admin-section .form-grid`, `.admin-section--tiles`, `.admin-metric-grid`,
  `.queue-summary-grid`, or `.admin-record-meta` — Chromium/Blink inflates the
  intrinsic block size of `auto-fit` grids inside inline-size containers to
  single-column height, creating massive blank vertical gaps. Always use
  explicit `repeat(3, minmax(0, 1fr))` / `repeat(4, minmax(0, 1fr))` column
  tracks stepped down via `@container admin (max-width: ...)` to 2 columns and
  `minmax(0, 1fr)`. Separate boolean toggle switches into `.admin-card-head` /
  `.admin-toggle-bar` pill switches rather than mixing bare checkboxes into
  numeric `.form-grid` cells, and constrain single-field selects with
  `.admin-single-field`. Unit controls use their own `admin-unit` inline-size
  container; selectable unit fields stack only when at most 190px wide, while
  fixed suffixes (such as `%`) stay beside their numbers.
  Admin pages must also relax the global 320px body minimum
  to account for non-overlay scrollbar width.

### 4. Validation & Error Matrix

- 320px/375px admin view: `.admin-panel.scrollWidth <= .admin-panel.clientWidth` and
  `.admin-grid.scrollWidth <= .admin-grid.clientWidth`.
- Non-fullscreen (981/1024/1100/1200px) and wide desktop admin views: same
  width assertions in both workspace sidebar states, with all admin sections
  accessible. A narrow content container uses the collapsed admin menu even on
  a desktop viewport.
- Admin dropdown at the bottom/right viewport edges -> listbox stays on screen,
  flips upward if needed, and does not move the document sideways. Escape
  preserves the value, Tab reaches the next control, and clicks select/close.
- Unit selection -> displayed number changes units without changing the stored
  duration/byte value; log level and user plan still save through existing APIs.
- Mixed order card (`content + status + input + button`) -> wraps into stable
  rows rather than forcing a wide flex row.
- Long webhook, queue, email, or redemption-code text -> wraps or scrolls inside
  its own code block, not the whole page.
- Audit on mobile -> horizontal scrolling belongs only to its table wrapper;
  the page, panel and grid remain within the viewport.
- Switching locale -> dynamic metric, provider, config-field, status, and alert
  labels change with the rest of the page; technical brand names may remain.

### 5. Good/Base/Bad Cases

- Good: Runtime config and catalog sections use `.admin-section--wide`; compact
  status panels use `.admin-section--compact`; regular sections use
  `.admin-section`.
- Base: Existing admin actions still work and keep lucide icons where an action
  icon exists.
- Bad: Layout span rules depend on `nth-child`, or `.list-card` stays a single
  flex row for order cards with status, manual-payment input, and action button.

### 6. Tests Required

- Run `scripts/test-web-admin.cjs` through the web test command: assert stale
  search responses are ignored, failed loads remove old rows, all locales
  render audit actions/full IDs, removed content disables actions and share
  states have translations. Select event-handler tests also cover keyboard
  commit/cancel, typeahead, disabled options and empty/disabled controls.
- Run `make test-web` after changing admin UI or admin CSS.
- Run full `make test` when synced embedded static assets or backend-adjacent
  admin behavior changes are part of the same slice.
- Browser-check all admin navigation items at 320px, 375px, non-fullscreen
  widths (especially 981–1200px), and desktop width with both workspace sidebar
  states; assert no console errors and no admin panel/grid horizontal overflow.
  Also exercise select pointer/keyboard/focus behavior and viewport bounds in a
  real browser; event-handler tests cannot verify layout or native focus.
- Switch through every supported locale and assert known backend identifiers
  such as `activeStorageBytes`, `smtp.password`, and `unitSeconds` are absent
  from visible admin text.

### 7. Wrong vs Correct

#### Wrong

```css
.admin-panel .admin-grid section:first-child,
.admin-panel .admin-grid section:nth-child(4) {
  grid-column: span 8;
}
```

#### Correct

```tsx
<section className="admin-section admin-section--wide">
  ...
</section>
```

```css
.admin-panel .admin-section--wide {
  grid-column: 1 / -1;
}
```

```tsx
<strong>{adminMetricLabel(metric, t)}</strong>
<span>{providerFieldLabel(field, t)}</span>
```

---

#### Wrong

```css
.admin-nav-toggle { display: none; } /* loses to .panel button */
```

#### Correct

```css
.admin-panel .admin-nav-toggle { display: none; }
@media (max-width: 760px) {
  .admin-panel .admin-nav-toggle { display: flex; }
}
```

## Scenario: Billing Order Status Presentation

### 1. Scope / Trigger

- Trigger: Any frontend change that touches `Order.status`, billing order
  cards, admin order cards, admin billing reconciliation controls, or payment
  lifecycle wording.

### 2. Signatures

- Type: `Order.status` in `web/src/api.ts`
- User UI: billing order cards in `web/src/App.tsx`
- Admin UI: admin orders section in `web/src/App.tsx`
- Admin API client: `client.adminReconcileBilling()`

### 3. Contracts

- Known statuses are `pending`, `paid`, `failed`, `expired`, `canceled`,
  `refunded`, and `needs_review`; the API type may still accept provider
  extension strings.
- Billing and admin order cards must not display raw status text alone. They
  must show a stable label, a short lifecycle description, and a visual badge
  tone.
- Status copy must be available for English and Chinese locales when the rest
  of the screen is localized.
- Unknown provider status strings must render safely with a neutral badge
  instead of crashing or hiding the order.
- Admin reconciliation controls must call the typed API client and refresh
  admin plus authenticated billing data after completion.

### 4. Validation & Error Matrix

- Known status -> localized label and expected badge tone.
- Unknown non-empty status -> raw status label, neutral provider-status
  description.
- Empty status -> neutral `Unknown` label.

### 5. Good/Base/Bad Cases

- Good: A refunded order shows a refunded badge and revocation-oriented
  description in both user billing and admin orders.
- Base: A paid order still shows as active/paid and the admin mark-paid button
  remains disabled.
- Bad: Rendering `{order.status}` as the only user-facing state, because
  provider failure, expiry, cancel, and refund states are easy to miss.

### 6. Tests Required

- Run `make test-web` after changing status presentation.
- Run full `make test` when backend lifecycle statuses or API fields changed in
  the same slice.

### 7. Wrong vs Correct

#### Wrong

```tsx
<strong>
  {order.planId} · {order.status}
</strong>
```

#### Correct

```tsx
const status = orderStatusDetail(order.status, locale);
<span className={`order-status order-status--${status.tone}`}>
  {status.label}
</span>
```

---

## Scenario: Attachment Scan Status Presentation

### 1. Scope / Trigger

- Trigger: Any frontend change that touches `Attachment.scanStatus`,
  attachment download rows, owner paste cards, share previews, or public share
  attachment links.

### 2. Signatures

- Type: `Attachment.scanStatus` and optional `Attachment.risk` in
  `web/src/api.ts`.
- UI helper: `attachmentScanDetail(attachment, locale, context)` in
  `web/src/App.tsx`.
- UI component: `AttachmentDownloadItem` in `web/src/App.tsx`.
- Download paths: `attachmentDownloadPath(id)` and
  `sharedAttachmentDownloadPath(token, attachmentID)` in `web/src/api.ts`.

### 3. Contracts

- Known scan statuses are `clean`, `pending`, `scan_failed`, and `malicious`;
  unknown provider strings must render safely with a neutral badge.
- Owner attachment rows must show a stable scan label, a short description, and
  any backend-provided risk before download. Owners may download `pending` and
  `scan_failed` files, but the UI must make the risk state explicit.
- Public share attachment rows must only render active download links for
  `clean` files. Pending, failed, malicious, and unknown scan states must render
  as blocked or non-downloadable rows rather than links that the backend will
  reject.
- Public share attachment links must use clean URLs only. Do not pass the share
  password to `sharedAttachmentDownloadPath()` and do not append password query
  parameters; the backend authorizes downloads through the scoped
  `pastebox_share_access` HttpOnly cookie set by share access.
- `malicious` files must appear blocked in owner and public contexts, matching
  the backend global malicious-file gate.
- Scan status copy must be available for English and Chinese locales when the
  rest of the screen is localized.
- Backend-provided `Attachment.risk` must use the same locale as the scan
  status copy, including `Risk` for English, `风险` for Simplified Chinese,
  `風險` for Traditional Chinese, and `Riesgo` for Spanish.

### 4. Validation & Error Matrix

- `clean` -> success badge and active owner/public download link.
- `pending` -> warning badge; owner link active with risk copy; public link
  blocked.
- `scan_failed` -> warning badge; owner link active with caution copy; public
  link blocked until retry succeeds.
- `malicious` -> danger badge; owner and public links blocked.
- Unknown non-empty scan status -> neutral badge and blocked public link.
- Shared attachment URL includes `?password=` -> security bug; keep the helper
  signature to `(token, attachmentID)` and rely on credentials-included cookies.

### 5. Good/Base/Bad Cases

- Good: A pending owner attachment says public sharing waits for a clean scan
  while preserving the owner download link.
- Base: A clean attachment still renders as a normal downloadable file with a
  clean badge and a clean shared download URL.
- Bad: Rendering a raw `<a>` for every attachment, because public share links
  would invite users to click downloads that are known to fail the scan gate.
- Bad: Passing the share password into a download helper, because browser URLs
  can leak through history, logs, referrers, screenshots, and support traces.

### 6. Tests Required

- Run `make test-web` after changing attachment scan presentation.
- Run full `make test` when the frontend consumes backend scan fields or when
  backend scan policy changes in the same slice.
- Cross-layer shared download changes must include handler assertions that
  password query strings are rejected and clean URLs work after share access.

### 7. Wrong vs Correct

#### Wrong

```tsx
<a href={sharedAttachmentDownloadPath(token, attachment.id, password)}>
  {attachment.fileName}
</a>
```

#### Correct

```tsx
const scan = attachmentScanDetail(attachment, locale, "public");
return scan.canDownload ? (
  <a href={sharedAttachmentDownloadPath(token, attachment.id)}>
    <span className={`scan-badge scan-badge--${scan.tone}`}>{scan.label}</span>
  </a>
) : (
  <span aria-disabled="true">{scan.description}</span>
);
```

---

## Scenario: Frontend Locale Preference And Copy Coverage

### 1. Scope / Trigger

- Trigger: Any frontend change that adds user-visible copy, changes the
  language selector, alters registration/profile payloads, or renders anonymous
  public pages/shares.

### 2. Signatures

- Type: `Locale = "en" | "zh-CN" | "zh-TW" | "es"` in `web/src/App.tsx`.
- Helper: `localeFor(language?: string)`.
- User setting: `client.updateMe({displayName, language})`.
- Registration payload:
  `client.register({email, password, displayName, language})`.
- Launch check: `node scripts/check-web-launch-surfaces.mjs`.

### 3. Contracts

- The supported launch locales are English, Simplified Chinese, Traditional
  Chinese, and Spanish.
- Browser language fallback maps `zh-CN`, `zh-SG`, and bare `zh` to
  Simplified Chinese; `zh-TW`, `zh-HK`, `zh-MO`, and `zh-Hant` to Traditional
  Chinese; `es-*` to Spanish; all other values to English.
- UI locale priority is request parameter (`lang`, `locale`, or `hl`), then
  authenticated `user.language`, then browser locale, then Simplified Chinese
  for non-browser renders.
- Anonymous auth, public share, public legal/support chrome, and landing
  workbench must use the same current locale as the registration request.
- New registrations must send the current locale in the `language` field so
  first-session users keep their selected language after account creation.
- `copyFor(locale)` must keep English fallback behavior so missing optional copy
  renders a safe label instead of crashing.
- Status helpers such as `orderStatusDetail` and `attachmentScanDetail` must
  localize known statuses and safely describe unknown provider/scanner strings.
- Chinese UI copy (`zh-CN` and `zh-TW`) must read as native, concise utility
  language rather than literal word-for-word calques of English strings (avoid
  translation-ese such as `创建安全投放`, `领取这份传输`, `传输上下文`, `价格分`,
  `支持入口`, `已抑制`, or `阻止到重试通过为止`). Keep product names such as
  `PasteBox` unchanged, and write idiomatic Hong Kong/Taiwan terminology in
  `zh-TW` (`copy.ts`, `AdminManagement.tsx`, `legalPages.ts`) with full key
  coverage so `...baseCopy["zh-CN"]` never leaks Simplified Chinese characters.
- Public legal, support, and status pages (`publicPageForPath(pathname, locale)`
  in `web/src/features/legal/legalPages.ts`) must serve localized `zh-CN` and
  `zh-TW` documents when those locales are active while retaining the canonical
  English `publicPages` export for `en`/`es` and `scripts/check-web-launch-surfaces.mjs`.
- Public footer/legal links must render as an explicit navigation list with
  stable alignment instead of relying on arbitrary flex wrapping.
- Admin numeric configuration fields that store bytes or seconds must expose a
  nearby unit control in the UI while still sending the backend canonical
  bytes/seconds payload. Count and percentage fields should show an explicit
  fixed suffix.

### 4. Validation & Error Matrix

- Unsupported browser language -> English UI fallback.
- Legacy stored language `zh` -> Simplified Chinese UI.
- Traditional Chinese browser or stored language -> Traditional Chinese UI.
- Spanish browser or stored language -> Spanish UI.
- Missing copy key -> English fallback, then key name as last resort.
- Unknown order or scan status -> neutral provider/scanner status copy; no
  crash or hidden action.

### 5. Good/Base/Bad Cases

- Good: A Spanish browser lands on the auth screen, sees Spanish primary copy,
  registers, and the registration request persists `language: "es"`.
- Good: A user can switch between English, Simplified Chinese, Traditional
  Chinese, and Spanish from Settings without changing backend schemas.
- Base: Public legal document body can remain the existing launch source text,
  but public navigation, support contact chrome, and footer labels must follow
  locale.
- Bad: Add a new visible button label only in English while the rest of the
  screen is localized.
- Bad: Store bare `zh` from the new selector; use `zh-CN` or `zh-TW` instead.
- Bad: Render Traditional Chinese workspace chrome such as `新增私有 paste` or
  `為這個 paste 命名`; use localized object wording such as `新增私有內容`.
- Bad: Let public footer links wrap into a ragged horizontal cluster on narrow
  sidebars or auth panels; use a consistent vertical list.

### 6. Tests Required

- Run `make test-web` after locale or copy changes.
- Run `node scripts/check-web-launch-surfaces.mjs` after building so the
  production bundle is checked for supported locale selectors and multilingual
  launch copy.
- Run full `make test` when backend language payload handling changes.

### 7. Wrong vs Correct

#### Wrong

```tsx
<option value="zh">中文</option>
client.register(auth)
```

#### Correct

```tsx
<option value="zh-CN">简体中文</option>
<option value="zh-TW">繁體中文</option>
client.register({ ...auth, language: locale })
```

## Scenario: Plan-Backed Tag Controls

### 1. Scope / Trigger

- Trigger: Any frontend change that touches paste tag inputs, paste cards,
  topbar search/filter state, plan catalog rendering, or admin plan editing.

### 2. Signatures

- API type: `Plan.tagsPerPasteLimit: number` in `web/src/api.ts`.
- Paste data: `Paste.tags: string[]`.
- List query: `GET /api/v1/pastes?query=&filter=&tag=` through the typed
  client.
- UI components: composer tag input, `PasteEditor`, and `PasteList` tag chips.

### 3. Contracts

- The UI must derive tag limits from the active plan returned by the backend,
  never from duplicated hard-coded Plus/Pro numbers.
- When the active plan has `tagsPerPasteLimit === 0`, tag inputs remain visible
  but disabled with upgrade-oriented product copy.
- Existing over-limit tags after downgrade remain visible and searchable; the
  editor must treat them as read-only while allowing non-tag paste edits.
- Paste cards render tag chips from `Paste.tags`; clicking a chip applies the
  backend `tag` list filter and keeps the normal search/filter controls usable.
- Admin plan editing must include `tagsPerPasteLimit` in the selected plan sent
  to `/api/v1/admin/catalog/entries`.

### 4. Validation & Error Matrix

- Missing `tagsPerPasteLimit` in the API type -> TypeScript contract bug.
- Free plan active -> tag input disabled, create submits no new tags.
- Downgraded paste with retained over-limit tags -> chips display and filter,
  editor tag input disabled.
- Tag chip clicked -> subsequent paste list request includes `tag=<tag>`.
- Backend `tag_limit` response -> normal API error display path, no custom
  frontend bypass.

### 5. Good/Base/Bad Cases

- Good: A Plus user sees `2/5` near the tag input, and clicking `invoice` on a
  paste card filters the list by `invoice`.
- Base: A free user sees the disabled tag field with upgrade copy and can still
  create an untagged paste.
- Bad: Hiding the tag field for free users or enforcing the limit only in React
  while sending over-limit tags to the backend.

### 6. Tests Required

- Run `make test-web` after changing tag UI or typed API fields.
- Run full `make test` when backend catalog or paste tag behavior changes in
  the same slice.
- Browser-check the composer, paste list, and editor if CSS or layout changes
  are visually substantial.

### 7. Wrong vs Correct

#### Wrong

```tsx
const tagLimit = user.planId === "pro" ? 20 : 5;
```

#### Correct

```tsx
const tagLimit = activePlan?.tagsPerPasteLimit ?? 0;
```

---

## Scenario: Session-Aware Entry Pages And Scoped Admin Saves

### 1. Scope / Trigger

- Changes to landing/auth routes, admin form grouping, secret inputs, save
  feedback, recent-content actions, or footer links.

### 2. Signatures

- `App` session probe and `LandingPage` in `web/src/App.tsx`.
- `ManagedConfigEditor`, `ManagedSecretField`, `SaveFeedback`, and
  `client.adminUpdateCatalogEntries`.

### 3. Contracts

- The landing page probes the current session and shows user information plus
  a workspace link for authenticated users. Auth routes show a loading state
  until probing completes; signed-in visitors go to `/app`. Password reset
  links retain their recovery flow.
- Keep editable Turnstile site/secret fields next to the registration switch.
  A blank secret input means preserve; only the explicit clear action sends an
  empty secret. Save the provider configuration before enabling verification.
- Group application settings and plan/price/redemption forms. Save only the
  current group or entry, and merge responses only into the saved draft fields.
  Strip public price capability flags from admin write payloads.
- Show save progress, success, and errors beside the corresponding button with
  `status`/`alert` semantics. Preserve drafts after failure; do not rely on the
  distant global header message for a grouped save.
- Recent-content actions have visible localized labels, titles, and pressed
  state for toggles. Footer links use underlines and keyboard focus outlines.

### 4. Validation & Error Matrix

- Pending session lookup -> registration form remains hidden.
- Signed-in `/login` or `/register` -> workspace; anonymous routes -> auth form.
- Saving one entry -> request contains exactly that entry; unrelated drafts and
  persisted entries remain unchanged.
- Failed save -> inline error and editable draft; omitted secret -> preserved.

### 5. Good / Base / Bad Cases

- Good: Edit Plus, switch to Free, save Free, then return to the untouched Plus
  draft. The server still has the old Plus value until explicitly saved.
- Base: Legacy full catalog/config APIs continue working for other callers.
- Bad: Refresh all admin data after a scoped save and silently discard drafts.

### 6. Tests Required

- Run `make test`, partial-update HTTP/service/PostgreSQL tests, and the web
  launch surface check. Browser-check desktop and 375px layouts in all four
  locales, successful/failed saves, session loading, redirects, and footer focus.
- Local fixture Turnstile configuration checks do not establish real Cloudflare
  challenge acceptance; report that boundary explicitly.

### 7. Wrong vs Correct

- Wrong: Send the full draft catalog when saving one price, or serialize a
  blank password input as an explicit clear.
- Correct: Send `{ prices: [selectedPrice] }` to the entries endpoint and omit
  unchanged secret fields from JSON.

## Code Review Checklist

- Does the UI still present a functional PasteBox workspace as the first
  viewport?
- Are button labels and icons readable on mobile widths?
- Are backend response fields typed instead of inferred as `any`?
- Does the app behave acceptably when the API is not running locally?

## Scenario: Status Pages And Late Async Responses

### 1. Scope / Trigger

Account status subscriptions, text follow-up reads, or cancel/restart upload queues.

### 2. Signatures

- `accountStatusStreamPath(before, pasteId)` and `AccountStatusSnapshot.nextTransferCursor`.
- `client.paste(id)` reads an editor record independently of list pagination.
- `followRemotePaste` and `useTransferQueue`.

### 3. Contracts

- Send history is a bounded page with previous/next controls in all four locales.
  The selected editor ID remains on the account subscription, including old records.
- Auto-follow checks draft cleanliness before starting and rechecks the exact
  draft object, selected ID, and request generation after awaiting the response.
  Explicit reload is opt-in, but must also preserve edits made while it waits.
- Fetch the editor by ID, not by searching the first list page.
- Cancel/reset invalidates an upload run before any late callback can write
  transfer IDs, progress, errors, published shares, or queue phase.

### 4. Validation & Error Matrix

- Typing during a read -> preserve draft and show remote-update notice.
- Selection/request generation changes -> ignore the stale response.
- Late old-run create/upload/publish result -> no mutation of the new run.
- Last history page -> next disabled; first page -> previous disabled.

### 5. Good/Base/Bad Cases

- Good: Explicit reload uses the current remote record; typing during that read survives.
- Base: A clean editor follows a remote save.
- Bad: A dirty check before `await` treated as proof that the draft is still clean.

### 6. Tests Required

Run `scripts/test-web-transfer-races.cjs` through `make test-web`; test delayed
success, failure, progress and changed selection. Browser-check history pages,
old-record synchronization, typing during a delayed read, and explicit reload.

### 7. Wrong vs Correct

- Wrong: assign `transferRef.current` immediately after awaiting create.
- Correct: check run identity first; discard the abandoned transfer without
  changing the new run's state.


## Scenario: Foldable Workspace Chrome And Explicit Content Selection

### 1. Scope / Trigger

Changes to workspace navigation, sidebar usage, compose ordering, editor/share
visibility, or shared status surfaces. Applies to all authenticated workspace
views and all four locales.

### 2. Signatures

- `App.tsx`: `sidebarCollapsed`, `mobileMenuOpen`,
  `navigateWorkspace(nextView)`, and `selectedPasteId`.
- Preference: `localStorage["pastebox.sidebarCollapsed"]`, with a storage-error
  fallback that keeps navigation usable.
- Shared usage: `dl.workspace-usage` inside the sidebar's `.quota-panel`, with
  four `workspaceStats` entries and an accessible storage progress bar.
- Mobile regions: `#workspace-menu` and `#workspace-tools`;
  menu button exposes `aria-controls` and `aria-expanded`.
- Layout: `.app-shell--sidebar-collapsed`, `.app-shell--menu-open`,
  `.content-grid--list-only`.

### 3. Contracts

- At widths up to 980px, the menu starts closed. Keep Logo, current-view label
  and a 44px toggle visible; fold account, navigation, quota, logout, search,
  and filters together without duplicating the controls.
- Navigation closes the menu without resetting compose text,
  title, or staged upload queues. Escape returns focus to the menu toggle;
  hidden regions must not remain tabbable. New sessions clear folded chrome
  state and selected content rather than reusing the previous user's choice.
- Above 980px, the sidebar starts expanded unless its saved preference says
  otherwise. Collapsing changes the 300px sidebar to an 84px icon rail. Keep
  navigation actions and logout usable with localized accessible names.
- Four account metrics exist only once, in the shared sidebar plan panel. Do not
  repeat storage or content counts in an extra summary line. Quota data remains
  authoritative; do not substitute filtered-list length for an available quota.
  All views start with their actual controls, without workspace introductions or
  overview disclosures. Metric cells stay flexible in a two-column grid.
  Collapsed desktop rails hide the panel; phones expose it inside the menu.
- Title, text entry and file/image staging appear before optional tags and send
  settings. Check the absolute page top, not only the overview's starting point.
- `selectedPaste` is a lookup by explicitly clicked ID, without a first-record
  fallback. Loading, refreshing, creating and publishing content must not select
  a record. With no selected record, do not render editor/share panels and use
  one full-width content column. Attachment-to-selected is also hidden until
  selection. Closing or deleting the selection must not pick another record;
  deleting an unrelated record or a failed deletion preserves the choice.
- Keep the existing remote-draft generation/selection/typing guards. Important
  feedback remains outside foldable controls, with `role="status"`.
- Ordinary `.status-line` messages keep padding, rounded borders, readable line
  height and long-text wrapping. Use flexible/minimum metric heights so
  translated details can wrap; styling must preserve message semantics.

### 4. Validation & Error Matrix

- Mobile cold entry -> menu closed, title and text/upload entry in first screen.
- Mobile menu open -> all existing account/navigation/search/quota functions
  accessible; navigation or Escape -> closed with visible keyboard focus.
- Desktop collapse then reload -> 84px icon rail retained; mobile breakpoint ->
  compact header regardless of saved desktop preference.
- Blocked browser storage -> default expanded sidebar still works.
- All six workspace views -> one sidebar usage panel and no overview/introduction.
- Empty/populated-unselected list -> no editor/share or unused grid column.
- Click/change choice -> matching editor/share shown; close -> full-width list.
- Delete selected/last record -> no panel; delete unselected -> choice preserved;
  failed delete -> selection and list retained.
- New session -> no previous content selection or expanded mobile menu.
- Longer locale labels -> no clipping or horizontal page overflow.

### 5. Good/Base/Bad Cases

- Good: One responsive navigation subtree with shared account usage, explicit
  content selection and a separate always-visible feedback surface.
- Base: Sidebar metrics remain available when opening the phone menu.
- Bad: Hiding the empty editor with CSS while keeping a blank grid column;
  removing only one of the automatic-selection paths; hiding all feedback with
  search tools; measuring first-screen usability after scrolling past navigation.

### 6. Tests Required

Run `make test-web`, including `scripts/test-web-workspace-layout.cjs` and the
existing `scripts/test-web-transfer-races.cjs` draft/upload protections. Source
checks cover initial states, navigation, storage fallback, media scoping,
accessible controls, compose ordering, explicit selection, refresh and delete
behavior. They do not replace browser geometry and interaction checks.

Browser-check all four locales at 320/375/390px from absolute scroll position
zero, all send modes and draft retention, keyboard access, desktop rail reload,
all six workspace views, single sidebar usage, and populated/empty/selected/deleted
content.
Separate local API fixtures and intercepted writes from real transfer acceptance;
admin chrome checks do not prove admin data flows or production deployment.

### 7. Wrong vs Correct

- Wrong: `pastes.find(p => p.id === selectedPasteId) ?? pastes[0]`, or automatically
  calling `setSelectedPasteId` after refresh/create/publish.
- Correct: `pastes.find(p => p.id === selectedPasteId)` with panels rendered only
  when that explicit selection exists, plus `.content-grid--list-only` otherwise.
- Wrong: a fixed-height phone statistic card or a hidden region whose controls
  remain focusable.
- Correct: flexible metric heights and real `display: none` menu behavior,
  verified with keyboard focus and long localized text.


## Scenario: Lightweight My Content Cards

### 1. Scope / Trigger

Changes to `PasteList` cards, their actions, metadata, scan labels or responsive
styles. Keep My Content (saved-content library) separate from Send Records
(transfer activity); a display-name change does not merge their APIs.

### 2. Signatures

- `PasteList`: `.paste-main`, `.paste-type-icon`, `.paste-content`, `.paste-meta`,
  `.paste-scan`, `.card-actions`, and the existing explicit `onSelect` callback.
- `attachmentScanDetail(input: Pick<Attachment, "scanStatus" | "risk">,
  locale, context)`: shared localized scan label, description, tone and permission.
- `recentPastes` display values: My content / 我的内容 / 我的內容 / Mi contenido.

### 3. Contracts

- The outer card owns the soft boundary. `.paste-main` is borderless, transparent
  and keyboard focusable with an explicit focus-visible ring and `aria-pressed`.
  Keep selection separate from pin/favorite/copy/extend/delete and tag actions.
- Text uses the FileText icon; an attachment-only all-image card uses ImageIcon;
  other attachment groups use FileUp. Name every grouped file in the existing
  file summary and keep individual download entries.
- Title, two-line preview, size, lifetime and localized scan status have distinct
  visual levels. Wrap long content without widening the page. Never display only
  an attachment count when filenames are available.
- Use the existing scan helper, including optional risk descriptions; do not
  treat unknown statuses as clean or alter owner/public download permissions.
- Actions retain localized accessible names, toggle states and 44px touch height.
  Use neutral/light treatments, soft danger colors and a distinct selected card;
  do not change global button, editable-field or admin styling to fix a card.

### 4. Validation & Error Matrix

- Text/image/files/mixed -> matching type icon and retained preview/filenames.
- Clean/pending/failed/malicious/unknown -> localized or explicit fallback label,
  original download gating and optional localized risk retained.
- Long title, non-Latin text, tags or multiple files -> no page overflow.
- Action click -> original action only, not an implicit content selection.
- Selection/close/delete -> existing full-width-list and side-panel contract.

### 5. Good/Base/Bad Cases

- Good: One soft outer boundary, small type icon, readable preview, compact
  metadata and light actions; keyboard focus remains clearly visible.
- Base: Native buttons and the existing per-file download surfaces remain intact.
- Bad: Nested black selection borders, five heavy black action buttons, raw
  `clean` in Chinese UI, or silently dropping scan risk from a narrowed input.

### 6. Tests Required

Run `make test-web`. Source tests check single usage ownership, disclosure removal,
responsive card surfaces and existing selection/draft protections. Render the
actual extracted `PasteList` with React SSR for all four locales and content types;
transpile extracted JSX with a `.tsx` filename and explicit JSX compiler mode.
Test all scan states in owner/public contexts, with and without risk metadata.
Browser checks still cover geometry, focus and actions; SSR is not browser proof.

### 7. Wrong vs Correct

- Wrong: `{paste.scanStatus}` or new scan-permission logic in a presentation card.
- Correct: `attachmentScanDetail(paste, locale, "owner")` for localized metadata,
  while real file downloads retain their own attachment-level permission checks.

## Scenario: Passwordless Share Auto-Open And Swiss Utility Visual Baseline

### 1. Scope / Trigger

- Trigger: Any frontend change touching `PublicShareScreen`, `/s/<token>` route
  handling, shared admin queue/worker diagnostics, or the global visual theme in
  `web/src/styles.css`.

### 2. Signatures

- `App` share gate state: `PublicShareGate = "loading" | "open" | "password" | "login" | "error"`
  and `autoOpenedShareToken` ref guard in `web/src/App.tsx`.
- `PublicShareScreen` props: `gate`, `token`, `password`, `error`, `unlocked`,
  and handlers (`onUnlock`, `onLogin`, `onPasswordChange`) in `web/src/App.tsx`.
- API fields: `ProviderStatus.scanner` and `RuntimePanel.worker` (`WorkerStatus`)
  in `web/src/api.ts`.
- Visual tokens: Swiss Instrument light & dark palette in `web/src/styles.css`
  (`--bg: #f4f6f8`, `--panel: #ffffff`, `--ink: #111417`, `--primary: #111417`,
  `--accent`/`--brand-teal: #0f766e`, slate-well recessed inputs `--field-bg: #eef1f4`,
  and dark mode `--bg: #0e1114`, `--panel: #161a1e`, `--field-bg: #101317`,
  `--accent`/`--brand-teal: #2dd4bf`, with zero decorative coral-violet gradients).
- Mobile header & inline select guard: keep `width: auto` on `.locale-switcher select`
  (overriding global `select { width: 100% }`), `white-space: nowrap` on `.landing-actions`
  controls, and `flex-wrap: wrap` on `.public-share-header` and mobile `.landing-nav`
  so `375px` viewports never clip locale labels or overlap brand marks.
- CSS specificity guard: keep `.list-card > div:not(.form-grid):not(.button-row)` scoped
  so admin `.form-grid` containers retain multi-column CSS Grid layout, and keep
  `.admin-search input:not([type="checkbox"]):not([type="radio"]):not([type="file"])`
  at least as specific as the global input rule so leading search icons never overlap
  input placeholders.

### 3. Contracts

- Visiting `/s/<token>` must automatically probe `client.accessShare(token, "")`
  exactly once per token (guarded by `autoOpenedShareToken` ref so React
  StrictMode does not double-consume `maxVisits`).
- Passwordless shares transition directly from `loading` to `open` without
  rendering a password input or editable raw share token input.
- Password-protected shares (`invalid_share_password`) transition to `password`
  with an auto-focused password input and submit button only — no raw token
  field and no premature error banner on the initial auto-probe; inline errors
  appear only after an explicit wrong password submission.
- Login-required shares (`login_required`) transition to `login`; expired,
  revoked, or destroyed shares transition to `error`.
- Do not render decorative AI clay illustrations (`clay-hero-ai.png`,
  `clay-footer-ai.png`) on landing, auth, public share, legal, or footer chrome.
- Admin Services and Overview must render Worker heartbeat status (with alert
  styling on `stale`/`missing`) and ClamAV scanner verification; Admin Queues
  must surface `scanJobs`, `scanFailures`, and `failedJobs` error messages with
  direct retry triggers.
- Preserve all PostCSS layout and contrast invariants checked by
  `scripts/test-web-workspace-layout.cjs`, `scripts/test-web-admin.cjs`, and
  `scripts/check-web-launch-surfaces.mjs`.

### 4. Validation & Error Matrix

- Passwordless `/s/<token>` -> single auto `accessShare(token, "")` -> `open`
  view, zero password/token inputs.
- Password-protected `/s/<token>` -> initial `401 invalid_share_password` ->
  `password` gate with empty error state -> wrong manual entry shows inline
  error.
- Login-required `/s/<token>` -> `401 login_required` -> `login` gate.
- Expired/revoked `/s/<token>` -> `error` gate with localized reason.
- Desktop (1440px) and mobile (375px) across landing, share, workspace, and
  admin -> zero horizontal page overflow (`scrollWidth <= clientWidth`).

### 5. Good/Base/Bad Cases

- Good: Recipient opens a passwordless file link and immediately sees the claim
  and clean-scan download action on a single focused card.
- Base: Password-protected links open cleanly into a single focused unlock card
  without exposing raw share tokens or duplicate footer artwork.
- Bad: Requiring a manual click on an "Open" form with a raw token input for
  every passwordless share, or calling `accessShare` twice under StrictMode.

### 6. Tests Required

- `scripts/test-web-workspace-layout.cjs`: assert zero clay image references,
  StrictMode auto-open guard, passwordless SSR render with no password/token
  inputs, and password-gate SSR render.
- Run `make test-web`, `node scripts/check-web-launch-surfaces.mjs`, and
  `make sync-static` before Go build/tests.

### 7. Wrong vs Correct

#### Wrong

```tsx
// Unconditionally forces password/token form even when no password was set.
<form onSubmit={onOpen}>
  <input value={token} onChange={...} />
  <input type="password" value={password} onChange={...} />
  <button>Open</button>
</form>
```

#### Correct

```tsx
// Auto-probe once per token on mount; render password gate only when required.
if (gate === "password") {
  return <PasswordUnlockCard error={error} onSubmit={onUnlock} />;
}
if (gate === "open" && unlocked) {
  return <UnlockedShareView share={unlocked} />;
}
```

## Scenario: Unified Workspace Search, Upload Progress Fill, Guest Turnstile, And Static Sync Hygiene

### 1. Scope / Trigger

- Trigger: Changes to workspace search/filter chrome (`#workspace-tools`), `.send-queue-bar`, `GuestWorkbench` Turnstile gating, `Billing` redemption UI, `Settings` OAuth unlinking, or `Makefile` `sync-static`.

### 2. Signatures

- `showWorkspaceSearch = view === "inbox" || view === "sends" || view === "shared"` in `web/src/App.tsx`.
- `.send-queue-bar > span, .send-queue-bar > div` (`display: block`) in `web/src/styles.css`.
- `GuestWorkbench` (`turnstileSiteKey?: string`), `redeemMembershipCode()`, and generic `unlinkOAuth(provider)` in `web/src/App.tsx`.
- `sync-static` target in `Makefile`.

### 3. Contracts

- `header.topbar#workspace-tools` renders on `inbox`, `sends`, and `shared`. `inbox` exposes both keyword search and the content-type `<select>` filter (`searchParams(query, filter, tagFilter)`); `sends` and `shared` filter client-side (`filteredSendRecords`, `filteredShares`) without re-fetching backend lists on each keystroke.
- `SendQueueList` renders `<span style={{ width }} />` inside `.send-queue-bar`; CSS must style `> span` with `display: block` so per-file upload progress is visible.
- When `guestUploads.requireTurnstile` is enabled, `GuestWorkbench` renders `<TurnstileWidget>` using `catalog.registration.turnstileSiteKey`, disables send triggers until a token is obtained, and passes `turnstileToken` on `createGuestTransfer`.
- `Billing` exposes a membership redemption code input wired to `client.redeemCode`, and `Settings` renders localized provider names and `Unlink` buttons for both Google and GitHub OAuth.
- `make sync-static` must `rm -rf internal/httpserver/static` before copying `web/dist/.` so stale hashed bundles never accumulate in `//go:embed static`.

### 4. Validation & Error Matrix

- Typing in `sends` or `shared` search -> filters records client-side and shows localized `noMatchingResults` when empty.
- Switching views -> resets `query` to `""`.
- `guestUploads.requireTurnstile == true` without token -> send button disabled until Turnstile callback supplies token.
- `make build` -> `internal/httpserver/static/assets/` contains only the current CSS and JS bundles.

### 5. Good/Base/Bad Cases

- Good: All three content views (`inbox`, `sends`, `shared`) provide search while `billing`, `settings`, and `admin` stay uncluttered.
- Base: `refreshAuthed` keeps `(query, filter, tagFilter)` parameters compatible with `scripts/test-web-workspace-layout.cjs` VM evaluation.
- Bad: Styling only `.send-queue-bar > div` while JSX renders `<span>`, or running `cp -R web/dist/. internal/httpserver/static/` without cleaning old hashed assets.

### 6. Tests Required

- `scripts/test-web-workspace-layout.cjs`: assert `showWorkspaceSearch` includes `inbox`, `sends`, and `shared`; `.send-queue-bar > span` sets `display: block`; `redeemCode`, `unlinkGithub`, and `setGuestTurnstileToken` are wired.
- Run `make test-web`, `node scripts/check-web-launch-surfaces.mjs`, and `make build`.

### 7. Wrong vs Correct

#### Wrong

```css
/* Span child stays inline with 0px height, making upload progress invisible. */
.send-queue-bar > div { height: 100%; background: var(--accent); }
```

#### Correct

```css
.send-queue-bar > span,
.send-queue-bar > div {
  display: block;
  height: 100%;
  background: var(--accent);
}
```

---

## Scenario: Multilingual Subdirectory SEO Routes, Interactive Scenario Tool Pages, And Admin SEO Panel

### 1. Scope / Trigger

- Trigger: Any frontend change touching `web/src/features/shared/routing.ts`, `web/src/i18n/seoCopy.ts`, `LandingPage.tsx`, `ScenarioSections.tsx`, `NotFoundPage.tsx`, `AdminSEOSection.tsx`, `adminDataLoader.ts`, or `adminLabels.ts`.

### 2. Signatures

- Routing helpers: `splitLocalizedPath(pathname)`, `localizedPublicPath(path, locale)`, `scenarioFromPath(pathname)`, `isKnownFrontendPath(pathname)` in `web/src/features/shared/routing.ts`.
- Scenario types: `ScenarioSlug = "home" | "send-files" | "pickup" | "clipboard" | "image-share" | "burn-after-reading" | "cli"`.
- Scenario copy & presets: `scenarioSpecFor(locale, slug)` in `web/src/i18n/seoCopy.ts` (mirrored with `internal/httpserver/seo_catalog.go`).
- Admin SEO slice: `AdminTab` includes `"seo"`, `fetchAdminTabSlice(..., "seo")` requests `adminSEOTraffic` and cached/fresh `adminManagedConfig` (at most 2 requests).

### 3. Contracts

- **4-Locale Subdirectory Sync**: English public routes live at root (`/`, `/clipboard`, `/legal/privacy`); `zh-CN`, `zh-TW`, and `es` live under `/zh-cn/...`, `/zh-tw/...`, and `/es/...`. Switching language via `AppearanceControls` on any public scenario, legal, or auth page updates the browser URL to `localizedPublicPath(currentPath, nextLocale)`. Workspace (`/app/*`) and share (`/s/<token>`) paths remain unprefixed.
- **Tool-First Scenario Pages**: Every scenario route must keep a real interactive tool (`GuestWorkbench` pre-configured via `initialMode` / `initialBurnAfterReading`, highlighted `PickupEntry`, or `CliCommandBuilder`) in the first viewport—never a marketing-only wall.
- **Bundle & AST Test Guardrails**:
  - Keep `seoCopy.ts` inside the lazy landing/scenario chunk (`ScenarioSections`); do not import `seoCopy.ts` or `legalPages.ts` into `App.tsx`, `Footers.tsx`, or `PublicShareScreen.tsx`, preserving `entryChunk + shareChunk < 350 KB`.
  - Do not declare top-level or component-local `const copy = ...` variables in files sorted alphabetically before `web/src/i18n/copy.ts` (such as `web/src/features/**`), because `scripts/test-web-workspace-layout.cjs` resolves `initializer("copy")` across concatenated source files expecting `export const copy` in `i18n/copy.ts`.
  - Inside `AdminSEOSection.tsx`, use `AdminSelect` for time-window selection, explicit `.admin-section` / `.admin-metric-grid` / `.form-grid` classes (never `repeat(auto-fit, ...)`), and `seoSourceLabel(source, t)` so raw `snake_case` source identifiers never render.

### 4. Validation & Error Matrix

- Visiting `/zh-cn/burn-after-reading` -> UI locale is `zh-CN` and `GuestWorkbench` starts with `burnAfterReading === true`.
- Visiting `/unknown-route` -> `isKnownFrontendPath` returns `false` and `App` renders `NotFoundPage` matching backend HTTP 404.
- Raw `bot_google` or `ai_search` visible in `AdminSEOSection` -> localization bug; map via `seoSourceLabel`.

### 5. Good/Base/Bad Cases

- Good: Clicking an internal workflow card navigates smoothly via `history.pushState` while exposing a crawlable `<a href="/zh-cn/clipboard">` link.
- Base: `LandingPage` with default `scenario="home"` preserves the 4 runtime-backed `landingFacts(catalog, t)` items checked by `scripts/check-web-launch-surfaces.mjs`.
- Bad: Declaring `const copy = ...` in `features/landing/*.tsx` (breaks `initializer("copy")` in `test-web-workspace-layout.cjs`) or importing `seoCopy.ts` into `Footers.tsx` (bloats `PublicShareScreen` bundle).

### 6. Tests Required

- `scripts/test-web-modular-routes-and-admin.cjs`: Assert `splitLocalizedPath`, `localizedPublicPath`, `isKnownFrontendPath`, `seo` tab data-loader slice, 4-locale SSR of all 7 scenario slugs + `NotFoundPage` + `AdminSEOSection`, and async chunk isolation.
- Run `make test-web`, `node scripts/check-web-launch-surfaces.mjs`, and `make sync-static`.

### 7. Wrong vs Correct

#### Wrong

```tsx
// In web/src/features/landing/NotFoundPage.tsx: shadows i18n/copy.ts in AST test harness!
const copy = notFoundCopyFor(locale);
```

#### Correct

```tsx
const notFoundLabels = notFoundCopyFor(locale);
```
