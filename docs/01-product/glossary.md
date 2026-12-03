---
id: GLOSSARY
title: Glossary (Ubiquitous Language)
status: Accepted
version: 1.5.0
owner: Product Owner
last_updated: 2026-12-03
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
| `entry parser` | — | Deterministic rules that turn entry text into an entry draft (MVP 2). | capture |
| `entry draft` | Draf | Proposed transactions with items, not yet recorded, with uncertain fields marked (MVP 2). | capture |
| `Lumbung table` | Format tabel Lumbung | Documented column order `nama \| jumlah \| satuan \| harga \| total` the parser always accepts (MVP 2). | capture |
| `import` | Impor | Bulk recording from a CSV/XLSX file or a pasted spreadsheet range, through a preview (MVP 2). | capture |
| `channel` | — | Where an input arrives: `web`, `telegram`, later `whatsapp`; stored as the transaction `source` (MVP 2). | capture |
| `channel link` | Hubungkan Telegram | Link between one chat account and one user, made with a one-time code (MVP 2). | capture |
| `weekly recap` | Rekap mingguan | Monday chat message with last week's actual, target and top categories (MVP 2). | capture |
| `price change` | Harga naik / Harga turun | Difference between an item's unit price and its previous purchase (same name and unit), shown as a badge such as `↑2k` (MVP 2, BR-031). | ledger / reporting |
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
