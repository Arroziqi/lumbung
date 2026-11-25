---
name: consistency-review
description: Audit documents, the OpenAPI contract, the database schema, and (when present) code for contradictions, missing traceability, naming drift, and rule violations. Use before finishing any change and when asked to review the specs.
---

# Consistency review

Produce findings, not silent fixes, unless the user asked you to fix them.

## Checks
1. **Hierarchy** — Does anything contradict a higher-ranked artifact (constitution §2)?
2. **Traceability** — Every PRD FR has SRS rows; every Must SRS row maps to a user story
   or a technical test; SRS Appendix A is complete; no dangling IDs.
3. **Glossary** — Terms used match the glossary (code names and UI labels); no synonyms.
4. **Contract ↔ docs** — For each endpoint in `contracts/openapi/openapi.yaml`:
   module tag correct, authorization matches SRS §4, error codes exist in the API
   guidelines catalog, field limits match SRS (lengths, ranges, item count), money is
   integer, quantity is string.
5. **Schema ↔ domain** — Every aggregate field in `docs/04-domain/domain-model.md` exists in
   `docs/05-data/database-schema.md` with the right type and constraint; no cross-schema FK;
   every household-scoped table has `household_id`.
6. **Budget rules** — BR-005..BR-011 (SRS), budget engine §4, ADR-0007, and user stories
   AC-015..AC-017 agree; golden vectors referenced by stories exist.
7. **Architecture** — Module dependency graph has no synchronous cycles; reporting is
   read-only; kernel/platform contain no business rules.
8. **Front matter & versions** — present, status valid, change logs updated.
9. **Code (when present)** — imports respect module boundaries; queries filter by
   `household_id`; no float money; tests named with IDs exist for vectors.

## Mechanical aids
- YAML parse + `$ref` resolution of the contract (e.g. Ruby `YAML.load` or Redocly lint).
- `grep -rn "SRS-\|BR-\|US-\|TV-" docs` to list IDs and compare with definitions.

## Report format
| # | Severity (Blocker/Major/Minor) | Location | Finding | Proposed fix |
End with: what was checked, what was not checked.
