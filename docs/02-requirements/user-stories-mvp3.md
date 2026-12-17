---
id: US-MVP3
title: User Stories and Acceptance Criteria — MVP 3
status: Accepted
version: 1.1.0
owner: Product Owner
last_updated: 2026-12-17
related: [PRD-MVP3, SRS-MVP3, US-MVP2]
---

# User Stories — MVP 3

Same conventions as [MVP 1 stories](user-stories-mvp1.md): grouped by epic, each
acceptance criterion (AC) is Given / When / Then and becomes an automated test. Story
numbers continue from MVP 2 (US-024..US-037).

Unless an AC says otherwise: today is **2026-12-09 (Wednesday)**, the household is
"Keluarga Ani" with the default categories (expense and income), budget period start day
1, December budget Rp3.000.000. Ani is the owner and Budi a member; both have linked
Telegram accounts. Bot replies are shown in short form.

| Epic | Phase | Module (ADR) | Stories |
| ---- | ----- | ------------ | ------- |
| E12 Income | 3a | ledger, capture, reporting | US-038, US-039, US-041 |
| E13 Budget period | 3a | budgeting, reporting (ADR-0031) | US-040 |
| E14 Trends, forecast, insights | 3b | reporting (ADR-0034), capture | US-042 … US-044 |
| E15 Meals and shopping | 3c | planning (ADR-0032) | US-045 … US-048 |
| E16 Reminders | 3d | capture (ADR-0033) | US-049 |

---

## E12 — Income

### US-038 — Record income on the web
**As a** member **I want** to record what comes in **so that** I see what is left after spending.
Satisfies: SRS-INC-001..004 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-038-1 | — | Budi records income Rp5.000.000, Gaji, 1 Des | it appears in Transaksi with an income mark; created by Budi |
| AC-038-2 | AC-038-1 | he opens Ringkasan | the week's actual and the December spending are unchanged |
| AC-038-3 | AC-038-1 | Ani deletes it | it is gone; Budi deleting Ani's income is refused (403) |
| AC-038-4 | — | Ani adds an income category "Sewa kos" | it is offered for income only, never for expenses |
| AC-038-5 | — | Budi tries to add an income category | refused (403) |

### US-039 — Record income by chat
**As a** member **I want** to send `+5jt gaji` **so that** income takes one message.
Satisfies: SRS-INC-005, BR-036 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-039-1 | — | Budi sends `+5jt gaji` | "✅ Pemasukan tercatat · Rp5.000.000 · Gaji · 9 Des 2026" with **Batalkan** |
| AC-039-2 | — | he sends `gaji 5jt` | "Ini pemasukan?" with **Pemasukan** / **Pengeluaran**; nothing recorded until he taps |
| AC-039-3 | AC-039-2 | he taps **Pemasukan** | recorded as income (AC-039-1) |
| AC-039-4 | AC-039-1 | he replies `batal` | the income is deleted |
| AC-039-5 | — | he sends `+500 arisan` | income Rp500.000 with the note "dibaca Rp500.000" (BR-014, D2-13) |

### US-041 — Income, spending and what is left
**As a** member **I want** to see income against spending **so that** I know our savings rate.
Satisfies: SRS-INC-006, SRS-CHT-015 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-041-1 | December income Rp7.500.000, spending to date Rp1.950.000 | Ani opens Ringkasan | income Rp7.500.000, spending Rp1.950.000, sisa Rp5.550.000, 74,0% |
| AC-041-2 | the same | Budi sends `sisa uang` | the same figures by chat |
| AC-041-3 | no income this period | — | sisa shows "—" and the rate is not shown |

---

## E13 — Budget period

### US-040 — Budget from payday
**As the** owner **I want** our budget month to start on the 25th **so that** it follows payday.
Satisfies: SRS-PER-001..005, BR-032, BR-033 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-040-1 | start day 1 | Ani sets 25 in Rumah tangga | December (1–31 Des) is unchanged; "Periode transisi 1–24 Jan 2027" is announced with a suggested budget Rp2.400.000 (3.000.000 × 24 ÷ 30) |
| AC-040-2 | AC-040-1, today 2027-01-05 | Ani opens Anggaran | the transition period 1–24 Jan with its own budget and weeks; then 25 Jan – 24 Feb |
| AC-040-3 | AC-040-1 | Budi tries to change the start day | refused (403) |
| AC-040-4 | periods start on the 25th | the week of 21 Dec | its target = segment 21–24 Des of one period + 25–27 Des of the next, as at month ends (BR-005) |
| AC-040-5 | AC-040-1 | Ani changes it back to 1 before 1 Jan | the pending change is replaced; no transition period |
| AC-040-6 | any change | — | targets and revisions of past periods are unchanged (TV-013..TV-018) |

---

## E14 — Trends, forecast, insights

### US-042 — Trends
**As a** member **I want** to see spending over months **so that** I see where it is going.
Satisfies: SRS-TRD-001..003 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-042-1 | 12 periods of history | Ani opens Laporan → Tren | spending per period with the average of the closed ones; the current one marked "berjalan" |
| AC-042-2 | the same | she picks Belanja Dapur | the category's spending per period |
| AC-042-3 | telur bought 6 times in kg | she opens telur's price trend | its unit price per purchase in Rp/kg |

### US-043 — Month-end forecast
**As a** member **I want** to know where this period will end **so that** I can slow down in time.
Satisfies: SRS-FCS-001, 002, BR-034 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-043-1 | BR-034's example | Ani opens Ringkasan | "Perkiraan akhir periode Rp2.660.989" with the numbers used |
| AC-043-2 | the same | Budi sends `perkiraan akhir bulan` | the same by chat |
| AC-043-3 | no closed period yet | — | the forecast uses this period's own daily average, and says so |

