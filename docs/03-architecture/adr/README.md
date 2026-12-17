---
id: ADR-INDEX
title: Architecture Decision Records
status: Accepted
version: 1.5.0
owner: Tech Lead
last_updated: 2026-12-02
---

# Architecture Decision Records

Decisions that shape structure, technology, or cross-module behavior are recorded as
ADRs (process: ADR-0001, template: `0000-template.md`, skill: `architecture-decision`).

| ADR | Title | Status |
| --- | ----- | ------ |
| [0001](0001-record-architecture-decisions.md) | Record architecture decisions | Accepted |
| [0002](0002-modular-monolith-feature-modules.md) | Modular monolith with feature-sliced, extraction-ready modules | Accepted |
| [0003](0003-household-tenancy.md) | Household as tenancy and ownership boundary | Accepted |
| [0004](0004-money-and-quantity-representation.md) | Money as integer IDR, quantity as fixed-point decimal | Accepted |
| [0005](0005-schema-per-module.md) | Schema per module, no cross-module foreign keys, per-module migrations | Accepted |
| [0006](0006-inter-module-communication.md) | Inter-module communication via contracts and in-process events | Accepted |
| [0007](0007-adaptive-allocation-segments.md) | Adaptive allocation with day-proportional segments and lazy reconciliation | Accepted |
| [0008](0008-api-style-and-contract-first.md) | REST, OpenAPI 3.1 contract-first, household-scoped paths, problem+json | Accepted |
| [0009](0009-authentication-sessions.md) | JWT access tokens with rotating refresh sessions | Accepted |
| [0010](0010-frontend-stack-and-structure.md) | Frontend stack and feature-sliced structure | Accepted |
| [0011](0011-monorepo-layout.md) | Monorepo layout | Accepted |
| [0012](0012-soft-delete-and-audit.md) | Soft delete and audit columns for financial records | Accepted |
| [0013](0013-zero-cost-deployment.md) | Zero-cost deployment for the personal phase | Accepted |
| [0014](0014-design-as-code-prototype.md) | Design as code — tokens and clickable prototype in the repository | Accepted |
| [0015](0015-amend-constitution-product-name.md) | Amend constitution: product name Lumbung | Accepted |
| [0016](0016-profile-photo-storage.md) | Profile photos stored as small images in PostgreSQL | Accepted (server re-encode amended by ADR-0023) |
| [0017](0017-native-local-environment.md) | Native local environment; integration tests on real PostgreSQL without Docker | Accepted |
| [0018](0018-ci-pipeline-and-release-artifacts.md) | CI pipeline, quality tooling, and the API container image | Accepted (rule 7 amended by ADR-0019; workflow table amended by ADR-0020) |
| [0019](0019-render-service-configured-manually.md) | Amend ADR-0018 — Render service configured in the dashboard, not by Blueprint | Accepted |
| [0020](0020-e2e-smoke-workflow.md) | Amend ADR-0018 and ADR-0017 — E2E smoke workflow with Playwright and Mailpit | Accepted (§6 test budget amended by ADR-0021; E2E date by ADR-0022; fake Telegram by ADR-0029) |
| [0021](0021-e2e-per-test-client-ip.md) | Amend ADR-0020 — per-test client IP in the E2E run | Accepted |
| [0022](0022-test-clock-in-test-mode.md) | Amend ADR-0020 — fixed E2E date through a test-only clock (TEST_CLOCK) | Accepted |
| [0023](0023-avatar-webp-reencode.md) | Amend ADR-0016 — pure-Go WebP decode and lossless re-encode for profile photos | Accepted |
| [0024](0024-automated-accessibility-checks.md) | Automated accessibility checks with axe-core in the Playwright suite | Accepted |
| [0025](0025-capture-module.md) | Capture module for entry parsing, drafts, import and chat conversations | Accepted |
| [0026](0026-telegram-channel-adapter.md) | Telegram channel adapter over the Bot API with long polling, standard library only | Accepted |
| [0027](0027-in-process-job-runner.md) | In-process background job runner with PostgreSQL leases | Accepted |
| [0028](0028-xlsx-reading.md) | Read XLSX imports with a minimal standard-library reader (values only) | Accepted |
| [0029](0029-fake-telegram-bot-api-in-test-mode.md) | Amend ADR-0020 — fake Telegram Bot API inside the API in test mode | Accepted |
| [0030](0030-qr-codes-with-qrcode.md) | QR code of the Telegram link drawn in the browser with the qrcode package | Accepted |
| [0031](0031-household-budget-period.md) | Household budget period instead of the calendar month | Accepted |
| [0032](0032-planning-module.md) | New planning module for recipes, meal plans and shopping | Accepted |
| [0033](0033-chat-reminders.md) | Reminders by chat through capture's outbox and job runner | Accepted |
| [0034](0034-rule-based-insights.md) | Rule-based insights and the forecast in reporting | Accepted |
| [0035](0035-photo-entry-with-self-hosted-ocr.md) | Photo entry through a self-hosted OCR service | Accepted |

ADR-0001..0013 were accepted by the Product Owner on 2026-11-25; ADR-0014 on the same day (choice of design approach); ADR-0017, ADR-0018 and ADR-0019 on 2026-11-29; ADR-0020 and ADR-0021 on 2026-11-30; ADR-0022, ADR-0023 and ADR-0024 on 2026-12-01; ADR-0025..ADR-0028 on 2026-12-02; ADR-0029 and ADR-0030 on 2026-12-03 (decided with the M9 plan); ADR-0031..ADR-0034 on 2026-12-06 (MVP 3 planning); ADR-0035 on 2026-12-17 (photo entry). New ADRs start as `Proposed`. An Accepted ADR can be superseded
by a new ADR, never edited in meaning.
