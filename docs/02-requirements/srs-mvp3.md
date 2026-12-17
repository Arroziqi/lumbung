---
id: SRS-MVP3
title: Software Requirements Specification — MVP 3
status: Accepted
version: 1.1.0
owner: Tech Lead
last_updated: 2026-12-17
related: [PRD-MVP3, SRS-MVP1, SRS-MVP2, BUDGET-ENGINE, GOV-OPEN-QUESTIONS]
---

# Software Requirements Specification — MVP 3

## 1. Introduction

### 1.1 Purpose
Engineering contract between [PRD MVP 3](../01-product/prd-mvp3.md) and the
implementation: income, the household budget period, trends, the forecast, rule-based
insights, recipes, meal plans, shopping, and reminders by chat.

[SRS MVP 1](srs-mvp1.md) and [SRS MVP 2](srs-mvp2.md) stay in force; this document only
adds. Where a rule below generalizes an earlier one (BR-004..BR-011 from calendar months
to budget periods), the earlier rule reads with "month" replaced by "budget period".

### 1.2 Terms
See [glossary](../01-product/glossary.md): `income`, `income category`, `budget period`,
`transition period`, `forecast`, `insight`, `recipe`, `meal plan`, `meal`, `shopping
list`, `shopping plan`, `store section`, `reminder`.

### 1.3 Conventions
Priority: Must / Should / Could. "Source" links to a PRD MVP 3 requirement or decision.
"Today" is the current date in the household timezone (BR-005). Examples assume today =
**2026-12-09 (Wednesday)** unless they say otherwise.

### 1.4 Module placement (indicative)
[ADR-0031](../03-architecture/adr/0031-household-budget-period.md) (budget period),
[ADR-0032](../03-architecture/adr/0032-planning-module.md) (`planning`),
[ADR-0033](../03-architecture/adr/0033-chat-reminders.md) (reminders),
[ADR-0034](../03-architecture/adr/0034-rule-based-insights.md) (insights), all Accepted 2026-12-06.
`ledger` stays the only writer of transactions (A2); `reporting` stays the only source
of report figures (P4).

---

## 2. System requirements

### 2.1 Income

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-INC-001 | A member MUST be able to record income: amount (1..Rp100.000.000.000), date, income category, optional description. Income is a ledger transaction with `type = income` and no items. | Must | FR-24 |
| SRS-INC-002 | Each household MUST have income categories separate from expense categories (`kind = income`), created with the defaults Gaji, Usaha, Lainnya; the owner manages them like expense categories (SRS-CAT-*). | Must | FR-24, D3-13 |
| SRS-INC-003 | Income MUST be edited and deleted with the MVP 1 rules (creator or owner, soft delete, optimistic version). | Must | FR-24 |
| SRS-INC-004 | Income MUST NOT count in any spending figure: budgets, weekly targets, actuals, dashboard, weekly and monthly spending, top items, price changes, questions and the recap's spending line. | Must | FR-24 |
| SRS-INC-005 | By chat, a message starting with `+` and an amount MUST record income at once (BR-036); income words without `+` MUST produce a confirmation question (BR-036). | Must | D3-10 |
| SRS-INC-006 | Per budget period the system MUST report income, spending, net = income − spending, and savings rate = net ÷ income (one decimal, null when income is 0), on the web and by chat. | Must | FR-26 |

### 2.2 Budget period

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-PER-001 | Each household MUST have a budget period start day 1–28, default 1. Periods are defined by BR-032. | Must | FR-25, D3-08 |
| SRS-PER-002 | Only the owner MUST be able to change the start day. A change MUST take effect after the current period; the gap up to the next new start becomes one transition period (BR-033). | Must | D3-08 |
| SRS-PER-003 | Budgets, segments, targets, reconciliation and revisions MUST use budget periods (budget engine §9); weeks stay Monday–Sunday and are split at period boundaries. | Must | FR-25 |
| SRS-PER-004 | Periods, budgets and targets that began before a change MUST never be recomputed (constitution: immutable history). | Must | D3-08 |
| SRS-PER-005 | Every period-based report (dashboard month figures, monthly report, recap, questions) MUST use the household's periods and label them by date range ("25 Nov – 24 Des 2026"). | Must | FR-25 |

