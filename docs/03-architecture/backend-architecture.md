---
id: ARCH-BACKEND
title: Backend Architecture (Go)
status: Accepted
version: 1.1.1
owner: Tech Lead
last_updated: 2026-12-03
related: [ADR-0002, ADR-0005, ADR-0006, ADR-0007, ARCH-OVERVIEW, ENG-STANDARDS]
---

# Backend Architecture (Go)

The backend is a **modular monolith**: one binary, one database, many modules that
behave as if they were separate services. Each module is a vertical slice of one
business capability and lives in **one folder** that contains everything it needs.

## 1. Repository layout

```
services/api/
├── cmd/
│   └── api/main.go                 # process entry: config → bootstrap → serve
├── internal/
│   ├── bootstrap/                  # composition root: wires modules, platform, routes
│   │   ├── app.go
│   │   └── modules.go
│   ├── kernel/                     # pure shared primitives (no I/O, no business rules of one module)
│   │   ├── money/                  # IDR int64 type, rounding, formatting helpers
│   │   ├── quantity/               # fixed-point milli-unit decimal
│   │   ├── calendar/               # Date, Period (YYYY-MM), Week, Segment math, timezone "today"
│   │   ├── ids/                    # UUID v7 typed IDs
│   │   ├── actor/                  # Actor{UserID, HouseholdID, Role, Timezone}
│   │   └── apperr/                 # typed application errors (code, kind, fields)
│   ├── platform/                   # technical infrastructure, no business logic
│   │   ├── config/                 # env-based config, validation
│   │   ├── database/               # pgx pool, tx manager (UnitOfWork), migrations runner
│   │   ├── httpserver/             # router, middleware chain, problem+json writer, health
│   │   ├── authn/                  # JWT verification, Actor resolution middleware (ports only)
│   │   ├── events/                 # in-process event bus (sync + after-commit async)
│   │   ├── clock/                  # Clock interface (real + fake)
│   │   ├── logging/                # slog setup, request-scoped logger
│   │   ├── jobs/                   # in-process periodic job runner with advisory locks (ADR-0027)
│   │   └── ratelimit/
│   └── modules/
│       ├── identity/
│       ├── household/
│       ├── ledger/
│       ├── budgeting/
│       ├── reporting/
│       ├── notification/
│       └── capture/                # MVP 2: parser, drafts, import, Telegram links and chat (ADR-0025)
├── test/                           # cross-module integration & contract tests, fixtures
├── go.mod
└── Makefile
```

## 2. Module anatomy

Every module has the same shape. Example `ledger`:

```
internal/modules/ledger/
├── README.md                # module charter (see §2.2)
├── module.go                # type Module; func New(deps Deps) *Module; Routes(); Subscriptions()
├── contract.go              # PUBLIC: interfaces & DTOs other modules may use (SpendingReader…)
├── events.go                # PUBLIC: event types this module publishes
├── migrations/              # SQL owned by this module (schema `ledger`), embedded via embed.FS
│   ├── 0001_create_schema.sql
│   └── 0002_create_transactions.sql
└── internal/                # PRIVATE: Go compiler forbids imports from outside ledger/
    ├── domain/              # entities, value objects, invariants, pure functions
    │   ├── transaction.go
    │   ├── item.go
    │   ├── category.go
    │   └── errors.go
    ├── app/                 # use cases + ports
    │   ├── ports.go         # TransactionRepository, CategoryRepository, …
    │   ├── record_transaction.go
    │   ├── update_transaction.go
    │   ├── delete_transaction.go
    │   ├── list_transactions.go
    │   └── spending_reader.go   # implements public contract
    └── adapters/
        ├── http/            # handlers, request/response DTOs, routes, mapping to app
        │   ├── handlers_transactions.go
        │   ├── dto.go
        │   └── routes.go
        ├── postgres/        # repositories; sqlc-generated queries in ./sqlc
        │   ├── queries/*.sql
        │   ├── sqlc/        # generated
        │   └── transaction_repo.go
        └── subscribers/     # handlers for events from other modules
            └── household_created.go
```

Why the nested `internal/`: Go only allows packages under `ledger/internal/...` to be
imported by code under `ledger/`. Module boundaries are therefore **enforced by the
compiler**, not only by convention. Other modules can import only `ledger` (the root
package: `contract.go`, `events.go`, `module.go`).

### 2.1 Layer rules inside a module

```mermaid
flowchart LR
  http[adapters/http] --> app
  subs[adapters/subscribers] --> app
  pg[adapters/postgres] --> app
  app --> domain
  app --> kernel
  domain --> kernel
```

