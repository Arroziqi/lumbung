---
id: MANUAL-TESTS
title: Manual Test Scenarios
status: Living
version: 1.9.0
owner: Product Owner
last_updated: 2026-12-04
related: [TEST-STRATEGY, US-MVP1, US-MVP2]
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

### 1.5 Profil (S-16, US-023 part 1: name)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-ID-30 | Signed in with a household, click your initials in the header (or **Pengaturan → Profil**). | **Profil** (`/h/{id}/settings/profile`): initials in a large circle, your name, "email · Pemilik/Anggota"; *Nama* filled in; *Email* greyed out with "Email belum bisa diubah di MVP 1." |
| MT-ID-31 | Set *Nama* to `A` and press **Simpan**; then clear it and press **Simpan**. | "Minimal 2 karakter." / "Wajib diisi." Nothing is saved (SRS-PRF-001). |
| MT-ID-32 | Set *Nama* to `  Ani   Putri ` and press **Simpan**. | "Profil disimpan."; the field shows `Ani Putri`; the header reads "Ani Putri · Pemilik" and the initials become "AP". |
| MT-ID-33 | Open **Anggota & undangan**, and a transaction you recorded. A second member reloads their member list. | "Ani Putri (kamu)" in your list; the other member sees "Ani Putri". |
| MT-ID-34 | On **Profil**, press **Keluar** at the bottom. | You are on **Masuk** (AC-002-4). |

### 1.6 Profile photo (S-16, US-023 part 2)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-ID-35 | On **Profil** without a photo. | Initials in a circle; the button reads **Tambah foto** (AC-023-1). |
| MT-ID-36 | **Tambah foto** → pick a GIF; then a JPG larger than 5 MB. | "Format harus JPG, PNG, atau WebP." / "Ukuran foto maksimal 5 MB."; nothing changes (AC-023-3). |
| MT-ID-37 | **Tambah foto** → pick a landscape phone photo (about 3 MB JPG). | "Foto profil disimpan."; the middle of the photo shows as a circle on Profil and in the header; the button reads **Ganti foto** and **Hapus foto** appears (AC-023-2). |
| MT-ID-38 | Open **Anggota & undangan** and a transaction you recorded. A second member of the household reloads their member list. | Your photo next to your name in the list and at "Dicatat oleh"; the second member sees it too (AC-023-2, SRS-PRF-004). |
| MT-ID-39 | Optional, with `psql lumbung_dev`: `SELECT octet_length(bytes), position('Exif' in encode(bytes, 'escape')) FROM identity.user_avatars;` | Size ≤ 204800; position `0` (no EXIF kept, SRS-PRF-003). |
| MT-ID-40 | Press **Hapus foto**. | "Foto profil dihapus."; initials everywhere again (AC-023-4). |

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

Needs a second member: invite Budi with a link as in §2.4 (MT-HH-22..26), registering
`budi@mail.test` / `rahasia123` (name `Budi Santoso`) in a private window.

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
| MT-HH-19 | Invite Budi back with a new link (§2.4). As Budi open **Rumah tangga**. | Fields are read-only with "Hanya pemilik yang bisa mengubah pengaturan ini." and no Simpan button (AC-008-3). |
| MT-HH-20 | As Budi press **Keluar dari Rumah Ani**, confirm. | Budi lands on Onboarding; Ani's member list shows only Ani (AC-008-2). |
| MT-HH-21 | Invite Budi back (§2.4) and make him owner (MT-HH-11). As Ani leave. | Allowed now: there is another owner. Ani lands on Onboarding. |

