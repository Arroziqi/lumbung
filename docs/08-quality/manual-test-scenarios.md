---
id: MANUAL-TESTS
title: Manual Test Scenarios
status: Living
version: 1.1.0
owner: Product Owner
last_updated: 2026-11-30
related: [TEST-STRATEGY, US-MVP1]
---

# Manual Test Scenarios

Scenarios the Product Owner runs by hand before accepting a step. Automated coverage
lives in the code (testing strategy); this list checks what a person sees. Each feature
adds a section. Mark each run in the table at the end of the section.

## 0. Setup (once per machine)

1. PostgreSQL running locally with `lumbung_dev` (services/api README, ADR-0017).
2. Mailpit for email: `brew install mailpit`, then run `mailpit` in its own terminal.
   Inbox: <http://localhost:8025>.
3. `services/api/.env` contains (see `.env.example`):
   `SMTP_URL=smtp://localhost:1025` and `MAIL_FROM=lumbung@localhost`.
4. Start the API: `make -C services/api run` → `http://localhost:8080/healthz` shows
   `{"status":"ok"}`.
5. Start the web: `pnpm --dir apps/web dev` → open <http://localhost:3000>.
6. Browser: Chrome, Edge or Firefox. If you test in Safari and stay logged out after
   every reload, set `COOKIE_SECURE=false` in `services/api/.env` (development only)
   and restart the API.
7. Use made-up test accounts, e.g. `ani@mail.test` / `rahasia123`. Never a real password.

Tip: Developer tools → Application → Cookies shows the `pfa_refresh` cookie.

## 1. Identity — step 2.6 (US-001, US-002, US-022)

### 1.1 Register (US-001)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-ID-01 | Open <http://localhost:3000> while logged out. | You are sent to **Masuk** (`/login`). |
| MT-ID-02 | Click **Daftar**. Press **Daftar** with every field empty. | Each field shows "Wajib diisi." Nothing is created. |
| MT-ID-03 | Fill name `Ani Lestari`, email `ani`, password `1234567`. Press **Daftar**. | Email: "Format email tidak valid…"; password: "Minimal 8 karakter." (AC-001-3). |
| MT-ID-04 | Fill email `ani@mail.test`, password `rahasia123`. Press **Daftar**. | You land on **Onboarding** (`/onboarding`): "Halo, Ani Lestari 👋" (AC-001-1; a new account has no household yet, see §2). |
| MT-ID-05 | Log out. Register again with `ANI@Mail.test` (other letter case). | Email field shows "Email sudah terdaftar." (AC-001-2). |
| MT-ID-06 | Optional, with `psql lumbung_dev`: `SELECT password_hash FROM identity.users WHERE email ILIKE 'ani@mail.test';` | Value starts with `$argon2id$`; the password text does not appear (AC-001-4). |

### 1.2 Log in, stay logged in, log out (US-002)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-ID-07 | On **Masuk**, log in with `ani@mail.test` / `salah12345`. | "Email atau kata sandi salah." (AC-002-2). |
| MT-ID-08 | Log in with `tidakada@mail.test` / `salah12345`. | Exactly the same message as MT-ID-07. |
| MT-ID-09 | Log in with `ani@mail.test` / `rahasia123`. | Without a household: **Onboarding** with your name. With a household (after §2): its **Ringkasan** (AC-002-1). |
| MT-ID-10 | Reload the page (F5). Close the tab and open <http://localhost:3000> again. | Still logged in both times (AC-002-3). |
| MT-ID-11 | Restart the API (Ctrl+C, `make run`), then reload the page. | Still logged in: the refresh cookie survives a restart. |
| MT-ID-12 | Press **Keluar**. Then open <http://localhost:3000>. | You are on **Masuk**, and stay there after a reload (AC-002-4). |
| MT-ID-13 | Log out. With email `ani@mail.test` and a wrong password, press **Masuk** 6 times within one minute. | The 6th attempt shows "Terlalu banyak percobaan…" even if the password is right. After one minute, the right password works again (SRS-AUTH-007). |
| MT-ID-14 | Developer tools → Console: type `document.cookie`. | `pfa_refresh` is **not** listed (HttpOnly). |

