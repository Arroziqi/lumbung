---
id: SRS-MVP2
title: Software Requirements Specification — MVP 2
status: Accepted
version: 1.8.0
owner: Tech Lead
last_updated: 2026-12-03
related: [PRD-MVP2, SRS-MVP1, GOV-OPEN-QUESTIONS]
---

# Software Requirements Specification — MVP 2

## 1. Introduction

### 1.1 Purpose
Engineering contract between [PRD MVP 2](../01-product/prd-mvp2.md) and the
implementation: what the system MUST do to accept expenses from chat, free text, pasted
tables and spreadsheet files, the rules the entry parser follows, and how correctness is
judged.

[SRS MVP 1](srs-mvp1.md) stays in force. Every rule there (BR-001..BR-013, SRS-TRX-*,
the authorization matrix) applies to transactions created through MVP 2 paths. This
document only adds.

### 1.2 System context

```mermaid
flowchart LR
  U[Household member<br/>browser] -->|HTTPS| W[Web app]
  W -->|REST /api/v1| A[API<br/>Go modular monolith]
  T[Household member<br/>Telegram app] --> TG[Telegram Bot API]
  A -->|long polling getUpdates<br/>sendMessage| TG
  A --> D[(PostgreSQL)]
  A -->|SMTP| E[Email]
```

The API calls Telegram; Telegram never needs to reach the API while long polling is used
(PRD MVP 2 §3.4). After deployment a webhook MAY replace long polling without changing
any rule here.

### 1.3 Terms
See [glossary](../01-product/glossary.md): `entry text`, `entry parser`, `entry draft`,
`Lumbung table`, `import`, `channel`, `channel link`, `weekly recap`.

### 1.4 Conventions
Priority: Must / Should / Could. "Source" links to a PRD MVP 2 requirement or decision.
"Today" is the current date in the household timezone (BR-005). Examples in §3 and
Appendix B assume today = **2026-12-02 (Wednesday)**.

### 1.5 Module placement (indicative)
Requirements are grouped by capability. Module split: [ADR-0025](../03-architecture/adr/0025-capture-module.md)
(`capture` owns parsing, drafts, import, links and chat logic),
[ADR-0026](../03-architecture/adr/0026-telegram-channel-adapter.md) (Telegram adapter),
[ADR-0027](../03-architecture/adr/0027-in-process-job-runner.md) (jobs),
[ADR-0028](../03-architecture/adr/0028-xlsx-reading.md) (XLSX), all Proposed. Whatever the
split, `ledger` stays the only writer of transactions (constitution A2) and reporting
stays the only source of report figures (P4).

---

## 2. System requirements

