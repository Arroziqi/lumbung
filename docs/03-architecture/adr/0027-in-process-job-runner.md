---
id: ADR-0027
title: In-process background job runner with PostgreSQL leases
status: Proposed
date: 2026-12-02
deciders: [Product Owner, Tech Lead]
---

# ADR-0027: In-process background job runner with PostgreSQL leases

## Context
MVP 2 needs the first work that is not triggered by a request:

| Job | Requirement | Cadence |
| --- | ----------- | ------- |
| Weekly recap | SRS-RCP-001..003, D2-11 | due Monday 07:00 household time; catch up once at the next start in the same week |
| Chat reply retry | ADR-0025 rule 5 | every few seconds while rows are pending |
| Message text cleanup | SRS-CHT-010 (30 days) | daily |
| Expired drafts, link codes, import uploads | SRS-DRF-006, SRS-CHN-002, SRS-IMP-011 | hourly |

OQ-03 deferred a worker until MVP 2 needs it; system overview stage S1 sketches a
separate `cmd/worker` process. Constraints today:

- ADR-0013 allows one free always-on service, and deployment is on hold (OQ-09): the API
  runs only when the Product Owner's machine runs it.
- More than one API instance may run later (NFR-08), so a job must not run twice.
- The recap must be catch-up, not "fire at an exact minute" (D2-11), so a missed tick
  is expected and harmless.

## Decision
1. **Runner:** a small package `platform/jobs` started by the API process (`cmd/api`),
   no separate process and no new library. Each job is registered in
   `internal/bootstrap` with a name, an interval and a function. Modules own their job
   functions; the runner owns scheduling only.
2. **Ticks:** each job runs once shortly after start (catch-up) and then every interval.
   Intervals: reply retry 5 s, cleanup 1 h, recap check 5 min.
3. **Single runner per job:** before running, a job takes a PostgreSQL
   transaction-scoped advisory lock keyed by its name (`pg_try_advisory_xact_lock`). If
   another instance holds it, the tick is skipped.
4. **Idempotent by design:** jobs decide what to do from stored state, never from "the
   tick happened". Example: the recap job selects members whose `last_recap_week` is
   before the week that ended, where now ≥ Monday 07:00 of the current week in the
   household timezone, and where the ended week is the previous one (older weeks are
   skipped, D2-11). It sends through capture's outbox and updates `last_recap_week` in
   the same transaction.
5. **Time:** jobs use the platform clock (`platform/clock`, including `TEST_CLOCK`,
   ADR-0022) so tests and E2E control "now".
6. **Shutdown:** the runner stops on the API's shutdown context; a running job finishes
   its current transaction.
7. **Observability:** each run logs job name, duration and outcome at debug level, and
   failures at error level (NFR-07).

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **In-process runner + advisory locks (chosen)** | No new process, library or service; works on one free host and on a laptop; safe with several instances | Jobs share the API's resources; a heavy job could slow requests (none is heavy) |
| Separate `cmd/worker` process (system overview S1) | Isolates load; matches the long-term picture | Two processes locally; a second always-on service is not free (ADR-0013) |
| Cron library (e.g. a cron-expression scheduler) | Familiar cron syntax | New dependency for four fixed intervals; cron alone does not give catch-up or single-runner semantics |
| External scheduler (hosted cron calling an endpoint) | No in-process timers | Needs a public address and a third-party account; unavailable while deployment is on hold |
| PostgreSQL job queue table with workers | Durable queue, retries per job | More machinery than four periodic jobs need (A6) |

## Consequences
**Positive**
- OQ-03's trigger is met with the smallest step; the job functions can move to a
  `cmd/worker` later unchanged.
- Missed ticks (machine off) are recovered by catch-up rules, not lost.

**Negative**
- Jobs only run while the API runs; with a local API, "Monday 07:00" means "the first
  time the API runs that week after 07:00" (accepted in D2-11).

**Documents to update**
- System overview §7 (stage S1: in-process runner first, separate worker when load or
  hosting needs it); backend architecture (`platform/jobs`); engineering standards
  (registering a job); testing strategy (jobs tested with the test clock).

## Revisit when
- A job's run time affects request latency (NFR-01), or
- hosting allows a second always-on process at Rp0, or
- a job needs per-item retries and durable queuing (then a queue table).
