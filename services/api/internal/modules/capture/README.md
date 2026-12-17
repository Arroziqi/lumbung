# capture module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Turn chat messages, free text, pasted tables, spreadsheet files and photos into expenses recorded by the ledger (MVP 2, ADR-0025; photos MVP 3, ADR-0035). |
| Owned schema / tables | `capture.imports` (imports in progress, 24 h, creator only), `capture.import_records` (summaries of confirmed imports), `capture.telegram_updates` (update log), `capture.outbox` (chat replies), `capture.link_codes` and `capture.channel_links` (Telegram links), `capture.chat_drafts` and `capture.chat_entries` (chat recording); database schema §6a. |
| Public contract (`contract.go`) | None (nothing depends on capture, ADR-0025). |
| Published events (`events.go`) | None. |
| Consumed contracts / events | `ledger.HistoryReader` (snapshot, SRS-PRS-009); `household.Resolver` (membership). `ledger.TransactionWriter.RecordMany` (import confirm, SRS-TRX-017), `Record`, `Get`, `Update` and `Delete` (chat, SRS-TRX-016), `RecordIncome`, `UpdateIncome` and `ledger.HistoryReader.Income` (income by chat, BR-036); `household.Primary` (a chat user's household and role, D2-10); `identity.UserDirectory` (names in bot replies). `reporting.OverviewReader` (chat questions, SRS-CHT-007), `reporting.RecapReader` (weekly recap, SRS-RCP-005). |
| Invariants | The parser is pure and deterministic (SRS-PRS-002); it follows BR-014..BR-022, BR-029, BR-030 and computes BR-031 price changes from the history snapshot; amounts use kernel `money` (BR-002). Import readers treat files as untrusted: standard library only, values only, ADR-0028 limits (enforced by `internal/archtest`). Ledger stays the only writer of transactions (SRS-DRF-001). |
| HTTP | `POST /households/{householdId}/entry-drafts/parse` (`parseEntry`, any member, nothing stored, SRS-PRS-008); `POST …/entry-drafts/parse-photo` (`parseEntryPhoto`, any member, multipart, nothing stored, SRS-PHO-001); `POST …/imports` (`startImport`, any member; the body is the file or pasted text), `GET …/imports/{importId}` (`getImport`), `POST …/imports/{importId}/preview` (`previewImport`), `POST …/imports/{importId}/confirm` (`confirmImport`, `Idempotency-Key` required); the import's creator only. `GET`/`DELETE /me/telegram`, `POST /me/telegram/link-code` (the caller's own link, M9.3) |
| Requirements | SRS-PRS-001..010, SRS-PRC-001; SRS-IMP-001..011; PV-001..PV-039 (`internal/domain/parser/vectors_test.go`); corpus accuracy ≥ 90% (`corpus_test.go`, `contracts/fixtures/entry-corpus.jsonl`). |

## Parser package

`internal/domain/parser`: `Parse(Input) []Draft`, which returns one draft per WhatsApp message (BR-030) and
one draft otherwise. Files: `tokens.go` (amounts, quantities, units, BR-014/015/029),
`dates.go` (BR-018), `messages.go` (BR-030), `receipt.go` (BR-020), `table.go` (BR-022),
`core.go` (free text, receipt lines, discounts, category BR-019, amounts, price changes).
Notes and issues are codes; the Indonesian texts come from the message catalogue
(SRS-CHT-013) in the adapters.

## Import readers (M8.1)

- `internal/domain/sheet`: the table read from a source before mapping (`Table`, `Row`,
  `Cell` with kind text/number/bool/error), the SRS-IMP-002 limits (`LimitError` names
  the limit; readers accept `MaxRows` = 1 000 data rows + 1 header row, and the exact
  data-row count is checked after mapping), `ErrUnreadable`/`ErrNotUTF8`, and
  `SerialDate` (Excel serial dates, 1900 system with the Lotus quirk or 1904).
- `internal/adapters/xlsx` (ADR-0028): `Open(data)` → `Workbook{Sheets, Date1904}`,
  `Read(index)` → `sheet.Table`. Cached values only; numbers stay digit strings
  (trailing zero fractions dropped: `75000.0` → `75000`). Limits: 1 MB file, 100 ZIP
  entries, 20 MB per XML part and 50 MB per file uncompressed, no DOCTYPE, parts only
  under `xl/`. Fixtures in `testdata/` (see its README) and `FuzzRead`.
- `internal/adapters/delimited`: `ReadCSV(data)` and `ReadPasted(text)` (SRS-IMP-001,
  003): UTF-8 with optional BOM, delimiter detected among `,` `;` tab `|` from the first
  20 lines, RFC 4180 quoting (stray quotes in unquoted cells kept), `FuzzReadCSV`.

