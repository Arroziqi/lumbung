---
name: financial-logic
description: Rules and verification steps for anything that touches money, item subtotals, transaction totals, monthly budgets, weekly segments, adaptive allocation, rollover, or report figures. Use whenever a change could alter a number the user sees.
---

# Financial logic

## Normative sources (read them, do not rely on memory)
- SRS §3 business rules BR-002 (amounts), BR-004..BR-011 (periods, allocation).
- `docs/04-domain/budget-engine.md` (algorithm, operations, triggers, golden vectors).
- ADR-0004 (representation), ADR-0007 (segments, lazy reconciliation).

## Invariants you must preserve
1. Money is integer IDR (`int64`/`BIGINT`). No floats, no `toFixed`, no `Math.round` on
   float money in TS (use integer math).
2. Item subtotal: unit basis `round_half_up(q × p)`; total basis `subtotal = line_total`,
   `unit_price = round_half_up(t ÷ q)`. Quantity in milli-units.
3. `total_amount = Σ subtotal`, computed by the backend.
4. Segments = week ∩ month; targets distributed by days with largest remainder;
   Σ targets = allocatable; negatives → 0.
5. Closed and current targets never change on budget edit or correction; only
   planned segments are rebalanced (reserve = max(current target, current actual)).
6. Rollover on segment becoming current uses actual before the segment start.
7. Actual spending is always read from ledger; never stored in budgeting.
8. All "today" values come from `clock` + household timezone.
9. Targets never block transactions.

## Process
1. Write or update the golden vector(s) first (budget engine §7). New behavior → new TV id.
2. Compute expected numbers independently (small script or by hand) and record them in
   the doc before coding.
3. Implement as pure functions; table-driven tests named `..._TVNNN_...`; add property
   tests for sums and non-negativity.
4. If a rule must change: amend SRS/budget engine (and ADR if structural) first, with the
   user's approval — never change behavior silently in code.
5. Check report consumers (dashboard, weekly, monthly) still match SRS-RPT rules
   (percent 1 decimal, null when divisor is 0).