### 2.4 Invite by link and join (US-004, US-006)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-HH-22 | As Ani: **Pengaturan** → **Anggota & undangan** → **Buat tautan undangan**. | Box "Tautan undangan dibuat" with the link (`…/invite#t=…`), "Hanya ditampilkan sekali dan berlaku 72 jam", and **Salin tautan**; under **Undangan tertunda**: "Tautan undangan · Berlaku sampai <today + 3 days>" (AC-004-1). |
| MT-HH-23 | Press **Salin tautan**, paste it somewhere. Reload the page. | Pasted text equals the link. After reload the link is no longer shown, only the pending row (shown once). |
| MT-HH-24 | In a private window (logged out) open the link. | Address bar shows `/invite` (token removed). Card: "Keluarga Ani", "Ani Lestari mengundangmu bergabung ke rumah tangga ini.", "Berlaku sampai … · Peran: Anggota", **Daftar** and **Masuk** (AC-006-1, SRS-HH-012). |
| MT-HH-25 | Press **Daftar**, register Budi. | After **Daftar** you are back on the invitation with **Gabung sebagai Budi Santoso**. Press it: **Ringkasan** of Keluarga Ani, header "Budi Santoso · Anggota" (AC-006-2). |
| MT-HH-26 | Open the same link again (any window). | "Undangan tidak berlaku" (AC-004-3, single use). Ani's **Undangan tertunda** shows "Tidak ada undangan tertunda." |
| MT-HH-27 | As Ani create a new link and press **Cabut** on it. Open the link. | "Undangan dicabut."; the link shows "Undangan tidak berlaku" (AC-004-2). |
| MT-HH-28 | As Ani create a new link. As Budi (already a member, logged in) open it and press **Gabung**. | "Kamu sudah menjadi anggota rumah tangga ini." No second membership (AC-006-4). |
| MT-HH-29 | A logged-in user without a household: on **Onboarding**, paste a valid link under **Punya undangan?** → **Buka undangan**. Then try `abc`. | The invitation card opens; with `abc`: "Tautan undangan tidak valid…" (S-04). |
| MT-HH-30 | Logged out, open a valid link, press **Masuk** and log in with an existing account that has no household. | Back on the invitation with **Gabung sebagai <name>** (pending invitation continues). |
| MT-HH-31 | Optional, with `psql lumbung_dev`: `SELECT token_hash, status FROM household.invitations ORDER BY created_at DESC LIMIT 3;` | 64 hex characters, not the token from the link (SRS-HH-007); statuses match what you did. |
| MT-HH-32 | Optional: make a link expire with `UPDATE household.invitations SET expires_at = now() - interval '1 minute' WHERE status = 'pending';` then open it. | "Undangan tidak berlaku" (AC-006-3); in **Undangan tertunda** it is gone. |

### 2.5 Invite by email (US-005)

Mailpit must run (§0 step 2); emails appear at <http://localhost:8025>.

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-HH-33 | As Ani: **Anggota & undangan** → *Atau undang lewat email* `dede@mail.test` → **Kirim**. | "Undangan dikirim ke dede@mail.test."; pending row "dede@mail.test · Berlaku sampai … · terkirim <today>" (AC-005-1). |
| MT-HH-34 | Open Mailpit. | Email "Undangan bergabung ke Keluarga Ani di Lumbung", in Bahasa Indonesia, naming Ani Lestari, with a `/invite#t=…` link and its expiry, nothing else secret (SRS-NTF-002). |
| MT-HH-35 | Open that link in a private window. | Invitation card with "Undangan ini untuk d***@mail.test…" (SRS-HH-012). |
| MT-HH-36 | Log in there as Budi (another address) and press **Gabung**. | "Undangan ini untuk alamat email lain…"; Budi does not join (AC-005-3). |
| MT-HH-37 | As Ani press **Kirim ulang** on Dede's row. Open the first email's link. Then the new email's link. | "Undangan dikirim ulang… Tautan lama tidak berlaku lagi."; first link: "Undangan tidak berlaku"; new link works (AC-005-4). |
| MT-HH-38 | Register Dede with `DEDE@Mail.test` (other letter case) from the new link and press **Gabung**. | Dede joins as Anggota (SRS-HH-009 is case-insensitive). |
| MT-HH-39 | Stop Mailpit (Ctrl+C). As Ani invite `eka@mail.test`. Start Mailpit again. | "…email gagal dikirim. Coba Kirim ulang sebentar lagi."; the row shows "email belum terkirim"; the API log has "invitation email failed" with the invitation ID and no link. **Kirim ulang** now sends it (AC-005-2). |
| MT-HH-40 | Press **Kirim ulang** on one row 4 times within an hour. | The 4th: "Terlalu banyak percobaan…" (SRS-HH-016). |
| MT-HH-41 | Optional: with `psql lumbung_dev` add pending invitations until there are 20 (or create 20 links), then create one more. | "Sudah ada 20 undangan tertunda. Cabut yang tidak dipakai dulu." (SRS-HH-015). |
| MT-HH-42 | *Atau undang lewat email* `salah` → **Kirim**. | "Format email tidak valid, contoh: nama@email.com." |


