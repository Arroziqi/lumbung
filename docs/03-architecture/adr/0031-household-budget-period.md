---
id: ADR-0031
title: Household budget period instead of the calendar month
status: Accepted
date: 2026-12-06
deciders: [Product Owner, Tech Lead]
---

# ADR-0031: Household budget period instead of the calendar month

## Context
MVP 1 fixed the budget period to the calendar month (OQ-02, revisit in MVP 3). MVP 3
lets the owner start it on payday, day 1–28 (PRD MVP 3 D3-08, SRS MVP 3 SRS-PER-*,
BR-032, BR-033). Budgets, segments, allocations, revisions, the dashboard, the monthly
report and the recap are all keyed by month today (`calendar.Period` = year + month).

## Decision
1. **Kernel `calendar.Period` becomes a date range** `[Start, End]` with a key = `Start`.
   `PeriodOf(date, startDay)` derives regular periods; `Segments(period)` is unchanged in
   shape (budget engine §2, §9). The calendar month is the case `startDay = 1`.
2. **`budgeting` owns the household's period settings**: the start day, at most one
   pending change, and stored transition periods (the only periods that cannot be
   derived). It offers `PeriodReader.PeriodOf(household, date)` and `Periods(household,
   from, to)` through its public contract; reporting and capture use it.
3. **Existing data**: budgets and allocations keep their rows; the period key becomes the
   start date (`2026-12` → `2026-12-01`), a data-only migration. Past periods are never
   recomputed (SRS-PER-004).
4. **API**: period path parameters accept the start date (`/budgets/2026-11-25`); the
   month form `YYYY-MM` keeps working for start day 1 (contract versioning per API
   guidelines §9, no breaking change).

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Period as a date range keyed by start date (chosen)** | One model for every start day; segments and distribution unchanged; old data maps 1:1 | Kernel type change touches budgeting, reporting, capture and the web |
| Keep months and shift dates by an offset | Small change | Labels and transition periods do not fit; every report needs offset arithmetic |
| Store every period row | No derivation | Many rows, harder to change the start day |

## Consequences
- Golden vectors TV-013..TV-018 (budget engine §9.1) added; TV-001..TV-012 must pass
  unchanged with start day 1.
- The web shows periods by range when the start day is not 1.

## Revisit when
- A household needs weekly or bi-weekly budgets.
