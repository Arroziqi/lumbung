---
id: DESIGN-SYSTEM
title: Lumbung Design System
status: Accepted
version: 1.5.0
owner: Product Designer
last_updated: 2026-12-06
related: [UX-SPEC, ADR-0014]
---

# Lumbung Design System

How Lumbung's UI is built so every screen looks and behaves the same. The design
system is code-first (ADR-0014):

- **Token source:** [`design/tokens/tokens.json`](../../design/tokens/tokens.json)
- **Generated CSS:** `design/prototype/styles/tokens.css` (prototype) and `apps/web/src/shared/ui/tokens.css` (web: `--lb-` prefix + Tailwind `@theme`), both built with `node design/tokens/build.mjs`
- **Component CSS:** `design/prototype/styles/*.css`, one file per atomic layer
- **Living style guide:** prototype route `#/design-system`, run with `node design/serve.mjs`

## 1. Principles

1. **One source of values.** Every color, size, weight, shadow, radius, border width,
   and duration comes from a token. No literal values in components.
2. **Three token tiers:** core → semantic → component (see §2).
3. **Atomic composition:** atoms → molecules → organisms → templates → pages (see §5).
4. **Accessible by construction.**
   - Contrast is recorded on the token.
   - Status is never shown by color alone.
   - Touch targets are at least 44 px.
   - Focus is always visible.
5. **Themes swap semantic values only.** Components never know which theme is active.

## 2. Token tiers

```mermaid
flowchart LR
  core["Core<br/>raw values<br/>color.brand.700 = #047860<br/>space.4 = 16px"] --> semantic["Semantic<br/>meaning, themed<br/>color.primary → brand.700 (light) / brand.400 (dark)<br/>type.body.size → font.size.300"]
  semantic --> component["Component<br/>per-component decisions<br/>control.border-color → color.border-strong<br/>button.height-md → size.44"]
  component --> css["CSS<br/>atoms / molecules / organisms"]
  semantic --> css
```

| Tier | Contains | Themed? | Who may use it |
| ---- | -------- | ------- | -------------- |
| Core | Palettes (neutral, brand, amber, red, blue, category); font family, size scale, weights, line heights, tracking; space (4 px grid); radius; border widths; sizes; durations; easing; opacity | No | Semantic and component tokens. In CSS, only the dimension scales (space, size, radius, border width) may be used directly. **Core colors must never be used in components.** |
| Semantic | `color.*` roles, `shadow.1–3`, `type.*` text styles, `layout.*`, `border.*` (default/focus/accent), `motion.*`, `icon.*` | `color` and `shadow` have light and dark values | All CSS |
| Component | `control.*` (input/select/date/textarea), `button.*`, `pill.*`, `badge.*`, `card.*`, `avatar.*`, `table.*`, `sheet.*`, `nav.*`, `chart.*`, `progress.*` | Inherit from semantic | The matching component's CSS |

### 2.1 Naming

- The CSS variable is the token path without its tier or theme, joined with `-`:
  - `core.color.brand.700` → `--color-brand-700`
  - `semantic.light.color.primary` → `--color-primary`
  - `semantic.type.body.size` → `--type-body-size`
  - `component.control.border-color` → `--control-border-color`
- Use kebab-case. Semantic names describe the role (`text-muted`, `danger-soft`), never
  the look (`gray-600`, `light-red`).
- Component tokens are named `<component>-<property>[-<state>]`, for example
  `control-border-color-focus`.

### 2.2 Changing tokens

1. Edit `tokens.json`. Put a new value in core, then reference it from semantic or
   component.
2. Record contrast in `$extensions.contrast` for every text or mark color, in each theme.
3. Run `node design/tokens/build.mjs`.
4. Check `#/design-system` in both themes.
5. Bump `meta.version`: MAJOR for renamed or removed tokens, MINOR for added ones,
   PATCH for value tweaks.

## 3. Foundations

### 3.1 Color roles

