---
id: API-GUIDELINES
title: API Design Guidelines
status: Accepted
version: 1.5.0
owner: Tech Lead
last_updated: 2026-12-06
related: [ADR-0008, API-CONTRACT]
---

# API Design Guidelines

The contract lives in [`contracts/openapi/openapi.yaml`](../../contracts/openapi/openapi.yaml)
(id `API-CONTRACT`). These guidelines are how every endpoint is designed. The
`api-contract` skill turns them into a checklist.

## 1. Workflow (contract-first)

1. Change `openapi.yaml` (paths, schemas, examples, error codes).
2. Lint it (Redocly or Spectral in CI) and review.
3. Regenerate frontend types (`openapi-typescript`).
4. Implement backend; contract tests validate real responses against the schema.
5. Update docs that reference the endpoint (SRS, UX spec) in the same change.

## 2. Resources and URLs

| Rule | Example |
| ---- | ------- |
| Base path `/api/v1` | `/api/v1/households/{householdId}/transactions` |
| Household-scoped resources live under the household | `/households/{householdId}/budgets/{period}` |
| Plural nouns, kebab-case for multiword segments | `/reports/weekly` |
| Natural keys when they are the identity | budget by `period` (`2026-11`) |
| Actions that are not CRUD use a sub-resource verb | `/invitations/{id}/resend`, `/invitations/accept`, `/auth/password/reset` |
| No secrets in URLs | invitation tokens go in the request body |
| Path params camelCase in OpenAPI, snake_case in JSON bodies | `householdId` / `category_id` |

Tags in the OpenAPI file = backend module names; every operation belongs to exactly one
module. When a module is extracted, its tagged paths move with it.

## 3. Methods and status codes

| Method | Use | Success |
| ------ | --- | ------- |
| GET | read | 200 |
| POST | create / action | 201 (create), 200 (action with body), 204 |
| PUT | full replace / upsert by natural key | 200 (updated/unchanged), 201 (created) |
| PATCH | partial update (JSON merge semantics; arrays replace) | 200 |
| DELETE | delete / archive / revoke | 204 |

| Status | When | `code` examples |
| ------ | ---- | --------------- |
| 400 | Syntactically valid but unusable input not tied to a field | `invitation_invalid`, `password_reset_invalid` |
| 401 | Not authenticated | `unauthenticated`, `invalid_credentials`, `session_expired` |
| 403 | Authenticated member, insufficient role/ownership | `forbidden`, `invitation_email_mismatch` |
| 404 | Not found **or** not a member of the household | `not_found` |
| 409 | State conflict | `email_taken`, `already_member`, `last_owner`, `category_name_taken`, `category_archived`, `version_conflict`, `invitation_not_pending`, `invitation_limit` |
| 422 | Validation failed | `validation_failed` + `errors[]` |
| 429 | Rate limited | `rate_limited` |
| 500 | Unexpected | `internal_error` (no details) |

## 4. Error format (RFC 9457)

```json
{
  "type": "https://errors.pfa.app/validation_failed",
  "title": "Validation failed",
  "status": 422,
  "detail": "2 fields are invalid",
  "code": "validation_failed",
  "request_id": "0193b6f1-6a0e-7c41-9f63-2a7f1f0a9a10",
  "errors": [
    { "field": "items[0].quantity", "code": "must_be_positive", "message": "quantity must be > 0" },
    { "field": "transaction_date", "code": "date_in_future", "message": "date is after today" }
  ]
}
```

- `code` is stable and machine-readable; the frontend maps it to localized text.
- `detail`/`message` are English for developers; never shown raw to end users.
- Field paths use dot/bracket notation matching the request JSON.

### 4.1 Error code catalog

| Code | HTTP | Meaning |
| ---- | ---- | ------- |
| `validation_failed` | 422 | One or more fields invalid (see `errors[]`) |
| `unauthenticated` | 401 | Missing/invalid/expired access token |
| `invalid_credentials` | 401 | Login failed (generic) |
| `session_expired` | 401 | Refresh token invalid/expired/reused |
| `forbidden` | 403 | Role or ownership rule denies the action; or `X-Requested-With: pfa-web` missing/wrong on `/auth/refresh` and `/auth/logout` |
| `not_found` | 404 | Resource missing or caller not a member |
| `email_taken` | 409 | Registration with existing email |
| `already_member` | 409 | Accepting an invitation to a household you're in |
| `last_owner` | 409 | Operation would leave the household without an owner |
| `invitation_invalid` | 400 | Token unknown, expired, revoked, or used |
| `password_reset_invalid` | 400 | Reset token unknown, expired, used, or superseded |
| `invitation_email_mismatch` | 403 | Email invitation for another address |
| `invitation_not_pending` | 409 | Revoke/resend on a non-pending invitation |
| `invitation_limit` | 409 | The household already has 20 pending invitations (SRS-HH-015) |
| `category_name_taken` | 409 | Duplicate active category name |
| `category_archived` | 409 | Using an archived category |
| `version_conflict` | 409 | Stale `version` on update |
| `rate_limited` | 429 | Too many requests |
| `internal_error` | 500 | Unexpected server error |

