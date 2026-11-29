---
name: backend-module
description: Create or modify a Go backend module (identity, household, ledger, budgeting, reporting, notification, or a new bounded context) following the feature-sliced, extraction-ready module anatomy. Use for any backend code change.
---

# Backend module

## Read first
`docs/03-architecture/backend-architecture.md` (anatomy, layer rules, contracts,
events), the module's `README.md` charter, the SRS rows and user stories involved,
`docs/09-engineering/engineering-standards.md`.

## Anatomy (do not deviate without an ADR)
```
internal/modules/<m>/
  README.md  module.go  contract.go  events.go  migrations/
  internal/domain/  internal/app/  internal/adapters/{http,postgres,subscribers}/
```

## Steps for a new use case
1. Contract first if HTTP-visible (`api-contract` skill); migration first if data changes
   (`database-migration` skill).
2. **Domain**: entities/value objects/pure functions + policy functions; table-driven
   tests named with requirement IDs. No I/O, no `time.Now()`, no floats for money.
3. **App**: one file per use case (`Execute(ctx, Cmd)`), ports in `ports.go`,
   transaction via `UnitOfWork`, publish events through `events.Publisher`
   (after-commit unless explicitly sync). Tests with in-memory fakes + fake clock.
4. **Adapters**: HTTP handler decodes → calls use case → maps result/`apperr`;
   repository via sqlc with `household_id` filter; subscribers call use cases and are
   idempotent.
5. **Wiring**: `module.go` constructs everything; register routes/subscriptions in
   `internal/bootstrap`. Cross-module needs → depend on the other module's
   `contract.go` interface; never import its `internal/`.
6. **Tests**: domain/app unit, repository integration, HTTP contract test,
   authorization matrix entry.
7. Update the module `README.md` charter (owned tables, contract, events).

## New module
Needs an ADR (boundary change). Run `make module name=<m>` in `services/api` (copies
`internal/modules/_template`), register it in `internal/bootstrap/modules.go`
(`MigrationSets` order + `buildModules`), fill its README charter, and add it to the
module map in AGENTS.md, system overview, glossary, and frontend (if user-facing).
`make check` runs the architecture test that enforces the layer rules below.

## Red flags (stop and reconsider)
Business rule in a handler or repository · SQL joining another schema · importing
`modules/x/internal` · a shared "utils" package · synchronous call cycle between modules.