### 1.3 Forgot and reset password (US-022)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-ID-15 | On **Masuk**, click **Lupa kata sandi?**. Enter `tidakada@mail.test`, press **Kirim tautan**. | "Cek email kamu – Jika email terdaftar, tautan sudah dikirim…". Mailpit receives **no** email (AC-022-2). |
| MT-ID-16 | Repeat with `ani@mail.test`. | Same message. Mailpit receives "Atur ulang kata sandi Lumbung" in Indonesian, with a link `http://localhost:3000/reset-password#t=…` and "berlaku 60 menit" (AC-022-1). |
| MT-ID-17 | Before resetting, log in on a second browser (or a private window) as `ani@mail.test`. | Logged in on both. |
| MT-ID-18 | Open the link from MT-ID-16. Look at the address bar. | Page "Buat kata sandi baru"; the `#t=…` part disappears from the address bar. |
| MT-ID-19 | Enter `barubaru123` and `barubaru124`. Press **Simpan kata sandi**. | "Kata sandi tidak sama." |
| MT-ID-20 | Enter `barubaru123` twice. Press **Simpan kata sandi**. | "Kata sandi diganti" with a **Masuk** button. |
| MT-ID-21 | In the second browser from MT-ID-17, reload the page. | You are sent to **Masuk** (AC-022-4). |
| MT-ID-22 | Log in with the old password `rahasia123`, then with `barubaru123`. | Old one fails; new one works (AC-022-3). |
| MT-ID-23 | Open the same reset link from MT-ID-16 again and submit a new password. | "Tautan tidak berlaku" with **Kirim ulang tautan** (AC-022-5, used). |
| MT-ID-24 | Request two resets for `ani@mail.test`. Open the **first** (older) email's link and submit. | "Tautan tidak berlaku" (AC-022-5, superseded). The second link still works. |
| MT-ID-25 | Request a reset for the same email 4 times within one hour (count MT-ID-24 too). | The 4th request shows "Terlalu banyak percobaan…" (AC-022-6). |
| MT-ID-26 | Look at the API terminal output after MT-ID-16. | No reset link and no token appear in the logs (SRS-AUTH-012). |

### 1.4 Look and feel

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-ID-27 | Open each page at phone width (developer tools → device toolbar, 375 px). | Card fits the screen, no horizontal scrolling, buttons at least 44 px tall. |
| MT-ID-28 | Use only the keyboard (Tab, Shift+Tab, Enter) on Masuk and Daftar. | Every field, link and button is reachable with a visible focus ring; Enter submits. |
| MT-ID-29 | Compare with the prototype (`node design/serve.mjs` → `#/login`, `#/register`, `#/forgot-password`, `#/reset-password`). | Same texts and layout order. |

## 2. Household — M1 (US-003)

Start from §0 and a logged-in account without a household, e.g. a fresh registration
`ani2@mail.test` / `rahasia123`.

### 2.1 Create household (US-003)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-HH-01 | Register a new account (MT-ID-04), or log in with one that has no household. | **Onboarding**: "Halo, <name> 👋", card **Buat rumah tangga** with *Nama rumah tangga* (empty) and *Zona waktu* = "Asia/Jakarta (WIB)" (AC-003-4). |
| MT-HH-02 | Fill `Keluarga Ani`, keep the zone, press **Buat rumah tangga**. | Address is `/h/<id>/overview`: **Ringkasan**, header shows "Keluarga Ani" and "<name> · Pemilik", card "Belum ada transaksi" (AC-003-1, SRS-HH-002). |
| MT-HH-03 | With a second new account: press **Buat rumah tangga** with the name empty, then with `A`. | "Wajib diisi.", then "Minimal 2 karakter." Nothing is created (AC-003-3). |
| MT-HH-04 | While in a household, open <http://localhost:3000/onboarding>. | You are sent to the household's **Ringkasan** (OQ-11: onboarding only without a household). |
| MT-HH-05 | Press **Keluar**, log in again. Then reload. | Straight to the same household's **Ringkasan** both times. |
| MT-HH-06 | Create a household with zone "Asia/Makassar (WITA)". Optional, with `psql lumbung_dev`: `SELECT name, timezone FROM household.households ORDER BY created_at DESC LIMIT 1;` | Row shows the name and `Asia/Makassar`. |
| MT-HH-07 | Copy the overview address. Log in as another account (other browser or private window) and open it. | "Rumah tangga tidak ditemukan atau kamu bukan anggotanya." and a link back; the household name is not shown (SRS-HH-013). |
| MT-HH-08 | Change the address to `/h/abc/overview`. | Same "tidak ditemukan" message. |
| MT-HH-09 | Phone width (375 px) and keyboard only on **Onboarding** and **Ringkasan**. | No horizontal scrolling; every control reachable with a visible focus ring; Enter submits. |

