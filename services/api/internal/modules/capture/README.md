# capture module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Turn chat messages, free text, pasted tables and spreadsheet files into expenses recorded by the ledger (MVP 2, ADR-0025). |
| Owned schema / tables | `capture` — none yet. Links, update log, outbox, drafts and imports arrive in M8–M9. |
| Public contract (`contract.go`) | None (nothing depends on capture, ADR-0025). |
| Published events (`events.go`) | None. |
| Consumed contracts / events | `ledger.HistoryReader` (snapshot, SRS-PRS-009); `household.Resolver` (membership). Later: ledger `TransactionWriter` (M8, M9), identity, reporting. |
| Invariants | The parser is pure and deterministic (SRS-PRS-002); it follows BR-014..BR-022, BR-029, BR-030 and computes BR-031 price changes from the history snapshot; amounts use kernel `money` (BR-002). Import readers treat files as untrusted: standard library only, values only, ADR-0028 limits (enforced by `internal/archtest`). Ledger stays the only writer of transactions (SRS-DRF-001). |
| HTTP | `POST /households/{householdId}/entry-drafts/parse` (`parseEntry`, any member, nothing stored, SRS-PRS-008) |
| Requirements | SRS-PRS-001..010, SRS-PRC-001; SRS-IMP-001..003 (readers; the rest of SRS-IMP in M8.2); PV-001..PV-039 (`internal/domain/parser/vectors_test.go`); corpus accuracy ≥ 90% (`corpus_test.go`, `contracts/fixtures/entry-corpus.jsonl`). |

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
- Not yet used by a use case: the import API arrives in M8.2.
