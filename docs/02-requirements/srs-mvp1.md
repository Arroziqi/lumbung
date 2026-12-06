---
id: SRS-MVP1
title: Software Requirements Specification — MVP 1
status: Accepted
version: 1.6.1
owner: Tech Lead
last_updated: 2026-12-06
related: [PRD-MVP1, US-MVP1, DOMAIN-MODEL, BUDGET-ENGINE, API-CONTRACT]
---

# Software Requirements Specification — MVP 1

## 1. Introduction

### 1.1 Purpose
Engineering contract between the PRD and implementation: what the system MUST do,
the business rules it enforces, and how correctness is judged.

### 1.2 System context

```mermaid
flowchart LR
  U[Household member<br/>browser] -->|HTTPS| W[Web app<br/>Next.js]
  W -->|REST /api/v1| A[API<br/>Go modular monolith]
  A --> D[(PostgreSQL)]
  A -->|SMTP / provider API| E[Email provider]
```

The web app MUST NOT be the authority for totals, allocations, or authorization.

### 1.3 Terms
See [glossary](../01-product/glossary.md).

### 1.4 Conventions
Priority: Must / Should / Could. "Source" links to PRD functional requirement.

---

## 2. System requirements

### 2.1 Identity and authentication (module: identity)

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-AUTH-001 | The system MUST let a visitor register with email, password, full name. | Must | FR-01 |
| SRS-AUTH-002 | Email MUST be unique case-insensitively and stored trimmed; comparison uses lower-case. | Must | FR-01 |
| SRS-AUTH-003 | Passwords MUST be 8–128 characters and hashed with Argon2id (parameters in cross-cutting doc). | Must | NFR-03 |
| SRS-AUTH-004 | Login MUST return a short-lived access token (JWT, 15 min) and set a rotating refresh token (30 days) in a `Secure; HttpOnly; SameSite=Lax` cookie scoped to `/api/v1/auth`. | Must | FR-01 |
| SRS-AUTH-005 | Refresh tokens MUST be stored only as SHA-256 hashes, rotated on every use; reuse of a rotated token MUST revoke the whole session family. | Must | NFR-03 |
| SRS-AUTH-006 | Logout MUST revoke the current session. | Must | FR-01 |
| SRS-AUTH-007 | Login failures MUST return a generic error (no user enumeration) and be rate-limited per IP and per email. | Must | NFR-03 |
| SRS-AUTH-008 | Protected endpoints MUST reject missing/invalid/expired access tokens with 401. | Must | NFR-03 |
| SRS-AUTH-009 | A visitor MUST be able to request a password reset by email. The response MUST be identical (202) whether or not the email is registered, and MUST be rate-limited (3/hour per email, 10/hour per IP). | Must | FR-01 |
| SRS-AUTH-010 | Reset tokens MUST be 32 random bytes (base64url), stored only as SHA-256 hashes, valid 60 minutes, single-use. Issuing a new token MUST invalidate the user's earlier unused tokens. | Must | FR-01 |
| SRS-AUTH-011 | Resetting with a valid token MUST set a new password (same rules as SRS-AUTH-003), mark the token used, and revoke all sessions of the user, in one database transaction. Invalid/expired/used tokens fail with `password_reset_invalid`. | Must | FR-01 |
| SRS-AUTH-012 | The reset link MUST have the form `{WEB_BASE_URL}/reset-password#t=<token>` (token in the URL fragment) and the plaintext token MUST never be logged or persisted. | Must | NFR-03 |
| SRS-PRF-001 | Users MUST be able to view and update their full name (2–150 chars). Email changes are out of scope in MVP 1. | Must | FR-01 |
| SRS-PRF-002 | Users MAY upload a profile photo. The web client MUST accept JPEG/PNG/WebP ≤ 5 MB, center-crop to square and resize to 256×256 WebP before upload. | Should | FR-01 |
| SRS-PRF-003 | The API MUST accept only `image/webp` exactly 256×256 and ≤ 200 KB, re-encode it (stripping metadata), store it per ADR-0016, and allow removal. | Should | FR-01 |
| SRS-PRF-004 | A user's photo MUST be readable only by that user and by members of a household they share; otherwise 404. Responses carry `ETag` and private caching. Without a photo, clients show initials. | Should | FR-01 |

