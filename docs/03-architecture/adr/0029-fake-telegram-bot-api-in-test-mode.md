---
id: ADR-0029
title: Amend ADR-0020 — fake Telegram Bot API inside the API in test mode
status: Accepted
date: 2026-12-03
deciders: [Product Owner, Tech Lead]
---

# ADR-0029: Amend ADR-0020 — fake Telegram Bot API inside the API in test mode

## Context
MVP 2 E2E journeys E2E-13 (link Telegram) and E2E-14 (record by chat) need a bot that
receives messages and replies, and SRS MVP 2 §7 says no test calls Telegram. ADR-0026
lets tests point `TELEGRAM_API_BASE` at a fake server. Unit and integration tests start
one with `httptest`. The E2E run (ADR-0020) starts the API as a separate process from
Playwright, so Playwright needs a way to send a message to the bot and read its replies.
The delivery plan left the choice to M9.2: a test-only process, or a fake inside the API.

## Decision
ADR-0020 is amended for the E2E run; its other rules stay.

1. **The fake lives in the API**, package `capture/internal/adapters/telegram/fakebot`,
   served at `/api/v1/_test/telegram` only when `TELEGRAM_FAKE=true`. Config refuses
   `TELEGRAM_FAKE` with any `APP_ENV` other than `test` (fail fast, as `TEST_CLOCK`,
   ADR-0022).
2. With the fake on, the bot uses token `fake` and `TELEGRAM_API_BASE` = the API's own
   origin + that path. The real poller, outbox and job runner run unchanged; only the
   other end of the HTTP calls is fake.
3. **Bot API part** (as Telegram): `POST /bot<token>/<method>` for `getMe`,
   `getUpdates` (confirms below `offset`, long poll capped at 1 s), `sendMessage`,
   `editMessageText`, `answerCallbackQuery`, `setMyCommands`.
4. **Control part** (tests only): `POST /updates` queues a message or a button press
   (`from_id`, `chat_id`, `chat_type`, `text`, `photo`, `callback_data`, `message_id`)
   and returns its `update_id`; `GET /sent?chat_id=` lists what the bot sent; `POST
   /fail` makes the next calls of a method fail with a status (and `retry_after`);
   `POST /reset` clears it all; `POST /recap?chat_id=` runs the weekly recap job once for
   that Telegram user at the API's clock and delivers it (M10.2a, so parallel E2E tests
   never receive each other's recaps). `POST /updates` also takes `reply_to`, `document`
   and `date` (M9.4). These routes are not in the OpenAPI contract (they are
   not part of the product API) and need no authentication.
5. Playwright starts the API with `TELEGRAM_FAKE=true`; specs drive the bot through the
   web origin's `/api/v1` rewrite or the API port.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Fake inside the API behind `APP_ENV=test` (chosen)** | No extra process in CI or locally; the same fake serves Go tests (`httptest`) and E2E; the real adapter code runs | Test-only code in the production binary (guarded by config, as `TEST_CLOCK`) |
| A separate fake process started by Playwright | Nothing test-only in the API binary | A third `webServer` entry, its own port and readiness check; the Go tests would need a second fake or a shared module |
| Skip the poller in E2E and call capture directly | Simplest | Does not test the adapter, the outbox or the offset handling |

## Consequences
+ E2E-13/14 run on every PR with no network access to Telegram and no token.
+ One fake for unit, integration and E2E tests.
− The API binary contains test-only routes; config tests prove `TELEGRAM_FAKE` is
  refused outside `APP_ENV=test`, and the routes do not exist without it.
− Docs updated: ADR index, testing strategy §6/§9, cross-cutting concerns §7,
  `services/api/.env.example` and README, delivery plan (M9.2 progress).
