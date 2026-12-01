# ledger module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Categories, transactions and their items of a household. |
| Owned schema / tables | `ledger` — `categories` (migration 0002), `transactions`, `transaction_items` (migration 0003) |
| Public contract (`contract.go`) | `SpendingReader`: `Actual` and `ActualByDay` — Σ total of live transactions in a date range (BR-004), used by budgeting and reporting; `ActualByCategory` — per category, largest first, zero absent (SRS-RPT-005, reporting); `TopItems` — item names grouped ignoring case by spend (SRS-RPT-003, reporting). `TransactionReader.Recent` — the latest live transactions dated on or before a day, with category, item count and title (AC-018-1, reporting) |
| Published events (`events.go`) | `ledger.TransactionRecorded.v1`, `TransactionChanged.v1` (old/new date and total), `TransactionDeleted.v1` — all after commit (SRS-TRX-013); consumed by budgeting (backdated corrections rebalance planned targets, budget engine §4.5) |
| Consumed contracts / events | `household.Resolver` (membership on every route); `identity.UserDirectory` (author names); `household.HouseholdCreated.v1` **sync-in-tx** → seed the nine default categories (SRS-HH-003; registered in bootstrap) |
| Invariants | Every query filters by `household_id` (BR-001); active category names unique per household, case-insensitive (SRS-CAT-003); categories are archived, never deleted (SRS-CAT-004, 005); category changes are owner-only (OQ-06); amounts computed by the server per BR-002 (client totals never read), total = Σ subtotals re-checked by a deferred trigger; transaction date ≤ today in the household timezone (SRS-TRX-003); archived categories refused for new transactions or category changes (409 `category_archived`); edits and deletes by the creator or an owner (SRS-TRX-010); edits need the current `version` (409 `version_conflict`, SRS-TRX-007) and rewrite all items when items are sent (SRS-TRX-008); deletes are soft (`deleted_at`, `deleted_by`) and hidden from every read (SRS-TRX-009) |
| Requirements | SRS-CAT-001..005, SRS-HH-003, US-014 (transactions: SRS-TRX-*, US-009..013) |
| HTTP | `GET`/`POST /households/{householdId}/categories`, `PATCH`/`DELETE /households/{householdId}/categories/{categoryId}`, `GET`/`POST /households/{householdId}/transactions` (list with `from`, `to`, `category_id`, `q`, `page`, `page_size` and a server-computed `summary`), `GET`/`PATCH`/`DELETE /households/{householdId}/transactions/{transactionId}`, `GET /households/{householdId}/item-suggestions` (SRS-TRX-014: last 180 days, prefix → frequency → recency) |
