---
id: DEPLOYMENT
title: Deployment Runbook — personal phase
status: Living
version: 1.0.0
owner: Tech Lead
last_updated: 2026-11-29
related: [ADR-0013, ADR-0018, DELIVERY-PLAN]
---

# Deployment Runbook — personal phase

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

1. Create a **private** repository and push `main`.
2. Check that the `api`, `web`, and `contract` workflows run and pass (Actions tab).

## 3. Neon (database)

1. Create a project (Free plan) in the region closest to the Render region (Singapore
   → `aws-ap-southeast-1`).
2. Create database `lumbung`. Keep the default owner role for the app.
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

1. New → **Blueprint** → select the repository. Render reads `render.yaml`
   (service `lumbung-api`, plan Free, region Singapore, Docker, health check `/healthz`).
2. Enter the `sync: false` values:
   - `DATABASE_URL` = Neon pooled string;
   - `WEB_BASE_URL` = `https://<project>.vercel.app` (known after §5; update it then).
3. Deploy. Migrations run on start (`MIGRATE_ON_START=true`).
4. Check `https://<service>.onrender.com/healthz` → `{"status":"ok"}` and
   `/readyz` → `{"status":"ready"}`.

Keep exactly one free web service in the Render workspace (ADR-0013).

## 5. Vercel (web)

1. Add New → Project → import the repository.
2. **Root Directory** = `apps/web`. Framework and install command come from
   `apps/web/vercel.json`. Enable "Include files outside the root directory" (the
   ignore step reads `contracts/` and `design/tokens/`).
3. Environment variable (Production): `API_ORIGIN` = `https://<service>.onrender.com`.
4. Deploy. Put the resulting `https://<project>.vercel.app` into Render `WEB_BASE_URL`.

## 6. Keep-alive and uptime (UptimeRobot)

Free plan, no card. One HTTP(s) monitor:
`GET https://<service>.onrender.com/healthz`, interval 10 minutes, email alerts on.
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
- [ ] `https://<project>.vercel.app/api/health` returns `{"status":"ready"}`
      (web origin → rewrite → API `/readyz` → database).
- [ ] UptimeRobot monitor is up; one `backup` artifact exists.
