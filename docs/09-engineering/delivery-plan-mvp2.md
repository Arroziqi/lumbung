---
id: DELIVERY-PLAN-MVP2
title: Delivery Plan — MVP 2
status: Accepted
version: 1.20.0
owner: Product Owner
last_updated: 2026-12-03
related: [PRD-MVP2, SRS-MVP2, US-MVP2, DELIVERY-PLAN, TEST-STRATEGY]
---

# Delivery Plan — MVP 2

Same working rules as the [MVP 1 delivery plan](delivery-plan.md): phases are gated
(AGENTS.md §8), no dates are committed, each milestone is split into reviewable PRs, and
**every feature PR ships its tests including a Playwright E2E journey**; a full
regression run closes each milestone. A milestone starts only when the Product Owner
says so.

Production deployment (OQ-09) and with it the MVP 1 release and pilot stay **on hold
until the end** (Product Owner, 2026-12-02). Everything below runs with the API on the
Product Owner's machine (PRD MVP 2 §3.4).

## Phase 0 (MVP 2) — Planning documents (done 2026-12-02)

| Document | Status |
| -------- | ------ |
| [PRD MVP 2](../01-product/prd-mvp2.md) | Accepted 1.0.0 (decisions D2-01..D2-12) |
| [SRS MVP 2](../02-requirements/srs-mvp2.md) | Accepted 1.0.0 |
| [User stories MVP 2](../02-requirements/user-stories-mvp2.md) | Accepted 1.0.0 |
| ADR-0025..ADR-0028 | Accepted 2026-12-02 |
| [UX spec MVP 2](../07-design/ux-specification-mvp2.md) + prototype | Accepted 1.0.0 |
| This plan | Accepted 1.0.0 |

**Exit:** PRD, SRS, stories, UX spec and this plan `Accepted` by the Product Owner
(OQ-21 resolved 2026-12-02). OQ-20 is decided in M7.0 (it needs the corpus), and blocks only the
parser PR.

## Phase 3 (MVP 2) — Milestones

Order rationale: the parser is the core of every input path and needs nothing external,
so it comes first with the web text mode that shows it. Import reuses the parser's
table rules and the ledger write contract. Telegram needs links, the update log, the
reply outbox and the job runner, so it comes after the shared pieces exist. Questions
and the recap only read existing reports and come last.

| Milestone | Scope | Stories |
| --------- | ----- | ------- |
| M7 Parser and web text entry | corpus, `capture` module, parser, `parseEntry`, ledger write contract, S-06 text mode, price change badges (FR-23) | US-026, US-027, US-037 |
| M8 Import | XLSX/CSV reading, import API, S-19 | US-032..US-034 |
| M9 Telegram: link and chat recording | links, Telegram adapter, update log, outbox, job runner, record/confirm/cancel/correct | US-024, US-025, US-028..US-031 |
| M10 Assistant | questions, weekly recap (with price rises), monthly "Harga berubah" section, cleanup jobs | US-035, US-036, US-037 |
| M11 Hardening | authorization, performance, accessibility, corpus accuracy, release criteria (SRS MVP 2 §8) | release criteria |

### M7 — Parser and web text entry

| PR | Work | Done when |
| -- | ---- | --------- |
| M7.0 | **Corpus.** Collect at least 200 real lines from the household's notes and receipts (OCR tables included), each with its intended result, as a cleaned copy in `contracts/fixtures/entry-corpus.jsonl` (format and cleaning rules: `entry-corpus.md`; shared by the Go parser and the prototype, like `amounts.json`) (OQ-21 (b): store, place and personal names replaced; item names, quantities and prices kept). Measure how often `k` is dropped → decide OQ-20. | Corpus file reviewed by the Product Owner; OQ-20 resolved |
| M7.1 | `capture` module from the template (ADR-0025); pure parser package `capture/internal/domain/parser` implementing BR-014..BR-022, BR-029, BR-030 with table tests for PV-001..PV-039 and the corpus (accuracy printed by the test; gate ≥ 90%, PRD MVP 2 §6); prototype `parser.js` as a behavior reference only | `make check` green; PV 100%; corpus ≥ 90% |
| M7.2 | Ledger `HistoryReader.Snapshot`; `source = telegram` allowed (migration 0005, SRS-TRX-015); price change on transaction reads (SRS-TRX-018, BR-031); contract `parseEntry` (contract-first). The write contract (`TransactionWriter`, SRS-TRX-016/017) moves to its first user (M8.2 `RecordMany`, M9.4 `Record`/`Update`/`Delete`) and `PriceChanges` (SRS-TRX-019) to M10.2 (constitution A6) | integration tests incl. authorization matrix rows; contract checks |
| M7.3 | Web: S-06 mode switch, text panel, draft view with issue notes and fixes, Lumbung table help and prompt (UX spec MVP 2 §3.1); price change badge on the draft, S-08 and S-09 (§3.5) | Playwright **E2E-10** (US-026: text → draft → fix → save) and **E2E-11** (US-027: pasted receipt with discount and total mismatch); a11y scan includes the text mode and a draft with issues |

