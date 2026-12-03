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
| Invariants | The parser is pure and deterministic (SRS-PRS-002); it follows BR-014..BR-022, BR-029, BR-030 and computes BR-031 price changes from the history snapshot; amounts use kernel `money` (BR-002). Ledger stays the only writer of transactions (SRS-DRF-001). |
| HTTP | `POST /households/{householdId}/entry-drafts/parse` (`parseEntry`, any member, nothing stored, SRS-PRS-008) |
| Requirements | SRS-PRS-001..010, SRS-PRC-001; PV-001..PV-039 (`internal/domain/parser/vectors_test.go`); corpus accuracy ≥ 90% (`corpus_test.go`, `contracts/fixtures/entry-corpus.jsonl`). |

## Parser package

`internal/domain/parser`: `Parse(Input) []Draft`, which returns one draft per WhatsApp message (BR-030) and
one draft otherwise. Files: `tokens.go` (amounts, quantities, units, BR-014/015/029),
`dates.go` (BR-018), `messages.go` (BR-030), `receipt.go` (BR-020), `table.go` (BR-022),
`core.go` (free text, receipt lines, discounts, category BR-019, amounts, price changes).
Notes and issues are codes; the Indonesian texts come from the message catalogue
(SRS-CHT-013) in the adapters.