## Import preview (M8.2a)

- `internal/domain/importing`: `Propose` (header, proposed mapping, samples; >1 000 data
  rows is a `LimitError`), `CheckMapping` (SRS-IMP-004), `BuildPreview` (per-row dates:
  date column, Excel serial or the default date; BR-023 groups by date + store or receipt,
  newest first, at most 100 rows each; each group parsed by `parser.ParseRows` with the
  table rules of BR-022, D2-16), `WhatsApp` (one group per message, BR-030).
- `internal/app/imports.go`: `StartImport` (kind from media type and first bytes; holds the
  upload 24 h; deletes expired imports), `GetImport` (sheet choice), `PreviewImport`.
  Readers are wired in `module.go`.

## Edits and confirmation (M8.2b)

- Edits (`importing.Edits`, SRS-IMP-006) are not stored: the client sends them with every
  preview and with the confirmation, and the server rebuilds the preview each time. Order:
  fixes (a cell per row and column; a missing column such as `category` is added), skip,
  BR-023 grouping, splits, joins (same date only). A WhatsApp export takes text fixes and
  skips only.
- `ConfirmImport` (`internal/app/confirm.go`): repeat key → first summary; rebuild; refuse
  blocking issues (`has_issues`); in one unit of work lock the import, `RecordMany`,
  insert the summary, delete the import (SRS-IMP-007, 011). The duplicate warning is the
  latest summary with the same content hash in the household (SRS-IMP-008).

## Telegram channel (M9.2)

- `internal/adapters/telegram`: `Client` (Bot API on `net/http`, the token never in logs
  or errors), `Poller` (session advisory lock `capture.telegram_poller`, offset = last
  logged update + 1, backoff 1–30 s, stops on 401), `Incoming` (update → app input).
- `internal/adapters/telegram/fakebot`: the fake Bot API (ADR-0029).
- `internal/app/chat.go`: `HandleUpdate` (log + replies in one transaction; until M9.3
  every private sender gets the linking instructions, groups get "chat pribadi" only),
  `DeliverReplies` (outbox, after each polled batch and every 5 s via the job
  `capture.reply-retry`). Bot copy: `internal/domain/chat` (SRS-CHT-013).
- `module.go`: `Jobs()` and `Background()` (the poller) when a token or the fake is set;
  otherwise chat is disabled with one warning (SRS-CHN-011).

## Telegram links (M9.3)

- `internal/app/links.go`: `GetTelegramStatus`, `CreateLinkCode` (128-bit URL-safe code,
  hash only, 10 min, newest only, 5 per hour), `Unlink`. `HandleUpdate` (chat.go) adds
  `/start <code>` (BR-028: 10 attempts per hour; a code for a user other than the one
  this Telegram account is linked to is refused and stays usable), `/start`, `/putus`,
  and the household check per message (D2-10, SRS-CHN-009). A repeated update rolls its
  transaction back, so a link or unlink never happens twice.
- `internal/adapters/postgres/links.go`; bot copy in `internal/domain/chat`.

## Chat recording (M9.4a)

- `internal/app/chat_record.go`: a linked member's message is classified (SRS-CHT-002):
  a button, a command, a cancel or correction (`domain/chat.ParseCommand`, BR-025; a
  bare `name amount` only as a reply), otherwise entry text. Entry text is parsed into
  one transaction; without blocking issues it is recorded at once through
  `ledger.TransactionWriter.Record` in the update's unit of work and answered with
  **Batalkan** (SRS-CHT-003); otherwise it becomes a draft and the bot asks, with
  quick-fix buttons and **Buang** (SRS-CHT-004). A typed correction or a button fixes the
  draft (`domain/parser.Apply`); as soon as nothing blocks it, it is recorded. Drafts
  expire after 24 h (SRS-DRF-006). **Batalkan** and `batal` delete through
  `TransactionWriter.Delete` (creator or owner, SRS-CHT-005).
- Targets (BR-025): a reply targets what the replied-to bot message is about (outbox
  `subject_id` + `sent_message_id`); without a reply, the open draft, else the sender's
  last chat entry.
- Buttons: `x:<transaction>` Batalkan, `b:<draft>` Buang, `f:<draft>:<rev>:<issue>:<choice>`
  a quick fix (a stale revision is refused).
- `internal/adapters/postgres/chat_state.go`; bot copy and formats in `internal/domain/chat`.

## Chat corrections, limits and cleanup (M9.4b)

- Corrections of recorded transactions (`correctEntry`): read through
  `TransactionWriter.Get`, apply the same draft fix (`parser.Apply`, keeping price bases),
  write through `TransactionWriter.Update` at the read version; a version conflict is
  retried once on the latest version (SRS-CHT-006). A fix that would leave a blocking
  issue (an unknown category) changes nothing and lists the choices (AC-031-10). The reply
  is "✏️ Diubah" with **Batalkan**; the entry's summary follows.