| Role | Light | Dark | Use |
| ---- | ----- | ---- | --- |
| `bg` | neutral.50 | neutral.950 | Page background |
| `surface` | neutral.0 | neutral.900 | Cards, sheets, bars |
| `surface-muted` | neutral.100 | neutral.800 | Hover, chips, tracks, disabled control fill |
| `surface-sunken` | neutral.75 | neutral.850 | Zebra rows |
| `border` | neutral.200 | neutral.700 | Decorative borders and dividers |
| `border-strong` | neutral.450 (3.71:1) | neutral.500 (3.33:1) | Boundaries of form controls and secondary buttons |
| `text` / `text-muted` | 17.07:1 / 6.73:1 | 15.91:1 / 6.57:1 | Body / secondary text |
| `primary`, `on-primary` | brand.700 / white (5.44:1) | brand.400 / neutral.950 (9.83:1) | Primary actions |
| `primary-soft`, `primary-text` | brand.50 / brand.700 | brand.950 / brand.400 | Selected states, positive status |
| `income-soft`, `income-text` (MVP 3) | brand.50 / brand.700 | brand.950 / brand.400 | Income amounts with a "+" sign; same values as `primary-*`, so the sign and the word carry the meaning |
| `tint`, `tint-text` | brand.75 / brand.800 (6.88:1) | brand.925 / brand.300 (9.35:1) | Table headers, month headers |
| `warning-*`, `danger-*`, `info-*` | soft background + text ≥ 4.5:1 | same | Status only, always with text or an icon |
| `focus-ring` | blue.600 | blue.300 | Focus outline and focused control border |
| `chart-actual`, `chart-reference`, `chart-target` | brand.600, neutral.600, neutral.900 | brand.500, neutral.400, neutral.50 | Charts |
| `on-accent` | white | white | Glyphs on category and brand marks |
| `category.*` | 9 identity colors, ≥ 3:1 on both surfaces | same | Category dot and icon tile, always shown with the name |

### 3.2 Typography

Use the text-style classes (`.t-*`), never raw sizes.

- **Mobile-first.** `size` applies below 1024 px and `size-desktop` from 1024 px. The
  token build emits the switch, so components never handle it themselves.
- **Weights stay soft.** Headings and money figures use 600; labels use 500; 700 is not
  used for text.
- **No uppercase.** Text is never transformed to uppercase.

| Style | Mobile size / desktop size · line height · weight | Used for |
| ----- | ------------------------------------------------- | -------- |
| `display` | 28 / 32 · 1.2 · 600, tracking −0.015em | Hero money figures (remaining target) |
| `title` | 22 / 24 · 1.2 · 600 | Page title on desktop, auth headings |
| `heading` | 18 / 20 · 1.35 · 600 | Page title on mobile, sheet title, insight line |
| `lead` | 16 / 18 · 1.35 · 600 | Names, empty-state titles |
| `body` | 15 / 16 · 1.55 · 400 | Body text |
| `body-sm` | 13 / 14 · 1.45 · 400 | Secondary text, table cells |
| `label` | 13 / 14 · 1.35 · 500 | Form labels, links, card titles |
| `caption` | 12 / 12 · 1.45 · 400 | Help text, meta, chart labels |
| `overline` | 12 / 12 · 1.35 · 500, +0.01em | Day group headers (sentence case) |
| `micro` | 11 / 11 · 1.35 · 500 | Bottom-nav labels, chart axes, small avatar initials |

Fixed exceptions:
- **Form controls** stay at 16 px on every size, because smaller text makes iOS zoom in
  on focus.
- **Buttons** stay at 14 px / 600 for tap clarity (`component.button.font-*`).

Numbers always use `font-variant-numeric: tabular-nums` (`.num`).

### 3.3 Space, size, radius, border, elevation, motion

