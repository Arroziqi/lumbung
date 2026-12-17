---
id: PRD-MVP2
title: Product Requirements — MVP 2 Flexible Entry and Conversational Assistant
status: Accepted
version: 1.2.0
owner: Product Owner
last_updated: 2026-12-03
related: [PRODUCT-VISION, PRD-MVP1, SRS-MVP1, GOV-OPEN-QUESTIONS]
---

# Product Requirements Document — MVP 2: Flexible Entry and Conversational Assistant

| Field | Value |
| ----- | ----- |
| Builds on | MVP 1.1 (web app, modules identity, household, ledger, budgeting, reporting, notification) |
| New channel | Telegram bot (WhatsApp later, after deployment, §3.3) |
| Theme | More ways to record, less typing: chat, free text, pasted tables, spreadsheet files |
| Cost | Rp0 (ADR-0013); no paid service, no paid AI |
| Currency / locale / timezone | Unchanged from MVP 1 |

---

## 1. Overview

### 1.1 Background

MVP 1 replaced the notes-app routine with a web form. Recording still means opening
the app and filling fields one by one. The household's real inputs look like this:

- a quick thought while shopping: `ayam setengah kilo 24k`, `teh 10k, gula 15k`;
- a receipt from a shop (for example a minimarket) with 10–30 lines;
- a list the Product Owner already turned into text with their own AI tool (OCR of a
  receipt photo), usually a table;
- older records kept in a spreadsheet.

See [vision](vision-and-roadmap.md) §5, MVP 2.

### 1.2 Objective

MVP 2 makes recording **flexible and effortless**. Household members can:

1. Record expenses by chatting with a Telegram bot, in everyday Indonesian shorthand.
2. Type or paste free text or a table in the web app instead of filling the form.
3. Import many expenses at once from a CSV or Excel file, or from a pasted spreadsheet
   range.
4. Review what was understood before it is saved whenever the input is ambiguous, and
   correct or cancel by chat.
5. Ask the bot simple questions ("sisa budget minggu ini berapa?") and get a weekly
   recap without opening the app.

Every path ends in the same `ledger` transaction with items and the same BR-002 amounts
as MVP 1. Nothing about budgets or reports changes.

### 1.3 Locked product decisions

| # | Decision | Choice |
| - | -------- | ------ |
| D2-01 | First chat channel | Telegram (Product Owner, 2026-12-02). WhatsApp after deployment (§3.3). |
| D2-02 | Understanding text | Deterministic rule-based parser, built to cover real shorthand broadly (§4.2). No AI or LLM in MVP 2 (constitution P6). |
| D2-03 | Receipts and photos | No in-app OCR. The user turns a photo into text with their own tool and pastes or sends the text; the app reads the table formats in §4.3. *Superseded in MVP 3 by D3-15 (photo entry, ADR-0035).* |
| D2-04 | Input paths | Chat (Telegram), free text and pasted tables on the web, file import (CSV, XLSX). |
| D2-05 | Chat features | Record, correct or cancel, ask about spending, weekly recap. |
| D2-06 | Backend authority | Parsing happens on the server; clients show what the server understood (constitution A4). |
| D2-07 | Deployment | MVP 1 production deployment (OQ-09) is on hold until the end; MVP 2 works with the API on the Product Owner's machine (§3.4). |
| D2-08 | Receipt discounts | Folded into the item above them; the draft shows the discount (OQ-15). BR-002 unchanged. |
| D2-09 | Grouping rows | Pasted text and chat = one transaction; file import groups rows by date + store or receipt number, else one per row; preview can merge or split (OQ-16). |
| D2-10 | Household in chat | The household the web opens first (OQ-17, consistent with OQ-11). |
| D2-11 | Weekly recap timing | Monday 07:00 household time; if missed, sent once at the next start within that week (OQ-18). |
| D2-12 | Chat confirmation | Saved at once when nothing is uncertain, reply with **Batalkan**; uncertain drafts are confirmed first (OQ-19). |
| D2-13 | Numbers without `k` | A plain number below 1 000 is read as thousands (`kangkung 10` = Rp10.000), with a visible note (OQ-20, decided from the corpus 2026-12-03). |
| D2-14 | Pasted WhatsApp export | The `[date, time] name:` prefix is removed and gives the date; each message is one transaction (Product Owner, 2026-12-03). |
| D2-15 | Price changes | Each item bought before is compared with its last purchase (same name and unit); rises and drops are shown as a compact badge (↑2k / ↓1k) with details on hover, in chat replies, drafts, the transaction list and detail, the monthly report and the weekly recap (FR-23). |
| D2-16 | Numbers in table cells | A cell of a table (pasted in S-06 or imported in S-19) is read as written: `500` is Rp500; D2-13 applies to free text only. XLSX number cells are used as stored, money rounded half up to whole rupiah (Product Owner, 2026-12-03). |

