---
id: GOV-OPEN-QUESTIONS
title: Open Questions
status: Accepted
version: 1.13.0
owner: Product Owner
last_updated: 2026-12-06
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
| OQ-09 | Production host for the Go API | Open (on hold until the end, 2026-12-02) | — API runs locally until decided |
| OQ-10 | Limits on invitations | Resolved 2026-11-30 | ≤ 20 pending invitations per household; resend ≤ 3/hour per invitation |
| OQ-11 | Second household for a user who already has one | Resolved 2026-11-30 | API allows it; web opens the first household; onboarding only with no household |
| OQ-12 | TV-011 "4 rollover revision batches" vs §4 "same value → no revision" | Resolved 2026-11-30 | Keep §4: revisions only for changed targets; TV-011 = 4 rollovers, 3 revision batches |
| OQ-13 | Status of a week that spans two months | Resolved 2026-12-01 | BR-005 applied to the whole week: the week containing today is `current` |
| OQ-14 | Amounts above 2^53 in the web app | Resolved 2026-12-01 | (a) item subtotal ≤ Rp1.000.000.000, so a transaction total ≤ Rp100.000.000.000 |
| OQ-15 | Discounts and negative lines on receipts | Resolved 2026-12-02 | (a) fold the discount into the item above it; the draft shows it |
| OQ-16 | Grouping imported rows into transactions | Resolved 2026-12-02 | (c) pasted text and chat = one transaction; file import groups by date + store/receipt number, else one per row |
| OQ-17 | Household used by chat for a user with several | Resolved 2026-12-02 | (a) the household the web opens first |
| OQ-18 | Weekly recap while the API is not running | Resolved 2026-12-02 | (a) Monday 07:00; if missed, once at the next start in that week |
| OQ-19 | Save chat entries without confirmation | Resolved 2026-12-02 | (a) save at once when nothing is uncertain, with Batalkan; ask otherwise |
| OQ-20 | Bare numbers below 1 000 in entry text (`teh 10`) | Resolved 2026-12-03 | (b) read as thousands with a note; decided from the corpus (11 of 26 cases drop the `k`) |
| OQ-21 | Where the real-message corpus is kept | Resolved 2026-12-02 | (b) a cleaned copy in the private repository: store, place and personal names replaced; item names, quantities and prices kept |
| OQ-22 | Payday budget period: start day and switching | Resolved 2026-12-06 | (a)+(c) start day 1–28; a change applies from the next period, with one transition period |
| OQ-23 | Meal plan granularity | Resolved 2026-12-06 | (b) per meal: sarapan, makan siang, makan malam, each optional |
| OQ-24 | Income by chat | Resolved 2026-12-06 | (c) `+` prefix records income; income words ask first |
| OQ-25 | Shopping list and stock | Resolved 2026-12-06 | (a)+(d) no pantry stock; household-defined store sections with defaults |
| OQ-26 | Forecast method | Resolved 2026-12-06 | (c) spending so far + 3-period daily average for the days left, one-offs once |
| OQ-27 | Roles and notification defaults | Resolved 2026-12-06 | the proposal: members record and plan; owner manages period, income categories, recipes, sections; reminders off except the recap |
| OQ-28 | MVP 3 phases | Resolved 2026-12-06 | (a) 3a income + period → 3b trends, forecast, insights → 3c meals and shopping → 3d reminders |
| OQ-29 | Navigation with Dapur (six destinations) | Resolved 2026-12-06 | (a) bar: Ringkasan, Transaksi, Dapur, Anggaran, Laporan; Pengaturan in the avatar menu |
| OQ-30 | Future budgets when the start day changes | Open (recommendation implemented in M12.3) | (a) keep the amount, spread it over the new dates; a budget whose start is no longer a period start is hidden |
| OQ-31 | Integrasi: one place in Pengaturan for chat channels | Resolved 2026-12-17 | (a) new screen Pengaturan → Integrasi; the Profil card moves there |
| OQ-32 | "Enter phone numbers" for other people | Resolved 2026-12-17 | (a) per-person invite links (7 days, single use), shared by WhatsApp; no phone numbers stored |
| OQ-33 | Who may write to the household through the bot | Resolved 2026-12-17 | (a) members only; Pencatat role maybe later |
| OQ-34 | Telegram groups | Resolved 2026-12-17 | (b) one group ↔ one household, linked members only, replies in the group, privacy mode off |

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

