---
id: UX-SPEC-MVP2
title: UX Specification — MVP 2 additions
status: Accepted
version: 1.2.1
owner: Product Designer
last_updated: 2026-12-03
related: [UX-SPEC, PRD-MVP2, SRS-MVP2, US-MVP2, DESIGN-SYSTEM]
---

# UX Specification — MVP 2 additions

Adds the MVP 2 screens and changes to the [UX specification](ux-specification.md)
(MVP 1.1). Everything there still applies: principles, header and navigation, tables,
states, formatting, foundations. When MVP 2 is implemented, its sections are merged
into the main UX specification and this file is withdrawn.

Prototype: `design/prototype` (`node design/serve.mjs`), screens S-06 (text mode), S-16
(Telegram), S-19 and S-20.

## 1. Principles for MVP 2

1. **The form stays first.** The S-06 form is unchanged and remains the default. Text
   entry is one tap away, never in the way (P1).
2. **Show what was understood, ask only about doubts.** A draft is shown in the same
   item list as the form. Only uncertain fields are marked; everything else looks like a
   normal, editable item.
3. **One fix at a time.** Each issue sits on the field it concerns, with the fix next
   to it (choice pills, a picker, or the field itself). A banner at the top only counts
   them ("2 hal perlu dicek").
4. **Nothing is saved behind the user's back on the web.** The web always ends with
   **Simpan** (SRS-WEB-003). Chat saves at once only when nothing is uncertain (D2-12).
5. **Every number is the server's.** Draft totals come from `parseEntry`; edits preview
   with the same BR-002 rules and the server recomputes on save.

## 2. Information architecture changes

| Where | Change |
| ----- | ------ |
| S-06 entry sheet | Mode switch at the top: **Formulir** · **Tulis atau tempel**. |
| S-08 Transaksi | **Impor** button next to the filters (all members). |
| S-16 Profil | New card **Telegram**: link, status, unlink, weekly recap on/off. |
| S-19 Impor | New page `/h/{id}/transactions/import`, three steps. |
| S-20 Bot | Not an app screen: the catalogue of bot messages, reviewed in the prototype as a chat preview. |
| S-06, S-08, S-09, S-12 | Price change badge on items (FR-23, §3.5). |

The bottom bar and header navigation are unchanged (five destinations).

## 3. Screens

| ID | Screen | Route | Stories | Key content |
| -- | ------ | ----- | ------- | ----------- |
| S-06 | Form pengeluaran — mode **Tulis atau tempel** | overlay | US-026, US-027 | text area, examples, **Format tabel Lumbung** help with copyable AI prompt, **Baca**; then the draft in the normal item list with issues on fields |
| S-16 | Profil — card **Telegram** | `/h/{id}/settings/profile` | US-024, US-025, US-036 | not linked / code shown (link, QR, countdown) / linked (name, date, Putuskan) / unavailable; Rekap mingguan Nyala/Mati |
| S-19 | Impor | `/h/{id}/transactions/import` | US-032..US-034 | step 1 source (file or paste, default date), step 2 columns, step 3 check (groups, issues, totals, duplicate warning), **Simpan semua** |
| S-20 | Bot Telegram (message catalogue) | — | US-025, US-028..US-031, US-035, US-036 | every reply type with its exact Indonesian copy and buttons |

### 3.1 S-06 — Tulis atau tempel

```
┌──────────────────────────────────────┐
│ Catat pengeluaran               [×]  │
│ [ Formulir | Tulis atau tempel ]     │  ← seg control, remembers the last mode
│ ┌──────────────────────────────────┐ │
│ │ ayam setengah kilo 24k           │ │  ← textarea, 6 rows, grows to 12
│ │ telur 2kg @28k                   │ │
│ └──────────────────────────────────┘ │
│ Contoh: teh 10k, gula 15k · bakso    │
│ 25k kemarin · #makan                 │
│ ▸ Format tabel Lumbung (untuk struk) │  ← collapsible help
│──────────────────────────────────────│
│                           [ Baca ]   │
└──────────────────────────────────────┘
```

- **Baca** sends the text to `parseEntry` and switches to the **draft view**: the
  normal form (item blocks, category, date, notes) filled with the draft. The text stays
  available under "Lihat teks asli" so nothing typed is lost.
- **Banner** above the items: "Terbaca 2 item · Rp80.000" when clean, or
  "2 hal perlu dicek" (warning tone) with links that jump to each issue.