### 2.2 Household (module: household)

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-HH-001 | An authenticated user MUST be able to create a household (name 2–150 chars, IANA timezone, default `Asia/Jakarta`). | Must | FR-02 |
| SRS-HH-002 | The creator MUST become an `owner` in the same database transaction. | Must | FR-02 |
| SRS-HH-003 | Creating a household MUST create the default categories (via ledger contract, see ADR-0006). | Must | FR-07 |
| SRS-HH-004 | Roles are `owner` and `member`; a household MAY have several owners and MUST always have ≥ 1. | Must | FR-02 |
| SRS-HH-005 | Owners MUST be able to change a member's role and remove members; members MUST be able to leave. Removing/demoting/leaving that would leave zero owners MUST fail with `last_owner`. | Must | FR-02 |
| SRS-HH-006 | Owners MUST be able to create link invitations (no email) and email invitations. Both use one `invitation` record with `kind`. | Must | FR-03 |
| SRS-HH-007 | Invitation tokens MUST be 32 random bytes (base64url), returned once, stored as SHA-256 hash. | Must | FR-03 |
| SRS-HH-008 | Invitations MUST expire (default 72 h, range 1–168 h), be single-use, and be revocable. | Must | FR-03 |
| SRS-HH-009 | Email invitations MUST only be accepted by a user whose email matches (case-insensitive). | Must | FR-03 |
| SRS-HH-010 | Accepting MUST fail with `already_member` if the user is an active member. | Must | FR-03 |
| SRS-HH-011 | The system MUST send the invitation email after the invitation is committed; email failure MUST NOT roll back the invitation and MUST be logged. Owner MAY resend. | Must | FR-03 |
| SRS-HH-012 | A preview endpoint MUST show household name and inviter name for a valid token, without joining. | Should | FR-03 |
| SRS-HH-013 | Every household-scoped endpoint MUST verify active membership of the caller and return 404 `not_found` (not 403) for households the caller is not a member of. | Must | NFR-03 |
| SRS-HH-014 | Owners MUST be able to update household name and timezone. Timezone change applies to future calculations; frozen targets are not recomputed. | Must | FR-02 |
| SRS-HH-015 | A household MUST NOT have more than 20 pending, unexpired invitations (both kinds); creating another MUST fail with 409 `invitation_limit` (OQ-10). | Must | FR-03 |
| SRS-HH-016 | Resend MUST issue a new token (the old one stops working), set the expiry to 72 h from now, and re-send the email for the `email` kind; it MUST be limited to 3 per hour per invitation (429 `rate_limited`, OQ-10). | Must | FR-03 |

