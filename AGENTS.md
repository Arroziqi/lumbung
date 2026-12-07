# AGENTS.md

Operating manual for every AI coding/writing agent (Claude, Codex, Gemini, Cursor,
Copilot, or any other) working in this repository. Humans are welcome to read it too.

> If you read only one thing: **the docs are the source of truth, the constitution
> wins every conflict, and you never invent requirements.**

---

## 1. Project in one paragraph

Lumbung (product name; formerly "Personal Finance Assistant") is a household expense tracker with adaptive
weekly budgeting, built to grow into a conversational personal life assistant.
MVP 1 is a web app: a Next.js frontend (`apps/web`) and a Go modular-monolith API
(`services/api`) on PostgreSQL.

**Status (2026-12-06):**
- **MVP 1.1 is feature-complete.** Phases 0–2 are done (2026-11-25, 2026-11-29, and
  2026-11-30). Milestones M1–M6 are merged.
- **MVP 2 is feature-complete** (2026-12-04, M7–M11, PRs #39–#51): free text and pasted
  tables, CSV/XLSX import, Telegram (link, record, corrections, questions, weekly recap),
  price changes. Its release criteria are met except deployment
  (`docs/08-quality/release-readiness-mvp2.md`).
- **Production deployment, the releases and the pilot are on hold until the end**
  (OQ-09, Product Owner). The API runs locally. Phase 4 covers MVP 1 and MVP 2 together.
- **MVP 3 planning was accepted on 2026-12-06.** MVP 3 adds income, a payday budget
  period, trends, a forecast, rule-based insights, meals and shopping, and reminders by
  chat. Its documents are PRD/SRS/stories `*-mvp3.md`, ADR-0031..0034, the UX spec
  additions, budget engine §9 and `docs/09-engineering/delivery-plan-mvp3.md`.
- **MVP 3 is developed on the `mvp3` branch** (since 2026-12-06): milestone branches start
  from `mvp3` and their PRs target `mvp3`. `main` stays a working MVP 2 that the Product
  Owner uses; MVP 3 code reaches `main` only when the Product Owner says so.
- **Progress:** M12.0 (prototype) merged to main (#54). M12.1 (ledger income) → `mvp3` (#55).
  M12.2 (income by chat, `sisa uang`) → `mvp3` (#56). M12.3 (budget period: kernel, settings,
  transition periods, migration, API) → `mvp3` (#57). M12.4 (periods in reporting, recap,
  questions; S-22; labels by range) → `mvp3`. M12 is complete.
- **Next:** M13.0 (calibration of the forecast and insight thresholds with the Product
  Owner's data), then M13.1 (trends).

The local environment is native (no Docker, ADR-0017). Database schema, API contract, and domain model are `Living`: refine them
alongside the code when development reveals problems (documentation standards §1).

## 2. Read before acting

Always, in this order:

1. `docs/00-governance/constitution.md` — non-negotiable principles.
2. `docs/README.md` — document map and reading paths per task type.
3. `docs/01-product/glossary.md` — the names to use for every concept.

Then the documents the reading map lists for your task. Do not skim the business
rules (`docs/02-requirements/srs-mvp1.md` §3, and `srs-mvp2.md` §3 for parsing, import and chat) or the budget engine
(`docs/04-domain/budget-engine.md`) when touching money or budgets.

## 3. Skills

Task-specific playbooks live in `.agents/skills/<name>/SKILL.md`
(`.claude/skills` is a symlink to the same folder). Use the matching skill:

| Task | Skill |
| ---- | ----- |
| Write or update any document in `docs/` | `spec-authoring` |
| Make or change an architecture/technology decision | `architecture-decision` |
| Review docs/contracts/code for consistency | `consistency-review` |
| Change the HTTP API | `api-contract` |
| Change the database | `database-migration` |
| Create or modify a Go backend module | `backend-module` |
| Create or modify a frontend feature | `frontend-feature` |
| Anything involving money, totals, budgets, allocations | `financial-logic` |
| Design tokens, screens, prototype, UX changes | `ui-design` |

If your tool does not load skills automatically, open the `SKILL.md` file and follow it.

## 4. Repository layout (target)

```
.
├── AGENTS.md                 # this file
├── CLAUDE.md                 # imports AGENTS.md for Claude Code
├── .agents/skills/           # agent playbooks (tool-agnostic)
├── docs/                     # source of truth (see docs/README.md)
├── contracts/openapi/        # API contract (OpenAPI 3.1)
├── design/                   # design tokens + clickable prototype (Phase 1)
├── services/api/             # Go modular monolith        (implementation phase)
└── apps/web/                 # Next.js web app             (implementation phase)
```

## 5. Module map (same names everywhere)

| Module | Owns | Backend | Frontend | DB schema |
| ------ | ---- | ------- | -------- | --------- |
| identity | users, sessions, auth | `services/api/internal/modules/identity` | `features/identity` | `identity` |
| household | households, members, invitations | `…/modules/household` | `features/household` | `household` |
| ledger | categories, transactions, items | `…/modules/ledger` | `features/ledger` | `ledger` |
| budgeting | monthly budgets, revisions, weekly allocations | `…/modules/budgeting` | `features/budgeting` | `budgeting` |
| reporting | dashboard, weekly/monthly reports, trends, forecast, insights (read-only; MVP 3) | `…/modules/reporting` | `features/reporting` | `reporting` (insight dismissals only, ADR-0034) |
| notification | outgoing email | `…/modules/notification` | none | none |
| capture | entry parser, drafts, import, Telegram links and chat, reminders (MVP 2–3, ADR-0025, ADR-0033) | `…/modules/capture` | `features/capture` | `capture` |
| planning | recipes, meal plans, shopping lists and plans, store sections (MVP 3, ADR-0032) | `…/modules/planning` | `features/planning` | `planning` |

Never reach into another module's `internal/` folder or tables. Use its public contract.

## 6. Hard rules (summary of the constitution)

1. Money is integer IDR. No floats for money. Ever.
2. Backend computes totals, subtotals, allocations; frontend only previews.
3. Every household-scoped query filters by `household_id`; every endpoint checks membership.
4. Budget targets never block a transaction.
5. Past targets and budget revisions are never overwritten.
6. API changes start in `contracts/openapi/openapi.yaml`; DB changes start in a migration
   and `docs/05-data/database-schema.md`.
7. New libraries, tools, or infrastructure need an ADR and a tech-radar entry.
8. Docs, contract, tests, and code change together.
9. Unknowns go to `docs/00-governance/open-questions.md` with a recommendation; do not guess.
10. Running cost stays Rp0 in the personal phase (ADR-0013). Never add a paid service,
    paid tier, or anything that needs a paid plan without the Product Owner's approval.

## 7. Working conventions

- **Language:** docs, code, identifiers, commits, ADRs in English. UI copy in
  Bahasa Indonesia (default locale `id-ID`) through i18n keys. Chat with the user in
  whatever language they use (usually Bahasa Indonesia).
- **Normative words:** MUST / MUST NOT / SHOULD / MAY (RFC 2119).
- **IDs:** never renumber or reuse requirement IDs; mark removed ones `Withdrawn`.
- **Scope:** do exactly what was asked. Note unrelated problems; don't fix them silently.
- **Commits** (when asked to commit): Conventional Commits, e.g.
  `feat(ledger): add quick entry endpoint`, `docs(budgeting): clarify rollover rule`.
- **Reporting back:** state what changed, what was not done, and what was not verified.

## 8. Phase gates

| Phase | Name | Exit criteria |
| ----- | ---- | ------------- |
| 0 | Foundation documents | All docs in `docs/README.md` reach `Accepted` or `Living` (UX spec excepted); blocking open questions resolved. **Done 2026-11-25.** |
| 1 | UI/UX design | Wireframes and design tokens agreed, UX spec `Accepted`. **Done 2026-11-29.** |
| 2 | Technical foundation | Repos scaffolded per architecture docs, CI green, auth working. **Done 2026-11-30** (deployment items wait for OQ-09). |
| 3 | Feature implementation | Milestones in `docs/09-engineering/delivery-plan.md` (MVP 1: M1–M6 done), `delivery-plan-mvp2.md` (MVP 2: M7–M11 done) and `delivery-plan-mvp3.md` (MVP 3: M12–M16). |
| 4 | Validation and release | Release criteria in SRS §8 met (MVP 1 and MVP 2). On hold until the end. |

Do not start work of a later phase unless the user explicitly says so.

## 9. Commands

- Design prototype: `node design/serve.mjs` → http://127.0.0.1:4173 (no install needed); style guide at `#/design-system`.
- Design tokens → CSS: `node design/tokens/build.mjs` (run after every change to `design/tokens/tokens.json`).

- API (`services/api`, see its README): `make run` · `make test` · `make test-integration`
  (needs `TEST_DATABASE_URL`, local PostgreSQL per ADR-0017) · `make check` (format + vet + tests) ·
  `make lint` · `make cover` (coverage gates) · `make vuln` · `make perf` (NFR-01, 10k transactions) ·
  `make fuzz` (import readers, `FUZZTIME`, default 30s).
- CI: `.github/workflows/` (ADR-0018, E2E: ADR-0020). Deployment setup: `docs/09-engineering/deployment.md`.
- Web (`apps/web`, see its README): `pnpm dev` · `pnpm check` (typecheck + lint incl. feature
  boundaries + tests) · `pnpm build` · `pnpm gen:api` (types from the contract) · `pnpm gen:tokens`.
- E2E (`apps/web`): `pnpm e2e` (Playwright, Chromium; starts API on 8082 and web on 3002; needs
  local PostgreSQL `lumbung_e2e` and `mailpit`; setup in `docs/08-quality/testing-strategy.md` §9).
