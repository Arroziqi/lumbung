---
id: ADR-0015
title: "Amend constitution: product name Lumbung"
status: Accepted
date: 2026-11-25
deciders: [Product Owner]
---

# ADR-0015: Amend constitution: product name Lumbung

## Context
OQ-05 asked for a brand name. On 2026-11-25 the Product Owner chose **Lumbung** from the
proposed candidates. The constitution still names the project "Personal Finance
Assistant (working title)". Constitution §9 requires an ADR for any amendment.

## Decision
- The product name is **Lumbung**. "Personal Finance Assistant" remains only as the
  former working title.
- Constitution wording is updated as a PATCH (1.0.0 → 1.0.1); no principle changes.
- Technical identifiers keep the `pfa` prefix (`pfa_refresh`, `pfa-web`,
  `errors.pfa.app`). They are invisible to users, so changing them would mean
  migration work for no user benefit (OQ-05).
- The brand value lives in `design/tokens/tokens.json` → `meta.brand.name`.

## Consequences
+ One name across docs, prototype, and contract title.
− Before any public launch, a trademark (PDKI) and app-store name check is still needed.

## Revisit when
The trademark check finds a conflict.
