---
id: US-MVP1
title: User Stories and Acceptance Criteria — MVP 1
status: Accepted
version: 1.4.0
owner: Product Owner
last_updated: 2026-11-27
related: [PRD-MVP1, SRS-MVP1]
---

# User Stories — MVP 1

Stories are grouped by epic (= module). Each acceptance criterion (AC) is written as
Given / When / Then and is the basis of an automated test. Estimates are added during
planning, not here.

| Epic | Module | Stories |
| ---- | ------ | ------- |
| E1 Identity | identity | US-001, US-002, US-022, US-023 |
| E2 Household | household | US-003 … US-008 |
| E3 Ledger | ledger | US-009 … US-014 |
| E4 Budgeting | budgeting | US-015 … US-017 |
| E5 Reporting | reporting | US-018 … US-021 |

---

## E1 — Identity

### US-001 — Register
**As a** visitor **I want** to create an account **so that** I can start managing my household's spending.
Satisfies: SRS-AUTH-001..003 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-001-1 | no account with `ani@mail.com` | I register with valid name, email, 8+ char password | account is created, I am logged in, and sent to onboarding |
| AC-001-2 | an account with `Ani@Mail.com` exists | I register with `ani@mail.com` | I see "Email sudah terdaftar" (`email_taken`) |
| AC-001-3 | — | I submit a 7-char password or invalid email | field errors are shown; nothing is created |
| AC-001-4 | — | registration succeeds | the stored password is an Argon2id hash, never plaintext |

### US-002 — Log in, stay logged in, log out
**As a** user **I want** to log in once per device and log out when I want **so that** recording stays fast and safe.
Satisfies: SRS-AUTH-004..008 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-002-1 | valid credentials | I log in | I land on my household overview |
| AC-002-2 | wrong password or unknown email | I log in | I see the same generic message for both |
| AC-002-3 | my access token expired, refresh cookie valid | I use the app | the session refreshes silently |
| AC-002-4 | I am logged in | I log out | refresh fails afterwards and I see the login page |
| AC-002-5 | a refresh token was already rotated | it is used again | the whole session family is revoked |

### US-023 — Manage my profile and photo
**As a** household member **I want** to set my name and a profile photo **so that** others recognize who recorded what.
Satisfies: SRS-PRF-001..004 · Priority: Should

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-023-1 | no photo | I open Profil | my initials show in a circle; the button reads "Tambah foto" |
| AC-023-2 | — | I pick a 3 MB landscape JPG | it is cropped square, resized to 256×256 and shown in the header, sidebar, member list and "Dicatat oleh" |
| AC-023-3 | — | I pick a GIF or a 7 MB file | "Format harus JPG, PNG, atau WebP" / "Ukuran foto maksimal 5 MB"; nothing changes |
| AC-023-4 | I have a photo | I tap "Hapus foto" | initials show again everywhere |
| AC-023-5 | a user of another household | requests my photo URL | 404 |

### US-022 — Reset a forgotten password
**As a** user who forgot my password **I want** to reset it by email **so that** I don't lose access to my household data.
Satisfies: SRS-AUTH-009..012, SRS-NTF-003 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-022-1 | account `ani@mail.com` exists | I request a reset for it | I see "Jika email terdaftar, tautan sudah dikirim" and receive an email with a link valid 60 minutes |
| AC-022-2 | no account for `x@mail.com` | I request a reset | I see exactly the same message; no email is sent |
| AC-022-3 | a valid reset link | I set a new 8+ char password | I can log in with the new password; the old one fails |
| AC-022-4 | I was logged in on two devices | I reset my password | both devices are signed out at their next refresh |
| AC-022-5 | a link already used, expired, or superseded by a newer request | I open it and submit | "Tautan tidak berlaku" (`password_reset_invalid`) and a button to request a new one |
| AC-022-6 | 4 requests for the same email within an hour | — | the 4th is rate-limited |

---

## E2 — Household

### US-003 — Create household
**As a** new user **I want** to create a household **so that** we can manage shared spending.
Satisfies: SRS-HH-001..003 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-003-1 | I have no household | I create "Keluarga Ani" | I am its owner and see the overview with empty states |
| AC-003-2 | household created | I open categories | the 9 default categories exist |
| AC-003-3 | — | name is shorter than 2 chars | validation error |
| AC-003-4 | — | timezone omitted | `Asia/Jakarta` is used |

### US-004 — Invite by link
**As an** owner **I want** a shareable invite link **so that** I can send it in any chat app.
Satisfies: SRS-HH-006..008 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-004-1 | I am owner | I create a link invitation | I get a copyable URL shown once, expiring in 72 h by default |
| AC-004-2 | a pending link | I revoke it | opening it shows "Undangan tidak berlaku" |
| AC-004-3 | a link was accepted once | someone else opens it | it is invalid (single use) |
| AC-004-4 | I am a member (not owner) | I try to create an invitation | 403 `forbidden` |

