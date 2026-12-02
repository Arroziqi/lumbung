---
id: ARCH-OVERVIEW
title: System Architecture Overview
status: Accepted
version: 1.3.0
owner: Tech Lead
last_updated: 2026-12-02
related: [ADR-0002, ADR-0005, ADR-0006, ADR-0011, ARCH-BACKEND, ARCH-FRONTEND]
---

# System Architecture Overview

High-level view (C4 levels 1–2), the module map, and how the system evolves from a
modular monolith to services when — and only when — there is a reason.

## 1. Architectural drivers

| Driver | Consequence |
| ------ | ----------- |
| Product grows MVP by MVP (chat, AI, workspace) | Capability-based modules with stable contracts; new capabilities are new modules. |
| Small team, early stage | One deployable backend (modular monolith), one database, minimal infrastructure. |
| Future extraction of services | Module = folder with its own domain, adapters, migrations, DB schema, contract (ADR-0002/0005). |
| Financial correctness | Pure domain functions, integer money, backend authority, golden test vectors. |
| Shared household data | Household tenancy enforced in every layer (ADR-0003). |

## 2. Context (C4 level 1)

```mermaid
flowchart TB
  member["Household member<br/>(Owner / Member)"]
  system["Lumbung"]
  email["Email provider<br/>(SMTP / transactional API)"]
  telegram["Telegram Bot API<br/>(MVP 2)"]
  whatsapp["WhatsApp<br/>(MVP 2.x, after deployment)"]
  member -->|records & reviews spending| system
  member -->|chats| telegram
  system -->|invitation emails| email
  system -->|long polling, replies| telegram
  whatsapp -. future channel .-> system
```

## 3. Containers (C4 level 2)

```mermaid
flowchart LR
  subgraph Client
    web["Web app<br/>Next.js (apps/web)<br/>UI, forms, previews"]
  end
  subgraph Backend
    api["API<br/>Go modular monolith (services/api)<br/>REST /api/v1"]
  end
  db[("PostgreSQL<br/>schema per module")]
  mail["Email provider"]
  tg["Telegram Bot API"]
  web -->|HTTPS JSON<br/>Bearer access token<br/>refresh cookie| api
  api --> db
  api --> mail
  api -->|getUpdates / sendMessage<br/>(ADR-0026)| tg
```

| Container | Responsibility | Scales by |
| --------- | -------------- | --------- |
| Web app | Rendering, routing, forms, client validation, server-state cache, previews of totals | Stateless; CDN/edge or Node instances |
| API | Authentication, authorization, business rules, calculations, persistence, email dispatch | Stateless; horizontal instances behind a load balancer |
| PostgreSQL | Durable storage; one schema per module | Vertical first; read replicas for reporting later |

## 4. Module map

```mermaid
flowchart TB
  subgraph API [services/api]
    identity
    household
    ledger
    budgeting
    reporting
    notification
    capture
    kernel[["kernel<br/>(money, calendar, ids, errors)"]]
    platform[["platform<br/>(http, db, auth verify, events, config, logging)"]]
  end
  household -- "UserDirectory" --> identity
  identity -- "Peers (profile photos, ADR-0023)" --> household
  household -. "HouseholdCreated event (sync)" .-> ledger
  household -. "InvitationCreated event" .-> notification
  identity -. "PasswordResetRequested event" .-> notification
  platform -- "MembershipReader (auth middleware)" --> household
  budgeting -- "SpendingReader" --> ledger
  ledger -. "Transaction* events" .-> budgeting
  reporting -- "SpendingReader / CategoryReader" --> ledger
  reporting -- "AllocationReader / BudgetReader" --> budgeting
  capture -- "TransactionWriter / HistoryReader" --> ledger
  capture -- "household of a user, membership" --> household
  capture -- "user names" --> identity
  capture -- "dashboard, weekly figures" --> reporting
```

Solid arrows mean "depends on the public contract of". Dotted arrows mean "publishes
events consumed by". The membership middleware is wired at composition time with the
household contract and hands every module an `Actor` (kernel type), so feature modules
never call `household` for authorization themselves.
Dependency rules:

1. No cycles in synchronous (contract) dependencies. Reverse needs use events.
2. `reporting` is read-only and depends on others; only `capture` (chat questions and
   the weekly recap, ADR-0025) depends on `reporting`, and nothing depends on `capture`.
3. `kernel` contains only pure, business-agnostic primitives and MUST NOT import
   anything else in the repo. `platform` contains technical infrastructure and MUST
   NOT import modules, except that the composition root (`internal/bootstrap`) injects
   module contracts into platform middleware through interfaces defined in `platform`.