### M8 — Import

| PR | Work | Done when |
| -- | ---- | --------- |
| M8.1 | XLSX reader (ADR-0028) with fixtures from Excel, LibreOffice and Google Sheets, bad-file cases and a fuzz test; CSV reading (SRS-IMP-003) | reader tests green; fuzz runs in CI for a bounded time |
| M8.2 | Import API: start (upload/paste, including a pasted WhatsApp export with one group per message, BR-030), mapping, preview (BR-022, BR-023), row fixes, skip, merge/split, confirm via a new ledger `TransactionWriter.RecordMany` (SRS-TRX-017; one DB transaction), content hash and duplicate warning, idempotency key, upload expiry | integration tests incl. 1 000-row preview ≤ 2 s (SRS-IMP-010) and the all-or-nothing confirm |
| M8.3 | Web: S-19 three steps; **Impor** on Transaksi | Playwright **E2E-12** (US-032..US-034: CSV + pasted range, fix and skip rows, merge, save, re-import warning) |

### M9 — Telegram: link and chat recording

Order changed with the Product Owner on 2026-12-03: the adapter comes before linking,
because `/start <code>` needs a bot that receives and replies; M9.4 is split in two.

| PR | Work | Done when |
| -- | ---- | --------- |
| M9.1 | Job runner `platform/jobs` (ADR-0027) with test-clock tests | runner tests green |
| M9.2 | Telegram adapter (ADR-0026): Bot API client, long poller with advisory lock, update log, offset after commit, reply outbox delivered and retried by the job runner (`retry_after` respected), disabled mode without a token; fake Bot API inside the API behind `APP_ENV=test` (it points `TELEGRAM_API_BASE` at itself; E2E sends messages and reads replies through test-only endpoints; ADR-0020 amended) | adapter tests against the fake; restart and redelivery tests (SRS-CHT-009) |
| M9.3 | Channel links: link codes, `/start` and `/putus`, link status API, group and unlinked replies; S-16 Telegram card with the QR from the `qrcode` npm package (tech-radar row and ADR note) | Playwright **E2E-13** (US-024: create code, link through the fake Bot API, unlink) |
| M9.4a | Chat recording through a new ledger `TransactionWriter` (`Record`, `Delete`; SRS-TRX-016): classification, record at once; drafts with blocking issues fixed by a typed correction (the BR-025 correction grammar, applied to drafts) or a quick-fix button, recorded as soon as no blocking issue is left, **Buang**, 24 h expiry; **Batalkan** and `batal`, also as a reply to a bot message (the outbox keeps the message ID Telegram returns); bot message catalogue | integration tests for US-028, US-029, US-030; Playwright **E2E-14** (message → recorded → visible on the web dashboard → Batalkan) |
| M9.4b | Corrections of recorded transactions through ledger `TransactionWriter.Update` (BR-025, one retry on a version conflict), rate limit, photo/file replies, `/bantuan`, message text cleanup job (30 days) | integration tests for US-031; full E2E regression |

### M10 — Assistant

