---
id: DELIVERY-PLAN-MVP3
title: Delivery Plan — MVP 3
status: Accepted
version: 1.3.0
owner: Product Owner
last_updated: 2026-12-06
related: [PRD-MVP3, SRS-MVP3, US-MVP3, DELIVERY-PLAN-MVP2, TEST-STRATEGY]
---

# Delivery Plan — MVP 3

Same working rules as the [MVP 1](delivery-plan.md) and [MVP 2](delivery-plan-mvp2.md)
plans: phases are gated (AGENTS.md §8), no dates are committed, each milestone is split
into reviewable PRs, every feature PR ships its tests including a Playwright E2E journey,
and a full regression run closes each milestone. Deployment (OQ-09) stays on hold; the API
runs on the Product Owner's machine (PRD MVP 3 D3-06).

## Phase 0 (MVP 3) — Planning documents (done 2026-12-06)

| Document | Status |
| -------- | ------ |
| [PRD MVP 3](../01-product/prd-mvp3.md) | Accepted 1.0.0 (D3-01..D3-14) |
| [SRS MVP 3](../02-requirements/srs-mvp3.md) | Accepted 1.0.0 |
| [User stories MVP 3](../02-requirements/user-stories-mvp3.md) | Accepted 1.0.0 |
| [Budget engine §9](../04-domain/budget-engine.md) (TV-013..TV-018) | Accepted 1.1.0 |
| ADR-0031..ADR-0034 | Accepted 2026-12-06 |
| [UX spec MVP 3](../07-design/ux-specification-mvp3.md) | Accepted 1.0.0 (prototype in M12.0) |
| This plan | Accepted 1.0.0 |

**Exit:** all of the above `Accepted` by the Product Owner (OQ-22..OQ-29 resolved 2026-12-06).

## Phase 1 (MVP 3) — Design

| PR | Work | Done when |
| -- | ---- | --------- |
| M12.0 | Prototype screens S-21..S-26, S-05 cards, S-06 type switch, navigation per OQ-29, `income` color token; S-20 additions as chat previews | UX spec MVP 3 `Accepted`; prototype reviewed by the Product Owner |

## Phase 3 (MVP 3) — Milestones

Order (D3-14): income and the budget period change the data every later feature reads;
trends, the forecast and insights come next; meals and shopping are independent and use
item history; reminders need both.

### M12 — Income and the budget period (3a)

| PR | Work | Done when |
| -- | ---- | --------- |
| M12.1 | Ledger income: `type = income`, income categories (`kind`, defaults Gaji/Usaha/Lainnya), every spending query keeps `type = expense` (SRS-INC-004); contract; S-06 type switch, S-08 income rows and filter, S-14 tabs | integration tests incl. "income never in spending" across ledger, budgeting and reporting; Playwright **E2E-16** (record income, it is not in the week actual, filter) |
| M12.2 | Income by chat (BR-036), `sisa uang`, S-05 **Pemasukan & sisa** (SRS-INC-006) | tests for US-039, US-041 |
| M12.3 | Budget period (ADR-0031): kernel `Period` as a date range, budgeting period settings and transition periods, data migration of period keys, API path forms | golden vectors TV-013..TV-018 and TV-001..TV-012 unchanged; migration test on a copy of real data |
| M12.4 | Periods in reporting, the recap and questions; S-22; labels by range | Playwright **E2E-17** (change the start day, transition period shown, budget set for it) |

### M13 — Trends, forecast, insights (3b)

| PR | Work | Done when |
| -- | ---- | --------- |
| M13.0 | Calibration data: the household's history (at least 3 periods) checked against BR-034 and BR-035 thresholds; adjustments recorded in SRS MVP 3 | thresholds agreed with the Product Owner |
| M13.1 | Trends (SRS-TRD-001..003), S-21 | tests for US-042; Playwright **E2E-18** (trend chart and table, category picker) |
| M13.2 | Forecast (BR-034) with golden vectors FV-01..; S-05 card with "Dari mana angka ini?"; `perkiraan akhir bulan` | FV vectors; tests for US-043 |
| M13.3 | Insight rules (BR-035) with golden vectors IV-01..; dismissals (reporting schema, ADR-0034); S-05 **Temuan**; recap lines; `ada saran?` | IV vectors; tests for US-044; Playwright **E2E-19** (finding shown, dismissed, not shown again) |

### M14 — Meals and shopping (3c)

