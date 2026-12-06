---
id: PRD-MVP3
title: Product Requirements — MVP 3 Financial Intelligence and Household Planning
status: Draft
version: 0.1.0
owner: Product Owner
last_updated: 2026-12-06
related: [PRODUCT-VISION, PRD-MVP1, PRD-MVP2, SRS-MVP1, SRS-MVP2, GOV-OPEN-QUESTIONS]
---

# Product Requirements Document — MVP 3: Financial Intelligence and Household Planning

## 1. Overview

### 1.1 Background

MVP 1 replaced the notes-app routine with budgets and weekly targets. MVP 2 made
recording effortless: free text, pasted receipts, imports and a Telegram bot. The
household now has months of item-level history: names, quantities, units, prices and
dates.

Two things are still done by hand:

1. **Understanding money over time.** How much came in, whether spending is rising,
   where the month will end, what to change. Today the household only sees this week and
   this month against a budget that starts on the 1st, while income arrives on payday.
2. **Planning the household week.** What to cook each day, what to buy for it, and the
   monthly shopping list kept in the notes app (for example
   `Le Mineral 75.000 (3) 26.000 ✅❌❌`), with reminders.

See [vision](vision-and-roadmap.md) §5, MVP 3 and MVP 4. The Product Owner moved
household planning (meals, shopping, reminders) from MVP 4 into MVP 3 on 2026-12-06.

### 1.2 Objective

MVP 3 makes the household's history **useful for decisions**, and the week **planned**.
Household members can:

1. Record income next to spending and see the balance and savings rate.
2. Budget by their own month, starting on payday.
3. See trends over months, a month-end forecast, and short, explained findings with
   saving suggestions.
4. Plan each day's meals, keep recipes, and get a shopping list from them.
5. Keep a monthly shopping plan whose purchases tick themselves off from the ledger.
6. Get reminders and findings by Telegram chat, without a mobile app.

### 1.3 Locked product decisions

| # | Decision | Choice |
| - | -------- | ------ |
| D3-01 | Scope | Income tracking; trends and forecasts; insights and saving tips; payday budget period; meal plan per day; shopping plan; notifications (Product Owner, 2026-12-06). |
| D3-02 | Insights | Rule-based only: deterministic, explainable rules over the household's own data. No AI or LLM, no data leaves the system (constitution P6, NFR-15 of MVP 2). |
| D3-03 | Income | Informational: recorded and shown against spending (net, savings rate). Budgets stay set by the owner as today. |
| D3-04 | Channels | Web and Telegram: web sections and screens, plus chat answers, the weekly recap and chat notifications. |
| D3-05 | Notifications | Through the Telegram chat only. No mobile app, no push or email notifications for these (Product Owner, 2026-12-06). A member without a linked Telegram account gets none. |
| D3-06 | Deployment | Still on hold (OQ-09). Like the weekly recap, notifications are sent while the API runs and caught up within their window when it starts (D2-11 pattern). |
| D3-07 | Cost | Rp0 running cost (ADR-0013). |

### 1.4 Principles

- Truth from records (constitution P4): every figure is computed from ledger entries and
  budgets; nothing is typed twice.
- Targets inform and never restrict (P3): forecasts and findings never block a
  transaction or a plan.
- Explainable (P6): every finding says which rule produced it and on what numbers.
- One step at a time: MVP 3 ships in phases (§3.2), each usable on its own.

---

## 2. Users and roles

MVP 1 roles apply. Proposed (OQ-27): income and plans follow the transaction rules —
any member records and plans; the owner manages income categories, the budget period
and recipes shared by the household, as categories today.

---

## 3. Scope

### 3.1 In scope

| Area | Capability |
| ---- | ---------- |
| Income | Record income (amount, date, income category, note) on the web and by chat; income list; monthly income, spending, net and savings rate. |
| Budget period | A budget month that starts on a chosen day (e.g. the 25th) instead of the 1st; weeks stay Monday–Sunday. |
| Trends | Spending per month and per category over the last 12 periods; item price trends. |
| Forecast | The current period's expected end: spending, against the budget, and against income. |
| Insights | Rule-based findings (rises, unusual spending, repeated items, price rises, savings) with a reason and a suggestion; on the web, in the weekly recap and in chat answers. |
| Meal plan | A plan per day (and per meal, OQ-23) with dishes; recipes with ingredients. |
| Shopping | A shopping list from the planned meals; a monthly shopping plan per item (planned amount, times, expected price), ticked off by recorded purchases. |
| Notifications | Chat reminders: today's menu, shopping days, a target or budget crossed, findings — each switchable per member. |

### 3.2 Phases (proposed, OQ-28)

| Phase | Content | Why this order |
| ----- | ------- | -------------- |
| 3a | Income; payday budget period | Changes the data the other phases read (ledger `type`, budget period). |
| 3b | Trends, forecast, insights (web, chat, recap) | Uses 3a's income and periods. |
| 3c | Recipes, meal plan, shopping list, monthly shopping plan | Independent of 3b; uses item history for prices. |
| 3d | Notifications by chat | Uses 3b (findings) and 3c (menu, shopping days). |

### 3.3 Out of scope (MVP 3)

- Mobile app, push or email notifications (D3-05).
- AI or LLM features (D3-02).
- Bank or e-wallet integrations, automatic income import.
- Pantry stock tracking (what is left at home), proposed out in OQ-25.
- Savings goals, recurring expenses and subscriptions (vision MVP 5+).

