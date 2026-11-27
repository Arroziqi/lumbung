---
name: ui-design
description: Create or change UI/UX design for Lumbung: design tokens, components, screens, states, copy, and the clickable prototype in design/. Use for any design work, restyling, new components, or accessibility fixes.
---

# UI design (design as code)

## Read first
- `docs/07-design/design-system.md`: token tiers, naming, foundations, form controls,
  component inventory, contributor rules.
- `docs/07-design/ux-specification.md`: screen IDs, states, copy rules.
- ADR-0014 (design as code), `design/README.md` (run, checks).

## Sources of truth
| What | Where | Rule |
| ---- | ----- | ---- |
| Token values | `design/tokens/tokens.json` (core → semantic → component) | The only place values live. After editing, run `node design/tokens/build.mjs`; never edit `styles/tokens.css` by hand. |
| Component CSS | `design/prototype/styles/{base,atoms,molecules,organisms,templates}.css` | Put each rule in the lowest layer that fits. `review.css` is prototype chrome only. |
| Screens | `design/prototype/js/screens.js` (plus `design-system.js` for the style guide) | One renderer per UX-spec screen ID. |
| Logo | `design/brand/` | The prototype mirrors it in `icons.js` → `logoMark`. |

## Rules
1. **Tokens only.**
   - No raw colors, font sizes, font weights, shadows, or radii in component CSS.
   - Core colors are never used in components.
   - Use text styles (`.t-*`), semantic colors, and component tokens.
   - Spacing comes from the space scale.
2. **No inline styles** except data-driven values: bar widths, chart geometry,
   category color from data, skeleton height. Add a class or utility instead.
3. **New value → new token.** Add it to core, reference it from semantic or component,
   rebuild, bump `meta.version`, and record contrast for text or marks in both themes.
4. **Atomic placement.** A new atom or molecule needs all its states (hover,
   focus-visible, disabled, invalid for controls) and must appear on `#/design-system`.
5. **Form controls share `component.control`.** Never style an input, select, date,
   or textarea individually.
6. **Accessibility.**
   - Text contrast ≥ 4.5:1; marks and borders ≥ 3:1.
   - Status uses text or an icon, never color alone.
   - Touch targets ≥ 44 px.
   - Labels on every control.
7. **Numbers follow the business rules.** Use `lib.js` (BR-002, budget engine) for every
   figure; never hand-type computed numbers.
8. **Charts follow the dataviz method:**
   - one series per chart, or a series plus a reference line;
   - a legend;
   - a hover tooltip;
   - no dual axis;
   - status color only with text.
9. **Prototype JS is throwaway and dependency-free.** Phase 2 rebuilds the screens in
   `apps/web` with shadcn/ui, and its Tailwind theme is generated from `tokens.json`.

## Verify before finishing
- `node design/tokens/build.mjs` runs cleanly.
- `node design/serve.mjs`: check the changed screens and `#/design-system` in both
  viewports, both themes, and both roles, plus the relevant states.
- The overflow scan in `design/README.md` returns `[]`, and the console shows no errors.
- Update `design-system.md` (inventory/foundations) and the UX spec when meaning changes;
  bump versions.
