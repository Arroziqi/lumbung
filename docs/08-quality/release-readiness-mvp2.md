---
id: RELEASE-READINESS-MVP2
title: Release Readiness — MVP 2
status: Living
version: 1.0.0
owner: Product Owner
last_updated: 2026-12-04
related: [SRS-MVP2, US-MVP2, TEST-STRATEGY, DELIVERY-PLAN-MVP2, RELEASE-READINESS]
---

# Release Readiness — MVP 2

The state of the SRS MVP 2 §8 release criteria and which tests cover each MVP 2
requirement (criterion 1). Made by the M11.4 audit; refresh it before Phase 4 and whenever
a requirement changes. MVP 1 has its own [release readiness](release-readiness.md).

## 1. Release criteria (SRS MVP 2 §8)

Status 2026-12-04, M11.4 (`main` after M7–M11.3):

| # | Criterion | Status | Evidence |
| - | --------- | ------ | -------- |
| 1 | All `Must` requirements implemented and covered by tests in the traceability matrix | **Met** | §2: each of the 68 `Must` (and 3 `Should`) requirements is named by at least one test, directly or through the acceptance criteria of its story. The audit found 1 `Must` behaviour not implemented and 2 acceptance criteria without a test, and closed them (§3). |
| 2 | Every parser vector PV-* passes; corpus accuracy ≥ 90% | **Met** | `TestParser_Vectors` (PV-001..PV-039) and `TestParser_CorpusAccuracy`: **26/26 = 100%** on `contracts/fixtures/entry-corpus.jsonl`. The rules were written from this corpus (M7.1), so new real lines remain the real test; the corpus is below the 200 lines planned (delivery plan, M7.0). |
| 3 | MVP 1 release criteria still pass (regression) | **Met** | Full Playwright regression on every PR (E2E-01..E2E-15, both viewports) and the MVP 1 integration suites; MVP 1 [release readiness](release-readiness.md) criteria 1–5 unchanged. |
| 4 | Authorization suite covers every new operation and every chat path | **Met** | HTTP: the contract gate (`contracttest.AssertAuthz`, capture tag incl. `updateTelegramLink`). Chat: `TestChat_AuthorizationMatrix_SRS4` (M11.1, testing strategy §4). |
| 5 | E2E: web text entry, import and profile linking on both viewports; the chat journey against the fake Bot API | **Met** | E2E-10/11 (`capture.spec.ts`), E2E-12 (`import.spec.ts`), E2E-13/14/15 (`telegram.spec.ts`), with the fake Bot API (ADR-0029). |
| 6 | No open `Blocking` open question for MVP 2 | **Met** | OQ-15..OQ-21 resolved. OQ-09 (API host) stays open and blocks Phase 4 for MVP 1 and MVP 2 alike. |

Gates beyond §8:

| Requirement | Status | Evidence |
| ----------- | ------ | -------- |
| NFR-11 parse and import preview | Met locally | `make perf`: 50 lines ≈ 1.6 ms per parse (≤ 50 ms), 1 000-row preview ≈ 35 ms (≤ 2 s). |
| NFR-12 chat reply ≤ 2 s | Met locally | `TestPerf_NFR12`: p95 ≈ 29 ms with a 10k-transaction history (M11.2). Telegram's own delivery is excluded, as the SRS says. |
| NFR-05 WCAG 2.1 AA for the MVP 2 screens | Automated part met | axe scans of S-06 text mode and drafts, S-16 (code, recap switch), S-19 (all steps), S-12 with price changes (M11.3). Manual keyboard and screen-reader checks remain. |
| Manual scenarios | Open | MT-CP-01..MT-CP-20 in [manual test scenarios](manual-test-scenarios.md) §7–§8, to run once with a real bot token (never shared). |

## 2. Requirement → tests

Files are relative to `services/api/internal/modules/` (Go) or `apps/web/` (`web/`).
Generated from the test sources by searching each requirement ID, then its story's ID and
acceptance criteria; reviewed by hand in the M11.4 audit.