### US-005 — Invite by email
**As an** owner **I want** to invite by email **so that** the person receives the link directly.
Satisfies: SRS-HH-006..011, SRS-NTF-001..002 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-005-1 | I am owner | I invite `budi@mail.com` | an invitation exists and an email with the link is sent |
| AC-005-2 | the email provider fails | I invite | the invitation still exists, marked for resend; error is logged |
| AC-005-3 | invitation for `budi@mail.com` | `cici@mail.com` tries to accept | `invitation_email_mismatch` |
| AC-005-4 | pending email invitation | I resend | a new token is issued; the old token stops working |

### US-006 — Accept invitation
**As an** invited person **I want** to join the household **so that** I can record and see shared spending.
Satisfies: SRS-HH-008..010, 012 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-006-1 | valid token, I am logged out | I open the link | I see household + inviter name and can log in or register, then join |
| AC-006-2 | valid token, logged in | I accept | I become `member` and see the overview |
| AC-006-3 | expired/revoked/used token | I open it | "Undangan tidak berlaku" |
| AC-006-4 | I am already a member | I accept | `already_member`, no duplicate membership |

### US-007 — Manage members
**As an** owner **I want** to manage members and roles **so that** access stays controlled.
Satisfies: SRS-HH-004, 005 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-007-1 | I am owner | I open members | I see name, email, role, joined date of each member |
| AC-007-2 | another member exists | I promote them to owner | they become owner |
| AC-007-3 | I am the only owner | I demote or remove myself | `last_owner` |
| AC-007-4 | I am owner | I remove a member | they lose access immediately (next request 404) |

### US-008 — Household settings and leaving
**As a** member **I want** to leave a household, and **as an** owner to edit its settings.
Satisfies: SRS-HH-005, 014 · Priority: Should

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-008-1 | I am owner | I rename the household or change timezone | settings are saved |
| AC-008-2 | I am member | I leave | I no longer see the household; my past transactions remain |
| AC-008-3 | I am member | I try to edit settings | 403 |

---

## E3 — Ledger

### US-009 — Quick entry
**As a** member **I want** to record a one-item expense in seconds **so that** recording is not a chore.
Satisfies: SRS-TRX-001..005 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-009-1 | quick entry open | I enter "Teh", amount `10k`, category Makan & Minum | the amount reads Rp10.000; saving creates a transaction with 1 item, total 10000, dated today |
| AC-009-2 | — | I save | dashboard week actual increases by 10000 |
| AC-009-3 | — | I pick tomorrow's date | validation error "Tanggal tidak boleh di masa depan" |
| AC-009-4 | this week's target already exceeded | I save | it is saved (never blocked) and the week shows over target |
| AC-009-5 | "Telur" was bought before at Rp28.000 in Belanja Dapur | I type "te" and tap the "Telur" pill | the name is filled, category becomes Belanja Dapur, and price pills show Rp28.000 first |
| AC-009-6 | any page | I tap + Catat | the form opens over the current page (no navigation); only name, price, category, and date are visible; other fields are collapsed |

### US-010 — Detailed entry (receipt)
**As a** member **I want** to record many items in one transaction **so that** a shopping trip is one record.
Satisfies: SRS-TRX-001..006 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-010-1 | detailed entry | I add ayam 0.5 kg total 24.000, telur 1 kg @28.000, teh 1 pcs @10.000, minyak 1 liter @18.000 | live total Rp80.000; saved total 80000; ayam unit price 48000 |
| AC-010-2 | 3 items added | I remove one before saving | only 2 are saved |
| AC-010-3 | no items | I save | "Minimal satu item" |
| AC-010-4 | the client sends a wrong total | saved | backend total = Σ subtotals |
| AC-010-5 | — | an item has quantity 0 or price −1 | validation error on that item |
| AC-010-6 | the entry form is open | I tap "Tambah item lain" | another item block appears in the same form and the total updates live |

### US-011 — Edit transaction
**As the** creator (or an owner) **I want** to correct a transaction **so that** mistakes don't distort reports.
Satisfies: SRS-TRX-005..008, 010 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-011-1 | my transaction | I change an item price | total recalculated, reports updated |
| AC-011-2 | someone else edited it after I opened it | I save | `version_conflict`: "Data sudah diubah, muat ulang" |
| AC-011-3 | I am a member, transaction by another member | I edit | 403 |
| AC-011-4 | transaction dated in an earlier week of this month | I raise its amount | future week targets decrease (reason `transaction_correction`); past/current targets unchanged |

### US-012 — Delete transaction
**As the** creator (or an owner) **I want** to delete a wrong record.
Satisfies: SRS-TRX-009, 010 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-012-1 | my transaction | I delete and confirm | it disappears from lists and reports |
| AC-012-2 | deleted | — | DB row remains with `deleted_at`, `deleted_by` |
| AC-012-3 | member, someone else's transaction | I delete | 403 |

### US-013 — Browse history
**As a** member **I want** to find past expenses.
Satisfies: SRS-TRX-011 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-013-1 | 45 transactions | I open history | 20 newest grouped by day with day totals; I can load more |
| AC-013-2 | — | I filter Nov 2026 + Belanja Dapur | only matching transactions |
| AC-013-3 | a transaction with item "Minyak goreng" | I search "minyak" | it is found |
| AC-013-4 | transactions from Oct and Nov | I choose "Pilih tanggal…" and pick 28 Oct – 3 Nov in the calendar | only those are listed, grouped by month then day, with a range total |