- **Issues on fields** (BR-021), each with text and an icon, never color alone:

  | Issue | Shown as |
  | ----- | -------- |
  | `ambiguous_amount` (several amounts) | pills with each amount as the line total |
  | `missing_amount` | the price field empty and marked "Harga belum ada" |
  | `missing_name` | the name field empty and marked |
  | `ambiguous_unit` | quantity section opened, unit field marked, pills from common units (kg, g, pcs) |
  | `unknown_category` / `missing_category` | category select marked, the closest names as pills |
  | `future_date`, `ambiguous_date` | date field marked; for two dates, both as pills |
  | `ambiguous_discount` | the item marked with the discount amount and "Diskon lebih besar dari harga barang" |
  | `unparsed_line` | a row "Baris tidak terbaca: `???`" with **Jadikan item** and **Abaikan** |
  | `columns_guessed` | a small column mapper above the items (same control as S-19 step 2) |
  | `total_mismatch` (warning) | banner "Struk Rp19.000 · tercatat Rp17.000 · selisih Rp2.000" |
  | `possible_duplicate` (warning) | banner "Mungkin dobel dengan Teh Rp10.000 di tanggal yang sama." with **Lihat** linking to it; in the chat, a line under the recorded reply (M11.4) |

- **Notes** (not issues) appear as small muted text under the item: "diskon Rp2.000",
  "kategori dari riwayat", "kategori terakhir dipakai".
- **Simpan** is disabled while blocking issues remain; its helper text says how many.
- **Format tabel Lumbung** help shows the column order
  `nama | jumlah | satuan | harga | total` (optional `kategori | tanggal`), one example,
  and a **Salin prompt** button with this text for the user's own AI tool:

  > Ubah foto struk ini menjadi tabel Markdown dengan kolom: nama | jumlah | satuan |
  > harga | total. Satu baris per barang. Angka ditulis tanpa "Rp". Diskon ditulis
  > sebagai baris sendiri "DISKON" dengan angka negatif di kolom total, tepat di bawah
  > barangnya. Tambahkan baris "TOTAL" berisi total struk di akhir. Jangan tambahkan
  > teks lain.

- A pasted WhatsApp export with several messages: the panel shows "Ini ekspor chat dengan N
  pesan." and **Buka di Impor**, which opens S-19 with the text in step 1 (BR-030 rule 3);
  nothing is loaded into the form. Changing the text removes the notice.
- More than 100 items: "Lebih dari 100 item." with the same **Buka di Impor** link
  carrying the text.

### 3.2 S-16 — Telegram card

| State | Content |
| ----- | ------- |
| Not linked | Title **Telegram**, one line "Catat pengeluaran lewat chat, misalnya `teh 10k`.", button **Hubungkan Telegram**. |
| Code shown | The deep link as a button **Buka Telegram** (opens `t.me/<bot>?start=…`), a QR code of the same link (for opening Profil on a laptop; ADR-0030), "Berlaku 9:59 lagi" as a live countdown (never above 10:00, whatever the device clock), **Buat kode baru**; after expiry "Kode sudah tidak berlaku" with **Buat kode baru**. When the link completes, the card switches to Linked without reload (poll every 3 s while shown, stop after expiry). |
| Linked | Telegram name or `@username`, "Terhubung sejak 2 Des 2026", **Putuskan** (confirm dialog). Below: **Rekap mingguan** with a Nyala/Mati segmented control and the line "Setiap Senin pukul 07.00" (added with the recap, M10). |
| Unavailable | The card is not shown (SRS-CHN-011). |
| Error | Rate limit: "Terlalu sering, coba lagi nanti" under the button. |

### 3.3 S-19 — Impor

Three steps on one page with a step indicator ("1 Sumber · 2 Kolom · 3 Periksa"). On
desktop the preview table uses the full content width; on phones each group is a card.