| Layer | May import | MUST NOT import | Contains |
| ----- | ---------- | --------------- | -------- |
| `domain` | `kernel` | `app`, adapters, `platform`, other modules, `net/http`, `pgx` | Entities, value objects, invariants, pure calculations |
| `app` | `domain`, `kernel`, other modules' public contracts, `platform/events`, `platform/database` (UnitOfWork interface) | adapters, `net/http`, `pgx` | Use cases (one file per use case), ports (interfaces) |
| `adapters/http` | `app`, `kernel`, `platform/httpserver` | `adapters/postgres`, `domain` internals mutation | Decoding, validation of shape, mapping, status codes |
| `adapters/postgres` | `app` (ports), `domain`, `kernel`, `platform/database` | `adapters/http` | Repository implementations, row mapping |
| `adapters/subscribers` | `app`, other modules' `events.go` | other modules' internals | Event handlers calling use cases |
| root (`module.go`, `contract.go`, `events.go`) | everything in the module, `platform` | other modules' internals | Wiring + public API |

Enforcement: Go `internal` visibility + the architecture test `internal/archtest` (runs in `go test ./...`)
(see engineering standards).

### 2.2 Module charter (`README.md`)

Each module README MUST contain: purpose; owned tables; public contract (interfaces
and DTOs); published events; consumed events and contracts; invariants; links to SRS IDs.
This is the "service card" used when extracting the module.

## 3. Use cases

- One exported struct per use case with a single `Execute(ctx, Cmd) (Result, error)`
  (queries: `Query`/`Result`).
- Commands carry an `actor.Actor`; authorization decisions happen in the use case via
  a small policy function in `domain` (e.g. `CanEditTransaction(actor, tx)`), never
  in handlers.
- Use cases own the transaction boundary through the `UnitOfWork` port:

```go
// internal/modules/ledger/internal/app/record_transaction.go
type RecordTransaction struct {
    uow    database.UnitOfWork
    txRepo TransactionRepository
    cats   CategoryRepository
    events events.Publisher
    clock  clock.Clock
}

func (uc *RecordTransaction) Execute(ctx context.Context, cmd RecordTransactionCmd) (domain.Transaction, error) {
    today := calendar.Today(uc.clock.Now(), cmd.Actor.Timezone)
    tx, err := domain.NewExpense(domain.NewExpenseParams{ /* … */ Today: today})
    if err != nil {
        return domain.Transaction{}, err // apperr with code validation_failed
    }
    err = uc.uow.Do(ctx, func(ctx context.Context) error {
        cat, err := uc.cats.Get(ctx, cmd.Actor.HouseholdID, cmd.CategoryID)
        if err != nil { return err }
        if cat.Archived() { return domain.ErrCategoryArchived }
        if err := uc.txRepo.Insert(ctx, tx); err != nil { return err }
        return uc.events.Publish(ctx, ledger.TransactionRecorded{ /* … */ }) // dispatched after commit
    })
    return tx, err
}
```

## 4. Inter-module communication (ADR-0006)

### 4.1 Synchronous contracts
A module exposes narrow, use-case-shaped interfaces in `contract.go`:

```go
// internal/modules/ledger/contract.go
package ledger

// SpendingReader is the only way other modules read spending.
type SpendingReader interface {
    // Actual returns Σ total_amount of non-deleted expenses with from ≤ date ≤ to.
    Actual(ctx context.Context, householdID ids.HouseholdID, from, to calendar.Date) (money.IDR, error)
    ActualByDay(ctx context.Context, householdID ids.HouseholdID, from, to calendar.Date) ([]DailySpending, error)
    ActualByCategory(ctx context.Context, householdID ids.HouseholdID, from, to calendar.Date) ([]CategorySpending, error)
    TopItems(ctx context.Context, householdID ids.HouseholdID, from, to calendar.Date, limit int) ([]ItemSpending, error)
}
```

MVP 2 adds a write contract to ledger (ADR-0025): `TransactionWriter` (`Record`,
`Update`, `Delete`, `RecordMany`) and `HistoryReader.Snapshot`, used by `capture`. Each
call runs the same use case, validation, authorization (actor = member) and events as
the HTTP operation.

Rules: DTOs only (no domain entities across boundaries); IDs, `money.IDR`, and
`calendar.Date` from `kernel`; context-first; errors are `apperr` values. Consumers
depend on the interface; `bootstrap` injects the implementation. On extraction, the
implementation becomes an HTTP/gRPC client with the same interface.

### 4.2 Events
- Event types are plain structs in the publisher's `events.go`, with `EventName()`,
  `OccurredAt`, and IDs only (no entities). Versioned by name suffix when the
  shape breaks (`TransactionChangedV2`).
- `platform/events` provides two dispatch modes:
  - **Sync-in-transaction** — handler runs inside the publisher's DB transaction.
    Used only when atomicity is a requirement (category seeding on `HouseholdCreated`).
    Allowed handler list is explicit in `bootstrap/modules.go`.
  - **After-commit** — handler runs after the transaction commits (default).
    Used for budget rebalancing on ledger events and invitation emails. Handler
    failures are logged with event payload and retried in-process up to 3 times.
    Budgeting's reconciliation is idempotent, so a lost rebalance self-heals on the
    next read (ADR-0007).
