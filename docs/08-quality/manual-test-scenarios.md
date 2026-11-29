---
id: MANUAL-TESTS
title: Manual Test Scenarios
status: Living
version: 1.0.0
owner: Product Owner
last_updated: 2026-11-29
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
| MT-ID-04 | Fill email `ani@mail.test`, password `rahasia123`. Press **Daftar**. | You land on the home page: "Halo, Ani Lestari 👋" and "Masuk sebagai ani@mail.test" (AC-001-1). |
| MT-ID-05 | Log out. Register again with `ANI@Mail.test` (other letter case). | Email field shows "Email sudah terdaftar." (AC-001-2). |
| MT-ID-06 | Optional, with `psql lumbung_dev`: `SELECT password_hash FROM identity.users WHERE email ILIKE 'ani@mail.test';` | Value starts with `$argon2id$`; the password text does not appear (AC-001-4). |

### 1.2 Log in, stay logged in, log out (US-002)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-ID-07 | On **Masuk**, log in with `ani@mail.test` / `salah12345`. | "Email atau kata sandi salah." (AC-002-2). |
| MT-ID-08 | Log in with `tidakada@mail.test` / `salah12345`. | Exactly the same message as MT-ID-07. |
| MT-ID-09 | Log in with `ani@mail.test` / `rahasia123`. | Home page with your name (AC-002-1). |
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

### Run log

| Date | Tester | Result | Notes |
| ---- | ------ | ------ | ----- |
| | | | |
