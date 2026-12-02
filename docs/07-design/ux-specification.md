---
id: UX-SPEC
title: UX Specification — MVP 1
status: Accepted
version: 1.1.1
owner: Product Designer
last_updated: 2026-12-02
related: [PRD-MVP1, US-MVP1, ARCH-FRONTEND]
---

# UX Specification — MVP 1

Baseline for the design phase (Phase 1). It fixes information architecture, screens,
flows, states, and design foundations. Visual design is produced as code (ADR-0014):
- **Design tokens:** [`design/tokens/tokens.json`](../../design/tokens/tokens.json)
- **Clickable prototype:** [`design/prototype/`](../../design/prototype/), run with
  `node design/serve.mjs`; see [`design/README.md`](../../design/README.md)

This document moves to `Accepted` (version 1.0.0) when the Product Owner accepts the
prototype.

## 1. Design principles

1. **Record first.** The "+ Catat" action is reachable from every screen in one tap.
   Quick entry needs at most 3 inputs: name, amount, category (date defaults to today).
2. **Calm numbers.** Targets are guidance. Over-target states use clear but non-alarming
   language ("Melebihi target Rp50.000"), never blame.
3. **Answer the weekly question at a glance:** "Berapa sisa target minggu ini?"
4. **Same words as the domain.** Labels follow the glossary's UI column.
5. **Mobile-first, thumb-friendly.** Primary actions in the bottom half; touch targets
   ≥ 44×44 px.
6. **Accessible by default.** WCAG 2.1 AA: contrast ≥ 4.5:1, focus visible, labels on
   inputs, status not conveyed by color alone.

## 2. Information architecture

```mermaid
flowchart TB
  public["Publik"] --> login["Masuk"]
  public --> register["Daftar"]
  public --> invite["Undangan (/invite#t=…)"]
  login --> forgot["Lupa kata sandi"]
  public --> reset["Atur ulang kata sandi (/reset-password#t=…)"]
  login --> onboarding["Onboarding<br/>Buat rumah tangga / Gabung"]
  onboarding --> app
  subgraph app["Aplikasi /h/{householdId}"]
    overview["Ringkasan"]
    trx["Transaksi"]
    budgets["Anggaran"]
    reports["Laporan"]
    settings["Pengaturan"]
  end
  trx --> trxNew["Catat lengkap"]
  trx --> trxDetail["Detail transaksi"]
  budgets --> budgetPeriod["Anggaran per bulan + target mingguan + riwayat"]
  reports --> weekly["Mingguan"]
  reports --> monthly["Bulanan"]
  settings --> sHousehold["Rumah tangga"]
  settings --> sMembers["Anggota & undangan"]
  settings --> sCategories["Kategori"]
  settings --> sProfile["Profil"]
  settings --> sLogout["Keluar (bottom of Pengaturan)"]
```

Navigation (MVP 1.1, M6):
- **Below 1024 px (phones and tablets):** a bottom bar with an icon and a label for each of Ringkasan,
  Transaksi, Anggaran, Laporan and Pengaturan. "+ Catat" is a round floating button at
  the bottom right, above the bar, so the header stays free of actions.
- **From 1024 px:** the same five items and a "+ Catat" button in the header.
- MVP 1.0 planned a center "+ Catat" inside the bar, Pengaturan in a header menu, and a
  desktop sidebar. The floating button keeps the bar to five equal destinations; the
  header navigation replaces the sidebar.
- **Logging out:** only at the bottom of Pengaturan. It is a separate danger button with
  the logout icon, below the list of settings, so it is not mistaken for a setting.
- **Choice fields** (category, period, timezone) use the Select molecule (design system
  §4), never the browser's native menu.

## 3. Screens

