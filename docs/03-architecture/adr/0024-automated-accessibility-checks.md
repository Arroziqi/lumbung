---
id: ADR-0024
title: Automated accessibility checks with axe-core in the Playwright suite
status: Accepted
date: 2026-12-01
deciders: [Product Owner, Tech Lead]
---

# ADR-0024: Automated accessibility checks with axe-core in the Playwright suite

## Context
NFR-05 requires WCAG 2.1 AA. The UX spec (§1 principle 6) requires contrast ≥ 4.5:1,
visible focus and labels on every input. Today these are checked in two ways:
- `eslint-plugin-jsx-a11y` (engineering standards §5) checks JSX source. It cannot see
  rendered contrast, computed accessible names, ARIA used at runtime, or a page put
  together from several components.
- Manual keyboard scenarios (MT-ID-28, MT-HH-09) cover two screens only.

The M5 hardening milestone (delivery plan) requires an "a11y pass" before the release
criteria (SRS §8). The Product Owner chose `@axe-core/playwright` for it on 2026-12-01
(M5.4). The E2E suite (ADR-0020) already renders every screen with real data on both
viewports.

## Decision
1. **Engine.** Use `@axe-core/playwright` (dev dependency of `apps/web`). It runs the
   open-source axe-core rule engine inside a Playwright page.
2. **Rules.** Run only the rules tagged `wcag2a`, `wcag2aa`, `wcag21a` and `wcag21aa`,
   which is the NFR-05 target. Best-practice rules are not a gate.
3. **Pass rule.** Any violation fails the test, whatever its impact level. There is no
   allow-list. A rule MAY be disabled for one element only, with a comment that gives the
   reason and a manual check that covers it instead.
4. **Where it runs.**
   - `apps/web/e2e/a11y.spec.ts` scans every screen of the UX spec screen inventory, on
     both Playwright viewports. Data is on each screen, plus these states: field errors,
     the entry sheet open, an invitation link shown, an invalid invitation.
   - The scan runs after the screen has settled, so loading skeletons are not what gets
     scanned.
   - The helper is `expectAccessible` in `e2e/support/a11y.ts`. It reports every
     violation with its elements. It uses soft assertions, so one run lists every screen.
   - A new screen or overlay MUST be added to the spec in the PR that builds it.
5. **CI.** No new workflow or job. The spec is part of `pnpm e2e`, which runs on every
   PR in the existing `e2e` workflow (ADR-0020). Cost stays Rp0 (ADR-0013).
6. **What stays manual.** Things a machine cannot decide stay in the manual scenarios:
   keyboard order, focus visibility while moving, screen-reader wording, and zoom/reflow.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **`@axe-core/playwright` in the E2E suite (chosen)** | Uses the existing journeys, data and both viewports; the most widely used open-source rule engine, few false positives; one small dev dependency; no extra CI job | Checks only machine-decidable rules (about a third of WCAG); adds a few seconds per scanned screen |
| `vitest-axe` / `jest-axe` on components in jsdom | Fast; runs with unit tests | jsdom has no layout, so no contrast or scroll checks; misses composed pages and real data |
| Lighthouse CI (`@lhci/cli`) | Also gives performance and SEO scores | Heavier; scans one URL at a time without the signed-in state the E2E suite already has; same axe rules underneath |
| Pa11y CI | Simple URL list | Needs its own login scripting and server; duplicates Playwright |
| Manual audit only | No dependency | Not repeatable; regressions are found late |

## Consequences
**Positive**
- Every screen is checked against WCAG 2.1 AA rules on every PR, at both viewports.
- The first run found 3 real defects. They are fixed in the same change (M5.4):
  - the header profile link's name did not contain its visible initials (WCAG 2.5.3);
  - the hidden photo file input on S-16 had no label;
  - the wide report tables and chart scrolled sideways on phones but could not be reached
    with the keyboard (WCAG 2.1.1). A shared `ScrollRegion` atom now makes them focusable
    regions.

**Negative**
- The E2E run takes about 10–20 s longer.
- A passing scan is not WCAG conformance. The manual scenarios remain part of the
  release check.

**Docs to update in the same change**
- Tech radar (frontend row).
- ADR index.
- Testing strategy (§6 accessibility, §8 gate).
- Delivery plan (M5.4 progress).

## Revisit when
- axe-core reports false positives that need more than a few element-level exceptions.
- The product adds a native mobile client, which needs another tool.
- WCAG 2.2 becomes the target. Add the `wcag22aa` tag.