## 3. Ledger — M2

### 3.1 Categories (US-014, AC-003-2)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-LG-01 | Create a new household (MT-HH-02), then **Pengaturan** → **Kategori**. | "Kategori aktif (9)": Makan & Minum, Belanja Dapur, Transportasi, Kebutuhan Rumah, Tagihan & Utilitas, Kesehatan, Hiburan, Belanja, Lainnya, each with its colored icon and "Bawaan" (AC-003-2). "Diarsipkan": "Tidak ada." |
| MT-LG-02 | As owner: *Kategori baru* `Jajan Anak` → **Tambah**. | "Kategori Jajan Anak ditambahkan."; it appears last, "Buatan sendiri" (AC-014-1). |
| MT-LG-03 | Add `hiburan`. Then add an empty name. | "Nama kategori sudah dipakai kategori aktif." (AC-014-2); then "Wajib diisi." |
| MT-LG-04 | **Ubah** on Jajan Anak → `Jajan Sekolah` → **Simpan**. Try renaming it to `Belanja`. | "Nama kategori diubah."; renaming to Belanja shows the "sudah dipakai" message. |
| MT-LG-05 | **Arsipkan** on Hiburan, confirm. Reload. | "Kategori Hiburan diarsipkan."; Hiburan moves to **Diarsipkan** with "tetap tampil di transaksi lama", no buttons (AC-014-3). |
| MT-LG-06 | Add a new category named `Hiburan`. | Allowed: only active names must be unique. |
| MT-LG-07 | As a member (Budi): open **Kategori**. | "Hanya pemilik rumah tangga yang bisa mengubah kategori."; no Tambah/Ubah/Arsipkan (AC-014-4, OQ-06). |
| MT-LG-08 | Optional, with `psql lumbung_dev`: `SELECT name, archived_at FROM ledger.categories WHERE name = 'Hiburan';` | The archived row is still there with `archived_at` (SRS-CAT-005). |

Households created before M2 have no default categories (database schema §5); use a new
household for MT-LG-01.

### 3.2 Record an expense (US-009, US-010)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-LG-10 | On **Ringkasan** press **+ Catat**. | The form opens over the page (bottom sheet on a phone): *Nama barang*, *Harga*, *Kategori* (last used, else the first), *Tanggal* (today). "Jumlah & satuan" and "Keterangan & catatan" are collapsed (AC-009-6). |
| MT-LG-11 | Type `Teh`, price `10k`. Pick tomorrow as date, **Simpan**. | Under the price "= Rp10.000"; footer Total Rp10.000. Saving shows "Tanggal tidak boleh di masa depan" (AC-009-3). |
| MT-LG-12 | Set today, **Simpan**. | Toast "Tersimpan · Rp10.000"; the sheet closes, the page behind stays (AC-009-1). |
| MT-LG-13 | **+ Catat** again. | The category is the one used last. |
| MT-LG-14 | Receipt: Ayam `24.000` with *Jumlah & satuan* 0,5 kg, *Total*; **+ Tambah item lain** Telur `28000` 1 kg *Harga per satuan*; Teh `10rb`; Minyak `18k` 1 liter per satuan. | Footer "Total · 4 item" Rp80.000, updated while typing (AC-010-1, AC-010-6). |
| MT-LG-15 | Add a 5th item, then **Hapus item 5**. **Simpan**. | 4 items saved, Rp80.000 (AC-010-2). |
| MT-LG-16 | Optional, with `psql lumbung_dev`: `SELECT name, quantity, unit_price, subtotal FROM ledger.transaction_items ORDER BY created_at DESC, position LIMIT 4;` | Ayam 0.500, unit price 48000, subtotal 24000 (BR-002). |
| MT-LG-17 | Item with price `abc`, or quantity `0`; or remove the name. | "Harga belum valid…", "Jumlah harus lebih dari 0…", "Wajib diisi." on that item; nothing saved (AC-010-5). |
| MT-LG-18 | Archive the category selected in the form in another tab, then save. | "Kategori ini sudah diarsipkan. Pilih kategori lain." (SRS-CAT-004). |
| MT-LG-19 | As a member (Budi) record an expense. | Saved; members record too (SRS §4). |