| ID | Screen | Route | Stories | Key content |
| -- | ------ | ----- | ------- | ----------- |
| S-01 | Masuk | `/login` | US-002 | email, password, link to Daftar, link "Lupa kata sandi?" |
| S-02 | Daftar | `/register` | US-001 | name, email, password; continues pending invitation if any |
| S-03 | Undangan | `/invite` | US-006 | household + inviter preview; Gabung / Masuk / Daftar |
| S-04 | Onboarding | `/onboarding` | US-003 | create household (name, timezone default Asia/Jakarta) or paste invite link |
| S-05 | Ringkasan | `/h/{id}/overview` | US-018 | week card, **pace card with one insight chart**, recent 5, week-over-week, category breakdown |
| S-06 | Form pengeluaran (sheet/dialog) | overlay on any page | US-009, US-010, US-011 | name + suggestion pills, price + suggestion pills, category dropdown, date picker (today); collapsible quantity/unit/price basis per item, extra items, description & notes; live total |
| S-07 | ~~Catat lengkap~~ | — | — | **Withdrawn 2026-11-27**: merged into S-06 so recording never leaves the page. |
| S-08 | Transaksi | `/h/{id}/transactions` | US-013 | search; period (all, this month, last month, custom from–to via calendar); category; range total; list grouped by month, then day |
| S-09 | Detail transaksi | `/h/{id}/transactions/{tid}` | US-011, US-012 | items, total, creator, edit, delete |
| S-10 | Anggaran | `/h/{id}/budgets/{period}` | US-015..017 | amount, utilization, segment list (target/actual/status), revisions |
| S-11 | Laporan mingguan | `/h/{id}/reports/weekly` | US-019 | bar chart target vs actual per week, table |
| S-12 | Laporan bulanan | `/h/{id}/reports/monthly/{period}` | US-020, US-021 | totals, category donut, weekly bars, top items |
| S-13 | Anggota & undangan | `/h/{id}/settings/members` | US-004, US-005, US-007 | members, roles, invite link, invite email, pending list |
| S-14 | Kategori | `/h/{id}/settings/categories` | US-014 | list, add, edit, archive |
| S-15 | Rumah tangga | `/h/{id}/settings/household` | US-008 | name, timezone, leave |
| S-16 | Profil | `/h/{id}/settings/profile` | US-002, US-023 | avatar (photo or initials) that is itself the photo control (M6), name, email (read-only). The avatar shows a camera overlay on hover/focus and a small camera badge for touch screens. Without a photo, a click opens the file picker; with one, a menu offers Ganti foto and Hapus foto. Logout moved to Pengaturan. |
| S-17 | Lupa kata sandi | `/forgot-password` | US-022 | email field; always the same confirmation "Jika email terdaftar, tautan sudah dikirim" |
| S-18 | Atur ulang kata sandi | `/reset-password` | US-022 | new password + confirm; invalid link → message + "Kirim ulang tautan"; success → Masuk |

### 3.1 Ringkasan (S-05) content order (mobile)

1. **Week card** — "Minggu ini (24–30 Nov)": remaining target large
   (`Sisa target Rp120.000`), progress bar actual/target, actual and target small,
   over-target state, untracked note if applicable.
2. **Pace card ("Laju pengeluaran November")** — the one insight chart (SRS-RPT-008):
   - Verdict first, as text with an icon: "Rp178.333 di atas rencana" (warning tone) or
     "… di bawah rencana" (positive tone).
   - Context line: "92,3% anggaran terpakai per hari ini, padahal bulan baru berjalan
     83% (25 dari 30 hari)".
   - Simple line chart: cumulative spending (solid brand line, light area, end dot with
     direct label) against the even pace (thin dashed neutral line). The budget is shown
     as a labeled hairline. A legend is present, there is no second axis, and each day
     has a hover tooltip.
   - Footer: remaining budget (negative → "Melebihi anggaran") and the budget amount.
   - No budget: cumulative spending only, plus the owner CTA "Atur anggaran bulan ini"
     or the member info text.
3. **Transaksi terakhir** — 5 rows, "Lihat semua".
4. **Dibanding minggu lalu** — amount and % change (↑ more spending = warning tone,
   ↓ = positive tone, with text, not color only).
5. **Kategori** — top categories bar list.

Desktop layout: week card and pace card side by side, then recent transactions next to
week-over-week and categories.

### 3.2 Form pengeluaran (S-06): one form, few steps

The form opens over the current page: a bottom sheet on mobile, a centered dialog on
desktop. It is also used for editing (from S-09).

