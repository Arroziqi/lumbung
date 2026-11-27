---
id: GOV-OPEN-QUESTIONS
title: Open Questions
status: Accepted
version: 1.2.0
owner: Product Owner
last_updated: 2026-11-25
---

# Open Questions

Questions the documents do not answer yet. Agents MUST NOT resolve these by guessing
in code. Each has a recommendation; the Product Owner decides. Blocking = must be
resolved before the named phase. Resolved questions stay here as a record.

## Summary

| ID | Question | Status | Decision |
| -- | -------- | ------ | -------- |
| OQ-01 | Forgot password in MVP 1 | Resolved 2026-11-25 | Include (email reset link) |
| OQ-02 | Custom budget period start | Resolved 2026-11-25 | Calendar month only in MVP 1; revisit MVP 3 |
| OQ-03 | Background worker for rollover | Resolved 2026-11-25 | Lazy reconciliation; worker when MVP 2 needs it |
| OQ-04 | Hosting, CI, email, error tracking | Resolved 2026-11-25 | Zero-cost, no-card stack, ADR-0013 |
| OQ-05 | Product name and domain | Resolved 2026-11-25 | Brand **Lumbung**; internal prefix `pfa` is permanent; no custom domain |
| OQ-06 | Members manage categories? | Resolved 2026-11-25 | Owner-only |
| OQ-07 | Multi-household UI | Resolved 2026-11-25 | No switcher in MVP 1 |
| OQ-08 | Current target reacts to current spending? | Resolved 2026-11-25 | No (snapshot); UI shows remaining target |

---

### OQ-01 — Include "forgot password" in MVP 1?
- Raised: 2026-11-24 · Blocking: Phase 2 (identity) · Affects: FR-01, SRS-AUTH-*
- Options: (a) exclude, users ask the owner to re-invite; (b) include email reset link.
- Recommendation: (b).
- **Resolution (2026-11-25, Product Owner): (b).** Added FR-01 scope, SRS-AUTH-009..012,
  SRS-NTF-003, US-022, `identity.password_resets`, `/auth/password/forgot|reset`,
  screens S-17/S-18, E2E-09.

### OQ-02 — Custom budget period start (e.g. payday on the 25th)?
- Raised: 2026-11-24 · Blocking: No · Affects: D-08, BR-005
- Options: (a) calendar month only; (b) household-level `period_start_day`.
- Recommendation: (a) for MVP 1, revisit in MVP 3 with income.
- **Resolution (2026-11-25, Product Owner): (a).** No document change; D-08 stands.

### OQ-03 — Background worker for week rollover?
- Raised: 2026-11-24 · Blocking: No · Affects: ADR-0007
- Recommendation: lazy reconciliation in MVP 1; add `cmd/worker` when MVP 2 needs
  proactive messages (e.g. "Minggu baru! Target minggu ini Rp300.000").
- **Resolution (2026-11-25): as recommended.** ADR-0007 stands; trigger recorded in its
  "Revisit when". Zero-cost hosting (ADR-0013) allows only one free always-on service, so a worker would need a new ADR anyway.

### OQ-04 — Hosting, CI, email provider, and error tracking
- Raised: 2026-11-24 · Blocking: Phase 2 (2.5) and Phase 4 · Affects: system overview §6, tech radar
- Product Owner constraint (2026-11-25): **zero cost**; free tiers and free trials are
  fine; the app is for personal use first, not a paid product.
- Follow-up constraint (2026-11-25): **no credit card on any provider**. This rules out
  Cloud Run, and Koyeb, which now requires a card.
- **Resolution (2026-11-25): ADR-0013 zero-cost deployment.** Revisit triggers are
  listed in the ADR.
  - Web: Vercel Hobby (personal, non-commercial).
  - API: Render Free web service, kept awake by a free uptime monitor.
  - Database: PostgreSQL on Neon Free.
  - Email: Gmail SMTP with an app password.
  - Errors: Sentry free plan.
  - CI: GitHub Actions free minutes.
  - Domain: none; the browser sees one origin through Next.js rewrites.

### OQ-05 — Product name and domain
- Raised: 2026-11-24 · Blocking: Phase 1 (branding) · Affects: UX spec, cookie name `pfa_*`, error type URIs
- **Resolution (2026-11-25): as recommended.**
  1. Technical identifiers keep the prefix `pfa` permanently (cookie `pfa_refresh`,
     header value `pfa-web`, error type URIs). They are not user-visible, so the brand can
     change without a migration.
  2. The brand name is chosen at the start of Phase 1 (design) and recorded in the
     vision document. Phase 2 does not depend on it.
  - **Chosen 2026-11-25: Lumbung** (Product Owner). Trademark and app-store check is
    still to do before any public launch.
  - Candidates proposed on 2026-11-25. Each still needs a check for trademark (PDKI)
    and existing apps before it is final.

    | Name | Idea |
    | ---- | ---- |
    | **Lumbung** (recommended) | "Granary": household reserves. It also fits later groceries and meal planning, so the name grows with the roadmap. |
    | Catatin | Casual Indonesian for "jot it down": names the core action. |
    | Kas Rumah | "Household cash": plain and descriptive. |
    | Sisa | "What's left": the key number on the dashboard. |
    | Dompet Rumah | "Home wallet": familiar, but less distinctive. |
  3. No custom domain in the personal phase (ADR-0013): the app lives at
     `<project>.vercel.app`. Error type URIs use the placeholder host
     `errors.pfa.app`, which is an identifier only and never resolved.

### OQ-06 — May members manage categories?
- Raised: 2026-11-24 · Blocking: No · Affects: SRS §4, US-014
- **Resolution (2026-11-25): owner-only for MVP 1**; revisit after pilot feedback. No change.

### OQ-07 — Multi-household UI
- Raised: 2026-11-24 · Blocking: No · Affects: PRD §2.2, frontend routes
- **Resolution (2026-11-25): no household switcher in MVP 1.** Routes and API already
  carry `householdId`; the switcher is added when a real user belongs to two households.

### OQ-08 — Should the current week's target react to the current week's spending?
- Raised: 2026-11-24 · Blocking: No · Affects: BR-007, BR-008
- **Resolution (2026-11-25): no.** The current target is a snapshot taken at week
  start; the UI shows "sisa target" (target − actual), which updates in real time.