Field-level codes (in `errors[].code`): `required`, `too_short`, `too_long`,
`invalid_format`, `must_be_positive`, `out_of_range`, `too_many_decimals`,
`date_in_future`, `date_too_old`, `exactly_one_price_required`, `too_many_items`,
`invalid_timezone`, `period_too_far`, `not_period_start` (a budget period path value that
does not start one of the household's periods, ADR-0031), `not_found` (a referenced resource, e.g.
`category_id`, is not in this household).

Import codes (MVP 2, `startImport`/`getImport` on field `source` or `sheet`,
SRS-IMP-002/003): `too_large`, `too_many_rows`, `too_many_columns`, `unreadable` (not a
readable CSV or XLSX: "Simpan ulang sebagai XLSX atau CSV"), `not_utf8`, `no_rows`,
`out_of_range` (no such sheet). `previewImport` on field `mapping` (SRS-IMP-004):
`invalid_format`, `duplicate_column`, `name_required`, `price_required`. Edits
(SRS-IMP-006): `unknown_row` and `not_supported` on `edits`, `invalid_format` on `fixes`,
`dates_differ` on `joins`. `confirmImport`: `has_issues` on `groups` (blocking issues left,
SRS-DRF-002), `no_rows` on `edits` (everything skipped).

## 5. Data formats

| Type | JSON | Example |
| ---- | ---- | ------- |
| ID | UUID string (v7) | `"0193b6f1-6a0e-7c41-9f63-2a7f1f0a9a10"` |
| Money | integer IDR | `24000` |
| Quantity | decimal string ≤ 3 decimals | `"0.5"` |
| Date | `YYYY-MM-DD` (household tz) | `"2026-11-24"` |
| Instant | RFC 3339 UTC | `"2026-11-24T03:15:00Z"` |
| Period | `YYYY-MM` | `"2026-11"` |
| Percent | number, 1 decimal, nullable | `85.0` |
| Enums | lower snake_case strings | `"week_rollover"` |
| Nullable | explicit `null`, fields always present in responses | `"notes": null` |

## 6. Pagination, filtering, sorting

- Offset pagination: `page` (≥ 1), `page_size` (1–100, default 20); response
  `meta {page, page_size, total_items, total_pages}`.
- Filters are explicit query params (`from`, `to`, `category_id`, `q`). Unknown query
  params are ignored.
- Default sort is documented per endpoint; client-selectable sort is added only when
  needed (`sort=-transaction_date`).

## 7. Concurrency and idempotency

- Mutable aggregates expose `version`; updates send it; mismatch → 409 `version_conflict`.
- PUT is idempotent by definition. `Idempotency-Key` (a client-generated UUID) on POST:
  required by `confirmImport` (BR-024): a repeat with the same key returns the first
  response and records nothing; keys are kept with the import summary (at least 24 h).
  Missing or malformed → 422 on field `Idempotency-Key` (`required`, `invalid_format`).

## 8. Security headers and auth

- `Authorization: Bearer <access_token>` on protected endpoints.
- `/auth/refresh` and `/auth/logout` use the cookie and require
  `X-Requested-With: pfa-web`; without it they answer 403 `forbidden` (CSRF guard).
- The browser reaches the API on the web origin (`/api/v1/*` rewritten to the API
  service, ADR-0013), so no CORS is needed in production. Local development uses the
  same rewrite.
- Every response carries `X-Request-ID`.

## 9. Versioning and deprecation

- Additive changes (new optional fields, new endpoints, new enum values documented as
  extensible) do not change the version. Clients MUST ignore unknown fields.
- Breaking changes require `/api/v2/...` for the affected resources and a migration
  note; old versions get `Deprecation` and `Sunset` headers.
- `info.version` in the contract follows semver.

## 10. Endpoint checklist

- [ ] Correct module tag; path under `/households/{householdId}` if household data.
- [ ] Request and response schemas with examples; `required` lists complete.
- [ ] All error responses listed (401/403/404/409/422 as applicable).
- [ ] Authorization rule documented in summary/description and SRS §4.
- [ ] Money as integer, quantity as string, dates as `date`.
- [ ] Contract test + authorization test planned.