### 2.2 Members and roles (US-007)

Needs a second member. Until invitations exist (later M1 PR), add one by hand: register
`budi@mail.test` / `rahasia123` (name `Budi Santoso`) in a private window, then with
`psql lumbung_dev`:
`INSERT INTO household.members (id, household_id, user_id, role) SELECT gen_random_uuid(), h.id, u.id, 'member' FROM household.households h, identity.users u WHERE h.name = 'Keluarga Ani' AND u.email = 'budi@mail.test';`

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-HH-10 | As Ani: **Pengaturan** → **Anggota & undangan**. | "Anggota (2)": Ani Lestari (kamu) · Pemilik and Budi Santoso · Anggota, each with email and "Bergabung <date>" (AC-007-1). No buttons on your own row. |
| MT-HH-11 | On Budi's row press **Jadikan pemilik**, confirm. | "Budi Santoso sekarang pemilik."; badge shows Pemilik (AC-007-2). |
| MT-HH-12 | Press **Jadikan anggota** on Budi, confirm. | Budi is Anggota again. |
| MT-HH-13 | As Budi (private window): open Anggota & undangan. | Both members listed; no Jadikan/Keluarkan buttons (SRS §4). |
| MT-HH-14 | Optional, with developer tools or `curl` as Budi: `PATCH /api/v1/households/<id>/members/<Budi's member id>` with `{"role":"owner"}`. | 403 `forbidden`. |
| MT-HH-15 | As Ani: **Keluarkan** on Budi, confirm. Then in Budi's window reload. | "Budi Santoso dikeluarkan."; Budi sees "Rumah tangga tidak ditemukan…" at once and **/** sends him to Onboarding (AC-007-4). |

### 2.3 Household settings and leaving (US-008)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-HH-16 | As Ani: **Pengaturan** → **Rumah tangga**. Change the name to `Rumah Ani`, zone to "Asia/Makassar (WITA)", **Simpan**. | "Pengaturan disimpan."; header shows "Rumah Ani"; after reload both values stay (AC-008-1). |
| MT-HH-17 | Clear the name and press **Simpan**; then try `A`. | "Wajib diisi.", then "Minimal 2 karakter." Nothing changes. |
| MT-HH-18 | As the only owner, look at **Keluar dari rumah tangga**. | "Kamu satu-satunya pemilik. Jadikan anggota lain pemilik dulu." and the button is disabled (BR-013). |
| MT-HH-19 | Add Budi back (SQL above) as member. As Budi open **Rumah tangga**. | Fields are read-only with "Hanya pemilik yang bisa mengubah pengaturan ini." and no Simpan button (AC-008-3). |
| MT-HH-20 | As Budi press **Keluar dari Rumah Ani**, confirm. | Budi lands on Onboarding; Ani's member list shows only Ani (AC-008-2). |
| MT-HH-21 | Make Budi owner again (SQL above, role `owner`, or MT-HH-11 after re-adding). As Ani leave. | Allowed now: there is another owner. Ani lands on Onboarding. |

Not yet: default categories (AC-003-2, from M2); invitations (later M1 PRs).

### Run log

| Date | Tester | Result | Notes |
| ---- | ------ | ------ | ----- |
| | | | |
