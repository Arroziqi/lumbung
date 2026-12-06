---
id: BUDGET-ENGINE
title: Budget Engine Specification
status: Accepted
version: 1.1.0
owner: Tech Lead
last_updated: 2026-12-06
related: [SRS-MVP1, ADR-0007, DOMAIN-MODEL]
---

# Budget Engine Specification

Normative specification of how weekly targets are produced. Business rules BR-005 to
BR-011 in the SRS are the summary; this document is the algorithm. The golden test
vectors (TV-xxx) in §7 MUST be implemented as automated tests in
`services/api/internal/modules/budgeting/internal/domain`.

## 1. Concepts

```mermaid
flowchart LR
  P["Period (month)<br/>2026-11"] --> S1["Segment Nov 1<br/>(week of Oct 26)"]
  P --> S2["Nov 2–8"]
  P --> S3["Nov 9–15"]
  P --> S4["Nov 16–22"]
  P --> S5["Nov 23–29"]
  P --> S6["Nov 30<br/>(week of Nov 30)"]
  W["Week Nov 30 – Dec 6"] --> S6
  W --> D1["Dec 1–6<br/>(Dec budget)"]
```

| Concept | Definition |
| ------- | ---------- |
| Period | Calendar month `[first, last]`. From MVP 3 the household's budget period (BR-032, §9); with start day 1 it is the calendar month. |
| Week | Monday..Sunday; ID = its Monday (`week_start`). |
| Segment | `[max(week_start, period.first), min(week_start+6, period.last)]`. `days = end − start + 1` (1..7). |
| Status | `closed`: `end < today`; `current`: `start ≤ today ≤ end`; `planned`: `start > today`. |
| Target | Integer ≥ 0, or `NULL` = untracked (segment ended before the budget existed). |
| Actual | `ledger.SpendingReader.Actual(household, from, to)` — never stored here. |

## 2. Segment generation

```
segments(period):
  d ← period.first
  result ← []
  while d ≤ period.last:
      ws  ← monday_on_or_before(d)
      end ← min(ws + 6 days, period.last)
      result.append(Segment{week_start: ws, start: d, end: end, days: end − d + 1})
      d ← end + 1 day
  return result      # 4..6 segments, contiguous, covering the period exactly
```

Invariants: segments are contiguous, non-overlapping, cover the period, and
`Σ days = days_in_month`.

## 3. Distribution (BR-009)

```
distribute(allocatable, segs):          # segs ordered by start
  if len(segs) = 0: return
  if allocatable ≤ 0: for s in segs: s.target ← 0; return
  D ← Σ s.days
  for s in segs:
      s.base ← floor(allocatable × s.days / D)
      s.rem  ← (allocatable × s.days) mod D
  leftover ← allocatable − Σ s.base          # 0 ≤ leftover < len(segs)
  order ← segs sorted by (rem DESC, start ASC)
  for i in 0..leftover-1: order[i].base += 1
  for s in segs: s.target ← s.base
```

Post-condition: `Σ targets = allocatable` (or all zero when `allocatable ≤ 0`).
Integer only; max intermediate `10^12 × 7` fits int64.

## 4. Operations

All operations run inside `uow.Do` with `SELECT … FROM budgeting.monthly_budgets
WHERE id = $1 FOR UPDATE`, and append one `weekly_allocation_revisions` row for
every segment whose target changed (same value → no revision).

Notation: `cur` = current segment (exists iff today is in the period);
`A(a,b)` = actual spending from `a` to `b` inclusive (0 if `a > b`).

### 4.1 Create budget — `InitialAllocation` (BR-006), reason `initial_allocation`

| Period vs today | Rule |
| --------------- | ---- |
| Future (`period.first > today`) | All segments `planned`; `distribute(amount, all)`. |
| Current | Segments with `end < cur.start` → `closed`, target `NULL`. `cur` → `current`. `distribute(amount − A(period.first, cur.start − 1), [cur] + planned)`. |
| Past (`period.last < today`) | All segments `closed`, target `NULL`. |

