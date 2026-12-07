---
id: DOMAIN-MODEL
title: Domain Model
status: Living
version: 1.5.0
owner: Tech Lead
last_updated: 2026-12-07
related: [SRS-MVP1, BUDGET-ENGINE, DB-SCHEMA, ARCH-OVERVIEW]
---

# Domain Model

Bounded contexts, aggregates, invariants, contracts, and events. Names follow the
[glossary](../01-product/glossary.md).

## 1. Context map

```mermaid
flowchart LR
  identity["identity<br/>(upstream)"]
  household["household"]
  ledger["ledger"]
  budgeting["budgeting"]
  reporting["reporting<br/>(downstream, read-only)"]
  notification["notification"]
  household -->|customer of UserDirectory| identity
  identity -->|customer of Peers| household
  ledger -.->|subscribes HouseholdCreated| household
  notification -.->|subscribes InvitationCreated| household
  notification -->|customer of InvitationDelivery| household
  budgeting -->|customer of SpendingReader| ledger
  budgeting -.->|subscribes Transaction*| ledger
  budgeting -->|customer of HouseholdDirectory| household
  reporting --> ledger
  reporting --> budgeting
  reporting --> household
```

## 2. identity

### Aggregates
| Aggregate | Fields | Invariants |
| --------- | ------ | ---------- |
| `User` | id, email, password_hash, full_name, locale, email_verified_at, timestamps | email unique (case-insensitive); full_name 2–150 |
| `Session` | id, user_id, family_id, refresh_token_hash, user_agent, ip, expires_at, last_used_at, rotated_at, revoked_at | a token hash is valid iff not rotated, not revoked, not expired |
| `PasswordReset` | id, user_id, token_hash, expires_at, used_at, invalidated_at, requested_ip | valid iff not used, not invalidated, `expires_at > now`; at most one valid per user (SRS-AUTH-010) |

### Public contract
```go
type UserDirectory interface {
    GetUsers(ctx context.Context, ids []ids.UserID) (map[ids.UserID]UserSummary, error) // id, full_name, email, avatar_url
    FindByEmail(ctx context.Context, email string) (UserSummary, bool, error)            // with email invitations
}
type TokenIssuer interface { /* used by bootstrap only */ }
```

Identity is also a customer of `household.Peers` (below): a profile photo is served only to
the user and to members of a household they share (SRS-PRF-004, ADR-0023).

### Events
| Event | Payload | Dispatch | Consumers |
| ----- | ------- | -------- | --------- |
| `UserRegistered` | user_id | after-commit | — (future) |
| `PasswordResetRequested` | user_id, email, full_name, plaintext link (in-memory only, never persisted/logged), expires_at | after-commit | notification |

## 3. household

### Aggregates
| Aggregate | Fields | Invariants |
| --------- | ------ | ---------- |
| `Household` (root) with `Member` entities | id, name, timezone, currency=`IDR`, created_by; members: id, user_id, role, joined_at, removed_at | ≥ 1 active owner (BR-013); a user has ≤ 1 active membership per household; timezone is a valid IANA zone |
| `Invitation` | id, household_id, kind (`link`/`email`), email?, role=`member`, token_hash, status, invited_by, accepted_by, expires_at, accepted_at, revoked_at, last_sent_at | `email` kind ⇒ email present; single-use; valid per BR-012 |

### Policies
`CanManageHousehold(actor) = actor.Role == owner`.

### Public contract
```go
// Implemented as household.Resolver = auth.MembershipResolver, used by auth.RequireMember.
type MembershipResolver interface { // used by platform/authn middleware
    Resolve(ctx context.Context, userID ids.UserID, householdID ids.HouseholdID) (actor.Actor, bool, error)
}
type HouseholdDirectory interface {
    Get(ctx context.Context, householdID ids.HouseholdID) (HouseholdSummary, error) // id, name, timezone
    MemberNames(ctx context.Context, householdID ids.HouseholdID) (map[ids.UserID]string, error)
}
type Peers interface {
    ShareHousehold(ctx context.Context, a, b ids.UserID) (bool, error) // active members of a common household (ADR-0023)
}
```

### Events
| Event | Payload | Dispatch | Consumers |
| ----- | ------- | -------- | --------- |
| `HouseholdCreated` | household_id, created_by, timezone | sync-in-tx | ledger (seed categories) |
| `MemberJoined` | household_id, user_id, role | after-commit | — (future) |
| `MemberRemoved` | household_id, user_id | after-commit | — (future) |
| `InvitationCreated` | invitation_id, household_id, email, plaintext link (in-memory only, never persisted/logged), inviter name, household name, expires_at; published for `email` invitations on create and on resend | after-commit | notification |

## 4. ledger

