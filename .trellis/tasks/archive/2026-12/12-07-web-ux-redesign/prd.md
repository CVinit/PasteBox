# Web UX & UI Redesign — Swiss Instrument Utility

## Goal

Reshape PasteBox's web interface across Landing (`/`), Workspace (`/app/*`), Public Share (`/s/<token>`), and Auth (`/login`, `/register`) into a **practical, clean, and aesthetic** utility experience — putting immediate Send & Pickup workflows front and center, eliminating form/card clutter, fixing share interaction rough edges, and establishing a cohesive Swiss Instrument visual identity in both light and dark modes across all 4 locales.

## Requirements

1. **Swiss Instrument Visual System (`web/src/styles.css`)**
   * Replace the Relume warm-alabaster + electric-violet (`#6248ff`) + coral-violet gradient palette with a crisp cool-neutral paper & slate palette accented by **Courier Pine (`#0F766E` light / `#2DD4BF` dark)**:
     * Light: `--bg: #F4F6F8` (Instrument Paper), `--panel: #FFFFFF` (Sheet White), `--field-bg: #EEF1F4` (Recessed Well), `--ink: #111417` (Carbon Ink), `--line: #DCE1E7` (Hairline Rule), `--accent` / `--brand-teal: #0F766E`.
     * Dark (`:root[data-theme="dark"]`): `--bg: #0E1114`, `--panel: #161A1E`, recessed `--field-bg`, `--ink: #F1F5F9`, `--line: #262C34`, `--accent` / `--brand-teal: #2DD4BF`.
   * Remove coral-to-violet `--relume-gradient` rims, fake macOS window dots (`.clipboard-window-bar`), decorative `Sparkles` icons on utility buttons, and overused `.eyebrow` dot-pills on utility panels.
   * Use `tabular-nums` and monospace treatments intentionally for pickup codes, byte quotas, and countdowns; keep left-aligned typography (`< 72ch` prose measure).
   * Keep Admin (`/app/admin`) layout and component structure intact while inheriting the updated token palette cleanly.

2. **Tool-First Landing Page (`/` — `LandingPage.tsx`, `GuestWorkbench.tsx`, `PickupEntry.tsx`)**
   * **Hero Split (Receive + Send on screen 1)**:
     * Left column: concise left-aligned product headline + subtitle, **prominent `PickupEntry` card** (monospace-friendly code/link input + immediate Open button), subtle secondary sign-in/register links (no competing giant hero CTA pair), and the 4 live `landingFacts(catalog, t)` rendered as a clean tabular strip.
     * Right column: clean `GuestWorkbench` transfer station without fake window dots, clear File / Text / Image mode tabs, recessed dropzone/editor, collapsible send settings summary, and clear capacity counter + primary Send button.
   * **Below the fold**: Replace the verbose `01/02/03` step strip + multi-card marketing bloat + giant bottom CTA banner with one compact 3-column capability strip and the conditional Pricing grid (`showPricing`), followed by `PublicFooter`.

3. **Streamlined Send Settings & Workspace Composer (`TransferControls.tsx`, `WorkspaceView.tsx`)**
   * **Collapsible `SendSettingsFields`**: Show a compact summary bar by default (displaying active expiry, claim slots, and active protection badges like Password / Burn-after-reading) with a toggle button to expand/collapse the full settings grid and explanatory hints. Auto-expand or highlight when custom security flags are active.
   * **Unified Workspace Composer (`/app/inbox`)**:
     * Replace the tall eyebrow + `<h1>` + privacy badge header with a compact single-line toolbar (`SendModeTabs` + subtle private indicator).
     * Preserve required DOM ordering (`title-input`, `textarea`, `drop-zone` preceding `composer-controls` and `SendSettingsFields`).
     * In `text` mode, present **Save private** (`createPaste`) and **Send share link** (`sendTextDraft`) side by side in a unified bottom action bar so users clearly choose between private library storage and public link sharing.

