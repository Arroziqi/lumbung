---
id: ADR-0008
title: REST, OpenAPI 3.1 contract-first, household-scoped paths, problem+json
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0008: REST, OpenAPI 3.1 contract-first, household-scoped paths, problem+json

## Context
Frontend and backend are built in parallel (sometimes by different agents). Future
channels (chat bots, possibly mobile) will reuse the API.

## Decision
- REST/JSON under `/api/v1`. Contract in `contracts/openapi/openapi.yaml` (OpenAPI
  3.1). The contract is changed **before** code.
- Household-scoped resources live under `/households/{householdId}/…` (replaces the
  brainstorm's `/households/current`), so multi-household works without API changes.
- Errors: RFC 9457 `application/problem+json` with extensions `code`, `request_id`,
  `errors[]`.
- Frontend types generated with `openapi-typescript`. Backend DTOs hand-written per
  module; responses validated against the contract in tests (`kin-openapi`).
  Server code generation (`oapi-codegen`) is Assess.
- Versioning: breaking changes → `/api/v2` for affected resources; additive changes
  in place. Deprecations announced with `Deprecation` header.
- Optimistic concurrency via `version` field on mutable aggregates (transactions).

## Consequences
+ Parallel development, generated client types, uniform errors.
− Contract maintenance discipline (enforced by contract tests and the `api-contract` skill).

## Revisit when
A client needs streaming/real-time or GraphQL-like aggregation.
