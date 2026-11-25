---
id: ADR-0013
title: Zero-cost deployment for the personal phase
status: Accepted
date: 2026-11-25
deciders: [Product Owner, Tech Lead]
---

# ADR-0013: Zero-cost deployment for the personal phase

## Context
OQ-04 was resolved by the Product Owner on 2026-11-25. The app is for personal and
household use first, not a paid product, so:
1. Running cost MUST be zero. Free tiers are fine.
2. **No credit card on any provider** (Product Owner decision, same day). This rules out
   Google Cloud Run, Fly.io, and Koyeb. Koyeb's pricing FAQ now requires a card for
   fraud prevention, with a $29 pre-authorization hold.

The setup MUST also keep the evolution path in system overview §7 open, and it MUST
meet NFR-05: a single-item expense recorded in ≤ 10 s.

Facts checked on 2026-11-25. Free tiers change, so re-check them before setup.
- **Vercel Hobby:** free, for personal non-commercial use only. Rewrites to an external
  origin are proxied with a 30 s timeout.
- **Render Free web service:**
  - no card required;
  - 750 instance hours per workspace per month;
  - spins down after 15 minutes without inbound traffic, and takes about 1 minute to
    wake;
  - ephemeral filesystem.
- **Neon Free:** $0 with no overage billing. Each project gets 1 GB storage and
  100 CU-hours per month. Compute suspends after 5 minutes idle.
- **Render Free PostgreSQL:** expires 30 days after creation, so it is not usable here.

## Decision

| Concern | Choice | Settings / guardrails |
| ------- | ------ | --------------------- |
| Web | Vercel Hobby at `<project>.vercel.app`, deployed by Git integration on `main` | `next.config` rewrites `/api/v1/:path*` to `${API_ORIGIN}/api/v1/:path*` |
| API | Render Free web service, built from `services/api/Dockerfile` (Git-driven deploy, auto-deploy on `main`) | Region: Singapore if offered for Free, otherwise the closest one. Exactly **one** free web service in the workspace, because the always-on budget is about 720–744 h of the 750 h allowance. Health check path `/healthz`. |
| Keep-alive | Free uptime monitor (e.g. UptimeRobot free plan, no card) | `GET https://<service>.onrender.com/healthz` every 10 minutes. It keeps the API awake so users never wait ~1 min for a wake-up. `/healthz` MUST NOT touch the database, so Neon can still suspend. It also serves as free uptime alerting by email. |
| Database | Neon Free, in the region closest to the API | Use the pooled connection string and `pgxpool` with max 5 connections. A GitHub Actions job runs `pg_dump` daily as a logical backup to a private artifact, kept for 7 days. |
| Email | Gmail SMTP with an app password (`smtp.gmail.com:587`, STARTTLS) | `MAIL_FROM` is that Gmail address. No domain is needed. Fine for a household-sized audience. |
| Errors | Sentry free plan | Trace sampling at 0; errors only. |
| CI | GitHub Actions within free minutes | Tests and lint only. Deploys are handled by Vercel and Render Git integrations, so no cloud credentials are stored in CI. |
| Secrets | Render environment variables (secret files where needed) and Vercel environment variables | Never in the repo. |
| Cost guard | No payment method is registered anywhere | No provider can charge. Hitting a limit pauses the service instead of billing. |
| Domain | None. Error type URIs keep the placeholder host `errors.pfa.app` as an identifier only (OQ-05). | — |

Request path:

```
browser → https://<project>.vercel.app/api/v1/... → Vercel rewrite → https://<service>.onrender.com/api/v1/...
```

The browser sees a single origin. This means:
- the refresh cookie is first-party (ADR-0009);
- no CORS is needed;
- the API reads the client IP from `X-Forwarded-For` with a configured hop count
  (cross-cutting concerns §8).

The setup stays portable:
- The API is a plain container that reads all config from environment variables.
- The database is plain PostgreSQL with no Neon-specific features.
- Email goes through the generic SMTP adapter.
- Moving the API to Cloud Run, Koyeb, a VPS, or a paid Render instance is a
  configuration change, not a code change.

Architectural fit: the API is a long-running process, so in-process after-commit events
(ADR-0006) and lazy reconciliation (ADR-0007) work unchanged. A single instance also
makes in-process rate-limit counters valid.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Vercel + Render Free + keep-alive + Neon (chosen)** | Rp0, no card, normal container, architecture unchanged | 0.1 CPU / 512 MB is small. Relies on a keep-alive ping. Restarts can happen. Only one free service fits the hours. |
| Go API on Vercel functions (Go runtime, Beta) | Rp0, no card, same platform as the web | Serverless: no work after the response, so after-commit events must run inline. Needs a separate entrypoint. The runtime is Beta. |
| Google Cloud Run free tier | Fast cold starts, generous free tier | Requires a card (rejected by the Product Owner) |
| Koyeb Free | Wakes in seconds | Requires a card. Free regions are only Frankfurt and Washington. |
| Render Free without keep-alive | Simplest | ~1 min wake-up after 15 min idle breaks NFR-05 |

## Consequences
+ Running cost is Rp0, no card is needed anywhere, and production is real HTTPS.
+ No architecture change: still one Go container plus PostgreSQL.
− Small instance: 0.1 CPU is enough for a household, but heavy reports can feel slower.
  Keep queries indexed (database schema §7).
− Render may restart or redeploy the instance. In-memory state is lost, and ADR-0006
  already accepts this for at-most-once events.
− If the keep-alive stops, the first request after idle takes ~1 min. The web UI MUST
  show a "Menyiapkan server…" state, and requests MUST be retried for up to 60 s
  before failing.
− Only one free Render web service is possible. A second service (e.g. a worker, or
  the chat gateway in MVP 2) needs another host or a paid plan, and therefore a new ADR.
− Vercel Hobby is for non-commercial use only. Gmail has daily sending limits.

## Revisit when
- The app becomes commercial or gets users outside the household → paid plans, a
  custom domain, and a transactional email provider.
- MVP 2 needs a second always-on process (chat webhook, worker).
- Instance hours exceed 700 in a month, or Neon storage or compute passes 70%.
- Any provider changes its free-tier terms → re-run the comparison above.