| Module | Owns (data) | Publishes | Consumes |
| ------ | ----------- | --------- | -------- |
| identity | `identity.users`, `identity.sessions`, `identity.password_resets` | `UserRegistered`, `PasswordResetRequested` | — |
| household | `household.households`, `.members`, `.invitations` | `HouseholdCreated`, `MemberJoined`, `MemberRemoved`, `InvitationCreated` | identity contract |
| ledger | `ledger.categories`, `.transactions`, `.transaction_items` | `TransactionRecorded`, `TransactionChanged`, `TransactionDeleted` | `HouseholdCreated` (seed categories) |
| budgeting | `budgeting.monthly_budgets`, `.monthly_budget_revisions`, `.weekly_allocations`, `.weekly_allocation_revisions` | `MonthlyBudgetChanged`, `AllocationsRebalanced` | ledger contract + events; household contract (`HouseholdDirectory`: timezone) |
| reporting | none (composes reads) | — | ledger, budgeting, household contracts |
| notification | none in MVP 1 | — | `InvitationCreated`, `PasswordResetRequested` |
| capture (MVP 2) | `capture.channel_links`, link codes, update log, outbox, drafts, imports, recap state | — | ledger, household, identity, reporting contracts |

> Category seeding: ledger subscribes to `household.HouseholdCreated` synchronously
> within the same transaction boundary (in-process, see ADR-0006 §"Synchronous
> handlers"), so a household is never visible without categories.

## 5. Request flow example — record an expense

```mermaid
sequenceDiagram
  autonumber
  participant W as Web
  participant H as ledger HTTP adapter
  participant M as platform auth + membership middleware
  participant U as ledger RecordTransaction use case
  participant R as ledger Postgres repo
  participant B as Event bus (in-process)
  participant G as budgeting handler
  W->>H: POST /households/{hid}/transactions
  H->>M: verify JWT, resolve membership (household MembershipReader)
  M-->>H: Actor{userID, householdID, role}
  H->>U: RecordTransaction(cmd)
  U->>U: validate, compute subtotals/total (domain)
  U->>R: save transaction + items (one DB tx)
  R-->>U: ok
  U->>B: publish TransactionRecorded (after commit)
  B->>G: handle (backdated? → rebalance future segments)
  U-->>H: Transaction
  H-->>W: 201 Transaction
```

## 6. Deployment (MVP 1)

Zero-cost personal phase (ADR-0013):

```mermaid
flowchart LR
  user((Browser)) -->|"https://&lt;project&gt;.vercel.app"| web["Vercel Hobby<br/>Next.js<br/>rewrite /api/v1/* →"]
  web -->|HTTPS| api["Render Free<br/>Go API container<br/>1 instance"]
  ping["Uptime monitor<br/>GET /healthz every 10 min"] -.-> api
  api --> pg[("Neon Free<br/>PostgreSQL")]
  api --> smtp["Gmail SMTP<br/>(app password)"]
  api -.-> sentry["Sentry free"]
  web -.-> sentry
```

- The browser only talks to the web origin. `/api/v1/*` is proxied to Render, so the
  refresh cookie is first-party (ADR-0009) and no CORS is needed.
- No credit card is registered on any provider.
- A free uptime monitor keeps the API awake, since Render Free otherwise needs about
  1 minute to wake after 15 minutes idle.
- Neon still suspends when idle. The first query after idle pays a short resume
  (about a second at most).
- Local development: native PostgreSQL and Mailpit (E2E email tests), no Docker needed (ADR-0017, ADR-0020); Next.js dev server
  with the same rewrite to `localhost:8080`.
- Upgrade path (paid, when needed): custom domain, always-on instance, paid database
  tier — ADR-0013 "Revisit when".

## 7. Evolution path

| Stage | Trigger | Change |
| ----- | ------- | ------ |
| S0 (now) | — | Modular monolith, in-process events, one DB with schema per module. |
| S1 | Need for reliable async work (chat replies, notifications, scheduled rollovers) | Transactional outbox per module + background worker process (same codebase, `cmd/worker`). **MVP 2 first step:** a module-local outbox for chat replies (ADR-0025) and an in-process job runner (ADR-0027); the separate worker process waits until load or hosting needs it. |
| S2 | A module has different scaling/release needs (e.g. chat gateway in MVP 2) | Extract that module into a service using the extraction playbook (backend architecture §8). Contract callers switch to a remote adapter. Events go through a broker. |
| S3 | Reporting load grows | Reporting gets its own read model (projections) fed by events; optional read replica. |

Each stage requires an ADR stating the trigger was observed.

## 8. Quality attribute scenarios

| Attribute | Scenario | Response |
| --------- | -------- | -------- |
| Correctness | Owner changes budget while a member records an expense | Row lock on monthly budget serializes rebalances; ledger write is independent; final state equals sequential execution. |
| Security | Member of household A requests a transaction ID of household B | Membership middleware rejects (404); repository also filters by `household_id`. |
| Modifiability | Add `income` in MVP 3 | Extend `ledger` `type` enum and reports; no other module's domain changes. |
| Extractability | Move `notification` to a service | Replace in-process subscriber with broker consumer; no change in `household`. |
| Availability | Email provider down | Invitation still created; failure logged; owner can resend. |
