---
id: ADR-0001
title: Record architecture decisions
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0001: Record architecture decisions

## Context
The product will evolve for years and be built with help from different AI agents and
models. Decisions made in chat are lost; agents re-decide them inconsistently.

## Decision
Every decision about structure, technology, cross-module behavior, data ownership, or
security is recorded as an ADR in `docs/03-architecture/adr/` using the template.
- ADRs are immutable once Accepted; changes are made by a new ADR that supersedes it.
- An ADR is required to add/replace a technology (tech radar), change module
  boundaries, or deviate from an architecture guide.
- ADRs reference requirement IDs and list documents they change.

## Consequences
+ Decisions are traceable and agents can follow them.
− Small overhead per decision; mitigated by the short template.

## Revisit when
Never for the practice itself; the template may evolve.