### US-014 — Manage categories
**As an** owner **I want** to tailor categories.
Satisfies: SRS-CAT-001..005 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-014-1 | owner | I create "Jajan Anak" | it appears in entry forms |
| AC-014-2 | "Hiburan" exists | I create "hiburan" | `category_name_taken` |
| AC-014-3 | "Hiburan" used by old transactions | I archive it | old transactions still show it; it is no longer selectable |
| AC-014-4 | member | I create a category | 403 |

---

## E4 — Budgeting

### US-015 — Set monthly budget
**As an** owner **I want** to set a monthly budget **so that** we have a plan.
Satisfies: SRS-BUD-001..004 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-015-1 | no budget for Feb 2027, today 2027-01-20 | I set Rp2.000.000 | 4 segments × Rp500.000 (TV-001) |
| AC-015-2 | no budget for Nov 2026 | I open budget page | the form prefills last month's amount if any |
| AC-015-3 | — | amount negative | validation error |
| AC-015-4 | budget created mid-month | — | earlier weeks show "tidak dilacak" (untracked); current+future share the rest (TV-006) |

### US-016 — See adaptive weekly target
**As a** member **I want** this week's target to reflect what we already spent **so that** it is realistic.
Satisfies: SRS-BUD-006, 009, 010 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-016-1 | Feb 2027 budget 2.000.000, W1 actual 450.000 | W2 starts | W2 target 516.667 (TV-002) |
| AC-016-2 | W1..W3 actual 1.700.000 | W4 starts | W4 target 300.000 (TV-003) |
| AC-016-3 | actual ≥ budget before a week | it starts | target 0, UI says over budget (TV-005) |
| AC-016-4 | I add expenses during the current week | — | the current target does not change; remaining target goes down |
| AC-016-5 | week of 30 Nov–6 Dec 2026 | I view it | target = Nov segment + Dec segment (TV-007) |

### US-017 — Change monthly budget
**As an** owner **I want** to change the budget mid-month **so that** the plan follows reality.
Satisfies: SRS-BUD-003, 005, 008 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-017-1 | TV-004 setup | I raise budget to 2.400.000 on Wed of W3 | W3 stays 500.000; W4 becomes 900.000 |
| AC-017-2 | — | I change it | a new revision with amount, reason, author, time is listed |
| AC-017-3 | same amount submitted | — | no new revision |
| AC-017-4 | budget of a past month | I change it | revision recorded; frozen targets unchanged |

---

## E5 — Reporting

### US-018 — Overview dashboard
Satisfies: SRS-RPT-001 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-018-1 | budget and transactions | I open overview | budget, spent, remaining, utilization, week target/actual/remaining, previous week change, categories, latest 5 transactions |
| AC-018-2 | no budget this month | I open overview | spending is shown; a CTA "Atur anggaran bulan ini" (owner) or info text (member) |
| AC-018-3 | spent > budget | — | remaining shows negative in danger style with "Melebihi anggaran" |
| AC-018-4 | budget Rp2.000.000, 25 of 30 days passed, Rp1.845.000 spent | I open Ringkasan | the pace chart shows cumulative spending vs the even pace and the verdict "Rp178.333 di atas rencana" |

### US-019 — Weekly comparison
Satisfies: SRS-RPT-002, 004 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-019-1 | weeks with data | I open weekly report | each week shows target, actual, difference, status |
| AC-019-2 | previous week 0 | — | percent change shows "—" |
| AC-019-3 | this 450.000, previous 500.000 | — | change −50.000 (−10,0%) |

### US-020 — Monthly report and category breakdown
Satisfies: SRS-RPT-003, 005 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-020-1 | Nov 2026 data | I open monthly report | budget, actual, remaining, categories sorted by amount, weekly breakdown, top items |
| AC-020-2 | a deleted transaction | — | excluded everywhere |
| AC-020-3 | — | category totals | sum equals monthly actual |

### US-021 — Look back at past months
Satisfies: SRS-BUD-005, 008, BR-011 · Priority: Must

| AC | Given | When | Then |
| -- | ----- | ---- | ---- |
| AC-021-1 | Oct 2026 closed | I open Oct report | targets are those frozen in October |
| AC-021-2 | I edit an October expense in November | — | Oct actual changes; Oct targets do not |

## Change log

| Version | Date | Change |
| ------- | ---- | ------ |
| 1.0.0 | 2026-11-24 | Initial stories from brainstorming. |
| 1.4.0 | 2026-11-27 | Added US-023 (profile photo). |
| 1.3.0 | 2026-11-27 | Phase 1 review: AC-009-5/6, AC-010-6, AC-013-4, AC-018-4. |
| 1.2.0 | 2026-11-25 | Added US-022 (OQ-01). |
| 1.1.0 | 2026-11-24 | Renumbered into 21 stories by module, Given/When/Then ACs, golden vectors linked. |