| PR | Work | Done when |
| -- | ---- | --------- |
| M10.1 | Questions (BR-026) answered from reporting's contract | tests for every AC of US-035 |
| M10.2a | Weekly recap job (BR-027, D2-11) with catch-up and `last_recap_week`; `/rekap` commands and the Profil toggle (contract `updateTelegramLink`); reporting `RecapReader` | test-clock tests for AC-036-1..7; Playwright **E2E-15** (recap toggle in Profil; recap delivered to the fake Bot API at the test clock's Monday) |
| M10.2b | Ledger `PriceChanges` (SRS-TRX-019); monthly report section "Harga berubah bulan ini" (SRS-PRC-004, web S-09/S-10 as specified); price rises line in the recap (SRS-PRC-005) | integration tests for BR-031 rule 5; monthly report E2E assertion |

### M11 — Hardening

| PR | Work | Done when |
| -- | ---- | --------- |
| M11.1 | Authorization gate covers every new operation and every chat path (SRS MVP 2 §4) | authz suite green |
| M11.2 | Performance: NFR-11 (parse 50 lines ≤ 50 ms, import preview 1 000 rows ≤ 2 s) and NFR-12 (reply ≤ 2 s) added to `make perf` | perf job green |
| M11.3 | Accessibility: axe scan of S-06 text mode, S-16 Telegram card, S-19 steps on both viewports | a11y suite green |
| M11.4 | Release readiness for MVP 2: traceability, corpus accuracy report, manual scenarios MT-CP-* | SRS MVP 2 §8 criteria met except deployment |

## Phase 4 — Validation and release (MVP 1 + MVP 2, on hold)

Starts when the Product Owner lifts the hold:

1. Decide OQ-09 (API host at Rp0) and deploy per the [runbook](deployment.md).
2. Switch Telegram from long polling to the webhook by configuration (ADR-0026 rule 5).
3. MVP 1 SRS §8 and MVP 2 SRS §8 release criteria on the deployed system, including
   production latency for NFR-01.
4. Four-week real-usage pilot (vision §7, PRD MVP 2 §6).
5. WhatsApp (MVP 2.x, PRD MVP 2 §3.3) only after this.

## Proposed E2E journeys (to be added to the testing strategy with M7)

| ID | Journey |
| -- | ------- |
| E2E-10 | Text entry: `ayam setengah kilo 24k` + `kangkung 10` (read as Rp10.000) + an item with an issue → fix → save → dashboard updates; a repeated item shows its price badge |
| E2E-11 | Pasted receipt table with discount and TOTAL → draft with mismatch warning → save |
| E2E-12 | Import: CSV and pasted range → mapping → fix/skip/merge → save → re-import warning |
| E2E-13 | Link Telegram through the fake Bot API → status in Profil → unlink |
| E2E-14 | Chat `teh 10k` → recorded → visible on the web → Batalkan |
| E2E-15 | Weekly recap toggle and delivery at the test-clock Monday |

## Progress

| Date | Note |
| ---- | ---- |
| 2026-12-02 | Planning documents drafted; ADR-0025..ADR-0028 accepted; prototype with parser passing PV-001..PV-031. OQ-21 resolved (b). |
| 2026-12-02 | Accepted by the Product Owner (1.0.0). Implementation starts with M7.0 when the Product Owner says so. |
| 2026-12-03 | M7.0: first corpus from the Product Owner's notes, chats and receipts (26 cases, `contracts/fixtures/entry-corpus.jsonl`). Prototype accuracy 15,4% → 50% after OQ-20 (b). Gaps became rules: BR-020 receipt mode, BR-029 notes-app habits, BR-030 WhatsApp export (PV-032..PV-038). New: FR-23 price change badges (BR-031, US-037). Monthly shopping plans moved to MVP 4. The corpus is below the 200 lines planned; more lines are added as the household records. |
| 2026-12-03 | M7.1 (branch `feat/capture-parser`): `capture` module scaffolded and registered (empty `capture` schema); pure Go parser `capture/internal/domain/parser` (BR-014..BR-022, BR-029, BR-030, BR-031 price change from the history snapshot). Tests: PV-001..PV-039 all pass, corpus 26/26 (100%, gate ≥ 90%; the rules were written from this same corpus, so new real lines are the real test), rule tests, 50 lines ≈ 1 ms (SRS-PRS-007 ≤ 50 ms); parser coverage 93,2%, domain+kernel 95,9%. SRS 1.2.0 refinements from the implementation. Not done: HTTP `parseEntry`, ledger write contract (M7.2), web (M7.3). |
| 2026-12-03 | M7.2 (branch `feat/ledger-write-contract-parse-entry`): contract 1.12.0 (`parseEntry`, `Item.price_change`, `source` web/telegram); ledger migration 0005, `HistoryReader.Snapshot`, previous-purchase query (BR-031) on detail and list; capture `ParseEntry` use case and HTTP handler; `capture` in the authorization gate. Integration tests with contract checks and the matrix; database schema 1.10.0. Scope change: write contract to M8/M9, `PriceChanges` to M10 (A6). |
| 2026-12-03 | M7.3 (branch `feat/web-text-entry-price-badges`): web feature `capture` (parseEntry hook, Tulis atau tempel panel, IssueNote); S-06 mode switch (remembered), draft in the normal form with issues on their fields, fixes, notes, warnings, Simpan blocked while issues remain; `PriceChangeBadge` (shared) on the draft, S-08 rows (largest + "+N") and S-09 items; `Notice` warning tone; `alert` icon. Tests: units and components, E2E-10 and E2E-11 on both viewports, a11y scan of the text mode, a draft with issues and a badge; full E2E regression 42/42. **M7 done.** Interim: a multi-message WhatsApp export loads its first message until S-19 (M8). |
| 2026-12-03 | M8 started. PR order agreed with the Product Owner: M8.1 readers → M8.2a import start, mapping and preview (with the `capture` tables and upload expiry) → M8.2b fixes, skip, merge/split and confirm through ledger `RecordMany` → M8.3 web S-19. M8.2 design agreed: the import is a server-side record holding the upload (`bytea`, ≤ 1 MB, `expires_at` = 24 h) while mapping, fixes, skips and merges travel in the preview/confirm request and are recomputed on confirm; until the job runner (M9.1) expired imports are filtered on read and deleted when a new import starts, and scheduled deletion joins the M10 cleanup jobs. |
| 2026-12-03 | M8.1 (branch `feat/capture-xlsx-csv-readers`): `capture/internal/domain/sheet` (table, SRS-IMP-002 limits, Excel serial dates), `capture/internal/adapters/xlsx` (ADR-0028: standard library only, cached values, ZIP bomb/DOCTYPE/path guards) and `capture/internal/adapters/delimited` (CSV and pasted ranges, SRS-IMP-003). Tests: producer fixtures in the layout of Excel (also 1904), LibreOffice and Google Sheets with one expected table, 31 bad-file cases, limits; `FuzzRead` and `FuzzReadCSV` in `make fuzz`, 30 s each in CI `api / check`; archtest rule keeps the readers on the standard library. Not done: the fixtures are reconstructions (no Excel, LibreOffice or Google Sheets on the build machine); real exports of the table in `testdata/README.md` can replace them. Nothing calls the readers yet (M8.2a). |
| 2026-12-03 | M8.2a (branch `feat/capture-import-preview`): contract 1.13.0 `startImport` (the body is the file or pasted text, so it fits the 1 MiB body limit), `getImport` (sheet choice), `previewImport`; capture migration 0002 `imports` (creator only, 24 h, content hash; database schema 1.11.0); domain `importing` (mapping proposal and checks, per-row dates incl. serial dates, BR-023 grouping, newest first, ≤ 100 items, WhatsApp export one group per message) reusing the parser's table rules (`ProposeMapping`, `ParseRows`, `DateOf`). Decision D2-16 (Product Owner): numbers in table cells are read as written, as S-06 tables already did; XLSX number cells used as stored (PRD 1.2.0, SRS 1.3.0). Tests: domain 100%, app with fakes, HTTP integration with contract checks and the authorization matrix (an import is its creator's), validation codes, expiry; 1 000-row preview ≈ 30 ms locally (SRS-IMP-010 ≤ 2 s, `make perf`). Not done: fixes, skip, merge/split, confirm, duplicate warning (M8.2b); web (M8.3). |
| 2026-12-03 | M8.2b (branch `feat/capture-import-confirm`): ledger `TransactionWriter.RecordMany` (SRS-TRX-016 first call, SRS-TRX-017; validation of every input first, one unit of work, one event per transaction); contract 1.14.0 `confirmImport` (`Idempotency-Key`), edits in the preview and confirm body (`fixes`, `skip`, `joins`, `splits`), `Import.duplicate`; capture migration 0003 `import_records` (database schema 1.12.0). Tests: ledger unit, domain edits, HTTP integration with contract checks and the authorization matrix: fix/skip/join/confirm, repeat key, duplicate warning, blocking issues, all-or-nothing with an injected failure after the ledger wrote, concurrent confirmations. Not done: web S-19 and E2E-12 (M8.3). |
| 2026-12-03 | M8.3 (branch `feat/web-import-s19`): web S-19 Impor in feature `capture` (`/h/{id}/transactions/import`): 1 Sumber (file or paste, default date), 2 Kolom (proposed mapping, sheet choice), 3 Periksa (summary, duplicate warning, groups newest first, fix in place, Lewati/Pakai, Gabung dengan atas, Pisahkan, sticky Simpan semua with an idempotency key per attempt); **Impor** on Transaksi, which then opens filtered to the imported dates with the toast; S-06 hands a multi-message WhatsApp export or more than 100 items to S-19 (the interim first-message load is gone). API: an unreadable-cell issue names its column, and a WhatsApp group takes a category fix (contract 1.14.1). Tests: units, Playwright **E2E-12** (two tests, both viewports) with an a11y scan of S-19; full E2E regression 46/46. UX spec MVP 2 1.2.0. **M8 done.** |
| 2026-12-03 | M9 started. Agreed with the Product Owner: PR order above (adapter before linking, M9.4 split), fake Bot API inside the API behind `APP_ENV=test`, the `qrcode` npm package for the S-16 QR, and a real bot token only for manual tries (in `.env`, never shared). M9.1 (branch `feat/platform-jobs`): `platform/jobs` runner (catch-up run after a start delay, fixed interval, `pg_try_advisory_xact_lock` per job name, each run one transaction, panics rolled back, shutdown waits for a run in progress, per-run timeout); bootstrap registers modules' `Jobs()` and starts and stops the runner with the server. Tests: scheduling with a fake timer, outcomes and logs, two instances on PostgreSQL (one skipped while the other runs, the lock released at commit), rollback, the test clock. No job is registered yet: the first ones (reply retry) come with M9.2. |
| 2026-12-03 | M9.2 (branch `feat/capture-telegram-adapter`): Telegram adapter per ADR-0026 (Bot API client on `net/http`, poller with a session advisory lock, offset after commit, backoff, stop on 401); capture migration 0004 (`telegram_updates`, `outbox`; database schema 1.13.0); `HandleUpdate` (one transaction: log + replies; unlinked → linking instructions, groups → private chat only) and `DeliverReplies` (SKIP LOCKED, backoff, `retry_after`, 400/403 and 24 h → failed); job `capture.reply-retry` every 5 s; config `TELEGRAM_BOT_TOKEN`, `TELEGRAM_API_BASE`, `TELEGRAM_FAKE`; ADR-0029 (fake Bot API inside the API in test mode). Tests: client against the fake (errors, no token in errors), poller flow, PostgreSQL integration (replies within 2 s, redelivery and restart without a second reply, one poller per database, retry/retry_after/permanent/expiry), bootstrap with the fake end to end. Not done: linking (M9.3) — until then every private sender gets the instructions; no web change, so no E2E. |
| 2026-12-03 | M9.3 (branch `feat/capture-channel-links`): contract 1.15.0 `getTelegramLink`, `createTelegramLinkCode`, `unlinkTelegram` (`/me/telegram`, user-scoped); capture migration 0005 (`link_codes` kept for the hourly limit, `channel_links`; database schema 1.14.0); `household.Primary` contract (oldest membership, D2-10); bot `/start <code>` (link, generic refusal, conflict without using the code, 10 attempts per hour), `/start`, `/putus`, no-household reply, and an interim "segera hadir" reply to linked users until M9.4 (their text is logged, SRS-CHT-010); bot username from `getMe`. Web: S-16 Telegram card on Profil (link button, QR with `qrcode`, ADR-0030; countdown capped at 10:00; polling every 3 s; Putuskan with confirm). Fixes found by the tests: revoked codes are kept so the 5-per-hour limit holds; the API listens before the poller starts; the fake's update IDs keep growing across restarts. Tests: integration for AC-024-1..9 and AC-025-1/3 against the fake bot with the real poller, authorization rows, chat unavailable; units; Playwright **E2E-13** on both viewports (stable over 3 repeats) with an a11y scan. |
| 2026-12-03 | M9.3 merged (#45; a racy count in the poller test fixed before merging). M9.4a started (branch `feat/capture-chat-recording`). Agreed with the Product Owner: a fixed draft is recorded at once (no **Simpan** button; AC-029-3, S-20), SRS-CHT-004 updated; the BR-025 correction grammar is built in M9.4a and applied to drafts, M9.4b applies it to recorded transactions; reply targeting (`batal` as a reply, AC-030-4/5) in M9.4a, with the sent message ID stored per outbox row; ledger `TransactionWriter.Update` moves to M9.4b, its first user (A6). The M9.4a/M9.4b rows had US-030 and US-031 swapped; fixed. |
| 2026-12-03 | M9.4a (branch `feat/capture-chat-recording`): ledger `TransactionWriter.Record` (`source = telegram`, stored amounts and price changes for the reply) and `Delete` (MVP 1 rules); capture migration 0006 (`chat_drafts`, `chat_entries`, outbox `subject_id` and `sent_message_id`; database schema 1.15.0); BR-025 correction grammar (`domain/chat`) and draft fixes (`parser.Apply`: price, unit, category, date, remove, add, rename); chat recording: record at once with **Batalkan**, drafts with quick-fix buttons and **Buang**, recorded as soon as nothing blocks them, 24 h expiry, a new entry supersedes an open draft, **Batalkan** and `batal` (also as a reply, owner may cancel others', member refused), corrections of recorded transactions answer "segera hadir" until M9.4b; replies with notes (last used category, read as thousands, discount, stated total, price changes); the message is dated the day it was sent (AC-028-9). SRS 1.5.0 (BR-025 targets and recognition). Tests: domain (grammar, fixes, formats, reply texts); integration for US-028 (AC-028-1..7, 9; AC-028-8 holds since targets never block, BR-010, not exercised here), US-029, US-030 against the fake bot with the real poller, incl. a redelivered update; Playwright **E2E-14** on both viewports (stable over 3 repeats). AC-030-4/5 are tested with a bot message about the other member's transaction inserted into the chat, since a bot never sends one today. Not done: full E2E regression (with M9.4b). |
| 2026-12-04 | M9.4a merged (#46). M9.4b (branch `feat/capture-chat-corrections`): ledger `TransactionWriter.Get` and `Update` (category, date and items at a version, MVP 1 rules); corrections of recorded transactions by chat with the same fixes as drafts, one retry on a version conflict (SRS-CHT-006), unknown category → choices listed and nothing changed (AC-031-10), removing the last item → suggests `batal`, "✏️ Diubah" reply with **Batalkan**; replies to a recorded draft's question target its transaction; rate limit 30 a minute with one "terlalu cepat" (SRS-CHT-011); photo/file replies and CSV/XLSX → Impor (SRS-CHT-008); `/bantuan` (SRS-CHT-014); job `capture.cleanup` hourly (texts, replies, entries 30 days; drafts 7 days; link codes 1 day; expired imports — SRS-CHT-010, SRS-IMP-011); capture migration 0007 (indexes, outcomes; database schema 1.16.0); SRS 1.6.0 (§5 retention). Fix found by the tests: the redelivery test waited for the commit instead of the reply, which let a late reply fall into the next step (the M9.4a flake); the duplicate filter added then is removed. Tests: US-031 AC-031-1..7, 9, 10 (AC-031-8: the date moves across months; the budget side follows ledger's `TransactionChanged` as for web edits, not exercised here), member correction refused, rate limit, media and help, cleanup (idempotent); full E2E regression 50/50 (E2E-07/09 needed Mailpit running locally). **M9 done.** |
| 2026-12-04 | M10 started (the Product Owner allowed going on without waiting for PRs). M10.1 (branch `feat/capture-chat-questions`, on top of M9.4b): reporting `OverviewReader` contract (the dashboard as of today: today, month, week, top 5 categories, last 5 transactions with the recorder); ledger `TransactionReader.Recent` carries `CreatedBy`; `domain/chat.ParseQuestion` (BR-026) and answer texts; questions answered before corrections, unknown `…?` after (SRS 1.7.0); `/bantuan` lists questions; capture migration 0008 (`answered`, database schema 1.17.0). Tests: recognition and answer texts; integration AC-035-1..8 against the real reporting and budgeting modules. No web change, so no E2E. |
| 2026-12-04 | M9.4b merged (#47), M10.1 merged (#48). M10.2 split in two PRs (no scope change): M10.2a recap, M10.2b price changes. M10.2a (branch `feat/capture-weekly-recap`): contract 1.16.0 (`recap_enabled` on `TelegramLink`, `updateTelegramLink`); capture migration 0009 (`recap_enabled`, `last_recap_week`; database schema 1.18.0); reporting `RecapReader` (the weekly report's week, top 3 categories, next week's target); job `capture.weekly-recap` every 5 minutes; `/rekap nyala|mati`; S-16 **Rekap mingguan** Nyala/Mati with "Setiap Senin pukul 07.00"; fake Bot API `POST /recap?chat_id=` (ADR-0029 note); SRS 1.8.0 (members linked mid-week get the ended week's recap). Fixes found by the tests: the recap trigger first ran for every linked member, so parallel E2E tests received each other's recaps; it now runs for one chat. Tests: AC-036-1..7 with a moving clock (before/at 07:00, catch-up in the week, a week off skipped, never twice, off/on in chat and Profil, untracked week), authorization rows for `updateTelegramLink`; Playwright **E2E-15** on both viewports with an a11y scan (Telegram specs stable over 3 repeats). |
| 2026-12-04 | M10.2a merged (#49). M10.2b (branch `feat/price-changes-month`): ledger `SpendingReader.PriceChanges` (SRS-TRX-019, BR-031 rule 5: last price in the range against the last one before it, or the first one in the range for an item first bought then; same name and unit ignoring case; rises first, then by absolute change, then by name); contract 1.17.0 `MonthlyReport.price_changes`; S-12 section "Harga berubah bulan ini" (Barang with "per unit", Harga old → new, Selisih with the badge; empty state); the weekly recap's "Harga naik" line with up to 3 rises (SRS-PRC-005, AC-037-7); database schema 1.19.0 (query catalog). Tests: ordering unit test; integration AC-037-6 (case, deleted, unchanged, first-in-month) and the recap line; reporting.spec monthly journey asserts the section and its empty state; `make perf` measures the monthly report (p95 ≈ 90 ms with 10 000 transactions); full E2E regression 52/52. **M10 done.** |
| 2026-12-04 | M11 started. M11.1 (branch `test/chat-authz-gate`): the HTTP gate already covers every MVP 2 operation (capture tag, incl. `updateTelegramLink`; reporting and ledger additions add no operation). New chat gate `TestChat_AuthorizationMatrix_SRS4`: every chat path of SRS MVP 2 §4 × owner, member, linked without a household, unlinked — record, question, cancel/correct own, cancel/correct others' (member refused, owner allowed), buttons, recap switch, unlink; a missing row fails the test (verified by deleting one). No authorization defect found. Testing strategy §4. |
| 2026-12-04 | M11.2 (same branch and PR as M11.1, both small): NFR-11 was already in `make perf` (SRS-PRS-007 parse 50 lines ≈ 1.6 ms, SRS-IMP-010 1 000-row preview ≈ 35 ms); NFR-12 added as `TestPerf_NFR12` — the reply time through the whole app in fake mode with a 10k-transaction history: p95 ≈ 29 ms locally (limit 2 s). `make perf` also measures the monthly report (p95 ≈ 46–90 ms). Testing strategy §8. |
| 2026-12-04 | M11.3 (same PR as M11.1–M11.2): axe scans added for S-19 Sumber and Kolom (Periksa was scanned) and S-12 with price change rows and badges; S-06 text mode, a draft with issues and S-16 (code, recap switch) were already scanned. No violation on either viewport. Testing strategy §6.1. |
| 2026-12-04 | M11.4 (same PR as M11.1–M11.3): [release readiness MVP 2](../08-quality/release-readiness-mvp2.md) — SRS MVP 2 §8 criteria 1–6 met (deployment excepted, OQ-09); traceability of all 68 `Must` and 3 `Should` requirements to tests; corpus 26/26 = 100%; manual scenarios MT-CP-09..20. The audit found BR-021 `possible_duplicate` (AC-026-9, `Must`) specified but never implemented: added end to end (ledger `HistoryReader.Duplicate`, contract 1.18.0 `DraftWarning.duplicate`, web banner with **Lihat**, chat line) with tests; and added the missing tests for AC-028-8 and AC-037-5. **MVP 2 is feature-complete; Phase 4 (deployment, pilot) stays on hold.** |
