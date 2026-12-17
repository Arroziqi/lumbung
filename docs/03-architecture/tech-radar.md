---
id: TECH-RADAR
title: Technology Radar
status: Accepted
version: 1.9.0
owner: Tech Lead
last_updated: 2026-12-17
---

# Technology Radar

Every technology used in the project is listed here. Adding, upgrading a major
version, or removing one requires a row change in the same PR, and an ADR when it is
an architectural choice (constitution A6). Exact versions are pinned in `go.mod` and
`package.json` at foundation time (latest stable then).

Rings: **Adopt** (use now) · **Trial** (use in a bounded place) · **Assess** (study,
don't use yet) · **Hold** (do not use).

## Backend

| Technology | Ring | Purpose | Decision |
| ---------- | ---- | ------- | -------- |
| Go (latest stable) | Adopt | API language | ADR-0002 |
| `net/http` + `go-chi/chi` | Adopt | Router/middleware (stdlib-compatible) | ADR-0002 |
| `jackc/pgx` v5 | Adopt | PostgreSQL driver/pool | ADR-0005 |
| `sqlc` | Adopt | Type-safe query generation per module | ADR-0005 |
| `pressly/goose` | Adopt | Per-module migrations (own version table) | ADR-0005 |
| `log/slog` | Adopt | Structured logging | — |
| `golang-jwt/jwt` v5 (EdDSA) | Adopt | Access tokens | ADR-0009 |
| `golang.org/x/crypto/argon2` | Adopt | Password hashing | ADR-0009 |
| `google/uuid` (v7) | Adopt | IDs | — |
| `getkin/kin-openapi` | Adopt | Contract validation in tests | ADR-0008 |
| `golang.org/x/image/webp` | Adopt | Decode uploaded profile photos (WebP) | ADR-0023 |
| `HugoSmits86/nativewebp` | Adopt | Pure-Go lossless WebP encoder: re-encode profile photos, stripping metadata | ADR-0023 |
| WebP via libwebp (cgo) or WASM (`gen2brain/webp`) | Hold | Needs CGO or a WASM runtime; rejected for profile photos | ADR-0023 |
| `testcontainers-go` | Hold | Needs Docker; replaced by `TEST_DATABASE_URL` on native PostgreSQL | ADR-0017 |
| `golangci-lint` v2 | Adopt | Lint in CI and `make lint` (config `services/api/.golangci.yml`) | ADR-0002, ADR-0018 |
| `govulncheck` | Adopt | Known-vulnerability scan in CI and `make vuln` | ADR-0018 |
| Architecture test (`internal/archtest`, plain Go test) | Adopt | Import boundaries, replaces `depguard` | ADR-0002 |
| Telegram Bot API over `net/http` (in-house client, long polling) | Adopt | MVP 2 chat channel; no Telegram library | ADR-0026 |
| Third-party Go Telegram libraries | Hold | A handful of Bot API methods do not justify a dependency | ADR-0026 |
| In-process job runner (`platform/jobs`, PostgreSQL advisory locks) | Adopt | Weekly recap, reply retry, cleanup | ADR-0027 |
| Cron-expression scheduler libraries | Hold | Four fixed intervals need no cron syntax | ADR-0027 |
| XLSX reader on `archive/zip` + `encoding/xml` (in-house, values only) | Adopt | MVP 2 spreadsheet import | ADR-0028 |
| Full-featured Go spreadsheet libraries | Hold | Read-only values need no styles/formulas/writing | ADR-0028 |
| `depguard` / `go-arch-lint` | Hold | Superseded by the architecture test (no extra tool) | ADR-0002 |
| `oapi-codegen` | Assess | Server stubs from OpenAPI | ADR-0008 |
| ORMs (GORM, ent) | Hold | — | Hide SQL; conflict with sqlc per-module approach |
| Message broker (NATS, Kafka, RabbitMQ) | Assess | Events across services | Only at stage S2 |
| Transactional outbox | Trial | Module-local outbox for chat replies in `capture`; system-wide outbox still Assess (stage S1) | ADR-0025 |
| PostgreSQL RLS | Assess | Defense-in-depth tenancy | ADR-0003 |
| OpenTelemetry | Assess | Tracing | When >1 service |

## Frontend

| Technology | Ring | Purpose | Decision |
| ---------- | ---- | ------- | -------- |
| Next.js App Router (16.x at foundation) | Adopt | Web framework | ADR-0010 |
| TypeScript 5.x (strict) | Adopt | Language. TypeScript 7 is on hold until typescript-eslint and openapi-typescript support it | ADR-0010 |
| Tailwind CSS 4 | Adopt | Styling; theme generated from `tokens.json` (`@theme`, semantic tokens only) | ADR-0010, ADR-0014 |
| shadcn/ui (Radix primitives) | Adopt | Accessible components. In use: `@radix-ui/react-select` (Select molecule) and `@radix-ui/react-dropdown-menu` (photo menu on S-16). Add a primitive only as its own package, not the `radix-ui` bundle (M6) | ADR-0010 |
| TanStack Query | Adopt | Server state | ADR-0010 |
| React Hook Form + Zod | Adopt | Forms + validation | ADR-0010 |
| `openapi-typescript` + `openapi-fetch` | Adopt | Generated API types + client | ADR-0008 |
| Recharts | Trial | Charts (weekly bars, category donut) | — |
| `next-intl` | Adopt | i18n | — |
| Vitest, Testing Library, MSW | Adopt | Unit/component tests | — |
| Playwright (Chromium only) | Adopt | E2E smoke (`apps/web/e2e`, `pnpm e2e`); starts API and web itself | ADR-0020 |
| `@axe-core/playwright` | Adopt | WCAG 2.1 AA scan of every screen inside the E2E suite (`e2e/a11y.spec.ts`) | ADR-0024 |
| Lighthouse CI, Pa11y CI, `jest-axe`/`vitest-axe` | Hold | Duplicate the axe scan in the E2E suite or miss layout (jsdom) | ADR-0024 |
| ESLint 9 + `eslint-config-next` + `eslint-plugin-boundaries` 7 | Adopt | Lint; feature import policies. ESLint 10 is on hold until Next's lint plugins support it | ADR-0010 |
| pnpm 11 | Adopt | Package manager; optional native build scripts disabled in `pnpm-workspace.yaml` | ADR-0010 |
| Global state libs (Redux, Zustand) | Hold | — | Not needed in MVP 1 |
| `qrcode` 1.5 (npm) | Adopt | QR of the Telegram link on Profil, drawn in the browser (SRS-CHN-003) | ADR-0030 |
| PWA / offline | Assess | Faster mobile recording | After MVP 1 |

## Design

| Technology | Ring | Purpose | Decision |
| ---------- | ---- | ------- | -------- |
| Design tokens in DTCG JSON (`design/tokens/tokens.json`) | Adopt | Single source of token values for prototype and Tailwind theme | ADR-0014 |
| Dependency-free HTML/CSS/JS prototype (`design/prototype`) | Adopt | Clickable screens for review and usability checks | ADR-0014 |
| Figma (free Starter plan) via MCP | Hold | Monthly MCP tool-call cap too low for agent work | ADR-0014 |

## Data and infrastructure

| Technology | Ring | Purpose |
| ---------- | ---- | ------- |
| PostgreSQL (latest stable major) | Adopt | Primary database; extensions `pgcrypto`, `pg_trgm` |
| Native PostgreSQL (Homebrew/apt) | Adopt | Local dev and integration-test database (ADR-0017) |
| Docker + Docker Compose | Trial | Optional local env for contributors who prefer it (ADR-0017) |
| Mailpit (native binary locally, container image in CI) | Adopt | Email capture for E2E email tests (E2E-09 now, E2E-07 in M1) (ADR-0017, ADR-0020) |
| GitHub Actions | Adopt | CI within free minutes; path-filtered workflows (api, web, contract, e2e) + daily backup job (ADR-0013, ADR-0018, ADR-0020) |
| Redocly CLI 2 (`npx`, CI only) | Adopt | OpenAPI lint, `recommended-strict` (ADR-0018) |
| Distroless static image (`gcr.io/distroless/static-debian12:nonroot`) | Adopt | API container runtime on Render (ADR-0018) |
| Vercel Hobby | Adopt | Web hosting + `/api` rewrite proxy, personal non-commercial use (ADR-0013) |
| Render Free web service | Adopt | API container, Git-driven Docker deploy, no card (ADR-0013) |
| UptimeRobot free (or equivalent) | Adopt | Keep-alive ping + uptime alerts for the API (ADR-0013) |
| Neon Free | Adopt | Managed PostgreSQL (ADR-0013) |
| Gmail SMTP (app password) | Adopt | Outgoing email in the personal phase (ADR-0013) |
| Sentry (free plan) | Adopt | Error tracking (ADR-0013) |
| Google Cloud Run, Koyeb, Fly.io | Hold | Require a credit card; rejected for the personal phase (ADR-0013) |
| Vercel Go runtime (functions) | Assess | No-card alternative API host if Render Free changes terms (ADR-0013) |
| Transactional email provider (Resend, Brevo, …) | Assess | When a custom domain exists or Gmail limits are reached |
| Kubernetes | Hold | Not justified at this scale |
| Redis | Hold | No need for cache/queue in MVP 1 |
| `ocr-struk` (own repository: Python, FastAPI, RapidOCR `rapidocr-onnxruntime`, CPU) | Trial | Self-hosted OCR for photo entry, called by the API over HTTP; optional locally, faked in tests (ADR-0035) |
