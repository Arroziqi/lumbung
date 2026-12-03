# capture module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Turn chat messages, free text, pasted tables and spreadsheet files into expenses recorded by the ledger (MVP 2, ADR-0025). |
| Owned schema / tables | `capture.imports` (imports in progress, 24 h, creator only), `capture.import_records` (summaries of confirmed imports), `capture.telegram_updates` (update log), `capture.outbox` (chat replies), `capture.link_codes` and `capture.channel_links` (Telegram links); database schema §6a. Chat drafts arrive in M9.4. |
| Public contract (`contract.go`) | None (nothing depends on capture, ADR-0025). |
| Published events (`events.go`) | None. |
| Consumed contracts / events | `ledger.HistoryReader` (snapshot, SRS-PRS-009); `household.Resolver` (membership). `ledger.TransactionWriter.RecordMany` (import confirm, SRS-TRX-017); `household.Primary` (a chat user's household, D2-10); `identity.UserDirectory` (names in bot replies). Later: `Record`/`Update`/`Delete` (M9), identity, reporting. |
| Invariants | The parser is pure and deterministic (SRS-PRS-002); it follows BR-014..BR-022, BR-029, BR-030 and computes BR-031 price changes from the history snapshot; amounts use kernel `money` (BR-002). Import readers treat files as untrusted: standard library only, values only, ADR-0028 limits (enforced by `internal/archtest`). Ledger stays the only writer of transactions (SRS-DRF-001). |
| HTTP | `POST /households/{householdId}/entry-drafts/parse` (`parseEntry`, any member, nothing stored, SRS-PRS-008); `POST …/imports` (`startImport`, any member; the body is the file or pasted text), `GET …/imports/{importId}` (`getImport`), `POST …/imports/{importId}/preview` (`previewImport`), `POST …/imports/{importId}/confirm` (`confirmImport`, `Idempotency-Key` required); the import's creator only. `GET`/`DELETE /me/telegram`, `POST /me/telegram/link-code` (the caller's own link, M9.3) |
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
