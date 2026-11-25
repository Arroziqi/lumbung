---
name: architecture-decision
description: Propose, record, or supersede an Architecture Decision Record (ADR) and keep the tech radar and architecture docs in sync. Use when choosing or changing technology, module boundaries, data ownership, communication style, security approach, or deviating from an architecture guide.
---

# Architecture decision

## When an ADR is required
- Adding, replacing, or removing a library/tool/infrastructure piece (also update `docs/03-architecture/tech-radar.md`).
- Changing module boundaries, ownership of tables, contracts between modules, event semantics.
- Changing API style, auth, tenancy, money representation, persistence approach.
- Deviating from `backend-architecture.md`, `frontend-architecture.md`, or `cross-cutting-concerns.md`.

## Steps
1. Read `docs/03-architecture/adr/README.md` and ADRs related to the topic. Accepted
   ADRs are never edited in meaning; you supersede them.
2. Copy `docs/03-architecture/adr/0000-template.md` to the next number
   `NNNN-kebab-title.md`. Status `Proposed`.
3. Fill: Context (link requirement IDs, constraints), Decision (specific, normative),
   Options considered (at least 2 real alternatives with pros/cons), Consequences
   (positive, negative, docs to update), Revisit when (observable trigger).
4. Apply constitution A6: justify with a present need, not "might need later". Prefer
   the smallest change that keeps the evolution path (system overview §7) open.
5. If superseding: set old ADR status `Superseded by ADR-NNNN` (only the status line).
6. Update the ADR index, tech radar, and affected architecture docs in the same change.
7. Ask the user (Product Owner) to accept. Only they move status to `Accepted`.

## Quality bar
- A different engineer or model reading only the ADR reaches the same implementation choice.
- No vendor/product names without explaining what capability they provide.