### 2.3 Trends and forecast

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-TRD-001 | The system MUST report spending per period for the last 12 periods (closed ones and the current one to date), with the average of the closed ones. | Must | FR-27 |
| SRS-TRD-002 | The system MUST report spending per category per period over the same range. | Must | FR-27 |
| SRS-TRD-003 | The system SHOULD report an item's unit price over its purchases (name + unit, ignoring case; BR-031 data). | Should | FR-27 |
| SRS-FCS-001 | For the current period the system MUST report a forecast per BR-034: expected spending at the period end, against the budget (difference) and against income to date. | Must | FR-28, D3-12 |
| SRS-FCS-002 | The forecast MUST be shown with the numbers it used (spending so far, days left, daily average, one-offs excluded). | Must | P6 |

### 2.4 Insights

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-INS-001 | The system MUST evaluate the insight rules of BR-035 for the current period, each producing at most one finding with its code, the numbers used and a suggestion in Bahasa Indonesia. | Must | FR-29, D3-02 |
| SRS-INS-002 | Findings MUST be shown on the web (Ringkasan, at most 3 by BR-035 priority), in the weekly recap (at most 2) and by chat (`ada saran?`). | Must | FR-29, D3-04 |
| SRS-INS-003 | A member MUST be able to dismiss a finding; a dismissed finding with the same code and subject is not shown to that member again in the same period. | Should | FR-29 |
| SRS-INS-004 | Insight rules MUST be pure functions of ledger, budget and income data and today; no external service (D3-02). | Must | D3-02 |

### 2.5 Recipes and meal plan

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-RES-001 | The owner MUST be able to create, edit and archive recipes: name (1..100), servings (1..20), ingredients (1..50: name, quantity, unit), notes (≤ 2 000). | Must | FR-30, D3-13 |
| SRS-RES-002 | A recipe's estimated cost MUST be Σ ingredient quantity × the ingredient's last unit price in the same unit (BR-031 rule 1 data); ingredients without a price are listed as "harga belum ada" and left out of the sum. | Must | FR-30 |
| SRS-MEA-001 | A member MUST be able to plan, per date and per meal (sarapan, makan siang, makan malam), one or more dishes: a recipe with servings, or free text. | Must | FR-31, D3-09 |
| SRS-MEA-002 | The plan MUST show a week view (Monday–Sunday) with each day's estimated cost, and MUST offer copying a week's plan to another week. | Must | FR-31 |
| SRS-MEA-003 | Plans MUST be kept for past dates (no automatic deletion within 12 months). | Should | FR-31 |

### 2.6 Shopping

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-SHP-001 | A member MUST be able to create a shopping list for a date range from the planned meals: ingredients grouped by name + unit (ignoring case), quantities summed (scaled by servings), with estimated prices (SRS-RES-002), grouped by store section. | Must | FR-32, D3-11 |
| SRS-SHP-002 | A shopping list MUST allow adding, editing and removing lines and ticking a line done; a list has an optional shopping date (used by reminders). | Must | FR-32 |
| SRS-SHP-003 | A line MUST be ticked automatically when a ledger item with the same name (ignoring case) is recorded in the household on or after the list's creation and on or before its range end (BR-037). | Must | D3-11 |
| SRS-SHP-004 | The owner MUST be able to manage store sections (name, order); new households get Pasar, Minimarket, Buah, Lainnya. An item remembers the last section it was put in. | Must | D3-11, D3-13 |
| SRS-SHP-005 | Per budget period a member MUST be able to keep a shopping plan: per item a name, section, planned amount and times (1..31); the expected unit price = planned amount ÷ times. | Must | FR-32 |
| SRS-SHP-006 | Each purchase of a plan item in the period (BR-037) MUST count as one of its times, with its actual unit price shown against the expected one; the plan shows per section and in total planned, spent and remaining. | Must | FR-32 |

### 2.7 Reminders by chat

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-NTF-001 | Each linked member MUST be able to switch on or off, in Profil and by chat (`/pengingat`): today's menu (at a chosen time, default 06:00), shopping (07:00 on a list's shopping date), week target crossed, period budget crossed. All off by default; the weekly recap keeps its own switch (D3-13). | Must | FR-33 |
| SRS-NTF-002 | A reminder MUST be sent at most once per member and event: menu per date, shopping per list and date, target per week, budget per period (BR-038). | Must | NFR-19 |
| SRS-NTF-003 | A timed reminder missed while the API was off MUST be sent once at the next start if still within its day, and skipped after that; a crossing alert is sent when the crossing is detected (D3-06). | Must | D3-06 |
| SRS-NTF-004 | Reminders MUST go through the chat outbox (ADR-0025 rule 5) and the job runner (ADR-0027); content comes from public contracts only. | Must | D3-05 |