| Scale | Values | Rules |
| ----- | ------ | ----- |
| Space | 4, 8, 12, 16, 20, 24, 32, 40, 48 | 4 px grid. Layout gaps: xs 4, sm 8, md 12, lg 16, xl 24. Page padding 16 on mobile, 32 on desktop. |
| Size | 16, 20, 24, 28, 32, 36, 44, 48, 52, 64, 72 | Controls 44 (sm 36), pills 32, icons 16/20/24, avatars 28/36/72, FAB 52, bottom nav 64 |
| Radius | xs 6, sm 8, md 12, lg 20, full | sm: controls and buttons · md: cards, tables · lg: sheets · full: pills, badges, avatars |
| Border width | 1 (default), 2 (focus), 3 (accent) | Every border is 1 px. Focus ring 2 px with 2 px offset. Current-row and selection bars 3 px. Chart strokes: grid 1, reference 1.5, data 2.5. |
| Elevation | shadow.1 card · shadow.2 FAB/toast/tooltip · shadow.3 sheet/dialog | No other shadows |
| Motion | fast 150 ms, base 200 ms, ease-out | Both become 0 under `prefers-reduced-motion` |

## 4. Form controls

All form controls share one base (`component.control`), so they look and behave the same:

| Property | Value |
| -------- | ----- |
| Height | 44 px (textarea min 88 px) |
| Padding x | 12 px (+ adornment width for prefixed inputs such as `Rp` or the search icon) |
| Radius | 8 px |
| Border | 1 px `border-strong` (≥ 3:1) |
| Text | 16 px on every size (prevents iOS zoom); placeholder `text-muted` |

| State | Treatment |
| ----- | --------- |
| Hover | Border becomes `text-muted` |
| Focus | Border becomes `focus-ring`, plus a 2 px ring at 30% |
| Invalid | Border becomes `danger-text`, with an `.error-text` caption below |
| Disabled | Fill becomes `surface-muted`, text `text-muted`, cursor not-allowed |

| Control | Notes |
| ------- | ----- |
| `.input` | Text, number, email, search, date |
| Select (molecule) | M6. The trigger uses the control base with a chevron icon. Its list is a popover: `surface`, `border`, `shadow-2`, radius md, options at least 44 px high. The highlighted option is `primary-soft` / `primary-text`; the chosen option is semibold with a check icon. Built on Radix Select (ADR-0010), which handles keyboard and screen readers. Inside a modal dialog the list opens within the dialog. The browser's native `<select>` menu is not used in the app. Web: `shared/ui/select.tsx`. |
| Date | `.input[type=date]`, using the native calendar; `max` = today for expense dates |
| `.textarea` | Same tokens, taller |
| Field (molecule) | Label (`label`) → control → help (`caption`, muted) or error (`caption`, danger). The gap is 8 px. Fields in a form are 16 px apart. |

## 5. Component inventory (atomic)

CSS file per layer: `base.css` → `atoms.css` → `molecules.css` → `organisms.css` →
`templates.css`. `review.css` is prototype-only.

### 5.1 Atoms

| Atom | Class | Variants / states | Key tokens |
| ---- | ----- | ----------------- | ---------- |
| Button | `.btn` | `-primary`, `-secondary`, `-ghost`, `-ghost-danger`, `-danger`, `-sm`, `-block`, `:disabled` | `button-*`, `type-label-*` |
| Icon button | `.icon-btn` | hover | `layout-touch-target` |
| Icon | `Icon` (web `shared/ui/icon.tsx`) | `sm` 16, `md` 20, `lg` 24; stroke 1.8, `currentColor`, decorative (`aria-hidden`) | `icon-*`; geometry from `design/prototype/js/icons.js` |
| Link | `.link` | hover underline | `color-primary-text` |
| Input / Select / Textarea | `.input`, `.select`, `.textarea` | hover, focus, invalid, disabled | `control-*` |
| Label · Help · Error | `.label`, `.help`, `.error-text` | — | `type-label`, `type-caption` |
| Pill (suggestion) | `.pill` | hover | `pill-*` |
| Badge (status) | `.badge` | default, `-ok`, `-info`, `-warn`, `-danger` | `badge-*`, status colors |
| Avatar | `.avatar` | `-sm` 28, md 36, `-lg` 72; photo or initials | `avatar-size-*` |
| Category mark | `.dot`, `.cat-icon` | `-lg`, `-neutral` | `color-category-*`, `on-accent` |
| Progress | `.progress` | `.warn` | `progress-height`, `chart-actual` |
| Skeleton | `.skel` | `-line`, `-block` | `surface-muted`, `border` |
| Logo | `.logo-mark` | 32 / 36 / 40 / 48 | `design/brand/` |
| Price change badge (MVP 2) | `.badge.price-badge` + `badge-warn` (rise) / `badge-ok` (drop) | Arrow + compact amount; focusable; tooltip from `data-tip` on hover and focus-visible (UX spec MVP 2 §3.5) | `badge-*`, `text`/`text-inverse` tooltip |

