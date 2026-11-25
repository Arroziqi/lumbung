---
name: api-contract
description: Add or change HTTP API endpoints contract-first in contracts/openapi/openapi.yaml following the API guidelines, then cascade to docs, generated types, and tests. Use for any API change.
---

# API contract change

## Read first
`docs/06-api/api-guidelines.md`, ADR-0008, SRS §2 and §4 for the affected module,
`docs/04-domain/domain-model.md` for field names.

## Steps
1. Decide the owning module (tag). Household data → path under `/households/{householdId}`.
2. Edit `contracts/openapi/openapi.yaml`:
   - `operationId` (camelCase verbNoun), `summary`, authorization rule in description.
   - Request schema with limits from the SRS; response schema with all fields `required`
     (nullable via `type: [X, 'null']`).
   - Money `$ref: Money`/`SignedMoney`; quantity `$ref: Quantity`; dates `format: date`.
   - All applicable error responses (401/403/404/409/422/429) using shared `responses`.
   - Examples for non-trivial requests.
3. New error code → add to the catalog in API guidelines §4.1 and frontend i18n keys.
4. Validate: YAML parses, every `$ref` resolves, `operationId`s unique, lint passes.
5. Breaking change? Follow guidelines §9 (new version path) and ask the user first.
6. Cascade: SRS rows (and §4 matrix) · user story ACs · UX spec screens · regenerate
   `apps/web/src/shared/api/schema.d.ts` (when code exists) · contract test and
   authorization test entries.

## Never
- Put tokens or secrets in paths or query strings.
- Return domain internals (e.g. password hashes, token hashes, deleted rows).
- Let the client send authoritative totals.
