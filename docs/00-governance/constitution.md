---
id: GOV-CONSTITUTION
title: Project Constitution
status: Accepted
version: 1.0.1
owner: Product Owner
last_updated: 2026-11-25
---

# Project Constitution

This constitution holds the non-negotiable principles of the Lumbung project
(formerly "Personal Finance Assistant"). Every document, design, line of code, and AI agent working on
this project MUST follow it. When anything conflicts with this document, this document
wins until it is amended through the process in [§9](#9-amendments).

It is deliberately short. Details live in the documents it points to.

---

## 1. Mission

Help households record, understand, and plan their everyday spending with as little
friction as possible, and grow from a simple expense tracker into a trusted personal
life assistant, one well-founded increment at a time.

## 2. Source-of-truth hierarchy

When two artifacts disagree, the higher one wins and the lower one MUST be fixed.

| Rank | Artifact | Location |
| ---- | -------- | -------- |
| 1 | Constitution | `docs/00-governance/constitution.md` |
| 2 | Accepted ADRs | `docs/03-architecture/adr/` |
| 3 | Product requirements (PRD) | `docs/01-product/` |
| 4 | System requirements, business rules (SRS) and user stories | `docs/02-requirements/` |
| 5 | Domain specifications (domain model, budget engine) | `docs/04-domain/` |
| 6 | Contracts (OpenAPI, database schema) | `contracts/`, `docs/05-data/` |
| 7 | Architecture guides, UX spec, standards, test strategy | `docs/03-…`, `docs/07-…` to `docs/09-…` |
| 8 | Code and tests | `apps/`, `services/` |

If a higher artifact is itself wrong, do not silently diverge from it: amend it first
(ADR, PRD/SRS change, or constitutional amendment), then change the lower artifacts.

## 3. Product principles

- **P1 Frictionless recording.** Recording an expense is the most frequent action and
  MUST stay the fastest path in every channel (web now, chat later).
- **P2 Household-first.** Financial data belongs to a household, never directly to a user.
- **P3 Targets inform, they never restrict.** A budget target is a recommendation.
  The system MUST NOT block, hide, or shame spending above a target.
- **P4 Truth from records.** Every number shown is derived from recorded transactions
  and stored budget snapshots. No figure is computed in a way the user cannot trace.
- **P5 History is immutable in meaning.** Past targets and budget revisions are never
  silently rewritten. Corrections are recorded, not erased.
- **P6 Progressive intelligence.** Deterministic, explainable rules come first. AI is
  added on top of a correct foundation, never as a replacement for it.
- **P7 Indonesian household context.** Default locale `id-ID`, currency IDR, timezone
  `Asia/Jakarta`; built so other locales can be added later.

## 4. Architecture principles

- **A1 Feature-sliced, extraction-ready modules.** Code is organized by business
  capability (bounded context), not by technical layer. Each module owns its domain,
  use cases, adapters, data, migrations and contracts in one folder, so it can be
  extracted into its own service with minimal change. See ADR-0002.
- **A2 Explicit module boundaries.** A module talks to another module only through that
  module's public contract (interfaces, DTOs, events). Never through its internals or
  its tables. No cross-module database joins or foreign keys. See ADR-0005, ADR-0006.
- **A3 Dependencies point inward.** Domain code depends on nothing outside itself.
  Use cases depend on the domain and on ports (interfaces). Adapters (HTTP, database,
  email) depend on use cases. Frameworks stay at the edges.
- **A4 Backend is authoritative.** Totals, subtotals, budget allocations, and
  authorization are decided by the backend. Clients may preview, never decide.
- **A5 Contract-first.** API changes start in `contracts/openapi/openapi.yaml`; schema
  changes start in a migration plus `docs/05-data/database-schema.md`.
- **A6 Evolve, don't pre-build.** Design so the next step is possible; implement only
  the current step. Every new technology or infrastructure piece needs a reason recorded
  in an ADR and a row in the tech radar. "We might need it later" is not a reason.
- **A7 Same names everywhere.** A concept has one name across docs, API, database,
  backend module, and frontend feature (see the glossary).

## 5. Data and money rules

- **D1** Money is stored and computed as integer IDR (`BIGINT` / `int64`). Floating
  point MUST NOT be used for money, anywhere. See ADR-0004.
- **D2** Quantities use exact decimal (`NUMERIC(18,3)`), handled as fixed-point in code.
- **D3** Every household-scoped row carries `household_id`, and every query filters
  by it. Data isolation between households is verified by automated tests.
- **D4** Financial records use soft delete plus audit columns (`created_by`,
  `updated_by`, `deleted_by`, timestamps). See ADR-0012.
- **D5** Multi-record financial writes run in one database transaction.
- **D6** Dates that define reporting periods are calendar dates in the household
  timezone. Instants are stored as `TIMESTAMPTZ` (UTC).

## 6. Quality principles

- **Q1** Financial calculations (money, totals, budget engine) are pure functions with
  table-driven unit tests, including the golden test vectors in
  `docs/04-domain/budget-engine.md`.
- **Q2** Every protected endpoint has an authorization test proving that a member of
  another household is rejected.
- **Q3** Responses are validated against the OpenAPI contract in tests.
- **Q4** A change is not done until its docs, contract, tests, and code agree
  (Definition of Done in `docs/09-engineering/engineering-standards.md`).
- **Q5** Security is default-on: hashed passwords, hashed tokens, parameterized queries,
  least privilege, no secrets in code or logs.

## 7. Documentation principles

- **W1** Docs are the source of truth and live in this repository, versioned with code.
- **W2** Every document has front matter (`id`, `status`, `version`, `last_updated`).
- **W3** Requirements carry stable IDs (`FR-`, `SRS-`, `BR-`, `US-`, `AC-`, `ADR-`).
  IDs are never reused or renumbered; removed items are marked `Withdrawn`.
- **W4** Normative language follows RFC 2119: MUST, MUST NOT, SHOULD, MAY.
- **W5** Write so a new engineer or a different AI model reaches the same conclusion.
  Prefer tables, examples, and explicit rules over prose.
- **W6** Open questions are recorded in `docs/00-governance/open-questions.md`, never
  answered by guessing in code.

See `docs/00-governance/documentation-standards.md`.

## 8. AI agent principles

Any AI agent (any vendor, any model) working in this repository MUST:

1. Read `AGENTS.md` and this constitution before acting.
2. Read the documents relevant to the task before changing anything, following the
   reading map in `docs/README.md`.
3. Use the skill in `.agents/skills/` that matches the task, when one exists.
4. Stay inside the requested scope. Out-of-scope findings go to open questions or are
   reported, not silently fixed.
5. Never invent requirements. If the docs do not answer a question, stop and ask, or
   record an open question with a recommendation.
6. Keep docs, contracts, tests, and code consistent in the same change.
7. Report what was done, what was not done, and what was not verified, plainly.

## 9. Amendments

- Changes to this constitution require an ADR titled "Amend constitution: …" with the
  rationale, an increment of this document's version (MAJOR for removing or redefining
  a principle, MINOR for adding one, PATCH for wording), and explicit approval by the
  Product Owner.
- Lower-rank documents may be changed through normal review, as long as they stay
  consistent with this constitution.

## 10. Amendment log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.0.0 | 2026-11-24 | Initial constitution. Accepted by the Product Owner on 2026-11-25. |
| 1.0.1 | 2026-11-25 | PATCH: product name "Lumbung" (ADR-0015). |
