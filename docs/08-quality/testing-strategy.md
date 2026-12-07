---
id: TEST-STRATEGY
title: Testing Strategy
status: Accepted
version: 1.19.0
owner: Tech Lead
last_updated: 2026-12-07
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
| E2E | few, critical | real API + DB | Playwright | every PR: the full suite (E2E-01..09, a11y scan) on both viewports |

## 3. Financial correctness

- **Golden vectors** TV-001..TV-012 and TV-C1..TV-C6 from the budget engine are
  table-driven tests named after their IDs.
- **BR-002 examples** (SRS §3) are table-driven tests for `ComputeItem`.
- **Property tests**. They use seeded `math/rand/v2` loops or exhaustive ranges; no
  property-testing library is needed.

  | Property | Test |
  | -------- | ---- |
  | `Σ distribute(a, days) = a`; all targets ≥ 0; `\|t_i − a·d_i/D\| < 1` | `TestDistribute_Properties` |
  | For every month 2000–2100, `segments(period)` are contiguous, cover the period, Σ days = days in month, each segment lies inside one week, and there are 4–6 | `TestSegments_PropertiesEveryMonth` |
  | For random valid item lists (1–100 items), each amount equals BR-002 computed with `math/big`, and `total_amount = Σ subtotal` | `TestBuildItems_TotalIsSumOfSubtotals` |
- **Frontend parity** (M5.5). The BR-002 cases live once, in
  `contracts/fixtures/amounts.json`. Expected values are computed with exact integers,
  not with either implementation. The file has four sections:
  - `items`: amounts, including half-up and limit cases;
  - `transactions`: totals;
  - `quantities`: API strings with canonical form or error code;
  - `amount_inputs`: `parseIDR` input. This section is web only, because the API takes
    integers.

  Both sides read the file:
  - Go: `ledger/internal/domain/amounts_parity_test.go`, through `ItemAmounts`,
    `BuildItems` and `quantity.Parse`;
  - web: `features/ledger/model/amounts.parity.test.ts`, through `computeItem`, the S-06
    preview (`itemSubtotal`, `totalPreview`), `parseQty`/`qtyToApi` and `parseIDR`.

  A new money rule adds its cases to the fixture first. The fixture's limit cases showed
  that the preview lost precision when q × p is above 2^53; it now uses `BigInt`
  (OQ-14).

## 4. Authorization suite

For every household-scoped operation in the OpenAPI file, a test runs as:
anonymous (401), non-member (404), member (allowed or 403 per SRS §4), owner (allowed),
creator vs non-creator for transaction modification. A CI check fails if an operation
has no authorization test (operation IDs are enumerated from the contract).

Chat paths (MVP 2, SRS MVP 2 §4) are not in the contract. `TestChat_AuthorizationMatrix_SRS4`
(`capture/chat_authz_integration_test.go`, M11.1) lists them with the roles §4 gives them
(owner, member, a linked user without a household, an unlinked Telegram user): record,
question, cancel and correct own, cancel and correct others', button presses, the recap
switch and unlink. It runs each row through the real poller and the fake Bot API and
fails when a listed row was not exercised (verified by deleting one).

How it is enforced (`internal/platform/contracttest`, M5.1):