### 4.2 Rollover — `OpenSegment(s)` (BR-008), reason `week_rollover`

Precondition: `s.status = planned` and `s.start ≤ today`.
```
prev segments with start < s.start and status ≠ closed → status ← closed (targets frozen)
s.status ← current
distribute(amount − A(period.first, s.start − 1), [s] + segments after s)
```
`A` uses ledger data as known at execution time.

### 4.3 Future rebalance — `RebalanceFuture(reason)` (BR-007)

Reasons: `budget_changed`, `transaction_correction`.

| Period vs today | Rule |
| --------------- | ---- |
| Future | `distribute(amount − A(period.first, period.last), all segments)` (A is 0 because future dates are not allowed; kept for generality). |
| Current | `reserve ← max(cur.target, A(cur.start, today))`; `distribute(amount − A(period.first, cur.start − 1) − reserve, planned)`. `cur` and `closed` unchanged. |
| Past | No allocation change. |

### 4.4 Reconcile — `Reconcile(budget, today)` (ADR-0007)

Idempotent catch-up run before every budget read or write:
```
for s in segments ordered by start:
    if s.status = planned and s.start ≤ today:   OpenSegment(s)   # rollover(s) in order
    if s.status = current and s.end < today:     s.status ← closed
```
Running it twice in a row changes nothing the second time.

### 4.5 Triggers

| Event | Operation |
| ----- | --------- |
| `PUT budget` (new) | `InitialAllocation`, then `Reconcile` |
| `PUT budget` (amount changed) | `Reconcile`, append budget revision, `RebalanceFuture(budget_changed)` |
| `PUT budget` (same amount) | `Reconcile` only; no revision |
| Any budgeting/reporting read | `Reconcile` for budgets of the periods read |
| `ledger.TransactionRecorded/Changed/Deleted` | For each affected date (old and new): if its period is the current period and `date < cur.start` → `Reconcile` + `RebalanceFuture(transaction_correction)`; otherwise nothing (current-segment spending changes actuals only, by design). |

## 5. Read model

Week view (reporting) for a week `w`:
- `segments` = segments with `week_start = w` from up to two monthly budgets.
- `target` = Σ non-null segment targets; `null` if all null or no budget exists.
- `has_untracked_segments` = any segment null or missing budget for a month the week touches.
- `actual` = `A(w, w+6)` (whole week, across months).
- `difference` = `target − actual` (null if target null).
- `status` = BR-005 applied to the whole week: `closed` if `w + 6 < today`, `current` if
  `w ≤ today ≤ w + 6`, `planned` if `w > today` (OQ-13). The week containing today is
  always `current`, also when part of it lies in a month that has not started.
- Remaining target for the current week = `max(target − actual, 0)`; `over_target = actual > target`.

## 6. Known behaviors (by design)

1. Spending during the current week never moves its target; it lowers next week's
   target at rollover.
2. Backdated corrections only move **planned** segments; the current target stays.
3. Lazy rollover uses data known when it runs. If nobody opens the app for weeks,
   rollovers are computed in order on the next read with the data present then.
4. Changing the household timezone affects which day is "today" from then on; frozen
   targets are not recomputed.
5. A budget of 0 yields all-zero targets; every expense shows as over target.

## 7. Golden test vectors

Calendar facts used: **Feb 2027** starts Monday 2027-02-01 and has 28 days
(4 full weeks: W1 1–7, W2 8–14, W3 15–21, W4 22–28). **Nov 2026** starts Sunday
2026-11-01 (segments: S1 Nov 1 [1 d], S2 2–8, S3 9–15, S4 16–22, S5 23–29 [7 d each],
S6 Nov 30 [1 d]). **Dec 2026** starts Tuesday (segments: 1–6 [6], 7–13, 14–20,
21–27 [7], 28–31 [4]).