```
┌──────────────────────────────────────┐
│ Catat pengeluaran               [×]  │
│ Nama barang [ te|              ]     │
│  (Telur)(Teh)(Teh celup)(Pertalite)→ │  ← up to 5 pills, one scrollable row
│ Harga       [Rp 28.000         ]     │
│  (Rp28.000)(Rp55.000)                │  ← up to 3 pills for this item
│  = Rp28.000                          │
│ [+ Jumlah & satuan (opsional)]       │  ← collapsed
│ Kategori [Belanja Dapur ▾] Tanggal [25/11/2026 📅] │
│ + Tambah item lain (seperti nota)    │
│ [+ Keterangan & catatan (opsional)]  │  ← collapsed
│──────────────────────────────────────│
│ Total Rp28.000            [ Simpan ] │  ← sticky footer
└──────────────────────────────────────┘
```

- **Required fields only:** name and price. Category defaults to the last one used,
  and the date defaults to today.
- **Price input:** accepts `10000`, `10.000`, `10k`, `10rb`, `1,5jt`. The default
  basis is `total`, with quantity 1 `pcs`.
- **Optional quantity and unit:** "Jumlah & satuan" reveals quantity, unit (free text
  with suggestions), and a toggle "Harga di atas adalah: Total / Harga per satuan".
- **Name suggestions:** pills appear under the name field while it is not an exact
  match. They are ordered by prefix match, then frequency, then recency.
- **Picking a name:**
  - The name is filled in.
  - For the first item, the item's usual category is preselected.
  - Focus moves to the price field.
- **Price suggestions:** pills appear while the price is empty. They show the item's
  most frequent prices, or the household's most frequent prices if the item is new.
- **Pill row:** a single line that scrolls horizontally, with no wrapping.
- **Category:** a native dropdown (`select`) instead of chips, to save space.
- **Date:** a native date input with a calendar. `max` is today, and future dates are
  rejected.
- **"Tambah item lain":** adds an item block with the same fields. Each block has
  remove, and the footer total shows the item count.
- **After save:** toast "Tersimpan · Rp28.000" with "Batalkan" for 5 seconds. The page
  behind stays where it was.

## 4. Key flows

No flow opens a separate page to record an expense.

```mermaid
flowchart LR
  A[Tap + Catat] --> B[Type name & amount] --> C[Pick category] --> D[Simpan] --> E[Toast + updated week card]
```

```mermaid
flowchart LR
  O[Owner: Anggota] --> L[Buat tautan undangan] --> C[Salin & bagikan ke WhatsApp]
  C --> R[Penerima buka tautan] --> P[Pratinjau: rumah tangga & pengundang] --> J{Sudah punya akun?}
  J -- Ya --> M[Masuk] --> G[Gabung]
  J -- Tidak --> D[Daftar] --> G
```

### 3.3 Tables (all screens)

| Element | Rule |
| ------- | ---- |
| Container | Rounded border (`radius.md`), scrolls horizontally on small screens |
| Header row | Soft brand tint: `table-head-bg` with `table-head-text` (6.88:1 light, 9.35:1 dark), semibold, `fs.xs` |
| Body rows | Zebra stripes (`table-row-alt`); hover uses `surface-muted`; 12 px cell padding |
| Numbers | Right-aligned, tabular numerals |
| Current period row | `primary-soft` background with a 3 px `primary` left accent |
| Totals (`tfoot`) | Same tint as the header |
| Status | Badges with text (Selesai, Berjalan, Akan datang, Di atas target), never color alone |

### 3.4 Header and brand

- **Mobile top bar (below 1024 px, phones and tablets, M6):**
  - The Lumbung mark (links to Ringkasan).
  - The household name with "name · role".
  - On the right, the user's avatar (links to Profil).
  - It holds no navigation and no actions: those are in the bottom bar and the floating
    "+ Catat" (§2). The bar stays at the top while scrolling.
- **Wide header (from 1024 px):** the mark plus the "Lumbung" wordmark, the household, the
  navigation, the primary "+ Catat" button and the avatar.
- **Logo assets:** `design/brand/` (see its README).

## 5. States (every data screen)