### 3.3 History, detail, edit, delete (US-011..US-013)

Record a few expenses first (§3.2), on different days and categories; one with an item
named "Minyak goreng".

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-LG-20 | Header → **Transaksi**. | Newest first, grouped by month (total · count) then day (day total); "N transaksi" and the range total on top. With more than 20, **Muat lagi** loads the next 20 (AC-013-1). |
| MT-LG-21 | *Kategori* = Belanja Dapur; *Periode* = Bulan ini. | Only matching rows; totals follow the filter (AC-013-2). |
| MT-LG-22 | Search `minyak` (any letter case). Then `xyz`. | The row with "Minyak goreng" (AC-013-3); then "Tidak ada yang cocok" and **Hapus filter**. |
| MT-LG-23 | *Periode* = Pilih tanggal…, a range across two months. Then a *from* after *to*. | Rows grouped by month then day with "N transaksi · from – to" and its total (AC-013-4); then "Tanggal awal harus sebelum tanggal akhir." |
| MT-LG-24 | Open a row. | **Detail transaksi**: title, category · day, items "qty unit × price (dari total)", Total, Dicatat oleh, Sumber Web, Jumlah item; **Ubah** and **Hapus** for its author or an owner. |
| MT-LG-25 | **Ubah**: change a price, **Simpan perubahan**. Then open the same transaction in a second tab, save a change there, and save another change in the first tab. | "Perubahan disimpan." and the new total (AC-011-1); then "Data sudah diubah, muat ulang. Perubahanmu belum disimpan." and the page shows the other tab's version (AC-011-2). |
| MT-LG-26 | **Hapus**, confirm. | Back on Transaksi with "Transaksi dihapus."; the row is gone; its old address shows "Transaksi tidak ditemukan" (AC-012-1). Optional: `SELECT deleted_at, deleted_by FROM ledger.transactions …` shows both set (AC-012-2). |
| MT-LG-27 | **+ Catat** a new expense and press **Batalkan** in the toast. | "Dibatalkan. Transaksi dihapus."; it is not in the list. |
| MT-LG-28 | As Budi (member) open a transaction Ani recorded. | "Hanya Ani atau pemilik rumah tangga yang bisa mengubah transaksi ini."; no Ubah/Hapus (AC-011-3, AC-012-3). As Ani (owner), Budi's transactions can be changed. |
| MT-LG-29 | Archive a category used by a transaction, open it, **Ubah**. | The category shows "(diarsipkan)" and saving other changes works; picking another archived category is refused (SRS-CAT-004). |

### 3.4 Name and price suggestions (AC-009-5)

Record before: Telur Rp28.000 in Belanja Dapur twice, Telur Rp30.000 once, Teh Rp10.000 in
Makan & Minum.

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-LG-30 | **+ Catat**. | Under *Nama barang* a single scrollable row of up to 5 pills, the most used first (Telur, Teh). Under *Harga* the household's frequent prices. |
| MT-LG-31 | Type `te`. | Names starting with "te" first, then by how often they were bought. |
| MT-LG-32 | Tap **Telur**. | Name "Telur", *Kategori* switches to Belanja Dapur, the cursor moves to *Harga*; price pills Rp28.000, Rp30.000 (most frequent first); name pills disappear (AC-009-5). |
| MT-LG-33 | Tap **Rp28.000**. | *Harga* 28000, "= Rp28.000"; price pills disappear while a price is filled. |
| MT-LG-34 | **+ Tambah item lain**, name `Kerupuk` (never bought). | Price pills show the household's frequent prices. |
| MT-LG-35 | Archive Belanja Dapur, then pick Telur again. | Name filled; the category stays as it was (an archived category is not suggested). |

Overview updates after recording, editing and deleting: §5.

## 4. Budgeting — M3