- Each module's matrix test records its rows with `contracttest.Row(t, method, path, who,
  status)`. The role comes from the row label's first words (`anonymous`, `non-member`,
  `member`, `owner`, `non-creator`). A row counts only when its status is the role's
  outcome: 401, 404, 2xx or 403, 2xx, 403. Validation rows such as "owner bad period" →
  422 do not count.
- Each module's `…_ContractCoverage` test calls `contracttest.AssertAuthz(t, "<tag>",
  extra)`. For every operation with that tag in the contract it requires:
  - all four roles when the path has `{householdId}`;
  - `anonymous` for other protected operations;
  - nothing for public ones (`security: []`).
  `extra` adds roles per operation; ledger requires `non-creator` for `updateTransaction`
  and `deleteTransaction`.
- `TestEveryOperationIsGuardedByAModuleGate` checks two things: every operation has
  exactly one module tag, and every module's tests call `AssertAuthz` for it. A new
  operation therefore cannot ship without its rows.

## 5. Concurrency tests

- Two concurrent budget changes → final allocations equal one sequential order; no
  duplicate revision numbers.
- Concurrent reconcile calls → identical result, no duplicate rollover revisions.
- Two updates with the same `version` → one succeeds, one gets `version_conflict`.
- Concurrent demotion of the last two owners → at most one succeeds.
- Two confirmations of one import → recorded once: different keys → one 201 and one 404;
  the same key → both get the first result (`TestImport_ConfirmConcurrent`, SRS-IMP-007,
  BR-024).

Where they live: `TestBudgeting_ConcurrentChanges` and `TestBudgeting_ConcurrentReconcile`
(`budgeting/concurrency_integration_test.go`, M5.2). Each runs three rounds and compares
every stored budget, allocation and revision row with a fresh household that received the
same requests one at a time. Also: `TestBudgeting_ConcurrentCreate` (first PUTs),
`TestLedger_EditDelete` (two concurrent edits with one `version` → one `version_conflict`), `TestHousehold_LastOwnerConcurrency`.
Removing the budget row lock (`GetBudgetForUpdate … FOR UPDATE`) makes the changes test
fail with 500s. The reconcile test did not fail without the lock on a local run, because
its window is too short to hit reliably. It guards the outcome (equal to one reconcile,
no duplicate rollovers); the lock itself is guarded by the changes test.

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
| E2E-10 | MVP 2 text entry: `Le Mineral 26k` (price badge ↑1k), `kangkung 10` (read as Rp10.000), `kopi 18k #b` (issue) → Simpan blocked → fix → saved; the S-08 row shows the badge (US-026, US-037) |
| E2E-11 | MVP 2 pasted receipt: discount folded into ROTI, TOTAL mismatch warning, Lumbung table help; new household picks a category (US-027) |
| E2E-13 | MVP 2 Telegram link: Profil → **Hubungkan Telegram** → deep link and QR, 10-minute countdown → `/start <code>` through the fake Bot API → the bot confirms and the card switches to linked without a reload → **Putuskan** → linked again → `/putus` (US-024, US-025 AC-025-1) |
| E2E-14 | MVP 2 chat recording: link → `teh 10k #makan` through the fake Bot API → "Tercatat" with **Batalkan** → the overview's recent list and week card show it → **Batalkan** → the reply is edited to "Dibatalkan" and the overview is empty again (US-028, US-030) |
| E2E-15 | MVP 2 weekly recap: link → **Rekap mingguan** on by default in Profil ("Setiap Senin pukul 07.00") → the recap job runs at the test clock (a Wednesday, so this week's Monday 07:00 has passed) → the recap of the week before arrives ("target tidak dilacak" without a budget) → **Mati** in Profil, kept after a reload, nothing more is sent (US-036) |
| E2E-16 | MVP 3 income: S-14 Pemasukan tab lists Gaji → S-06 **Pemasukan** → `5jt`, Gaji, a note → "Pemasukan tersimpan · +Rp5.000.000" → the dashboard's week and month actual unchanged, not in recent transactions → S-08 row with "+" and "Pemasukan", both totals → **Jenis** filter Pemasukan / Pengeluaran / Semua → S-09 shows the amount, edit to `5,5jt` (US-038, SRS-INC-001..004) |
| E2E-17 | MVP 3 budget period: this month's budget Rp3.000.000 → S-22 on Rumah tangga: start day 25 → "Berlaku setelah {last day}", "Periode transisi 1–24 {next month} (24 hari)", suggested Rp2.400.000 → **Atur anggaran periode transisi** → S-10 with the badge "Periode transisi · 24 hari", **Atur anggaran (usul: Rp2.400.000)** → its weeks, all planned, Σ targets Rp2.400.000 → **Periode berikutnya** "25 … – 24 …" (US-040, AC-040-1, AC-040-2, BR-032, BR-033) |
| E2E-12 | MVP 2 import: CSV → proposed columns → fix a price, skip a row, join two transactions → Simpan semua → Transaksi filtered to the imported dates → same file again shows the duplicate warning; a WhatsApp export from S-06 opens in Impor (one transaction per message, category picked); a pasted spreadsheet range (US-032..US-034, BR-030) |

Telegram (M9.2, ADR-0029): no test calls Telegram. Go tests start the fake Bot API
(`capture/internal/adapters/telegram/fakebot`) with `httptest`; the E2E API runs with
`TELEGRAM_FAKE=true`, so specs send the bot messages and read its replies through
`/api/v1/_test/telegram` (`POST /updates`, `GET /sent`, `POST /recap?chat_id=`).

Viewports: 390×844 and 1440×900. Clock control: API started with a fixed-clock flag
in test mode only (`APP_ENV=test`): Playwright passes `TEST_CLOCK` (default
`2026-11-18T10:00:00+07:00`, a Wednesday in the third week of a month; override with
`E2E_TEST_CLOCK`, defined in `e2e/support/clock.ts`). The API clock starts at that
instant and then runs in real time; every browser context installs the same instant, so
the web app, the API and the specs share one "today" (ADR-0022). Keep the instant hours
away from midnight in Asia/Jakarta (browser and server clocks drift by the run's length).

A journey runs once the milestone that builds it lands (ADR-0020 §5). Status
2026-12-01 (summary — normative source: ADR-0020):

| ID | Status | Missing until |
| -- | ------ | ------------- |
| E2E-01 | runs in full (register → onboarding → create household → default categories visible → reload, log out, log in back to the household) | — |
| E2E-03 | runs in full (4 items incl. 0.5 kg line total → Rp80.000 previewed and saved, page unchanged) | — |
| E2E-02 | runs in full (`reporting.spec.ts`: owner sets this month's budget from the overview CTA; quick entry Teh 10k over the overview → the week card's remaining target drops by Rp10.000 without a reload; then pace verdict "Rp178.333 di atas rencana", over target, week change, categories, over budget — AC-018-1..4, AC-009-2, AC-009-4) | — |
| E2E-06, E2E-08 | run in full (one test: invite by link, register through the link, join; member sees no owner actions, API 403) | — |
| E2E-07 | runs in full (email invitation read from Mailpit → register with that address → join) | — |
| E2E-04 | runs in full (edit a price → total recalculated, the overview and the monthly report show it; stale edit refused; delete → gone from the list, the overview and the monthly report; undo after save) | — |
| E2E-05 | runs in full (owner sets next month → all weeks planned, Σ targets = budget; change with reason → revision 2 listed; same amount → no revision; following month suggests the last amount; this month → one current week) | — |
| E2E-09 | runs in full | — |
| E2E-10, E2E-11 | run in full (`capture.spec.ts`, M7.3); the a11y scan adds S-06 text mode and a draft with issues and a price badge, and S-08 with a badge | — |
| E2E-12 | runs in full (`import.spec.ts`, M8.3, two tests); the a11y scan adds S-19 step 3 with an issue | — |
| E2E-13 | runs in full (`telegram.spec.ts`, M9.3); the a11y scan adds S-16 with a link code | — |
| E2E-14 | runs in full (`telegram.spec.ts`, M9.4a) | — |
| E2E-15 | runs in full (`telegram.spec.ts`, M10.2a); the a11y scan adds S-16 with the recap switch | — |
| E2E-17 | runs in full (`budgeting.spec.ts`, M12.4); dates follow the E2E clock | — |
| E2E-16 | runs in full (`income.spec.ts`, M12.1); M12.2 adds E2E-16b: S-05 **Pemasukan & sisa** empty state (sisa "—", no rate) → **Catat pemasukan** → `7,5jt` Gaji → Rp7.500.000 / Rp1.950.000 / Rp5.550.000 / 74,0% → **Lihat** filters Transaksi to income (US-041) | — |

Feature tests outside the E2E IDs follow the same rule. The AC-011-4 test (`budgeting.spec.ts`)
needs an earlier and a later week in the current month; the fixed E2E date provides both
(no date-dependent skips).

Code: `apps/web/e2e/` (one spec per journey group; helpers in `e2e/support/`). Test
names start with the E2E ID. Specs import `test` from `e2e/support/test.ts`, which gives
each test its own client IP for the per-IP rate limits (ADR-0021).

### 6.1 Accessibility scan (NFR-05, M5.4)

`e2e/a11y.spec.ts` runs axe-core (`@axe-core/playwright`, ADR-0024) with the WCAG 2.0/2.1
A and AA rules on both viewports. Every violation fails the test; there is no allow-list.

| Test | Screens scanned |
| ---- | --------------- |
| signed-out screens | S-01 Masuk and S-02 Daftar, each before and after submitting empty (field errors); S-17; S-18 with an invalid link; S-03 with an invalid invitation |
| household screens with data | S-04; S-05 empty and with a budget and 3 transactions; S-06 open, its category list open (M6), then with field errors; S-08; S-09; the current month's Anggaran; S-10; S-11; S-12; Pengaturan; S-14; S-15; S-16; S-13 with an invitation link shown |
| MVP 2 screens (in their journeys, M11.3) | S-06 Tulis atau tempel and a draft with issues and a price badge (`a11y.spec.ts`); S-19 Sumber, Kolom and Periksa with an issue (`import.spec.ts`); S-16 with a link code and with the recap switch (`telegram.spec.ts`); S-12 with "Harga berubah bulan ini" rows and badges (`reporting.spec.ts`) |

- **Helper.** `expectAccessible(page, screen)` in `e2e/support/a11y.ts`. It scans a
  screen after its title is visible and its requests have settled. It uses soft
  assertions, so one run reports every screen's violations.
- **New screens.** A new screen or overlay is added to the spec in the PR that builds
  it (ADR-0024).
- **Manual checks.** Keyboard order, focus visibility, screen-reader wording and zoom are
  still checked by hand (e.g. MT-ID-28, MT-HH-09).
- **First run (2026-12-01)** found and fixed 3 defects:
  - the header profile link's name did not contain its initials (WCAG 2.5.3);
  - the hidden photo file input on S-16 had no label;
  - the report tables and chart scrolled sideways on phones without keyboard access
    (WCAG 2.1.1). The shared `ScrollRegion` atom fixes this.

## 7. Test data

- Each test builds its own data: through the module's HTTP API in integration tests (a
  per-test `world` or `env` helper), or with plain struct literals and small helpers in
  unit tests. There are no shared mutable fixtures. Shared read-only cases live in
  `contracts/fixtures/` (§3).
- Fake clock and timezone always explicit in tests.
- Each integration test gets a fresh database with the migrations applied
  (`dbtest.New`), so tests never share rows and can run in parallel.
- E2E tests create their own users and households on one fixed date (§6, §9).

## 8. Quality gates (CI)

| Gate | Threshold |
| ---- | --------- |
| Go tests (incl. `internal/archtest` boundaries), vet, golangci-lint | pass |
| Domain + kernel coverage | ≥ 90% lines |
| Overall backend coverage | ≥ 75% |
| Frontend typecheck, lint (boundaries), unit tests | pass |
| OpenAPI lint | pass, no warnings |
| Contract + authorization tests | 100% of operations covered |
| E2E (E2E-01..E2E-09) | pass on both viewports; the full suite runs on every PR (§6, ADR-0020) |
| BR-002 parity (`contracts/fixtures/amounts.json`) | Go and web tests pass on the same cases (§3) |
| Accessibility scan (`e2e/a11y.spec.ts`, part of `pnpm e2e`) | no axe WCAG 2.1 AA violation on any scanned screen, both viewports (§6.1, ADR-0024) |
| `govulncheck`, dependency audit | no high/critical |
| Fuzzing of untrusted-input readers (`make fuzz`, CI job `api / check`) | XLSX (`FuzzRead`) and CSV (`FuzzReadCSV`) readers run 30 s each with no panic and no table beyond the SRS-IMP-002 limits (ADR-0028); bad-file cases (ZIP bomb, DOCTYPE, paths outside `xl/`) are plain tests |
| NFR-01 performance (`make perf`, CI job `api / perf`) | p95 dashboard ≤ 300 ms, record transaction ≤ 200 ms with 10k transactions; the monthly report is held to the dashboard's limit (M10.2b); CI allows 2× (`PERF_FACTOR=2`) |
| NFR-12 chat reply (`make perf`, CI job `api / perf`) | p95 ≤ 2 s from an update queued in the fake Bot API to the reply delivered back, through the real poller, parser, ledger and outbox, with a 10k-transaction history (`TestPerf_NFR12`, `internal/bootstrap/perf_chat_test.go`; 29 messages, under the SRS-CHT-011 limit; `PERF=1` only, `PERF_FACTOR` applies) |
| SRS-PRS-007 parse time (`make perf`, CI job `api / perf`) | 50-line entry text ≤ 50 ms per parse (`TestParser_Performance50Lines`, `PERF=1` only, `PERF_FACTOR` applies); not part of the plain test run, which is instrumented for coverage |
| SRS-IMP-010 import preview (`make perf`, CI job `api / perf`) | 1 000-row CSV preview through the HTTP API ≤ 2 s (`TestImport_Performance1000Rows`, `PERF=1` only, `PERF_FACTOR` applies) |

### 8.1 Performance check (NFR-01, M5.3)

`TestPerf_NFR01` (`internal/bootstrap/perf_test.go`) runs only with `PERF=1` (`make perf`,
needs `TEST_DATABASE_URL`). Setup:

- It builds the whole app in-process, registers an owner, creates a household (default
  categories) and sets this month's budget.
- It seeds 10 000 live transactions spread over the last 365 days, 1–3 items each, in one
  SQL statement, then runs `ANALYZE`.
- It checks that the dashboard's month actual equals the database, so the measurement
  really reads the seeded rows.

Measurement: 20 warm-up requests, then 200 requests each of `getDashboard` and
`recordTransaction` (two items). Requests go straight to the HTTP handler, so the numbers
are server side without the network, as NFR-01 defines.

`PERF_FACTOR` multiplies the limits; CI uses 2.

Local result 2026-12-01 (Windows laptop, PostgreSQL 18 on the same machine):

| Operation | p50 | p95 | NFR-01 limit (p95) |
| --------- | --- | --- | ------------------ |
| `getDashboard` | 2.4 ms | 3.8 ms | 300 ms |
| `recordTransaction` | 1.7 ms | 2.8 ms | 200 ms |

Production adds the round trips to a remote database (Neon). Measure there once the API
host is decided (OQ-09).

## 9. Running E2E

Where: GitHub Actions workflow `e2e.yml` on every pull request and push to `main` that
touches `apps/web/**`, `services/api/**` or `contracts/**` (ADR-0020). PostgreSQL and
Mailpit are service containers; Playwright starts the API (`go run ./cmd/api`,
`APP_ENV=test`) and `next start`. On failure the Playwright report and traces are a
workflow artifact (`playwright-report`, 7 days).

Locally (native, ADR-0017), from `apps/web`:

1. Once: `pnpm e2e:install` (Chromium) and `brew install mailpit`.
2. Start Mailpit in its own terminal: `mailpit` (SMTP 1025, inbox and API on 8025).
3. A database for E2E: `dropdb --if-exists lumbung_e2e && createdb lumbung_e2e`
   (recreate it for a clean run; migrations run on API start).
4. `pnpm e2e`. It builds the web app, starts the API on 8082 and the web on 3002, runs
   both viewports in Chromium, and stops the servers. Report: `pnpm exec playwright show-report`.

Overrides: `E2E_DATABASE_URL`, `E2E_API_PORT`, `E2E_WEB_PORT`, `E2E_SMTP_URL`,
`E2E_MAILPIT_URL`, `E2E_SKIP_BUILD=1` (reuse an existing `next build` made with
`API_ORIGIN=http://localhost:<E2E_API_PORT>`).

Rules: each test creates its own users with unique emails; a run registers at most
4 users so it stays under the in-memory "register 5 per hour per IP" limit
(ADR-0020 §6).