---

## 4. Functional requirements

FR-01..FR-23 (MVP 1 and MVP 2) still apply. Numbers continue from FR-24.

### FR-24 Income recording
- A member records income: amount, date, income category, optional note. Income is a
  ledger transaction with `type = income` (vision §6), no items.
- By chat: an income form (proposed `+5jt gaji` or `gaji 5jt`, OQ-24).
- Income never counts as spending in budgets, weekly targets or spending reports.

### FR-25 Payday budget period
- The owner chooses the day a budget month starts (1–28, OQ-22). Default 1 (as today).
- Budgets, targets, the dashboard and monthly reports use the household's period;
  weeks stay Monday–Sunday and are split at period boundaries (as at month boundaries
  today, BR-005).
- Past periods are never recomputed (constitution: immutable history).

### FR-26 Income and balance view
- Per period: income, spending, net (income − spending) and savings rate
  (net ÷ income), on the web and by chat (`pemasukan bulan ini`).

### FR-27 Trends
- Spending per period and per category over the last 12 periods, with the average.
- Item price trend: an item's unit price over its purchases (extends BR-031).

### FR-28 Forecast
- For the current period: expected spending at the end, compared with the budget and
  income; method in OQ-26. Shown on the dashboard and by chat (`perkiraan akhir bulan`).

### FR-29 Insights and saving tips
- A fixed catalogue of rules (SRS to define), each with a code, the numbers it used and a
  suggestion, e.g. "Belanja Dapur Rp1.200.000 bulan ini, 30% di atas rata-rata 3 bulan
  (Rp920.000). Terbanyak: minyak, telur."
- Shown on the web, one to three in the weekly recap, and by chat (`ada saran?`).
- Never more than a few at once; each can be dismissed.

### FR-30 Recipes
- A household keeps recipes: name, servings, ingredients (name, quantity, unit), optional
  notes. Ingredient names match item names, so prices come from history (BR-031 data).

### FR-31 Meal plan
- A plan per day (and per meal, OQ-23) choosing recipes or free-text dishes; a week view;
  copy last week.
- Each day shows the estimated cost from ingredient prices.

### FR-32 Shopping list and monthly shopping plan
- Shopping list for a date range from the planned meals' ingredients, with estimated
  prices, grouped by store section (pasar, minimarket, buah — OQ-25).
- Monthly shopping plan (from the Product Owner's notes): per item a planned amount,
  times per month and expected unit price; each recorded purchase of that item ticks one
  time and shows its actual price against the plan; section totals.

### FR-33 Notifications by chat
- Per member switches (all off by default except the weekly recap, OQ-27): today's menu
  at a chosen time, shopping reminders on planned shopping days, a week's target or the
  period budget crossed (once), new findings.
- Sent while the API runs; a missed one is sent once within its window, then skipped
  (D3-06).

### FR-34 Chat additions
- Questions: income and balance, forecast, findings, "masak apa hari ini", "belanja apa
  minggu ini".
- Commands to switch each notification (like `/rekap`).

---

## 5. Non-functional requirements

MVP 1 NFR-01..NFR-09 and MVP 2 NFR-10..NFR-16 still apply. Additions:

| ID | Area | Requirement |
| -- | ---- | ----------- |
| NFR-17 | Determinism | Same data and date always give the same forecast and findings; rules are pure functions with table-driven tests and golden vectors. |
| NFR-18 | Report performance | Trends over 12 periods, the forecast and the findings ≤ 300 ms p95 server side with 10k transactions (as NFR-01). |
| NFR-19 | Notification reliability | A notification is never sent twice for the same event; a missed one follows D3-06. |
| NFR-20 | Privacy | Recipes, plans and findings stay in the household; nothing is sent outside except the chat messages to the member. |

---

## 6. Success metrics

| Measure | MVP 3 target |
| ------- | ------------ |
| Monthly evaluation | Income, spending, net and the main finding seen in ≤ 1 minute |
| Forecast accuracy | Month-end forecast at mid-period within ±15% of the actual on the household's data |
| Weekly planning | A week of meals and its shopping list made in ≤ 5 minutes |
| Notes-app shopping list | Replaced fully by the monthly shopping plan for 4 consecutive weeks |

---

## 7. Architecture impact (indicative; decided by ADRs)

| Need | Likely addition |
| ---- | --------------- |
| Income | Ledger `type = income` (prepared in MVP 1); income categories; every spending query keeps filtering `type = expense`. |
| Payday period | Budgeting and reporting switch from calendar months to household periods; the budget engine's segments become week ∩ period (budget engine change, golden vectors). |
| Insights, forecast | Rules in `reporting` (read-only) or a new `insights` module; deterministic, tested with golden vectors. |
| Meals and shopping | A new module (working name `planning`) owning recipes, meal plans and shopping plans; reads ledger history for prices and purchases through public contracts. |
| Notifications | Capture's outbox and job runner (ADR-0027) send them; a notification log for idempotency. |

---

## 8. Open questions

OQ-22..OQ-28 raised by this draft. See [open questions](../00-governance/open-questions.md).

---

## 9. Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 0.1.0 | 2026-12-06 | First draft from the Product Owner's scope decisions (D3-01..D3-07). |
