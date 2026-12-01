---
id: DELIVERY-PLAN
title: Delivery Plan — MVP 1
status: Accepted
version: 1.3.0
owner: Product Owner
last_updated: 2026-11-30
related: [PRD-MVP1, US-MVP1, TEST-STRATEGY]
---

# Delivery Plan — MVP 1

Phases are gated (AGENTS.md §8). No dates are committed here; sizing happens at the
start of each phase.

## Phase 0 — Foundation documents (done 2026-11-25)

| Deliverable | Document | Status |
| ----------- | -------- | ------ |
| Constitution, agent manual, skills | `docs/00-governance/`, `AGENTS.md`, `.agents/skills/` | Accepted |
| Vision, PRD, glossary | `docs/01-product/` | Accepted |
| SRS, user stories | `docs/02-requirements/` | Accepted |
| Architecture + ADRs + tech radar | `docs/03-architecture/` | Accepted |
| Budget engine | `docs/04-domain/budget-engine.md` | Accepted |
| Domain model | `docs/04-domain/domain-model.md` | Living |
| Database schema | `docs/05-data/` | Living |
| API contract | `contracts/openapi/` | Living |
| API guidelines | `docs/06-api/` | Accepted |
| UX baseline | `docs/07-design/` | Finalized in Phase 1 |
| Testing strategy, engineering standards, delivery plan | `docs/08-quality/`, `docs/09-engineering/` | Accepted |

**Exit (met 2026-11-25):** Product Owner approved the high-level documents; low-level
contracts are `Living` and evolve during development; all open questions resolved.

## Phase 1 — UI/UX design (done 2026-11-29)

Design is done as code (ADR-0014): tokens and a clickable prototype in `design/`,
followed by a usability check (UX spec §8).

| # | Work | Status |
| - | ---- | ------ |
| 1.1 | Design tokens with contrast validation | Done (2026-11-25) |
| 1.2 | Clickable prototype S-01..S-18, all states, both themes and roles | Done (2026-11-25), awaiting review |
| 1.3 | Brand name (OQ-05) | Done: Lumbung (2026-11-25) |
| 1.4 | Product Owner review → revisions | Round 1 done (2026-11-27): pace chart, single-form entry with suggestions, date-range filter, tables, header and logo. Awaiting next review. |
| 1.5 | Usability check: record 5 real receipts; single item ≤ 10 s | Moved to Phase 4 pilot (run on the real app, not the prototype) |

**Exit (met 2026-11-29):** UX spec 1.0.0, design system, and tokens accepted by the Product Owner.

## Phase 2 — Technical foundation (in progress, started 2026-11-29)