### 5.2 Molecules

| Molecule | Class | Composition |
| -------- | ----- | ----------- |
| Field | `.field` | label + control + help/error |
| Prefixed input | `.input-prefix` | adornment (`Rp` or an icon) + input |
| Suggestion row | `.pills` | pills on one horizontally scrollable line (max 5 names / 3 prices) |
| Segmented control | `.seg` | buttons with `aria-pressed` |
| Collapsible | `details.more` | summary with +/− and "(opsional)" + fields |
| List row | `.list-row` | leading mark/avatar + title/meta + trailing amount/action |
| Key–value | `.kv` | term + value (optionally with an avatar) |
| Stat pair | `.week-figures` | two caption/value pairs |
| Notice | `.notice-info` / `-warn` / `-danger` | icon + message |
| Empty state | `.empty` | icon + title + text + one action |
| Insight | `.insight.ok` / `.warn` | icon + verdict text |
| Change | `.change.up` / `.down` | arrow + amount + % |
| Legend · Tooltip | `.legend`, `.tooltip` | chart helpers |
| Bar row | `.hbar-row` | label + value + track |
| Group headers | `.day-head`, `.month-head` | overline / tinted label with totals |
| Mode switch (MVP 2) | `.seg.seg-block` | Segmented control at full width with 44 px buttons (Formulir · Tulis atau tempel) |
| Issue note (MVP 2) | `.issue-note` | Alert icon + text in warning tone + fix pills (`.pills` of `.pill`); `.issue-inline` for compact rows |
| Stepper (MVP 2) | `.stepper` | Numbered steps; the current one is bold and underlined with a filled number, not color only |
| Code (MVP 2) | `code`, `.code-block` | `font-family-mono` on `surface-muted` |
| Insight card (MVP 3) | `.insight-card` | info icon + title + numbers line + suggestion + **Sembunyikan**; wraps below 14 rem |
| Tick list (MVP 3) | `.tick-list` | checkbox + label (struck through when done) + estimate/actual + "Tidak perlu"; 44 px rows |
| Times marks (MVP 3) | `.times` | ✅❌❌ with a text alternative "1 dari 3 dibeli" |
| Day card (MVP 3) | `.day-card` | a day's meals as `.kv` rows with its cost; today outlined in `primary` |

### 5.3 Organisms

