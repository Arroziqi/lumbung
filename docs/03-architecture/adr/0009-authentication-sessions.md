---
id: ADR-0009
title: JWT access tokens with rotating refresh sessions
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0009: JWT access tokens with rotating refresh sessions

## Context
Email/password auth (FR-01). Stateless API instances (NFR-08). Future services must
verify identity without calling identity on every request.

## Decision
- Access token: short-lived (15 min) EdDSA JWT, kept in memory on the web client,
  sent as `Authorization: Bearer`. Verifiable by any service with the public key.
- Refresh: server-side session row in `identity.sessions`, opaque rotating token in an
  HttpOnly cookie scoped to `/api/v1/auth`, reuse detection by family.
- The browser reaches the API on the **same origin** as the web app, so the refresh
  cookie is first-party and `SameSite=Lax` works. In the zero-cost deployment this is
  done by a Next.js rewrite of `/api/v1/*` to the API service (ADR-0013); with a custom
  domain later, `app.` and `api.` subdomains of one domain also satisfy it.
- No household/role in the token; resolved per request (roles change instantly).
- Parameters: cross-cutting concerns §1.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| Server sessions only (cookie) | Simple revoke | Every service needs session store access |
| Long-lived JWT | Simple | Cannot revoke |
| **Short JWT + rotating refresh session** | Revocable, stateless verify | Slightly more code |
| Third-party auth (Auth0/Clerk/Supabase) | Fast | Vendor lock-in, cost, data residency |

## Consequences
+ Logout/revoke works; services verify locally.
− Must implement refresh rotation carefully (tests for reuse detection).

## Revisit when
Social login or SSO is required.