4. **Clean Content Cards, Share Management & Copy Feedback (`PasteList.tsx`, `ShareBox.tsx`, `SendRecordsPanel.tsx`, `WorkspaceView.tsx`)**
   * **`PasteList` cards**: Visually quiet the 5 action buttons into compact icon-first controls (keeping `>= 44px` touch targets, `aria-label`, `title`, and screen-reader accessible labels) with immediate `Check` icon feedback when copying text.
   * **`ShareBox` (`/app/inbox` detail pane)**: Add explicit field labels for `maxVisits` and `maxDownloads` (`0 = unlimited` hint instead of unlabeled `0` inputs), group optional share limits cleanly, and replace raw `<code>{token}</code>` with a clean copyable share URL + `ShareDeliveryExtras`.
   * **`/app/shared` & `/app/sends`**: Add 1-click Copy Link (with copied state feedback) and QR toggle on `/app/shared` cards; demote `Report` to a subtle ghost action; add copied feedback on `SendRecordsPanel` copy buttons.

5. **Focused Public Share (`/s/<token>`) & Auth (`/login`, `/register`)**
   * **`PublicShareScreen.tsx`**: Prioritize the shared title, metadata, claim action, and actual text/file payload first; move secondary `ShareDeliveryExtras` (QR / system share) into a clean footer/header action strip rather than above the content body; add immediate copied state feedback to the Copy button.
   * **`AuthScreen.tsx`**: Streamline the 2-column layout by replacing the noisy 3-stat marketing card stack on the left with a calm, focused brand & capability summary; place OAuth buttons in a clean 2-column row with a divider; refine forgot-password into a clean inline action.

## Acceptance Criteria

* [x] Light and dark themes apply the Swiss Instrument palette (`#F4F6F8` / `#0E1114` canvas, `#0F766E` / `#2DD4BF` accent) with zero purple/coral gradient leftovers and accessible contrast on all form controls (`--field-bg`, `--field-border`).
* [x] `/` displays both the `GuestWorkbench` (send) and `PickupEntry` (receive) prominently in the first viewport without fake window chrome or `01/02/03` filler cards, while preserving `landingFacts(catalog, t)` (`<= 4` items) and `UsageBoundaryNotice`.
* [x] `SendSettingsFields` defaults to a compact summary disclosure on both `/` and `/app/inbox`, expanding cleanly with `aria-expanded` and keyboard accessibility, reducing initial composer height by ~35%+.
* [x] `/app/inbox` text mode places Private Save and Share Send actions in a clear unified action row; `ShareBox` labels visit/download limits explicitly and hides raw token strings; `/app/shared` provides 1-click link copy + QR toggle.
* [x] Copy buttons across `PasteList`, `PublicShareScreen`, `SendShareResult`, `SendRecordsPanel`, and `/app/shared` provide immediate visual "Copied" confirmation.
* [x] All 4 locales (`en`, `zh-CN`, `zh-TW`, `es`) have complete translations for any new/updated UI labels without raw keys or English fallbacks leaking.
* [x] `make test-web` and `node scripts/check-web-launch-surfaces.mjs` pass 100%; desktop (`1440px`) and mobile (`375px`) layouts have zero horizontal overflow (`scrollWidth <= clientWidth`).

## Definition of Done

* Automated web test suites (`make test-web`) updated/added and green
* Launch surface verification (`node scripts/check-web-launch-surfaces.mjs`) green
* Embedded static assets synced (`make sync-static`) and verified
* Frontend spec docs (`.trellis/spec/frontend/quality-guidelines.md` & `component-guidelines.md`) updated to reflect the Swiss Instrument palette and collapsible send settings contract

## Technical Approach

### Design Token & Layout Blueprint (`frontend-design` two-pass plan)

* **Palette**:
  * `Instrument Paper`: `#F4F6F8` (light bg) / `#0E1114` (dark bg)
  * `Sheet White`: `#FFFFFF` (light panel) / `#161A1E` (dark panel)
  * `Recessed Well`: `#EEF1F4` (light input) / `#101317` (dark input)
  * `Carbon Ink`: `#111417` (light ink & primary CTA) / `#F1F5F9` (dark ink)
  * `Courier Pine`: `#0F766E` (light `--accent` & `--brand-teal`) / `#2DD4BF` (dark accent)
  * `Hairline Rule`: `#DCE1E7` (light border) / `#262C34` (dark border)
