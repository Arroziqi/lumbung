---
id: ADR-0007
title: Adaptive allocation with day-proportional segments and lazy reconciliation
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0007: Adaptive allocation with day-proportional segments and lazy reconciliation

## Context
Product decisions D-02 (adaptive), D-03 (calendar weeks), D-07 (recalculate future on
budget change), D-09 (split weeks across months). Targets must be snapshots
(history), yet adapt to actual spending. There is no scheduler in MVP 1.

## Decision
1. A week is split into **segments** by month. Each segment belongs to one monthly
   budget and stores its own target (`budgeting.weekly_allocations`).
2. Targets are distributed **proportionally to segment days** with the largest-
   remainder method (BR-009), so totals are exact.
3. Rebalance triggers: budget creation (BR-006), segment becoming current — rollover
   (BR-008), budget change and backdated ledger change — future-only (BR-007).
4. `closed` and `current` targets are never changed by budget edits or corrections.
5. Actual spending is **never stored** in budgeting; it is always read from ledger.
6. **Lazy reconciliation**: before any budget read or write, `Reconcile(budget, today)`
   advances segment statuses and performs pending rollovers in chronological order,
   under `SELECT … FOR UPDATE` on the monthly budget row. It is idempotent.
7. Every target change writes an immutable revision with reason.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| Equal split per week (÷4) | Simple | Months have 4–6 partial weeks; wrong at boundaries |
| Compute targets on the fly, no snapshots | No state | History changes when data changes (violates P5) |
| Scheduler closes weeks at Monday 00:00 | Timely | Needs worker infra; timezone per household |
| **Snapshots + lazy reconcile** | Correct, no infra | Rollover timing = first read of the week |

## Consequences
+ Deterministic, testable (golden vectors TV-001..TV-012).
− Rollover uses ledger data known at reconciliation time; a later correction to an
  earlier week only affects planned segments (BR-007). Documented in budget engine.

## Revisit when
Proactive notifications (MVP 2) need rollover at a precise time → add a worker that
calls the same `Reconcile`.