### OQ-09 — Production host for the Go API
- Raised: 2026-11-29 · Blocking: Phase 4 (release); not blocking Phase 2–3 · Affects:
  ADR-0013, ADR-0019, delivery plan 2.5, deployment runbook §4–§6
- Finding (2026-11-29): Render asks for a payment card even for a Free web service
  (verification hold of USD 1, cancelled at once). With a card on file, outbound
  bandwidth above 5 GB/month is billed (USD 0.15/GB) instead of suspending the service.
  ADR-0013 forbids a card on any provider.
- Options:
  (a) Render Free with a card for verification only: spend limit set, low-limit virtual
      card; no code change (Dockerfile and runbook §4 ready).
  (b) Vercel Go runtime (Beta) as a second Vercel project: no card; needs a serverless
      entrypoint; after-commit events (ADR-0006) run inline; in-memory rate limits stop
      being valid.
  (c) A free VPS or container host with no card (the Product Owner is looking): plain
      container, architecture unchanged if it is long-running.
- Recommendation: (c) if a long-running no-card host is found; otherwise (a).
- **Interim decision (2026-11-29, Product Owner):** deferred. Development continues with
  the API on the local machine (ADR-0017). The web app on Vercel
  (`lumbung-web.vercel.app`) has no `API_ORIGIN` yet, so its API calls fail in production
  until this is resolved. Neon (project `lumbung`) is created but not yet used.
  When resolved: record the choice in an ADR, then redo runbook §4–§7.

### OQ-10 — Limits on invitations
- Raised: 2026-11-30 · Blocking: M1 email invitations · Affects: SRS-HH-006..011, ADR-0013
- Finding: the SRS sets no cap on invitations or resends. Email goes through free Gmail
  SMTP (ADR-0013), which has a daily sending quota, so an owner (or a stolen session)
  could exhaust it and block password reset emails too.
- Recommendation: at most 20 `pending` invitations per household (both kinds), and
  resend at most 3 times per hour per invitation (in-process limiter, like identity).
- **Resolution (2026-11-30, Product Owner): accepted as recommended.** Recorded as
  SRS-HH-015 (409 `invitation_limit`) and SRS-HH-016 (429 `rate_limited`).

### OQ-11 — May a user who already has a household create another one?
- Raised: 2026-11-30 · Blocking: M1 create household · Affects: SRS-HH-001, OQ-07, UX S-04
- Finding: SRS-HH-001 sets no limit and ADR-0003 allows several households per user,
  but OQ-07 removed the household switcher from MVP 1.
- Recommendation: the API allows it (no new rule); the web app opens the user's first
  household (oldest membership) and shows onboarding (S-04) only to a user with no
  household.
- **Resolution (2026-11-30, Product Owner): accepted as recommended.**

### OQ-12 — How many revisions does TV-011 expect?
- Raised: 2026-11-30 · Blocking: No (M3 persistence PR) · Affects: budget engine §4 and §7
  TV-011, SRS-BUD-008
- Finding: budget engine §4 says a revision row is appended only for a segment whose
  target changed ("same value → no revision"). TV-011 expects "4 rollover revision
  batches". When W1 of Feb 2027 becomes current, the rollover distributes 2.000.000 over
  the same four weeks again: every target stays 500.000, so §4 writes no revision. Only
  the rollovers into W2, W3 and W4 change targets: 3 batches.