### 1.4 Principles

Normative source: [constitution](../00-governance/constitution.md) §3. Most relevant:
P1 (recording stays the fastest path in every channel), P4 (every number traceable to a
record), P6 (deterministic rules before AI).

---

## 2. Users and roles

Roles and permissions are unchanged from [PRD MVP 1](prd-mvp1.md) §2.2. A chat
account acts as the household member it is linked to, with that member's role:

| Capability | Owner | Member |
| ---------- | :---: | :----: |
| Link or unlink own Telegram account | ✓ | ✓ |
| Record by chat, free text, pasted table | ✓ | ✓ |
| Import a file | ✓ | ✓ |
| Correct or cancel own expenses by chat | ✓ | ✓ |
| Correct or cancel other members' expenses by chat | ✓ | ✗ |
| Ask spending questions by chat | ✓ | ✓ |
| Receive the weekly recap (opt-out per person) | ✓ | ✓ |

---

## 3. Scope

### 3.1 In scope

1. Telegram account linking to a household member (one-time code from the web app).
2. Entry parser: free text → proposed transactions with items (§4.2).
3. Table formats: delimited text and Markdown tables, with or without a header (§4.3).
4. Entry draft review: see, fix and confirm what was understood, on the web and in chat.
5. Recording by chat, with undo and correction of the last entries.
6. Web "Tulis atau tempel" mode next to the existing entry form.
7. File import (CSV, XLSX) and pasted spreadsheet ranges, with column mapping and a
   preview before anything is saved.
8. Spending questions by chat, answered from existing reports.
9. Weekly recap message by chat.
10. Learning from the household's own history: category and unit guessed from past items
    (extends MVP 1 entry suggestions, SRS-TRX-014).
11. Price change badges: an item's price compared with its last purchase (FR-23).

### 3.2 Out of scope (MVP 2)

WhatsApp (§3.3), in-app OCR or photo reading, voice notes, AI/LLM parsing, income,
recurring expenses, Google Sheets live sync, export, budget changes by chat, monthly
shopping plans with per-item allocations and purchase counts (MVP 4, vision §5), household
management by chat, choosing another household in chat (D2-10), paid services.

### 3.3 Later in MVP 2.x

- **WhatsApp.** The WhatsApp Cloud API needs a Meta business account, a dedicated
  number and a public HTTPS webhook, so it waits for deployment. The parser, drafts and
  chat behavior are channel-neutral, so WhatsApp adds an adapter, not new rules.
- **Telegram photos.** Possible once an OCR approach is decided by ADR; until then a photo
  gets a reply explaining how to send text instead.

### 3.4 Running without deployment

While OQ-09 is on hold the API runs on the Product Owner's machine. The Telegram bot
uses long polling, which needs no public address, so chat works whenever the API runs.
Messages sent while it is off are delivered by Telegram when it starts again (Telegram
keeps them for 24 hours). The weekly recap follows D2-11.

---

## 4. Functional requirements

Numbering continues from MVP 1 (FR-01..FR-11).

