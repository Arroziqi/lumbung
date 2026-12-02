---
id: GOV-DOC-STANDARDS
title: Documentation Standards
status: Accepted
version: 1.2.0
owner: Product Owner
last_updated: 2026-12-02
---

# Documentation Standards

How documents in this repository are written, identified, versioned, and kept
consistent. Applies to humans and AI agents alike.

## 1. Front matter

Every Markdown document in `docs/` starts with YAML front matter:

```yaml
---
id: PRD-MVP1            # stable, unique, UPPER-KEBAB
title: Product Requirements — MVP 1
status: Draft           # Draft | In Review | Accepted | Living | Superseded | Withdrawn
version: 1.0.0          # semver: MAJOR meaning change, MINOR additions, PATCH wording
owner: Product Owner
last_updated: 2026-11-24
related: [SRS-MVP1, ADR-0007]   # optional
---
```

Status lifecycle: `Draft → In Review → (Accepted | Living) → (Superseded | Withdrawn)`.

| Status | Meaning | How it changes |
| ------ | ------- | -------------- |
| `Accepted` | Approved baseline: product intent, rules, architecture | Reviewed edit with `version` bump and change-log row; meaning changes need Product Owner approval (ADR if structural) |
| `Living` | Approved **starting point** for low-level detail that is expected to evolve during implementation (database schema, API contract, domain model field lists and interfaces) | Updated in the same change as the code that needs it, through the `database-migration` / `api-contract` / `backend-module` skills, with `version` bump and change-log row. No separate approval, as long as it stays consistent with `Accepted` documents. If a Living change would contradict an Accepted document (e.g. a business rule or an ADR), change the Accepted document first. |

Problems found during development are a normal reason to change a `Living` document;
record the reason in its change log so the history explains the design.

## 2. Identifier scheme

| Prefix | Meaning | Defined in | Example |
| ------ | ------- | ---------- | ------- |
| `FR-NN` | Product functional requirement | PRD | `FR-08` |
| `NFR-NN` | Non-functional requirement | PRD | `NFR-02` |
| `SRS-<AREA>-NNN` | System requirement | SRS | `SRS-TRX-009` |
| `BR-NNN` | Business rule | SRS §3 | `BR-006` |
| `US-NNN` | User story | User stories | `US-013` |
| `AC-NNN-N` | Acceptance criterion of a story | User stories | `AC-013-2` |
| `TV-NNN` | Budget-engine golden test vector | Budget engine | `TV-004` |
| `PV-NNN` | Entry-parser test vector | SRS MVP 2 Appendix B | `PV-024` |
| `ADR-NNNN` | Architecture decision | `docs/03-architecture/adr/` | `ADR-0007` |
| `OQ-NN` | Open question | Open questions | `OQ-01` |
| `E-<code>` | API error code | API guidelines | `E-version_conflict` |

Rules:

- IDs are never renumbered or reused. A removed item stays with status `Withdrawn`.
- Lower documents reference upper ones by ID (e.g. a user story lists the `SRS-` IDs
  it satisfies). The SRS appendix holds the traceability matrix.
- Code SHOULD reference IDs in tests, e.g. `TestAllocation_TV004_RolloverAfterOverspend`.

## 3. Writing rules

1. Normative words follow RFC 2119 (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY).
   Use them only for requirements, never decoratively.
2. One requirement per bullet or row. Each must be testable.
3. Prefer tables, numbered rules, and worked examples over long prose.
4. Use the glossary terms exactly (`household`, `transaction`, `item`, `segment`…).
   New terms are added to the glossary in the same change.
5. Dates in examples use ISO 8601 (`2026-11-24`); money in examples is written
   `Rp2.000.000` in UI context and `2000000` in API/DB context.
6. Diagrams use Mermaid in fenced code blocks so they render on GitHub and diff cleanly.
7. Do not duplicate normative content. Define once, link elsewhere. If a summary
   is needed, mark it "summary — normative source: <link>".
8. English for all docs. UI copy examples may be in Bahasa Indonesia.

## 4. Change process

1. Identify every artifact affected (use the reading map in `docs/README.md`).
2. Change the highest-ranked artifact first (constitution §2), then cascade down.
3. Bump `version` and `last_updated`; add a change-log row.
4. Update the traceability matrix if requirement IDs were added or withdrawn.
5. Run the `consistency-review` skill before calling the change done.

## 5. Templates

### 5.1 Requirement row

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-XXX-001 | The system MUST … | Must | FR-04 |

Priority uses MoSCoW: Must, Should, Could, Won't (this release).

### 5.2 User story

```markdown
### US-0NN — <title>
**As a** <role> **I want** <capability> **so that** <benefit>.
Satisfies: SRS-… · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-0NN-1 | … | … | … |
```

### 5.3 ADR

See `docs/03-architecture/adr/0000-template.md`.

### 5.4 Open question

```markdown
### OQ-NN — <question>
- Raised: <date> by <who> · Blocking: Yes/No · Affects: <IDs>
- Options: …
- Recommendation: …
- Resolution: (filled when closed, with link to the change)
```

## 6. Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.0.0 | 2026-11-24 | Initial version. Accepted by the Product Owner on 2026-11-25. |
| 1.1.0 | 2026-11-25 | Added `Living` status for low-level contracts that evolve during development (Product Owner decision). |
| 1.2.0 | 2026-12-02 | Added the `PV-NNN` identifier for entry-parser test vectors (SRS MVP 2). |