- Options: (a) keep §4 as written; TV-011 means 4 rollovers, of which the first changes
  nothing (3 revision batches); (b) write a `week_rollover` revision for every segment a
  rollover touches, even with the same value (4 batches, more history rows).
- Recommendation: (a). History then only shows real changes, and the domain tests
  already follow §4. If accepted, TV-011's wording becomes "4 rollovers, 3 revision
  batches (the first changes nothing)".
- **Resolution (2026-11-30, Product Owner): (a).** TV-011 reworded in the budget engine
  spec (1.0.1).

### OQ-13 — Status of a week that spans two months
- Raised: 2026-12-01 · Blocking: No (before M4.2, weekly report) · Affects: budget engine
  §5, contract `Week.status`, SRS-RPT-002, S-11
- Finding: budget engine §5 says a week's `status` is "the status of the latest segment of
  the week". For the week 30 Nov – 6 Dec 2026 on Monday 30 Nov, the latest segment
  (1–6 Dec) has not started, so the week the household is living in reads `planned`
  ("Akan datang"), while its first segment (30 Nov) is `current`. From 1 Dec on, both
  readings agree. Weeks inside one month are not affected.
- Options: (a) keep §5: the last segment's status; (b) apply BR-005 to the whole week:
  `closed` if `week_end < today`, `current` if it contains today, `planned` if
  `week_start > today`.
- Recommendation: (b). The week containing today is always "Berjalan", which is what the
  overview week card and the weekly report table mean. If accepted, budget engine §5 and
  the contract's `Week` description change, with a reporting domain test for the split week.
