---
id: UX-SPEC-MVP3
title: UX Specification — MVP 3 additions
status: Accepted
version: 1.1.0
owner: Product Designer
last_updated: 2026-12-17
related: [UX-SPEC, UX-SPEC-MVP2, PRD-MVP3, SRS-MVP3, US-MVP3, DESIGN-SYSTEM]
---

# UX Specification — MVP 3 additions

Adds the MVP 3 screens and changes to the [UX specification](ux-specification.md)
(MVP 1.1) and the [MVP 2 additions](ux-specification-mvp2.md). Everything there still
applies. Prototype screens are added in `design/prototype` before implementation
(delivery plan MVP 3, M12.0).

## 1. Principles for MVP 3

1. **Explain every number.** A forecast or finding shows the numbers it used, one tap
   away ("Dari mana angka ini?"). No unexplained score.
2. **Findings are few and dismissible.** At most 3 on Ringkasan; each has one suggestion
   and **Sembunyikan**.
3. **Plans are drafts, money is records.** Meals and shopping never create transactions;
   recorded purchases tick them (BR-037).
4. **Income is not spending.** Income uses its own color token (`income`, success tone)
   and a "+" sign everywhere it appears next to spending.
5. **Chat first for reminders.** Profil shows the switches; nothing is pushed elsewhere.

## 2. Information architecture changes

| Where | Change |
| ----- | ------ |
| S-06 entry sheet | Type switch **Pengeluaran** · **Pemasukan** above the form; income has amount, date, income category, note. |
| S-06 entry sheet (expense) | Mode switch gains **Foto** next to **Form** and **Tulis** (US-050, §3.3). |
| S-05 Ringkasan | New cards: **Pemasukan & sisa** (income, spending, sisa, rate), **Perkiraan akhir periode**, **Temuan** (≤ 3). |
| S-08 Transaksi | Income rows with "+" and the income tone; filter **Jenis**: Semua · Pengeluaran · Pemasukan. |
| S-11/S-12 Laporan | New tab **Tren** (S-21). Period labels by range when the start day is not 1. |
| S-14 Kategori | Tabs **Pengeluaran** · **Pemasukan**. |
| S-15 Rumah tangga | **Periode anggaran**: start day 1–28, pending change and transition notice (S-22). |
| S-16 Profil | Card **Pengingat** (S-26) next to Telegram; shown only when linked. |
| New destination **Dapur** | Tabs **Menu** (S-23), **Resep** (S-24), **Belanja** (S-25). |

Navigation (OQ-29, Product Owner 2026-12-06): six destinations do not fit the five-item
bottom bar. The bar becomes Ringkasan, Transaksi, Dapur, Anggaran, Laporan; **Pengaturan** moves to the
avatar menu in the header (as MVP 1.0 once planned). From 1024 px the header shows all
six.

## 3. Screens

| ID | Screen | Route | Stories | Key content |
| -- | ------ | ----- | ------- | ----------- |
| S-21 | Laporan — Tren | `/h/{id}/reports/trends` | US-042 | bar chart of spending per period (12), average line, table; category picker; item price trend from an item's detail |
| S-22 | Periode anggaran | `/h/{id}/settings/household` (section) | US-040 | start day select 1–28; "Berlaku mulai {date}"; transition notice with the suggested budget; cancel a pending change |
| S-23 | Dapur — Menu | `/h/{id}/kitchen/menu` | US-046 | week view Mon–Sun × sarapan / makan siang / makan malam; add dish (recipe + servings or free text); day cost; **Salin ke minggu depan**; **Buat daftar belanja** |
| S-24 | Dapur — Resep | `/h/{id}/kitchen/recipes` | US-045 | list with search; form: name, porsi, ingredients (name, qty, unit, with history suggestions), notes; estimated cost with "harga belum ada" lines |
| S-25 | Dapur — Belanja | `/h/{id}/kitchen/shopping` | US-047, US-048 | tabs **Daftar** (lists: range, shopping date, lines by section with tick, estimate vs actual) and **Rencana bulanan** (items: planned, times as ✅❌❌, expected vs actual price, section and total sums) |
| S-26 | Profil — card **Pengingat** | `/h/{id}/settings/profile` | US-049 | switches: Menu hari ini (time), Belanja, Target minggu terlampaui, Anggaran periode terlampaui; Rekap mingguan stays in the Telegram card |
| S-20 | Bot messages (catalogue, additions) | — | US-039, US-041, US-043, US-044, US-046, US-049 | income recorded and question; sisa uang; perkiraan; saran; menu hari ini; belanja; reminders; `/pengingat` |

### 3.1 S-05 cards

- **Pemasukan & sisa**: "Pemasukan Rp7.500.000 · Pengeluaran Rp1.950.000 · Sisa
  Rp5.550.000 (74,0%)". No income → "Belum ada pemasukan periode ini" with **Catat
  pemasukan**.
- **Perkiraan akhir periode**: "Perkiraan Rp2.660.989 · anggaran Rp3.000.000 · aman
  Rp339.011"; over → warning tone and "Maksimal Rp95.000/hari sampai 24 Des".
  **Dari mana angka ini?** opens the numbers of BR-034.
- **Temuan**: up to 3 cards (BR-035 priority), each a title, one line with numbers, one
  suggestion, **Sembunyikan**.

