---
id: RELEASE-READINESS
title: Release Readiness — MVP 1
status: Living
version: 1.0.0
owner: Product Owner
last_updated: 2026-12-01
related: [SRS-MVP1, TEST-STRATEGY, DELIVERY-PLAN]
---

# Release Readiness — MVP 1

The state of the SRS §8 release criteria, and which tests cover each SRS requirement
(criterion 1). The M5.5 audit made this list; refresh it before Phase 4 and whenever a
requirement changes.

## 1. Release criteria (SRS §8)

Status 2026-12-01, `main` after M5 (M5.1–M5.5):

| # | Criterion | Status | Evidence |
| - | --------- | ------ | -------- |
| 1 | All `Must` requirements implemented and covered by tests in the traceability matrix | **Met** | §2: each of the 68 `Must` (and 5 `Should`) requirements is named by at least one test. The audit found 2 behaviours without a test and added them (§3). |
| 2 | Golden vectors TV-001..TV-012 pass | **Met** | `budgeting/internal/domain/engine_test.go` (`TestTV001_…` … `TestTV012_…`; TV-003 inside `TestTV002_TV003_TV004_…`), TV-001..TV-004 again through HTTP in `TestBudgeting_GoldenJourney`. Calendar vectors TV-C1..TV-C6: `kernel/calendar/calendar_test.go`. |
| 3 | Authorization suite: every household-scoped endpoint rejects non-members and enforces roles | **Met** | M5.1 gate: `contracttest.AssertAuthz` enumerates every operation per module tag from the contract and fails on a missing role row (testing strategy §4); `TestEveryOperationIsGuardedByAModuleGate`. |
| 4 | Contract tests pass for every endpoint | **Met** | `Test<Module>_ContractCoverage` in each module checks that every operation has a contract-validated response (CI `api`, with PostgreSQL). |
| 5 | E2E-01..E2E-09 pass on 390×844 and 1440×900 | **Met** | All nine run in full on every PR in both Playwright projects (testing strategy §6, workflow `e2e`). |
| 6 | No open `Blocking` open question | **Not met** | OQ-09 (production host for the API) is open and blocks Phase 4. OQ-14 was raised and resolved in M5.5. |

Gates beyond §8, checked in M5:

| Requirement | Status | Evidence |
| ----------- | ------ | -------- |
| NFR-01 performance (10k transactions) | Met locally | `make perf`, CI job `api / perf` (testing strategy §8.1). Production latency waits for OQ-09. |
| NFR-05 WCAG 2.1 AA | Automated part met | axe scan of every screen (testing strategy §6.1, ADR-0024). Manual keyboard and screen-reader checks remain. |
| BR-002 parity web ↔ API | Met | `contracts/fixtures/amounts.json` read by both sides (testing strategy §3). Every stored amount stays below 2^53 (OQ-14). |
| Concurrency (SRS-BUD-010, BR-008) | Met | Testing strategy §5. |

## 2. Requirement → tests

How to read the table:
- Paths are shortened: `api:` is `services/api/internal/modules/` (or `internal/` for
  `kernel` and `platform`), `web:` is `apps/web/src/`, `e2e:` is `apps/web/e2e/`.
- A file is listed when a test in it names the requirement ID in its name or comment.
  A range such as `SRS-HH-006..012` counts for every ID in it.
- The kinds are:
  - **unit**: Go tests without a database;
  - **integration**: Go tests on PostgreSQL through HTTP;
  - **web unit**: Vitest;
  - **E2E**: Playwright.

Re-audit: list the SRS IDs in SRS §2 and search the test files for each one (the M5.5
audit did exactly this). A requirement with no test file is a gap.

