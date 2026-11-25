---
id: UX-SPEC
title: UX Specification — MVP 1
status: Draft
version: 0.10.0
owner: Product Designer
last_updated: 2026-11-25
related: [PRD-MVP1, US-MVP1, ARCH-FRONTEND]
---

# UX Specification — MVP 1

Baseline for the design phase (Phase 1). It fixes information architecture, screens,
flows, states, and design foundations. Visual design (wireframes, tokens values,
components in Figma) is produced in Phase 1 and linked here; this document then
moves to `Accepted` (version 1.0.0).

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
  settings --> sProfile["Profil & keluar"]
```

Navigation: mobile bottom bar (Ringkasan, Transaksi, **+ Catat** (center), Anggaran,
Laporan) with Pengaturan in the header menu; desktop left sidebar with the same items
and a persistent "+ Catat" button.

## 3. Screens

| ID | Screen | Route | Stories | Key content |
| -- | ------ | ----- | ------- | ----------- |
| S-01 | Masuk | `/login` | US-002 | email, password, link to Daftar, link "Lupa kata sandi?" |
| S-02 | Daftar | `/register` | US-001 | name, email, password; continues pending invitation if any |
| S-03 | Undangan | `/invite` | US-006 | household + inviter preview; Gabung / Masuk / Daftar |
| S-04 | Onboarding | `/onboarding` | US-003 | create household (name, timezone default Asia/Jakarta) or paste invite link |
| S-05 | Ringkasan | `/h/{id}/overview` | US-018 | week card, month card, week-over-week, category breakdown, recent 5 |
| S-06 | Catat cepat (sheet) | overlay | US-009 | name, amount, category chips, date (today), "Catat lengkap" switch |
| S-07 | Catat lengkap | `/h/{id}/transactions/new` | US-010 | date, category, description, item rows, live total, notes |
| S-08 | Transaksi | `/h/{id}/transactions` | US-013 | search, filters, list grouped by day with day totals |
| S-09 | Detail transaksi | `/h/{id}/transactions/{tid}` | US-011, US-012 | items, total, creator, edit, delete |
| S-10 | Anggaran | `/h/{id}/budgets/{period}` | US-015..017 | amount, utilization, segment list (target/actual/status), revisions |
| S-11 | Laporan mingguan | `/h/{id}/reports/weekly` | US-019 | bar chart target vs actual per week, table |
| S-12 | Laporan bulanan | `/h/{id}/reports/monthly/{period}` | US-020, US-021 | totals, category donut, weekly bars, top items |
| S-13 | Anggota & undangan | `/h/{id}/settings/members` | US-004, US-005, US-007 | members, roles, invite link, invite email, pending list |
| S-14 | Kategori | `/h/{id}/settings/categories` | US-014 | list, add, edit, archive |
| S-15 | Rumah tangga | `/h/{id}/settings/household` | US-008 | name, timezone, leave |
| S-16 | Profil | `/h/{id}/settings/profile` | US-002 | name, email, logout |
| S-17 | Lupa kata sandi | `/forgot-password` | US-022 | email field; always the same confirmation "Jika email terdaftar, tautan sudah dikirim" |
| S-18 | Atur ulang kata sandi | `/reset-password` | US-022 | new password + confirm; invalid link → message + "Kirim ulang tautan"; success → Masuk |

### 3.1 Ringkasan (S-05) content order (mobile)

1. **Week card** — "Minggu ini (24–30 Nov)": remaining target large
   (`Sisa target Rp120.000`), progress bar actual/target, actual and target small,
   over-target state, untracked note if applicable.
2. **Month card** — budget, spent, remaining (negative → "Melebihi anggaran"),
   utilization %. No budget: owner CTA "Atur anggaran bulan ini"; member info text.
3. **Dibanding minggu lalu** — amount and % change (↑ more spending = warning tone,
   ↓ = positive tone, with text, not color only).
4. **Kategori** — top categories bar list.
5. **Transaksi terakhir** — 5 rows, "Lihat semua".

### 3.2 Catat cepat (S-06)

```
┌──────────────────────────────┐
│ Catat pengeluaran       [×]  │
│ Nama barang  [ Teh         ] │
│ Harga        [ 10k         ] │  → "Rp10.000"
│ Kategori  (Makan&Minum)(Dapur)(Transport)(…) │
│ Tanggal   [Hari ini ▾]       │
│ ▸ Jumlah & satuan (opsional) │
│ [ Catat lengkap ]  [ Simpan ]│
└──────────────────────────────┘
```

- Amount field accepts `10000`, `10.000`, `10k`, `10rb`, `1,5jt`.
- The amount is the line total (price basis `total`); quantity defaults to 1 `pcs`.
- Category chips remember the last used category (per device).
- After save: toast "Tersimpan · Rp10.000" with "Batalkan" (deletes it) for 5 s;
  sheet stays open with fields cleared for the next item when "Simpan & tambah" is used.

### 3.3 Catat lengkap (S-07)

Item row: name · quantity (+ unit select with free text) · price mode toggle
("Harga satuan" / "Total") · price · computed subtotal. Add row button, remove row,
keyboard flow (Enter → next field/row). Sticky footer: live total + Simpan.

## 4. Key flows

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

## 7. Design foundations (to be finalized in Phase 1)

| Foundation | Baseline |
| ---------- | -------- |
| Typeface | Inter (or system UI) with tabular numerals for money |
| Scale | 12 / 14 / 16 / 20 / 24 / 32 px |
| Spacing | 4 px grid |
| Radius | 8 px (inputs), 12 px (cards), full (chips) |
| Color roles | `primary`, `surface`, `muted`, `success`, `warning`, `danger`, `info`, category palette (9) — light and dark themes |
| Elevation | 2 levels (card, sheet) |
| Motion | 150–200 ms ease-out; respects `prefers-reduced-motion` |
| Breakpoints | `sm` 640, `md` 768, `lg` 1024, `xl` 1280 |
| Components | shadcn/ui: Button, Input, Select, Sheet, Dialog, Tabs, Toast, Card, Badge, Progress, Skeleton; app: MoneyInput, QuantityInput, CategoryChip, WeekCard, SegmentRow |

## 8. Phase 1 deliverables

1. Low-fi wireframes for S-01..S-16 (mobile + desktop).
2. Design tokens (colors, type, spacing) as Tailwind theme + Figma variables.
3. Hi-fi for S-05, S-06, S-07, S-10, S-11.
4. Usability check: record 5 real receipts with quick and detailed entry; target
   ≤ 10 s for a single-item expense.
5. Brand name chosen at the start of this phase and recorded in the vision document (OQ-05).
