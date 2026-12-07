# reporting module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Read-only dashboard and weekly/monthly reports (US-018..US-021). |
| Owned schema / tables | none — reporting stores nothing; every figure is computed on read |
| Public contract (`contract.go`) | `OverviewReader.Overview` — the dashboard as of today for a member (today's spending, month budget/actual/remaining, current week target/actual/remaining, top 5 categories, last 5 transactions with their recorder), computed by the same `GetDashboard` use case, with the period's savings (income, spending, net, rate; SRS-INC-006); capture's chat questions (BR-026, SRS-CHT-007, SRS-CHT-015). `RecapReader.WeekRecap` — an ended week as in the weekly report (actual, target, difference, over), its top 3 categories, up to 3 price rises (SRS-PRC-005) and the next week's target (BR-027, SRS-RCP-005). The monthly report carries "Harga berubah bulan ini" (SRS-PRC-004) |
| Published events (`events.go`) | none |
| Consumed contracts / events | `household.Resolver` (membership and household timezone on every route), `ledger.SpendingReader` (`ActualByDay` once per request, `ActualByCategory`, `TopItems`, `PriceChanges`), `ledger.IncomeReader.Income` (dashboard savings, SRS-INC-006), `ledger.TransactionReader.Recent`, `budgeting.BudgetReader.Budget` (reconciles first, ADR-0007), `budgeting.PeriodReader` (the household's budget periods: dashboard period, weeks across periods, period report key, ADR-0031, SRS-PER-003, 005). No events. |
| Invariants | Integer IDR only; percents are integer tenths with one decimal, half away from zero, null when the divisor is 0 (SRS-RPT-004, 005); deleted transactions never count (SRS-RPT-006); "today" is the household's (BR-005); no direct table access (SRS-RPT-007) |
| Requirements | SRS-RPT-001..008, budget engine §5, US-018 (M4.1); US-019 (M4.2), US-020, US-021 (M4.3) |
| Figures | `internal/domain` (pure): `WeekView` (budget engine §5; week status from the whole week, OQ-13), `WeekChange` (SRS-RPT-004), `MonthFigures`, `Breakdown` (SRS-RPT-005), `MonthPace` (SRS-RPT-008), `SavingsFigures` (SRS-INC-006), `Weekly` (SRS-RPT-002, 004), `MonthWeeks` (SRS-RPT-003, BR-011), `Percent`. |
| HTTP | `GET /households/{householdId}/dashboard?date=` (any member; `date` default today, not future, not before 2000-01-01); `GET /households/{householdId}/reports/weekly?from=&to=` (any member; whole weeks, ≤ 26); `GET /households/{householdId}/reports/monthly?period=` (any member) |