| PR | Work | Done when |
| -- | ---- | --------- |
| M14.1 | `planning` module (ADR-0032): store sections, recipes with estimated cost; S-24 | tests for US-045 |
| M14.2 | Meal plan per day and meal; S-23 week view, copy week; `masak apa hari ini` | tests for US-046 |
| M14.3 | Shopping lists from the plan, ticking by ledger purchases (BR-037, ledger `PurchaseReader`); S-25 Daftar | tests for US-047; Playwright **E2E-20** (plan → list → record a purchase → line ticked) |
| M14.4 | Monthly shopping plan; S-25 Rencana bulanan | tests for US-048; Playwright **E2E-21** (plan item, purchase ticks a time, totals) |

### M15 — Reminders by chat (3d)

| PR | Work | Done when |
| -- | ---- | --------- |
| M15.1 | Switches and times (ADR-0033), S-26, `/pengingat` | tests for AC-049-5, AC-049-6 |
| M15.2 | Timed reminders (menu, shopping) with catch-up within the day | test-clock tests for AC-049-1, 2, 4 |
| M15.3 | Crossing alerts from ledger events, hourly safety check | tests for AC-049-3; Playwright **E2E-22** (switch on in Profil, cross the target, the alert reaches the fake Bot API once) |

### M17 — Photo entry (D3-15, added 2026-12-17)

Independent of M12–M16; the Product Owner asked for it before them.

| PR | Work | Done when |
| -- | ---- | --------- |
| M17.1 | ADR-0035; capture `domain/photo` (BR-039, one function per step), OCR client and fake, `parseEntryPhoto` (contract), S-06 mode **Foto** | BR-039 table tests (PH-*), client tests against a fake server, integration test through HTTP; Playwright **E2E-23** |
| M17.2 | Telegram photos with a caption (SRS-PHO-006): download through the Bot API, the same use case, bot replies as for text | chat tests with the fake Bot API |

### M16 — Hardening

| PR | Work | Done when |
| -- | ---- | --------- |
| M16.1 | Authorization: every new operation and chat path (SRS MVP 3 §4) | authz suites green |
| M16.2 | Performance: NFR-18 (trends, forecast, insights with 10k transactions) in `make perf` | perf job green |
| M16.3 | Accessibility: axe scans of S-21..S-26 and the new S-05 cards | a11y suite green |
| M16.4 | Release readiness MVP 3 | SRS MVP 3 §8 met except deployment |

## Proposed E2E journeys

| ID | Journey |
| -- | ------- |
| E2E-16 | Record income on the web → shown with "+" in Transaksi → the week actual unchanged → filter Pemasukan |
| E2E-17 | Owner sets start day 25 → transition period announced → budget set for it → Anggaran shows its weeks |
| E2E-18 | Laporan → Tren: 12 periods, average, category picker |
| E2E-19 | A finding on Ringkasan → Dari mana angka ini? → Sembunyikan → gone after reload |
| E2E-20 | Plan two days → Buat daftar belanja → record a purchase → its line ticked |
| E2E-21 | Monthly plan item 3× → a purchase ticks one → totals update |
| E2E-23 | S-06 **Foto**: a QRIS proof with caption `bensin` → form filled → saved; a photo with nothing read → text mode |
| E2E-24 | Telegram: a QRIS proof photo with caption `bensin` to the fake bot → "Tercatat" with Batalkan → in Transaksi |
| E2E-22 | Switch on the target alert in Profil → cross the target → one alert at the fake Bot API |

## Progress