| Organism | Where |
| -------- | ----- |
| Card (`.card`, `.card-head`) | Every content block |
| Week card · Pace card (with chart) | S-05 |
| Data table (`table.data`): tinted header, zebra rows, current-row accent, tinted footer | S-09, S-10, S-11, S-12 |
| Charts (weekly bars + target tick; pace line + reference) | S-05, S-11 |
| Entry sheet (`.sheet.sheet-form`, sticky `.sheet-foot`) | S-06 |
| Confirm sheet · Budget sheet · Category sheet | S-09, S-10, S-14 |
| Top bar: below 1024 px it holds mark, household, avatar; from 1024 px it adds the navigation and "+ Catat" (M6) | All app pages |
| Bottom nav (five icon + label items, `nav-bottom-height`, current item `primary-text` semibold) · Floating "+ Catat" (`nav-fab-size`, bottom right above the bar, `shadow-2`) | App shell below 1024 px (M6) |
| Settings list (icon, label, chevron) + separate danger "Keluar" button with the logout icon | Pengaturan (M6) |
| Toast (with Batalkan) | Global |
| Auth card | S-01–S-04, S-17, S-18 |
| Profile header: avatar-lg is the photo control (camera overlay on hover/focus, camera badge, menu Ganti foto / Hapus foto) + name | S-16 (M6) |
| Telegram card (`.tg-code`, `.qr-placeholder` until the QR library is chosen) | S-16 (MVP 2) |
| Import group card (`.import-group`, skipped rows struck through) · sticky action bar (`.sticky-foot`) | S-19 (MVP 2) |
| Chat preview (`.chat-log`, `.bubble-me`, `.bubble-bot`, `.bubble-actions`) — prototype only, reviews bot copy | S-20 (MVP 2) |
| Week grid (`table.data.week-grid`, days × meals with row and column headers) from 1024 px; day cards below | S-23 (MVP 3) |
| Navigation (MVP 3, OQ-29): bottom bar Ringkasan · Transaksi · Dapur · Anggaran · Laporan; Pengaturan from the avatar | App shell |

### 5.4 Templates

- **App shell:**
  - Prototype: sidebar from 1024 px up, or top bar + bottom nav below. It uses
    container queries on the app frame.
  - Web app (M6): below 1024 px (phones and tablets) a top bar, the bottom nav and the
    floating "+ Catat"; from 1024 px a header with the navigation.
  - Content leaves room at the bottom for the bar and the button.
  - Toasts sit above the bar and the floating button.
- **Auth layout:** centered card.
- **Overlay:** bottom sheet below 1024 px, dialog at 1024 px and above.

## 6. Rules for contributors (human or AI)

1. Before adding a style, look for an existing token, text style, utility, or component.
2. **No inline styles** except data-driven values: bar widths, chart geometry, category
   colors from data, skeleton heights.
3. **No raw colors, font sizes, shadows, or radii** in component CSS. Spacing uses the
   space scale. Status uses status roles plus text.
4. A new component starts as the smallest atom or molecule that works. Promote it to an
   organism only when it has its own layout.
5. Every interactive component defines hover, focus-visible, disabled, and (for
   controls) invalid states, and appears on the `#/design-system` page.
6. Verify both themes and both viewports, and run the overflow scan in `design/README.md`.
7. Utilities (`.u-*`, `.t-*`, layout primitives) are for composition. If you combine the
   same set of utilities more than twice, make it a component class.

## 7. Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.5.0 | 2026-12-06 | MVP 3 (M12.0): income color roles (tokens 2.3.0, aliases of primary), insight card, tick list, times marks, day card, week grid; navigation with Dapur. |
| 1.4.0 | 2026-12-03 | Price change badge atom (FR-23). |
| 1.3.0 | 2026-12-02 | MVP 2 draft components: mode switch, issue note, stepper, code, Telegram card, import group card, chat preview; core token `font.family.mono` (tokens 2.2.0). |
| 1.2.1 | 2026-12-02 | App shell breakpoint moved from 768 to 1024 px: tablets get the bottom nav and floating "+ Catat". |
| 1.2.0 | 2026-12-01 | MVP 1.1 (M6): Select molecule replaces the native select; Icon atom in the web app; bottom nav + floating "+ Catat" below 768 px; settings list with a separate danger logout; avatar as the photo control on S-16. |
| 1.1.0 | 2026-11-29 | Mobile-first type scale (smaller, softer weights, no uppercase), `micro` style, button font tokens. |
| 1.0.0 | 2026-11-27 | First version: three-tier tokens, build script, atomic CSS layers, form control base, component inventory, style-guide page. |