### 2.3 Ledger (module: ledger)

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-TRX-001 | The system MUST support quick entry (one item) and detailed entry (1–100 items); both create the same `transaction` entity through the same use case. | Must | FR-05 |
| SRS-TRX-002 | A transaction MUST have: category (active, same household), transaction date, ≥ 1 item; MAY have description (≤ 255) and notes (≤ 2000). | Must | FR-05 |
| SRS-TRX-003 | Transaction date MUST NOT be after today in the household timezone, and MUST NOT be before 2000-01-01. | Must | D-11 |
| SRS-TRX-004 | Each item MUST have name (1–200), quantity (> 0, ≤ 1,000,000, max 3 decimals), unit (1–30, default `pcs`), and exactly one of `unit_price` or `line_total` (integer IDR, 0–1,000,000,000). The item subtotal (BR-002) MUST be at most 1,000,000,000 (`out_of_range` on `unit_price`), so a transaction total is at most 100,000,000,000 (OQ-14). | Must | FR-05, D-10 |
| SRS-TRX-005 | The backend MUST compute item subtotals and the transaction total per BR-002; client-supplied totals MUST be ignored. | Must | FR-05 |
| SRS-TRX-006 | Create/update of a transaction and its items MUST be atomic. | Must | NFR-02 |
| SRS-TRX-007 | Update MUST use optimistic concurrency: the request carries `version`; mismatch returns 409 `version_conflict`. | Must | NFR-02 |
| SRS-TRX-008 | When `items` is present in an update, it MUST replace the full item list. | Must | FR-05 |
| SRS-TRX-009 | Delete MUST be a soft delete recording `deleted_at` and `deleted_by`. Deleted transactions are excluded from all reads and calculations. | Must | FR-05 |
| SRS-TRX-010 | Authorization: members manage their own transactions; owners manage all (see §4). | Must | FR-05 |
| SRS-TRX-011 | List MUST support `from`, `to`, `category_id`, `q` (description or item name, case-insensitive substring), pagination (`page`, `page_size` ≤ 100), sort newest `transaction_date` then `created_at`. | Must | FR-06 |
| SRS-TRX-012 | Every transaction MUST store `created_by`, `updated_by`, `source` (`web` in MVP 1), and `type` (`expense` in MVP 1). | Must | FR-05 |
| SRS-TRX-013 | After commit, ledger MUST publish `ledger.TransactionRecorded/Changed/Deleted` events carrying household, old/new dates and amounts. | Must | FR-09 |
| SRS-TRX-014 | The system MUST provide entry suggestions per household: up to 10 item names ordered by prefix match, then frequency, then recency (last 180 days), each with its most frequent category and up to 3 most frequent line totals; filtered by a case-insensitive `q`. | Should | FR-05 |
| SRS-CAT-001 | Each household MUST have its own categories; default set per PRD FR-07. | Must | FR-07 |
| SRS-CAT-002 | Owners MUST be able to create, update (name, icon, color, sort order) and archive categories. | Must | FR-07 |
| SRS-CAT-003 | Active category names MUST be unique per household case-insensitively. | Must | FR-07 |
| SRS-CAT-004 | Archived categories MUST still resolve on existing transactions and MUST be rejected for new transactions or category changes (`category_archived`). | Must | FR-07 |
| SRS-CAT-005 | Categories MUST NOT be hard-deleted. | Must | FR-07 |

### 2.4 Budgeting (module: budgeting)

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-BUD-001 | A household MUST have at most one monthly budget per period (`YYYY-MM`). | Must | FR-08 |
| SRS-BUD-002 | Owners MUST be able to set a budget for any period up to 12 months ahead (upsert). Amount: integer IDR 0–1,000,000,000,000. | Must | FR-08 |
| SRS-BUD-003 | Each create/change MUST append an immutable revision (number, amount, reason ≤ 500, changed_by, time). Setting the same amount MUST NOT create a revision. | Must | FR-08 |
| SRS-BUD-004 | Creating a budget MUST materialize all segments of the period and assign initial targets per BR-006. | Must | FR-09 |
| SRS-BUD-005 | Changing a budget MUST recalculate only `planned` segments per BR-007; `closed` and `current` targets MUST NOT change. | Must | D-07 |
| SRS-BUD-006 | When a segment becomes `current`, targets MUST be rebalanced per BR-008 (rollover). | Must | FR-09 |
| SRS-BUD-007 | A ledger change dated before the current segment of the current period MUST rebalance `planned` segments per BR-007 with reason `transaction_correction`. | Must | FR-09 |
| SRS-BUD-008 | Every target change MUST append an immutable allocation revision with reason. | Must | FR-11 |
| SRS-BUD-009 | Targets MUST be non-negative integers, or `NULL` for untracked segments. | Must | FR-09 |
| SRS-BUD-010 | Allocation state MUST be reconciled idempotently and concurrency-safely (row lock per monthly budget) before any budget read or write (ADR-0007). | Must | FR-09 |
| SRS-BUD-011 | Budget exceedance MUST NOT block any ledger operation. | Must | P3 |

