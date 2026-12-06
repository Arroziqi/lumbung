---
id: PRODUCT-VISION
title: Product Vision and Roadmap
status: Accepted
version: 1.3.0
owner: Product Owner
last_updated: 2026-12-06
related: [PRD-MVP1, GOV-CONSTITUTION]
---

# Product Vision and Roadmap

**Product name: Lumbung** (chosen 2026-11-25, OQ-05). *Lumbung* is the traditional
Indonesian granary: the household's reserve. The name fits money today and groceries
and meal planning later in the roadmap. Before any public launch, check it against
trademarks (PDKI) and existing apps.

## 1. Problem

Every week the household records its spending by hand in a notes app: what was bought,
quantity, unit price. Totals are summed manually, this week is compared with last week
manually, and next week's budget is re-planned manually. Example: monthly budget
Rp2.000.000 → about Rp500.000 per week; after three weeks Rp1.700.000 is gone, so the
last week's target is Rp300.000. Reality often exceeds the target, and that is fine:
the target is a guide, not a wall.

The work is repetitive, error-prone, and the evaluation is slow. The insight is lost in
arithmetic.

## 2. Vision

> **Your household's assistant for everyday money and life.**
> Record in seconds, see clearly where money goes, plan realistically, and let the
> assistant grow smarter over time.

## 3. Target users

| Persona | Description | Primary need |
| ------- | ----------- | ------------ |
| Household manager (Owner) | Plans the monthly budget, records most expenses, reviews weekly. | Fast recording, adaptive weekly targets, weekly evaluation. |
| Household member | Partner or family member who also spends from the shared budget. | Record their own spending quickly; see how much is left this week. |

Primary market: Indonesian households (IDR, Bahasa Indonesia, `Asia/Jakarta`).

## 4. Product principles

Normative source: constitution §3. In short: frictionless recording, household-first,
targets inform and never restrict, truth from records, immutable history,
progressive intelligence, Indonesian context.

## 5. Roadmap

Each MVP adds a capability on top of the previous one without rebuilding it. Scope of
later MVPs is indicative and will get its own PRD when it becomes the current MVP.

```mermaid
flowchart LR
  M1["MVP 1<br/>Household Expense Tracker<br/>(web)"] --> M2["MVP 2<br/>Conversational Assistant<br/>(WhatsApp / Telegram)"]
  M2 --> M3["MVP 3<br/>Financial Intelligence + Household Planning<br/>(income, insights, forecasts, meals, shopping, chat reminders)"]
  M3 --> M4["MVP 4<br/>Household Workspace<br/>(what MVP 3 leaves out)"]
  M4 --> M5["MVP 5+<br/>Personal Life Assistant"]
```

### MVP 1 — Household Expense Tracker (current)

Goal: replace the notes-app routine completely.

- Household with Owner/Member roles; invitations by link and by email.
- Expense recording: quick (one item) and detailed (receipt with many items).
- Categories per household.
- Monthly budget with revision history.
- Adaptive weekly targets on calendar weeks (Monday–Sunday), day-proportional across
  month boundaries, recalculated when a week rolls over, when the budget changes,
  and when past expenses are corrected.
- Dashboard, weekly comparison, monthly summary, category breakdown.

Detailed scope: [PRD MVP 1](prd-mvp1.md).

### MVP 2 — Conversational Finance Assistant

Goal: record by chatting, e.g. `ayam setengah kilo 24k`, `teh 10k`.

- WhatsApp and/or Telegram channel linked to a household member.
- Natural-language parsing into the same `ledger` transaction model
  (`source = whatsapp | telegram`).
- Confirmation when parsing is ambiguous; correction by chat.
- Questions answered from existing reports ("sisa budget minggu ini berapa?").
- Likely architectural additions: idempotency keys, transactional outbox, a
  `conversation` module, possibly the first extracted service (channel gateway).

### MVP 3 — Financial Intelligence and Household Planning (planning, 2026-12-06)

- Income tracking (`ledger` transaction `type = income`), shown against spending.
- Trends, a month-end forecast, rule-based insights and saving tips (no AI, D3-02).
- Custom budget period start (e.g. payday on the 25th) — deferred here by OQ-02.
- Meal plan per day, recipes, shopping list and the monthly shopping plan — moved here
  from MVP 4 by the Product Owner on 2026-12-06.
- Reminders by Telegram chat instead of a mobile app (D3-05).

Detailed scope: [PRD MVP 3](prd-mvp3.md) (draft).

### MVP 4 — Household Workspace

Meal planning, shopping and chat reminders moved to MVP 3 (2026-12-06). What remains
here is decided after MVP 3: for example pantry stock, meal budgets per category, and a
mobile app if chat reminders are not enough. The original list is kept for reference:

- Weekly meal planner (Monday: menu A, Tuesday: menu B…).
- Recipes with ingredients; generated shopping list of unbought ingredients with
  estimated prices from purchase history.
- Shopping reminders; meal budget tracking linked to `ledger` categories.
- **Monthly shopping plan** (from the Product Owner's notes, 2026-12-03): per item a
  planned amount, how many times it is bought in the month, and the expected unit price;
  each purchase ticks one of those times and shows the actual price against the plan
  (e.g. `Le Mineral 75.000 (3) 26.000 ✅❌❌` = Rp75.000 planned for 3 purchases, now
  Rp26.000 each, 1 of 3 bought). Grouped by store (Pasar, minimarket, buah) with section
  totals, linked to the weekly menu.

### MVP 5+ — Personal Life Assistant

Recurring expenses, subscriptions, savings goals, household chores, smart reminders,
external integrations. Prioritized by real usage.

## 6. How the architecture supports the roadmap

| Future need | Prepared in MVP 1 by |
| ----------- | -------------------- |
| Chat-originated transactions | `ledger.transactions.source`; transaction use cases independent of HTTP; backend-authoritative totals. |
| Income | `ledger.transactions.type` (only `expense` allowed in MVP 1). |
| Extracting a service (e.g. chat gateway) | Feature-sliced modules, schema per module, no cross-module FKs, public contracts + events (ADR-0002, 0005, 0006). |
| Insights/forecasts | Item-level history with names, quantities, units, and prices; immutable budget and allocation revisions. |
| Meal planning & price estimates | Item names + unit prices per date per household. |
| Multiple households per user | Household-scoped API paths (`/households/{householdId}/…`), membership table. |

## 7. Success measures (product level)

| Measure | MVP 1 target |
| ------- | ------------ |
| Time to record a single-item expense | ≤ 10 seconds from opening the app |
| Weekly evaluation effort | ≤ 1 minute, no manual arithmetic |
| Manual notes-app usage | Replaced fully by the app for 4 consecutive weeks |
| Calculation correctness | 100% of golden test vectors pass; no user-reported total mismatch |

## 8. Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.0.0 | 2026-11-24 | Consolidated from brainstorming sessions. |
| 1.0.1 | 2026-11-25 | OQ-02 reference updated; brand name to be recorded here at Phase 1 start (OQ-05). |
| 1.1.0 | 2026-11-25 | Product name Lumbung recorded. |
| 1.3.0 | 2026-12-06 | MVP 3 now includes household planning (meals, shopping, chat reminders) from MVP 4; link to PRD MVP 3 draft. |
| 1.2.0 | 2026-12-03 | MVP 4: monthly shopping plan with per-item allocations and purchase counts (from the Product Owner's notes). |