- **Resolution (2026-12-01, Product Owner): (b).** Budget engine §5 (1.0.2) and the
  contract's `Week` description reworded; reporting's `WeekView` applies BR-005 to the
  whole week, with a domain test for the split week (M4.1, PR #20).

### OQ-14 — Amounts above 2^53 in the web app
- Raised: 2026-12-01 (M5.5, amounts parity fixture) · Blocking: No · Affects: ADR-0004,
  SRS-TRX-004, contract amount fields, ledger validation, web money helpers
- Finding: ADR-0004 says a TypeScript `number` is safe for money because the limits keep
  values below 2^53 (9 007 199 254 740 991). Two places break that:
  1. **Fixed in M5.5.** The BR-002 product q × p reaches 10^18. The S-06 preview computed
     it as a `number` and could differ from the backend by Rp1 (for example 397063.129 ×
     Rp56.235.531). The preview now uses `BigInt`; the results (≤ 10^15) are safe.
  2. **Open.** SRS-TRX-004 allows 100 items of up to 10^15 each, so a transaction total
     can reach 10^17. Monthly actuals and reports add many transactions together. Such
     amounts arrive as JSON numbers and lose precision in the browser, both when parsed
     and when shown. Real household amounts are many orders of magnitude smaller.
- Options:
  - (a) Add limits: item subtotal ≤ Rp1.000.000.000 and transaction total
    ≤ Rp100.000.000.000 (`out_of_range`). A month would then need more than 90 000
    maximal transactions to pass 2^53.
  - (b) Keep the limits. Amend ADR-0004 to say that values above 2^53 are possible but
    out of household scale, and that the web shows them approximately.
  - (c) Send amounts as JSON strings and use `BigInt` throughout the web app.
- Recommendation: (a). It is one validation rule, with no format change, and it makes
  ADR-0004's statement true again. If accepted, these change together:
  - SRS-TRX-004;
  - the contract's item and transaction descriptions;
  - ledger domain validation and its tests;
  - the item cases above 10^9 in `contracts/fixtures/amounts.json`, which become
    `out_of_range` cases.
- **Resolution (2026-12-01, Product Owner): (a).** With at most 100 items, the subtotal
  limit alone keeps a transaction total ≤ Rp100.000.000.000, so only the subtotal is a
  new validation rule (`out_of_range` on `items[i].unit_price`); the total limit is a
  database check.
  - SRS 1.6.0 (SRS-TRX-004, BR-002 note), contract 1.11.0, ledger migration 0004
    (database schema 1.8.0), ledger domain, web entry validation, `amounts.json`.
  - The change also fixed a 500: a total-basis item with a tiny quantity derives a unit
    price up to 10^12, which the old `ck_items_price` (≤ 10^9) rejected. That check now
    allows 10^12.

### OQ-15 — Discounts and negative lines on receipts
- Raised: 2026-12-02 (PRD MVP 2) · Blocking: SRS MVP 2 · Affects: BR-002, SRS-TRX-004,
  entry parser, table formats, ledger validation
- Context: minimarket receipts often have promo lines such as `DISKON -2.000` or
  `HEMAT 1.500` under an item. BR-002 allows only non-negative prices, so such a line
  cannot be stored as an item today.
- Options:
  - (a) Fold the discount into the item above it (its line total becomes the paid
    amount). No model change; the original price is lost.
  - (b) Allow items with a negative subtotal (a `discount` line). Model, contract and
    BR-002 change; reports stay correct because totals still sum the items.
  - (c) Ignore discount lines and warn that the total differs from the receipt.
- Recommendation: (a). It keeps BR-002 and the totals exact, and the paid amount is what
  budgets need. The draft shows "diskon Rp2.000 digabung ke Telur" so nothing is silent.
- **Resolution (2026-12-02, Product Owner): (a).** BR-002 is unchanged. PRD MVP 2 FR-15.

### OQ-16 — Grouping imported rows into transactions
- Raised: 2026-12-02 (PRD MVP 2) · Blocking: SRS MVP 2 · Affects: FR-16, FR-19, import
- Context: a table can be one receipt (many items, one transaction) or a log of many
  separate expenses.
- Options:
  - (a) One transaction per row, always.
  - (b) Rows with the same date and the same store or receipt number form one
    transaction; rows without either are one transaction each.
  - (c) Pasted text and chat = one transaction; file import = (b).
- Recommendation: (c). A pasted receipt is one transaction (what the user expects), and a
  spreadsheet log keeps its rows apart unless it says they belong together. The preview
  shows the grouping and lets the user merge or split.
- **Resolution (2026-12-02, Product Owner): (c).** The preview lets the user merge or split groups. PRD MVP 2 FR-16, FR-19.

### OQ-17 — Household used by chat for a user with several
- Raised: 2026-12-02 (PRD MVP 2) · Blocking: No · Affects: FR-12, FR-16
- Context: OQ-11 lets the API add a user to a second household while the web opens the
  first one.
- Options:
  - (a) Chat uses the same household the web opens first.
  - (b) The user picks the household when linking; changeable in Profil.
  - (c) The bot asks every time.
- Recommendation: (a) for MVP 2, consistent with OQ-11 and no switcher (OQ-07); (b) when
  a switcher arrives.
- **Resolution (2026-12-02, Product Owner): (a).** Revisit with a household switcher. PRD MVP 2 FR-12.

### OQ-18 — Weekly recap while the API is not running
- Raised: 2026-12-02 (PRD MVP 2) · Blocking: No · Affects: FR-21, OQ-03
- Context: until deployment (OQ-09, on hold) the API runs only when the Product Owner's
  machine runs it, so Monday 07:00 may pass with no process to send the recap.
- Options:
  - (a) Send on Monday at 07:00 household time; if missed, send once at the next start
    within that week, then skip.
  - (b) Send only at the scheduled time; missed recaps are lost.
  - (c) Postpone FR-21 until deployment.
- Recommendation: (a). It needs only a "last sent week" per member and gives a useful
  recap even with a local API. After deployment it behaves like a normal schedule.
- **Resolution (2026-12-02, Product Owner): (a).** PRD MVP 2 FR-21.

### OQ-19 — Save chat entries without confirmation
- Raised: 2026-12-02 (PRD MVP 2) · Blocking: SRS MVP 2 · Affects: FR-15, FR-16, P1
- Options:
  - (a) Save immediately when the draft has no uncertain field; reply with the result and
    a **Batalkan** button. Ask only when something is uncertain.
  - (b) Always ask for confirmation.
  - (c) A per-user setting, default (a).
- Recommendation: (a). It is the fastest path (P1), matches the web toast-with-undo, and
  uncertain drafts are still confirmed.
- **Resolution (2026-12-02, Product Owner): (a).** PRD MVP 2 FR-15, FR-16.

### OQ-20 — Bare numbers below 1 000 in entry text
- Raised: 2026-12-02 (SRS MVP 2, BR-014) · Blocking: parser implementation · Affects:
  BR-014, PV-013, chat friction (P1)
- Context: in notes people often drop the `k`: `teh 10` usually means Rp10.000, but it
  could be Rp10 (rare) or a quantity. The SRS draft marks it `ambiguous_amount`
  (blocking), so the bot asks every time.
- Options:
  - (a) Always ask (current draft). Safe, but slow if the household writes this way often.
  - (b) Read a bare number below 1 000 as thousands (`10` → Rp10.000) with a note
    "dibaca Rp10.000"; Batalkan or a correction fixes the rare wrong case.
  - (c) (a) by default, with a per-household setting to switch to (b).
- Recommendation: (b) if the real-message corpus shows the household drops `k` often,
  else (a). Decide once the corpus is collected (first step of MVP 2 delivery); until
  then the SRS keeps (a).
- **Resolution (2026-12-03, Product Owner): (b).** In the first corpus (M7.0) every
  number below 1 000 written without `k` meant thousands (11 of 26 cases, e.g. `Kangkung
  10`, `Toge 4`, `Bensin 200`). SRS MVP 2 BR-014, PV-013, PRD MVP 2 D2-13.

### OQ-21 — Where the real-message corpus is kept
- Raised: 2026-12-02 (delivery plan MVP 2, M7.0) · Blocking: M7.0 · Affects: parser
  tests, CI, privacy (NFR-15)
- Context: the parser's accuracy target (≥ 90%, PRD MVP 2 §6) is measured on real lines
  from the household's notes and receipts. They show what the household buys, where and
  for how much. The repository is private (`wawanyente-ai/lumbung`).
- Options:
  - (a) Commit the corpus in the private repository as test data (for example
    `capture/internal/domain/parser/testdata/corpus.jsonl`); CI measures accuracy on
    every change.
  - (b) Commit a cleaned copy: store names, places and personal names replaced, prices
    and item names kept.
  - (c) Keep it outside the repository on the Product Owner's machine; the accuracy test
    runs only locally when the file is present, and CI checks only the PV vectors.
- Recommendation: (b). Item names, quantities and prices are what the parser needs;
  store and personal names add risk without adding coverage. CI can then guard
  accuracy on every change.
- **Resolution (2026-12-02, Product Owner): (b).** Delivery plan MVP 2 M7.0, M7.1.
### OQ-22 — Payday budget period: start day and switching
- Raised: 2026-12-06 (PRD MVP 3 FR-25) · Blocking: MVP 3 phase 3a · Affects: budget
  engine, budgeting, reporting, BR-004..BR-011
- Context: income arrives on payday (e.g. the 25th), so the household wants its budget
  month to run 25th → 24th. Weeks stay Monday–Sunday.
- Options for the start day: (a) any day 1–28; (b) 1–31 with short months clamped to
  their last day.
- Options for switching: (c) a new start day applies from the next period; the current
  period runs to its end, a one-off short or long transition period bridges the gap;
  (d) only when no budget exists yet.
- Recommendation: (a) + (c). 1–28 avoids February edge cases; past periods stay as they
  were (immutable history), and the transition period is shown once with its own budget.
- **Resolution (2026-12-06, Product Owner): (a) + (c).** PRD MVP 3 D3-08.

### OQ-23 — Meal plan granularity
- Raised: 2026-12-06 (PRD MVP 3 FR-31) · Blocking: phase 3c · Affects: planning module, UX
- Options: (a) one menu per day (several dishes); (b) per meal: sarapan, makan siang,
  makan malam, each optional; (c) per meal with household-defined meals.
- Recommendation: (b). It matches how menus are written, and an empty meal costs nothing
  to skip.
- **Resolution (2026-12-06, Product Owner): (b).** PRD MVP 3 D3-09.

### OQ-24 — Income by chat
- Raised: 2026-12-06 (PRD MVP 3 FR-24) · Blocking: phase 3a · Affects: parser BR-014..,
  chat classification SRS-CHT-002
- Context: `gaji 5jt` looks like an expense line today.
- Options: (a) a `+` prefix marks income (`+5jt gaji`); (b) income words (`gaji`,
  `pemasukan`, `transfer masuk`) mark income; (c) both, with (b) asking for confirmation
  before saving.
- Recommendation: (c). `+` is fast and unambiguous; words are natural but can collide
  with item names, so they ask first.
- **Resolution (2026-12-06, Product Owner): (c).** PRD MVP 3 D3-10.

### OQ-25 — Shopping list and stock
- Raised: 2026-12-06 (PRD MVP 3 FR-32) · Blocking: phase 3c · Affects: planning module
- Context: the vision says "unbought ingredients"; knowing what is at home needs pantry
  stock.
- Options: (a) no stock: the list is the planned ingredients for the range; the user
  ticks what is not needed; purchases recorded in the ledger tick items off; (b) a
  simple pantry list kept by hand.
- Store sections: (c) fixed sections (Pasar, Minimarket, Buah, Lainnya); (d) sections the
  household defines.
- Recommendation: (a) + (d) with (c) as defaults. Stock tracking is a lot of upkeep for
  little gain at home; sections differ per household.
- **Resolution (2026-12-06, Product Owner): (a) + (d), with (c) as default sections.** PRD MVP 3 D3-11.

### OQ-26 — Forecast method
- Raised: 2026-12-06 (PRD MVP 3 FR-28) · Blocking: phase 3b · Affects: reporting,
  golden vectors
- Options: (a) linear: spending so far ÷ days elapsed × days in period; (b) spending so
  far + the remaining weekly targets; (c) spending so far + the average daily spending of
  the last 3 periods for the days left, with large one-off purchases (above a threshold)
  counted once.
- Recommendation: (c). (a) swings with early big purchases; (b) assumes the plan holds;
  (c) uses the household's real rhythm and stays explainable.
- **Resolution (2026-12-06, Product Owner): (c).** PRD MVP 3 D3-12.

### OQ-27 — Roles and notification defaults
- Raised: 2026-12-06 (PRD MVP 3 §2, FR-33) · Blocking: phase 3a · Affects: §4 matrix
- Proposal: any member records income and plans meals and shopping; the owner manages
  income categories, the budget period, recipes shared by the household and store
  sections. Notifications: weekly recap on (as today), all others off until the member
  switches them on in Profil or by chat.
- Alternatives: income visible to the owner only; recipes editable by every member.
- Recommendation: the proposal. Everything stays household-shared as in MVP 1, and no one
  gets messages they did not ask for.
- **Resolution (2026-12-06, Product Owner): the proposal.** PRD MVP 3 D3-13.

### OQ-28 — MVP 3 phases
- Raised: 2026-12-06 (PRD MVP 3 §3.2) · Blocking: delivery plan MVP 3 · Affects: order
  of work
- Options: (a) 3a income + payday period → 3b trends, forecast, insights → 3c meals and
  shopping → 3d notifications; (b) meals and shopping first (3c), then the rest.
- Recommendation: (a). Income and the period change the data every later report reads;
  doing them first avoids reworking 3b. (b) suits the household if planning meals is the
  most wanted feature.
- **Resolution (2026-12-06, Product Owner): (a).** PRD MVP 3 D3-14.

### OQ-29 — Navigation with Dapur (six destinations)
- Raised: 2026-12-06 (UX spec MVP 3 §2) · Blocking: M12.0 (prototype) · Affects: UX spec
  navigation, web shell
- Context: the bottom bar holds five destinations (MVP 1.1); MVP 3 adds **Dapur** (menu,
  recipes, shopping).
- Options: (a) bar = Ringkasan, Transaksi, Dapur, Anggaran, Laporan; Pengaturan moves to
  the avatar menu in the header; (b) six items in the bar (smaller labels); (c) Dapur
  inside Laporan or Anggaran as a tab.
- Recommendation: (a). Pengaturan is used rarely; Dapur will be used daily. Six items
  crowd 390 px screens; hiding Dapur in another page buries a daily feature.
- **Resolution (2026-12-06, Product Owner): (a).** UX spec MVP 3 §2.

### OQ-30 — Future budgets when the start day changes
- Raised: 2026-12-06 (M12.3) · Blocking: no (the recommendation is implemented and easy to
  change) · Affects: BR-033, budgeting `ChangeStartDay`, database schema §6
- Context: the owner may set budgets up to 12 months ahead (SRS-BUD-002). A start-day
  change can move the dates of a future period that already has a budget (Januari 2027
  budget Rp3.000.000, then start day 1 → 25 makes 1–24 Jan a transition period), or make
  its start date no period start at all (a 25 Jan budget, then the change is cancelled).
  BR-033 and SRS-PER-004 protect only periods that began.
- Options: (a) keep the amount and spread it over the new dates (nothing in it started,
  like a budget change); a budget whose start is no longer a period start is kept but not
  shown; the owner sees the transition notice with the suggested amount and can adjust;
  (b) refuse the change while such a budget exists; (c) delete those future budgets.
- Recommendation: (a). (b) blocks AC-040-5 (change back after budgeting the transition
  period) with no way out, since budgets cannot be deleted; (c) loses the owner's input.
  (a) keeps every row: refitted allocations are marked `superseded_at`, their revisions
  stay (database schema §6).

### OQ-31 — Integrasi: one place in Pengaturan for chat channels
- Raised: 2026-12-17 (Product Owner request) · Blocking: yes, for the Integrasi work ·
  Affects: UX spec MVP 3 (new screen S-27), S-16 Profil Telegram card (M9.3), SRS-CHN-*
- Context: the Product Owner wants one web screen where connecting Telegram (and later
  other channels) is "fill something in and it works": their own account, who else may
  write to the household through the bot, groups, a button to open the bot in a private
  chat or add it to a group. Today only the Profil **Telegram** card exists: it links the
  caller's own account with a one-time code / `t.me/<bot>?start=<code>`; each member links
  themselves; groups get "use a private chat" (D2-10, SRS-CHN-007/009).
- Proposal (UX): Pengaturan → **Integrasi** (`/h/{id}/settings/integrations`), every
  member sees it; owner-only parts marked. Cards:
  1. **Telegram — akun saya**: today's Profil card moved here (Hubungkan, QR, status,
     Putuskan, Rekap mingguan). Profil keeps a one-line link "Atur di Integrasi".
  2. **Telegram — anggota rumah tangga**: each member with linked / not linked. For a
     member not linked: **Kirim undangan** makes that member's one-time link (OQ-32) and
     offers **Bagikan lewat WhatsApp** (opens `wa.me/?text=…`) and **Salin tautan**.
  3. **Telegram — grup** (OQ-34): **Tambahkan ke grup** (`t.me/<bot>?startgroup=<code>`),
     the linked group's name, **Lepaskan grup**.
  4. Buttons at the top: **Buka bot** (`t.me/<bot>`), and a "Segera" placeholder for
     other channels (WhatsApp etc.), not built.