- Chat replies are never lost: `capture` writes them to its own outbox table in the
  same transaction as the effect, and a job delivers them (ADR-0025 rule 5).
- Upgrade path: system-wide transactional outbox + worker when another after-commit
  event must never be lost (stage S1, see system overview §7).

### 4.3 Data ownership (ADR-0005)
- Each module owns a PostgreSQL schema named after it. Only that module's
  `adapters/postgres` touches those tables.
- No cross-schema foreign keys and no cross-schema joins. References across modules
  are plain UUID columns validated in the application layer.
- Migrations live in the module's `migrations/` folder and track versions in their own
  table (`<module>.schema_migrations`).

## 5. Platform services

| Package | Responsibility | Notes |
| ------- | -------------- | ----- |
| `database` | `pgxpool`, `UnitOfWork` storing the `pgx.Tx` in `context`, migration runner iterating modules in bootstrap order | Repos call `database.Querier(ctx)` to get tx-or-pool. |
| `httpserver` | Router (`chi`), middleware: request ID, recover, logging, CORS, body limit (1 MiB), timeout, problem+json errors | Modules register routes on a sub-router. |
| `authn` | Verify access JWT (EdDSA), load `Actor` for household-scoped routes via `MembershipResolver` interface | `household` implements `MembershipResolver`; identity issues tokens. |
| `events` | Bus with sync and after-commit dispatch | Bus is per-process; no global state. |
| `clock` | `Now()`; fake clock for tests | Every "today" goes through `calendar.Today(now, tz)`. |
| `logging` | `log/slog` JSON, request-scoped fields (`request_id`, `user_id`, `household_id`) | Never log tokens, passwords, emails in full. |
| `jobs` | Periodic jobs started with the API: catch-up run at start, fixed interval, one runner per job through `pg_try_advisory_xact_lock` (ADR-0027) | Modules own job functions and expose them as `Jobs() []jobs.Job`; `bootstrap` registers them; time from `clock`. Each run is one transaction (the function's writes and the lock commit or roll back together, a panic rolls back); shutdown stops the schedule but not a run in progress, which is bounded by the job's timeout (default 1 min). |

## 6. Routing and middleware chain

```
/healthz, /readyz                                  (public)
/api/v1/auth/*                                     → identity        (public + rate limit)
/api/v1/invitations/preview|accept                 → household       (preview public, accept auth)
/api/v1/me, /api/v1/me/households                  → identity/household (auth)
/api/v1/households                                 → household       (auth)
/api/v1/households/{householdId}/…                 → auth → membership(householdId) → module router
```

Membership middleware resolves `Actor` once per request (one indexed query) and
returns 404 for non-members (SRS-HH-013).

## 7. Errors

- Domain/app return `apperr.Error{Code, Kind, Message, Fields}`; `Kind` ∈
  `validation, unauthenticated, forbidden, not_found, conflict, internal`.
- `httpserver` maps `Kind` → HTTP status and writes problem+json (see API guidelines).
- Infrastructure errors are wrapped with `%w` and surface as `internal` with no detail
  leaked to clients.

## 8. Extraction playbook (module → service)

Preconditions are already true by design: own folder, own schema, no cross-schema FK,
contract interfaces, events.

1. **Copy** `internal/modules/<m>/` plus `internal/kernel/` (or depend on kernel as a
   published Go module) and a minimal `platform` into `services/<m>/`.
2. **Add** `cmd/<m>/main.go` and a bootstrap wiring only that module.
3. **Data**: move schema `<m>` to its own database (dump/restore schema; no FKs to cut).
4. **Contracts**: in the monolith, replace the in-process implementation of
   `<m>.SpendingReader` (etc.) with a client adapter calling the new service. Callers
   are unchanged.
5. **Events**: enable transactional outbox in publishers; route events through a
   broker; the extracted service subscribes there.
6. **Edge**: route `/api/v1/households/{id}/<m-resources>` to the new service at the
   gateway; the service verifies JWTs with the same public key and resolves membership
   through the household contract (remote) or a token claim.
7. **Remove** the module from the monolith's bootstrap.

## 9. Testing per module

| Level | Location | Tooling |
| ----- | -------- | ------- |
| Domain unit | `internal/domain/*_test.go` | Go `testing`, table-driven, no mocks |
| Use case | `internal/app/*_test.go` | In-memory fakes of ports, fake clock |
| Repository | `internal/adapters/postgres/*_test.go` | Real PostgreSQL via `TEST_DATABASE_URL`, isolated schemas, migrations applied (ADR-0017) |
| HTTP | `internal/adapters/http/*_test.go` | `httptest`, contract validation (kin-openapi) |
| Cross-module | `services/api/test/` | Full bootstrap against `TEST_DATABASE_URL` |

Details: [testing strategy](../08-quality/testing-strategy.md).