### 4.1 Set and change the monthly budget (US-015..US-017)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-BG-01 | Header → **Anggaran**. | This month (household timezone) with ‹ › to move months; "Belum ada anggaran untuk …". As owner **Atur anggaran**; as member "Pemilik rumah tangga belum mengatur anggaran bulan ini." |
| MT-BG-02 | As owner, this month: **Atur anggaran** `2jt` → **Simpan**. | "Anggaran disimpan."; Rp2.000.000; weeks that ended before this week say "Tidak dilacak" and *Selesai*; this week *Berjalan*; later weeks *Akan datang*; Total target = budget minus what was spent before this week (AC-015-4, TV-006). |
| MT-BG-03 | Go to next month (›), set `2jt`. | Every week *Akan datang*; targets split by days (a 7-day week gets 7× a 1-day week, ± Rp1) and Total target Rp2.000.000 (AC-015-1). |
| MT-BG-04 | **Ubah** → `2,4jt`, reason `Gaji naik`, **Simpan**. | Riwayat: "Revisi 2 · Ani · … · “Gaji naik”" above "Revisi 1" (AC-017-2). For this month: this week's target and past weeks stay; only later weeks change (AC-017-1). |
| MT-BG-05 | **Ubah** → keep the same amount → **Simpan**. | No new revision (AC-017-3). |
| MT-BG-06 | Go to a month without a budget right after one with a budget. | The button says "Atur anggaran (usul: Rp…)" with last month's amount, prefilled when pressed (AC-015-2). |
| MT-BG-07 | Amount `-5`, `abc`, or 13 months ahead. | "Isi anggaran 0 sampai Rp1 triliun…" / "Anggaran paling jauh 12 bulan ke depan." (AC-015-3, SRS-BUD-002). |
| MT-BG-08 | Record an expense this week (+ Catat), reopen Anggaran. | This week's *Realisasi* grows, its target does not move (AC-016-4); *Terpakai* and *Sisa* update. Spending above the target shows "Di atas target". |
| MT-BG-09 | Set a budget for a past month. | All weeks *Selesai* and "Tidak dilacak"; changing it adds a revision but no target changes (AC-017-4). |
| MT-BG-10 | Optional, with `psql lumbung_dev`: `SELECT segment_start, target_amount, status, revision_number FROM budgeting.weekly_allocations ORDER BY segment_start;` and `SELECT reason, count(*) FROM budgeting.weekly_allocation_revisions GROUP BY 1;` | One row per week of each budget; revisions with `initial_allocation`, `budget_changed`, and `week_rollover` after a week change. |

### 4.2 Ledger corrections move later weeks (AC-011-4, SRS-BUD-007)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-BG-11 | Needs a day after the first week of the month. This month's budget set; record an expense dated in an earlier week of this month (or open one and raise its amount), reopen Anggaran. | Only *Akan datang* weeks go down, by the amount added in total; *Selesai* and *Berjalan* targets stay (AC-011-4, TV-009). |
| MT-BG-12 | Change that expense's date to this week, then back to an earlier week; then delete it. Reopen Anggaran after each step. | Moving it into this week or deleting it gives the amount back to the later weeks; moving it back takes it again. This week's target never moves. |
| MT-BG-13 | Record an expense dated last month (with a budget for last month). | No target changes in last month or this month. |
| MT-BG-14 | Optional, with `psql`: `SELECT reason, triggered_by IS NOT NULL AS has_author, count(*) FROM budgeting.weekly_allocation_revisions GROUP BY 1, 2;` | `transaction_correction` revisions carry the author of the ledger change. |

Weekly rollovers happen on the first read after a week starts (ADR-0007): open Anggaran
on a Monday to see last week close and this week's new target.

## 5. Reporting — M4

