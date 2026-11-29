---
name: frontend-feature
description: Create or modify a Next.js feature (identity, household, ledger, budgeting, reporting) using the feature-sliced structure, generated API types, TanStack Query, and the UX specification. Use for any apps/web change.
---

# Frontend feature

## Read first
`docs/03-architecture/frontend-architecture.md`, `docs/07-design/ux-specification.md`
(screen IDs, states, copy rules), the user stories, the OpenAPI operations involved.

## Steps
1. Confirm the API operation exists in the contract; regenerate types if it changed.
   Never hand-write API types.
2. Place code in `src/features/<module>/` (`api/`, `components/`, `model/`, `hooks/`,
   `lib/`) and export only what routes or other features need from `index.ts`.
3. Routes in `src/app/**` only compose feature components; no logic.
4. Data: query/mutation hooks in `api/` with key factories; mutations invalidate keys of
   affected features (ledger change → budgeting + reporting).
5. Forms: React Hook Form + Zod mirroring contract limits; map problem+json `errors[]`
   to fields; show server values after save (server is authoritative).
6. Money/quantity: `shared/lib/money` (`formatIDR`, `parseIDR`), integer-only; quantity as
   string; previews follow BR-002 rounding.
7. Styling: Tailwind utilities on semantic tokens only (`bg-surface`, `text-text-muted`,
   `text-body`, `rounded-sm`, `shadow-1`); no default-palette classes, no inline hex.
   Missing token → add to `design/tokens/tokens.json`, run `pnpm gen:tokens`.
8. Every screen: loading skeleton, empty state, error state, over-target state when
   relevant; i18n keys (id-ID); a11y (labels, focus, contrast, not color-only).
9. Tests: unit for `lib`/`model`, component tests for states and forms, MSW handlers
   typed from the contract; E2E if the journey is in the E2E list.

## Never
Import another feature's internals · compute authoritative totals · store tokens in
localStorage · hard-code UI strings or hex colors.
