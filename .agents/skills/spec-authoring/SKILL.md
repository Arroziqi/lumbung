---
name: spec-authoring
description: Write or update project documentation (PRD, SRS, user stories, domain specs, architecture guides, UX spec, glossary) so it stays the consistent source of truth. Use for any change under docs/.
---

# Spec authoring

## Before writing
1. Read `docs/00-governance/constitution.md` and `docs/00-governance/documentation-standards.md`.
2. Find every artifact the change touches with the reading map in `docs/README.md`.
   Start from the highest-ranked one (constitution §2).
3. Read the glossary; reuse its terms exactly.

## Writing rules
- Front matter on every doc (`id`, `title`, `status`, `version`, `owner`, `last_updated`).
- One testable requirement per row/bullet; RFC 2119 words only for requirements.
- New requirement → next free ID in its series. Never renumber or reuse IDs; removed
  items become `Withdrawn` with a reason.
- Define a rule once; elsewhere link to it and label summaries "summary — normative source: …".
- Prefer tables, numbered rules, Given/When/Then, and worked examples with real numbers.
- Money examples: `Rp2.000.000` in UI text, `2000000` in API/DB text.
- Mermaid for diagrams.
- Never invent product decisions. If the docs don't answer it, add an `OQ-NN` to
  `docs/00-governance/open-questions.md` with options and a recommendation, and tell the user.

## Cascade checklist
- [ ] PRD changed → SRS rows, traceability matrix, user stories updated.
- [ ] SRS/business rule changed → budget engine / domain model / contract / schema / tests listed.
- [ ] New term → glossary row (code name, UI label, definition, module).
- [ ] Version bumped (MAJOR meaning change, MINOR addition, PATCH wording) + change-log row.
- [ ] `docs/README.md` status table updated if a document's status changed.
- [ ] Run the `consistency-review` skill on the touched set.

## Output
Summarize: files changed, IDs added/changed/withdrawn, open questions raised.