| Requirement | Priority | Kinds | Test files |
| ----------- | -------- | ----- | ---------- |
| SRS-AUTH-001 | Must | integration, unit | `api:identity/http_integration_test.go`<br>`api:identity/internal/app/usecases_test.go` |
| SRS-AUTH-002 | Must | unit | `api:identity/internal/domain/user_test.go` |
| SRS-AUTH-003 | Must | unit | `api:identity/internal/domain/user_test.go` |
| SRS-AUTH-004 | Must | integration | `api:identity/http_integration_test.go` |
| SRS-AUTH-005 | Must | integration, unit | `api:identity/http_integration_test.go`<br>`api:identity/internal/domain/user_test.go` |
| SRS-AUTH-006 | Must | integration, unit | `api:identity/http_integration_test.go`<br>`api:identity/internal/app/usecases_test.go` |
| SRS-AUTH-007 | Must | integration, unit | `api:identity/http_integration_test.go`<br>`api:identity/internal/app/usecases_test.go` |
| SRS-AUTH-008 | Must | integration, unit | `api:household/http_integration_test.go`<br>`api:identity/http_integration_test.go`<br>`api:platform/auth/tokens_test.go` |
| SRS-AUTH-009 | Must | integration, unit | `api:identity/http_integration_test.go`<br>`api:identity/internal/app/usecases_test.go`<br>`api:notification/internal/adapters/subscribers/password_reset_test.go` |
| SRS-AUTH-010 | Must | integration, unit | `api:identity/http_integration_test.go`<br>`api:identity/internal/app/usecases_test.go`<br>`api:identity/internal/domain/user_test.go` |
| SRS-AUTH-011 | Must | integration, unit | `api:identity/http_integration_test.go`<br>`api:identity/internal/app/usecases_test.go` |
| SRS-AUTH-012 | Must | web unit | `web:features/identity/model/schemas.test.ts` |
| SRS-PRF-001 | Must | integration, unit, web unit, E2E | `e2e:identity.spec.ts`<br>`web:features/identity/model/schemas.test.ts`<br>`api:identity/http_integration_test.go`<br>`api:identity/internal/app/usecases_test.go` |
| SRS-PRF-002 | Should | integration, web unit, E2E | `e2e:identity.spec.ts`<br>`web:features/identity/lib/avatar-image.test.ts`<br>`api:identity/http_integration_test.go` |
| SRS-PRF-003 | Should | integration, unit, E2E | `e2e:identity.spec.ts`<br>`api:identity/http_integration_test.go`<br>`api:identity/internal/adapters/webp/normalize_test.go`<br>`api:identity/internal/app/avatar_test.go` |
| SRS-PRF-004 | Should | integration, unit, E2E | `e2e:identity.spec.ts`<br>`api:household/http_integration_test.go`<br>`api:identity/http_integration_test.go`<br>`api:identity/internal/app/avatar_test.go` |
| SRS-HH-001 | Must | unit, web unit | `web:features/household/model/schemas.test.ts`<br>`api:household/internal/domain/household_test.go` |
| SRS-HH-002 | Must | integration, unit, E2E | `e2e:identity.spec.ts`<br>`api:household/http_integration_test.go`<br>`api:household/internal/app/usecases_test.go` |
| SRS-HH-003 | Must | integration, unit | `api:household/http_integration_test.go`<br>`api:household/internal/app/usecases_test.go`<br>`api:ledger/http_integration_test.go`<br>`api:ledger/internal/app/categories_test.go` |
| SRS-HH-004 | Must | integration, unit | `api:household/http_integration_test.go`<br>`api:household/internal/domain/members_test.go` |
| SRS-HH-005 | Must | unit | `api:household/internal/domain/members_test.go` |
| SRS-HH-006 | Must | unit | `api:household/internal/app/invitations_test.go` |
| SRS-HH-007 | Must | integration, unit | `api:household/http_integration_test.go`<br>`api:household/internal/app/invitations_test.go`<br>`api:household/internal/domain/invitation_test.go` |
| SRS-HH-008 | Must | unit | `api:household/internal/app/invitations_test.go`<br>`api:household/internal/domain/invitation_test.go` |
| SRS-HH-009 | Must | integration, unit | `api:household/http_integration_test.go`<br>`api:household/internal/app/invitations_test.go`<br>`api:household/internal/domain/invitation_test.go` |
| SRS-HH-010 | Must | unit | `api:household/internal/app/invitations_test.go` |
| SRS-HH-011 | Must | integration, unit | `api:household/http_integration_test.go`<br>`api:notification/internal/adapters/subscribers/invitation_test.go` |
| SRS-HH-012 | Should | integration, unit, E2E | `e2e:household.spec.ts`<br>`api:household/http_integration_test.go`<br>`api:household/internal/app/invitations_test.go` |
| SRS-HH-013 | Must | integration, unit | `api:household/http_integration_test.go`<br>`api:household/internal/app/usecases_test.go`<br>`api:ledger/http_integration_test.go`<br>`api:platform/auth/membership_test.go` |
| SRS-HH-014 | Must | integration, unit, web unit | `web:features/household/model/schemas.test.ts`<br>`api:household/http_integration_test.go`<br>`api:household/internal/app/usecases_test.go` |
| SRS-HH-015 | Must | integration, unit | `api:household/http_integration_test.go`<br>`api:household/internal/app/invitations_test.go` |
| SRS-HH-016 | Must | integration, unit | `api:household/http_integration_test.go`<br>`api:household/internal/app/invitations_test.go` |
| SRS-TRX-001 | Must | integration | `api:ledger/http_integration_test.go` |
| SRS-TRX-002 | Must | integration, unit, web unit | `web:features/ledger/model/entry.test.ts`<br>`api:ledger/http_integration_test.go`<br>`api:ledger/internal/domain/transaction_test.go` |
| SRS-TRX-003 | Must | integration, unit, web unit | `web:features/ledger/model/entry.test.ts`<br>`api:ledger/http_integration_test.go`<br>`api:ledger/internal/domain/transaction_test.go` |
| SRS-TRX-004 | Must | integration, unit, web unit | `web:features/ledger/model/entry.test.ts`<br>`api:ledger/http_integration_test.go`<br>`api:ledger/internal/domain/amounts_parity_test.go`<br>`api:ledger/internal/domain/transaction_test.go` |
| SRS-TRX-005 | Must | integration | `api:ledger/http_integration_test.go` |
| SRS-TRX-006 | Must | integration | `api:ledger/http_integration_test.go` |
| SRS-TRX-007 | Must | integration, unit | `api:ledger/http_integration_test.go`<br>`api:ledger/internal/app/transactions_test.go` |
| SRS-TRX-008 | Must | integration, unit | `api:ledger/http_integration_test.go`<br>`api:ledger/internal/app/transactions_test.go` |
| SRS-TRX-009 | Must | integration, unit | `api:ledger/http_integration_test.go`<br>`api:ledger/internal/app/transactions_test.go` |
| SRS-TRX-010 | Must | integration, unit | `api:ledger/http_integration_test.go`<br>`api:ledger/internal/app/transactions_test.go`<br>`api:ledger/internal/domain/transaction_test.go` |
| SRS-TRX-011 | Must | integration, unit | `api:ledger/http_integration_test.go`<br>`api:ledger/internal/domain/history_test.go` |
| SRS-TRX-012 | Must | integration | `api:ledger/http_integration_test.go` |
| SRS-TRX-013 | Must | integration | `api:ledger/http_integration_test.go` |
| SRS-TRX-014 | Should | integration, unit | `api:ledger/http_integration_test.go`<br>`api:ledger/internal/app/transactions_test.go`<br>`api:ledger/internal/domain/suggest_test.go` |
| SRS-CAT-001 | Must | unit | `api:ledger/internal/domain/category_test.go` |
| SRS-CAT-002 | Must | integration, unit, web unit, E2E | `e2e:ledger.spec.ts`<br>`web:features/ledger/model/schemas.test.ts`<br>`api:ledger/http_integration_test.go`<br>`api:ledger/internal/app/categories_test.go` |
| SRS-CAT-003 | Must | integration, unit | `api:ledger/http_integration_test.go`<br>`api:ledger/internal/app/categories_test.go` |
| SRS-CAT-004 | Must | integration, unit | `api:ledger/http_integration_test.go`<br>`api:ledger/internal/app/categories_test.go`<br>`api:ledger/internal/app/transactions_test.go` |
| SRS-CAT-005 | Must | integration, unit | `api:ledger/http_integration_test.go`<br>`api:ledger/internal/app/categories_test.go` |
| SRS-BUD-001 | Must | integration | `api:budgeting/http_integration_test.go` |
| SRS-BUD-002 | Must | integration | `api:budgeting/http_integration_test.go` |
| SRS-BUD-003 | Must | integration | `api:budgeting/http_integration_test.go` |
| SRS-BUD-004 | Must | integration, unit | `api:budgeting/http_integration_test.go`<br>`api:budgeting/internal/domain/engine_test.go` |
| SRS-BUD-005 | Must | E2E | `e2e:budgeting.spec.ts` |
| SRS-BUD-006 | Must | integration, unit | `api:budgeting/http_integration_test.go`<br>`api:budgeting/internal/domain/engine_test.go` |
| SRS-BUD-007 | Must | integration | `api:budgeting/corrections_integration_test.go` |
| SRS-BUD-008 | Must | integration | `api:budgeting/http_integration_test.go` |
| SRS-BUD-009 | Must | unit | `api:budgeting/internal/domain/engine_test.go` |
| SRS-BUD-010 | Must | integration | `api:budgeting/concurrency_integration_test.go`<br>`api:budgeting/http_integration_test.go` |
| SRS-BUD-011 | Must | integration | `api:budgeting/corrections_integration_test.go` |
| SRS-RPT-001 | Must | integration | `api:reporting/http_integration_test.go` |
| SRS-RPT-002 | Must | integration, unit | `api:reporting/http_integration_test.go`<br>`api:reporting/internal/domain/figures_test.go` |
| SRS-RPT-003 | Must | integration | `api:reporting/http_integration_test.go` |
| SRS-RPT-004 | Must | integration, unit | `api:reporting/http_integration_test.go`<br>`api:reporting/internal/domain/figures_test.go` |
| SRS-RPT-005 | Must | integration | `api:reporting/http_integration_test.go` |
| SRS-RPT-006 | Must | integration, E2E | `e2e:ledger-history.spec.ts`<br>`api:reporting/http_integration_test.go` |
| SRS-RPT-007 | Must | integration | `api:reporting/http_integration_test.go` |
| SRS-RPT-008 | Must | integration, web unit | `web:features/reporting/model/pace-chart.test.ts`<br>`api:reporting/http_integration_test.go` |
| SRS-NTF-001 | Must | unit | `api:notification/internal/adapters/smtp/smtp_test.go`<br>`api:notification/internal/adapters/subscribers/invitation_test.go` |
| SRS-NTF-002 | Must | unit | `api:notification/internal/adapters/smtp/smtp_test.go`<br>`api:notification/internal/domain/templates_test.go` |
| SRS-NTF-003 | Must | unit | `api:notification/internal/adapters/smtp/smtp_test.go`<br>`api:notification/internal/adapters/subscribers/password_reset_test.go` |

