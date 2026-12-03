---
id: US-MVP2
title: User Stories and Acceptance Criteria — MVP 2
status: Accepted
version: 1.1.0
owner: Product Owner
last_updated: 2026-12-03
related: [PRD-MVP2, SRS-MVP2, US-MVP1]
---

# User Stories — MVP 2

Same conventions as [MVP 1 stories](user-stories-mvp1.md): grouped by epic, each
acceptance criterion (AC) is Given / When / Then and becomes an automated test. Story
numbers continue from MVP 1 (US-001..US-023).

Unless an AC says otherwise: today is **2026-12-02 (Wednesday)**, the household is
"Keluarga Ani" with the default categories, Ani is the owner and Budi a member, both
have linked Telegram accounts, and the history snapshot of
[SRS MVP 2 Appendix B](srs-mvp2.md#appendix-b-parser-vectors) applies. Bot replies are
shown in short form; the exact wording comes from the message catalogue (SRS-CHT-013).

| Epic | Module (ADR-0025, ADR-0026) | Stories |
| ---- | ------------------------------------- | ------- |
| E6 Channel link | capture, telegram adapter, identity | US-024, US-025 |
| E7 Text entry on the web | capture, ledger | US-026, US-027 |
| E8 Recording by chat | capture, telegram adapter, ledger | US-028 … US-031 |
| E9 Import | capture, ledger | US-032 … US-034 |
| E10 Assistant | capture, reporting | US-035, US-036 |
| E11 Price changes | ledger, capture, reporting | US-037 |

---

## E6 — Channel link

### US-024 — Link my Telegram account
**As a** member **I want** to connect my Telegram account **so that** I can record expenses by chatting.
Satisfies: SRS-CHN-001..006, 010, BR-028 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-024-1 | Budi in Profil, no Telegram linked | he taps **Hubungkan Telegram** | a `t.me/<bot>?start=…` link and its QR code are shown, with "berlaku 10 menit" |
| AC-024-2 | the link from AC-024-1 | he opens it in Telegram and taps Start | the bot replies "Terhubung ke Keluarga Ani sebagai Budi"; Profil now shows his Telegram name and the link date |
| AC-024-3 | a code created 11 minutes ago | it is used | the bot replies that the code is invalid or expired, without naming anyone; nothing is linked |
| AC-024-4 | a code already used | it is used again from another Telegram account | same generic reply; the first link is unchanged |
| AC-024-5 | Budi created code A, then code B | code A is used | generic invalid reply (only the newest code works) |
| AC-024-6 | Budi's Telegram is already linked to Budi | Ani opens her own fresh code from Budi's Telegram | the bot refuses: this Telegram account is already linked; unlink first |
| AC-024-7 | Budi is linked | he sends `/putus` | the bot confirms; his next message gets the linking instructions; Profil shows "Belum terhubung" |
| AC-024-8 | Budi is linked | he taps **Putuskan** in Profil | same result as AC-024-7 |
| AC-024-9 | Budi created 5 codes in the last hour | he asks for a 6th | error "Terlalu sering, coba lagi nanti" |

### US-025 — Guidance when the bot cannot help
**As a** person chatting with the bot **I want** a clear answer about what to do **so that** I am never stuck or exposed.
Satisfies: SRS-CHN-007..009, 011, SRS-CHT-008, 011, 014 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-025-1 | a Telegram user who never linked | sends `teh 10k` | the bot replies with linking instructions; no transaction, no draft, and the text is not parsed |
| AC-025-2 | the bot added to a group | anyone writes in the group | one reply "Lumbung hanya bisa dipakai di chat pribadi"; nothing else |
| AC-025-3 | Budi was removed from Keluarga Ani and has no other household | he sends `teh 10k` | the bot replies that he has no household and links to the web onboarding |
| AC-025-4 | Budi is linked | he sends a photo | the bot explains it reads text only, and how to send a receipt as text (Lumbung table) |
| AC-025-5 | Budi is linked | he sends an XLSX file | the bot points to **Impor** in the web app |
| AC-025-6 | Budi sent 30 messages in the last minute | he sends a 31st | one "Terlalu cepat" reply; the message is ignored |
| AC-025-7 | — | he sends `/bantuan` | examples of entries, corrections and questions |
| AC-025-8 | the API starts with no bot token configured | — | the API runs, the web works, Profil hides **Hubungkan Telegram**, and one warning is logged without any secret |

---

## E7 — Text entry on the web

### US-026 — Type or paste instead of filling the form
**As a** member **I want** to type my expenses as text **so that** I can record several items without filling fields one by one.
Satisfies: SRS-PRS-001..010, SRS-WEB-001..003, SRS-DRF-001..004, BR-014..BR-019, BR-021, BR-029, BR-030 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-026-1 | the entry sheet open | I switch to **Tulis atau tempel** | a text area replaces the form; switching back keeps the form as it was |
| AC-026-2 | — | I type `ayam setengah kilo 24k`⏎`telur 2kg @28k` and press **Baca** | the item list shows ayam 0,5 kg Rp24.000 and telur 2 kg × Rp28.000 = Rp56.000, total Rp80.000, date today |
| AC-026-3 | AC-026-2 draft | I press **Simpan** | one transaction with 2 items, total 80000, `source = web`; the toast offers Batalkan as in MVP 1 |
| AC-026-4 | — | I type `kangkung 10` | kangkung reads Rp10.000 with the note "dibaca Rp10.000"; I can change it (D2-13) |
| AC-026-5 | — | I type `martabak 35k besok` | the date is marked "Tanggal tidak boleh di masa depan" and **Simpan** is disabled |
| AC-026-6 | — | I type `beras 5 kg 72.500` | the category is Belanja Dapur, taken from history, and I can change it |
| AC-026-7 | a draft with a mistake | I edit a price in the item list | the preview total updates; after **Simpan** the server total is the BR-002 total of what I saved |
| AC-026-8 | — | I paste 101 lines | an error tells me to use **Impor** for more than 100 items |
| AC-026-9 | an expense "teh" Rp10.000 recorded today | I enter `teh 10k` again | a warning "Mungkin dobel" is shown; I can still save |

### US-027 — Paste a receipt turned into text
**As a** member **I want** to paste a receipt my own AI tool turned into a table **so that** a 20-line receipt is recorded in a minute.
Satisfies: SRS-WEB-004, SRS-DRF-005, BR-020, BR-022 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-027-1 | **Tulis atau tempel** open | I tap **Format tabel Lumbung** | the column order and a prompt to copy for an AI tool are shown |
| AC-027-2 | — | I paste the Markdown table of PV-026 | 2 items, Telur 2 kg Rp56.000 and Minyak 1 l Rp18.500, total Rp74.500, no issue |
| AC-027-3 | — | I paste the receipt of PV-024 (store line, 2 items, `DISKON -2.000`, TOTAL, TUNAI, KEMBALI) | 2 items, ROTI at Rp10.000 with the note "diskon Rp2.000", total Rp17.000; TOTAL/TUNAI/KEMBALI are not items; description "INDOMARET CIPUTAT" |
| AC-027-4 | — | I paste PV-025 (TOTAL 19.000) | a warning shows struk Rp19.000, tercatat Rp17.000, selisih Rp2.000; I can still save |
| AC-027-5 | — | I paste the headerless `;` table of PV-028 | the guessed columns are shown and **Simpan** is disabled until I confirm or change them |
| AC-027-6 | — | I paste a Lumbung table without a header | it is read without asking (PV-027) |

---

## E8 — Recording by chat

### US-028 — Record an expense by chat
**As a** member **I want** to send `teh 10k` to the bot **so that** recording takes seconds wherever I am.
Satisfies: SRS-CHT-001..003, 009, 010, 012, 013, SRS-TRX-015, 016, SRS-DRF-001, 003, BR-018, BR-019, BR-023, BR-024, D2-12 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-028-1 | — | Budi sends `teh 10k` | within 2 s the bot replies "Tercatat: teh Rp10.000 · Makan & Minum · 2 Des 2026" with a **Batalkan** button; the transaction has `source = telegram`, created by Budi |
| AC-028-2 | — | he sends `teh 10k, gula 15k` | one transaction with 2 items, total Rp25.000 |
| AC-028-3 | — | he sends the receipt text of PV-024 | one transaction, 2 items, total Rp17.000, discount note in the reply |
| AC-028-4 | — | he sends `bakso 25k senin` | dated 30 Nov 2026 |
| AC-028-5 | — | he sends `ayam setengah kilo 24k` (no history) | recorded in his last used category with the note "kategori terakhir dipakai — balas `kategori …` untuk mengubah" |
| AC-028-6 | Telegram delivers the same update twice | — | one transaction and one reply |
| AC-028-7 | — | he records by chat | the web dashboard week actual of Keluarga Ani increases by the same total (same rules as MVP 1) |
| AC-028-8 | this week's target already exceeded | he sends `teh 10k` | it is recorded (never blocked) |
| AC-028-9 | the API was off when he sent `teh 10k` on 1 Dec at 22:00 | the API starts on 2 Dec | the message is processed, dated 1 Dec 2026 (the day it was sent, BR-018), and the reply arrives |

### US-029 — Confirm an uncertain chat entry
**As a** member **I want** the bot to ask when it is not sure **so that** nothing wrong is saved silently.
Satisfies: SRS-CHT-004, SRS-DRF-002, 006, BR-021 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-029-1 | — | Budi sends `gula` | the bot replies that gula has no price and how to fix it; nothing is recorded |
| AC-029-2 | — | he sends `kopi 18k #b` | the bot lists Belanja Dapur and Belanja and asks which; nothing is recorded |
| AC-029-3 | AC-029-2 | he replies `#belanja dapur` | the draft is updated; with no blocking issue left it is recorded and the reply shows **Batalkan** |
| AC-029-4 | a draft waiting | he taps **Buang** | the bot confirms and nothing is recorded |
| AC-029-5 | a draft asked 25 hours ago | he answers it | the bot says it expired and asks him to send it again |

### US-030 — Cancel by chat
**As a** member **I want** to undo a wrong entry right away **so that** mistakes cost one tap.
Satisfies: SRS-CHT-005, BR-025 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-030-1 | the reply to `teh 10k` | Budi taps **Batalkan** | the transaction is deleted (soft delete), the reply is edited to "Dibatalkan" |
| AC-030-2 | AC-030-1 done | he taps **Batalkan** again | "Sudah dibatalkan"; nothing else changes |
| AC-030-3 | his last chat entry is `teh 10k` | he sends `batal` | that transaction is deleted |
| AC-030-4 | Budi replies `batal` to the bot's reply about Ani's transaction (forwarded to him) | — | refused: a member cannot delete others' transactions; nothing changes |
| AC-030-5 | Ani (owner) replies `batal` to a reply about Budi's transaction | — | deleted |

### US-031 — Correct by chat
**As a** member **I want** to fix a price, item, category or date by replying **so that** I never have to open the app for a small fix.
Satisfies: SRS-CHT-006, BR-025 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-031-1 | the reply to `teh 10k` | Budi replies `harga 12k` | teh becomes Rp12.000; the bot shows the updated transaction |
| AC-031-2 | the reply to `teh 10k, gula 15k` | he replies `harga 12k` | the bot asks which item |
| AC-031-3 | the same | he replies `gula 17k` | gula becomes Rp17.000, total Rp27.000 |
| AC-031-4 | the same | he replies `hapus teh` | teh is removed, total Rp15.000 |
| AC-031-5 | a one-item transaction | he replies `hapus teh` | the bot suggests `batal` instead |
| AC-031-6 | the same | he replies `tambah es batu 5k` | an item is added, total updated |
| AC-031-7 | the same | he replies `tanggal kemarin` | the date becomes 1 Dec 2026 |
| AC-031-8 | a transaction of last month | he moves its date to this month | MVP 1 rules apply: both months' actuals change and future targets rebalance (BR-007) |
| AC-031-9 | the transaction was changed on the web meanwhile | he sends a correction | it is applied on the latest version; the reply shows the result |
| AC-031-10 | no reply, his last chat entry is `teh 10k` | he sends `kategori jajan` (no such category) | the bot lists the closest categories; nothing changes |

---

## E9 — Import

### US-032 — Import a spreadsheet
**As a** member **I want** to import my old spreadsheet **so that** past records are in the app without retyping.
Satisfies: SRS-IMP-001..005, 007, 009..011, SRS-TRX-017, BR-022, BR-023 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-032-1 | Transaksi | I open **Impor** and choose an XLSX with header `Tanggal, Toko, Barang, Qty, Satuan, Harga, Total` and 40 rows | columns are mapped automatically and the preview shows transactions grouped by date + toko, the row count and the grand total |
| AC-032-2 | the same | I confirm | all groups are recorded at once with `source = web`; Transaksi and reports show them |
| AC-032-3 | a CSV with `;` separators and a UTF-8 BOM | I upload it | it is read like AC-032-1 |
| AC-032-4 | a sheet range copied from Google Sheets | I paste it on Impor | it is read like a file |
| AC-032-5 | rows without dates | I choose the default date 30 Nov 2026 | those rows use it |
| AC-032-6 | a row dated 3 Dec 2026 | — | that row is marked "tanggal di masa depan" and blocks confirmation until fixed or skipped |
| AC-032-7 | a 2 MB file or 1 500 rows | I upload it | rejected with the limit named |
| AC-032-8 | one row fails at save time (e.g. category archived meanwhile) | I confirm | nothing is recorded, and the row is shown with its error |
| AC-032-9 | a file with no recognizable header | — | I must map at least the name and one price column before the preview |

### US-033 — Fix rows and grouping before saving
**As a** member **I want** to fix or skip problem rows and adjust grouping **so that** the import matches my receipts.
Satisfies: SRS-IMP-006, BR-021, BR-023 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-033-1 | a preview with a row "Gula" without a price | I type `15k` in it | the issue clears and the totals update |
| AC-033-2 | the same | I skip the row instead | it is left out of the totals and of the save |
| AC-033-3 | two groups on 30 Nov (two toko values for one shop) | I merge them | one transaction with all their items |
| AC-033-4 | rows on different dates | I try to merge them | not allowed: "Tanggal harus sama" |
| AC-033-5 | a group of 6 items | I split off 2 items | two transactions, totals unchanged in sum |

### US-034 — Warn me about importing twice
**As a** member **I want** a warning when I import the same file again **so that** I don't double my spending.
Satisfies: SRS-IMP-008, BR-024 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-034-1 | file X imported on 1 Dec with 40 rows | I upload file X again | the preview warns "File ini sudah diimpor 1 Des 2026 (40 baris)"; I can continue or cancel |
| AC-034-2 | a confirmation request sent twice (double tap, retry) | — | recorded once; the second request gets the same result |

---

## E10 — Assistant

### US-035 — Ask about our spending
**As a** member **I want** to ask the bot how much is left **so that** I can decide while shopping.
Satisfies: SRS-CHT-007, BR-026 · Priority: Must

Given: December budget Rp2.500.000, this week's target Rp583.333, week actual Rp65.000,
today's actual Rp15.000, month actual Rp65.000.

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-035-1 | — | Budi sends `sisa budget minggu ini berapa?` | "Minggu ini (30 Nov – 6 Des): target Rp583.333, terpakai Rp65.000, sisa Rp518.333 · Sesuai rencana" (figures from the dashboard) |
| AC-035-2 | — | he sends `hari ini habis berapa` | "Hari ini: Rp15.000" |
| AC-035-3 | — | he sends `bulan ini habis berapa` | month actual, budget and remaining |
| AC-035-4 | — | he sends `kategori bulan ini` | top 5 categories with amounts |
| AC-035-5 | — | he sends `transaksi terakhir` | the last 5 transactions with date, total and who recorded |
| AC-035-6 | — | he sends `bakso 15k hari ini` | recorded as an expense, not answered as a question |
| AC-035-7 | — | he sends `kapan gajian?` | "Belum bisa jawab itu" with `/bantuan` examples |
| AC-035-8 | no budget for December | he asks `sisa minggu ini` | actual only, with "Anggaran Desember belum diatur" |

### US-036 — Weekly recap
**As a** member **I want** a short recap every Monday **so that** the weekly evaluation comes to me.
Satisfies: SRS-RCP-001..005, BR-027 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-036-1 | the API runs on Monday 7 Dec 2026 07:00 WIB | — | Ani and Budi each get the recap of 30 Nov – 6 Dec: actual, target, difference, status, top 3 categories, and the target of 7–13 Dec |
| AC-036-2 | the API was off at 07:00 and starts at 09:30 the same Monday | — | the recap is sent once at start |
| AC-036-3 | the API was off all week and starts on Monday 14 Dec | — | the recap of 7–13 Dec is sent; the one of 30 Nov – 6 Dec is skipped |
| AC-036-4 | the recap of a week was sent | the API restarts | not sent again |
| AC-036-5 | Budi sent `/rekap mati` | Monday comes | Budi gets nothing; Ani still gets hers |
| AC-036-6 | Budi turned it off | he sends `/rekap nyala` or switches it on in Profil | he gets the next recap |
| AC-036-7 | no budget for the ended week | — | the recap shows actual and top categories, "tidak dilacak" for the target |

---

## E11 — Price changes

### US-037 — See when a price went up or down
**As a** member **I want** to see at a glance which items got more expensive or cheaper than last time **so that** I notice price rises without comparing receipts by hand.
Satisfies: SRS-PRC-001..005, SRS-TRX-018, 019, BR-031 · Priority: Must

Given: Le Mineral bought on 12 Nov 2026 at Rp25.000 (1 pcs), Telur 1 kg at Rp28.000 on
20 Nov 2026, Minyak 2 l at Rp41.500 on 5 Nov 2026.

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-037-1 | — | I record `Le Mineral 26k` on the web | the draft and the saved item show a badge `↑1k`; hovering or focusing it shows "Naik Rp1.000 dari Rp25.000 (12 Nov)" |
| AC-037-2 | — | I send `telur 1kg 26k` to the bot | the reply lists "telur turun Rp2.000 (Rp28.000 → Rp26.000)" |
| AC-037-3 | Minyak bought before as 2 l | I record `minyak 1 btl 20k` | no badge (different unit) |
| AC-037-4 | a new item never bought before | I record it | no badge |
| AC-037-5 | a transaction with Le Mineral `↑1k` and Telur `↓2k` | I open Transaksi | the row shows `↓2k +1` (largest change first, plus one more); the detail shows a badge on each item |
| AC-037-6 | December has Le Mineral at Rp26.000 and Telur at Rp26.000 | I open the December report | "Harga berubah bulan ini" lists Le Mineral Rp25.000 → Rp26.000 (+Rp1.000) first, then Telur Rp28.000 → Rp26.000 (−Rp2.000) |
| AC-037-7 | prices rose in the ended week | the weekly recap is sent | it includes "Harga naik: Le Mineral +Rp1.000" |
| AC-037-8 | an item shows `↑1k` | I record it | it is saved exactly the same as without the badge (never blocked) |

---

## Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.1.0 | 2026-12-03 | E11 price changes (US-037, FR-23); AC-026-4 follows D2-13 (numbers without `k` read as thousands). |
| 1.0.0 | 2026-12-02 | Accepted by the Product Owner. |
| 0.1.0 | 2026-12-02 | First draft from SRS MVP 2 0.1.0: epics E6..E10, stories US-024..US-036. |