* **ASCII Wireframes**:
  ```text
  Landing (/) — Desktop 1440px (Left-aligned, Tool-First Split)
  +-----------------------------------------------------------------------+
  | [PasteBox]                           [Features] [Pricing] [Lang][Dark][Sign in] |
  +-----------------------------------------------------------------------+
  | Fast private text & file drops.      | [File] [Text] [Image]          |
  | One link or pickup code, scanned.    | +----------------------------+ |
  |                                      | | Drop files or click...     | |
  | +----------------------------------+ | +----------------------------+ |
  | | Have a pickup code or link?      | | [Settings: 24h, 1 slot  v ]    |
  | | [ 8-CHAR CODE / URL   ] [ Open ] | | 0 B / 10 MB     [ Send files ] |
  | +----------------------------------+ +--------------------------------+
  | 10 MB cap | 24h | 10 MB/file | No signup  | Need an inbox? Create account  |
  +-----------------------------------------------------------------------+
  | [ End-to-end scan gate ]  [ Burn & slot limits ]  [ Multi-device box ]|
  +-----------------------------------------------------------------------+

  Workspace (/app/inbox) — Compact Composer + Full-Width Content List
  +------------------+----------------------------------------------------+
  | PasteBox         | [ Search...                          ] [ All   v ] |
  | [Inbox]          | +------------------------------------------------+ |
  | [Sends]          | | [Text] [File] [Image]              Private box | |
  | [Shares]         | | [ Title (optional)                           ] | |
  | [Billing]        | | [ Paste text, code, or markdown...           ] | |
  | [Settings]       | | [ Tags (0/5) ]  [ Share options: 24h, 1 slot ] | |
  |                  | |                 [ Save private ] [ Send link ] | |
  | Plan & Quota     | +------------------------------------------------+ |
  | [Dark] [Logout]  | My content (12 active)                             |
  |                  | [Icon] Title / 2-line preview / meta    [Actions]  |
  +------------------+----------------------------------------------------+
  ```
* **Self-Critique Revisions Applied**:
  1. Removed `01 / 02 / 03` numbered cards and `.eyebrow` dot pills (template tells) in favor of structural hairline borders and clean typographic hierarchy.
  2. Kept DOM order inside `.composer` (`title-input` -> `textarea`/`drop-zone` -> `composer-controls` -> `SendSettingsFields` -> unified `.button-row`) so `test-web-workspace-layout.cjs` invariants hold naturally while moving the `Create record` trigger down into the unified action bar or aligning both actions cleanly.

## Decision (ADR-lite)

* **Context**: PasteBox grew rich capabilities (transfers, pickup codes, QR, rich preview, 4 locales, dark mode, admin console), but marketing landing patterns and always-open settings forms made everyday sending/receiving visually heavy.
* **Decision**: Adopt a **Swiss Instrument** design language (`#F4F6F8` + `#0F766E` Courier Pine), make `/` a Receive + Send split utility hero, collapse advanced send settings behind a live summary bar, clarify private-save vs share-send actions, and polish card/share/copy micro-interactions without altering backend APIs or Admin layout architecture.
* **Consequences**: Dramatically faster first-screen utility and calmer visual hierarchy; requires updating 2 CSS token assertions in `scripts/test-web-phase4-ux.cjs` / `.trellis/spec/frontend/` where Relume dark `#151412` or violet comments were referenced.

## Out of Scope

* Backend Go API changes or database schema changes.
* Structural layout changes to `AdminConsole` (`/app/admin`).

## Technical Notes

* Key files to update:
  * `web/src/styles.css`
  * `web/src/features/landing/LandingPage.tsx`, `web/src/features/landing/GuestWorkbench.tsx`
  * `web/src/features/shared/TransferControls.tsx`, `web/src/features/shared/AppearanceControls.tsx`
  * `web/src/features/workspace/WorkspaceView.tsx`, `web/src/features/workspace/PasteList.tsx`, `web/src/features/workspace/ShareBox.tsx`, `web/src/features/workspace/SendRecordsPanel.tsx`
  * `web/src/features/share/PublicShareScreen.tsx`, `web/src/features/share/PickupEntry.tsx`
  * `web/src/features/auth/AuthScreen.tsx`
  * `web/src/i18n/copy.ts`, `web/src/i18n/baseCopy.ts`, `web/src/i18n/phase4Copy.ts`, `web/src/i18n/transferCopy.ts`, `web/src/i18n/landingCopy.ts`
  * `scripts/test-web-phase4-ux.cjs`, `scripts/test-web-workspace-layout.cjs`, `.trellis/spec/frontend/quality-guidelines.md`, `.trellis/spec/frontend/component-guidelines.md`
