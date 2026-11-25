---
id: ADR-0006
title: Inter-module communication via contracts and in-process events
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0006: Inter-module communication via contracts and in-process events

## Context
Modules must cooperate (budgeting needs spending; ledger must react to new
households; notification sends invitation emails) without coupling to internals.

## Decision
- **Queries/commands across modules** go through interfaces declared in the provider's
  `contract.go`, with kernel types and DTOs only. Wiring happens in `bootstrap`.
- **Reactions** use events declared in the publisher's `events.go`, dispatched by
  `platform/events`:
  - default **after-commit** dispatch (at-most-once in MVP 1, in-process retries ×3,
    failures logged);
  - **sync-in-transaction** dispatch only for handlers explicitly listed in bootstrap
    where atomicity is required (MVP 1: `ledger` seeding categories on
    `household.HouseholdCreated`).
- No synchronous contract cycles. If A depends on B, B reacts to A via events.
- Event handlers MUST be idempotent.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| Direct calls into other modules' services | Simple | Coupling, impossible to extract |
| **Contracts + in-process bus** | Simple now, same shape as remote later | At-most-once events |
| Outbox + broker now | Reliable | Premature infrastructure |

## Consequences
+ Swap in-process implementations for remote ones without touching callers.
− A crash between commit and dispatch can drop an event. Mitigated: budgeting
  reconciliation is idempotent and runs on reads (ADR-0007); invitation emails can
  be resent.

## Revisit when
A lost event becomes user-visible or unrecoverable (MVP 2 chat replies) → adopt
transactional outbox (stage S1).
