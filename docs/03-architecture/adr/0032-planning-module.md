---
id: ADR-0032
title: New planning module for recipes, meal plans and shopping
status: Proposed
date: 2026-12-06
deciders: [Product Owner, Tech Lead]
---

# ADR-0032: New planning module for recipes, meal plans and shopping

## Context
MVP 3 adds recipes, a meal plan per day and meal, shopping lists from the plan, a monthly
shopping plan and store sections (PRD MVP 3 FR-30..FR-32, D3-09, D3-11). They need item
prices and purchases from the ledger but are not money records themselves.

## Decision
1. **New module `planning`** (backend `internal/modules/planning`, frontend
   `features/planning`, schema `planning`). It owns recipes, meal plan entries, shopping
   lists with their lines, shopping plans with their items, and store sections.
2. **Reads ledger only through its public contract**: `HistoryReader` for last unit
   prices (SRS-RES-002) and a new `PurchaseReader.ItemsBought(household, from, to)` for
   ticking lines and plan times (BR-037). Ticks are computed on read from ledger items,
   so a deleted transaction un-ticks by itself; manual ticks are stored.
3. **Offers a contract** for capture: today's plan, the next shopping list's open lines
   (chat questions and reminders, SRS-CHT-015, SRS-NTF-001).
4. Period-based plans use `budgeting.PeriodReader` (ADR-0031).

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **New `planning` module (chosen)** | Clear boundary; extractable later (vision §6); ledger stays about money | One more module and contract |
| Put shopping in `ledger`, meals elsewhere | Purchases close to the plan | Ledger grows non-money state; two homes for one feature |
| Put it in `capture` | Chat close by | Capture is about input, not household planning |

## Consequences
- AGENTS.md module map and the glossary gain `planning`.
- Ticks follow BR-037 matching; no foreign keys to ledger (ADR-0005).

## Revisit when
- Pantry stock is added (MVP 4), which may need its own events.
