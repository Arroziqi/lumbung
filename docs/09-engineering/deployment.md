---
id: DEPLOYMENT
title: Deployment Runbook — personal phase
status: Living
version: 1.3.0
owner: Tech Lead
last_updated: 2026-11-29
related: [ADR-0013, ADR-0018, ADR-0019, DELIVERY-PLAN]
---

# Deployment Runbook — personal phase

> **Status 2026-11-29:** API hosting is on hold (OQ-09): Render asks for a card even
> for a Free web service. GitHub, Vercel (`lumbung-web`) and Neon (`lumbung`) exist; §4,
> §6, §7 and §9 wait for the OQ-09 decision. Until then the API runs locally.

Production names: repository `wawanyente-ai/lumbung` (private), Neon project `lumbung`,
Render service `lumbung-api`, Vercel project `lumbung-web` at
`https://lumbung-web.vercel.app`.

How to set up and run production at Rp0 with no card on any provider. Decisions:
ADR-0013 (hosts) and ADR-0018 (CI, image, backup). Free tiers change: re-check the facts
listed in ADR-0013 before step 1.

```mermaid
flowchart LR
  B[Browser] -->|https| V["Vercel Hobby<br/>apps/web"]
  V -->|rewrite /api/v1/*| R["Render Free<br/>services/api (Docker)"]
  R -->|pgxpool, max 5| N[(Neon Free<br/>PostgreSQL)]
  U[UptimeRobot] -->|GET /healthz every 10 min| R
  G[GitHub Actions] -->|daily pg_dump| N
```

## 1. Rules

- MUST NOT register a payment method on any provider. A limit pauses a service; nothing bills.
- MUST NOT put a secret in the repository. Secrets live in Render, Vercel, and (only the
  backup URL) GitHub secrets.
- The GitHub repository MUST be private, or the backup job does not run (ADR-0018 rule 9).

## 2. GitHub

1. Create a **private** repository (`lumbung`) and push `main`.
2. Check that the `api`, `web`, and `contract` workflows run and pass (Actions tab).

## 3. Neon (database)

1. Create a project (Free plan) in the region closest to the Render region (Singapore
   → `aws-ap-southeast-1`).
2. Use the default database `neondb` and its owner role `neondb_owner` for the app
   (a separate `lumbung` database is optional; the project is already named `lumbung`).
   Do not run Neon's "set up this app" agent prompt (`neon init`, `neon deploy`): it
   writes Neon-specific config and local env files, while this app only needs plain
   PostgreSQL connection strings entered in Render (ADR-0013 portability).
3. Copy two connection strings, both with `sslmode=require`:
   - **pooled** (host contains `-pooler`) → Render `DATABASE_URL`;
   - **direct** → used for backups (§7).
4. Create a read-only role for backups:

   ```sql
   CREATE ROLE backup_ro LOGIN PASSWORD '<generated>';
   GRANT pg_read_all_data TO backup_ro;
   ```

   If Neon refuses the grant, grant `USAGE` on each schema and `SELECT` on all its
   tables instead, and repeat after a migration adds a schema.

## 4. Render (API)

Render Blueprints ask for a card, so the service is created in the dashboard
(ADR-0019). The table below is the source of truth for its settings: keep it and the
dashboard the same.

1. Merge the PR that adds `services/api/Dockerfile` to `main` first.
2. New → **Web Service** → repository `lumbung` → fill the form with the table below.
3. Deploy. Migrations run on start (`MIGRATE_ON_START=true`).

| Field | Value |
| ----- | ----- |
| Name | `lumbung-api` |
| Language | **Docker** (not Go: the Go runtime ignores the Dockerfile) |
| Branch | `main` |
| Region | Singapore |
| Root Directory | `services/api` |
| Dockerfile Path | `./Dockerfile` (Render shows it under the root directory, i.e. `services/api/./Dockerfile`) |
| Docker Build Context | `.` (the root directory) |
| Build / Start Command | none (Docker uses the Dockerfile `ENTRYPOINT`) |
| Instance type | Free |
| Health Check Path | `/healthz` |
| Pre-Deploy Command | empty (migrations run on start; pre-deploy needs a paid plan) |
| Auto-Deploy | On Commit |
| Build Filters → Included Paths | `services/api/**` |

