---
id: ADR-0018
title: CI pipeline, quality tooling, and the API container image
status: Accepted
date: 2026-11-29
deciders: [Product Owner, Tech Lead]
---

# ADR-0018: CI pipeline, quality tooling, and the API container image

## Context
Delivery plan step 2.5 needs a CI pipeline that enforces the quality gates of the testing
strategy §8 and a deployment that follows ADR-0013. ADR-0013 fixes the hosts (Vercel
Hobby, Render Free, Neon Free) and says CI runs tests and lint only, with no cloud
credentials. It does not choose:

- how path filters work;
- which tools check two of the §8 gates: OpenAPI lint ("pass, no warnings") and
  `govulncheck` plus a dependency audit ("no high/critical");
- how coverage is measured for the "domain + kernel ≥ 90%" and "overall ≥ 75%" gates;
- the base image of `services/api/Dockerfile`;
- how the daily `pg_dump` artifact stays private.

Constraints: running cost Rp0 and no card (ADR-0013); no Docker in the local environment
(ADR-0017), so every CI step except PostgreSQL must also run natively; the smallest set
of new tools (constitution A6).

## Decision
CI is three GitHub Actions workflows, one per deployable area, plus one scheduled job.

| Workflow | Triggers (path filter) | Gates |
| -------- | ---------------------- | ----- |
| `api.yml` | `services/api/**`, `contracts/**` | `gofmt`, `go vet`, `golangci-lint` (`services/api/.golangci.yml`), `go test -race` with PostgreSQL 18 as a service container (ADR-0017), coverage gates, `govulncheck` |
| `web.yml` | `apps/web/**`, `contracts/**`, `design/tokens/**` | generated files are current (`pnpm gen:api`, `pnpm gen:tokens`, then `git diff --exit-code`), `pnpm check`, `pnpm build`, `pnpm audit --audit-level high` |
| `contract.yml` | `contracts/**`, `redocly.yaml` | Redocly CLI `lint` with the `recommended-strict` ruleset |
| `backup.yml` | daily schedule, manual | `pg_dump` (custom format) → workflow artifact, 7-day retention |

Rules:

1. Path filters use the native `on.<event>.paths` key. No third-party filter action.
2. **OpenAPI lint** uses Redocly CLI, major version 2, run with `npx` (no install in the
   repository). `recommended-strict` turns warnings into errors, so "no warnings" is the
   exit code. Config: `redocly.yaml` at the repository root.
3. **Vulnerability scan**: `govulncheck` (the Go team's scanner), pinned by version in
   `api.yml` and `make vuln`. Web dependencies: `pnpm audit --audit-level high`.
4. **Coverage** is measured with `go test -coverpkg=./...`, so a test in one package counts
   for the code it runs in another. `services/api/scripts/coverage-gate.sh` computes:
   - **domain + kernel**: `internal/kernel/**` and `internal/modules/*/internal/domain/**`, MUST be ≥ 90%;
   - **overall**: all packages except `cmd/` and test helpers (`*/dbtest/`), MUST be ≥ 75%.
   Locally: `make cover`.
5. **Action versions** are pinned to a major tag (`actions/checkout@v5`, etc.). Tool
   versions (golangci-lint, govulncheck, Redocly CLI) are pinned explicitly, so a lint
   result changes only with a commit.
6. **API image**: multi-stage build. Stage 1 compiles a static binary (`CGO_ENABLED=0`)
   with the official Go image. Stage 2 is `gcr.io/distroless/static-debian12:nonroot`:
   no shell, no package manager, runs as a non-root user.
7. **Render** is configured by a Blueprint (`render.yaml`) so the service settings live in
   Git. Secrets are `sync: false` and are entered in the dashboard. Auto-deploy runs on
   commits to `main` that touch `services/api/**`.
8. **Vercel** project root is `apps/web` (`apps/web/vercel.json`). Builds are skipped when
   a commit does not touch `apps/web`, `contracts`, or `design/tokens`.
9. **Backup privacy**: `backup.yml` runs only when the repository is private
   (`github.event.repository.private`), because workflow artifacts are readable by anyone
   who can read the repository. The database URL is the repository secret
   `NEON_DATABASE_URL`. It is the only secret in GitHub. It SHOULD use a dedicated
   read-only Neon role for backups, never the owner role or a Neon account API key.

Gates of §8 that have nothing to check yet are added by the step that creates their
subject: contract + authorization tests and the E2E smoke suite (Playwright) arrive with
step 2.6 (first operations and auth pages).

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Native `paths` per workflow (chosen)** | No extra action; simple | A required status check would stay "pending" on PRs that skip it; acceptable while there is no branch protection |
| One workflow + `dorny/paths-filter` | One required check | Third-party action with repository access |
| **Redocly CLI (chosen)** | Free, no account; `recommended-strict` makes warnings fail | Node tool for a Go-first contract check |
| Spectral | Popular, custom rulesets | Needs a ruleset to be written for "no warnings" semantics |
| kin-openapi validation only | Already adopted | Validates structure, not style; does not satisfy "lint" |
| **Distroless static (chosen)** | Small, no shell, non-root by default | No shell for debugging inside the container |
| Alpine runtime | Shell available | Larger attack surface; must add a user |
| `scratch` | Smallest | No CA certificates (Neon and SMTP need TLS) or user database |
| **Backup gated on private repository (chosen)** | No extra secret, nothing to decrypt | Public repository → no backup until another storage is chosen |
| Encrypt the dump with a passphrase | Works in a public repository | Second secret; restore needs the passphrase |

## Consequences
+ Every §8 gate that has a subject today is enforced on `main` and on pull requests.
+ Deploy settings for Render and Vercel are reviewable in Git.
+ No cloud credentials in CI; the only GitHub secret is the backup connection string.
− Two new tools: Redocly CLI (CI only) and `govulncheck` (CI and `make vuln`). Both are
  free and need no account.
− The Docker image cannot be built locally (ADR-0017). Render's build is its first test.
− Docs updated: tech radar (Redocly CLI, govulncheck, distroless), engineering standards
  §2 (golangci-lint is now in CI), `docs/09-engineering/deployment.md` (setup runbook),
  delivery plan (2.5 progress), `services/api/README.md`.

## Revisit when
- Branch protection with required checks is turned on → consider a single entry workflow.
- The repository becomes public → choose encrypted or external backup storage.
- Redocly CLI or `govulncheck` change licence, need an account, or stop being free.
- GitHub Actions free minutes for private repositories run low (more than 70% used in a month).