- Rate limit (`HandleUpdate.limit`, SRS-CHT-011): 30 updates a minute per Telegram user
  from the update log; then one "terlalu cepat" a minute, otherwise silence.
- Photos and files get the S-20 text; CSV/XLSX documents point to Impor (SRS-CHT-008).
  `/bantuan` lists examples (SRS-CHT-014).
- Job `capture.cleanup` (hourly, always registered; `internal/app/cleanup.go`): texts,
  replies and entries after 30 days, drafts 7 days after the question, link codes after a
  day, expired imports (SRS-CHT-010, SRS-IMP-011).

## Chat questions (M10.1)

- `domain/chat.ParseQuestion` (BR-026): keywords ignoring case and punctuation; text with
  a written amount is an entry; other text ending in "?" is an unknown question. BR-026
  phrases are checked before corrections (`kategori bulan ini` is a question); an unknown
  "…?" only after them.
- `internal/app/questions.go`: answers from `reporting.OverviewReader` only (week, today,
  month, top categories, recent with the recorder's name); texts in `domain/chat`.

## Weekly recap (M10.2a)

- Job `capture.weekly-recap` (every 5 minutes while chat runs; `internal/app/recap.go`):
  for each member with the recap on, once this week's Monday 07:00 has passed in the
  household timezone and `last_recap_week` is before this Monday, claim the week
  (conditional update, SRS-RCP-003) and queue the recap of the week before through the
  outbox. Only the current week can be claimed, so a week missed entirely is skipped
  (D2-11). Figures from `reporting.RecapReader`; text in `domain/chat/recap.go`.
- `/rekap nyala|mati` in the chat and `PATCH /me/telegram` (`updateTelegramLink`) in
  Profil switch it (SRS-RCP-004); `GET /me/telegram` returns `recap_enabled`.
- Tests and E2E trigger the job through the fake Bot API (`POST /recap?chat_id=`, ADR-0029).

## Income by chat (M12.2)

- `domain/parser/income.go` (BR-036): `ParseIncome` reads `+5jt gaji` / `+ 5jt`
  (amount right after `+`, a bare number below 1 000 read as thousands), `#tag` or
  `kategori …`, a word naming an income category, else the last used income category,
  else Lainnya; a date expression sets the date. `LooksLikeIncome` finds income words
  (`gaji`, `pemasukan`, `transfer masuk`, `bonus`, `thr`) with an amount and no `+`.
- `internal/app/chat_income.go`: `+…` is recorded at once with **Batalkan**; income words
  are kept as a chat draft and asked "Ini pemasukan?" with **Pemasukan** (`i:<draft>`,
  records income) and **Pengeluaran** (`e:<draft>`, the expense flow). `batal` deletes an
  income entry like any chat entry; `harga`, `kategori`, `tanggal` correct it through
  `UpdateIncome`; item commands are refused.
- `sisa uang` / `pemasukan bulan ini` (SRS-CHT-015) answer from `OverviewReader`'s
  savings: "Periode 1–31 Des: pemasukan …, pengeluaran …, sisa … (74,0%)"; without
  income, sisa "—" and no rate.

## Photo entry (M17.1, ADR-0035)

- `internal/domain/photo` (BR-039): one pure function per step, each with its own table
  tests — `ImageType` (JPEG/PNG/WebP by content), `Amount` (rule 1), `Rows` (rule 2:
  join a label or an item and its value, which OCR returns as separate lines), `KindOf`
  (rule 3), `PaymentAmount` and `Payee` (rules 4, 6), `DateIn` (rule 5), `ReadCaption`
  (rule 7), `ReceiptText` (rule 8b) and `Compose` (rule 8), which only chains them. The
  composed text goes through the entry parser unchanged.
- `internal/adapters/ocr`: client of the self-hosted `ocr-struk` service (`OCR_URL`,
  `POST /api/v1/ocr`, 10 s timeout; 400/422 → `ErrImageUnreadable`, anything else →
  `ErrOCRUnavailable`). `ocr/fakeocr` (`OCR_FAKE=true`, `APP_ENV=test`): answers from
  `fixtures/<file name>.txt`; `unreadable.*` and `offline.*` give the two errors.
- `internal/app/photo.go`: `ParsePhoto` validates (SRS-PHO-001), reads, composes, parses
  like `ParseEntry` and sets the description; no OCR configured → 503 `ocr_unavailable`.
  Neither the image nor the text is stored or logged (SRS-PHO-002).
- Telegram photos (M17.2) will call the same use case.