| State | Rule |
| ----- | ---- |
| Loading | Skeletons matching layout; no spinners > 300 ms without skeleton |
| Empty | Explains why + one primary action (e.g. "Belum ada transaksi. Catat pengeluaran pertama.") |
| Error | Human message from error code + "Coba lagi"; keep user input on forms |
| Partial | Untracked weeks shown as "Tidak dilacak" with info tooltip |
| Over target / budget | Warning tone + explicit amount over; never red-only |
| Read-only | Members see owner-only actions hidden, not disabled, with info where useful |

## 6. Content and formatting (id-ID)

| Item | Format |
| ---- | ------ |
| Money | `Rp24.000`; negative `−Rp100.000`; compact in charts `Rp1,7 jt` |
| Dates | `24 Nov 2026`; week `24–30 Nov`; month `November 2026` |
| Percent | `85,0%` |
| Quantity | `0,5 kg` |
| Tone | Friendly, short, informal-polite ("kamu"), no jargon. |

Copy keys live in `apps/web/src/shared/i18n/id-ID/*.json` grouped by feature.

## 7. Design foundations

Summary. The normative source is the [design system](design-system.md) (tokens in `design/tokens/tokens.json`; tiers, components, and rules there).

| Foundation | Baseline |
| ---------- | -------- |
| Typeface | Inter (or system UI) with tabular numerals for money |
| Scale | 12 / 14 / 16 / 20 / 24 / 32 px |
| Spacing | 4 px grid |
| Radius | 8 px (inputs), 12 px (cards), full (chips) |
| Color roles | `bg`, `surface`, `surface-muted`, `border`, `border-input`, `text`, `text-muted`, `primary`, `on-primary`, `primary-soft`, `primary-text`, `chart-actual`, `chart-target`, `warning-*`, `danger-*`, `info-*`, `focus-ring`. Light and dark themes are each validated for contrast (text ≥ 4.5:1, marks/borders ≥ 3:1). Category palette: 9 identity colors, always shown with the category name. |
| Brand color | Teal-green (`brand.700` #047860 in light, `brand.400` #34D3A6 in dark) |
| Elevation | 2 levels (card, sheet) |
| Motion | 150–200 ms ease-out; respects `prefers-reduced-motion` |
| Breakpoints | `sm` 640, `md` 768, `lg` 1024, `xl` 1280 |
| Components | shadcn/ui: Button, Input, Select, Sheet, Dialog, Tabs, Toast, Card, Badge, Progress, Skeleton, Collapsible; app: MoneyInput, QuantityInput, SuggestionPills, EntrySheet, DateRangeFilter, WeekCard, PaceChart, SegmentRow |
| Brand | Lumbung mark and logo in `design/brand/`; tile `brand.700`, white glyph |

## 8. Phase 1 deliverables

1. Clickable prototype of S-01..S-18 for mobile and desktop, light and dark, owner and
   member, and every state in §5. **Done 2026-11-25:** first version, awaiting review.
2. Design tokens in `design/tokens/tokens.json` with contrast ratios recorded.
   **Done 2026-11-25:** first version.
3. Hi-fi quality for S-05, S-06, S-07, S-10, S-11. These are included in the prototype
   and refined after review.
4. Usability check: record 5 real receipts with quick and detailed entry; target
   ≤ 10 s for a single-item expense.
5. Brand name chosen at the start of this phase and recorded in the vision document (OQ-05).

## Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.1.1 | 2026-12-02 | Tablets (768–1023 px) use the phone shell too: bottom bar and floating "+ Catat" below 1024 px, header navigation from 1024 px (Product Owner). Page content layout unchanged. |
| 1.1.0 | 2026-12-01 | MVP 1.1 (M6, Product Owner feedback): bottom bar with icons for all five destinations, floating "+ Catat" on phones, header navigation on wide screens instead of the sidebar, logout only at the bottom of Pengaturan, photo edited from the avatar on S-16, Select molecule for choice fields. |
| 1.0.0 | 2026-11-29 | Accepted by the Product Owner; Phase 1 closed. |
| 0.13.0 | 2026-11-27 | Profile photo (S-16, avatar everywhere); design system extracted to design-system.md; Design System page in prototype. |
| 0.12.0 | 2026-11-27 | Phase 1 review: pace insight chart on S-05; S-07 withdrawn and merged into S-06 (one form, optional sections, suggestions, category dropdown, date picker); S-08 custom date range and month grouping; table and header styling; Lumbung logo. |
