---
id: ADR-0002
title: Modular monolith with feature-sliced, extraction-ready modules
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0002: Modular monolith with feature-sliced, extraction-ready modules

## Context
MVP 1 is small, the team is small, but the roadmap adds chat channels, AI, and a
household workspace. Some parts (e.g. a chat gateway) may need to become separate
services later. NFR-04, NFR-09.

## Decision
- The backend is one Go binary composed of modules, one per bounded context:
  `identity`, `household`, `ledger`, `budgeting`, `reporting`, `notification`.
- Each module is one folder containing domain, use cases, adapters (HTTP, Postgres,
  subscribers), migrations, public contract, events, and a README charter
  (backend architecture §2).
- Module internals sit under `<module>/internal/` so the Go compiler forbids imports
  from other modules. Only the module root package is public.
- Shared code is limited to `kernel` (pure primitives) and `platform` (technical
  infrastructure). Business logic MUST NOT be placed there.
- The frontend mirrors the same module names as feature folders (ADR-0010).
- Import rules are additionally enforced by `depguard`/`go-arch-lint` in CI.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| Layered monolith (handlers/, services/, repos/) | Familiar | Features scattered; extraction means untangling |
| Microservices from day one | Independent deploy | Huge ops cost, distributed transactions, premature |
| **Modular monolith, feature-sliced** | Simple ops, strong boundaries, extractable | Requires discipline (enforced by compiler + lint) |

## Consequences
+ A module can be moved to its own service by following the extraction playbook.
+ Features are found in one place; parallel work has fewer conflicts.
− Some duplication of small mapping code per module (accepted).

## Revisit when
A module needs independent scaling, deployment cadence, or a different runtime.