### 2.9 Photo entry

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-PHO-001 | A member MUST be able to send one image (JPEG, PNG or WebP by content, at most 1 MiB) with an optional caption (at most 500 characters) and get draft entries read per BR-039 (`parseEntryPhoto`). Nothing is recorded. | Must | FR-35 |
| SRS-PHO-002 | The image and its OCR text MUST NOT be stored or logged; they are held in memory for the request only (ADR-0035). | Must | FR-35, NFR-20 |
| SRS-PHO-003 | The OCR engine MUST be the self-hosted service of ADR-0035; turning its text into drafts MUST be deterministic (BR-039) and go through the entry parser (SRS-PRS-001..010). | Must | D3-15 |
| SRS-PHO-004 | When the OCR service is not configured, fails, or does not answer within 10 s, the operation MUST answer 503 `ocr_unavailable`; an image the service cannot decode is 422 `image` `unreadable`. | Must | FR-35 |
| SRS-PHO-005 | The web MUST shrink a photo to at most 1600 px on the longest side before sending, show what was read, put the drafts in the entry form, and let the member move the text to the text mode to correct it. When nothing could be read, it MUST say so and offer the text mode with the OCR text. | Must | FR-35 |
| SRS-PHO-006 | By chat, a photo (with or without a caption) from a linked member MUST be read the same way (BR-039) and then recorded or asked about as entry text (SRS-CHT-003, SRS-CHT-004). The size closest to 1600 px within 1 MiB is read. Nothing read → a reply asking to write it; an image that cannot be opened, or OCR off or failing → a clear reply; nothing recorded. The OCR runs before the update's transaction. A chat draft from a photo keeps the composed parser text and the description (24 hours, SRS-DRF-006), never the OCR text; the update log keeps neither the caption nor the OCR text. | Should | D3-15 |

