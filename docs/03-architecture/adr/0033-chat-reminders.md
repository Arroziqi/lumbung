---
id: ADR-0033
title: Reminders by chat through capture's outbox and job runner
status: Proposed
date: 2026-12-06
deciders: [Product Owner, Tech Lead]
---

# ADR-0033: Reminders by chat through capture's outbox and job runner

## Context
MVP 3 sends reminders by Telegram only (D3-05): today's menu at a member's time, shopping
on a list's date, week target and period budget crossed (SRS-NTF-001..004, BR-038). The
API may be off at the due time (D3-06). MVP 2 already has the chat outbox (ADR-0025 rule
5) and the job runner (ADR-0027).

## Decision
1. **Capture owns reminders**: per member switches and times, and a `reminder_log` with a
   unique event key (BR-038) so a reminder is sent at most once.
2. **Timed reminders** (menu, shopping): a job every 5 minutes, like the weekly recap,
   finds members whose time has passed today and whose event key is not logged, reads the
   content from `planning`'s contract, and queues the message in the outbox in the same
   transaction as the log row. Past the day, nothing is sent (SRS-NTF-003).
3. **Crossing alerts** (target, budget): capture subscribes to ledger's
   `TransactionRecorded` and `TransactionChanged` events (after commit, ADR-0006), reads
   the week and period figures from reporting's contract, and queues one alert per event
   key. A missed event (the process stopped between commit and dispatch) is caught by
   the timed job comparing figures once an hour.
4. Messages come from capture's message catalogue (SRS-CHT-013).

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Capture + outbox + job runner (chosen)** | Reuses MVP 2 parts; one sender | Capture depends on planning and reporting contracts |
| A separate `notification` channel module | Clean split from chat input | Duplicates the Telegram sender and outbox |
| Email notifications | No Telegram needed | D3-05 says chat only |

## Consequences
- Testable with the fake Bot API and the test clock (ADR-0029, ADR-0022).

## Revisit when
- A mobile app or push notifications are added.
