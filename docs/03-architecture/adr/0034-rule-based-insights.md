---
id: ADR-0034
title: Rule-based insights and the forecast in reporting
status: Proposed
date: 2026-12-06
deciders: [Product Owner, Tech Lead]
---

# ADR-0034: Rule-based insights and the forecast in reporting

## Context
MVP 3 adds trends, a forecast (BR-034) and insight rules (BR-035), rule-based only, no AI
(D3-02), shown on the web, in the recap and by chat (D3-04).

## Decision
1. **Reporting computes them**, read-only, from ledger, budgeting and (for income) ledger
   contracts, as pure domain functions with golden vectors (FV-*, IV-*), like the budget
   engine.
2. **Findings are computed on read**, never stored; only a member's dismissals are stored
   (reporting gets its first schema, `reporting`, for that one table).
3. **One catalogue** of rules with codes, thresholds and message keys; thresholds live in
   code with tests, calibrated on the household's data before release.
4. Reporting offers `InsightReader` and `ForecastReader` contracts to capture (chat
   questions, recap).

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **In reporting, computed on read (chosen)** | Same data and rules everywhere; no stale stored findings | Each read recomputes (bounded by NFR-18) |
| A new `insights` module | Separate concern | Would re-read everything reporting already reads |
| Nightly job storing findings | Cheap reads | Stale until the next run; storage and cleanup |

## Consequences
- Reporting gains a schema (dismissals only); the module map changes.
- NFR-18 is checked in `make perf`.

## Revisit when
- AI-assisted insights are considered (constitution P6 allows them after rules).