| Date | Note |
| ---- | ---- |
| 2026-12-17 | M17.2 (branch `claude/telegram-photo-13f76c`): Telegram photos (SRS-PHO-006). Adapter picks the size closest to 1600 px within 1 MiB, `getFile` + download without the token in errors; `HandleUpdate` reads a linked member's photo before its transaction with `ParsePhoto.Read` (same BR-039 reading as the web), then records it with **Batalkan** or asks with quick fixes; nothing read / cannot open / OCR off get their own replies (S-20 additions). Capture migration 0010 (`chat_drafts.description`, outcomes `photo_unread`, `photo_unavailable`). Fake Bot API: `photo_name`, `getFile`, file download. Tests: `TestPickPhoto`, `TestClient_PhotoKeepsTokenOut`, `TestChat_Photo_SRSPHO006` (fake Bot API + `OCR_FAKE`), Playwright **E2E-24**. |
| 2026-12-17 | M17.1 (branch `feat/capture-photo-entry`, D3-15 added by the Product Owner): ADR-0035 (accepted by the Product Owner 2026-12-17); capture `domain/photo` (BR-039, one function per step), OCR client for `ocr-struk` and the test-mode fake (`OCR_FAKE`), `parseEntryPhoto` (contract 1.23.0, 503 `ocr_unavailable`; kernel `apperr.Unavailable`), config `OCR_URL`/`OCR_FAKE`; web S-06 mode **Foto** (photo shrunk to 1600 px JPEG, caption, "Tulis sendiri" fallback). Tests: BR-039 table tests, client tests against a fake ocr-struk, `TestParsePhoto_*` through HTTP (AC-050-1..5, authorization, contract), Playwright **E2E-23**. Checked by hand against the real `ocr-struk` with sample images. Not done: Telegram photos (M17.2). |
| 2026-12-06 | M12.3 (branch `feat/budget-period`): kernel `calendar.Period` is a date range `[Start, End]` keyed by `Start` (`Month`, `PeriodOf`, `NextDayOn`); budgeting migration 0003 (budgets keyed by `period_start` with `period_end`, `period_changes`, allocation `superseded_at`); `Timeline` with `ChangeStartDay` and `SuggestedBudget` (BR-033); `GET`/`PUT /budget-period`, `DELETE /budget-period/pending-change` (owner), period path values `YYYY-MM-DD` or `YYYY-MM`, 422 `not_period_start`, `period_start`/`period_end` on budgets (contract 1.21.0); `PeriodReader` contract for M12.4; corrections use the household's period. OQ-30 raised, recommendation (a) implemented. Reporting, capture and the web still use calendar months (M12.4). Tests: golden vectors TV-013..TV-018 (TV-001..TV-012 unchanged), `TestPeriods_US040` (AC-040-1..3, 5, 6 through HTTP), `TestPeriods_Authorization`, `TestMigration0003_PeriodKeys`; migration up and down run on a copy of the Product Owner's data (3 budgets, every amount, revision and target identical). |
| 2026-12-06 | M12.2 (branch `feat/income-chat`): ledger `IncomeReader` and `HistoryReader.Income`, `TransactionWriter.RecordIncome`/`UpdateIncome`; reporting `savings` on the dashboard (income, spending, net, rate; contract 1.20.0) and on `OverviewReader`; capture parser `ParseIncome`/`LooksLikeIncome` (BR-036), chat income with **Batalkan**, "Ini pemasukan?" with **Pemasukan**/**Pengeluaran**, income corrections, `sisa uang`/`pemasukan bulan ini` (SRS-CHT-015); web S-05 **Pemasukan & sisa** with the empty state and **Catat pemasukan**. SRS MVP 3 1.0.1 (BR-036 made precise). Tests: parser and chat unit tests, `TestChat_Income_US039`, `TestChat_SavingsQuestion_US041`, `TestDashboard_Savings_US041`, Playwright E2E-16b. |
| 2026-12-06 | M12.1 (branch `feat/ledger-income`): ledger migration 0006 (`kind`, income `type` with no items, defaults Gaji/Usaha/Lainnya), `POST /incomes`, `kind` and `type` filters, `income_amount` in the list summary, `amount` on income updates (contract 1.19.0); spending reads filter `type = 'expense'`; web S-06 type switch and income form, S-08 income rows and **Jenis** filter, S-09 income detail, S-14 tabs. Tests: `TestLedger_Income` (income never in spending: Actual, ByDay, ByCategory, Recent, TopItems, events), unit tests, Playwright **E2E-16**. |
| 2026-12-06 | M12.0 (branch `design/mvp3-prototype`): prototype screens S-21..S-26, the S-05 cards, the S-06 type switch and navigation with Dapur (OQ-29); tokens 2.3.0 (`income-*`, aliases of `primary-*`); design system 1.5.0; style guide section. Checks: overflow and error scan `[]` on both viewports and all states including the new routes; light and dark. Approved by the Product Owner and merged (#54). |
| 2026-12-06 | All MVP 3 planning documents and ADR-0031..ADR-0034 accepted by the Product Owner; M12.0 (prototype) next. |
| 2026-12-06 | Planning documents drafted from the Product Owner's scope (D3-01..D3-07) and OQ-22..OQ-28 resolutions (D3-08..D3-14). OQ-29 resolved (a): Dapur in the bottom bar, Pengaturan in the avatar menu. |
