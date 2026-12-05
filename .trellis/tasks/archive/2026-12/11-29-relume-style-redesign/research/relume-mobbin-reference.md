# Relume Visual Reference (Mobbin Research)

## Source Screens Examined via Mobbin MCP

### Web App / Dashboard & Settings (`search_screens`, platform: `web`)
- [Relume — Your Team Settings](https://mobbin.com/screens/03c79daf-135c-49f9-996f-cddddac364aa?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Warm alabaster/stone full-bleed canvas (`#EFECE8` / `#F1EFEA`), transparent left settings navigation column with subtle stone pill active state (`#E3E0D9`), pure white floating settings sheet (`#FFFFFF`) with crisp internal hairline dividers, warm-stone filled inputs (`#F0EEEB`), solid obsidian primary CTA (`+ Invite Members` in `#161616`), soft peach status pill (`Invite sent`), warm-stone role dropdown trigger.
- [Relume — Account Profile Settings](https://mobbin.com/screens/05b25404-0cb3-450f-b70d-49b2af7811da?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Filled warm-stone inputs inside pure white sheet that switch to white with sharp border on focus; hairline horizontal rules separating Profile, Email, and Password groups.
- [Relume — Team Member Context Menu](https://mobbin.com/screens/15588c38-fd2c-4805-a477-883cf95d1ac5?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Pure white floating popover menu with crisp thin border, tight radius, generous option row padding.
- [Relume — Share Project Modal & Dropdown](https://mobbin.com/screens/06b0869d-0597-4f57-a52e-8248ef1c19f6?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp) & [Relume — Share Access Dropdown](https://mobbin.com/screens/e5929a0e-34d3-4853-a581-d3572b33b089?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Centered pure white modal on warm stone canvas, obsidian primary `Copy link` CTA, floating obsidian toast (`Copied to clipboard`), clean checkmark dropdown.
- [Relume — Page Templates / Library Dashboard](https://mobbin.com/screens/07cae3ff-c541-4173-8605-3ca3ac90a8a4?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Full-bleed warm-stone canvas (`#F1EFEA`), seamless left sidebar on the same warm-stone surface with warm-stone active pill, recessed warm-stone search bar in header, signature Electric Violet `#6248FF` primary `+ New Project` button, pure white template cards with crisp hairline borders.
- [Relume — Recent Projects Dashboard](https://mobbin.com/screens/cbe95afd-f726-4b6f-a9e5-ee3c130d80b7?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp) & [Relume — Recent Projects with Project Card](https://mobbin.com/screens/8d2dd836-86bf-4b3a-ab5d-7a78b12af667?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Clean left navigation rail, recessed top search, horizontal white notification banners, floating white project cards on warm stone canvas.
- [Relume — Log In](https://mobbin.com/screens/f209919b-2d74-4493-b11c-8e37fe1e469d?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Centered pure white card (`16px` radius) on warm stone canvas, Relume cube mark above, warm-stone filled inputs, full-width obsidian `#161616` primary submit button.

### Marketing / Landing Page Sections (`search_sections`)
- [Relume — Pricing Hero & Plans](https://mobbin.com/sites/sections/cfebceaa-e3dd-4748-bf7e-500b09e8d862?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Warm alabaster canvas, crisp top navigation with `Log in` text button and obsidian `Start for free` button, tight geometric display headline, Free tier card in warm putty (`#EAE7E1`), standard paid cards in pure white (`#FFFFFF`), featured Pro card framed by Relume's coral-to-violet gradient border (`#F07152 → #C952B8 → #6248FF`).
- [Relume — Community & Social Proof](https://mobbin.com/sites/sections/bcec75a5-2791-4b27-af4e-2352f88e9da3?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Warm stone surface, obsidian + Electric Violet `#6248FF` (`Launch →`) dual CTA pairing, crisp white masonry cards.
- [Relume — Dark Showcase Band](https://mobbin.com/sites/sections/d98a6f2d-d400-4fe6-bd5b-91ff3fdf9383?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Deep obsidian `#141414` rounded container (`16px`) on warm stone canvas, crisp white display heading, muted warm gray copy, crisp white primary CTA button + dark outlined secondary CTA.
- [Relume — Figma Library Hero & Feature Showcase](https://mobbin.com/sites/sections/c260e1b1-4175-4aae-b8a5-398e88822ce1?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp) & [Relume — Library Feature Split](https://mobbin.com/sites/sections/9e11ec8a-14f7-4c9e-b5f7-5af207bd9996?utm_source=antigravity&utm_medium=ai-assistant&utm_source_platform=mcp): Editorial split cards on `#FFFFFF` over `#F1EFEA`, crisp geometric grotesk typography, high-contrast black/white hierarchy.

## Extracted Design Tokens

| Token | Value | Role |
|---|---|---|
| `--bg` | `#f1efea` | Full-bleed warm alabaster/stone page & workspace canvas |
| `--panel` / `--surface-card` | `#ffffff` | Pure white floating card & sheet surface |
| `--surface-subtle` | `#e9e6e0` | Recessed stone fill (search bar, segmented track, muted plan card) |
| `--surface-hover` | `#e2dfd8` | Hover & active sidebar navigation pill |
| `--ink-strong` | `#111111` | Display headlines, active values, primary labels |
| `--ink` | `#161616` | Body text & crisp controls |
| `--muted` | `#5e5c57` | Secondary text, helper labels |
| `--subtle` | `#84817a` | Captions, placeholders, metadata |
| `--line` | `#e4e1db` | Hairline warm-stone card borders & internal dividers |
| `--line-strong` | `#cfcbc3` | Interactive control borders |
| `--primary` | `#161616` | Primary obsidian CTA button |
| `--primary-hover` | `#2b2a27` | Primary obsidian hover |
| `--accent` / `--brand-teal` | `#6248ff` | Relume Electric Violet accent (focus ring, selection border, signature action) |
| `--accent-hover` | `#4f35e8` | Electric Violet hover |
| `--accent-soft` | `#f2efff` | Subtle lavender tint |
| `--accent-border` | `#cdc2ff` | Subtle lavender hairline |
| `--field-bg` | `#f4f2ee` | Warm-stone recessed editable input surface inside white cards |
| `--field-border` | `#dedad2` | Crisp input boundary against white cards |
| `--relume-gradient` | `linear-gradient(135deg, #f07152 0%, #c952b8 48%, #6248ff 100%)` | Restrained signature Relume coral-to-violet border/mark accent |
