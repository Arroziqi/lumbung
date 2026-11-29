# Lumbung API (`services/api`)

Go modular monolith. Architecture: `docs/03-architecture/backend-architecture.md`.
Local environment is native, with no Docker (ADR-0017).

## Setup (once)

```bash
createdb lumbung_dev
createdb lumbung_test
cp .env.example .env
```

## Commands

| Command | What |
| ------- | ---- |
| `make run` | Run the API on `:8080` (`/healthz`, `/readyz`, `/api/v1`) |
| `make test` | Unit tests only |
| `make test-integration` | All tests, including database tests against `TEST_DATABASE_URL` |
| `make check` | Format check + vet + tests (what CI runs) |

## Layout

```
cmd/api/              process entry
internal/bootstrap/   composition root (wires platform + modules)
internal/kernel/      pure primitives: money, quantity, calendar, ids, actor, apperr
internal/platform/    config, logging, clock, database (UnitOfWork), events, httpserver
internal/modules/     bounded contexts (identity, household, ledger, budgeting, reporting, notification)
```