1. **Sumber**
   - **Pilih file** (CSV or XLSX, ≤ 1 MB) or a text area **Tempel dari spreadsheet**.
   - XLSX with several sheets: a select **Lembar**.
   - **Tanggal untuk baris tanpa tanggal** (default today).
   - Errors in place: too large, too many rows, unreadable ("Simpan ulang sebagai XLSX
     atau CSV").
2. **Kolom**
   - One row per source column: header (or "Kolom C"), three sample values, and a select
     with Nama barang · Jumlah · Satuan · Harga satuan · Total · Kategori · Tanggal ·
     Keterangan · Toko · No. nota · Abaikan.
   - Detected mappings are preselected; at least Nama barang and one price column are
     required to continue.
3. **Periksa**
   - Summary line: "38 baris → 12 transaksi · Rp1.245.500 · 2 baris perlu dicek".
   - Duplicate warning (SRS-IMP-008) at the top when the content was imported before.
   - Groups by date (newest first), each showing date, store/description, category,
     items, total. Rows with issues show them like S-06, with **Lewati** per row.
   - **Gabung dengan atas** / **Pisahkan** per group (same date only).
   - Sticky footer: total and **Simpan semua** (disabled while blocking issues remain
     in rows that are not skipped).
   - After saving: toast "12 transaksi diimpor" and the user lands on Transaksi filtered
     to the imported date range.
   - Fixing in place (M8.3): an item issue offers an input for its column (price: Total if
     mapped, else Harga satuan; name; date; an unreadable cell such as `#N/A` names its
     column) and **Terapkan**; a group without a category offers a category picker for the
     whole group. An issue with no column to fix says "Lewati baris ini atau perbaiki di
     file lalu impor lagi." Skipped rows are listed below the groups with **Pakai**.
   - **Pisahkan** shows on a group with more than one row: it undoes the joins that formed
     it, else makes one transaction per row. **Gabung dengan atas** shows when the group
     above has the same date.
   - A WhatsApp export skips step 2 and goes from step 1 to step 3 (one group per message);
     its groups can be skipped and given a category, not joined or split.
   - Phones: the sticky footer sits above the bottom navigation and keeps clear of the
     **+ Catat** button; the total stays in the summary line.
   - Errors in step 1: too large, too many rows or columns, unreadable ("Simpan ulang
     sebagai XLSX atau CSV"), not UTF-8, no rows; an expired import (24 h) returns to
     step 1.

### 3.4 S-20 — Bot messages (catalogue)

Tone: short, friendly, "kamu"; money `Rp24.000`; dates `2 Des 2026`. Buttons are
Telegram inline buttons.

| Situation | Message (example) | Buttons |
| --------- | ----------------- | ------- |
| Recorded | "✅ Tercatat · 2 item · **Rp80.000**⏎ayam 0,5 kg Rp24.000⏎telur 2 kg × Rp28.000 = Rp56.000⏎Belanja Dapur · 2 Des 2026" | Batalkan |
| Recorded with notes | as above plus "ℹ️ kategori terakhir dipakai — balas `kategori …` untuk mengubah" | Batalkan |
| Recorded with price changes | as above plus "📈 Le Mineral naik Rp1.000 (Rp25.000 → Rp26.000)⏎📉 telur turun Rp2.000 (Rp28.000 → Rp26.000)" | Batalkan |
| Read as thousands | as above plus "ℹ️ kangkung dibaca Rp10.000" | Batalkan |
| Needs a fix | "Hampir selesai, ada yang perlu dicek:⏎• teh: Rp10 atau Rp10.000?⏎Balas dengan perbaikannya." | Rp10 · Rp10.000 · Buang |
| Fixed, saved | edits the question message into the Recorded message | Batalkan |
| Cancelled | edits the message: "↩️ Dibatalkan: teh Rp10.000" | — |
| Corrected | "✏️ Diubah · teh Rp12.000 · total Rp27.000" | Batalkan |
| Answer | "Minggu ini (30 Nov – 6 Des)⏎Target Rp583.333 · terpakai Rp65.000⏎**Sisa Rp518.333** · Sesuai rencana" | — |
| Not understood | "Belum bisa jawab itu. Coba: `sisa minggu ini`, `hari ini habis berapa`, `teh 10k`." | — |
| Weekly recap | "📊 Rekap 30 Nov – 6 Des⏎Terpakai Rp512.000 dari target Rp583.333 (sisa Rp71.333)⏎Terbanyak: Belanja Dapur Rp240.000, Makan & Minum Rp150.000, Transportasi Rp60.000⏎Harga naik: Le Mineral +Rp1.000, Telur +Rp2.000⏎Target minggu ini: Rp470.000" | — |
| Not linked | "Hubungkan dulu akun Telegram kamu: buka Lumbung → Profil → Hubungkan Telegram." | — |
| Linked | "Terhubung ke **Keluarga Ani** sebagai Budi. Coba kirim `teh 10k`." | — |
| Photo / file | "Aku baru bisa baca teks. Untuk struk, ubah foto jadi tabel (lihat Format tabel Lumbung di aplikasi) lalu kirim teksnya." | — |
| Group chat | "Lumbung hanya bisa dipakai di chat pribadi." | — |
| Too fast | "Terlalu cepat, tunggu sebentar ya." | — |

Emoji are decorative and never the only carrier of meaning; each message starts with
words that state the outcome.

### 3.5 Price change badge (FR-23, BR-031)

```
Teh Pucuk            ↑1k   Rp7.000      ← S-08 row: badge next to the amount
Belanja Pasar     ↓2k +1   Rp80.000     ← several changed items: largest first, "+N"
```

| Element | Rule |
| ------- | ---- |
| Form | Small badge (`badge` size, `t-caption`): arrow + compact amount (`↑1k`, `↓500`, `↑1,5k`, `↑1,2jt`). |
| Tone | Rise: warning tone (`badge-warn`). Drop: positive tone (`badge-ok`). The arrow and the words in the tooltip carry the meaning, never color alone. |
| Details | Tooltip on hover and keyboard focus (the badge is focusable, `aria-describedby`): "Naik Rp1.000 dari Rp25.000 (12 Nov)". Touch: tap shows the same text. |
| Accessible name | "Harga naik Rp1.000" / "Harga turun Rp2.000". |
| Where | S-06 draft (under the price field, with the note), S-08 rows, S-09 items, S-12 section "Harga berubah bulan ini" (three columns so it fits 390 px: Barang with "per unit", Harga "Rp25.000 → Rp26.000", Selisih with the badge), chat reply and weekly recap (text, §3.4). |
| None | No badge when there is no previous purchase in the same unit, or no change. |

## 4. States

MVP 1 §5 applies. Additions:

| State | Rule |
| ----- | ---- |
| Parsing | **Baca** shows a spinner inside the button ≤ 300 ms; longer → skeleton item blocks. |
| Draft with issues | Banner count + per-field issues; Simpan disabled with the count. |
| Import large file | Step 3 skeleton rows while the preview is built (≤ 2 s, SRS-IMP-010). |
| Chat unavailable | Telegram card hidden; no other trace in the UI. |

## 5. New components

| Component | Layer | Notes |
| --------- | ----- | ----- |
| ModeSwitch | molecule | Existing `seg` control with two options; keyboard arrows move between them. |
| IssueNote | molecule | Icon + text under a field, warning or danger tone, links to the fix. |
| ChoicePills | molecule | Existing `pill` row used for fixes (amount readings, categories, units, dates). |
| DraftBanner | molecule | Existing `notice` with a count and jump links. |
| ColumnMapper | organism | Table of source columns with sample values and a select each. |
| ImportGroupCard | organism | One group of rows: header (date, store, category), item rows with issues, merge/split. |
| Stepper | molecule | Three numbered steps with text labels; current step marked by text and weight, not color only. |
| TelegramCard | organism | The S-16 card states of §3.2, including the QR code. |
| PriceChangeBadge | atom | §3.5: arrow + compact amount in a `badge`, warning (rise) or positive (drop) tone, focusable with a tooltip. |

The QR code is drawn in the browser from the deep link. The library is chosen in the
frontend implementation (tech radar: Assess) and gets a tech-radar row then.

## 6. Accessibility

- Issues are announced with the field (`aria-describedby`) and counted in the banner;
  the banner links move focus to the field.
- The import preview table has a caption with the summary line; group merge/split
  buttons name the group ("Gabung grup 30 Nov · Indomaret dengan atas").
- The countdown is not announced every second; only "Kode kedaluwarsa" is announced.
- Choice pills are buttons with full text ("Pakai Rp10.000").

## Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.2.1 | 2026-12-03 | M9.3: S-16 countdown wording and expiry, QR library; recap control arrives with M10. |
| 1.2.0 | 2026-12-03 | M8.3: S-06 hands a multi-message export or more than 100 items to S-19; S-19 fix-in-place, split/join, WhatsApp path, phone footer, errors. |
| 1.1.1 | 2026-12-03 | Interim handling of a multi-message WhatsApp export until S-19 (M7.3). |
| 1.1.0 | 2026-12-03 | Price change badge (§3.5, FR-23); bot copy for price changes and numbers read as thousands; bare numbers no longer an issue (D2-13). |
| 1.0.0 | 2026-12-02 | Accepted by the Product Owner. |
| 0.1.0 | 2026-12-02 | First draft: S-06 text mode, S-16 Telegram card, S-19 Impor, S-20 bot catalogue, new components. |