Environment variables:

| Key | Value |
| --- | ----- |
| `APP_ENV` | `prod` |
| `HTTP_ADDR` | `:8080` |
| `PORT` | `8080` |
| `LOG_LEVEL` | `info` |
| `MIGRATE_ON_START` | `true` |
| `TRUSTED_PROXY_HOPS` | `0` (not read yet; measured in step 2.6, §8) |
| `DATABASE_URL` | Neon **pooled** connection string (secret; `sslmode=require`, `channel_binding=require` is supported by pgx) |
| `WEB_BASE_URL` | `https://lumbung-web.vercel.app` |

4. Check `https://lumbung-api.onrender.com/healthz` → `{"status":"ok"}` and
   `/readyz` → `{"status":"ready"}`. Render shows the real URL on the service page; it
   gets a suffix if the name is taken. Use that URL wherever this runbook says
   `lumbung-api.onrender.com`.

Keep exactly one free web service in the Render workspace (ADR-0013).

## 5. Vercel (web)

1. Add New → Project → import the repository (project `lumbung-web`).
2. **Root Directory** = `apps/web`. Framework and install command come from
   `apps/web/vercel.json`. Enable "Include files outside the root directory" (the
   ignore step reads `contracts/` and `design/tokens/`).
3. Environment variable (Production): `API_ORIGIN` = `https://lumbung-api.onrender.com`
   (no trailing slash). Next.js reads rewrites at build time, so **redeploy** after
   setting or changing it.
4. Check `https://lumbung-web.vercel.app/api/health` → `{"status":"ready"}`.

## 6. Keep-alive and uptime (UptimeRobot)

Free plan, no card. One HTTP(s) monitor:
`GET https://lumbung-api.onrender.com/healthz`, interval 10 minutes, email alerts on.
`/healthz` never touches the database, so Neon can still suspend.

## 7. Daily backup

1. GitHub → Settings → Secrets and variables → Actions → New repository secret
   `NEON_DATABASE_URL` = **direct** Neon string with the `backup_ro` role.
2. Actions → `backup` → Run workflow once; an artifact `pg-dump-<run id>` appears,
   kept 7 days. After that it runs daily at 02:00 WIB.

Restore (to an empty database, e.g. a new Neon branch):

```bash
pg_restore --no-owner --no-privileges --dbname "$TARGET_DATABASE_URL" lumbung-<timestamp>.dump
```

## 8. Added by later steps

| Item | Step | What to set |
| ---- | ---- | ----------- |
| `JWT_SIGNING_KEY_CURRENT`, `JWT_SIGNING_KEY_PREVIOUS` | 2.6 | Render secret env vars (ADR-0009) |
| `TRUSTED_PROXY_HOPS` | 2.6 | Measure the `X-Forwarded-For` chain of a request through Vercel → Render, then set the hop count (cross-cutting concerns §8) |
| `SMTP_URL`, `MAIL_FROM` (Gmail app password) | 2.6 (password reset) | Render secret env vars |
| `SENTRY_DSN`, `NEXT_PUBLIC_SENTRY_DSN` | when the Sentry SDKs are added (needs a tech-radar row) | Render and Vercel env vars |

## 9. Done check (delivery plan 2.5)

- [ ] `api`, `web`, `contract` workflows green on `main`.
- [ ] A commit to `main` that touches `services/api/**` redeploys Render; one that
      touches `apps/web/**` redeploys Vercel.
- [ ] `https://lumbung-web.vercel.app/api/health` returns `{"status":"ready"}`
      (web origin → rewrite → API `/readyz` → database).
- [ ] UptimeRobot monitor is up; one `backup` artifact exists.