| # | Work | Done when |
| - | ---- | --------- |
| 2.1 | Monorepo scaffolding per ADR-0011; `.env.example`; native local PostgreSQL setup (ADR-0017) | `make -C services/api run` serves health endpoints against local PostgreSQL |
| 2.2 | `services/api` skeleton: bootstrap, platform (config, db, httpserver, events, clock, logging), kernel (money, quantity, calendar, ids, apperr) with tests (TV-C*) | health endpoints; kernel tests green |
| | **Progress 2026-11-29:** 2.1 and 2.2 done. Go module `lumbung/services/api`; kernel (money, quantity, calendar, ids, actor, apperr) with BR-002 and TV-C1..C6 tests; platform (config, logging, clock, database UnitOfWork + after-commit, events bus, httpserver with problem+json, `/healthz`, `/readyz`); `make check` green; DB integration test green on local PostgreSQL 18. Next: 2.3. | |
| | **Progress 2026-11-29 (2):** 2.3 done. Per-schema goose migrations (`<schema>.schema_migrations`), applied on start or with `api migrate`. Module template `internal/modules/_template` + `make module name=<m>`; identity scaffolded from it. Architecture test `internal/archtest` fails on forbidden imports (verified with an injected violation). `dbtest.New` gives each integration test its own migrated database. Next: 2.4 (web skeleton). | |
| | **Progress 2026-11-29 (3):** 2.4 done. `apps/web`: Next.js 16 App Router, React 19, TypeScript 5 strict, Tailwind 4 themed from `tokens.json` (semantic utilities only), TanStack Query, next-intl (`id-ID`), `openapi-fetch` with types generated from the contract, ESLint feature-boundary policies (verified with injected violations), Vitest (money/quantity BR-002 tests). Same-origin proxy to the Go API verified. `pnpm check` and `pnpm build` green. Next: 2.5 (CI + deployment). | |
| | **Progress 2026-11-29 (4):** 2.5 repository side done (ADR-0018, accepted 2026-11-29). Workflows `api` (gofmt, vet, golangci-lint, `go test -race` on PostgreSQL 18, coverage gates domain+kernel ≥ 90% / overall ≥ 75%, govulncheck), `web` (generated-file drift, `pnpm check`, build, audit), `contract` (Redocly `recommended-strict`), `backup` (daily `pg_dump`, private repo only). `services/api/Dockerfile` (distroless), `apps/web/vercel.json` (`render.yaml` later removed: Blueprints need a card, ADR-0019), runbook `docs/09-engineering/deployment.md`. Local: lint 0 issues, coverage 99.1% / 92.5%. Remaining for 2.5: Product Owner creates the GitHub repo and provider accounts (runbook §2–§7) and the done check passes; Sentry SDKs; contract/authz tests and E2E smoke gates arrive with 2.6. | |
| | **Progress 2026-11-29 (5):** GitHub (`wawanyente-ai/lumbung`, private) with CI green; Vercel project `lumbung-web` created; Neon project `lumbung` created. **API hosting deferred (OQ-09):** Render needs a card even for Free. The API runs locally meanwhile; 2.5 production items (Render, keep-alive, backup secret, done check) wait for OQ-09. Phase 2 continues with 2.6. | |
| 2.3 | Module template (empty `ledger` with README, migrations, layers) + boundary lint | CI fails on a forbidden import |
| 2.4 | `apps/web` skeleton: App Router, Tailwind, shadcn/ui, i18n, TanStack Query, generated API types, boundaries lint | typecheck/lint/test green |
| 2.5 | CI pipeline (path filters, gates of testing strategy §8) + zero-cost, no-card deployment per ADR-0013 (Vercel, Render Free + uptime keep-alive, Neon, Gmail SMTP, Sentry, daily `pg_dump`) | green on `main`; a commit to `main` deploys; health check reachable through the web origin |
| 2.6 | identity module (register/login/refresh/logout/forgot/reset) + web auth pages | US-001, US-002, US-022 pass |
| | **Progress 2026-11-29 (6):** 2.6 implemented (branch `feat/identity-auth`). API: `platform/auth` (EdDSA JWT, kid rotation, `Require`), `platform/ratelimit`, identity use cases + sqlc repos + migration 0002, notification module (SMTP, async reset email). Web: `/login`, `/register`, `/forgot-password`, `/reset-password`, session refresh in `shared/api/session.ts`, signed-in placeholder home. Tests: domain/app units, HTTP + PostgreSQL integration with every identity response validated against the contract (7/7 operations), web units; coverage domain+kernel 99.4% / overall 91.0%. Manual scenarios: `docs/08-quality/manual-test-scenarios.md` §1. Not done: Playwright E2E smoke gate (E2E-01, 02, 03, 06) → next step before M1; Sentry SDKs; API hosting (OQ-09). | |
| | **Progress 2026-11-30 (7):** E2E smoke gate (ADR-0020, accepted 2026-11-30). Playwright 1.65 in `apps/web/e2e`, `pnpm e2e`, Chromium at 390×844 and 1440×900; workflow `e2e.yml` with PostgreSQL + Mailpit service containers. Runs now: E2E-01 identity part (register, reload keeps the session, log out, log in) and E2E-09 in full (reset link read from Mailpit, old session signed out). Not runnable yet, added by their milestone: E2E-01 household + categories (M1, M2), E2E-02 and E2E-03 (M2), E2E-06 (M1). Remaining in Phase 2: Sentry SDKs; API hosting (OQ-09). | |

