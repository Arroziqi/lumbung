---
id: ADR-0014
title: Design as code — tokens and clickable prototype in the repository
status: Accepted
date: 2026-11-25
deciders: [Product Owner, Tech Lead]
---

# ADR-0014: Design as code — tokens and clickable prototype in the repository

## Context
Phase 1 (UI/UX design) needs wireframes, design tokens, and hi-fi key screens
(UX spec §8). The Product Owner is on Figma's free Starter plan, where the Figma MCP
server allows only a handful of tool calls per month (Figma community staff cite
6/month). One screen takes dozens of calls, so an agent cannot produce the designs in
Figma. Constitution A6 and ADR-0013 also require zero cost. The Product Owner chose a
code prototype on 2026-11-25.

## Decision
- The design source of truth for MVP 1 lives in `design/`:
  - `design/tokens/tokens.json` — design tokens (color primitives, semantic roles for
    light and dark, category colors, typography, spacing, radius, elevation, motion,
    breakpoints). This is the **only** place token values are defined.
  - `design/prototype/` — a dependency-free clickable prototype (HTML + CSS + vanilla
    JS, no build step, no CDN). It covers screens S-01..S-18 with mock data that
    follows the business rules, a review toolbar (screen, viewport, theme, role,
    state), and working quick-entry and receipt calculations.
- `design/prototype/styles/tokens.css` mirrors `tokens.json` as CSS custom
  properties. In Phase 2, the Tailwind theme of `apps/web` is generated from
  `tokens.json`, so prototype and product share the same values.
- The prototype is a design artifact, not product code. Phase 2 re-implements the
  screens with Next.js, shadcn/ui, and the feature structure (ADR-0010). No prototype
  JS is copied into `apps/web`.
- Figma stays optional. Key screens MAY be redrawn or imported manually later; the
  repository stays authoritative.
- Charts follow the data-viz method:
  - one series per bar chart;
  - category identity shown as a label plus a color dot, never color alone;
  - status colors only for over-target states, always with text;
  - a hover tooltip and a table view.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Code prototype + tokens in repo (chosen)** | Free, versioned with docs, reviewable in any browser, tokens reused directly in Phase 2, any agent can edit it | Less freeform than a canvas tool; no designer-style collaboration features |
| Figma via MCP on the free plan | Familiar design tool | Monthly tool-call cap makes agent work impossible |
| Figma drawn manually by the Product Owner | Full control | Slow; tokens drift from code |

## Consequences
+ Design and implementation share one token source, with no copy-paste drift.
+ The prototype doubles as acceptance material for UX review and usability checks.
− UX spec deliverables are restated as code deliverables (UX spec §8).
− Prototype JS will diverge from the product implementation; that is acceptable
  because it is throwaway.

## Revisit when
A paid Figma seat is available, or a dedicated designer joins.
