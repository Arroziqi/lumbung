---
id: TEST-STRATEGY
title: Testing Strategy
status: Accepted
version: 1.1.1
owner: Tech Lead
last_updated: 2026-11-27
related: [SRS-MVP1, US-MVP1, BUDGET-ENGINE]
---

# Testing Strategy

## 1. Goals

1. Financial numbers are provably correct (golden vectors, property tests).
2. No household can see another household's data (authorization suite).
3. API behavior matches the contract (contract tests).
4. Critical journeys work end to end on mobile and desktop (E2E).

## 2. Test pyramid

| Level | Share | Backend | Frontend | Runs |
| ----- | ----- | ------- | -------- | ---- |
| Unit (pure) | most | `kernel`, module `domain` | `shared/lib`, feature `lib`/`model` | every commit |
| Use case | many | module `app` with fakes + fake clock | — | every commit |
| Integration | some | repositories + cross-module flows on real PostgreSQL via `TEST_DATABASE_URL` (ADR-0017) | components with MSW | every PR |
| Contract | per endpoint | HTTP responses validated against OpenAPI | MSW handlers typed from contract | every PR |
| Authorization | per endpoint | matrix tests (owner/member/non-member/anonymous) | — | every PR |
| E2E | few, critical | real API + DB | Playwright | every PR (smoke), nightly (full) |

## 3. Financial correctness

- **Golden vectors** TV-001..TV-012 and TV-C1..TV-C6 from the budget engine are
  table-driven tests named after their IDs.
- **BR-002 examples** (SRS §3) are table-driven tests for `ComputeItem`.
- **Property tests** (Go `testing/quick` or `rapid`):
  - `Σ distribute(a, days) = a` for `a > 0`; all targets ≥ 0; `|t_i − a·d_i/D| < 1`.
  - `segments(period)` contiguous, covers period, Σ days = days in month.
  - `total_amount = Σ subtotal` for random valid item lists.
- **Frontend parity**: `parseIDR` and live-total preview share a JSON fixture file of
  cases with backend tests (`contracts/fixtures/amounts.json`, created in Phase 2).

## 4. Authorization suite

For every household-scoped operation in the OpenAPI file, a generated test runs as:
anonymous (401), non-member (404), member (allowed or 403 per SRS §4), owner (allowed),
creator vs non-creator for transaction modification. A CI check fails if an operation
has no authorization test (operation IDs are enumerated from the contract).

## 5. Concurrency tests

- Two concurrent budget changes → final allocations equal one sequential order; no
  duplicate revision numbers.
- Concurrent reconcile calls → identical result, no duplicate rollover revisions.
- Two updates with the same `version` → one succeeds, one gets `version_conflict`.
- Concurrent demotion of the last two owners → at most one succeeds.

## 6. E2E suites (Playwright)

| ID | Journey |
| -- | ------- |
| E2E-01 | Register → create household → default categories visible |
| E2E-02 | Quick entry → overview week card updates |
| E2E-03 | Entry form with 4 items via "Tambah item lain" (incl. line total 0.5 kg) → total Rp80.000, without leaving the page |
| E2E-04 | Edit and delete transaction → reports update |
| E2E-05 | Owner sets budget → targets visible; changes budget → revision listed |
| E2E-06 | Invite by link → second user registers via link → joins as member |
| E2E-07 | Invite by email (Mailpit) → accept → joins |
| E2E-08 | Member cannot see owner-only actions; direct API call returns 403 |
| E2E-09 | Forgot password → reset link from Mailpit → new password works, old session signed out |

Viewports: 390×844 and 1440×900. Clock control: API started with a fixed-clock flag
in test mode only (`APP_ENV=test`).

## 7. Test data

- Builders per module (`ledgertest.NewTransaction().WithItem(...)`), no shared mutable
  fixtures.
- Fake clock and timezone always explicit in tests.
- Each integration test runs in its own transaction or schema reset.

## 8. Quality gates (CI)

| Gate | Threshold |
| ---- | --------- |
| Go tests (incl. `internal/archtest` boundaries), vet, golangci-lint | pass |
| Domain + kernel coverage | ≥ 90% lines |
| Overall backend coverage | ≥ 75% |
| Frontend typecheck, lint (boundaries), unit tests | pass |
| OpenAPI lint | pass, no warnings |
| Contract + authorization tests | 100% of operations covered |
| E2E smoke (E2E-01, 02, 03, 06) | pass |
| `govulncheck`, dependency audit | no high/critical |