### Aggregates
| Aggregate | Fields | Invariants |
| --------- | ------ | ---------- |
| `Category` | id, household_id, name, icon, color, sort_order, is_default, archived_at | active names unique per household; never hard-deleted |
| `Transaction` (root) with `Item` entities | id, household_id, category_id, type=`expense`, source=`web`, description, transaction_date, notes, total_amount, version, created_by, updated_by, deleted_at, deleted_by; items: id, position, name, quantity, unit, price_basis, unit_price, subtotal | 1–100 items; `total_amount = Σ subtotal`; `transaction_date ≤ today(tz)` and ≥ 2000-01-01; category belongs to household and is active when set; BR-002 amounts |

### Value objects
`money.IDR` (int64 ≥ 0 here), `quantity.Q` (milli-units, > 0, ≤ 1e9 milli),
`PriceBasis` (`unit` | `total`), `Unit` (free text 1–30, suggestions: pcs, kg, g,
liter, ml, bungkus, ikat, butir, botol, porsi).

### Domain functions
```go
func NewExpense(p NewExpenseParams) (Transaction, error)      // validates, computes amounts
func (t *Transaction) Revise(p ReviseParams, actor actor.Actor) error // version check outside (repo)
func ComputeItem(q quantity.Q, basis PriceBasis, price money.IDR) (unitPrice, subtotal money.IDR)
func CanModify(actor actor.Actor, t Transaction) bool         // owner or creator
```

### Public contract
`SpendingReader` (backend architecture §4.1: `Actual`, `ActualByDay`, and since M4.1
`ActualByCategory` — categories with spending in a range, largest first, with their name,
icon, color and archived flag; since M4.3 `TopItems` — item names grouped ignoring case,
by spend, with the number of item lines) and:
```go
// TransactionReader (M4.1): the overview's latest transactions (AC-018-1).
type TransactionReader interface {
    // Recent: up to limit (1..20) live transactions dated ≤ upTo, newest first; each with
    // category, total, item count and title (description or first item name).
    Recent(ctx context.Context, householdID ids.HouseholdID, upTo calendar.Date, limit int) ([]TransactionSummary, error)
}
```
A separate `CategoryReader` is not needed while category data travels with the spending
rows; it is added when a consumer needs categories without spending.

### Events (after-commit)
| Event | Payload |
| ----- | ------- |
| `TransactionRecorded` | household_id, transaction_id, date, total_amount, category_id, actor |
| `TransactionChanged` | household_id, transaction_id, old_date, new_date, old_total, new_total, actor |
| `TransactionDeleted` | household_id, transaction_id, date, total_amount, actor |

## 5. budgeting

### Aggregates
| Aggregate | Fields | Invariants |
| --------- | ------ | ---------- |
| `MonthlyBudget` (root) with `Allocation` entities (segments) and revision logs | id, household_id, period (start, end; ADR-0031), amount, currency, current_revision; allocations: segment fields, target?, status, revision_number | one per (household, period start); amount 0..1e12; segments cover period exactly; Σ targets of tracked current+planned segments = last allocatable; closed targets immutable |
| `BudgetRevision` (append-only) | number, amount, reason, changed_by, created_at | numbers consecutive from 1 |
| `AllocationRevision` (append-only) | allocation_id, number, target?, reason, triggered_by?, created_at | reason ∈ `initial_allocation`, `week_rollover`, `budget_changed`, `transaction_correction` |

| `PeriodSetting` (MVP 3) | household's start-day changes: effective_from, start_day 1–28, transition_end? | start day 1 before the first change; at most one change after today (BR-033 rule 4); a change takes effect the day after the period it was made in; past changes never removed (SRS-PER-004) |

Algorithm: [budget engine](budget-engine.md) (§9 for periods).

### Public contract
```go
type BudgetReader interface {
    // Budget reconciles (ADR-0007) and returns the budget of a period with its segments
    // (found=false if none). The actor carries the household and its timezone ("today").
    Budget(ctx context.Context, a actor.Actor, period calendar.Period) (BudgetView, bool, error)
}
```
```go
// PeriodReader (MVP 3, M12.3–M12.4, ADR-0031): the household's budget periods.
type PeriodInfo struct {
    calendar.Period      // [Start, End], keyed by Start
    Transition bool      // a transition period (BR-033)
}
type PeriodReader interface {
    PeriodOf(ctx context.Context, householdID ids.ID, d calendar.Date) (PeriodInfo, error)
    Periods(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]PeriodInfo, error)
    // Resolve reads an API period value (start date, or YYYY-MM for a period starting
    // on the 1st); validation errors invalid_format, not_period_start on field.
    Resolve(ctx context.Context, householdID ids.ID, field, raw string) (PeriodInfo, error)
}
```
`calendar.Period` is a date range `[Start, End]` keyed by `Start`; `calendar.Month(y, m)`
is the start-day-1 case. Reporting uses `PeriodReader` for the dashboard, the weekly and
period reports and the recap (M12.4); capture gets the period through the overview.

