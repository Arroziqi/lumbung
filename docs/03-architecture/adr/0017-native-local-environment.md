---
id: ADR-0017
title: Native local environment; integration tests on a real PostgreSQL without Docker
status: Accepted
date: 2026-11-29
deciders: [Product Owner, Tech Lead]
---

# ADR-0017: Native local environment; integration tests on a real PostgreSQL without Docker

## Context
The tech radar planned Docker Compose (PostgreSQL + Mailpit) for local development and
`testcontainers-go` for integration tests. The Product Owner's machine has no Docker.
It already runs PostgreSQL 18 natively (Homebrew), and the project must stay Rp0
(ADR-0013). Docker Desktop also has licensing limits for some organizations.

## Decision
- **Local database:** a native PostgreSQL (≥ 16) on the developer machine. Databases
  are `lumbung_dev` and `lumbung_test`; the setup is in `services/api/README.md`.
- **Integration tests:** they read `TEST_DATABASE_URL`.
  - Each integration test gets a uniquely named database (`dbtest.New`). The helper runs
    all migrations on it and drops it afterwards, so tests never share state.
  - If `TEST_DATABASE_URL` is unset, the tests are **skipped** with a message, so
    `go test ./...` still passes on machines without PostgreSQL.
  - CI provides PostgreSQL as a GitHub Actions service container.
- **Email in development:** the default mailer is a `log` adapter that prints emails to
  stdout. Mailpit, installed natively (`brew install mailpit`, free), is only needed
  for E2E email tests (E2E-07, E2E-09) and is set up in milestone M1.
- **Docker:** optional. A `compose.yaml` MAY be added later for contributors who prefer
  it. It is not required to develop, test, or deploy. Render still builds the API from
  its Dockerfile in the cloud, which needs no local Docker.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Native PostgreSQL + TEST_DATABASE_URL (chosen)** | Works on this machine now, Rp0, fast | Each developer installs PostgreSQL once |
| Install Docker Desktop / OrbStack / Colima | Matches the original plan, isolated | Extra install; possible licensing limits; not needed for value |
| Embedded Postgres via a Go library | No install | Downloads binaries at test time; less realistic |

## Consequences
+ Zero extra installs; tests run against real PostgreSQL (same engine as production).
− Tests must clean up their own schemas (helper in `internal/platform/database/dbtest`).
− Tech radar: Docker Compose moves to Trial (optional), testcontainers-go to Hold.

## Revisit when
Several developers join with different OS setups, or services beyond PostgreSQL are
needed locally.
