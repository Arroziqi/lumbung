---
id: ADR-0003
title: Household as tenancy and ownership boundary
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0003: Household as tenancy and ownership boundary

## Context
Product decision D-01: data is shared by a household. Users may later belong to more
than one household.

## Decision
- All financial data belongs to a `household`; users relate to households through
  `household.members` with a role.
- Shared database, shared tables, `household_id` on every household-scoped row
  (including child rows such as `transaction_items`) and first column of composite indexes.
- API paths are household-scoped: `/api/v1/households/{householdId}/…` (ADR-0008).
- Isolation: membership middleware + `household_id` filter in every repository query +
  authorization test for every endpoint. Non-members get 404.
- PostgreSQL Row-Level Security: not in MVP 1 (Assess).

## Consequences
+ Multi-household support needs no data migration.
− Every query must remember the filter → enforced by repository method signatures
  that require `householdID` and by tests.

## Revisit when
Compliance needs or a bug class suggests database-enforced isolation (RLS).
