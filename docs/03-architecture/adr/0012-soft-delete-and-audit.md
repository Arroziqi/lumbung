---
id: ADR-0012
title: Soft delete and audit columns for financial records
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0012: Soft delete and audit columns for financial records

## Context
Deleted or edited expenses must be auditable (SRS-TRX-009, BR-011), but a full audit
log/event store is more than MVP 1 needs.

## Decision
- Financial aggregates (`ledger.transactions`) have `created_by`, `updated_by`,
  `created_at`, `updated_at`, `deleted_at`, `deleted_by`, `version`.
- Delete = soft delete; all reads filter `deleted_at IS NULL` (partial indexes).
- Categories are archived (`archived_at`), never deleted. Members are removed with
  `removed_at`.
- Budget and allocation history use append-only revision tables.
- A full per-field change history (`ledger.transaction_history`) is Assess; add when
  users need "who changed what".

## Consequences
+ Recoverable mistakes, audit of who deleted what.
− Queries must filter deleted rows (enforced by sqlc queries + tests).

## Revisit when
Users ask for change history or data deletion requests (privacy) require hard delete.