### 2.5 Reporting (module: reporting)

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-RPT-001 | Dashboard MUST return the payload defined in the OpenAPI `Dashboard` schema for an as-of date (default today, household tz). | Must | FR-04 |
| SRS-RPT-002 | Weekly report MUST return per week: `week_start`, `week_end`, `target` (sum of non-null segment targets, or null if all null), `actual`, `difference = target − actual`, `status`, `segments[]`, `has_untracked_segments`. Range ≤ 26 weeks. | Must | FR-10 |
| SRS-RPT-003 | Monthly report MUST return budget, actual, remaining, utilization, category breakdown, weekly breakdown, top 10 items by spend. | Must | FR-10 |
| SRS-RPT-004 | Week-over-week change MUST be `amount = current − previous` and `percent = amount ÷ previous × 100` rounded to 1 decimal, `null` when previous = 0. | Must | FR-10 |
| SRS-RPT-005 | Category breakdown percentages MUST be of the period actual, 1 decimal; categories with zero spend MUST be omitted. | Must | FR-10 |
| SRS-RPT-006 | Reports MUST exclude soft-deleted transactions and use household timezone for "today". | Must | FR-10 |
| SRS-RPT-007 | Reporting MUST read data only through ledger and budgeting public contracts (no direct table access). | Must | NFR-04 |
| SRS-RPT-008 | Dashboard MUST include the month's pace: for each day up to the as-of date the cumulative actual, for every day the planned cumulative `round_half_up(budget × day ÷ days_in_month)` (null without budget), and `difference = cumulative actual − planned` at the as-of date. | Must | FR-04 |

### 2.6 Notification (module: notification)

| ID | Requirement | Priority | Source |
| -- | ----------- | -------- | ------ |
| SRS-NTF-001 | The system MUST send invitation emails through a `Mailer` port with SMTP (local: Mailpit) and provider adapters. | Must | FR-03 |
| SRS-NTF-002 | Email templates MUST be in Bahasa Indonesia and contain no secrets other than the invitation or reset link. | Must | FR-03 |
| SRS-NTF-003 | The system MUST send the password reset email after the reset token is committed, via the same `Mailer` port; failures are logged without the link. | Must | FR-01 |

---

## 3. Business rules

### BR-001 Household scope
Every financial entity has a `household_id`. Access requires active membership.
Cross-household references (e.g. a category of household A on a transaction of
household B) MUST be impossible.

### BR-002 Item and transaction amounts
For each item with quantity `q` (exact, 3 decimals):
- If price basis is `unit` with `unit_price p`: `subtotal = round_half_up(q × p)`.
- If price basis is `total` with `line_total t`: `subtotal = t` and
  `unit_price = round_half_up(t ÷ q)` (informational only).

`total_amount = Σ subtotal`. All results are integer IDR.
Reference implementation: quantity as milli-units `qm = q × 1000` (int64);
`round_half_up(q × p) = (qm × p + 500) / 1000` (integer division, non-negative values);
`round_half_up(t ÷ q) = (t × 1000 × 2 + qm) / (2 × qm)`.
Limits in SRS-TRX-004 guarantee no int64 overflow, and keep every stored amount
(subtotal ≤ 10^9, total ≤ 10^11, derived unit price ≤ 10^12) below 2^53, so the web
app reads them exactly (OQ-14). The intermediate q × p can reach 10^18: compute it
in int64 (Go) or BigInt (TypeScript).

Examples:

| Input | Subtotal | Stored unit price |
| ----- | -------- | ----------------- |
| ayam, q 0.5 kg, line_total 24000 | 24000 | 48000 |
| telur, q 1 kg, unit_price 28000 | 28000 | 28000 |
| bawang, q 0.25 kg, unit_price 35000 | 8750 | 35000 |
| tempe, q 3 pcs, line_total 10000 | 10000 | 3333 |
| cabai, q 0.125 kg, unit_price 60004 | 7501 (7500.5 → 7501) | 60004 |

