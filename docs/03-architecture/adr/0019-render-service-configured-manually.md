---
id: ADR-0019
title: Amend ADR-0018 — Render service configured in the dashboard, not by Blueprint
status: Proposed
date: 2026-11-29
deciders: [Product Owner, Tech Lead]
---

# ADR-0019: Amend ADR-0018 — Render service configured in the dashboard, not by Blueprint

## Context
ADR-0018 rule 7 configures the Render service with a Blueprint (`render.yaml`). During
setup on 2026-11-29 the Product Owner found that creating a Blueprint on Render asks for
a payment card. ADR-0013 forbids a card on any provider. Creating a plain Web Service
from the dashboard does not ask for one.

## Decision
ADR-0018 is amended in this one point only; all its other rules stay.

1. The Render web service `lumbung-api` is created and configured in the Render
   dashboard (New → Web Service), with no card.
2. `render.yaml` is removed, so the repository does not hold a second copy of settings
   that Render does not read.
3. The settings table in `docs/09-engineering/deployment.md` §4 is the source of truth
   for the service settings. Any change made in the dashboard MUST be made in that table
   in the same week, and the reverse.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Dashboard + runbook table (chosen)** | No card; settings still reviewable in Git | Manual sync between dashboard and runbook |
| Keep Blueprint, add a card | Settings applied from Git | Breaks ADR-0013 (no card anywhere) |
| Keep `render.yaml` as reference only | Familiar format | Looks authoritative but nothing reads it; drifts silently |

## Consequences
+ The no-card rule of ADR-0013 holds.
− Render settings can drift from the runbook; checked during the 2.5 done check and
  whenever the runbook is touched.
− Docs updated: deployment runbook §4, `services/api/README.md`, ADR index, delivery plan.

## Revisit when
Render offers Blueprints on a workspace without a payment method.