### FR-12 Telegram account linking
A signed-in user opens **Hubungkan Telegram** in Profil and gets a one-time code (a
Telegram deep link and a QR code). Opening it in Telegram links that Telegram account to
the user, for the household the web opens first (D2-10). A Telegram account links to at most one user; a user has at most one linked
Telegram account. The user can unlink from Profil or by sending `/putus` to the bot. An
unlinked chat only gets instructions for linking. Codes are single use and expire
(SRS to fix the duration).

### FR-13 Entry parser
The server turns **entry text** into an **entry draft**: one or more proposed
transactions, each with items, a category, a date and a note of anything uncertain. The
parser is deterministic: the same text, household history and date always give the same
draft. Its coverage is in §4.2; it is tested with a shared corpus of real examples
(parser vectors, §6).

### FR-14 Table formats
The parser recognizes a table when the text has one item per line with separators, as
produced by spreadsheets and by AI OCR tools. Details in §4.3.

### FR-15 Entry draft review and confirmation
- In chat, a draft with no uncertain field MUST be saved at once and the reply MUST offer
  **Batalkan** (D2-12). On the web the user presses Simpan.
- A draft with uncertainty is shown first: each item with name, quantity, unit, price,
  subtotal, category and date, and the uncertain fields marked.
- The user fixes fields and confirms. Totals shown are computed by the server (BR-002).
- When the text has a stated receipt total and it differs from the sum of the items, the
  draft shows both and the difference.
- A discount line (`DISKON`, `HEMAT`, `POTONGAN`, a negative amount) is folded into the
  item above it, whose line total becomes the paid amount; the draft shows the discount
  (D2-08).

### FR-16 Recording by chat
- Any linked member sends text; the bot replies with what was recorded (items, total,
  category, date) or with the draft to confirm.
- One message MAY hold many items: one per line, or separated by commas or `;`.
- One message, or one pasted text, is one transaction (D2-09).
- `source` of the transaction is `telegram`.
- Sending the same Telegram message twice (redelivery) never records twice
  (idempotency).