### 2.8 Chat additions

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-CHT-015 | The chat MUST answer, per BR-026's method: `pemasukan bulan ini` / `sisa uang` (SRS-INC-006), `perkiraan akhir bulan` (SRS-FCS-001), `ada saran?` (SRS-INS-002), `masak apa hari ini` (today's plan), `belanja apa` (the next shopping list's open lines). | Must | FR-34 |
| SRS-CHT-016 | `/pengingat` MUST list the member's reminder switches with buttons to change them. | Must | FR-34 |

---

## 3. Business rules

### BR-032 Budget period
1. A household's budget period with start day `s` (1–28) starting in month `M` covers
   `[s M, (s − 1) of M+1]`; with `s = 1` this is the calendar month (MVP 1 unchanged).
2. A period's key is the date it starts (`2026-11-25`); its label is its range
   ("25 Nov – 24 Des 2026"). With `s = 1` the label is the month name ("Desember 2026").
3. Every date belongs to exactly one period of the household.

Example: `s = 25` → periods 25 Nov – 24 Des 2026 (30 days), 25 Des 2026 – 24 Jan 2027
(31 days).

### BR-033 Changing the start day
1. A change from `s1` to `s2` made during period P takes effect at P's end: the next
   period is a **transition period** from P.end + 1 to the day before the first `s2`
   date after P.end; then regular `s2` periods follow.
2. If P.end + 1 is already an `s2` date, there is no transition period.
3. A transition period has 1..31 days; its budget is set by the owner like any period;
   the suggested amount is the last budget × its days ÷ 30, rounded half up to Rp1.000.
4. Only one pending change at a time; a new change before it takes effect replaces it.

Example: today 2026-12-09, `s1 = 1`, change to `s2 = 25` → P = 1–31 Des 2026 runs on;
transition period 1–24 Jan 2027 (24 days); then 25 Jan – 24 Feb 2027.

### BR-034 Forecast
1. `A` = spending in the current period up to today; `d` = days left after today.
2. One-off: a transaction whose total ≥ 3 × the median transaction total of the last 3
   closed periods (at least 10 transactions; else no one-offs) and ≥ Rp500.000.
3. Daily average `r` = (Σ spending of the last 3 closed periods − their one-offs) ÷
   Σ their days. With fewer closed periods, those available; with none, the current
   period's spending so far minus its one-offs ÷ days elapsed.
4. Forecast `F = A + round_half_up(r × d)`. Difference to budget = budget − F (null
   without a budget); against income: income to date − F.
5. One-offs already in `A` are counted once; none are extrapolated.

Example: A = 1.400.000 on day 15 of a 30-day period (d = 15); last 3 periods 2.700.000,
2.900.000 (incl. a 900.000 one-off), 2.950.000 over 91 days → r = (8.550.000 −
900.000) ÷ 91 = 84.065,9…; F = 1.400.000 + round(84.065,93 × 15) = 2.660.989.

### BR-035 Insight rules
Evaluated for the current period; priority order = table order; each rule gives at most
one finding (the strongest subject). Thresholds are initial values, calibrated on the
household's data before release (delivery plan MVP 3).

| Code | When | Finding and suggestion (example) |
| ---- | ---- | -------------------------------- |
| `forecast_over_budget` | Forecast (BR-034) > budget | "Perkiraan akhir periode Rp3.200.000, di atas anggaran Rp3.000.000. Supaya pas, maksimal Rp95.000/hari sampai 24 Des." |
| `category_rise` | A category's spending so far ≥ 130% of its average for the same number of days in the last 3 closed periods, and ≥ Rp100.000 above it | "Belanja Dapur Rp1.200.000, 30% di atas biasanya (Rp920.000). Terbanyak: minyak, telur." |
| `weeks_over_target` | ≥ 2 of the last 4 closed weeks over target | "3 dari 4 minggu terakhir di atas target. Coba cek kategori Makan & Minum." |
| `frequent_item` | An item bought ≥ 8 times this period with total ≥ Rp100.000 | "Teh 12× bulan ini = Rp180.000. Beli kemasan besar bisa lebih hemat." |
| `price_rise` | An item's price rose ≥ 10% this period (BR-031 rule 5) | "Telur naik 15% (Rp26.000 → Rp30.000/kg)." |
| `one_off` | A one-off (BR-034 rule 2) this period | "Ada pengeluaran besar: Kompor Rp1.500.000 (2 Des). Tidak dihitung di perkiraan harian." |
| `savings` | Income this period > 0 | "Sisa Rp1.800.000 dari pemasukan (24%), naik dari 18% periode lalu." |

### BR-036 Income by chat
1. A message whose first token is `+` followed by an amount (BR-014), or `+` then a space
   and an amount, is income: the amount, the rest as description, category from BR-019
   rule 1 against income categories (`#gaji`, `kategori gaji`), else a word of the
   description equal to an active income category name ignoring case (`+5jt gaji` →
   Gaji), else the last used income category (with the note "kategori terakhir
   dipakai"), else Lainnya. A date expression (BR-018) sets the date. Recorded at once
   with **Batalkan**. A `#tag` matching no active income category, or a date after
   today, is answered and nothing is recorded.
2. A message with an amount and one of the words `gaji`, `pemasukan`, `transfer masuk`,
   `bonus`, `thr` and no `+` gets the question "Ini pemasukan?" with **Pemasukan** and
   **Pengeluaran** buttons; nothing is recorded before the answer.
3. Corrections and `batal` (BR-025) apply to income entries: `harga <amount>` sets the
   amount, `kategori …` resolves against income categories, `tanggal …` sets the date;
   item commands (`harga teh …`, `hapus`, `tambah`, `ganti`) are answered with what can
   be changed.

### BR-037 Matching purchases to shopping
1. A ledger item matches a shopping line or plan item when their names are equal
   ignoring case and repeated spaces, or the line's name is a unique word-prefix of the
   item's name (`minyak` matches `Minyak Goreng 2L`).
2. The item's transaction date must fall in the list's range (from its creation) or the
   plan's period; a deleted transaction un-ticks what it ticked.
3. One ledger item ticks at most one shopping line and one plan time.

### BR-038 Reminder events
| Reminder | Event key | When |
| -------- | --------- | ---- |
| Menu | member + date | the member's time on that date, if the date has a plan |
| Shopping | member + list + date | 07:00 on the list's shopping date, if open lines remain |
| Week target | member + week | when a recorded expense makes the week's actual exceed its target |
| Period budget | member + period | when a recorded expense makes the period's actual exceed its budget |

---

### BR-039 Reading a photo
The OCR service returns lines in reading order (ADR-0035). Each step below is a separate
pure function of capture's `domain/photo` package.

1. **Amounts.** A photo amount is a token with `Rp`/`IDR` (spaces optional), or digits
   grouped by `.` or `,` in threes, optionally with a fraction of two digits
   (`Rp 150.000,00`, `IDR 150,000.00`, `28.500`); the fraction is dropped. Plain digits
   without `Rp` are not photo amounts (account and reference numbers), except at the end
   of a receipt row (3–7 digits).
2. **Rows.** A line that is only an amount joins the line before it when that line has
   letters and no amount. A line that is only a label (`Tanggal`, `Waktu`, `Penerima`,
   `Tujuan`, `Ke`, `Kepada`, `Merchant`, `Nama Merchant`, `Bank`, `Berita`, `Catatan`,
   `Keterangan`, `Metode`, `No. Referensi`, `ID Transaksi`, `Total`, `Total Bayar`,
   `Total Pembayaran`, `Jumlah`, `Nominal`, `Biaya`, `Biaya Admin`, …) joins the line
   after it. Labels are matched ignoring the spaces OCR loses (`JumlahTotal`,
   `No.Referensi`); a one-word label must end at a word boundary (`Ke` is not the start
   of `Kecap`). A line of at most 3 characters without a Latin letter or a digit (an app
   icon read as `思`) is dropped.
3. **Kind.** A transfer, QRIS or e-wallet proof is `payment`: one entry for its total,
   whatever other rows it shows. It is a proof when its text (spaces ignored) has
   `berhasil`, `sukses`, `transfer`, `qris`, `merchant`, `referensi`, `rekening`,
   `penerima`, `sumber dana`, `nmid`, `id transaksi`, `no transaksi`, `bukti bayar` or a
   bank or e-wallet name (SeaBank, GoPay, ShopeePay, OVO, DANA, LinkAja, Jago, Livin,
   BRImo, myBCA, Jenius, Flip), and no cash register word (`tunai`, `kembali`,
   `subtotal`, `kasir`, `npwp`, `harga jual`, `anda hemat`, `total item`,
   `jumlah barang`, or the words `ppn`, `dpp`, `qty`). Otherwise `receipt` when at least
   two rows are item rows (letters, then an amount at the end; not a label, footer or fee
   row); otherwise `payment` when a payment amount is found (rule 4); otherwise
   `unknown`. A shop receipt paid by QRIS stays a receipt (it has cash register words).
4. **Payment amount.** The amount of the first row labelled `Total Bayar`,
   `Total Pembayaran`, `Total Transfer`, `Jumlah Transfer`, `Nominal`, `Total`, `Jumlah`
   or `Amount`, when above 0; else the first amount above 0 in a row that is not about a
   fee, balance, cashback, discount, points or change (`biaya`, `admin`, `saldo`,
   `cashback`, `diskon`, `potongan`, `poin`, `kembali`).
5. **Date.** The first date in the text: day, month name (Indonesian or English, full or
   three letters) and year, spaces optional (`17 Des 2026`, `17Desember2026`);
   `dd/mm/yyyy`, `dd-mm-yyyy`, `dd.mm.yyyy`; `yyyy-mm-dd`. An invalid date or one after
   today is ignored (the entry gets today, BR-018).
6. **Payee** (payment). The value of the first row labelled `Penerima`, `Tujuan`, `Ke`,
   `Kepada`, `Merchant`, `Nama Merchant`, `Nama Toko` or `Toko`; else the first row after
   the amount row that has letters, no amount and no date and is not a status or label
   row (`berhasil`, `sukses`, `transaksi`, `pembayaran`, `transfer`, `detail`, …).
7. **Caption.** Trimmed; lines joined by a space unless the caption itself has an amount
   (BR-014), in which case it keeps its lines and is the member's own list.
8. **Composed text** for the entry parser:
   a. caption with an amount: the caption, then `total <amount>` when the photo has one
      (BR-021 then warns about a different total), then the date;
   b. `receipt`: the rows, with a space put between letters and a glued quantity with a
      unit (`TELURAYAM1KG` → `TELURAYAM 1KG`); a caption without an amount becomes the
      description;
   c. `payment`: `<name> <amount> <date>`, the name being the caption, else the payee,
      else `Transfer` when the text says transfer, else `Pembayaran` (a payee used as the
      name loses its digits and the characters the parser splits items on, `,;|+&`); the
      payee becomes the description when the caption gave the name;
   d. `unknown`: no draft; the OCR text and caption are returned for the text mode.

## 4. Authorization matrix (additions)

MVP 1 and MVP 2 matrices apply.

| Operation | Owner | Member | Non-member |
| --------- | :---: | :----: | :--------: |
| Record, edit, delete income | ✓ | own (as transactions) | 404 |
| Manage income categories, store sections, recipes | ✓ | 403 (read ✓) | 404 |
| Change the budget period start | ✓ | 403 | 404 |
| Read trends, forecast, insights | ✓ | ✓ | 404 |
| Dismiss a finding (for oneself) | ✓ | ✓ | 404 |
| Plan meals, manage shopping lists and plans | ✓ | ✓ | 404 |
| Own reminder switches | ✓ | ✓ | — |

Chat: the same rows apply to the linked member; unlinked users get the instructions.

---

## 5. Data requirements

| Aspect | Rule |
| ------ | ---- |
| Income | `ledger.transactions.type = income`, no items, `category.kind = income`. |
| Period | Household start day and at most one pending change; periods derived (not stored) except the transition period. |
| Findings | Computed on read; dismissals stored per member, code, subject and period. |
| Plans | Recipes, meal plans, shopping lists and plans owned by `planning`; ingredient names are free text, matched by BR-037. |
| Reminders | Per member switches and times; a sent log keyed by BR-038's event key. |
| Retention | Plans and lists 12 months after their date or period; the reminder log 90 days. |

Tables and owning module: decided with the ADRs, then written in the
[database schema](../05-data/database-schema.md).

## 6. Interface requirements

New REST operations (contract-first): income categories, budget period, trends,
forecast, insights and dismissals, recipes, meal plans, shopping lists and plans, store
sections, reminder switches. Names and shapes are decided in the contract.

## 7. Quality requirements

Summary — normative sources: PRD MVP 3 §5 (NFR-17..NFR-20), constitution §6,
[testing strategy](../08-quality/testing-strategy.md).

- Budget periods: golden vectors TV-013..TV-018 (budget engine §9).
- Forecast and insights: golden vectors FV-01.. and IV-01.. as table-driven tests.
- Every new household-scoped operation and chat path in the authorization suite.

## 8. Release criteria (MVP 3)

1. All `Must` requirements implemented and covered by tests in the traceability matrix.
2. Golden vectors TV-013..TV-018, FV-*, IV-* pass; MVP 1 TV-001..TV-012 still pass with
   start day 1.
3. MVP 1 and MVP 2 release criteria still pass (regression).
4. Authorization suite covers every new operation and chat path.
5. E2E: income, period change, trends and insights, meal plan → shopping list, shopping
   plan, a reminder through the fake Bot API, on both viewports.
6. No open `Blocking` open question for MVP 3.

---

## Appendix A. Traceability matrix

| PRD | SRS | Rules | Stories |
| --- | --- | ----- | ------- |
| FR-24 | SRS-INC-001..005 | BR-036 | US-038, US-039 |
| FR-25 | SRS-PER-001..005 | BR-032, BR-033 | US-040 |
| FR-26 | SRS-INC-006 | — | US-041 |
| FR-27 | SRS-TRD-001..003 | BR-031 | US-042 |
| FR-28 | SRS-FCS-001, 002 | BR-034 | US-043 |
| FR-29 | SRS-INS-001..004 | BR-035 | US-044 |
| FR-30 | SRS-RES-001, 002 | — | US-045 |
| FR-31 | SRS-MEA-001..003 | — | US-046 |
| FR-32 | SRS-SHP-001..006 | BR-037 | US-047, US-048 |
| FR-33 | SRS-NTF-001..004 | BR-038 | US-049 |
| FR-34 | SRS-CHT-015, 016 | BR-026 | US-039, US-041, US-043, US-044, US-049 |
| FR-35 | SRS-PHO-001..006 | BR-039, BR-014..BR-022 | US-050 |

## Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.2.0 | 2026-12-17 | SRS-PHO-006 made precise for M17.2 (photos by chat). |
| 1.1.0 | 2026-12-17 | BR-039 rules 2, 3 and 8c made robust after the Product Owner's SeaBank QRIS test (glued labels, icon noise, proof words before item rows). §2.9 photo entry (SRS-PHO-001..006) and BR-039 for D3-15 (ADR-0035). |
| 1.0.1 | 2026-12-06 | BR-036 rules 1 and 3 made precise during M12.2 (category from a description word, date, unknown tag, which corrections apply); no change of meaning. |
| 1.0.0 | 2026-12-06 | Accepted by the Product Owner. |
| 0.1.0 | 2026-12-06 | First draft from PRD MVP 3 0.2.0 (D3-01..D3-14). |
