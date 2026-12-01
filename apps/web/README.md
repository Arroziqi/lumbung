# Lumbung web (`apps/web`)

Next.js App Router, TypeScript strict, Tailwind v4 on Lumbung design tokens, TanStack
Query, next-intl (`id-ID`), and API types generated from the contract.
Architecture: `docs/03-architecture/frontend-architecture.md`.

## Setup (once)

```bash
pnpm install
cp .env.example .env.local
```

The Go API must run on `API_ORIGIN` (default `http://localhost:8080`); see
`services/api/README.md`. The browser only calls `/api/v1/*` on this origin, and
`next.config.ts` proxies it to the API.

## Commands

| Command | What |
| ------- | ---- |
| `pnpm dev` | Dev server on http://localhost:3000 |
| `pnpm check` | Typecheck + lint (incl. feature boundaries) + unit tests |
| `pnpm build` | Production build |
| `pnpm gen:api` | Regenerate `src/shared/api/schema.d.ts` from `contracts/openapi/openapi.yaml` |
| `pnpm gen:tokens` | Regenerate `src/shared/ui/tokens.css` (and the prototype CSS) from `design/tokens/tokens.json` |
| `pnpm e2e:install` | Install Chromium for Playwright (once) |
| `pnpm e2e` | E2E smoke (`e2e/`): builds, starts API on 8082 + web on 3002, runs Chromium. Needs local PostgreSQL with `lumbung_e2e` and `mailpit` running; see testing strategy §9. Runs on a fixed date (`E2E_TEST_CLOCK`, default in `e2e/support/clock.ts`; ADR-0022). Includes the axe WCAG 2.1 AA scan of every screen (`e2e/a11y.spec.ts`, ADR-0024) |

## Layout

```
src/app/          routes only (thin)
src/features/     identity · household · ledger · budgeting · reporting (public API = index.ts)
src/shared/       api (client, generated schema, problem) · ui (tokens, atoms) · lib (money, quantity, cn) · i18n · config
src/i18n/         next-intl request config
e2e/              Playwright journeys (test names start with the E2E ID) + support helpers
```

## Styling rules

- Tailwind utilities map to **semantic tokens only**. Default palettes are removed
  (`@theme` in the generated `tokens.css`).
- Use `bg-surface`, `text-text-muted`, `border-border-strong`, `rounded-sm`, `shadow-1`,
  and the text styles `text-body`, `text-label`, `text-title`, and so on.
- Raw values for a missing token go into `design/tokens/tokens.json`, then run `pnpm gen:tokens`.
