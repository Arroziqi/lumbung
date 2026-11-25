---
id: ADR-0005
title: Schema per module, no cross-module foreign keys, per-module migrations
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0005: Schema per module, no cross-module foreign keys, per-module migrations

## Context
To extract a module later, its data must be separable without untangling joins and
foreign keys across modules.

## Decision
- One PostgreSQL database; one schema per module named after it (`identity`,
  `household`, `ledger`, `budgeting`).
- Only the owning module reads/writes its schema. Other modules use its contract.
- Foreign keys are allowed **within** a schema; **no** foreign keys or joins across
  schemas. Cross-module references are UUID columns validated by the application.
- Each module has `migrations/` (goose, SQL), embedded in the binary, with its own
  version table `<schema>.schema_migrations`. Bootstrap runs modules in a fixed order.
- Queries are written in SQL and generated with `sqlc` per module.
- One DB role per environment in MVP 1; per-module roles are the upgrade path.

## Consequences
+ Extraction = move one schema + one folder.
− Some integrity checks move to the application (e.g. member user exists); covered
  by tests. Households and users are never hard-deleted in MVP 1, so orphan risk is low.

## Revisit when
A query genuinely needs data of two modules at scale → build a read model in
`reporting` instead of joining.