## Phase 3 — Feature implementation (milestones)

| Milestone | Scope | Stories |
| --------- | ----- | ------- |
| M1 Household | create household, members, roles, settings, invitations (link + email), notification module; E2E-01 household part, E2E-06 into the smoke run | US-003..US-008 |
| | **Progress 2026-11-30 (M1.1):** M1 split into 4 PRs (1 create household + onboarding, 2 members/roles/settings, 3 link invitations, 4 email invitations); OQ-10 and OQ-11 resolved. PR 1 (branch `feat/household-create`): household module with migration 0002 (households, members), `createHousehold`, `listMyHouseholds`, `getHousehold`, `HouseholdCreated` published inside the create transaction (ledger seeds categories from M2), `auth.RequireMember` (404 for non-members, SRS-HH-013), `time/tzdata` in the binary. Web: `/` routes to `/onboarding` or the first household, S-04 create form, `/h/{id}/overview` shell with empty state. Tests: domain/app units, PostgreSQL + HTTP integration with contract checks (3/3 operations) and the read-household authorization matrix, E2E-01 household part. Manual: MT-HH-01..09. Not done: AC-003-2 default categories (M2). | |
| | **Progress 2026-11-30 (M1.2):** PR 2 (branch `feat/household-members`, on top of PR 1): `listMembers`, `changeMemberRole`, `removeMember` (remove or leave), `updateHousehold`; BR-013 with `SELECT … FOR UPDATE` on owner rows and the caller's role re-read under the lock (concurrency test: two owners demoting each other leave exactly one); `identity.UserDirectory.GetUsers` for member names; `MemberRemoved` event (after commit). Contract 1.4.2: 401/422 added to the member operations. Web: Pengaturan, S-13 member list with promote/demote/remove, S-15 name/timezone and leave, confirm dialog. Tests: policy and use-case units, integration with contract checks (7/7 household operations), full authorization matrix (owner/member/non-member/anonymous), E2E-01 extended with rename and the last-owner guard. Manual: MT-HH-10..21. Not done: E2E-08 (needs a second member through invitations, PR 3). | |
| | **Progress 2026-11-30 (M1.3):** PR 3 (branch `feat/household-invite-link`): migration 0003 (invitations); `createInvitation` (link kind; email kind answers 422 `not_supported` until PR 4), `listInvitations` (effective status, BR-012 lazy expiry), `revokeInvitation`, `previewInvitation` (public), `acceptInvitation` (row lock, single use, `already_member`); preview and accept rate-limited 10/h per IP; `MemberJoined` event. Web: S-03 `/invite` (token from the fragment, kept in this tab while the visitor registers or logs in), S-13 invite link + pending list, S-04 paste link. ADR-0021 (amends ADR-0020 §6): each E2E test is its own client IP. Tests: domain/app units, integration with contract checks (12/12 household operations) incl. concurrent accept, authorization matrix rows for invitations, E2E-06 and E2E-08 in one test. Manual: MT-HH-22..32. Not done: email invitations, resend, OQ-10 caps (PR 4, E2E-07). | |
| | **Progress 2026-11-30 (M1.4):** PR 4 (branch `feat/household-invite-email`): email invitations; `InvitationCreated` after commit → notification sends one attempt (5 s) and records success through `household.InvitationDelivery` (`last_sent_at`, `email_delivery: sent/failed`); failures keep the invitation and are logged without the link (AC-005-2); `resendInvitation` (new token, 72 h, 3/h per invitation); 20 pending per household under a household row lock; email match on accept (`invitation_email_mismatch`), masked `email_hint` in preview. OQ-10 recorded as SRS-HH-015, 016; error code `invitation_limit`; SMTP adapter honours the context deadline. Web: invite by email, **Kirim ulang**, delivery state in the pending list, email hint on `/invite`. Tests: units (domain, use cases, subscriber, SMTP deadline), integration with contract checks (13/13 household operations), E2E-07. Manual: MT-HH-33..42. **M1 scope complete**; AC-003-2 (default categories) waits for M2. | |
| M2 Ledger | categories (seed on HouseholdCreated), quick + detailed entry, edit, delete, history; E2E-01 categories part, E2E-02, E2E-03 into the smoke run | US-009..US-014 |
| | **Progress 2026-11-30 (M2.1):** M2 split into 4 PRs (1 categories + default seed, 2 record expense S-06, 3 history/detail/edit/delete, 4 item suggestions); every PR ships a Playwright E2E (Product Owner, 2026-11-30). PR 1 (branch `feat/ledger-categories`): ledger module, migration 0002 (categories), nine defaults seeded sync-in-tx on `HouseholdCreated` (AC-003-2), `listCategories`, `createCategory`, `updateCategory`, `archiveCategory` (owner-only). Web: S-14 Kategori, category icons from the prototype set. Tests: domain/app units, integration with contract checks (4/4) and the authorization matrix, E2E-01 now complete (default categories visible), new `ledger.spec.ts` (US-014), E2E-08 covers the member's read-only Kategori. Manual: MT-LG-01..08. Not done: un-archive (not in the contract or SRS). | |
| | **Progress 2026-11-30 (M2.2):** PR 2 (branch `feat/ledger-record`): migration 0003 (transactions, items, deferred totals trigger); `recordTransaction` for any member with BR-002 amounts computed on the server (client totals ignored), date ≤ today in the household timezone, category of this household (422 `not_found`) and active (409 `category_archived`, row locked `FOR SHARE`); `TransactionRecorded` after commit. Web: **+ Catat** in the header opens S-06 over any page (bottom sheet on phones): name, price (`10k`, `1,5jt`), category (last used), date; collapsible quantity/unit/price basis and description/notes; **Tambah item lain**; live BR-002 total; toast after save. Tests: BR-002 table and validation units, use cases, integration with contract checks (5/5 ledger operations), trigger check; Playwright US-009 (quick entry) and E2E-03 (4-item receipt → Rp80.000). Manual: MT-LG-10..19. Not done: toast undo (needs delete, PR 3), suggestions (PR 4), dashboard effects (M4). | |
| | **Progress 2026-11-30 (M2.3):** PR 3 (branch `feat/ledger-history`): `listTransactions` with `from`/`to`/`category_id`/`q` (escaped LIKE on description and item names), pages of 20 (≤ 100), and a new server-computed `summary` (range total, day and month totals of the page; contract 1.6.0, additive); `getTransaction`; `updateTransaction` (creator or owner, `version` check under a row lock, items replaced, archived category kept but not newly chosen); `deleteTransaction` (soft); `TransactionChanged`/`TransactionDeleted` after commit. Web: **Transaksi** in the header (S-08: search, period presets and custom range, category, grouped list with server totals, **Muat lagi**), S-09 detail with **Ubah** (S-06 prefilled) and **Hapus**, "Batalkan" in the save toast. Tests: units, integration (45 transactions, filters, search, ranges, totals; concurrent edits → one 409; matrix rows; contract checks 9/9 ledger operations), Playwright US-013, US-011+US-012 (E2E-04 list part), E2E-08 extended (member cannot change the owner's transaction). Manual: MT-LG-20..29. | |
| | **Progress 2026-11-30 (M2.4):** PR 4 (branch `feat/ledger-suggestions`): `listItemSuggestions` (SRS-TRX-014): items of live transactions in the last 180 days (household timezone), names grouped case-insensitively, prefix → frequency → recency, most frequent category (archived → null) and up to 3 line totals, household-wide line totals for new items; ranking is a pure domain function. Web: name pills (up to 5) and price pills (up to 3) in S-06; picking a name fills it, sets the usual category for the first item and focuses the price. Tests: ranking table tests, use case (window, archived), integration (deleted and > 180-day items excluded; contract checks 10/10 ledger operations), Playwright AC-009-5. Manual: MT-LG-30..35. **M2 scope complete**; dashboard effects (AC-009-2, 009-4) wait for M4 and budget correction (AC-011-4) for M3. | |
| M3 Budget engine | budgeting domain (golden vectors first), PUT budget, reconcile, ledger event handler, revisions | US-015..US-017 |
| | **Progress 2026-11-30 (M3.1):** M3 split into 3 PRs (1 budget engine domain from the golden vectors, 2 budgets API + persistence + S-10 Anggaran + E2E-05, 3 ledger corrections → `transaction_correction` rebalance). PR 1 (branch `feat/budgeting-engine`): budgeting module scaffold; pure engine in `internal/domain`: `Distribute`, `InitialAllocation`, `OpenSegment`, `Reconcile`, `RebalanceFuture`, with TV-001..TV-012 as tests (numbers re-computed by hand first, financial-logic skill) and 5.000 random property checks of Σ and non-negativity. OQ-12 raised (TV-011 wording vs §4). Not yet registered in bootstrap: no tables or routes until PR 2. | |
| | **Progress 2026-11-30 (M3.2):** OQ-12 resolved (a): revisions only for changed targets; TV-011 reworded (budget engine 1.0.1). PR 2 (branch `feat/budgeting-api`, stacked on PR 1): ledger `SpendingReader` (`Actual`, `ActualByDay`); budgeting migration 0002; `putBudget` (owner, ≤ 12 months ahead; new → initial allocation + reconcile; changed → revision + future rebalance; same → reconcile only; concurrent creates retried as a change), `getBudget` and `listBudgets` (reconcile under the row lock first), `listBudgetRevisions`; allocation revisions per changed target, rollovers without an author. Contract 1.7.0 (401/422 and descriptions). Web: **Anggaran** in the header (S-10: month switcher, budget card with progress, weekly targets with "Tidak dilacak"/"Di atas target", history; owner form with last month's amount suggested). Tests: integration replays TV-001 → TV-002 → TV-004 and TV-006/TV-012 through HTTP + PostgreSQL with a movable clock; 4 concurrent creates → one budget; matrix; contract checks 4/4; Playwright E2E-05; E2E-08 checks a member cannot set budgets. Manual: MT-BG-01..10. | |
| | **Progress 2026-12-01 (M3.3):** PR 3 (branch `feat/m3-budget-rebalance-on-correction`): budgeting subscribes after commit to `ledger.TransactionRecorded/Changed/Deleted` (both dates of an edit). A date in the current period before the current week's segment → lock, reconcile, `RebalanceFuture(transaction_correction)` with the ledger actor as `triggered_by`; anything else changes no target (budget engine §4.5, SRS-BUD-007, SRS-BUD-011). Household timezone from the existing `household.Resolver` with the event's actor (no new contract, no ADR). Tests: decision table and event mapping unit tests; integration replays TV-009 through HTTP + PostgreSQL with the movable clock, then edits across weeks, delete, a current-week expense, past and future months, a replayed event (idempotent) and a household without budgets; Playwright AC-011-4 (skips in the first or last week of a month: needs an earlier and a later week). Manual: MT-BG-11..14. **M3 scope complete.** | |
| | **Progress 2026-12-01 (E2E date):** branch `feat/test-clock`: `TEST_CLOCK` (APP_ENV=test only, startup fails elsewhere) starts the app clock at a fixed instant that then runs in real time (`clock.StartingAt`); refresh cookie `Max-Age` follows the app clock. Playwright runs the whole suite on `E2E_TEST_CLOCK` (default Wed 2026-11-18 10:00 WIB) on the API and in every browser context; the AC-011-4 skips are gone. ADR-0022 (Accepted 2026-12-01). | |
| M4 Reporting | dashboard, weekly + monthly reports, charts | US-018..US-021 |
| M5 Hardening | authorization suite complete, concurrency tests, performance check (NFR-01), a11y pass, E2E full | Release criteria |

Order rationale: each milestone builds on contracts of the previous one; budget engine
domain can start in parallel with M2 because it is pure (inputs are actual amounts).

## Phase 4 — Validation and release

SRS §8 release criteria; deployment per ADR-0013 (cost must stay Rp0); 4-week
real-usage pilot by the household (vision §7 success measures).
