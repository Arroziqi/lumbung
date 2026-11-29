# Lumbung API (`services/api`)

Go modular monolith. Architecture: `docs/03-architecture/backend-architecture.md`.
Local environment is native, with no Docker (ADR-0017).

## Setup (once)

```bash
createdb lumbung_dev
createdb lumbung_test
cp .env.example .env
brew install mailpit   # local email inbox (ADR-0017); run `mailpit`, open http://localhost:8025
```

## Commands

| Command | What |
| ------- | ---- |
| `make run` | Run the API on `:8080` (`/healthz`, `/readyz`, `/api/v1`) |
| `make test` | Unit tests only |
| `make test-integration` | All tests, including database tests against `TEST_DATABASE_URL` |
| `make migrate` | Apply pending migrations (also done on start when `MIGRATE_ON_START=true`) |
| `make module name=<m>` | Scaffold a new module from `internal/modules/_template` |
| `make check` | Format check + vet + tests, including the architecture boundary test |
| `make lint` | `golangci-lint` with `.golangci.yml` |
| `make cover` | All tests with `-coverpkg=./...` + coverage gates (domain+kernel ≥ 90%, overall ≥ 75%) |
| `make vuln` | `govulncheck` (same pinned version as CI) |
| `make sqlc` | Regenerate sqlc query code (`sqlc.yaml`; output is committed) |
| `go run ./cmd/api keygen` | Print a new `JWT_SIGNING_KEY_CURRENT` value |

CI (`.github/workflows/api.yml`, ADR-0018) runs `check`, `lint`, `cover` (with `-race`) and
`vuln`. The production image is built from `Dockerfile` by Render; service settings: `docs/09-engineering/deployment.md` §4 (ADR-0019).

## Layout

```
cmd/api/              process entry
internal/bootstrap/   composition root (wires platform + modules)
internal/kernel/      pure primitives: money, quantity, calendar, ids, actor, apperr
internal/platform/    config, logging, clock, database (UnitOfWork), events, httpserver
internal/modules/     bounded contexts; _template/ is the module skeleton (ignored by the Go tool)
internal/archtest/    import-boundary rules enforced as a test
```
