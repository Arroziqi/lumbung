---
id: ADR-0026
title: Telegram channel adapter over the Bot API with long polling, standard library only
status: Accepted
date: 2026-12-02
deciders: [Product Owner, Tech Lead]
---

# ADR-0026: Telegram channel adapter over the Bot API with long polling, standard library only

## Context
- D2-01: Telegram is the first chat channel; WhatsApp follows after deployment.
- D2-07 / OQ-09: production deployment is on hold; the API runs on the Product Owner's
  machine, which has no public HTTPS address. A webhook cannot reach it.
- SRS-CHT-001 asks for long polling now and allows a webhook later; SRS-CHT-009 for
  processing each update at most once; SRS-CHT-012 for a reply within 2 s; NFR-14 for
  the token to stay secret; NFR-16 for Rp0 cost.
- The Telegram Bot API is HTTPS + JSON and free. The methods needed are few:
  `getUpdates`, `sendMessage`, `editMessageText`, `answerCallbackQuery`,
  `setMyCommands`, `getMe`.
- ADR-0025 keeps conversation logic in `capture`, channel-neutral, so WhatsApp later adds
  an adapter, not rules.

## Decision
1. **Adapter location:** `capture/internal/adapters/telegram`. It translates Telegram
   updates into the channel-neutral input of capture's chat use case and capture's
   replies into Bot API calls. Capture defines the port (`ChatChannel`: send, edit,
   answer callback); the adapter implements it.
2. **Client:** a small hand-written client on `net/http` and `encoding/json`, covering
   only the methods above. **No third-party Telegram library.**
   - Base URL configurable (`TELEGRAM_API_BASE`, default `https://api.telegram.org`) so
     tests point it at a fake Bot API server (`httptest`).
   - The token (`TELEGRAM_BOT_TOKEN`) is read from configuration only, kept out of logs
     (URLs containing it are never logged) and out of errors returned upward.
3. **Receiving: long polling.**
   - One poller goroutine per API process calls `getUpdates` with `timeout=50` and
     `allowed_updates=["message","callback_query"]`.
   - Only one process may poll: the poller takes a PostgreSQL session advisory lock
     (`capture.telegram_poller`) and polls only while it holds it. A second instance
     stays idle (SRS-CHT-001).
   - Each update is handed to capture's processing transaction (ADR-0025 rule 5). The
     next `offset` (= last processed `update_id` + 1) is sent only after that transaction
     commits. The unique `update_id` in the update log makes a repeat a no-op
     (SRS-CHT-009).
   - On network or 5xx errors: exponential backoff 1 s → 30 s; on 401 (bad token): log
     once, stop polling, keep the API running.
4. **Sending:** replies come from capture's outbox; the sender respects Telegram's
   `retry_after` on 429 and retries other failures per ADR-0027.
5. **Later webhook:** when the API has a public HTTPS address, a webhook endpoint
   (`POST /telegram/webhook/<secret path>`, checked with Telegram's
   `X-Telegram-Bot-Api-Secret-Token`) MAY replace the poller by configuration. It feeds the
   same processing function; nothing else changes. That switch is a configuration
   change plus a short ADR amendment, not a new design.
6. **Disabled mode:** without a token the adapter does not start; capture reports chat as
   unavailable so the web hides linking (SRS-CHN-011).

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **`net/http` client + long polling (chosen)** | No new dependency; works without a public address; small surface we fully test | We maintain ~6 methods and their JSON types |
| Third-party Go Telegram library | Typed coverage of the whole API | New dependency and tech-radar entry for a few calls; often brings its own polling loop that does not fit our commit-then-offset rule |
| Webhook now | Lower latency, no idle connection | Needs a public HTTPS address: impossible while deployment is on hold; a tunnel service would add a tool and an account |
| Separate gateway process | Closer to the future "channel gateway" service | Two processes locally and on a one-service free host (ADR-0013); premature (A6) |

## Consequences
**Positive**
- Chat works on the Product Owner's machine with no network setup.
- Effects are stored before an update is acknowledged; repeats are harmless.
- Tests never call Telegram (SRS MVP 2 §7).

**Negative**
- The bot only answers while the API runs; Telegram keeps undelivered updates for
  24 hours, older ones are lost (PRD MVP 2 §3.4).
- One long-lived outbound connection per running API.

**Documents to update**
- Tech radar (Telegram Bot API: Adopt, as an external service; no library row);
  cross-cutting concerns (secrets list, outbound calls); engineering standards (config
  variables); deployment runbook (bot token, later webhook) when deployment resumes.

## Revisit when
- Deployment gives the API a public HTTPS address (switch to webhook, rule 5).
- WhatsApp is added (second adapter on the same port).
- The client needs more than about ten Bot API methods (reconsider a library).