| ID | Setup | Action | Expected |
| -- | ----- | ------ | -------- |
| TV-001 | Today 2027-01-20, no Feb budget | Create Feb 2027 = 2.000.000 | W1..W4 = 500.000 each, all `planned` |
| TV-002 | TV-001; W1 actual 450.000 | Today 2027-02-08, reconcile | W1 `closed` 500.000; W2 516.667 (`current`), W3 516.667, W4 516.666 |
| TV-003 | TV-002; W2 actual 550.000; then W3 actual 700.000 | Reconcile on 2027-02-15, then on 2027-02-22 | After 15th: W3 500.000, W4 500.000. After 22nd: W4 = 300.000; W3 frozen at 500.000 |
| TV-004 | After 15th of TV-003; today 2027-02-17; W3 actual-to-date 200.000 | Change budget to 2.400.000 | W3 stays 500.000; W4 = 2.400.000 − 1.000.000 − 500.000 = 900.000. Then on 2027-02-22 with W3 actual 700.000: W4 = 700.000 |
| TV-005 | Feb 2027 = 2.000.000; actual W1..W3 = 2.100.000 | Reconcile on 2027-02-22 | W4 = 0; month remaining −100.000 |
| TV-006 | Today 2026-11-18 (S4 current); actual Nov 1–15 = 900.000 | Create Nov 2026 = 2.000.000 | S1,S2,S3 `NULL` (`closed`); S4 513.334, S5 513.333, S6 73.333 (Σ 1.100.000) |
| TV-007 | Today 2026-10-20 | Create Nov 2026 = 2.000.000 and Dec 2026 = 3.100.000 | Nov: S1 66.667, S2 466.667, S3 466.667, S4 466.667, S5 466.666, S6 66.666. Dec: 600.000, 700.000, 700.000, 700.000, 400.000. Week of 2026-11-30 target = 66.666 + 600.000 = 666.666 |
| TV-008 | Pure `distribute` | (a) 100 over days [7,7,7]; (b) 10 over [1,7,7]; (c) 1000 over [1,6]; (d) −5 over [7,7]; (e) 0 over [7] | (a) [34,33,33]; (b) [1,5,4]; (c) [143,857] (largest remainder beats order); (d) [0,0]; (e) [0] |
| TV-009 | Same as TV-004 setup (budget 2.000.000) | On 2027-02-17 add 100.000 dated 2027-02-05 | W1 target stays 500.000 (actual 550.000); W3 stays 500.000; W4 = 2.000.000 − 1.100.000 − 500.000 = 400.000; reason `transaction_correction` |
| TV-010 | Same as TV-004 setup, but W3 actual-to-date 650.000 | Change budget to 2.200.000 | reserve = 650.000; W4 = 2.200.000 − 1.000.000 − 650.000 = 550.000 |
| TV-011 | TV-001; transactions W1 450.000, W2 550.000, W3 700.000 recorded on time; no reads until 2027-02-24 | Reconcile on 2027-02-24 | Sequential rollovers: W1 500.000, W2 516.667, W3 500.000, W4 300.000 (`current`); 4 rollovers, 3 revision batches (W1's rollover changes no target, so §4 writes no revision; OQ-12); second reconcile is a no-op |
| TV-012 | Today 2026-11-24; Dec 2026 = 3.100.000 (TV-007) | (a) Create Oct 2026 = 1.500.000; (b) change Dec 2026 to 3.720.000 | (a) all Oct segments `closed`, `NULL`; (b) Dec: 720.000, 840.000, 840.000, 840.000, 480.000 (reason `budget_changed`) |

### 7.1 Calendar test vectors (kernel)

| ID | Input | Expected |
| -- | ----- | -------- |
| TV-C1 | segments(2027-02) | 4 segments, all 7 days |
| TV-C2 | segments(2026-11) | days [1,7,7,7,7,1] |
| TV-C3 | segments(2026-12) | days [6,7,7,7,4] |
| TV-C4 | segments(2024-02) (leap) | Feb 1 2024 is Thu → days [4,7,7,7,4] (Σ 29) |
| TV-C5 | Today for instant 2026-11-30T17:30:00Z in `Asia/Jakarta` | 2026-12-01 |
| TV-C6 | monday_on_or_before(2027-01-03) (Sunday) | 2026-12-28 |

## 8. Implementation notes

- `distribute`, `segments`, and the per-operation planners are **pure** functions in
  `budgeting/internal/domain`, taking actual amounts as inputs. The use case fetches
  actuals through `ledger.SpendingReader` and persists results. This keeps the engine
  testable without a database.
- Persisted rows: `weekly_allocations` (current state) and
  `weekly_allocation_revisions` (history). See database schema.

## 9. Budget periods (MVP 3, Proposed — ADR-0031)

From MVP 3 a period is the household's **budget period** (SRS MVP 3 BR-032, BR-033)
instead of the calendar month. Everything in §1–§8 holds with "month" read as "budget
period"; with start day 1 nothing changes (TV-001..TV-012 stay as they are).

```
period_of(date, s):                       # s = start day 1..28, no pending change applies
  start ← date with day s if date.day ≥ s, else (month − 1) with day s
  end   ← (start + 1 month) − 1 day
  return [start, end]

segments(period) is §2 with period.first = start and period.last = end.
```

Start-day change (BR-033): a change from `s1` to `s2` made in period P creates, unless
P.end + 1 already has day `s2`, a **transition period** `[P.end + 1, next s2 date − 1]`
(1..31 days), then `s2` periods. The transition period is stored (it is not derivable
from one start day); regular periods are derived. Budgets, allocations and revisions are
keyed by the period's start date. Past periods are never recomputed.

A week that spans two periods has one segment in each (as at month ends); its target is
the sum of the segment targets (§5).

### 9.1 Golden test vectors (budget periods)

Calendar facts: 2026-11-25 is a Wednesday, 2026-12-25 a Friday, 2027-01-01 a Friday.

| ID | Setup | Action | Expected |
| -- | ----- | ------ | -------- |
| TV-013 | Start day 25 | segments(25 Nov – 24 Des 2026) | Nov 25–29 [5], Nov 30–Dec 6 [7], Dec 7–13 [7], Dec 14–20 [7], Dec 21–24 [4]; Σ 30 |
| TV-014 | TV-013; today 2026-11-20 | Create 25 Nov – 24 Des = (a) 3.000.000, (b) 2.000.000 | (a) 500.000, 700.000, 700.000, 700.000, 400.000. (b) 333.333, 466.667, 466.667, 466.667, 266.666 (largest remainder, ties by start) |
| TV-015 | TV-014(a); 25 Des 2026 – 24 Jan 2027 = 3.100.000 (segments [3,7,7,7,7], Σ 31) | Read the week of 2026-12-21 | Segments Dec 21–24 = 400.000 and Dec 25–27 = 300.000; week target 700.000 |
| TV-016 | Start day 1; today 2026-12-09 (period 1–31 Des) | Change to 25 | 1–31 Des unchanged; transition 1–24 Jan 2027 (segments [3,7,7,7]); suggested budget 2.400.000 (3.000.000 × 24 ÷ 30); with 2.400.000: 300.000, 700.000, 700.000, 700.000; next period 25 Jan – 24 Feb 2027 |
| TV-017 | TV-016 | On 2026-12-20 change back to 1 | The pending change is replaced; no transition period; next period 1–31 Jan 2027 |
| TV-018 | Start day 25; today 2026-12-09 (period 25 Nov – 24 Des) | Change to 1 | Transition 25–31 Des 2026 (segments [3,4]); suggested 700.000 (3.000.000 × 7 ÷ 30); with 700.000: 300.000, 400.000; next period 1–31 Jan 2027 |

