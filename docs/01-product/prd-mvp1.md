---
id: PRD-MVP1
title: Product Requirements — MVP 1 Household Expense Tracker
status: Accepted
version: 1.4.0
owner: Product Owner
last_updated: 2026-11-27
related: [PRODUCT-VISION, SRS-MVP1, US-MVP1]
---

# Product Requirements Document — MVP 1: Household Expense Tracker

| Field | Value |
| ----- | ----- |
| Product type | Responsive web application (mobile-first) |
| Target users | Households (Owner, Member) |
| Frontend | Next.js + TypeScript |
| Backend | Go (modular monolith) |
| Database | PostgreSQL |
| Currency / locale / timezone | IDR / `id-ID` / `Asia/Jakarta` (household-configurable timezone) |
| Week convention | Calendar week, Monday–Sunday |

---

## 1. Overview

### 1.1 Background

Household spending is recorded manually in notes, totaled by hand, compared week to
week by hand, and re-planned by hand. This is slow, error-prone, and discourages
evaluation. See [vision](vision-and-roadmap.md) §1.

### 1.2 Objective

Deliver a web application that lets household members:

1. Record household expenses quickly (one item) or in detail (many items).
2. See monthly budget, spending, and what is left.
3. Get a weekly target that adapts to what was actually spent.
4. Compare this week with previous weeks and see where money went by category.
5. Keep reliable history: past targets and budget changes never silently change.

### 1.3 Locked product decisions

| # | Decision | Choice |
| - | -------- | ------ |
| D-01 | Users | Household (shared data, Owner/Member roles) |
| D-02 | Weekly budget model | Adaptive: remaining budget is spread over remaining time |
| D-03 | Week definition | Calendar week Monday–Sunday |
| D-04 | Stack | Next.js + Go + PostgreSQL |
| D-05 | Invitations | Both: shareable link and email invitation |
| D-06 | Transaction entry | Both: quick entry (one item) and detailed entry (many items) |
| D-07 | Mid-month budget change | Recalculate future weekly targets; history preserved |
| D-08 | Budget period | Calendar month (1st to last day). Custom start day deferred (OQ-02) |
| D-09 | Allocation across month boundaries | Day-proportional segments (a week crossing two months is split) |
| D-10 | Item price entry | Either unit price or line total (matches how receipts and notes are written) |
| D-11 | Future-dated expenses | Not allowed in MVP 1 (planning is MVP 4) |
| D-12 | Forgotten password | Self-service reset by email link (OQ-01) |
| D-13 | Cost of running the personal phase | Zero: free tiers only (OQ-04, ADR-0013) |
| D-14 | Profile photo | Optional; 256×256 WebP stored in PostgreSQL (ADR-0016) |

### 1.4 Principles

Normative source: [constitution](../00-governance/constitution.md) §3.

---

## 2. Users and roles

### 2.1 Household

The household is the ownership boundary for all financial data: members, categories,
transactions, budgets, allocations, reports.

### 2.2 Roles

| Capability | Owner | Member |
| ---------- | :---: | :----: |
| View dashboard, transactions, budgets, reports | ✓ | ✓ |
| Record expenses | ✓ | ✓ |
| Edit/delete own expenses | ✓ | ✓ |
| Edit/delete other members' expenses | ✓ | ✗ |
| Set/change monthly budget | ✓ | ✗ |
| Manage categories | ✓ | ✗ |
| Invite, revoke invitations, remove members, change roles | ✓ | ✗ |
| Edit household settings (name, timezone) | ✓ | ✗ |
| Leave household | ✓ (if not last Owner) | ✓ |

A household MAY have several Owners. It MUST always have at least one.
MVP 1 UI assumes one household per user; data model and API support many.

---

## 3. Scope

### 3.1 In scope

1. Authentication (register, login, logout, session refresh, forgot/reset password).
2. Household creation, settings, membership, roles, ownership transfer.
3. Invitations by link and by email.
4. Categories (defaults + custom; archive instead of delete).
5. Expense transactions with items (quick and detailed entry), edit, delete, history,
   filtering, search.
6. Monthly budgets with revision history.
7. Adaptive weekly allocation with snapshots and revision history.
8. Dashboard, weekly report, monthly report, category breakdown, week-over-week comparison.

### 3.2 Out of scope (MVP 1)

WhatsApp/Telegram, AI parsing, AI recommendations, income, forecasting, savings goals,
bank sync, meal planning, groceries, reminders, subscriptions, recurring transactions,
multi-currency, export, email verification, custom budget period start, native mobile
apps, offline mode, household switcher UI (OQ-07), paid hosting or custom domain (ADR-0013).

---

## 4. Functional requirements

### FR-01 Authentication
Users can register with email + password + full name, log in, stay logged in across
browser sessions (refresh), and log out (current device). A user who forgot their
password requests a reset link by email (valid 60 minutes, single use) and sets a new
password; all their sessions are then signed out. The request never reveals whether
an email is registered. Users manage a profile: full name and an optional profile
photo (cropped square, shown as an avatar across the app; initials when absent).

### FR-02 Household management
A user without a household is guided to create one or accept an invitation. Creator
becomes Owner. Owner edits name and timezone (IANA, default `Asia/Jakarta`). Members
can be listed, removed (Owner), promoted/demoted (Owner), or leave by themselves.

### FR-03 Invitations
Owner creates an invitation either as a shareable link (anyone with the link) or for a
specific email (sent by email, redeemable only by that email). Invitations expire
(default 72 hours, max 7 days), are single-use, and can be revoked. A user already in
the household cannot accept again.