### 5.1 Ringkasan (S-05, US-018, M4.1)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-RP-01 | Owner with this month's budget set (e.g. `2jt`): open **Ringkasan**. | Subtitle "Keluarga … · 18 Nov 2026" (today, household timezone). Week card "Minggu ini (16–22 Nov)": *Sisa target* large, progress bar, *Realisasi* and *Target*, badge "Sesuai rencana". The target equals this week's target on S-10. |
| MT-RP-02 | A household without a budget this month, as owner, then as member. | Week card: this week's spending and "Belum ada target karena anggaran bulan ini belum diatur." Pace card: "Rp… terpakai bulan ini" and the cumulative line only. Owner: "Atur anggaran bulan ini" opens S-10 for this month; member: "Pemilik rumah tangga belum mengatur anggaran bulan ini." and no button (AC-018-2). |
| MT-RP-03 | Budget `2jt` in a 30-day month; by the 25th record Rp1.845.000 in total (or compute: planned = budget × day ÷ days). | Pace card verdict "▲ Rp178.333 di atas rencana" (warning tone), "92,3% anggaran terpakai per hari ini, padahal bulan baru berjalan 83% (25 dari 30 hari)." Chart: solid line with area up to today and a dot labeled "Rp1,8 jt", dashed even-pace line, "Anggaran Rp2 jt" hairline, legend; hovering a day shows its date, *Realisasi* and *Rencana* (AC-018-4, SRS-RPT-008). Under the plan: "▼ … di bawah rencana" (positive tone). |
| MT-RP-04 | **+ Catat** on Ringkasan: `Teh`, `10k` → **Simpan**. | Without a reload the week's *Realisasi* goes up Rp10.000 and *Sisa target* down Rp10.000 (AC-009-2); "Teh" tops *Transaksi terakhir*. Record more than the week's target: it saves, the badge reads "Di atas target" and the card shows "Melebihi target Rp…" (AC-009-4). |
| MT-RP-05 | Compare with last week: (a) nothing last week; (b) last week Rp500.000, this week Rp450.000. | (a) "— (minggu lalu kosong)" (AC-019-2). (b) "↓ Rp50.000 (−10,0%)", "lebih sedikit dari minggu lalu", positive tone; more than last week shows "↑ … (+…%)" in warning tone (AC-019-3, SRS-RPT-004). |
| MT-RP-06 | Spend in three categories this month. | *Kategori bulan ini*: largest first, each with amount and percent with one decimal; the amounts add up to the month's spending (AC-020-3, SRS-RPT-005); unused categories are absent. |
| MT-RP-07 | Spend more than the month's budget. | Pace card footer "Melebihi anggaran" with "−Rp…" in danger style (AC-018-3, BR-010). |
| MT-RP-08 | Edit the amount of a recent transaction, then delete it (S-09). | Ringkasan shows the new amount, then no longer counts it anywhere (SRS-RPT-006). With no transactions left: "Belum ada transaksi". |
| MT-RP-09 | Needs a day in a week across two months (e.g. 1–6 Dec 2026). Household A: budgets for November and December; household B: November only. Open Ringkasan in each. | Week card "Minggu ini (30 Nov – 6 Des)": target = November's 30 Nov target + December's 1–6 Dec target (AC-016-5, TV-007); spending of both months counts. Household B: only November's day has a target, and the note "Sebagian minggu ini jatuh di bulan yang belum punya anggaran…" shows. |
| MT-RP-10 | Phone width (390 px) and desktop; dark theme (system setting). | Mobile: cards stacked in UX spec §3.1 order. Desktop: week and pace cards side by side, then recent transactions next to the week change and categories. Text and chart lines readable in both themes; direction is said in words, not color only. |

### 5.2 Laporan mingguan (S-11, US-019, M4.2)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-RP-11 | Header → **Laporan**. | Opens "Laporan mingguan", subtitle "8 minggu terakhir · 28 Sep – 22 Nov" (the 8 weeks ending this week). On a phone the navigation and the chart scroll sideways; the page itself does not. |
| MT-RP-12 | With a budget this month and spending in several weeks. | Chart: one bar per week (actual), a dark tick for the target, over-target bars in warning color, legend; hovering a week shows its range, *Realisasi*, *Target*. Table newest first: this week highlighted with "Berjalan", earlier weeks "Selesai"; *Target*, *Realisasi*, *Selisih* = target − realisasi (negative in warning tone with "Di atas target") (AC-019-1). |
| MT-RP-13 | Last week Rp500.000, this week Rp450.000; nothing the week before last. | This week: "vs minggu lalu" "−Rp50.000 (−10,0%)" (AC-019-3); last week: "—" (AC-019-2). |
| MT-RP-14 | Weeks of a month without a budget, and a week across two months where one has no budget. | "Tidak dilacak" for weeks without a target; a split week with a target for one month only shows the target with "sebagian". *Total* adds the targets that exist and all spending. |
| MT-RP-15 | A new household (no spending, no budget). | "Belum ada data mingguan" with a hint to record with + Catat. |

