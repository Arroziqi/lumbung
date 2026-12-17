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
| `make perf` | NFR-01 check: 10k transactions, p95 of dashboard (≤ 300 ms) and record (≤ 200 ms); `PERF_FACTOR` loosens the limits (CI: 2) |
| `make vuln` | `govulncheck` (same pinned version as CI) |
| `make fuzz` | Fuzz the XLSX and CSV import readers for `FUZZTIME` each (default 30s; ADR-0028) |
| `make sqlc` | Regenerate sqlc query code (`sqlc.yaml`; output is committed) |
| `go run ./cmd/api keygen` | Print a new `JWT_SIGNING_KEY_CURRENT` value |

CI (`.github/workflows/api.yml`, ADR-0018) runs `check`, `lint`, `cover` (with `-race`) and
`vuln`. The production image is built from `Dockerfile` by Render; service settings: `docs/09-engineering/deployment.md` §4 (ADR-0019).

## Test clock (`APP_ENV=test` only)

`TEST_CLOCK` (an RFC 3339 instant such as `2026-11-18T10:00:00+07:00`, or a date
`YYYY-MM-DD` = midnight UTC) makes the app clock start at that instant and then advance
in real time, for every module. The E2E run sets it so all journeys share one date
(ADR-0022). Any other `APP_ENV` with `TEST_CLOCK` set fails at startup. Configuration
reference: cross-cutting concerns §7.

## Telegram bot (MVP 2)

With `TELEGRAM_BOT_TOKEN` set, the API long-polls Telegram (one poller per database,
ADR-0026) and delivers replies from `capture.outbox`, retried every 5 s by the job
`capture.reply-retry` (ADR-0027). Without a token chat is disabled. `TELEGRAM_FAKE=true`
(`APP_ENV=test` only) serves a fake Bot API at `/api/v1/_test/telegram` and points the
bot at it (ADR-0029): `POST /updates` sends the bot a message (`{"from_id": 501, "text":
"teh 10k"}`), `GET /sent?chat_id=501` lists its replies.

## Photo entry (MVP 3, ADR-0035)

Photo entry reads images with the self-hosted OCR service `ocr-struk` (own repository,
Python + RapidOCR). Run it (see its README, port 8001) and set
`OCR_URL=http://127.0.0.1:8001`; without it the API answers 503 `ocr_unavailable` and
everything else works. `OCR_FAKE=true` (`APP_ENV=test` only) uses the built-in fake
instead; the E2E run sets it.

## Layout

```
cmd/api/              process entry
internal/bootstrap/   composition root (wires platform + modules)
internal/kernel/      pure primitives: money, quantity, calendar, ids, actor, apperr
internal/platform/    config, logging, clock, database (UnitOfWork), events, httpserver
internal/modules/     bounded contexts; _template/ is the module skeleton (ignored by the Go tool)
internal/archtest/    import-boundary rules enforced as a test
```