### BR-003 Transaction validation
See SRS-TRX-002..004. Unknown fields are ignored; `subtotal`/`total_amount` in requests
are rejected as `validation_failed` only if they are the sole price field.

### BR-004 Actual spending
`actual(household, from, to) = Σ total_amount` of transactions with `type = expense`,
`deleted_at IS NULL`, `from ≤ transaction_date ≤ to`.

### BR-005 Periods
- Period = calendar month `[first day, last day]`.
- Week = Monday..Sunday, identified by Monday.
- Segment = week ∩ period. Months have 4–6 segments.
- "Today" = current date in the household timezone.
- Segment status: `closed` if `segment_end < today`; `current` if it contains today;
  `planned` if `segment_start > today`.

### BR-006 Initial allocation (budget created)
Let `today` be in relation to the period:
- **Future period:** distribute `amount` over all segments.
- **Current period:** segments ending before the current segment's start are
  `untracked` (`target = NULL`). `allocatable = amount − actual(period_start,
  current.start − 1)`; distribute over the current and planned segments.
- **Past period:** all segments `closed` and `untracked`.

### BR-007 Future rebalance (budget changed or past correction)
Applies only to the current period (future period: redistribute all segments; past
period: no change).
`reserve = max(current.target, actual(current.start, today))`
`allocatable = amount − actual(period_start, current.start − 1) − reserve`
Distribute over `planned` segments. Current and closed targets do not change.

### BR-008 Rollover (segment becomes current)
`allocatable = amount − actual(period_start, current.start − 1)`; distribute over the
current and planned segments. The previous segment becomes `closed`; its target freezes.

### BR-009 Distribution
`distribute(allocatable, segments)`:
1. If `allocatable ≤ 0` → every target is 0.
2. `D = Σ days(s)`; `base_s = floor(allocatable × days_s ÷ D)`;
   `rem_s = (allocatable × days_s) mod D`.
3. `leftover = allocatable − Σ base_s`; add 1 to the `leftover` segments with the
   largest `rem_s`, ties broken by earlier `segment_start`.
4. Σ targets MUST equal `allocatable`.

### BR-010 Budget exceedance
Informational only; never blocks; displayed as negative remaining or "over target".

### BR-011 Historical integrity
`closed` targets and all revisions are immutable. Corrections change actuals, never
frozen targets. Changing household timezone does not recompute frozen targets.

### BR-012 Invitation validity
Valid iff exists, `status = pending`, `expires_at > now`, and (for `email` kind)
the accepting user's email matches. Expired invitations are reported as
`invitation_invalid` regardless of the stored status (status is updated lazily).

### BR-013 Last owner
Any operation leaving a household with zero active owners MUST fail (`last_owner`).
Enforced in one database transaction with `SELECT … FOR UPDATE` on the household's
owner rows.

---

## 4. Authorization matrix

| Operation | Owner | Member | Non-member |
| --------- | :---: | :----: | :--------: |
| Read household, members, categories, transactions, budgets, reports | ✓ | ✓ | 404 |
| Create transaction | ✓ | ✓ | 404 |
| Update/delete own transaction | ✓ | ✓ | 404 |
| Update/delete others' transaction | ✓ | 403 | 404 |
| Put monthly budget | ✓ | 403 | 404 |
| Create/update/archive category | ✓ | 403 | 404 |
| List/create/revoke invitations | ✓ | 403 | 404 |
| Change role / remove member | ✓ | 403 | 404 |
| Leave household (self) | ✓* | ✓ | 404 |
| Update household settings | ✓ | 403 | 404 |

\* subject to BR-013.

---

## 5. Data requirements

