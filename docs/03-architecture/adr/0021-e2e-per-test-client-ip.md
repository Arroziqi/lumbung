---
id: ADR-0021
title: Amend ADR-0020 — per-test client IP in the E2E run
status: Accepted
date: 2026-11-30
deciders: [Product Owner, Tech Lead]
---

# ADR-0021: Amend ADR-0020 — per-test client IP in the E2E run

## Context
ADR-0020 §6 caps the E2E smoke run at 4 registrations per run, because the identity
rate limit "register 5 per hour per IP" (SRS-AUTH-007, cross-cutting concerns §8) is
kept in the memory of the one API process that both viewport projects share, and every
test reaches it from 127.0.0.1. E2E-01 and E2E-09 already use the 4. M1 adds E2E-06
(owner + invitee register) and E2E-08, and E2E-07 follows with email invitations, so
the run needs at least 8 registrations. ADR-0020 lists this as a revisit trigger.

Measured on 2026-11-30: the web app's `/api/v1` rewrite (Next.js) passes the browser's
`X-Forwarded-For` header to the API unchanged. With `TRUSTED_PROXY_HOPS=1` seven
registrations with seven different `X-Forwarded-For` values all succeeded; with `0`
(today's E2E setting) or `2` the sixth was refused with 429.

## Decision
ADR-0020 is amended in §6 only; all its other rules stay.

1. In the E2E environment only (`apps/web/playwright.config.ts`), the API runs with
   `TRUSTED_PROXY_HOPS=1`. No production or local development setting changes.
2. Every E2E test sends its own `X-Forwarded-For` client address, derived from the
   test ID and retry (`apps/web/e2e/support/test.ts`, TEST-NET-2 range of RFC 5737).
   Second browser contexts in a test (another device or person) use the same address
   (`newDevice`).
3. The test budget of §6 becomes **per test**: a test registers at most 4 users (the
   per-IP limit stays 5 per hour and stays on). The total per run is no longer capped.
4. Specs import `test` and `expect` from `e2e/support/test.ts`, not from
   `@playwright/test`, so no test runs without its own address.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Per-test client IP via `X-Forwarded-For` (chosen)** | Rate limits stay on and unchanged; production code unchanged; scales with new journeys | The E2E API trusts a header a client could set (test environment only); relies on the rewrite passing the header through |
| Run E2E-06 and E2E-09 on one viewport only | No setting changes | Exactly at the limit (5); E2E-07 does not fit; less viewport coverage |
| Leave E2E-06 out until the nightly run (M5) | Nothing to change | The §8 smoke gate stays unchecked for invitations |
| Test-only switch that disables rate limits (rejected in ADR-0020) | Unlimited users | Changes a production code path; a misconfigured switch weakens SRS-AUTH-007 |

## Consequences
+ E2E-06, E2E-07, E2E-08 and later journeys fit in the per-PR smoke run.
+ Each test is isolated from the others' rate-limit counters, so parallel tests cannot
  starve each other.
− If a future web proxy stops passing `X-Forwarded-For`, all tests share one bucket
  again and the run fails with 429; the failure is visible, not silent.
− The E2E API's client-IP setting differs from local development (`0`); production's
  value is set per deployment runbook §4 (OQ-09).
− Docs updated: ADR index, testing strategy §9, delivery plan, `apps/web/README.md` if it
  mentions the budget.

## Revisit when
- The web proxy or hosting changes (OQ-09) and the header chain differs.
- Rate limits move out of process memory (a shared store), which changes how a run
  counts.
