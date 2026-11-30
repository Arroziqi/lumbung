# ledger module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Categories, transactions and their items of a household. |
| Owned schema / tables | `ledger` — `categories` (migration 0002), `transactions`, `transaction_items` (migration 0003) |
| Public contract (`contract.go`) | none yet (`SpendingReader` arrives for budgeting/reporting) |
| Published events (`events.go`) | `ledger.TransactionRecorded.v1` (after commit, SRS-TRX-013); `TransactionChanged/Deleted` with edit and delete |
| Consumed contracts / events | `household.Resolver` (membership on every route); `identity.UserDirectory` (author names); `household.HouseholdCreated.v1` **sync-in-tx** → seed the nine default categories (SRS-HH-003; registered in bootstrap) |
| Invariants | Every query filters by `household_id` (BR-001); active category names unique per household, case-insensitive (SRS-CAT-003); categories are archived, never deleted (SRS-CAT-004, 005); category changes are owner-only (OQ-06); amounts computed by the server per BR-002 (client totals never read), total = Σ subtotals re-checked by a deferred trigger; transaction date ≤ today in the household timezone (SRS-TRX-003); archived categories refused for new transactions (409 `category_archived`) |
| Requirements | SRS-CAT-001..005, SRS-HH-003, US-014 (transactions: SRS-TRX-*, US-009..013) |
| HTTP | `GET`/`POST /households/{householdId}/categories`, `PATCH`/`DELETE /households/{householdId}/categories/{categoryId}`, `POST /households/{householdId}/transactions` |
