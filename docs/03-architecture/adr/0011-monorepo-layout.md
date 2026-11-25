---
id: ADR-0011
title: Monorepo layout
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0011: Monorepo layout

## Context
Docs, contract, backend, and frontend must change together (constitution Q4).

## Decision
One repository:

```
docs/                 source of truth
contracts/openapi/    API contract
services/api/         Go modular monolith (future: services/<extracted-service>/)
apps/web/             Next.js app (future: apps/<other-client>/)
.agents/skills/       agent playbooks
```

- Go and Node toolchains stay independent (no shared build tool required in MVP 1).
- CI runs jobs per path filter (docs, contract, api, web).

## Consequences
+ Atomic changes across contract and code; one place for agents to read.
− CI must use path filters to stay fast.

## Revisit when
Separate teams need separate release permissions.
