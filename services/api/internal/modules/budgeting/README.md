# budgeting module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Monthly budgets and adaptive weekly targets (budget engine). |
| Owned schema / tables | `budgeting` — `monthly_budgets`, `monthly_budget_revisions`, `weekly_allocations`, `weekly_allocation_revisions` (migration 0002) |
| Public contract (`contract.go`) | `BudgetReader.Budget(actor, period)` for reporting: the budget reconciled under its row lock (like `getBudget`), with segments (M4.1) |
| Published events (`events.go`) | none |
| Consumed contracts / events | `household.Resolver` (membership on every route; also the household timezone for event handlers, resolved through the event's actor — no new household contract), `ledger.SpendingReader.ActualByDay` (actual spending, read once per operation), `identity.UserDirectory` (revision authors); `ledger.TransactionRecorded.v1`, `TransactionChanged.v1` (old and new date), `TransactionDeleted.v1` **after commit** → `RebalanceOnCorrection` (`internal/adapters/subscribers`) |
| Invariants | Integer IDR only; Σ targets = allocatable, targets ≥ 0 or NULL (untracked) (BR-009, SRS-BUD-009); closed and current targets never change on a budget change or correction (SRS-BUD-005); rollovers run lazily and idempotently before every read or write (ADR-0007); every target change is a revision (SRS-BUD-008) |
| Requirements | SRS-BUD-001..011, BR-005..BR-011, US-015..US-017 |
| Engine | `internal/domain`: `Distribute` (BR-009), `InitialAllocation` (BR-006), `OpenSegment` (BR-008), `Reconcile` (ADR-0007), `RebalanceFuture` (BR-007). Pure; actual spending is a function argument. Golden vectors TV-001..TV-012 of `docs/04-domain/budget-engine.md` §7 are its tests. |
| Corrections | Budget engine §4.5: a ledger date in the current period (household timezone) before the current segment's start → lock, `Reconcile`, `RebalanceFuture(transaction_correction)` with the event's actor as `triggered_by` (TV-009, AC-011-4). Current-segment, past- and future-period dates change nothing (AC-016-4). Idempotent (a replay finds no target to change); never fails the ledger request (SRS-BUD-011: after commit, bus retries ×3 then logs, ADR-0006). A missed correction (actor no longer a member, handler failure) heals at the next rollover, which redistributes from actual spending. |
| HTTP | `GET /households/{householdId}/budgets?year=`, `GET`/`PUT /households/{householdId}/budgets/{period}`, `GET /households/{householdId}/budgets/{period}/revisions` — reads reconcile first; `PUT` is owner-only, ≤ 12 months ahead |