### US-044 — Findings and saving tips
**As a** member **I want** short findings with a suggestion **so that** I know what to change.
Satisfies: SRS-INS-001..004, BR-035 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-044-1 | Belanja Dapur 30% above its 3-period average | Ani opens Ringkasan | the `category_rise` finding with the numbers and the top items |
| AC-044-2 | forecast above budget | — | `forecast_over_budget` comes first, with the daily amount that keeps the budget |
| AC-044-3 | 5 findings apply | — | Ringkasan shows 3, the recap 2, by priority |
| AC-044-4 | a finding shown | Ani dismisses it | not shown to her again this period; Budi still sees it |
| AC-044-5 | — | Budi sends `ada saran?` | the findings by chat |

---

## E15 — Meals and shopping

### US-045 — Recipes
**As the** owner **I want** to keep our recipes **so that** plans and lists know the ingredients.
Satisfies: SRS-RES-001, 002 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-045-1 | — | Ani adds "Sayur asem" (4 porsi): kacang panjang 1 ikat, jagung 2 pcs, asam 1 bungkus | saved; estimated cost from the last prices of those items, "harga belum ada" for asam |
| AC-045-2 | — | Budi opens it | he can read it but not edit it |

### US-046 — Meal plan
**As a** member **I want** to plan what we eat each day **so that** cooking and shopping are planned.
Satisfies: SRS-MEA-001..003 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-046-1 | — | Budi plans Senin makan siang: Sayur asem (4 porsi); makan malam: "Mie goreng" (free text) | the week view shows both and Monday's estimated cost |
| AC-046-2 | a planned week | he copies it to next week | the same dishes on the same days next week |
| AC-046-3 | — | he sends `masak apa hari ini` | today's meals by chat |

### US-047 — Shopping list from the plan
**As a** member **I want** a shopping list from the week's meals **so that** I buy what we need.
Satisfies: SRS-SHP-001..004, BR-037 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-047-1 | a week with Sayur asem twice | Budi makes the list for that week | kacang panjang 2 ikat, jagung 4 pcs, asam 2 bungkus, grouped by section, with estimated prices |
| AC-047-2 | the list | he records `kacang panjang 10k` | that line is ticked with its actual price |
| AC-047-3 | the list | he unticks "asam" as not needed | the line stays unticked and is left out of the open lines |
| AC-047-4 | — | Ani renames section "Pasar" to "Pasar pagi" | lists show the new name |

### US-048 — Monthly shopping plan
**As a** member **I want** my monthly list like `Le Mineral 75.000 (3)` **so that** I stop keeping it in notes.
Satisfies: SRS-SHP-005, 006, BR-037 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-048-1 | — | Budi plans Le Mineral Rp75.000, 3 times, Minimarket | expected Rp25.000 each; 0 of 3 bought |
| AC-048-2 | AC-048-1 | he records `le mineral 26k` | 1 of 3 bought at Rp26.000 (↑Rp1.000 against the plan); section Minimarket spent Rp26.000 |
| AC-048-3 | the plan | — | per section and in total: planned, spent, remaining |

---

## E16 — Reminders

### US-049 — Reminders by chat
**As a** member **I want** the bot to remind me **so that** I don't need another app.
Satisfies: SRS-NTF-001..004, SRS-CHT-016, BR-038 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-049-1 | Budi switched on the menu reminder at 06:00 | Monday 06:00 with a plan | "Menu hari ini: makan siang Sayur asem…" once |
| AC-049-2 | the API was off at 06:00 and starts at 10:00 the same day | — | sent once at start; not the next day |
| AC-049-3 | Ani switched on the week target alert | a recorded expense puts the week over target | one message for that week, not for each later expense |
| AC-049-4 | a shopping list with date Saturday and open lines | Budi switched on shopping reminders | Saturday 07:00: the open lines |
| AC-049-5 | — | Budi sends `/pengingat` | his switches with buttons; tapping one changes it |
| AC-049-6 | all switches off (default) | — | nothing is sent except the weekly recap |

## E17 — Photo entry

### US-050 — Record an expense from a photo
**As a** member **I want** to pick a receipt or a transfer/QRIS screenshot and add a word
like "bensin" **so that** I don't type the amount again.
Satisfies: SRS-PHO-001..005, BR-039 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-050-1 | a QRIS proof "Total Bayar Rp100.000", "17 Des 2026", merchant "SPBU PERTAMINA" | Budi picks it, types caption `bensin`, taps **Baca foto** | the form shows item "bensin", Rp100.000, 17 Des 2026, description the merchant; nothing saved until **Simpan** |
| AC-050-2 | a shop receipt with three item rows and TOTAL | Ani picks it without a caption | three items with their prices, the receipt total checked (BR-020) |
| AC-050-3 | a transfer proof Rp150.000 | caption `beras 5kg 100rb` and `telur 1kg 40rb` on two lines | the two items (Rp140.000) and a warning that the stated total Rp150.000 differs (BR-021) |
| AC-050-4 | a photo with no amount read | **Baca foto** | "Tidak ada nominal yang terbaca" and **Tulis sendiri** opens the text mode with the read text |
| AC-050-6 | a SeaBank QRIS proof "Bukti Transaksi Rp 3.500 … Jumlah Total Rp 3.500 … Terminal ID A01" | caption `jajan` | one item "jajan" Rp3.500 dated from the proof; none of the proof's rows become items |
| AC-050-5 | the OCR service is off | **Baca foto** | "Pembaca foto sedang tidak aktif" and the text mode is offered |

---

## Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.1.0 | 2026-12-17 | US-050 photo entry (D3-15). |
| 1.0.0 | 2026-12-06 | Accepted by the Product Owner. |
| 0.1.0 | 2026-12-06 | First draft from SRS MVP 3 0.1.0. |