- Options: (a) this screen, Profil card moved; (b) this screen and the Profil card kept
  as is (two places); (c) keep everything in Profil.
- Recommendation: (a).
- **Resolution (2026-12-17, Product Owner): (a).**

### OQ-32 — "Enter phone numbers" for other people
- Raised: 2026-12-17 · Blocking: yes · Affects: SRS-CHN-001..005, identity/household
- Context: the Bot API cannot find or message a user by phone number; a bot only learns a
  number when that user shares their contact with it (a `request_contact` button). A bot
  cannot start a conversation: the person must open the bot first.
- Options: (a) **per-person invite link**: the owner picks a member (or a new person, see
  OQ-33) and gets a one-time `t.me/<bot>?start=<code>` link (10 minutes is too short for
  sharing: 7 days, single use) to send by WhatsApp; the phone number, if typed, is only
  used to open `wa.me/<number>?text=<link>` and is not stored; (b) **contact share**: the
  owner stores phone numbers; a person who opens the bot presses "Bagikan nomor" and is
  linked when the number matches (phone numbers stored = personal data, NFR-14); (c) no
  invitations: each member links themselves as today.
- Recommendation: (a). It works with what Telegram allows, stores no phone numbers and
  reuses the link-code design (SRS-CHN-002) with a longer validity for invitations.
