---
id: ARCH-CROSS-CUTTING
title: Cross-Cutting Concerns
status: Accepted
version: 1.2.1
owner: Tech Lead
last_updated: 2026-12-02
related: [ADR-0009, SRS-MVP1]
---

# Cross-Cutting Concerns

## 1. Authentication (ADR-0009)

| Item | Decision |
| ---- | -------- |
| Password hashing | Argon2id, memory 64 MiB, iterations 3, parallelism 2, salt 16 B, key 32 B. Parameters stored in the encoded hash so they can be raised later. |
| Access token | JWT, `EdDSA` (Ed25519), TTL 15 min, claims: `sub` (user id), `sid` (session id), `iat`, `exp`, `iss`, `aud`. No household or role claims (resolved per request). |
| Refresh token | 32 random bytes, base64url, TTL 30 days sliding, rotated on each refresh, stored as SHA-256 in `identity.sessions`; cookie `pfa_refresh`, `Secure; HttpOnly; SameSite=Lax; Path=/api/v1/auth`. |
| Reuse detection | Using an already-rotated refresh token revokes all sessions with the same `family_id`. |
| Key rotation | Signing keys identified by `kid`; verifier accepts current + previous key. |
| Password reset | Token 32 random bytes, SHA-256 at rest, TTL 60 min, single-use, newer request invalidates older; success revokes all sessions (SRS-AUTH-009..012). |
| CSRF | Refresh/logout endpoints require header `X-Requested-With: pfa-web` plus `SameSite=Lax`; all other endpoints use Bearer tokens (not cookies). |

## 2. Authorization

1. **Authentication** middleware validates the JWT → `user_id`.
2. **Membership** middleware for `/households/{householdId}/…` loads the active
   membership → `Actor{UserID, HouseholdID, Role, Timezone}`; none → 404.
3. **Policy** in the use case (`domain` policy functions) decides role/ownership rules
   (SRS §4) → 403 `forbidden`.
4. **Repository** queries always include `household_id = $actor.HouseholdID`
   (defense in depth).

## 3. Multi-tenancy (ADR-0003)

Household = tenant. Shared tables with `household_id` column, composite indexes
starting with `household_id`. Row-Level Security is not used in MVP 1 (application
filtering + tests); may be added later as defense in depth (tech radar: Assess).

## 4. Time and calendar

- Store instants in UTC (`TIMESTAMPTZ`). Store reporting dates as `DATE`.
- "Today" = `calendar.Today(clock.Now(), household.Timezone)`; never `time.Now()`
  directly in business code.
- Week start = Monday (ISO 8601). Week ID = date of Monday.
- All calendar math lives in `kernel/calendar` with exhaustive tests (month ends,
  leap years, weeks crossing months and years).

## 5. Validation

| Layer | Validates |
| ----- | --------- |
| Frontend (Zod) | Shape and UX hints (fast feedback) |
| HTTP adapter | JSON shape, types, required fields, string lengths, formats |
| Domain | Business invariants (≥ 1 item, date not in future, price basis, limits) |
| Database | Constraints (CHECK, UNIQUE, NOT NULL, FK within module) as last line |

## 6. Observability

- Logs: JSON via `slog`; fields `ts, level, msg, request_id, user_id, household_id,
  route, status, duration_ms`. PII minimization: emails masked (`a***@mail.com`).
- Request ID: accept `X-Request-ID` if valid UUID, else generate; echo in response and
  in problem+json `request_id`.
- Health: `/healthz` (process up; MUST NOT query the database because it is the keep-alive target, ADR-0013), `/readyz` (DB reachable, migrations applied).
- Metrics: Prometheus-format `/metrics` (HTTP latency histograms, DB pool stats) —
  Should for MVP 1.
- Error tracking: Sentry free plan, SDK on API and web — Should for MVP 1 (ADR-0013).
- Tracing: OpenTelemetry deferred until a second service exists.

## 7. Configuration and secrets

- Twelve-factor: all config via environment variables, validated at startup
  (fail fast). Example names: `APP_ENV`, `HTTP_ADDR`, `DATABASE_URL`,
  `JWT_SIGNING_KEY_CURRENT`, `JWT_SIGNING_KEY_PREVIOUS`, `WEB_BASE_URL`,
  `SMTP_URL` (`smtp://[user:pass@]host:port`), `MAIL_FROM`, `TRUSTED_PROXY_HOPS`,
  `COOKIE_SECURE` (default `true`; `false` allowed only with `APP_ENV=dev`),
  `TEST_CLOCK` (RFC 3339 instant or `YYYY-MM-DD`; the app clock starts there and runs on;
  allowed only with `APP_ENV=test`, startup fails otherwise; ADR-0022),
  `SENTRY_DSN` (API), `TELEGRAM_BOT_TOKEN` (secret; chat disabled when empty),
  `TELEGRAM_API_BASE` (default `https://api.telegram.org`; tests point it at a fake
  server; ADR-0026), `TELEGRAM_FAKE` (`true` serves the fake Bot API inside the API and
  points the bot at it; allowed only with `APP_ENV=test`, ADR-0029), `OCR_URL` (base URL of
  the self-hosted OCR service, e.g. `http://127.0.0.1:8001`; photo entry is off when
  empty), `OCR_FAKE` (`true` reads photos with the built-in fake; `APP_ENV=test` only,
  ADR-0035); `API_ORIGIN`,
  `NEXT_PUBLIC_SENTRY_DSN` (web).
- `.env.example` committed; real `.env` never committed.
- Outbound calls carrying a secret in the URL (Telegram Bot API) MUST NOT log the URL;
  errors returned upward MUST NOT contain it (ADR-0026).
- Secrets come from the hosting platform's secret store in deployed environments.

## 8. Security baseline (OWASP ASVS L1)

- Parameterized queries only (sqlc/pgx).
- Request body limit 1 MiB; JSON unknown fields ignored but logged at debug.
- Rate limits: login 5/min per email+IP, register 5/hour per IP, invitation accept
  10/hour per IP, invitation preview 10/hour per IP (separate counter), password reset request 3/hour per email and 10/hour per IP,
  general 300/min per user. MVP 1 keeps counters in PostgreSQL or in-process
  (single small instance, ADR-0013); a shared store is needed only with many instances.
- Client IP: behind the Vercel rewrite and Render's proxy, the API reads the client IP from
  `X-Forwarded-For` using only the hop count configured in `TRUSTED_PROXY_HOPS`.
- Security headers on web (CSP, HSTS, X-Content-Type-Options, Referrer-Policy
  `strict-origin-when-cross-origin`).
- Invitation and reset tokens travel in the URL **fragment** (`/invite#t=…`,
  `/reset-password#t=…`) so they don't reach server logs or Referer headers.
- Dependency scanning (`govulncheck`, `npm audit`/Dependabot) in CI.

## 9. Internationalization

- UI strings via message keys (`ledger.quickEntry.title`); default locale `id-ID`.
- API returns machine codes; the frontend localizes messages. API `detail` text is
  English and for developers.
- Email templates localized server-side (`id-ID` only in MVP 1).

## 10. Performance

- Indexes designed per query (database schema doc §Indexes).
- Reports computed with aggregate SQL per contract call; no N+1 across modules
  (contracts expose batch methods).
- Pagination: offset-based in MVP 1 (households have modest data). Keyset pagination
  is the upgrade path if lists grow large.
