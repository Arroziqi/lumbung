# Lumbung

Lumbung is a household expense tracker with adaptive weekly budgeting, designed to grow into a
conversational personal life assistant (chat recording, financial insights, meal
planning, and more).

**Current phase:** Phase 1, UI/UX design (in progress). The prototype is in [`design/`](design/README.md); run it with `node design/serve.mjs`. No application code yet.

| Start here | |
| ---------- | - |
| Principles | [docs/00-governance/constitution.md](docs/00-governance/constitution.md) |
| Document map | [docs/README.md](docs/README.md) |
| Product requirements | [docs/01-product/prd-mvp1.md](docs/01-product/prd-mvp1.md) |
| API contract | [contracts/openapi/openapi.yaml](contracts/openapi/openapi.yaml) |
| For AI agents | [AGENTS.md](AGENTS.md) |

## Planned stack

Next.js + TypeScript (`apps/web`) · Go modular monolith (`services/api`) · PostgreSQL.
See [system overview](docs/03-architecture/system-overview.md) and
[tech radar](docs/03-architecture/tech-radar.md).
