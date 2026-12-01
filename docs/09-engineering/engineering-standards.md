---
id: ENG-STANDARDS
title: Engineering Standards
status: Accepted
version: 1.1.0
owner: Tech Lead
last_updated: 2026-12-01
related: [ARCH-BACKEND, ARCH-FRONTEND, TEST-STRATEGY]
---

# Engineering Standards

Rules for writing and shipping code. Architecture rules (where code goes) are in the
backend/frontend architecture docs; this document is about how code is written.

## 1. General

- Readability over cleverness. Small functions, explicit names, early returns.
- Names follow the glossary (`transaction`, `item`, `segment`, `period`). No synonyms
  (`expense_record`, `bucket`, …).
- No dead code, commented-out code, or TODO without an issue link.
- Comments explain *why*; requirement IDs in comments where a rule is implemented
  (`// BR-009: largest remainder`).
- Feature flags only when a release needs them; removed within one milestone.

## 2. Go

| Topic | Standard |
| ----- | -------- |
| Formatting | `gofmt`/`goimports`; `golangci-lint` with `govet`, `staticcheck`, `errcheck`, `gosec`, `revive` (CI, ADR-0018); boundaries via `internal/archtest`, `exhaustive`, `gocritic` |
| Packages | Short, lower-case, singular (`ledger`, `domain`, `money`); no `util`/`common`/`helpers` |
| Errors | Return `error`; wrap with `fmt.Errorf("record transaction: %w", err)`; business errors are `apperr` values with codes; never `panic` for control flow |
| Context | `ctx context.Context` first parameter of any I/O or use-case function; never stored in structs |
| Dependency injection | Constructor functions receiving interfaces; no globals, no `init()` side effects, no service locators |
| Interfaces | Declared by the consumer (ports in `app`), small (1–5 methods) |
| Time | `clock.Clock` injected; never `time.Now()` in domain/app |
| Money | `money.IDR` only; arithmetic via its methods; no `float64` anywhere near money (lint rule forbids `float` in `domain` packages of ledger/budgeting) |
| SQL | Written in `queries/*.sql`, generated with sqlc; every household-scoped query has `household_id = $1` |
| Concurrency | No goroutines in request paths unless justified; use `errgroup` with context |
| Logging | `slog` via injected logger; structured keys; no PII/tokens |
| Tests | Table-driven, `t.Parallel()` where safe, names `Test<Unit>_<Scenario>`; test helpers call `t.Helper()` |

Boundary enforcement: Go's `internal/` visibility plus the architecture test
`services/api/internal/archtest`, which runs in `go test ./...` and `make check`. Its
rules (see `rules.go`):

| Package | May not import |
| ------- | -------------- |
| `kernel/*` | anything except the standard library, `kernel/*`, and `github.com/google/uuid` |
| `platform/*` | `modules/*`, `bootstrap` |
| any module | another module's `internal/...`; `bootstrap` (only `cmd/` may) |
| `modules/<m>/internal/domain` | anything except the standard library (without `net/http` or `database/sql`), `kernel/*`, and its own domain |
| `modules/<m>/internal/app` | adapters, `net/http`, pgx, chi |

`golangci-lint` (with `staticcheck`, `errcheck`, `gosec`, `revive`, `exhaustive`,
`gocritic`; config `services/api/.golangci.yml`) runs in CI and `make lint`; `gofmt` and
`go vet` also run in `make check` (ADR-0018).

## 3. TypeScript / React

| Topic | Standard |
| ----- | -------- |
| Compiler | `strict: true`, `noUncheckedIndexedAccess: true` |
| Lint | ESLint (next, typescript-eslint, react-hooks, jsx-a11y, boundaries) + Prettier |
| Components | Function components; props typed; server/client boundary explicit (`'use client'` only where needed) |
| Data | TanStack Query hooks in `features/*/api`; no fetch in components |
| Forms | React Hook Form + Zod; schema next to the form in `model/` |
| Money | `formatIDR`/`parseIDR` from `shared/lib/money`; integers only; never `toFixed` on money |
| Styling | Tailwind utility classes + `cn()`; design tokens via theme; no inline hex colors |
| Accessibility | Every input labeled; interactive elements reachable by keyboard; `jsx-a11y` errors fail CI; every screen passes the axe WCAG 2.1 AA scan in `e2e/a11y.spec.ts` (ADR-0024); wide content scrolls inside `ScrollRegion` |
| i18n | No hard-coded UI strings; keys per feature |
| Tests | Vitest + Testing Library; test behavior (roles, text), not implementation |

## 4. SQL and migrations

- One migration = one logical change; forward-only in production, `Down` provided for
  local/dev.
- Never edit an applied migration; add a new one.
- Destructive changes use expand → migrate → contract across releases.
- Every new query gets an index review against database schema §7.

## 5. Git workflow

- Trunk-based: short-lived branches from `main`, named `<type>/<module>-<topic>`
  (e.g. `feat/ledger-quick-entry`, `docs/budgeting-rollover`).
- Conventional Commits: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `build`,
  `ci`; scope = module or `docs`/`contract`/`web`/`api`.
- PRs: small (< 400 changed lines excluding generated), description links requirement
  IDs, includes test evidence. Squash merge.
- `main` is always releasable; CI must be green.

## 6. Definition of Done

A change is done when all apply:

- [ ] Requirement IDs referenced; acceptance criteria covered by tests.
- [ ] Docs updated (SRS/UX/architecture/glossary as relevant) and versions bumped.
- [ ] Contract updated first for API changes; contract tests pass.
- [ ] Migration + schema doc updated for DB changes.
- [ ] Unit/integration/authorization tests pass; coverage gates met.
- [ ] Lint (incl. boundary rules) passes on backend and frontend.
- [ ] No new technology without ADR + tech radar entry.
- [ ] UI: loading/empty/error states, i18n keys, a11y checked, mobile + desktop.
- [ ] Reviewed (human, or agent with `consistency-review` skill plus human approval).

## 7. Code review checklist

- Correct module? Any cross-module access outside public contracts?
- Business rule in domain/app, not in handler/repository/component?
- Household filter on every query? Authorization test present?
- Money integer-only? Rounding per BR-002/BR-009?
- Errors mapped to catalog codes? No sensitive data logged?
- Names match glossary? Docs and contract consistent?