### 2.1 Channel link (Telegram)

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-CHN-001 | A signed-in user MUST be able to create a channel link code. Creating a new code MUST invalidate the user's earlier unused codes. | Must | FR-12 |
| SRS-CHN-002 | A link code MUST be at least 128 bits of randomness, encoded URL-safe (fits Telegram's `start` parameter: `[A-Za-z0-9_-]`, ≤ 64 characters), stored only as a SHA-256 hash, valid 10 minutes, single use. | Must | FR-12, NFR-14 |
| SRS-CHN-003 | The web app MUST show the code as a deep link `https://t.me/<bot_username>?start=<code>` and as a QR code of the same link. | Must | FR-12 |
| SRS-CHN-004 | When the bot receives `/start <code>` with a valid code, it MUST link that Telegram user ID to the code's user and reply with a confirmation naming the household (D2-10). An invalid, used or expired code MUST get a generic reply and MUST NOT reveal whose code it was. | Must | FR-12 |
| SRS-CHN-005 | A Telegram user ID MUST be linked to at most one user, and a user to at most one Telegram user ID. Linking an ID that is already linked elsewhere MUST fail with a reply telling the sender to unlink first; linking a user who already has an ID MUST replace the old link. | Must | FR-12 |
| SRS-CHN-006 | The user MUST be able to unlink from Profil, and by sending `/putus` to the bot. Unlinking MUST take effect for the next message. | Must | FR-12 |
| SRS-CHN-007 | Only private chats MUST be served. Messages from groups or channels MUST get one reply saying the bot works only in a private chat, and nothing else. | Must | NFR-14 |
| SRS-CHN-008 | A message from an unlinked Telegram user MUST get the linking instructions and MUST NOT be parsed or stored beyond what SRS-CHT-010 needs. | Must | FR-12 |
| SRS-CHN-009 | Each message MUST resolve the household per D2-10 at the time it is processed. A linked user with no household MUST get a reply pointing to the web app's onboarding. | Must | D2-10 |
| SRS-CHN-010 | Profil MUST show whether a Telegram account is linked (Telegram display name or username, linked date) and offer unlink. | Must | FR-12 |
| SRS-CHN-011 | The bot token MUST come only from configuration, MUST never be logged, and MUST NOT appear in any API response. Without a token the API MUST start with chat disabled, log one warning, and the web MUST hide **Hubungkan Telegram**. | Must | NFR-14, NFR-16 |

### 2.2 Entry parser

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-PRS-001 | The system MUST provide an entry parser that turns entry text, the household's history snapshot (SRS-PRS-009) and today's date into an entry draft. | Must | FR-13 |
| SRS-PRS-002 | The parser MUST be a pure, deterministic function: no clock, database or network inside; the same inputs MUST give the same draft. | Must | NFR-10 |
| SRS-PRS-003 | The parser MUST follow BR-014..BR-022 and MUST pass every parser vector in Appendix B (PV-*). | Must | FR-13 |
| SRS-PRS-004 | Entry text MUST be 1–8 000 characters after trimming; longer text MUST be rejected (`too_long`). A draft MUST hold at most 100 items per transaction (SRS-TRX-001); a free text or table with more lines than that MUST be rejected with a message to use import. | Must | FR-13 |
| SRS-PRS-005 | Every item and transaction in a draft MUST carry the same fields the ledger accepts (SRS-TRX-002, SRS-TRX-004), with amounts computed by BR-002, plus a list of **issues** (BR-021) and **notes** (informational, for example "diskon Rp2.000 digabung ke Telur"). | Must | FR-15 |
| SRS-PRS-006 | The parser MUST NOT drop any non-empty input line silently: each line MUST end up as an item, part of an item, a recognized header/footer line (BR-020), a date or note line, or an `unparsed_line` issue. | Must | FR-13 |
| SRS-PRS-007 | Parsing a 50-line text MUST take ≤ 50 ms p95 server side (history snapshot already loaded). | Must | NFR-11 |
| SRS-PRS-008 | The parser MUST be exposed to the web app as an operation that returns a draft without saving anything (`parseEntry`, `POST /households/{householdId}/entry-drafts/parse`, any member; contract 1.12.0). | Must | FR-18 |
| SRS-PRS-009 | Before parsing, the system MUST load the household history snapshot: for item names of live transactions in the last 180 days, the most frequent category (archived → none), unit and price basis, grouped case-insensitively (same data and window as SRS-TRX-014), plus the active categories, the sender's last used category, and for each item name + unit the last unit price and its date (BR-031). | Must | FR-22, FR-23 |
| SRS-PRS-010 | Household data MUST NOT leave the system during parsing (no external service). | Must | FR-22, D2-02 |

### 2.3 Entry draft and confirmation

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-DRF-001 | A draft MUST be recorded only through the ledger's record use case, one call per transaction, so every SRS-TRX rule and event applies unchanged. | Must | FR-15 |
| SRS-DRF-002 | A draft with any `blocking` issue (BR-021) MUST NOT be recorded until the issue is fixed by the user. | Must | FR-15 |
| SRS-DRF-003 | Recording a confirmed draft MUST take an idempotency key; the same key MUST return the first result and MUST NOT record again (BR-024). | Must | NFR-13 |
| SRS-DRF-004 | Totals shown with a draft MUST be the BR-002 amounts computed by the server; when the user edits a draft on the web, the web MAY preview, and the server recomputes on record (SRS-TRX-005). | Must | FR-15, A4 |
| SRS-DRF-005 | When the entry text states a receipt total (BR-020) that differs from the draft total, the draft MUST carry a `total_mismatch` warning with both amounts and the difference. | Must | FR-15 |
| SRS-DRF-006 | Chat drafts waiting for confirmation MUST expire 24 hours after the bot's question; confirming an expired draft MUST get a reply asking to send it again. | Must | FR-16 |

### 2.4 Chat (Telegram)

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-CHT-001 | The bot MUST receive updates by long polling (`getUpdates`) in one poller per running API; after deployment a webhook MAY replace it (ADR). Only one consumer MUST process updates at a time. | Must | §3.4 |
| SRS-CHT-002 | Each text message from a linked user MUST be classified, in order: command (`/start`, `/putus`, `/bantuan`, `/rekap`), cancel or correction (BR-025), question (BR-026), otherwise entry text. | Must | FR-16, FR-17, FR-20 |
| SRS-CHT-003 | Entry text MUST be parsed into one transaction (D2-09). A draft with no blocking issue MUST be recorded at once with `source = telegram`, and the reply MUST list the items, total, category and date, any warnings, and an inline **Batalkan** button (D2-12). | Must | FR-16, D2-12 |
| SRS-CHT-004 | A draft with blocking issues MUST be answered with the draft, the issues in plain Indonesian, and how to fix them (reply with a correction or tap a quick-fix button; **Buang** discards it). As soon as no blocking issue is left the draft MUST be recorded per SRS-CHT-003 and the question message edited into the recorded reply. | Must | FR-15 |
| SRS-CHT-005 | **Batalkan** and `batal` MUST delete the target transaction with MVP 1 delete rules (SRS-TRX-009, SRS-TRX-010) and reply with what was deleted. Pressing it twice MUST reply that it is already deleted. | Must | FR-17 |
| SRS-CHT-006 | Corrections MUST follow BR-025 and MUST be applied through the ledger's update use case with the transaction's current `version` (SRS-TRX-007); a conflict MUST be retried once with the fresh version, then reported. | Must | FR-17 |
| SRS-CHT-007 | Questions MUST be answered from reporting's public contract only (BR-026, SRS-RPT-007). | Must | FR-20 |
| SRS-CHT-008 | A photo, voice note, sticker or file MUST get a reply explaining what the bot accepts. A CSV or XLSX document MAY be accepted as an import in a later version; in MVP 2 it MUST get a reply pointing to Impor on the web. | Must | §3.3 |
| SRS-CHT-009 | The same Telegram update MUST be processed at most once (BR-024). | Must | NFR-13 |
| SRS-CHT-010 | The system MUST store per processed update: Telegram update ID, chat ID, message ID, received time, outcome, and the transaction or draft it produced. Message text MUST be kept at most 30 days, then removed; the other fields MAY stay. | Must | NFR-13, NFR-15 |
| SRS-CHT-011 | Each Telegram user MUST be limited to 30 messages per minute; further messages MUST get one "terlalu cepat" reply per minute and be ignored. | Must | NFR-14 |
| SRS-CHT-012 | The bot MUST reply within 2 s of receiving an update while the API runs (excluding Telegram's own delivery time). | Must | NFR-12 |
| SRS-CHT-013 | All bot texts MUST be in Bahasa Indonesia, come from one message catalogue, format money as `Rp24.000` and dates as `2 Des 2026`. | Must | NFR-06 |
| SRS-CHT-014 | `/bantuan` MUST list examples of entries, corrections and questions. | Should | FR-16 |

### 2.5 Web text entry

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-WEB-001 | The entry sheet (S-06) MUST offer a **Tulis atau tempel** mode next to the form; the form stays the default. | Must | FR-18 |
| SRS-WEB-002 | In that mode the web MUST send the text to `parseEntry`, show the returned draft in the detailed-entry item list with issues marked on their fields, and let the user edit before saving. | Must | FR-18 |
| SRS-WEB-003 | Saving MUST record through the same create operation as the form, with `source = web`, after blocking issues are fixed. | Must | FR-18, SRS-DRF-002 |
| SRS-WEB-004 | The mode MUST show the Lumbung table format and a copyable prompt for an AI OCR tool (FR-14). | Should | FR-14 |

### 2.6 Import

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-IMP-001 | Any member MUST be able to start an import from a CSV file, an XLSX file, or a pasted spreadsheet range (tab-separated text). | Must | FR-19 |
| SRS-IMP-002 | Limits: file ≤ 1 MB, ≤ 1 000 data rows, ≤ 30 columns; XLSX: the first sheet unless another is chosen, values only (formulas use their cached result). Exceeding a limit MUST be rejected with the limit named. | Must | FR-19 |
| SRS-IMP-003 | CSV MUST be read as UTF-8 (a BOM is accepted; other encodings are rejected), with delimiter detected among `,` `;` tab `|` from the first 20 lines, and RFC 4180 quoting. | Must | FR-19 |
| SRS-IMP-004 | The system MUST propose a column mapping from the header (BR-022) and let the user change it; without a recognizable header the user MUST map at least name and one price column. | Must | FR-19 |
| SRS-IMP-005 | The preview MUST show the transactions to be created (grouped per BR-023), the rows with issues, the grand total, and the row count; nothing MUST be saved before confirmation. | Must | FR-19 |
| SRS-IMP-006 | The user MUST be able to fix a row, skip a row, and merge or split groups in the preview. | Must | FR-19, D2-09 |
| SRS-IMP-007 | Confirming MUST record all non-skipped groups in one database transaction (constitution D5) with `source = web`, or none on error. The confirmation MUST take an idempotency key (BR-024). | Must | FR-19, NFR-13 |
| SRS-IMP-008 | The system MUST keep a SHA-256 hash of each confirmed import's file (or pasted text) per household and MUST warn, before confirmation, when the same content was confirmed before (date and row count of the earlier import). The user MAY continue. | Must | FR-19 |
| SRS-IMP-009 | Dates in rows MUST follow BR-018's explicit formats plus Excel serial dates; a row without a date MUST take a default date chosen on the import screen (default today). Future dates MUST be a blocking issue on that row. | Must | FR-19, D-11 |
| SRS-IMP-010 | The import preview of 1 000 rows MUST be ready in ≤ 2 s server side. | Must | NFR-11 |
| SRS-IMP-011 | An uploaded file MUST be held only until the import is confirmed or abandoned, at most 24 hours; only the hash and the import summary stay. An expired import is not found; until the cleanup jobs (M10) it is deleted when any import starts. | Must | NFR-15 |

### 2.7 Weekly recap

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-RCP-001 | Each linked member with the recap on MUST receive one recap per week, for the week that ended on the Sunday before (BR-027). | Must | FR-21 |
| SRS-RCP-002 | The recap MUST be due at Monday 07:00 in the household timezone. If the API is not running then, it MUST be sent once at the next start within the same Monday–Sunday week, and skipped after that (D2-11). A member linked (or switched on) later in a week gets the recap of the week before at the next check of that week, by the same rule. | Must | D2-11 |
| SRS-RCP-003 | The system MUST record per member the last week a recap was sent, so a recap is never sent twice (also with several API instances). | Must | D2-11, NFR-13 |
| SRS-RCP-004 | The member MUST be able to turn the recap off and on with `/rekap mati`, `/rekap nyala` and in Profil. Default: on. | Must | FR-21 |
| SRS-RCP-005 | Figures in the recap MUST come from reporting's public contract (P4). | Must | FR-21 |

### 2.8 Ledger additions

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-TRX-015 | `source` MUST accept `web` and `telegram` (MVP 1 SRS-TRX-012 allowed `web` only). Web text entry and import use `web`. | Must | FR-16 |
| SRS-TRX-016 | The ledger MUST offer, through its public contract, record and update calls usable by another module on behalf of a member (actor = that member), with the same validation, authorization and events as the HTTP operations. | Must | SRS-DRF-001 |
| SRS-TRX-017 | The ledger MUST offer a call that records several transactions in one database transaction for import (SRS-IMP-007), publishing one `TransactionRecorded` per transaction after commit. | Must | FR-19 |
| SRS-TRX-018 | Transaction reads (detail, list rows) MUST include, per item, its price change per BR-031 (previous unit price, previous date, change), computed by the ledger at read time. | Must | FR-23 |
| SRS-TRX-019 | The ledger MUST offer `PriceChanges(household, from, to)` through its public contract for the month view (BR-031 rule 5), used by reporting and the weekly recap. | Must | FR-23 |

### 2.9 Price changes

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-PRC-001 | Drafts (`parseEntry`, chat) MUST carry each item's price change per BR-031 against the history, computed by the server. | Must | FR-23 |
| SRS-PRC-002 | The chat reply after recording MUST list price changes under the items ("Le Mineral naik Rp1.000 (Rp25.000 → Rp26.000)"). | Must | FR-23 |
| SRS-PRC-003 | S-08 rows and S-09 items MUST show the badge of BR-031 rule 3–4 with the details on hover and on keyboard focus. | Must | FR-23 |
| SRS-PRC-004 | The monthly report MUST include "Harga berubah bulan ini" (BR-031 rule 5): item, old → new unit price, change; empty state when none. | Must | FR-23 |
| SRS-PRC-005 | The weekly recap MUST add one line with up to 3 items whose price rose most in the ended week, when any. | Should | FR-23 |

---

## 3. Business rules

Numbering continues from MVP 1 (BR-001..BR-013).

### BR-014 Amount expressions
An **amount token** is, case-insensitively, after removing an optional `rp`/`rp.` prefix
and the spaces between number and suffix:

| Form | Value | Examples |
| ---- | ----- | -------- |
| digits with suffix `k`, `rb`, `ribu` | × 1 000 | `24k` 24000, `24rb`, `24 ribu`, `24,5k` 24500, `2.5rb` 2500 |
| digits with suffix `jt`, `juta` | × 1 000 000 | `1,5jt` 1500000, `1.5 juta`, `2jt` |
| digits with thousands separators `.` or `,` in groups of 3 | as written | `24.000` 24000, `1.250.000`, `24,000` |
| plain digits ≥ 1 000 | as written | `24000` |
| a negative sign before any form above | negative (discount only, BR-020) | `-2.000` |

- With a suffix, `.` or `,` is the decimal separator and at most one is allowed; the
  fraction is rounded half up to whole rupiah (same as the web's `parseIDR`, so the web
  form and the parser agree; parity through `contracts/fixtures/amounts.json`).
- Numbers taken as quantities by BR-015 or BR-016 (for example the `2` in
  `TEH PUCUK 2 3.500 7.000`) are not amounts.
- Other plain digits **below 1 000** without suffix or `rp` are a **bare number** and are
  read as **thousands** (`10` → 10000), with the note "dibaca Rp10.000" on the item
  (D2-13, OQ-20). A bare `0` is Rp0.
- Amounts MUST respect SRS-TRX-004 limits; above them the item gets `out_of_range`.

### BR-015 Quantity and unit expressions
A **quantity** is a number (`2`, `0,5`, `0.5`, `1/2`, `1 1/2`) or a word below, at most 3
decimals after conversion (rounded half up, SRS-TRX-004):

| Word | Quantity | Word | Quantity |
| ---- | -------- | ---- | -------- |
| `setengah`, `stengah`, `1/2` | 0.5 | `seperempat`, `1/4` | 0.25 |
| `sepertiga` | 0.333 | `satu`, `se-` before a unit (`sekilo`, `seons`, `sebungkus`) | 1 |
| `dua` … `sepuluh` | 2 … 10 | `selusin` / `n lusin` | 12 / 12n, unit `pcs` |

A **unit** is a word or abbreviation from the unit table, normalized to its canonical
name. Units not in the table stay part of the item name.

| Canonical | Accepted |
| --------- | -------- |
| `kg` | kg, kilo, kilogram |
| `g` | g, gr, gram |
| `ons` | ons |
| `l` | l, ltr, liter |
| `ml` | ml |
| `pcs` | pcs, pc, bh, buah, biji |
| `bungkus` | bks, bungkus, pak, pack |
| `butir` | btr, butir |
| `ikat` | ikat |
| `sachet` | sachet, saset, sct |
| `botol` | btl, botol |
| `kaleng` | klg, kaleng |
| `dus` | dus, kardus, box |
| `porsi` | porsi, prs |
| `gelas` | gelas, cup |
| `lembar` | lbr, lembar |

- Quantity and unit MAY be joined (`2kg`, `500gr`) or separated, before or after the name.
- `2x`, `x2`, `2 x` before an amount mean quantity 2 with unit `pcs` unless a unit is given.
- No quantity → 1. No unit → the unit the history snapshot has for that item name,
  else `pcs`.
- A fractional quantity with no unit and no history unit is uncertain (`ambiguous_unit`,
  blocking): `bawang seperempat 10k`.

### BR-016 Price basis
For one item line with an amount:

1. `@ <amount>`, `<amount> /<unit>`, `per <unit> <amount>` or `<quantity> x <amount>`
   → `unit` basis with that unit price.
2. Three trailing numbers `q p t` where `round_half_up(q × p) = t` (receipt layout)
   → quantity `q`, `unit` basis with price `p`.
3. Otherwise the amount is the **line total** (`total` basis): `ayam setengah kilo 24k`
   = Rp24.000 for 0.5 kg.
4. More than one amount on a line that fits none of the above → `ambiguous_amount`.

### BR-017 Splitting entry text into items
1. Each non-empty line is a candidate item unless BR-018, BR-020 or BR-022 claims it.
2. Within a line, `;` always separates items; `,` separates items only when followed by a
   space or a letter, and never between two digits (`1,5jt` stays one amount).
3. An item needs a name (at least one letter) and an amount; a name without an amount is
   `missing_amount` (blocking), an amount without a name is `missing_name` (blocking).
4. Text after `--`, or inside round brackets at the end of a line, is the item's note;
   notes of all items are joined (`; `) into the transaction description (≤ 255,
   longer → the rest goes to notes).
5. Item names keep the user's spelling, trimmed, with inner spaces collapsed; 1–200
   characters (SRS-TRX-004).

### BR-018 Date expressions
One date per transaction. Words may stand alone on a line or inside an item line.
"Today" here is the **reference date**: for chat, the date the message was sent
(Telegram `date`, in the household timezone), so a message processed late after the API
was off keeps its own day; for the web, the request date.

| Expression | Date |
| ---------- | ---- |
| none, `hari ini`, `tadi`, `td`, `barusan` | today |
| `kemarin`, `kmrn`, `kmarin` | today − 1 |
| `kemarin lusa` | today − 2 |
| a weekday name (`senin` … `minggu`) | the latest such day ≤ today |
| `tgl 30`, `tanggal 30` | the latest date ≤ today with that day of month |
| `30/11`, `30-11` (not followed by a unit, see below) | that day in the current year if ≤ today, else in the previous year |
| `30/11/2026`, `30-11-26`, `2026-11-30`, `30 nov`, `30 november 2026` | as written |

- `a/b` directly followed by a unit (`1/2 kg`) is a quantity (BR-015), never a date.
- A date after today (including `besok`, `lusa`) is `future_date` (blocking, D-11).
- A date before 2000-01-01 is `out_of_range` (blocking, SRS-TRX-003).
- Two different dates in one transaction are `ambiguous_date` (blocking); in tables, a
  date column decides per row (BR-023).

### BR-019 Category resolution
The transaction's category is the first that applies:

1. A `#tag` or `kategori <name>` matching an **active** category: exact name ignoring case,
   spaces and `&`, else a unique prefix (`#makan` → Makan & Minum). No match or several
   matches → `unknown_category` (blocking), listing the closest names.
2. From history: the category the snapshot has for the most items of the draft, ties
   broken by larger subtotal, then by category sort order.
3. The sender's last used category (MVP 1 entry form default), with a note
   "kategori terakhir dipakai".
4. None of the above (new household, no history) → `missing_category` (blocking).

Categories from rules 2 and 3 are not issues; the reply shows them so the user can correct.

### BR-020 Receipt header, footer and discounts
In a table, the header row is found by BR-022 first; the rules below apply to the
remaining lines and to free text.

- Lines whose first word or words (ignoring case and punctuation) are one of `TOTAL`,
  `SUBTOTAL`, `SUB TOTAL`, `GRAND TOTAL`, `TOTAL BELANJA`, `TOTAL ITEM`, `TOTAL DISC`,
  `JUMLAH`, `JUMLAH BARANG`, `TUNAI`, `CASH`, `KEMBALI`, `KEMBALIAN`, `PPN`, `DPP`,
  `PAJAK`, `NON TUNAI`, `DEBIT`, `KREDIT`, `QRIS`, `BAYAR`, `TERIMA KASIH`, `HARGA JUAL`,
  `ANDA HEMAT`, `ITEM`, `QTY`, `TGL`, or that hold only a time, a phone number, a
  cashier/receipt code or a date, are **header/footer** lines and are not items.
- A line with a **date-time stamp** (a date followed by a time such as `09:41` or
  `06:46`, in any BR-018 format, also `14.09.16` = dd.mm.yy) is a header line; its date is
  the transaction date when no other date is given.
- **Stated total** (SRS-DRF-005): the amount on the first line that starts with, in this
  order of preference, `TOTAL BELANJA`, `GRAND TOTAL`, `TOTAL` (alone, followed by `:` or
  the amount), `JUMLAH` (alone or with `:`); `SUBTOTAL` only when none of these exists.
  `TOTAL ITEM`, `TOTAL DISC` and `JUMLAH BARANG` are never the stated total. A line that is
  only an amount plus `dibayar` or `bayar` (`79k dibayar`, `bayar 79k`), or `=` followed by
  an amount (`=184`), is also the stated total; outside receipt mode a bare number there is
  read as thousands (D2-13).
- **Receipt mode:** the text is a receipt when it has a header/footer line from this
  rule other than a plain `TOTAL`, `JUMLAH` or `BAYAR` (households write those under their
  own lists), or a date-time stamp. In receipt mode:
  - bare numbers are taken as written, not as thousands (receipts print full amounts:
    `PLASTIK SDG 1 1 1`, `DISKON : (1)`);
  - a number joined to a unit (`85gr`, `2L`, `72G`, `200ML`) and a bare number between
    words of the name (`BERRY 225`) stay part of the **product name**; the quantity comes
    from the receipt layout (BR-016 rule 2) or a quantity line;
  - a **quantity line** with no name, `x3 2.900` or `3 x 2.900`, gives quantity and unit
    price to the next item line; that line's amount must equal `round_half_up(q × p)`;
  - an amount in brackets, `(1,300)` or `(1)`, is negative;
  - a **void line**: an item line with quantity `-1` (or a negative line total) whose name
    and unit price equal an earlier item cancels that item; both are left out and a note
    records it ("dibatalkan di struk").
- A line starting with `DISKON`, `DISC`, `HEMAT`, `POTONGAN`, `PROMO`, `VOUCHER`, or whose
  only amount is negative, is a **discount line**: its amount is subtracted from the line
  total of the nearest item above it (that item becomes `total` basis) and a note records
  it (D2-08). A discount larger than that item's line total, or with no item above, is
  `ambiguous_discount` (blocking).
- A discount line printed **after** `HARGA JUAL`, `SUBTOTAL` or `TOTAL ITEM` (a
  receipt-level discount, e.g. `DISKON FRISIAN FLAG : (1,300)`) applies to the item whose
  name starts with a word of the discount text, when exactly one item matches; otherwise
  it is `ambiguous_discount` (blocking) with every item as a choice.
- The first line, if it has no amount and is not a date, is a store name when at least
  one later line is an item with an amount: it becomes the transaction description when
  no other description is given. Otherwise it is an item without an amount
  (`missing_amount`, PV-030).

### BR-021 Issues
Every issue has a code, a severity, the item (or row) and field it concerns, and a
message from the catalogue.

| Code | Severity | When |
| ---- | -------- | ---- |
| `missing_amount` | blocking | item with a name and no amount |
| `missing_name` | blocking | amount with no name |
| `ambiguous_amount` | blocking | several amounts on one line (BR-016) |
| `ambiguous_unit` | blocking | BR-015 fraction without unit |
| `ambiguous_discount` | blocking | BR-020 |
| `future_date` | blocking | BR-018 |
| `ambiguous_date` | blocking | BR-018 |
| `unknown_category` | blocking | BR-019 rule 1 |
| `missing_category` | blocking | BR-019 rule 4 |
| `out_of_range` | blocking | SRS-TRX-003/004 limits |
| `unparsed_line` | blocking | a line that is none of the kinds in SRS-PRS-006 |
| `columns_guessed` | blocking (import and pasted tables) | BR-022 headerless guess not yet confirmed |
| `total_mismatch` | warning | SRS-DRF-005 |
| `possible_duplicate` | warning | a live transaction of the household on the same date with the same total and the same item names exists |

Blocking issues stop recording (SRS-DRF-002); warnings are shown and do not stop it.

### BR-022 Tables
1. Entry text is a **table** when at least 2 non-empty lines contain the same separator
   at least twice, the separator being `|`, tab or `;` (Markdown tables included; their
   `|---|` rule line is skipped). Comma-separated text is a table only in a file, or when
   its first line is a recognized header.
2. **Header recognition** (case-insensitive, ignoring punctuation): a line where at least
   two cells match these names is the header.

   | Column | Header names |
   | ------ | ------------ |
   | `name` | nama, barang, item, produk, nama barang, keterangan barang, description |
   | `quantity` | qty, jumlah, jml, kuantitas, banyak, quantity |
   | `unit` | satuan, unit, sat |
   | `unit_price` | harga, harga satuan, harga/unit, price, @ |
   | `line_total` | total, subtotal, jumlah harga, total harga, amount, nilai |
   | `category` | kategori, category |
   | `date` | tanggal, tgl, date |
   | `description` | keterangan, catatan, note, notes |
   | `store` | toko, store, merchant |
   | `receipt` | nota, no nota, no. nota, struk, invoice |

   `jumlah` maps to `quantity`; a header containing `harga` or `total` maps to money.
3. **Lumbung table**: without a header, lines with 5–7 cells whose 2nd cell is a quantity,
   4th and 5th cells are amounts, are read in the fixed order
   `nama | jumlah | satuan | harga | total | kategori | tanggal` without any issue.
4. **Other headerless tables**: columns are guessed by content (first mostly-text column =
   name; numbers ≤ 1 000 with up to 3 decimals = quantity; unit words = unit; amounts =
   prices, the larger per row = total) and the draft carries `columns_guessed` until the
   user confirms the mapping.
5. Per row: when both `unit_price` and `line_total` are present, `line_total` is used
   (`total` basis); if `round_half_up(q × unit_price) ≠ line_total` the row gets a note,
   not an issue (receipts round). Only `unit_price` → `unit` basis; only `line_total` →
   `total` basis.
6. Cell values are parsed with BR-014..BR-018, except that a plain number below 1 000 in a
   price cell is read as written, not as thousands (D2-16); footer and discount rows
   follow BR-020. In an import (S-19), an XLSX number cell is used as stored: rounded half
   up to whole rupiah in a price column and to 3 decimals in a quantity column, and read
   as an Excel serial date in a date column (ADR-0028). An XLSX error cell (`#N/A`) is
   empty and gives the row an `unparsed_line` issue.

### BR-023 Grouping into transactions
- Chat messages and web text (free text or pasted table) are **one transaction** (D2-09).
- File import and pasted spreadsheet ranges on the Impor screen: rows with the same date
  and the same `store` or `receipt` value form one transaction; rows without `store` and
  `receipt` are one transaction each. A group is split into transactions of at most 100
  items.
- A group's category: the `category` cell if all rows agree, else BR-019 over the group.
- A group's description: `store` value if present, else the joined row descriptions
  (BR-017 rule 4).
- The user MAY merge or split groups in the preview (SRS-IMP-006); merged rows MUST share a
  date.

### BR-024 Idempotency
| Path | Key | Effect of a repeat |
| ---- | --- | ------------------ |
| Telegram update | Telegram `update_id` per bot | ignored after the first processing (SRS-CHT-009) |
| Chat button (Batalkan, Buang, quick fixes) | callback query ID + target | first result repeated |
| Web draft record, import confirm | client-generated idempotency key (UUID) per household, kept 24 h | first response returned, nothing recorded again |
| Same import content | SHA-256 of the content per household | warning only (SRS-IMP-008) |

### BR-025 Chat corrections
**Target:** the draft or transaction the replied-to bot message is about; without a
reply, the sender's open chat draft (SRS-CHT-004), else the sender's most recent
transaction created by chat (a cancelled one answers "sudah dibatalkan"). A target the
sender may not change (SRS-TRX-010) gets a refusal reply. A correction of a draft fixes
the draft (and records it once nothing blocks it); `batal` on a draft discards it.

**Recognition:** a message is a cancel or correction when it is one of the forms below
on its own line. The bare `teh 25k` form is a correction only as a reply to a bot
message, because the same words are entry text otherwise; `tanggal …`/`tgl …` with a
written amount (`tgl 30 bakso 25k`) is entry text.

| Message (examples) | Effect |
| ------------------ | ------ |
| `batal`, `hapus`, `cancel` | delete the target (SRS-CHT-005) |
| `harga 25k` | set the price of the only item; with several items → asks which |
| `harga teh 25k`, `teh 25k` | set the price of item "teh" (name match: exact ignoring case, else unique prefix) |
| `kategori jajan`, `#jajan` | change category (BR-019 rule 1) |
| `tanggal kemarin`, `tgl 30` | change date (BR-018) |
| `hapus teh` | remove item "teh"; removing the last item → asks to use `batal` |
| `tambah gula 15k` | add the parsed item(s) |
| `ganti teh jadi teh botol` | rename item |

A correction keeps the item's price basis unless a new basis is given (BR-016). After
each change the bot replies with the updated transaction and **Batalkan**.

### BR-026 Chat questions
Recognized by keywords (ignoring case and punctuation), answered with reporting figures
as of today:

| Question (examples) | Answer from |
| ------------------- | ----------- |
| `sisa minggu ini`, `sisa budget minggu ini berapa?`, `target minggu ini` | dashboard: current week target, actual, remaining, status |
| `hari ini habis berapa`, `pengeluaran hari ini` | dashboard pace: today's actual |
| `minggu ini habis berapa` | dashboard: current week actual |
| `bulan ini habis berapa`, `sisa anggaran bulan ini` | dashboard: month actual, budget, remaining |
| `kategori bulan ini`, `paling boros apa` | dashboard: top 5 categories this month |
| `transaksi terakhir`, `catatan terakhir` | ledger recent: last 5 transactions |

A message with an amount token is entry text, not a question, even if it contains these
words (`bakso 15k hari ini`). Unrecognized questions (a message ending in `?` with no
amount) get `/bantuan` examples. The phrases above are recognized before corrections
(SRS-CHT-002), so `kategori bulan ini` is a question, not a category correction; an
unrecognized `…?` is considered only after corrections.

### BR-027 Weekly recap content
For the week Monday..Sunday that just ended (BR-005): actual, target (or "tidak dilacak"),
difference and status as in the weekly report (SRS-RPT-002), top 3 categories, and this
week's target. Without a budget for that week, actual and top categories only.

### BR-028 Channel link security
- Link codes per SRS-CHN-002; at most 5 codes per user per hour.
- `/start` with a code is rate-limited to 10 attempts per Telegram user per hour.
- A chat acts only as the linked user (actor = that user) and only in the household of
  D2-10; every message re-checks membership (SRS-CHN-009). There is no other way to act
  as a user from chat.

### BR-029 Notes-app habits
Seen in the household's own notes (corpus, M7.0):
1. Leading list marks are removed: `- [x]`, `- [ ]`, `[x]`, `-`, `*`, `•`, `1.` and `1)`.
   They carry no meaning for recording.
2. Emoji and symbols with no letters or digits (`✅`, `❌`, `❗️`) are removed.
3. A number in brackets right after the name, with an optional unit, is the
   **quantity**: `Jeruk (4) 3k` = 4 pcs for Rp3.000; `Wortel (3buah) 2k` = 3 pcs.
4. A plain integer directly before an amount token with `k`/`rb`/`jt` or a thousands
   separator is the **quantity** when no other quantity is given: `Telur 6 10k` = 6 pcs
   for Rp10.000.
5. The word `beli` is not part of an item name (`Telur Beli 6 10k` → `Telur`).
6. Text from an unclosed `(` to the end of the line is a note (BR-017 rule 4).

### BR-030 Pasted WhatsApp export
1. A line starting with `[dd/mm/yy, hh.mm.ss] Name:` (also `[dd/mm/yyyy, hh:mm]` and the
   form without brackets `dd/mm/yy hh.mm - Name:`) starts a **message**; the prefix is
   removed and its date is the message's reference date (BR-018).
2. Each message is **one transaction** (D2-14). Lines after a message line without a new
   prefix belong to that message.
3. In chat and in S-06, text with one message is parsed as usual. Text with several
   messages pasted into S-06 gets the banner "Ini ekspor chat dengan N pesan. Buka di
   Impor." and is handed to S-19, which shows one group per message (BR-023).

### BR-031 Price change
1. For each item of a transaction, the **previous purchase** is the most recent item of
   a live transaction in the same household with the same name (ignoring case and
   repeated spaces) and the same unit, dated before the transaction date, or on the
   same date and recorded earlier.
2. **Price change** = this item's unit price − the previous purchase's unit price
   (BR-002 stored unit prices, integer IDR). Zero → no change. No previous purchase → no
   change.
3. Shown as a badge: `↑` for a rise (warning tone), `↓` for a drop (positive tone), and
   the absolute amount in compact form: below Rp1.000 as is (`↑500`), thousands with `k`
   and at most one decimal (`↑2k`, `↓1,5k`), millions with `jt` (`↑1,2jt`). The full text
   is "Naik Rp2.000 dari Rp26.000 (12 Nov)" / "Turun Rp1.000 dari Rp27.000 (12 Nov)".
4. A transaction row with several changed items shows the item with the largest absolute
   change and "+N" for the others; the details list them all.
5. **Month view** (monthly report): for each item name + unit bought in the month, the
   last unit price in the month compared with the last unit price before the month, or,
   for an item first bought this month, with its first unit price this month; only
   non-zero changes, rises first, then by absolute amount.
6. Price changes never block, warn about, or alter a transaction (P3).

---

## 4. Authorization matrix (additions)

MVP 1 matrix ([SRS MVP 1](srs-mvp1.md) §4) applies to every MVP 2 path; "Member" means
the actor of a web request or the linked user of a chat.

| Operation | Owner | Member | Non-member | Unlinked chat |
| --------- | :---: | :----: | :--------: | :-----------: |
| Create/delete own link code, unlink own account | ✓ | ✓ | ✓ (no household needed) | — |
| `parseEntry` | ✓ | ✓ | 404 | — |
| Record from chat, web text or import | ✓ | ✓ | 404 | instructions only |
| Cancel/correct own transaction by chat | ✓ | ✓ | — | instructions only |
| Cancel/correct others' transaction by chat | ✓ | refused | — | instructions only |
| Questions by chat | ✓ | ✓ | — | instructions only |
| Start, preview, confirm an import | ✓ | ✓ | 404 | — |
| Read, preview or confirm another member's import (an import is its creator's working state) | 404 | 404 | 404 | — |
| Turn own recap on/off | ✓ | ✓ | — | — |

---

## 5. Data requirements

| Aspect | Rule |
| ------ | ---- |
| Telegram IDs | Telegram user and chat IDs are 64-bit integers: `BIGINT`, JSON string. |
| Link codes | SHA-256 hash only, with `expires_at`, `used_at`. |
| Update log | Per SRS-CHT-010; text removed after 30 days by a cleanup job, as are the bot's replies (outbox) and chat entries. The rate limit (SRS-CHT-011) counts updates by the time they were processed. |
| Drafts | Stored only for chat drafts awaiting confirmation (≤ 24 h; a closed or expired draft is deleted 7 days after the question, so a late answer still gets "kedaluwarsa") and import previews (≤ 24 h). Web text drafts are not stored. |
| Import history | Household, user, content hash, row count, transaction count, total, confirmed time. |
| Money, quantity, dates | As MVP 1 (SRS MVP 1 §5). |

Tables and owning module: decided with the ADRs, then written in the
[database schema](../05-data/database-schema.md).

## 6. Interface requirements

- New REST operations (contract-first): create/delete link code and read link status,
  `parseEntry`, import `startImport`/`getImport`/`previewImport`/`confirmImport`
  (contracts 1.13.0, 1.14.0), recap setting. Names and shapes are
  decided in the contract.
- Telegram Bot API over HTTPS: `getUpdates`, `sendMessage`, `editMessageText`,
  `answerCallbackQuery`, `setMyCommands`.

## 7. Quality requirements

Summary — normative sources: PRD MVP 2 §5 (NFR-10..NFR-16), constitution §6,
[testing strategy](../08-quality/testing-strategy.md).

- The parser is tested with table-driven tests over every PV vector (Appendix B) and the
  real-message corpus (PRD MVP 2 §6); accuracy on the corpus is reported in CI.
- The Telegram adapter is tested against a fake Bot API server; no test calls Telegram.
- Every new household-scoped operation is in the authorization suite (Q2).

## 8. Release criteria (MVP 2)

1. All `Must` requirements implemented and covered by tests in the traceability matrix.
2. Every parser vector PV-* passes; corpus accuracy ≥ 90% (PRD MVP 2 §6).
3. MVP 1 release criteria still pass (regression).
4. Authorization suite covers every new operation and every chat path.
5. E2E: web text entry, import, and profile linking pass on both viewports; the chat
   journey passes against the fake Bot API.
6. No open `Blocking` open question for MVP 2.

---

## Appendix A. Traceability matrix

| PRD | SRS | Business rules | Stories |
| --- | --- | -------------- | ------- |
| FR-12 | SRS-CHN-001..011 | BR-028 | US-024, US-025 |
| FR-13 | SRS-PRS-001..007, 009 | BR-014..BR-021, BR-029, BR-030 | US-026, US-028 |
| FR-14 | SRS-PRS-003, SRS-WEB-004 | BR-022 | US-027 |
| FR-15 | SRS-PRS-005, SRS-DRF-001..006 | BR-021 | US-026, US-027, US-029 |
| FR-16 | SRS-CHT-001..004, 008..014, SRS-TRX-015, 016 | BR-023, BR-024 | US-025, US-028, US-029 |
| FR-17 | SRS-CHT-005, 006 | BR-025 | US-030, US-031 |
| FR-18 | SRS-PRS-008, SRS-WEB-001..003 | BR-021 | US-026 |
| FR-19 | SRS-IMP-001..011, SRS-TRX-017 | BR-022..BR-024 | US-032, US-033, US-034 |
| FR-20 | SRS-CHT-007 | BR-026 | US-035 |
| FR-21 | SRS-RCP-001..005 | BR-027 | US-036 |
| FR-22 | SRS-PRS-009, 010 | BR-019 | US-026, US-028 |
| FR-23 | SRS-PRC-001..005, SRS-TRX-018, 019, SRS-PRS-009 | BR-031 | US-037 |

## Appendix B. Parser vectors

Today = 2026-12-02 (Wednesday), household timezone `Asia/Jakarta`. History snapshot:
`beras` → Belanja Dapur, unit `kg`; `teh` → Makan & Minum. Sender's last used category:
Lainnya. Active categories: the MVP 1 defaults (PRD MVP 1 FR-07).
Items are written `name, quantity unit, basis price → subtotal`.

| ID | Entry text | Expected draft |
| -- | ---------- | -------------- |
| PV-001 | `teh 10k` | teh, 1 pcs, total 10000 → 10000; Makan & Minum (history); 2026-12-02 |
| PV-002 | `ayam setengah kilo 24k` | ayam, 0.5 kg, total 24000 → 24000 (unit price 48000); Lainnya (last used); today |
| PV-003 | `telur 2kg @28k` | telur, 2 kg, unit 28000 → 56000 |
| PV-004 | `telur 2kg 56k` | telur, 2 kg, total 56000 → 56000 |
| PV-005 | `teh 10k, gula 15k` | 2 items: teh 10000; gula, 1 pcs, total 15000; total 25000; Makan & Minum (history, BR-019 rule 2: teh is the only item with history) |
| PV-006 | `servis motor 1,5jt` | servis motor, 1 pcs, total 1500000 |
| PV-007 | `indomie 3 x 3.500` | indomie, 3 pcs, unit 3500 → 10500 |
| PV-008 | `beras 5 kg 72.500 kemarin` | beras, 5 kg, total 72500; Belanja Dapur (history); 2026-12-01 |
| PV-009 | `sayur 12rb tgl 30` | sayur, 1 pcs, total 12000; 2026-11-30 |
| PV-010 | `bakso 25k senin` | bakso, total 25000; 2026-11-30 |
| PV-011 | `kopi 18k #makan` | kopi, total 18000; Makan & Minum (tag, unique prefix) |
| PV-012 | `kopi 18k #b` | issue `unknown_category` (Belanja Dapur, Belanja) |
| PV-013 | `teh 10` | teh, total 10000, note "dibaca Rp10.000" (D2-13); Makan & Minum (history) |
| PV-014 | `gula` | issue `missing_amount` |
| PV-015 | `martabak 35k besok` | issue `future_date` |
| PV-016 | `selusin telur 30k` | telur, 12 pcs, total 30000 |
| PV-017 | `bawang seperempat 10k` | issue `ambiguous_unit` on bawang |
| PV-018 | `1/2 kg daging 70k` | daging, 0.5 kg, total 70000 |
| PV-019 | `Rp24.000 ayam` | ayam, 1 pcs, total 24000 |
| PV-020 | `parkir 2k (motor)` | parkir, total 2000; description "motor" |
| PV-021 | `teh 10k`⏎`gula 15k`⏎`kemarin` | 2 items, total 25000; 2026-12-01 |
| PV-022 | `teh 10k kemarin`⏎`gula 15k tgl 30` | issue `ambiguous_date` |
| PV-023 | `TEH PUCUK 2 3.500 7.000` | TEH PUCUK, 2 pcs, unit 3500 → 7000 (BR-016 rule 2) |
| PV-024 | Receipt: `INDOMARET CIPUTAT`⏎`TEH PUCUK 2 3.500 7.000`⏎`ROTI 1 12.000 12.000`⏎`DISKON -2.000`⏎`TOTAL 17.000`⏎`TUNAI 20.000`⏎`KEMBALI 3.000` | 2 items: TEH PUCUK 7000; ROTI, 1 pcs, total 10000 (12000 − 2000, note "diskon Rp2.000"); total 17000; stated total 17000, no mismatch; description "INDOMARET CIPUTAT" |
| PV-025 | Same as PV-024 with `TOTAL 19.000` | as PV-024 plus warning `total_mismatch` (stated 19000, draft 17000, difference 2000) |
| PV-026 | Markdown: `\| Nama \| Qty \| Satuan \| Harga \| Total \|`⏎`\|---\|---\|---\|---\|---\|`⏎`\| Telur \| 2 \| kg \| 28.000 \| 56.000 \|`⏎`\| Minyak \| 1 \| l \| 18.500 \| 18.500 \|` | 2 items: Telur 2 kg total 56000; Minyak 1 l total 18500; total 74500 |
| PV-027 | Lumbung table, tab-separated, no header: `Beras⏎5⏎kg⏎14500⏎72500` | Beras, 5 kg, total 72500; Belanja Dapur (history); no issue |
| PV-028 | Headerless `;` table: `Gula;1;kg;15000`⏎`Kopi;2;bungkus;5000` | 2 items read by guess; issue `columns_guessed` |
| PV-029 | `teh 10k; 2 x` | issue `missing_name` on the second part |
| PV-030 | `beli sabun`⏎`???` | issues `missing_amount` (line 1: a name without an amount) and `unparsed_line` (line 2: no letters and no amount) |
| PV-031 | `sayur 12rb 30/11` | sayur, total 12000; 2026-11-30 (`30/11` is a date: no unit follows) |
| PV-032 | `- [x] Jeruk (4) 3k ✅` | Jeruk, 4 pcs, total 3000 (BR-029 rules 1–3) |
| PV-033 | `Telur Beli 6 10k` | Telur, 6 pcs, total 10000 (BR-029 rules 4–5) |
| PV-034 | `jeruk 3k`⏎`tomat 1k`⏎`4k dibayar` | 2 items, total 4000; stated total 4000 |
| PV-035 | `[29/11/26, 21.16.17] Ibu: kangkung 10k` | kangkung, total 10000; 2026-11-29 (BR-030) |
| PV-036 | `Minimarket A`⏎`x3 2.900`⏎`Indomie Mi Goreng 85gr 8.700`⏎`Addeline Minyak Goreng 2L 35.900`⏎`Tunai: 50.000` | Indomie Mi Goreng 85gr, 3 pcs, unit 2900 → 8700; Addeline Minyak Goreng 2L, 1 pcs, total 35900; description "Minimarket A" (receipt mode) |
| PV-037 | `KP BRANDING (M) 1 200 200`⏎`KP BRANDING (M) -1 200 -200`⏎`ULTRA FC 200ML 1 6,300 6,300`⏎`Total Item 2 6,300`⏎`Total Belanja 6,300` | 1 item ULTRA FC 200ML, unit 6300; void note; stated total 6300 (not Total Item) |
| PV-038 | `CIMORY MIX BERRY 225 1 8500 8,500`⏎`FF LOW FAT VAN 225 1 5200 5,200`⏎`HARGA JUAL : 13,700`⏎`DISKON FRISIAN FLAG : (1,300)`⏎`TOTAL : 12,400` | 2 items; issue `ambiguous_discount` (no item name starts with "Frisian" or "Flag") with both items as choices |
| PV-039 | Prices of earlier purchases: `Le Mineral` 1 pcs 25000 on 2026-11-12. Entry `Le Mineral 26k` | Le Mineral 26000; price change +1000 from 25000 (2026-11-12): badge `↑1k` |

When a vector and a rule disagree during implementation, the rule and the vector are
fixed here first, then the code.

---

## Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.8.0 | 2026-12-04 | SRS-RCP-002: a member linked or switched on mid-week gets the ended week's recap at the next check of that week (M10.2a). |
| 1.7.0 | 2026-12-04 | BR-026: question phrases before corrections (`kategori bulan ini`), unknown `…?` after (M10.1). |
| 1.6.0 | 2026-12-04 | §5: retention of chat drafts (7 days after the question), replies and chat entries (30 days); the rate limit counts processed time (M9.4b). |
| 1.5.0 | 2026-12-03 | BR-025: targets include the open draft; recognition of corrections (a bare `name amount` only as a reply; dated entries stay entries) (M9.4a). |
| 1.4.0 | 2026-12-03 | SRS-CHT-004 and BR-024: a fixed chat draft is recorded at once and the question edited into the recorded reply; no **Simpan** button, quick-fix buttons instead (Product Owner, M9.4a). |
| 1.3.1 | 2026-12-03 | §6 `confirmImport` named (contract 1.14.0, M8.2b). |
| 1.3.0 | 2026-12-03 | M8.2a: BR-022 rule 6 numbers in table cells read as written (D2-16) and XLSX number and error cells; SRS-IMP-011 interim deletion; §4 an import is its creator's; §6 import operations named (contract 1.13.0). |
| 1.2.1 | 2026-12-03 | SRS-PRS-008 names the operation (contract 1.12.0). |
| 1.2.0 | 2026-12-03 | From the Go parser (M7.1): receipt mode is not triggered by a plain TOTAL/JUMLAH/BAYAR line; bare numbers are raw in receipt mode; `=amount` and `bayar 79k` are stated totals. |
| 1.1.0 | 2026-12-03 | From the real-message corpus (M7.0): BR-014 bare numbers read as thousands (OQ-20); BR-020 receipt mode (sizes in names, quantity lines, bracket negatives, void lines, stated-total preference, date-time stamps, receipt-level discounts); BR-029 notes-app habits; BR-030 WhatsApp export; price changes (BR-031, SRS-PRC-001..005, SRS-TRX-018, 019); PV-013 changed, PV-032..PV-039 added. |
| 1.0.0 | 2026-12-02 | Accepted by the Product Owner. |
| 0.3.0 | 2026-12-02 | Found while prototyping the parser: `a/b` + unit is a quantity, not a date (BR-018); store-name line only when a later line is an item (BR-020); PV-031 added. |
| 0.2.1 | 2026-12-02 | §1.5 links ADR-0025..0028. |
| 0.2.0 | 2026-12-02 | With user stories MVP 2: BR-018 reference date (chat uses the message's sent date), SRS-CHN-011 hides linking without a token, traceability stories filled. |
| 0.1.0 | 2026-12-02 | First draft from PRD MVP 2 0.2.0: channel link, entry parser, drafts, chat, web text entry, import, weekly recap; BR-014..BR-028; parser vectors PV-001..PV-030; OQ-20 raised. |