### 3.2 S-20 additions (examples)

| Situation | Message (example) | Buttons |
| --------- | ----------------- | ------- |
| Income recorded | "✅ Pemasukan tercatat · Rp5.000.000 · Gaji · 9 Des 2026" | Batalkan |
| Income question | "Ini pemasukan? gaji Rp5.000.000" | Pemasukan · Pengeluaran |
| Sisa uang | "Periode 1–31 Des: pemasukan Rp7.500.000, pengeluaran Rp1.950.000, sisa Rp5.550.000 (74,0%)" | — |
| Forecast | "Perkiraan akhir periode Rp2.660.989 dari anggaran Rp3.000.000 (aman Rp339.011)" | — |
| Findings | "💡 Belanja Dapur 30% di atas biasanya …" (≤ 3) | — |
| Menu today | "🍳 Menu hari ini · makan siang: Sayur asem (4 porsi) · makan malam: Mie goreng" | — |
| Shopping | "🛒 Belanja hari ini (Pasar): kacang panjang 2 ikat, jagung 4 pcs …" | — |
| Target crossed | "⚠️ Minggu ini sudah Rp720.000 dari target Rp700.000." | — |
| `/pengingat` | "Pengingat kamu:" with one row per switch | Nyala/Mati per row |
| Photo recorded (SRS-PHO-006) | A QRIS proof with caption `bensin`: "✅ Tercatat · 1 item · Rp100.000 / bensin Rp100.000 / Transportasi · 2 Des 2026", as for text | Batalkan |
| Photo with an issue | "Hampir selesai, ada yang perlu dicek: …", as for text | quick fixes · Buang |
| Photo, nothing read | "Belum ada nominal yang terbaca dari foto ini. Tulis saja, mis. bensin 50k, atau kirim foto yang lebih jelas dan tegak." | — |
| Photo cannot be opened | "Foto ini tidak bisa dibuka. Kirim sebagai foto biasa (bukan file), atau tulis saja, mis. bensin 50k." | — |
| Photo reader off | "Pembaca foto sedang tidak aktif, jadi foto ini belum dicatat. Tulis saja, mis. bensin 50k, atau coba lagi nanti." | — |
| Other media (SRS-CHT-008, changed) | "Aku bisa baca teks dan foto struk atau bukti bayar. Suara, stiker, video dan file lain belum bisa: kirim teksnya, mis. teh 10k." | — |

### 3.3 S-06 mode **Foto** (US-050)

- **Pilih foto** (file input, `accept="image/*"`, so phones offer the camera); a preview
  of the chosen photo with **Ganti**.
- **Keterangan (opsional)**, one or more lines, placeholder "mis. bensin"; help "Tulis
  barangnya. Nominal dan tanggal diambil dari foto."
- **Baca foto** → "Membaca foto…"; the photo is shrunk first (SRS-PHO-005). The drafts
  fill the form like the text mode, with the notice "Dibaca dari foto"; **Lihat teks**
  opens the text mode with the composed text.
- Errors: no amount read → warning "Tidak ada nominal yang terbaca dari foto." with
  **Tulis sendiri** (text mode prefilled with the caption and the OCR text); service off →
  "Pembaca foto sedang tidak aktif. Coba lagi nanti atau tulis sendiri."; unsupported or
  unreadable → "Foto tidak bisa dibaca. Pakai JPG, PNG atau WebP."
- "Foto tidak disimpan." under the button, like "Belum ada yang disimpan" in **Tulis**.

## 4. States

| State | Rule |
| ----- | ---- |
| No history for trends/forecast | "Butuh minimal 1 periode selesai" with what is shown meanwhile (BR-034 rule 3). |
| No plan this week | S-23 empty state with **Salin minggu lalu** and **Tambah menu**. |
| Ingredient without price | Muted "harga belum ada"; excluded from totals with a count. |
| Telegram not linked | S-26 shows "Hubungkan Telegram untuk pengingat" with a link to the card. |

## 5. New components

| Component | Use |
| --------- | --- |
| TypeSwitch | Pengeluaran / Pemasukan on S-06 (segmented, like the mode switch). |
| InsightCard | Title, numbers line, suggestion, Sembunyikan. |
| WeekGrid | S-23: days × meals; stacks per day below 768 px. |
| TickList | S-25: lines with checkbox, estimate and actual price. |
| TimesMarks | ✅❌❌ for a plan item's times (text alternative "1 dari 3"). |

## 6. Accessibility

As MVP 1 and MVP 2. The week grid has row and column headers; ticks are checkboxes with
the line name; TimesMarks has a text alternative; charts have a table equivalent.

## Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.2.0 | 2026-12-17 | §3.2 S-20 photo replies (M17.2, SRS-PHO-006); `/bantuan` gains a **Foto** line. |
| 1.1.0 | 2026-12-17 | §3.3 S-06 mode **Foto** (D3-15, US-050). |
| 1.0.0 | 2026-12-06 | Accepted by the Product Owner. |
| 0.2.0 | 2026-12-06 | Navigation decided (OQ-29 (a)). |
| 0.1.0 | 2026-12-06 | First draft from PRD MVP 3 0.2.0. Navigation proposal in OQ-29. |
