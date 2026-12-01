---
id: ADR-0022
title: Amend ADR-0020 — fixed E2E date through a test-only clock (TEST_CLOCK)
status: Accepted
date: 2026-12-01
deciders: [Product Owner, Tech Lead]
---

# ADR-0022: Amend ADR-0020 — fixed E2E date through a test-only clock (TEST_CLOCK)

## Context
The testing strategy (§6) asks for "an API started with a fixed-clock flag in test mode
only (`APP_ENV=test`)", but the flag did not exist: the E2E run used the real date. Since
M3, journeys depend on where today falls in the month. The AC-011-4 test (a backdated
correction rebalances only the later weeks, BR-007, SRS-BUD-005) needs a closed week
before today and a planned week after it, so it skipped itself in the first and the last
week of every month; E2E-05 changes shape near month ends too. Unit and integration
tests already use `clock.Fixed` and are not affected.

The web app computes its own "today" in the browser (the entry form's default date and
`max`, the S-10 default month), so the browser and the API must agree on the date.

## Decision
ADR-0020 is amended for the E2E run; its other rules stay.

1. The API reads `TEST_CLOCK`: an RFC 3339 instant, or a date `YYYY-MM-DD` (midnight UTC).
   It is honoured **only** with `APP_ENV=test`; with any other `APP_ENV` a non-empty
   value fails startup (config validation, fail fast). Unset means the system clock.
2. When set, the composition root (`bootstrap`) gives every module and platform service
   one clock that equals `TEST_CLOCK` when the process starts and then advances in real
   time (`clock.StartingAt`). Not a frozen clock: token expiry, password-reset expiry and
   rate-limit windows keep working. A warning is logged at startup.
3. Values derived from the clock that the browser enforces (the refresh cookie's
   `Max-Age`) are computed on the app clock, never with `time.Until`.
4. Playwright sets `TEST_CLOCK` from `E2E_TEST_CLOCK` (default `2026-11-18T10:00:00+07:00`,
   a Wednesday in the third week of the month), defined once in
   `apps/web/e2e/support/clock.ts`. Every browser context installs the same instant with
   Playwright's clock (time then flows naturally), and spec helpers (`jakartaDate`)
   count from it. The whole run uses this one date; specs do not skip on the date.
5. Constraint: browser clocks start when their context opens, the server clock when the
   API starts, so they drift apart by the run's duration. The E2E instant MUST stay
   hours away from midnight in Asia/Jakarta.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Shifted clock from `TEST_CLOCK`, test env only (chosen)** | One deterministic date for API and browser; tokens and rate limits behave as in production; no new tool | A test-only setting lives in the production binary (guarded by config validation) |
| Frozen clock (`clock.Fixed`) from the flag | Fully deterministic | Access tokens, reset links and rate-limit windows never expire or reset, so behaviour differs from production |
| Keep the real clock and skip date-dependent tests | No code change | AC-011-4 silently does not run in about two weeks of every month; failures near month ends are hard to reproduce |
| Fake the date only in the browser | No API change | The API decides the weeks and their status (BR-005), so browser and server disagree |

## Consequences
+ AC-011-4 and the other date-dependent journeys run on every PR with the same weeks;
  failures reproduce with the same `E2E_TEST_CLOCK`.
+ The cookie `Max-Age` now follows the app clock (correct under any clock).
− Production code has one more configuration branch; config tests prove it is refused
  outside `APP_ENV=test`.
− Database defaults (`created_at DEFAULT now()`) still use the database's real time in
  the E2E run; no business rule reads them.
− Docs updated: testing strategy §6, cross-cutting concerns §7, ADR index,
  `services/api/README.md`, `services/api/.env.example`, `apps/web/README.md`.

## Revisit when
- A journey needs to move time across a week or month boundary inside one test (then a
  test-only endpoint or Playwright `clock.runFor` with a matching server control).
- E2E runs grow long enough that the drift in rule 5 approaches a day.
