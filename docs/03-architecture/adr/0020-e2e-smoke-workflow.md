---
id: ADR-0020
title: Amend ADR-0018 and ADR-0017 — E2E smoke workflow with Playwright and Mailpit
status: Accepted
date: 2026-11-30
deciders: [Product Owner, Tech Lead]
---

# ADR-0020: Amend ADR-0018 and ADR-0017 — E2E smoke workflow with Playwright and Mailpit

## Context
The testing strategy §8 has the gate "E2E smoke (E2E-01, 02, 03, 06): pass", run on every
pull request (§2). ADR-0018 deferred it to step 2.6, which built the first journeys
(identity). Two Accepted rules do not fit an E2E job as written:

- ADR-0018: "CI is three GitHub Actions workflows, one per deployable area, plus one
  scheduled job." An E2E run needs the API, the web app and PostgreSQL together, so it
  belongs to neither `api.yml` nor `web.yml`.
- ADR-0017: Mailpit "is only needed for E2E email tests (E2E-07, E2E-09) and is set up in
  milestone M1." Step 2.6 already sends the password-reset email, and the reset journey
  (E2E-09) can only be tested end to end by reading that email.

The four smoke IDs depend mostly on features that do not exist yet: E2E-01 needs
households (M1) and categories (M2), E2E-02 and E2E-03 need the ledger (M2), E2E-06 needs
invitations (M1). Only the registration part of E2E-01 exists today.

Constraints: Rp0 and GitHub Actions free minutes (ADR-0013); no Docker locally
(ADR-0017); identity rate limits are kept in process memory (register 5 per hour per IP,
SRS-AUTH-007), and every E2E request reaches the API from the same address.

## Decision
1. **Fourth workflow.** `.github/workflows/e2e.yml` is added to the ADR-0018 table:
   triggers on `apps/web/**`, `services/api/**`, `contracts/**` (native `paths`, ADR-0018
   rule 1); gate: `pnpm e2e` passes. Everything else in ADR-0018 is unchanged.
2. **Playwright starts the system under test.** `apps/web/playwright.config.ts` starts the
   API with `go run ./cmd/api` (`APP_ENV=test`, migrations on start) and the production
   web build with `next start`, on their own ports (API 8082, web 3002 by default), so
   local servers on 3000/8080 are never touched. Each run gets a fresh API process, so
   in-memory rate limits start at zero. CI builds the web app in its own step
   (`API_ORIGIN` must be known at build time for the `/api/v1` rewrite); locally
   `pnpm e2e` builds first.
3. **Chromium only**, both viewports of testing strategy §6 (390×844 and 1440×900) as two
   Playwright projects. Retries: 1 in CI, 0 locally.
4. **Mailpit in CI is a service container** (`axllent/mailpit`, pinned version), like
   PostgreSQL (ADR-0017). Tests read mail through Mailpit's HTTP API. Locally Mailpit is
   the native binary (`brew install mailpit`). Mailpit setup moves from M1 to step 2.6.
5. **Smoke content grows with the features.** A smoke ID runs once the milestone that
   builds its journey lands, as ADR-0018 already does for gates without a subject.
   Until then the per-PR smoke run contains what exists:

   | ID | Runs now | Covered now | Completed by |
   | -- | -------- | ----------- | ------------ |
   | E2E-01 | yes | register → onboarding → create household → default categories visible; reload keeps the session; log out; wrong then right password → back to the household | — |
   | E2E-02 | no | — | M2 (quick entry), M4 (overview week card) |
   | E2E-03 | yes | 4 items via "Tambah item lain" incl. 0.5 kg line total → Rp80.000 live and saved; the page behind stays | — |
   | E2E-06 | yes | owner creates a link → second user opens it logged out, registers, joins as member; link is single use | — |
   | E2E-07 | yes | owner invites by email → invitation email read from Mailpit → invitee registers with that address and joins | — |
   | E2E-08 | yes | member sees no owner actions on Anggota and Rumah tangga; `PATCH /households/{id}` as member → 403 | — |
   | E2E-09 | yes | full journey, including "old session signed out" | — |

   E2E-09 is not in the §8 smoke list; it runs per PR because it is the only end-to-end
   check of the email path and costs a few seconds. It stays there until the Product
   Owner decides otherwise (or the nightly full run of §2 exists, M5).
6. **Test budget.** The suite stays under the identity rate limits per run: at most
   4 registrations per run (2 per project). A new test that registers users MUST keep
   the total below 5, or create its data another way.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Separate `e2e.yml` (chosen)** | Path filter covers both apps; own timeout and artifact | Fourth workflow; installs Go and Node again |
| E2E job inside `web.yml` | Reuses the Node setup | `web.yml` would also need the Go toolchain and API paths, mixing areas |
| **Playwright `webServer` starts API and web (chosen)** | One config for local and CI; `pnpm e2e` is the whole run | Local run rebuilds the web app (about one minute) |
| Workflow steps start servers in the background | Visible as separate steps | Local runs need a different, manual procedure; background-process cleanup in YAML |
| **Mailpit service container (chosen)** | Two lines like PostgreSQL; no download or checksum step | A container image in CI while local is native |
| Download the Mailpit release binary in CI | Same binary as local | `curl` + checksum + background start + readiness wait in YAML |
| Skip email in E2E, read the reset token from the database | No Mailpit | Does not test the real email (AC-022-1); couples the test to identity tables |
| Test-only switch that disables rate limits | Unlimited test users | Production code path changes for tests; a misconfigured switch weakens SRS-AUTH-007 |

## Consequences
+ Every §8 gate with a subject today is enforced, and the reset email is tested end to end.
+ `pnpm e2e` is one command locally, given PostgreSQL and Mailpit.
− Smoke IDs E2E-02, 03, 06 and the household part of E2E-01 are not checked until M1/M2;
  each milestone MUST add its part (delivery plan).
− About 4 extra CI minutes per pull request that touches the API or the web app.
− Docs updated: ADR index, tech radar (Playwright, Mailpit), testing strategy §6/§8/§9,
  delivery plan (2.6 progress), `apps/web/README.md`, `AGENTS.md` §9.

## Revisit when
- Branch protection with required checks is turned on (ADR-0018).
- A milestone needs more test users per run than the rate-limit budget allows.
- GitHub Actions free minutes run low (more than 70% used in a month).
- The nightly full E2E run is added (M5): decide whether E2E-09 stays in the PR smoke run.