### FR-04 Dashboard
Shows for the current month: monthly budget, spent, remaining (may be negative →
"over budget"), utilization %; for the current week: target, spent, remaining target,
status; comparison with previous week (amount and %); category breakdown; latest
transactions; clear empty states (no budget yet, no transactions yet).
It also shows **one simple insight chart**: cumulative spending this month against an
even budget pace (budget spread evenly over the days), with a one-line verdict such as
"Rp178.333 di atas rencana". This answers at a glance whether the household is on track.

### FR-05 Expense recording
- **One form, few steps:** recording happens in a single form (a bottom sheet on
  mobile, a dialog on desktop) without leaving the current page.
- **Quick entry (default):** item name, amount, category (dropdown), date (calendar
  picker, default today). One item, quantity 1.
- **Detailed entry (optional, same form):** collapsible sections reveal quantity, unit,
  price basis (unit price or line total) per item, extra items ("Tambah item lain", like
  a receipt), description, and notes.
- **Suggestions:** under the name and price fields, up to 5 of the household's most
  frequent item names and up to 3 of its most frequent prices are shown as pills in one
  horizontally scrollable row. Picking a name also preselects that item's usual category.
- Subtotals and total are shown live while typing and calculated authoritatively by
  the backend.
- Edit, delete (with confirmation), view detail.
- Date MUST NOT be in the future (household timezone).

### FR-06 Transaction history
List with pagination, newest first; filters by period (all time, this month, last
month, or a custom from–to date range picked from a calendar) and by category; search by
description or item name. Results are grouped by month (with month total and count)
and by day (with day total), plus a total for the filtered range.

### FR-07 Categories
Default set created with the household: Makan & Minum, Belanja Dapur, Transportasi,
Kebutuhan Rumah, Tagihan & Utilitas, Kesehatan, Hiburan, Belanja, Lainnya.
Owner creates, renames, recolors, archives. Archived categories stay on old
transactions but cannot be chosen for new ones.

### FR-08 Monthly budget
Owner sets the budget per calendar month and can change it any time; every change is a
new revision with optional reason. Budgets are not carried over automatically; the UI
offers last month's amount as a default.

### FR-09 Adaptive weekly targets
- Weeks are Monday–Sunday. A week crossing a month boundary is split into one segment
  per month; each segment draws from its own month's budget.
- When a budget is created, its amount (minus spending already recorded before the
  current week) is spread across the current and future segments in proportion to
  their number of days.
- When a new week starts, everything still unspent is spread again over the
  current and remaining segments ("rollover").
- When the budget changes, or an expense in an earlier week is added/edited/deleted,
  the targets of **future** weeks are recalculated. Past and current week targets stay.
- Targets never go below zero; spending above target is shown, never blocked.

Normative algorithm: [budget engine](../04-domain/budget-engine.md).

### FR-10 Reports and evaluation
- Weekly report: per week target, actual, difference, status, segments.
- Monthly report: budget, actual, remaining, utilization, category breakdown,
  weekly breakdown, top items.
- Week-over-week change (amount, %; `n/a` when previous week is zero).
- All numbers computed deterministically from records (no AI in MVP 1).

### FR-11 History integrity
Past months stay viewable with their budget revisions and frozen weekly targets.
Corrections to past expenses update actuals and are auditable.

---

## 5. Non-functional requirements

| ID | Area | Requirement |
| -- | ---- | ----------- |
| NFR-01 | Performance | Dashboard API p95 ≤ 300 ms, transaction create p95 ≤ 200 ms for a household with 10k transactions (server side, excluding network). |
| NFR-02 | Data integrity | Integer money; atomic multi-record writes; totals always equal sum of items. |
| NFR-03 | Security | Hashed passwords (Argon2id), hashed tokens, household isolation enforced server-side, OWASP ASVS L1 baseline. |
| NFR-04 | Maintainability | Feature-sliced modules; domain logic independent of HTTP/DB; enforced module boundaries. |
| NFR-05 | Usability | Mobile-first responsive; quick entry ≤ 3 required inputs; WCAG 2.1 AA. |
| NFR-06 | Localization | UI in Bahasa Indonesia via i18n keys; IDR format `Rp24.000`; dates `24 Nov 2026`. |
| NFR-07 | Observability | Structured logs with request ID; health and readiness endpoints; error tracking. |
| NFR-08 | Scalability | Stateless API instances; no in-memory state that blocks horizontal scaling. |
| NFR-09 | Extensibility | A module can be extracted into a service without changing other modules' domain code. |

---

## 6. Success metrics (release)

1. A household can be created, members invited (link and email) and joined.
2. Quick and detailed expenses are recorded with correct totals.
3. Weekly and monthly summaries equal the underlying records.
4. All budget-engine golden test vectors pass.
5. Past targets remain unchanged after budget edits and corrections.
6. No cross-household access in the authorization test suite.
7. Core flows pass E2E on mobile and desktop viewports.

---

## 7. Future compatibility

See [vision](vision-and-roadmap.md) §6.

## 8. Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.0.0 | 2026-11-24 | Initial PRD from brainstorming. |
| 1.1.0 | 2026-11-24 | Consistency review: added D-08..D-11, Indonesian default categories, multiple Owners, member leave, line-total price entry, NFR targets. |
| 1.4.0 | 2026-11-27 | Profile with name and photo (FR-01, D-14). |
| 1.3.0 | 2026-11-27 | Phase 1 review: dashboard pace chart (FR-04); single-form entry with optional details and suggestions (FR-05); custom date range and month grouping (FR-06). |
| 1.2.0 | 2026-11-25 | Resolved OQ-01..OQ-08: forgot password in scope (D-12), zero-cost operation (D-13), switcher out of scope. |