| Requirement | Priority | Tests (first three files naming it, or its story) |
| ----------- | -------- | ------------------------------------------------ |
| SRS-CHN-001 | Must | `capture/link_integration_test.go`, `web/e2e/telegram.spec.ts` (via US-024) |
| SRS-CHN-002 | Must | `capture/link_integration_test.go`, `web/src/features/capture/model/telegram.test.ts` |
| SRS-CHN-003 | Must | `capture/link_integration_test.go`, `web/e2e/telegram.spec.ts` (via US-024) |
| SRS-CHN-004 | Must | `capture/link_integration_test.go`, `web/e2e/telegram.spec.ts` (via US-024) |
| SRS-CHN-005 | Must | `capture/link_integration_test.go` |
| SRS-CHN-006 | Must | `capture/link_integration_test.go`, `web/e2e/telegram.spec.ts` (via US-024) |
| SRS-CHN-007 | Must | `capture/internal/adapters/telegram/telegram_integration_test.go` |
| SRS-CHN-008 | Must | `capture/chat_authz_integration_test.go`, `capture/internal/adapters/telegram/telegram_integration_test.go`, `capture/link_integration_test.go` |
| SRS-CHN-009 | Must | `capture/link_integration_test.go`, `web/e2e/telegram.spec.ts` (via US-025) |
| SRS-CHN-010 | Must | `capture/link_integration_test.go` |
| SRS-CHN-011 | Must | `bootstrap/telegram_test.go`, `capture/internal/adapters/telegram/client_test.go`, `capture/link_integration_test.go` |
| SRS-PRS-001 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-PRS-002 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-PRS-003 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-PRS-004 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-PRS-005 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-PRS-006 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-PRS-007 | Must | `capture/internal/domain/parser/vectors_test.go` |
| SRS-PRS-008 | Must | `capture/http_integration_test.go` |
| SRS-PRS-009 | Must | `ledger/internal/domain/snapshot_test.go` |
| SRS-PRS-010 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-DRF-001 | Must | `capture/chat_integration_test.go`, `capture/chat_questions_integration_test.go`, `capture/http_integration_test.go` (via US-026, US-028) |
| SRS-DRF-002 | Must | `capture/chat_integration_test.go`, `capture/confirm_integration_test.go`, `web/e2e/capture.spec.ts` |
| SRS-DRF-003 | Must | `capture/chat_integration_test.go`, `capture/chat_questions_integration_test.go`, `capture/http_integration_test.go` (via US-026, US-028) |
| SRS-DRF-004 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-DRF-005 | Must | `web/e2e/capture.spec.ts` (via US-027) |
| SRS-DRF-006 | Must | `capture/chat_integration_test.go` |
| SRS-CHT-001 | Must | `capture/internal/adapters/telegram/telegram_integration_test.go` |
| SRS-CHT-002 | Must | `capture/internal/domain/chat/chat_test.go` |
| SRS-CHT-003 | Must | `capture/chat_integration_test.go` |
| SRS-CHT-004 | Must | `capture/chat_integration_test.go`, `capture/internal/domain/chat/chat_test.go` |
| SRS-CHT-005 | Must | `capture/chat_integration_test.go` |
| SRS-CHT-006 | Must | `capture/chat_corrections_integration_test.go` |
| SRS-CHT-007 | Must | `capture/chat_questions_integration_test.go` |
| SRS-CHT-008 | Must | `capture/chat_corrections_integration_test.go` |
| SRS-CHT-009 | Must | `capture/chat_integration_test.go`, `capture/internal/adapters/telegram/telegram_integration_test.go` |
| SRS-CHT-010 | Must | `capture/chat_corrections_integration_test.go`, `capture/chat_integration_test.go`, `capture/internal/adapters/telegram/telegram_integration_test.go` |
| SRS-CHT-011 | Must | `bootstrap/perf_chat_test.go`, `capture/chat_corrections_integration_test.go` |
| SRS-CHT-012 | Must | `bootstrap/perf_chat_test.go`, `capture/internal/adapters/telegram/telegram_integration_test.go` |
| SRS-CHT-013 | Must | `capture/internal/domain/chat/chat_test.go` |
| SRS-CHT-014 | Should | `capture/chat_corrections_integration_test.go` |
| SRS-WEB-001 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-WEB-002 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-WEB-003 | Must | `capture/http_integration_test.go`, `capture/internal/app/parse_test.go`, `web/e2e/capture.spec.ts` (via US-026) |
| SRS-WEB-004 | Should | `web/e2e/capture.spec.ts` (via US-027) |
| SRS-IMP-001 | Must | `web/e2e/import.spec.ts` |
| SRS-IMP-002 | Must | `capture/import_integration_test.go` |
| SRS-IMP-003 | Must | `capture/import_integration_test.go` |
| SRS-IMP-004 | Must | `capture/import_integration_test.go`, `web/src/features/capture/model/import.test.ts` |
| SRS-IMP-005 | Must | `capture/import_integration_test.go`, `web/e2e/import.spec.ts` |
| SRS-IMP-006 | Must | `capture/confirm_integration_test.go`, `capture/internal/domain/importing/edits_test.go`, `web/e2e/import.spec.ts` |
| SRS-IMP-007 | Must | `capture/confirm_integration_test.go`, `web/e2e/import.spec.ts` |
| SRS-IMP-008 | Must | `capture/confirm_integration_test.go`, `web/e2e/import.spec.ts` |
| SRS-IMP-009 | Must | `capture/internal/domain/importing/importing_test.go`, `capture/internal/domain/parser/exports_test.go` |
| SRS-IMP-010 | Must | `capture/import_integration_test.go` |
| SRS-IMP-011 | Must | `capture/chat_corrections_integration_test.go`, `capture/confirm_integration_test.go`, `capture/import_integration_test.go` |
| SRS-RCP-001 | Must | `capture/chat_recap_integration_test.go` |
| SRS-RCP-002 | Must | `capture/chat_recap_integration_test.go` |
| SRS-RCP-003 | Must | `capture/chat_recap_integration_test.go` |
| SRS-RCP-004 | Must | `capture/chat_recap_integration_test.go`, `capture/link_integration_test.go`, `web/e2e/telegram.spec.ts` |
| SRS-RCP-005 | Must | `capture/chat_recap_integration_test.go` |
| SRS-TRX-015 | Must | `capture/chat_integration_test.go` |
| SRS-TRX-016 | Must | `capture/chat_integration_test.go` |
| SRS-TRX-017 | Must | `ledger/internal/app/record_many_test.go` |
| SRS-TRX-018 | Must | `capture/http_integration_test.go` |
| SRS-TRX-019 | Must | `capture/chat_recap_integration_test.go`, `capture/http_integration_test.go`, `capture/internal/domain/chat/chat_test.go` (via US-037) |
| SRS-PRC-001 | Must | `capture/chat_recap_integration_test.go`, `capture/http_integration_test.go`, `capture/internal/domain/chat/chat_test.go` (via US-037) |
| SRS-PRC-002 | Must | `capture/chat_recap_integration_test.go`, `capture/http_integration_test.go`, `capture/internal/domain/chat/chat_test.go` (via US-037) |
| SRS-PRC-003 | Must | `capture/chat_recap_integration_test.go`, `capture/http_integration_test.go`, `capture/internal/domain/chat/chat_test.go` (via US-037) |
| SRS-PRC-004 | Must | `reporting/http_integration_test.go`, `reporting/internal/app/monthly_test.go`, `web/e2e/reporting.spec.ts` |
| SRS-PRC-005 | Should | `capture/chat_recap_integration_test.go`, `capture/http_integration_test.go`, `capture/internal/domain/chat/chat_test.go` (via US-037) |

## 3. Audit findings (M11.4)

| Finding | Fixed by |
| ------- | -------- |
| BR-021 `possible_duplicate` (AC-026-9, `Must`) was specified (SRS, UX spec §3.1) but not implemented: no warning reached the web draft or the chat | Ledger `HistoryReader.Duplicate`; the warning on `parseEntry` drafts (contract 1.18.0 `DraftWarning.duplicate`) and on chat replies ("⚠️ Mungkin dobel dengan …"); web banner "Mungkin dobel dengan … di tanggal yang sama." with **Lihat**. Tests: ledger unit, capture unit and integration, E2E `capture.spec.ts` AC-026-9. |
| AC-028-8 (a chat entry when this week's target is exceeded) had no test | `TestChat_RecordsOverTarget_AC0288` |
| AC-037-5 (a row shows the largest change and "+N") had no test | `changedItems` extracted and tested; `price-change-badge.test.tsx` |

## Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.0.0 | 2026-12-04 | First version (M11.4 audit). |
