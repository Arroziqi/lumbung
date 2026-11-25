---
id: ADR-0010
title: Frontend stack and feature-sliced structure
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0010: Frontend stack and feature-sliced structure

## Context
Stack decision D-04 (Next.js). Mobile-first web, Indonesian UI, typed contract.

## Decision
- Next.js App Router + TypeScript strict + Tailwind + shadcn/ui.
- Folder structure `app/` (routes only) · `features/<module>` (mirrors backend
  modules, public `index.ts`) · `shared/` (api, ui, lib, i18n).
- Server state with TanStack Query; forms with React Hook Form + Zod; generated API
  types (`openapi-typescript` + `openapi-fetch`).
- Authenticated pages are client-rendered against the Go API (token in memory);
  public pages and layout may be server components. No BFF in MVP 1.
- i18n with `next-intl`, default `id-ID`.

## Consequences
+ Features are portable and map 1:1 to backend modules.
− No server-side rendering of private data (acceptable for an authenticated app).

## Revisit when
SEO or first-load performance of private pages matters, or a BFF becomes useful
(e.g. for cookie-only auth).