- **Resolution (2026-12-17, Product Owner): (a).**

### OQ-33 — Who may write to the household through the bot
- Raised: 2026-12-17 · Blocking: yes · Affects: authorization (constitution, SRS MVP 3
  §4), identity, household, ledger `created_by`
- Context: only household members can write today; every transaction has a creator user.
  "Other people may write" (e.g. a helper, a driver) means non-members.
- Options: (a) **members only**: other people are invited as household members first
  (existing invitation), and the Telegram invite comes with it; no authorization change;
  (b) **Pencatat** role: a new household role that can only record (and cancel its own
  entries) by chat, no web login, no questions about money; created by the owner with a
  name; needs an identity user without email and an ADR; (c) entries by a non-member are
  recorded under the owner's name with "via <nama>" in the description.
- Recommendation: (a) now, (b) later if needed. (b) is a real authorization change
  (new role, users without email, what they may see); (c) hides who recorded.
- **Resolution (2026-12-17, Product Owner): (a).**

### OQ-34 — Telegram groups
- Raised: 2026-12-17 · Blocking: yes (for groups) · Affects: D2-10, SRS-CHN-007/009,
  ADR-0026 (needs a new ADR), the update log and rate limits
- Context: a family group with the bot is the Product Owner's wish. Decisions: which
  household a group writes to; who in the group may record; whether the bot replies in
  the group; and privacy mode — with Telegram's default privacy mode a bot in a group
  receives only commands, replies to its own messages and mentions, so a plain
  "teh 10k" never reaches it unless privacy mode is turned off in BotFather (once, by the
  bot owner) or the bot is a group admin.
- Options: (a) keep private chats only (today); (b) **one group ↔ one household**: an
  owner adds the bot with **Tambahkan ke grup** (`startgroup` code binds the group to the
  household); in the group, only messages from linked members of that household are read
  (others ignored silently); the bot answers as a reply to the message in the group;
  drafts, Batalkan and corrections work per sender as in private; the weekly recap and
  reminders stay private; privacy mode off (the Product Owner turns it off in BotFather);
  (c) as (b) but with privacy mode on: members write `/catat teh 10k` or mention the bot.
- Recommendation: (b). (c) is safer for chatter but makes recording slower than private
  chat, which defeats the purpose of a group.
- **Resolution (2026-12-17, Product Owner): (b).**