### 5.3 Laporan bulanan (S-12, US-020, US-021, M4.3)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-RP-16 | **Laporan** → tab **Bulanan**. | This month (household timezone), ‹ › to move months; **Mingguan** goes back to S-11. |
| MT-RP-17 | A month with a budget and spending in several categories, incl. `Telur` and `telur`, and one deleted expense. | *Pengeluaran*, *Sisa anggaran* (or "Melebihi anggaran" with "−Rp…" in danger style), "dari Rp… · x,x% terpakai" (AC-020-1). *Per kategori* largest first, amounts adding up to *Pengeluaran* (AC-020-3). *Barang terbesar*: up to 10 names by total, `Telur`/`telur` as one row "2×". The deleted expense appears nowhere (AC-020-2). |
| MT-RP-18 | *Per minggu* of a month. | One row per week of the month (a 1-day week reads "1 Nov"); *Target* or "Tidak dilacak"; *Realisasi* ("—" for weeks not started); status badge; "Di atas target" under an over-target actual. |
| MT-RP-19 | Needs a past month whose budget was set while it ran (e.g. October, opened in November). Note its weekly targets, then edit an October expense's amount in November; reopen the October report. | Targets are the ones frozen in October (AC-021-1); after the edit *Pengeluaran* and that week's *Realisasi* change, the targets do not (AC-021-2, BR-011). |
| MT-RP-20 | A month without a budget; a future month. | "Belum diatur" instead of the remaining budget; all weeks "Tidak dilacak"; a future month shows Rp0 and "Akan datang". |

## 6. UI refinements — M6 (MVP 1.1)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-UI-01 | Phone width (≤ 390 px): open Ringkasan, scroll. | Top bar shows mark, household, avatar and stays on top. A bottom bar shows five items with icons and labels; the current page is highlighted. The round "+" button sits bottom right above the bar. |
| MT-UI-02 | Phone width: tap "+", record Teh 10k, then tap Batalkan in the toast. | The sheet opens. After saving, the toast appears above the bar and the "+" button, and Batalkan works. |
| MT-UI-03 | Desktop width (≥ 1024 px). | Navigation and "+ Catat" are in the header. No bottom bar and no floating button. |
| MT-UI-04 | Open Kategori in the entry sheet, Periode and Kategori on Transaksi, and Zona waktu on Rumah tangga. Use the mouse, then the keyboard (Enter, arrows, Escape). | A styled list opens under the field with a check on the chosen option. The keyboard works. In the sheet, the list is not hidden behind the sheet. |
| MT-UI-05 | Pengaturan. | Profil, Anggota & undangan, Kategori and Rumah tangga are listed with icons. Below them is a separate red "Keluar" button with an icon, and it logs out. The header and Profil have no Keluar. |
| MT-UI-06 | Profil without a photo: hover the avatar, then click it. | A camera overlay shows on hover. The click opens the file picker, and the chosen photo is saved. |
| MT-UI-07 | Profil with a photo: click the avatar. | A menu with Ganti foto and Hapus foto. Both work. |
| MT-UI-08 | With a photo: open Transaksi, open a transaction, go back, open it again; also Anggota & undangan and the header. Repeat in `pnpm dev`. | The photo shows everywhere, never a broken image. |
| MT-UI-09 | Tablet width (768–1023 px, e.g. 820 × 1180): open Ringkasan, then tap "+". | Same shell as on a phone: top bar with mark, household and avatar, the bottom bar with five items and the round "+" bottom right. The page content keeps its tablet layout (two columns on Ringkasan). |