| Aspect | Rule |
| ------ | ---- |
| Money | `BIGINT` integer IDR; Go `int64` wrapped in `money.IDR`; JSON integer. |
| Quantity | `NUMERIC(18,3)`; Go fixed-point milli-units; JSON string `"0.5"` (avoids float). |
| Dates | `DATE`; JSON `YYYY-MM-DD`. |
| Instants | `TIMESTAMPTZ` UTC; JSON RFC 3339. |
| IDs | UUID v7 generated by the backend (time-ordered). |
| Period | `YYYY-MM` string in API; `period_year`, `period_month` in DB. MVP 3 (ADR-0031): the start date `YYYY-MM-DD` or `YYYY-MM` for start day 1; `period_start`, `period_end` in DB. |

Full schema: [database schema](../05-data/database-schema.md).

## 6. Interface requirements

- REST over HTTPS, JSON, base `/api/v1`, contract `contracts/openapi/openapi.yaml`.
- Errors: `application/problem+json` with `code`, `request_id`, optional `errors[]`.
- Guidelines: [API guidelines](../06-api/api-guidelines.md).

## 7. Quality requirements

Summary — normative sources: PRD §5 (NFR), constitution §6,
[testing strategy](../08-quality/testing-strategy.md),
[cross-cutting concerns](../03-architecture/cross-cutting-concerns.md).

## 8. Release criteria

1. All `Must` requirements implemented and covered by tests listed in the traceability matrix.
2. All golden test vectors TV-001..TV-012 pass.
3. Authorization suite: every household-scoped endpoint rejects non-members and
   enforces role rules.
4. Contract tests pass for every endpoint.
5. E2E suites E2E-01..E2E-09 pass on mobile (390×844) and desktop (1440×900).
6. No open `Blocking` open question.

---

## Appendix A. Traceability matrix

| PRD | SRS | Business rules | Stories |
| --- | --- | -------------- | ------- |
| FR-01 | SRS-AUTH-001..012, SRS-PRF-001..004, SRS-NTF-003 | — | US-001, US-002, US-022, US-023 |
| FR-02 | SRS-HH-001..005, 013, 014 | BR-001, BR-013 | US-003, US-007, US-008 |
| FR-03 | SRS-HH-006..012, 015, 016, SRS-NTF-001..002 | BR-012 | US-004, US-005, US-006 |
| FR-04 | SRS-RPT-001, 008 | BR-004, BR-005 | US-018 |
| FR-05 | SRS-TRX-001..010, 012..014 | BR-002, BR-003 | US-009, US-010, US-011, US-012 |
| FR-06 | SRS-TRX-011 | — | US-013 |
| FR-07 | SRS-CAT-001..005 | — | US-014 |
| FR-08 | SRS-BUD-001..003 | — | US-015, US-017 |
| FR-09 | SRS-BUD-004..011 | BR-005..BR-010 | US-016, US-017 |
| FR-10 | SRS-RPT-002..006 | BR-004 | US-019, US-020 |
| FR-11 | SRS-BUD-005, 008 | BR-011 | US-021 |

## Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.6.1 | 2026-12-06 | Data note: periods in MVP 3 (ADR-0031). |
| 1.0.0 | 2026-11-24 | Initial SRS from brainstorming. |
| 1.6.0 | 2026-12-01 | OQ-14 resolved (a): item subtotal ≤ 1,000,000,000 (SRS-TRX-004); BR-002 note on 2^53. |
| 1.5.0 | 2026-11-30 | OQ-10 resolved: invitation limits SRS-HH-015, SRS-HH-016. |
| 1.4.0 | 2026-11-27 | Profile: SRS-PRF-001..004 (ADR-0016). |
| 1.3.0 | 2026-11-27 | Added SRS-TRX-014 (entry suggestions) and SRS-RPT-008 (dashboard pace). |
| 1.2.0 | 2026-11-25 | OQ-01 resolved: password reset (SRS-AUTH-009..012, SRS-NTF-003). |
| 1.1.0 | 2026-11-24 | Consistency review: segment model, explicit rebalance formulas (BR-006..009), line-total pricing, optimistic concurrency, multiple owners, limits, 404 for non-members, notification module, traceability. |
