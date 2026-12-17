---
id: GLOSSARY
title: Glossary (Ubiquitous Language)
status: Accepted
version: 1.7.0
owner: Product Owner
last_updated: 2026-12-17
---

# Glossary

One concept, one name, everywhere: docs, API, database, Go, TypeScript, UI keys.
UI labels (Bahasa Indonesia) are shown for reference; the English term is used in code.

| Term (code) | UI label (id-ID) | Definition | Module |
| ----------- | ---------------- | ---------- | ------ |
| `user` | Pengguna | A person with login credentials. Owns no financial data directly. | identity |
| `session` | Sesi | A server-side login session holding a rotating refresh token. | identity |
| `avatar` | Foto profil | User's 256×256 profile photo, or initials when absent. | identity |
| `password reset` | Atur ulang kata sandi | Single-use, 60-minute emailed token that lets a user set a new password. | identity |
| `household` | Rumah tangga | Ownership boundary for all financial data. | household |
| `member` | Anggota | A user's membership in a household, with a `role`. | household |
| `role` | Peran | `owner` or `member`. | household |
| `owner` | Pemilik | Role that manages budget, categories, members, settings. | household |
| `invitation` | Undangan | Single-use, expiring token to join a household; `link` or `email` kind. | household |
| `category` | Kategori | Household-defined classification of a transaction. Archived, never deleted. | ledger |
| `transaction` | Transaksi / Pengeluaran | A financial event on a `transaction_date` with ≥ 1 item. MVP 1: `type = expense`. | ledger |
| `item` | Barang / Item | A line in a transaction: name, quantity, unit, unit price, subtotal. | ledger |
| `quick entry` | Catat pengeluaran | Default state of the entry form: one item with name, price, category, date. Same entity as detailed entry. | ledger |
| `detailed entry` | Tambah item lain / detail | The same entry form with optional sections expanded: quantity, unit, price basis, extra items (like a receipt), description, notes. | ledger |
| `entry suggestion` | Saran | Frequent item name or price shown as a pill under the field. | ledger |
| `entry text` | Tulis atau tempel | Text a member types, pastes or sends by chat to record expenses: free text or a table (MVP 2, PRD-MVP2 FR-13). | capture |
| `photo entry` | Foto | A photo of a receipt or a transfer/QRIS proof, with an optional caption, read into draft entries (MVP 3, FR-35, BR-039). The OCR text is never stored. | capture |
| `caption` | Keterangan | The member's words sent with a photo, e.g. `bensin`: the item name, or the member's own list (BR-039 rule 7). | capture |
| `entry parser` | — | Deterministic rules that turn entry text into an entry draft (MVP 2). | capture |
| `entry draft` | Draf | Proposed transactions with items, not yet recorded, with uncertain fields marked (MVP 2). | capture |
| `Lumbung table` | Format tabel Lumbung | Documented column order `nama \| jumlah \| satuan \| harga \| total` the parser always accepts (MVP 2). | capture |
| `import` | Impor | Bulk recording from a CSV/XLSX file or a pasted spreadsheet range, through a preview (MVP 2). | capture |
| `channel` | — | Where an input arrives: `web`, `telegram`, later `whatsapp`; stored as the transaction `source` (MVP 2). | capture |
| `channel link` | Hubungkan Telegram | Link between one chat account and one user, made with a one-time code (MVP 2). | capture |
| `weekly recap` | Rekap mingguan | Monday chat message with last week's actual, target and top categories (MVP 2). | capture |
| `price change` | Harga naik / Harga turun | Difference between an item's unit price and its previous purchase (same name and unit), shown as a badge such as `↑2k` (MVP 2, BR-031). | ledger / reporting |
| `income` | Pemasukan | Money coming into the household: a transaction with `type = income` and no items; never counted as spending (MVP 3, SRS-INC-*). | ledger |
| `income category` | Kategori pemasukan | A category with `kind = income` (Gaji, Usaha, Lainnya by default); separate from expense categories (MVP 3). | ledger |
| `budget period` | Periode anggaran | The household's budget month, starting on its start day 1–28; the calendar month when the start day is 1 (MVP 3, BR-032). | budgeting |
| `transition period` | Periode transisi | The one period between the old and the new start day after a change (MVP 3, BR-033). | budgeting |
| `forecast` | Perkiraan akhir periode | Expected spending at the end of the current period (MVP 3, BR-034). | reporting |
| `insight` | Temuan | A rule-based finding with its numbers and one suggestion (MVP 3, BR-035). | reporting |
| `recipe` | Resep | A dish with servings and ingredients (name, quantity, unit) (MVP 3). | planning |
| `meal plan` | Rencana masak / Menu | Dishes planned per date and meal (MVP 3). | planning |
| `meal` | Waktu makan | Sarapan, makan siang or makan malam (MVP 3, D3-09). | planning |
| `shopping list` | Daftar belanja | Lines to buy for a date range, from the meal plan or added by hand, ticked by recorded purchases (MVP 3, BR-037). | planning |
| `shopping plan` | Rencana belanja bulanan | Per period, items with a planned amount and how many times they are bought (MVP 3). | planning |
| `store section` | Seksi toko | A household-defined place to buy (Pasar, Minimarket, Buah, Lainnya) grouping shopping lines (MVP 3). | planning |
| `reminder` | Pengingat | A chat message sent on a schedule or when a target is crossed, switched per member (MVP 3, BR-038). | capture |
| `pace` | Laju pengeluaran | Cumulative actual of the month compared with the budget spread evenly by day. | reporting |
| `price basis` | — | Whether the user entered `unit` price or the line `total`. | ledger |
| `subtotal` | Subtotal | Authoritative amount of one item (integer IDR). | ledger |
| `total amount` | Total | Sum of item subtotals of a transaction. | ledger |
| `transaction date` | Tanggal | Calendar date the spending happened (household timezone). Decides reporting period. | ledger |
| `source` | — | Channel a transaction came from: `web` (MVP 1), later `whatsapp`, `telegram`, `api`. | ledger |
| `period` | Periode | A calendar month, written `YYYY-MM`. | budgeting |
| `monthly budget` | Anggaran bulanan | Planned spending amount for a household and period. | budgeting |
| `budget revision` | Riwayat anggaran | Immutable record of each monthly budget amount change. | budgeting |
| `week` | Minggu | Calendar week Monday–Sunday, identified by its Monday (`week_start`). | budgeting / reporting |
| `segment` | — | Intersection of one week and one month. A week has 1 or 2 segments. | budgeting |
| `weekly allocation` | Target mingguan | Stored target of one segment (`budgeting.weekly_allocations` row). | budgeting |
| `target` | Target | Recommended spending for a segment or week. Never a limit. | budgeting |
| `actual` | Realisasi | Sum of non-deleted expense subtotals in a date range. Always computed from ledger. | ledger / reporting |
| `remaining budget` | Sisa anggaran | Monthly budget − monthly actual. May be negative. | reporting |
| `allocatable` | — | Amount the engine distributes over segments in a rebalance. | budgeting |
| `rollover` | — | Rebalance that happens when a segment becomes current. | budgeting |
| `rebalance` | — | Recalculation of targets for a set of segments. | budgeting |
| `untracked segment` | — | Segment that ended before its budget existed; target is `NULL`. | budgeting |
| `segment status` | — | `closed` (ended), `current` (contains today), `planned` (future). | budgeting |
| `over budget` | Melebihi anggaran | Actual > target (week) or actual > budget (month). Informational. | reporting |
| `utilization` | Pemakaian | Actual ÷ budget × 100, `null` when budget is 0. | reporting |
| `module` | — | A bounded context implemented as one folder per app (backend/frontend). | architecture |
| `public contract` | — | The only surface of a module others may use: interfaces, DTOs, events. | architecture |
| `kernel` | — | Small shared library of pure primitives (money, calendar, ids, errors). | architecture |
