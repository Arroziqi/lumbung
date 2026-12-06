---
id: DOCS-INDEX
title: Documentation Map
status: Accepted
version: 1.2.0
owner: Product Owner
last_updated: 2026-12-02
---

# Documentation Map

The documents below are the **source of truth** for the product, design, and
development. Rank and conflict rules: [constitution §2](00-governance/constitution.md#2-source-of-truth-hierarchy).

## 1. Status

| Rank | ID | Document | Status | Version |
| ---- | -- | -------- | ------ | ------- |
| 1 | GOV-CONSTITUTION | [Constitution](00-governance/constitution.md) | Accepted | 1.0.1 |
| — | GOV-DOC-STANDARDS | [Documentation standards](00-governance/documentation-standards.md) | Accepted | 1.2.0 |
| — | GOV-OPEN-QUESTIONS | [Open questions](00-governance/open-questions.md) | Accepted | 1.13.0 |
| 2 | ADR-INDEX | [Architecture decisions](03-architecture/adr/README.md) | Accepted | 1.5.0 |
| 3 | PRODUCT-VISION | [Vision and roadmap](01-product/vision-and-roadmap.md) | Accepted | 1.3.0 |
| 3 | PRD-MVP1 | [PRD — MVP 1](01-product/prd-mvp1.md) | Accepted | 1.4.0 |
| 3 | PRD-MVP2 | [PRD — MVP 2](01-product/prd-mvp2.md) | Accepted | 1.2.0 |
| 3 | PRD-MVP3 | [PRD — MVP 3](01-product/prd-mvp3.md) | Accepted | 1.0.0 |
| 3 | GLOSSARY | [Glossary](01-product/glossary.md) | Accepted | 1.6.0 |
| 4 | SRS-MVP1 | [SRS — MVP 1](02-requirements/srs-mvp1.md) | Accepted | 1.6.1 |
| 4 | SRS-MVP2 | [SRS — MVP 2](02-requirements/srs-mvp2.md) | Accepted | 1.3.1 |
| 4 | SRS-MVP3 | [SRS — MVP 3](02-requirements/srs-mvp3.md) | Accepted | 1.0.0 |
| 4 | US-MVP1 | [User stories — MVP 1](02-requirements/user-stories-mvp1.md) | Accepted | 1.4.0 |
| 4 | US-MVP2 | [User stories — MVP 2](02-requirements/user-stories-mvp2.md) | Accepted | 1.1.0 |
| 4 | US-MVP3 | [User stories — MVP 3](02-requirements/user-stories-mvp3.md) | Accepted | 1.0.0 |
| 5 | DOMAIN-MODEL | [Domain model](04-domain/domain-model.md) | Living | 1.4.0 |
| 5 | BUDGET-ENGINE | [Budget engine](04-domain/budget-engine.md) | Accepted | 1.1.0 |
| 6 | API-CONTRACT | [OpenAPI contract](../contracts/openapi/openapi.yaml) | Living | 1.12.0 |
| 6 | DB-SCHEMA | [Database schema](05-data/database-schema.md) | Living | 1.21.0 |
| 7 | ARCH-OVERVIEW | [System overview](03-architecture/system-overview.md) | Accepted | 1.3.0 |
| 7 | ARCH-BACKEND | [Backend architecture](03-architecture/backend-architecture.md) | Accepted | 1.1.1 |
| 7 | ARCH-FRONTEND | [Frontend architecture](03-architecture/frontend-architecture.md) | Accepted | 1.3.0 |
| 7 | ARCH-CROSS-CUTTING | [Cross-cutting concerns](03-architecture/cross-cutting-concerns.md) | Accepted | 1.2.1 |
| 7 | TECH-RADAR | [Tech radar](03-architecture/tech-radar.md) | Accepted | 1.8.0 |
| 7 | API-GUIDELINES | [API guidelines](06-api/api-guidelines.md) | Accepted | 1.5.0 |
| 7 | UX-SPEC | [UX specification](07-design/ux-specification.md) | Accepted | 1.1.1 |
| 7 | UX-SPEC-MVP2 | [UX specification — MVP 2 additions](07-design/ux-specification-mvp2.md) | Accepted | 1.2.1 |
| 7 | UX-SPEC-MVP3 | [UX specification — MVP 3 additions](07-design/ux-specification-mvp3.md) | Accepted | 1.0.0 |
| 7 | DESIGN-SYSTEM | [Design system](07-design/design-system.md) | Accepted | 1.5.0 |
| 7 | DESIGN | [Design tokens + prototype](../design/README.md) | Accepted | 2.2.0 |
| 7 | TEST-STRATEGY | [Testing strategy](08-quality/testing-strategy.md) | Accepted | 1.12.0 |
| 7 | RELEASE-READINESS | [Release readiness](08-quality/release-readiness.md) | Living | 1.0.0 |
| 7 | RELEASE-READINESS-MVP2 | [Release readiness — MVP 2](08-quality/release-readiness-mvp2.md) | Living | 1.0.0 |
| 7 | MANUAL-TESTS | [Manual test scenarios](08-quality/manual-test-scenarios.md) | Living | 1.8.0 |
| 7 | ENG-STANDARDS | [Engineering standards](09-engineering/engineering-standards.md) | Accepted | 1.1.0 |
| 7 | DELIVERY-PLAN | [Delivery plan](09-engineering/delivery-plan.md) | Accepted | 1.15.1 |
| 7 | DELIVERY-PLAN-MVP2 | [Delivery plan — MVP 2](09-engineering/delivery-plan-mvp2.md) | Accepted | 1.20.0 |
| 7 | DELIVERY-PLAN-MVP3 | [Delivery plan — MVP 3](09-engineering/delivery-plan-mvp3.md) | Accepted | 1.3.0 |
| 7 | DEPLOYMENT | [Deployment runbook](09-engineering/deployment.md) | Living | 1.3.0 |

Agent operating manual: [`AGENTS.md`](../AGENTS.md). Skills: [`.agents/skills/`](../.agents/skills/README.md).

Status meanings: [documentation standards §1](00-governance/documentation-standards.md#1-front-matter).
`Living` documents are approved starting points that are refined during development.

## 2. Reading paths

Always first: constitution → this map → glossary.

| Task | Read |
| ---- | ---- |
| Understand the product | Vision → PRD → user stories |
| Change a requirement | PRD → SRS → user stories → (domain/contract/schema affected) |
| Design UI | PRD → user stories → UX spec → design system → `design/README.md` → API contract (data available) |
| Backend feature | SRS (module section + §3 rules + §4 authz) → domain model → backend architecture → API guidelines + contract → DB schema → engineering standards → testing strategy |
| Frontend feature | User stories → UX spec → frontend architecture → API contract → engineering standards |
| Money / budgets / reports | SRS §3 → budget engine → ADR-0004, ADR-0007 |
| Architecture or tech change | System overview → relevant ADRs → tech radar |
| Extract a module into a service | Backend architecture §8 → ADR-0002/0005/0006 → system overview §7 |

## 3. Folder layout

```
docs/
├── 00-governance/     constitution, documentation standards, open questions
├── 01-product/        vision & roadmap, PRD, glossary
├── 02-requirements/   SRS (+ business rules, authz, traceability), user stories
├── 03-architecture/   system overview, backend, frontend, cross-cutting, tech radar, adr/
├── 04-domain/         domain model, budget engine
├── 05-data/           database schema
├── 06-api/            API guidelines   (contract itself: /contracts/openapi)
├── 07-design/         UX specification
├── 08-quality/        testing strategy, manual tests, release readiness
└── 09-engineering/    engineering standards, delivery plan, deployment runbook
```

When MVP 2 starts, its PRD/SRS/stories are added as `prd-mvp2.md`, `srs-mvp2.md`,
`user-stories-mvp2.md`; MVP 1 documents stay as the record of what was built.