## 3. Gaps found by the M5.5 audit

| Requirement | Gap | Added |
| ----------- | --- | ----- |
| SRS-AUTH-009 | The per-IP limit for password reset requests (10/hour) was implemented but not tested; only the per-email limit was. | `TestPasswordReset_RateLimitedPerIP` (identity use cases) |
| SRS-NTF-003 | The reset-email subscriber had no test of its own: the send outside the request, 3 attempts, and a failure log without the link. E2E-09 covered only success. | `TestPasswordReset` (notification subscribers) |
| Testing strategy §3 | Property tests for calendar segments and for `total_amount = Σ subtotal` were listed but did not exist. | `TestSegments_PropertiesEveryMonth`, `TestBuildItems_TotalIsSumOfSubtotals` |
| ADR-0004 | The S-06 preview lost precision when q × p was above 2^53, so the web and API could differ by Rp1. | `computeItem` now uses `BigInt`; the cases are in `amounts.json`. |
| ADR-0004, OQ-14 | Transaction totals could reach 10^17, beyond what the browser reads exactly. | OQ-14 (a): item subtotal ≤ Rp1.000.000.000 (SRS-TRX-004), so total ≤ Rp100.000.000.000; ledger migration 0004. |
| SRS-TRX-004 | A total-basis item with a tiny quantity (0.001 with Rp1.000.000.000) derives a unit price of 10^12. The database check allowed only 10^9, so the request failed with 500. | Migration 0004 allows up to 10^12; the ledger integration test records it. |

The other 12 requirements that no test named by ID were already tested by behaviour; their
tests now name them (SRS-AUTH-001, 004, 006, 011, SRS-HH-004, 006, SRS-BUD-001, 003, 004,
006, 008, SRS-NTF-001).