## 7. Text entry and price badges — M7 (MVP 2)

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-CP-01 | + Catat → **Tulis atau tempel**, type `ayam setengah kilo 24k` and `telur 2kg @28k`, Baca. | The normal form shows ayam 0,5 kg Rp24.000 and telur 2 kg × Rp28.000; total Rp80.000; "Terbaca 2 item". Simpan saves one transaction. |
| MT-CP-02 | Type `kangkung 10`. | Price Rp10.000 with "dibaca Rp10.000"; no issue (D2-13). |
| MT-CP-03 | Type `kopi 18k #b`, Baca, press Simpan, then pick Belanja Dapur. | "Kategori “b” tidak ditemukan. Pilih:" with Belanja Dapur and Belanja; Simpan says "Masih ada 1 hal yang perlu dicek."; after the pick it saves. |
| MT-CP-04 | Paste a receipt with `DISKON -2.000` and a `TOTAL` that differs. | The discount note sits under the item, and the warning "Struk … · tercatat … · selisih …" shows; saving is allowed. |
| MT-CP-05 | Paste a WhatsApp export with two messages. | The first message is loaded with "Ini ekspor chat dengan 2 pesan …" (Impor for many messages arrives in M8). |
| MT-CP-06 | Record an item bought before at another price, then open Transaksi and its detail. | Badge ↑/↓ with the compact amount; hover or keyboard focus shows "Naik Rp… dari Rp… (tanggal)"; on the row, the largest change and "+N" for the others. |
| MT-CP-07 | Close and reopen the sheet after using Tulis atau tempel. | It reopens in the last mode used. Editing a transaction always opens the form. |
| MT-CP-08 | Open **Format tabel Lumbung**, press Salin prompt untuk AI, paste it elsewhere. | The prompt of UX spec MVP 2 §3.1 is copied; "Prompt disalin." shows. |

## 8. Import, chat, recap and price changes — M8–M10 (MVP 2)

Chat scenarios need a real bot: put a token from @BotFather in `services/api/.env`
(`TELEGRAM_BOT_TOKEN`, never committed or shared) and start the API; or run them against
the fake Bot API (`TELEGRAM_FAKE=true`, `/api/v1/_test/telegram`).

| ID | Steps | Expected |
| -- | ----- | -------- |
| MT-CP-09 | Transaksi → **Impor**, upload a CSV/XLSX from Excel or Google Sheets with a header. | Columns proposed; Periksa groups rows by date + toko; totals and row count shown; Simpan semua records them all (US-032). |
| MT-CP-10 | Upload the same file again. | "File ini sudah diimpor …" with the date and row count; you can continue or cancel (US-034). |
| MT-CP-11 | Profil → **Hubungkan Telegram**, open the link on the phone, press Start. | The bot says "Terhubung ke … sebagai …"; Profil shows the Telegram account without a reload (US-024). |
| MT-CP-12 | Send `teh 10k`, then `teh 10k, gula 15k`. | "✅ Tercatat …" with **Batalkan** within 2 s; one transaction each; they show on Ringkasan (US-028). |
| MT-CP-13 | Send `kopi 18k #b`, tap **Belanja**. | The bot asks which category; after the tap the question turns into "Tercatat" (US-029). |
| MT-CP-14 | Send `gula`, then `harga 15k`; send `garam`, then tap **Buang**. | Gula is recorded after the fix; garam is discarded and nothing is recorded (US-029). |
| MT-CP-15 | Tap **Batalkan** on a recorded reply; send `batal` after another entry. | The reply becomes "↩️ Dibatalkan: …"; the transactions are gone from the web (US-030). |
| MT-CP-16 | Reply `harga 12k` to a recorded reply; send `tanggal kemarin`, `tambah es batu 5k`, `kategori jajan`. | "✏️ Diubah …" for each valid change; an unknown category lists choices and changes nothing (US-031). |
| MT-CP-17 | Send `sisa minggu ini`, `hari ini habis berapa`, `transaksi terakhir`, `kapan gajian?`. | Figures match Ringkasan; the last asks for something the bot can answer (US-035). |
| MT-CP-18 | Send a photo, an XLSX file and `/bantuan`. | Text-only explanation, a pointer to Impor, and examples (US-025). |
| MT-CP-19 | Leave the recap on over a Monday 07:00 (or start the API later that week); then send `/rekap mati`. | One "📊 Rekap …" for the ended week; nothing more after switching it off; Profil shows Mati (US-036). |
| MT-CP-20 | Record an item at a new price; open Laporan bulanan. | "Harga berubah bulan ini" lists it with old → new and the badge; the Monday recap lists rises (US-037). |

### Run log

| Date | Tester | Result | Notes |
| ---- | ------ | ------ | ----- |
| | | | |