### FR-17 Correction and cancel by chat
- `batal` (or the **Batalkan** button under the bot's reply) deletes the transaction that
  reply was about, with the same rules as MVP 1 delete (soft delete, owner/own).
- Replying to the bot's message with a correction changes that transaction, for example
  `harga 25k`, `kategori jajan`, `tanggal kemarin`, `hapus teh`.
- Without a reply, a correction applies to the sender's most recent transaction from chat.
- Every change follows MVP 1 edit rules (BR-003, history, budget rebalance on past
  corrections).

### FR-18 Web text entry ("Tulis atau tempel")
The S-06 entry sheet gets a second mode next to the form. The user types or pastes text
or a table; the server returns the draft; the user reviews it in the same item list as
detailed entry and saves. The existing form stays the default and is unchanged.

### FR-19 File import
- Under Transaksi, **Impor** accepts a CSV or XLSX file (first sheet, or a chosen sheet)
  or a pasted spreadsheet range.
- The app detects columns from the header (nama/barang, jumlah/qty, satuan, harga,
  total, kategori, tanggal, keterangan, toko, no. nota) and lets the user change the
  mapping.
- A preview shows the transactions that will be created, rows with problems, and the
  grand total. Nothing is saved until the user confirms.
- Rows with the same date and the same store or receipt number form one transaction;
  other rows are one transaction each. The preview lets the user merge or split (D2-09).
- Rows with problems can be fixed or skipped; good rows are saved together in one
  database transaction (constitution D5).
- Importing the same file twice is detected and warned about.
- Limits on rows and file size: SRS (proposal: 1 000 rows, 1 MB).

### FR-20 Spending questions by chat
The bot answers a fixed set of questions with figures from the existing reporting
module: remaining target this week, spent today / this week / this month, remaining
budget this month, top categories this month, and the last few transactions. Questions
it does not recognize get a short list of examples. Answers never compute new figures
outside reporting (P4).

### FR-21 Weekly recap
Every Monday morning (household timezone) each linked member gets last week's summary:
actual vs target, status, top categories, and this week's target. A member can turn it
off with `/rekap mati` or in Profil. If 07:00 passes while the API is not running, the
recap is sent once at the next start within the same week, and skipped after that (D2-11).

### FR-23 Price changes
- When an item is recorded, its unit price is compared with the **last purchase** of the
  same item in the household: same name (ignoring case) and same unit, on an earlier date
  (or earlier the same day).
- A rise or a drop is shown as a **badge**: an arrow and a compact amount (`↑2k`,
  `↓500`), warning tone for rises and positive tone for drops, never color alone. Hover
  or focus shows the details: "Naik Rp2.000 dari Rp26.000 (12 Nov)".
- Shown in: the draft (web) and the chat reply right after recording; the transaction
  list (S-08) and detail (S-09); the monthly report ("Harga berubah bulan ini": item,
  old → new, difference); the weekly recap (the biggest rises).
- Items without an earlier purchase, or bought in a different unit, have no badge.
- The comparison is informational only (P3): it never blocks or changes a transaction.

### FR-22 Learning from history
The parser uses the household's own past items to guess category, unit and typical
price-basis for known item names (same data as SRS-TRX-014 suggestions). It never sends
household data outside the system.

---

### 4.2 Free-text coverage (summary — normative source: [SRS MVP 2](../02-requirements/srs-mvp2.md) BR-014..BR-020)

The rule-based parser MUST handle at least:

| Area | Examples |
| ---- | -------- |
| Amount shorthand | `24k`, `24rb`, `24 ribu`, `24.000`, `24,5k`, `1,5jt`, `1.5 juta`, `Rp24.000`, `rp 24000` |
| Number words | `setengah`, `seperempat`, `satu`, `dua`, … `sepuluh`, `selusin`, `sekilo`, `seons` |
| Quantity and unit | `2 kg`, `500gr`, `1/2 kg`, `0,5kg`, `3 bungkus`, `2x`, `x3`, `1 dus isi 12` |
| Unit price vs line total | `telur 2kg @28k` (unit price), `telur 2kg 56k` (line total), `3 x 5k` |
| Several items | one per line; `teh 10k, gula 15k`; `teh 10k; gula 15k` |
| Date | `kemarin`, `tadi`, `senin`, `tgl 30`, `30/11`, `2026-11-30`; default today (household timezone); never in the future (D-11) |
| Category | `#makan` or `kategori makan` (unique prefix of an active category); otherwise from history (FR-22), else the household's last used category |
| Notes | text after `--`, in brackets at the end, or after an unclosed `(` becomes the description |
| Notes-app habits | checklist marks (`- [x]`, `- [ ]`, bullets) and emoji are ignored; `(4)` / `(3buah)` after a name is a quantity; `telur 6 10k` = 6 for Rp10.000; the verb `beli` is not part of the name; `79k dibayar` is the amount paid (stated total) |
| WhatsApp export | `[29/11/26, 21.14.15] Nama:` prefix removed; its date used; one message = one transaction (D2-14) |
| Receipt header and footer | store name, `TOTAL`, `TUNAI`, `KEMBALI`, `PPN` lines are recognized and not taken as items; `Total Belanja` beats `Total Item`; date-time stamps give the date |
| Receipt lines | a quantity line `x3 2.900` before an item; sizes such as `85gr`, `2L`, `200ML` stay in the product name; amounts in brackets `(1,300)` are negative; a line with quantity `-1` cancels the same line above |

Anything not understood is reported as an uncertain field, never guessed silently.

### 4.3 Table formats (summary — normative source: [SRS MVP 2](../02-requirements/srs-mvp2.md) BR-022)

| Format | Example line |
| ------ | ------------ |
| Markdown table (typical AI OCR output) | `\| Telur \| 2 \| kg \| 28.000 \| 56.000 \|` |
| Tab-separated (copy from a spreadsheet) | `Telur⇥2⇥kg⇥28000⇥56000` |
| Pipe, semicolon or comma separated | `Telur;2;kg;28000;56000` |
| CSV file, XLSX file | header row + one row per item |

- With a header row, columns are matched by name (Indonesian and English synonyms).
- Without a header, columns are guessed from content and shown for confirmation.
- The Product Owner MAY instruct their own AI tool to produce the **Lumbung table**: a
  documented column order (`nama | jumlah | satuan | harga | total`, optional
  `kategori | tanggal`) that the parser always accepts without guessing. The app shows
  this format and a copyable prompt on the import screen.

---

## 5. Non-functional requirements

MVP 1 NFR-01..NFR-09 still apply. Additions:

| ID | Area | Requirement |
| -- | ---- | ----------- |
| NFR-10 | Parser determinism | Same input, history and date always give the same draft; the parser is a pure function with table-driven tests (constitution Q1). |
| NFR-11 | Parser performance | Parsing a 50-line text ≤ 50 ms p95 server side; a 1 000-row import preview ≤ 2 s. |
| NFR-12 | Chat responsiveness | Bot reply ≤ 2 s after Telegram delivers the message, while the API is running. |
| NFR-13 | Idempotency | Redelivered chat messages and repeated import confirmations never create duplicates. |
| NFR-14 | Chat security | Bot token only in configuration; chat identity proven only by the one-time link; a chat never reaches another household's data (Q2 extended to chat). |
| NFR-15 | Privacy | Message text is used only to build the draft; raw messages are kept only as long as needed for idempotency and debugging (SRS to fix the period). |
| NFR-16 | Cost | No paid API, no paid tier (ADR-0013). Telegram Bot API is free. |

---

## 6. Success metrics

| Measure | MVP 2 target |
| ------- | ------------ |
| Record a single item by chat | ≤ 5 seconds from opening the chat |
| Parser accuracy on the real-message corpus | ≥ 90% of messages give the intended draft without correction |
| Receipt of 20 lines (pasted table) | Recorded in ≤ 1 minute including review |
| Import of a 100-row spreadsheet | ≤ 2 minutes from file to saved, including mapping |
| Duplicates from redelivery or re-import | 0 |

The corpus of real messages is collected from the household's own notes before the
parser is built (delivery plan).

---

## 7. Architecture impact (indicative; decided by ADRs)

| Need | Likely addition |
| ---- | --------------- |
| Parser, drafts, import | A new module (working name `capture`) that depends on ledger's public contract; ledger stays the only writer of transactions. |
| Telegram | A channel adapter (bot client, long polling now, webhook after deployment), linking table, idempotency keys. |
| Weekly recap | First scheduled job; OQ-03 said a worker comes when MVP 2 needs it. |
| XLSX reading | A Go library through an ADR and a tech-radar row (constitution A6). CSV uses the standard library. |
| `source` values | `ck_transactions_source` gains `telegram` (and later `whatsapp`, `import`?) — SRS decides whether import is a source. |
| Events | Possibly a transactional outbox for chat replies after commit (vision §5). |

---

## 8. Open questions

OQ-15..OQ-19 were raised by version 0.1.0 and resolved by the Product Owner on
2026-12-02 (D2-08..D2-12). See [open questions](../00-governance/open-questions.md).

---

## 9. Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.2.0 | 2026-12-03 | D2-16 numbers in table cells are read as written (M8.2a). |
| 1.1.0 | 2026-12-03 | From the real-message corpus (M7.0): D2-13 numbers without `k` (OQ-20), D2-14 WhatsApp export, D2-15 + FR-23 price change badges; notes-app and receipt coverage in §4.2; monthly shopping plans moved to MVP 4. |
| 1.0.0 | 2026-12-02 | Accepted by the Product Owner. |
| 0.2.1 | 2026-12-02 | §4.2/§4.3 link to SRS MVP 2; category hint wording aligned with BR-019. |
| 0.2.0 | 2026-12-02 | OQ-15..OQ-19 resolved (recommendations accepted): D2-08..D2-12 added; FR-12, FR-15, FR-16, FR-19, FR-21 and §3 updated. |
| 0.1.0 | 2026-12-02 | First draft from the Product Owner's MVP 2 direction: Telegram first, rule-based parser, flexible input (chat, text, tables, CSV/XLSX), correction, questions, weekly recap; deployment on hold. |
