---
name: database-migration
description: Design and write PostgreSQL schema changes as per-module goose migrations and keep docs/05-data/database-schema.md in sync. Use for any table, column, index, constraint, or seed change.
---

# Database migration

## Read first
ADR-0003 (tenancy), ADR-0004 (money), ADR-0005 (schema per module), ADR-0012 (soft
delete), `docs/05-data/database-schema.md` conventions.

## Rules
- The change belongs to exactly one module schema. Need another module's data? Use its
  contract or an event, not a join or FK.
- Household-scoped table → `household_id UUID NOT NULL`, first column of composite indexes.
- Money `BIGINT` with range CHECK; quantity `NUMERIC(18,3)`; business dates `DATE`;
  instants `TIMESTAMPTZ`; enums as `TEXT/VARCHAR + CHECK`.
- Constraint/index names: `pk_`, `fk_`, `uq_`, `ck_`, `ix_`.
- Append-only tables (revisions) are never updated/deleted by the app.
- Never edit an applied migration. Destructive changes: expand → migrate data → contract
  over separate releases.

## Steps
1. Update `docs/05-data/database-schema.md` (DDL, notes, query catalog, change log).
2. Add `services/api/internal/modules/<module>/migrations/NNNN_<verb>_<object>.sql` with
   `-- +goose Up` and `-- +goose Down`.
3. Add/adjust sqlc queries; every household-scoped query filters by `household_id`;
   soft-deleted rows excluded.
4. Check each new query against an index; add one if needed.
5. Tests: repository integration test on Testcontainers; migration up/down/up in CI.
6. Domain model doc updated if aggregate fields changed.
