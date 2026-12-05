# Relume Style Redesign for Homepage and Admin

## Goal

Restyle PasteBox's homepage (`/`) and backend workspace / admin console (`/app` + Admin Console), along with shared auth and public share surfaces for visual cohesion, into the Relume design language researched on Mobbin (`research/relume-mobbin-reference.md`).

## Requirements

1. **Relume Visual Design System**:
   - Warm alabaster/stone full-bleed canvas (`#f1efea`) replacing the cold blue-slate (`#eef2f6`).
   - Pure white (`#ffffff`) floating sheets and cards with crisp warm-stone hairline borders (`#e4e1db`) and subtle architectural shadows.
   - Crisp obsidian charcoal (`#161616`) primary ink & primary CTAs paired selectively with Relume Electric Violet (`#6248ff`) accents and restrained coral-to-violet gradient highlights (`#f07152 → #c952b8 → #6248ff`).
   - Relume-style warm-stone filled editable inputs (`#f4f2ee` + `#dedad2` border) on white cards transitioning to pure white (`#ffffff`) with violet focus rings.
   - Tight architectural radii (`6px` / `8px` / `12px` / `16px`) and crisp geometric grotesk display typography.

2. **Homepage (`/`)**:
   - Translucent warm-stone sticky navigation bar with Relume-inspired obsidian-and-prismatic brand mark, ghost login, solid obsidian register / Electric Violet workspace launch button.
   - Editorial hero with bold tight-tracked headline, quiet white bordered eyebrow badge, obsidian + crisp white CTA pair, floating white Pickup Entry card, crisp 2x2 architectural fact tiles, and Relume wireframe-inspector-styled Guest Workbench with Electric Violet send action.
   - Clean white bento cards for workflow steps and features.
   - Relume-inspired Pricing grid: warm putty Free card (`#eae7e1`), crisp white Plus card, and coral-to-violet gradient-bordered Pro card.
   - Deep obsidian (`#141414`) dark showcase CTA band with crisp white primary button.

3. **Workspace & Admin Console (`/app` & Admin)**:
   - Seamless warm-stone sidebar (`#f1efea`) with subtle right hairline and warm-stone active nav pills (`#e3e0d9`) + `#6248ff` active icon accents; floating pure white quota panel with compact 2x2 warm-stone metrics and violet progress bar.
   - Recessed warm-stone topbar search input transitioning to pure white on focus.
   - Admin Console refactored visually to eliminate nested box-in-box clutter: borderless warm-stone `.admin-panel` canvas, floating left `.admin-tabs` column matching Relume's Account/Team settings layout, crisp editorial `.admin-page-heading`, pure white floating `.admin-section` / `.metric` / `.admin-audit-section` sheets with internal hairline dividers, Relume-styled `AdminSelect` triggers and floating popover menus, and crisp audit table styling.

4. **Strict Preservation & Verification**:
   - Preserve all PasteBox copy, four locales (`en`, `zh-CN`, `zh-TW`, `es`), routes, API contracts, accessibility, and automated layout/admin tests (`make test-web`, `node scripts/check-web-launch-surfaces.mjs`, `make sync-static`, `make test-api`).
   - Visually verify before & after screenshots across desktop (`1440px`), non-fullscreen (`1024px`), and mobile (`375px`) viewports with zero horizontal overflow.