Implemented in M4.1. A range read (`Segments(from, to)`) is added with the weekly report
(M4.2) if reading period by period proves too slow.

### Events (after-commit)
`MonthlyBudgetChanged{household_id, period, old_amount?, new_amount, revision}`,
`AllocationsRebalanced{household_id, period, reason, segment_ids}`.

## 6. reporting

No aggregates and no tables; composes `ledger.SpendingReader`, `ledger.TransactionReader`
and `budgeting.BudgetReader` into the `Dashboard`, `WeeklyReport`, and `MonthlyReport`
views defined in the OpenAPI contract. The household timezone comes with the caller's
membership (`household.Resolver` through `auth.RequireMember`), so no household directory
is needed. Calculation rules: SRS-RPT-001..008, budget engine §5; pure functions in
`reporting/internal/domain` (percents as integer tenths, half away from zero).

## 7. notification

`Mailer` port (`Send(ctx, Message) error`) with SMTP adapter; `InvitationEmail` and
`PasswordResetEmail` templates (`id-ID`). Subscribes to `household.InvitationCreated`
and `identity.PasswordResetRequested`. The invitation email is one attempt with a 5 s
timeout right after commit; on success notification calls household's
`InvitationDelivery.InvitationSent` (sets `last_sent_at`, so the create/resend response can
say `email_delivery: sent`). On failure: log with invitation_id (never the link) and set
nothing else — resend is user-initiated.

## 8. Logical ERD (all modules)

Dotted relationships cross module boundaries: they are plain UUID references without
foreign keys (ADR-0005).

```mermaid
erDiagram
  USERS ||--o{ SESSIONS : has
  USERS ||--o{ PASSWORD_RESETS : requests
  HOUSEHOLDS ||--o{ MEMBERS : has
  HOUSEHOLDS ||--o{ INVITATIONS : issues
  USERS ||..o{ MEMBERS : "is (cross-module)"
  HOUSEHOLDS ||..o{ CATEGORIES : "scopes (cross-module)"
  HOUSEHOLDS ||..o{ TRANSACTIONS : "scopes (cross-module)"
  CATEGORIES ||--o{ TRANSACTIONS : categorizes
  TRANSACTIONS ||--|{ TRANSACTION_ITEMS : contains
  HOUSEHOLDS ||..o{ MONTHLY_BUDGETS : "scopes (cross-module)"
  MONTHLY_BUDGETS ||--|{ MONTHLY_BUDGET_REVISIONS : revised_by
  MONTHLY_BUDGETS ||--|{ WEEKLY_ALLOCATIONS : split_into
  WEEKLY_ALLOCATIONS ||--|{ WEEKLY_ALLOCATION_REVISIONS : revised_by

  USERS { uuid id PK
          text email UK
          text password_hash
          text full_name }
  PASSWORD_RESETS { uuid id PK
                    uuid user_id FK
                    text token_hash UK
                    timestamptz expires_at
                    timestamptz used_at }
  SESSIONS { uuid id PK
             uuid user_id FK
             uuid family_id
             text refresh_token_hash UK
             timestamptz expires_at }
  HOUSEHOLDS { uuid id PK
               text name
               text timezone
               char currency }
  MEMBERS { uuid id PK
            uuid household_id FK
            uuid user_id
            text role
            timestamptz removed_at }
  INVITATIONS { uuid id PK
                uuid household_id FK
                text kind
                text email
                text token_hash UK
                text status
                timestamptz expires_at }
  CATEGORIES { uuid id PK
               uuid household_id
               text name
               timestamptz archived_at }
  TRANSACTIONS { uuid id PK
                 uuid household_id
                 uuid category_id FK
                 date transaction_date
                 bigint total_amount
                 int version
                 timestamptz deleted_at }
  TRANSACTION_ITEMS { uuid id PK
                      uuid transaction_id FK
                      numeric quantity
                      text price_basis
                      bigint unit_price
                      bigint subtotal }
  MONTHLY_BUDGETS { uuid id PK
                    uuid household_id
                    date period_start
                    date period_end
                    bigint amount }
  MONTHLY_BUDGET_REVISIONS { uuid id PK
                             uuid monthly_budget_id FK
                             int revision_number
                             bigint amount }
  WEEKLY_ALLOCATIONS { uuid id PK
                       uuid monthly_budget_id FK
                       date week_start
                       date segment_start
                       date segment_end
                       bigint target_amount
                       text status }
  WEEKLY_ALLOCATION_REVISIONS { uuid id PK
                                uuid allocation_id FK
                                int revision_number
                                bigint target_amount
                                text reason }
```

Physical details: [database schema](../05-data/database-schema.md).
