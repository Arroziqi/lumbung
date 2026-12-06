-- name: CreateCategory :exec
INSERT INTO ledger.categories (id, household_id, name, icon, color, sort_order, is_default, kind, created_at, updated_at)
VALUES (@id, @household_id, @name, @icon, @color, @sort_order, @is_default, @kind, @created_at, @created_at);

-- name: ListCategories :many
SELECT id, household_id, name, icon, color, sort_order, is_default, archived_at, kind
FROM ledger.categories
WHERE household_id = @household_id AND (@include_archived::boolean OR archived_at IS NULL)
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind')::text)
ORDER BY sort_order, lower(name), id;

-- name: GetCategoryForUpdate :one
SELECT id, household_id, name, icon, color, sort_order, is_default, archived_at, kind
FROM ledger.categories
WHERE id = @id AND household_id = @household_id
FOR UPDATE;

-- name: UpdateCategory :exec
UPDATE ledger.categories
SET name = @name, icon = @icon, color = @color, sort_order = @sort_order, updated_at = @updated_at
WHERE id = @id AND household_id = @household_id;

-- name: ArchiveCategory :exec
UPDATE ledger.categories SET archived_at = @archived_at, updated_at = @archived_at
WHERE id = @id AND household_id = @household_id AND archived_at IS NULL;

-- name: CountCategories :one
SELECT count(*) FROM ledger.categories WHERE household_id = @household_id;

-- name: GetCategoryForShare :one
-- Locks the category against a concurrent archive while a transaction uses it (SRS-CAT-004).
SELECT id, household_id, name, icon, color, sort_order, is_default, archived_at, kind
FROM ledger.categories
WHERE id = @id AND household_id = @household_id
FOR SHARE;

-- name: InsertTransaction :exec
INSERT INTO ledger.transactions (id, household_id, category_id, type, source, description, transaction_date, notes,
    total_amount, item_count, version, created_by, updated_by, created_at, updated_at)
VALUES (@id, @household_id, @category_id, @type, @source, @description, @transaction_date, @notes,
    @total_amount, @item_count, 1, @created_by, @created_by, @created_at, @created_at);

-- name: InsertItem :exec
INSERT INTO ledger.transaction_items (id, transaction_id, household_id, position, name, quantity, unit, price_basis, unit_price, subtotal, created_at)
VALUES (@id, @transaction_id, @household_id, @position, @name, (@quantity::text)::numeric, @unit, @price_basis, @unit_price, @subtotal, @created_at);

-- Filters shared by the history queries (SRS-TRX-011): household, not deleted, optional
-- inclusive date range, category, and a lower-case LIKE pattern on description or item name.

-- name: ListTransactions :many
SELECT t.id, t.household_id, t.category_id, t.transaction_date, t.description, t.notes, t.total_amount, t.version,
       t.created_by, t.updated_by, t.created_at, t.updated_at, t.source, t.type
FROM ledger.transactions t
WHERE t.household_id = @household_id AND t.deleted_at IS NULL
  AND (sqlc.narg('from_date')::date IS NULL OR t.transaction_date >= sqlc.narg('from_date')::date)
  AND (sqlc.narg('to_date')::date IS NULL OR t.transaction_date <= sqlc.narg('to_date')::date)
  AND (sqlc.narg('category_id')::uuid IS NULL OR t.category_id = sqlc.narg('category_id')::uuid)
  AND (sqlc.narg('type')::text IS NULL OR t.type = sqlc.narg('type')::text)
  AND (sqlc.narg('pattern')::text IS NULL OR lower(t.description) LIKE sqlc.narg('pattern')::text
       OR EXISTS (SELECT 1 FROM ledger.transaction_items i WHERE i.transaction_id = t.id AND lower(i.name) LIKE sqlc.narg('pattern')::text))
ORDER BY t.transaction_date DESC, t.created_at DESC, t.id DESC
LIMIT @page_size OFFSET @page_offset;

-- name: CountTransactions :one
SELECT count(*) AS items, COALESCE(sum(t.total_amount) FILTER (WHERE t.type = 'expense'), 0)::bigint AS total,
       COALESCE(sum(t.total_amount) FILTER (WHERE t.type = 'income'), 0)::bigint AS income
FROM ledger.transactions t
WHERE t.household_id = @household_id AND t.deleted_at IS NULL
  AND (sqlc.narg('from_date')::date IS NULL OR t.transaction_date >= sqlc.narg('from_date')::date)
  AND (sqlc.narg('to_date')::date IS NULL OR t.transaction_date <= sqlc.narg('to_date')::date)
  AND (sqlc.narg('category_id')::uuid IS NULL OR t.category_id = sqlc.narg('category_id')::uuid)
  AND (sqlc.narg('type')::text IS NULL OR t.type = sqlc.narg('type')::text)
  AND (sqlc.narg('pattern')::text IS NULL OR lower(t.description) LIKE sqlc.narg('pattern')::text
       OR EXISTS (SELECT 1 FROM ledger.transaction_items i WHERE i.transaction_id = t.id AND lower(i.name) LIKE sqlc.narg('pattern')::text));

-- name: DayTotals :many
SELECT t.transaction_date AS day, count(*) AS items, COALESCE(sum(t.total_amount) FILTER (WHERE t.type = 'expense'), 0)::bigint AS total
FROM ledger.transactions t
WHERE t.household_id = @household_id AND t.deleted_at IS NULL
  AND (sqlc.narg('from_date')::date IS NULL OR t.transaction_date >= sqlc.narg('from_date')::date)
  AND (sqlc.narg('to_date')::date IS NULL OR t.transaction_date <= sqlc.narg('to_date')::date)
  AND (sqlc.narg('category_id')::uuid IS NULL OR t.category_id = sqlc.narg('category_id')::uuid)
  AND (sqlc.narg('type')::text IS NULL OR t.type = sqlc.narg('type')::text)
  AND (sqlc.narg('pattern')::text IS NULL OR lower(t.description) LIKE sqlc.narg('pattern')::text
       OR EXISTS (SELECT 1 FROM ledger.transaction_items i WHERE i.transaction_id = t.id AND lower(i.name) LIKE sqlc.narg('pattern')::text))
  AND t.transaction_date = ANY(@days::date[])
GROUP BY t.transaction_date;

-- name: MonthTotals :many
SELECT to_char(t.transaction_date, 'YYYY-MM')::text AS period, count(*) AS items, COALESCE(sum(t.total_amount) FILTER (WHERE t.type = 'expense'), 0)::bigint AS total
FROM ledger.transactions t
WHERE t.household_id = @household_id AND t.deleted_at IS NULL
  AND (sqlc.narg('from_date')::date IS NULL OR t.transaction_date >= sqlc.narg('from_date')::date)
  AND (sqlc.narg('to_date')::date IS NULL OR t.transaction_date <= sqlc.narg('to_date')::date)
  AND (sqlc.narg('category_id')::uuid IS NULL OR t.category_id = sqlc.narg('category_id')::uuid)
  AND (sqlc.narg('type')::text IS NULL OR t.type = sqlc.narg('type')::text)
  AND (sqlc.narg('pattern')::text IS NULL OR lower(t.description) LIKE sqlc.narg('pattern')::text
       OR EXISTS (SELECT 1 FROM ledger.transaction_items i WHERE i.transaction_id = t.id AND lower(i.name) LIKE sqlc.narg('pattern')::text))
  AND to_char(t.transaction_date, 'YYYY-MM') = ANY(@periods::text[])
GROUP BY 1;

-- name: ItemsOf :many
SELECT id, transaction_id, position, name, quantity::text AS quantity, unit, price_basis, unit_price, subtotal
FROM ledger.transaction_items
WHERE household_id = @household_id AND transaction_id = ANY(@transaction_ids::uuid[])
ORDER BY transaction_id, position;

-- name: GetTransaction :one
SELECT t.id, t.household_id, t.category_id, t.transaction_date, t.description, t.notes, t.total_amount, t.version,
       t.created_by, t.updated_by, t.created_at, t.updated_at, t.source, t.type
FROM ledger.transactions t
WHERE t.id = @id AND t.household_id = @household_id AND t.deleted_at IS NULL;

-- name: GetTransactionForUpdate :one
SELECT t.id, t.household_id, t.category_id, t.transaction_date, t.description, t.notes, t.total_amount, t.version,
       t.created_by, t.updated_by, t.created_at, t.updated_at, t.source, t.type
FROM ledger.transactions t
WHERE t.id = @id AND t.household_id = @household_id AND t.deleted_at IS NULL
FOR UPDATE;

-- name: UpdateTransaction :execrows
-- SRS-TRX-007: only the version the client read is updated; version moves by one.
UPDATE ledger.transactions
SET category_id = @category_id, transaction_date = @transaction_date, description = @description, notes = @notes,
    total_amount = @total_amount, item_count = @item_count, version = version + 1, updated_by = @updated_by, updated_at = @updated_at
WHERE id = @id AND household_id = @household_id AND version = @version AND deleted_at IS NULL;

-- name: DeleteItems :exec
DELETE FROM ledger.transaction_items WHERE transaction_id = @transaction_id AND household_id = @household_id;

-- name: SoftDeleteTransaction :exec
UPDATE ledger.transactions SET deleted_at = @deleted_at, deleted_by = @deleted_by, updated_at = @deleted_at
WHERE id = @id AND household_id = @household_id AND deleted_at IS NULL;

-- name: SuggestionRows :many
-- SRS-TRX-014: every item of the household's live transactions since @since (180 days).
SELECT i.name, t.category_id, i.subtotal, t.transaction_date, t.created_at
FROM ledger.transaction_items i
JOIN ledger.transactions t ON t.id = i.transaction_id AND t.household_id = i.household_id
WHERE i.household_id = @household_id AND t.deleted_at IS NULL AND t.transaction_date >= @since
ORDER BY t.transaction_date DESC, t.created_at DESC, i.position;
-- name: SpendingByDay :many
-- SpendingReader (backend architecture §4.1): Σ total_amount of live expenses per day.
SELECT transaction_date AS day, sum(total_amount)::bigint AS total
FROM ledger.transactions
WHERE household_id = @household_id AND deleted_at IS NULL AND type = 'expense'
  AND transaction_date BETWEEN @from_date AND @to_date
GROUP BY transaction_date
ORDER BY transaction_date;

-- name: SpendingByCategory :many
-- SpendingReader.ActualByCategory (SRS-RPT-005): Σ total_amount of live expenses per
-- category in from..to; categories without spending are absent. Largest first, ties by name.
SELECT c.id, c.name, c.icon, c.color, c.archived_at, sum(t.total_amount)::bigint AS total
FROM ledger.transactions t
JOIN ledger.categories c ON c.id = t.category_id AND c.household_id = t.household_id
WHERE t.household_id = @household_id AND t.deleted_at IS NULL AND t.type = 'expense'
  AND t.transaction_date BETWEEN @from_date AND @to_date
GROUP BY c.id
HAVING sum(t.total_amount) > 0
ORDER BY total DESC, lower(c.name), c.id;

-- name: RecentTransactions :many
-- TransactionReader.Recent (AC-018-1): the latest live transactions dated on or before
-- @up_to, in history order (SRS-TRX-011), with their category and first item name.
SELECT t.id, t.transaction_date, t.description, t.total_amount, t.item_count, t.created_by,
       c.id AS category_id, c.name AS category_name, c.icon, c.color, c.archived_at,
       COALESCE((SELECT i.name FROM ledger.transaction_items i
                 WHERE i.transaction_id = t.id AND i.household_id = t.household_id
                 ORDER BY i.position LIMIT 1), '')::text AS first_item
FROM ledger.transactions t
JOIN ledger.categories c ON c.id = t.category_id AND c.household_id = t.household_id
WHERE t.household_id = @household_id AND t.deleted_at IS NULL AND t.type = 'expense' AND t.transaction_date <= @up_to
ORDER BY t.transaction_date DESC, t.created_at DESC, t.id DESC
LIMIT @row_limit;

-- name: TopItems :many
-- SpendingReader.TopItems (SRS-RPT-003): items of live transactions in from..to grouped by
-- name ignoring case (shown as the latest spelling), by spend; ties by name.
SELECT (array_agg(i.name ORDER BY t.transaction_date DESC, t.created_at DESC, i.position))[1]::text AS name,
       sum(i.subtotal)::bigint AS total, count(*)::bigint AS times
FROM ledger.transaction_items i
JOIN ledger.transactions t ON t.id = i.transaction_id AND t.household_id = i.household_id
WHERE i.household_id = @household_id AND t.deleted_at IS NULL
  AND t.transaction_date BETWEEN @from_date AND @to_date
GROUP BY lower(i.name)
ORDER BY total DESC, lower(i.name)
LIMIT @row_limit;

-- name: HistoryRows :many
-- SRS-PRS-009 (MVP 2): every item of the household's live transactions since @since, newest
-- first, with what the entry parser learns from it: category, unit and unit price.
SELECT i.name, i.unit, i.unit_price, t.category_id, t.transaction_date
FROM ledger.transaction_items i
JOIN ledger.transactions t ON t.id = i.transaction_id AND t.household_id = i.household_id
WHERE i.household_id = @household_id AND t.deleted_at IS NULL AND t.transaction_date >= @since
ORDER BY t.transaction_date DESC, t.created_at DESC, i.position;

-- name: IncomeTotal :one
-- IncomeReader (SRS-INC-006): Σ total_amount of live income dated from..to.
SELECT COALESCE(sum(total_amount), 0)::bigint AS total
FROM ledger.transactions
WHERE household_id = @household_id AND deleted_at IS NULL AND type = 'income'
  AND transaction_date BETWEEN @from_date AND @to_date;

-- name: LastIncomeCategoryOf :many
-- BR-036 rule 1: the category of the user's most recently recorded live income.
SELECT category_id FROM ledger.transactions
WHERE household_id = @household_id AND created_by = @user_id AND deleted_at IS NULL AND type = 'income'
ORDER BY created_at DESC, id DESC
LIMIT 1;

-- name: LastCategoryOf :many
-- BR-019 rule 3: the category of the user's most recently recorded live transaction.
SELECT category_id FROM ledger.transactions
WHERE household_id = @household_id AND created_by = @user_id AND deleted_at IS NULL AND type = 'expense'
ORDER BY created_at DESC, id DESC -- ids are UUIDv7: a same-instant tie goes to the later one
LIMIT 1;

-- name: PreviousPrices :many
-- BR-031 rule 1: for each given item, the most recent item of a live transaction of the
-- same household with the same name and unit (ignoring case; names are stored with
-- single spaces), dated before it or on the same date and recorded earlier.
SELECT cur.id AS item_id, prev.unit_price, prev.transaction_date
FROM ledger.transaction_items cur
JOIN ledger.transactions ct ON ct.id = cur.transaction_id AND ct.household_id = cur.household_id
CROSS JOIN LATERAL (
    SELECT pi.unit_price, pt.transaction_date
    FROM ledger.transaction_items pi
    JOIN ledger.transactions pt ON pt.id = pi.transaction_id AND pt.household_id = pi.household_id
    WHERE pi.household_id = cur.household_id
      AND lower(pi.name) = lower(cur.name) AND lower(pi.unit) = lower(cur.unit)
      AND pt.deleted_at IS NULL AND pt.id <> ct.id
      AND (pt.transaction_date < ct.transaction_date
           OR (pt.transaction_date = ct.transaction_date AND pt.created_at < ct.created_at))
    ORDER BY pt.transaction_date DESC, pt.created_at DESC
    LIMIT 1
) prev
WHERE cur.household_id = @household_id AND cur.id = ANY(@item_ids::uuid[]);

-- name: PriceChangesInRange :many
-- BR-031 rule 5 (SRS-TRX-019): for each item name + unit bought in @date_from..@date_to
-- (ignoring case), its last unit price in the range against its last unit price before
-- the range, or, for an item first bought in the range, against its first unit price in
-- the range. Only non-zero changes; the caller orders them.
WITH seen AS (
    SELECT lower(i.name) AS name_key, lower(i.unit) AS unit_key, i.name, i.unit, i.unit_price,
           t.transaction_date, t.created_at, i.position
    FROM ledger.transaction_items i
    JOIN ledger.transactions t ON t.id = i.transaction_id AND t.household_id = i.household_id
    WHERE i.household_id = @household_id AND t.deleted_at IS NULL AND t.transaction_date <= @date_to
),
last_in AS (
    SELECT DISTINCT ON (name_key, unit_key) name_key, unit_key, name, unit, unit_price, transaction_date
    FROM seen WHERE transaction_date >= @date_from
    ORDER BY name_key, unit_key, transaction_date DESC, created_at DESC, position DESC
),
first_in AS (
    SELECT DISTINCT ON (name_key, unit_key) name_key, unit_key, unit_price, transaction_date
    FROM seen WHERE transaction_date >= @date_from
    ORDER BY name_key, unit_key, transaction_date, created_at, position
),
before_range AS (
    SELECT DISTINCT ON (name_key, unit_key) name_key, unit_key, unit_price, transaction_date
    FROM seen WHERE transaction_date < @date_from
    ORDER BY name_key, unit_key, transaction_date DESC, created_at DESC, position DESC
)
SELECT l.name, l.unit, l.unit_price AS current_unit_price, l.transaction_date AS current_date,
       COALESCE(b.unit_price, f.unit_price)::bigint AS previous_unit_price,
       COALESCE(b.transaction_date, f.transaction_date)::date AS previous_date
FROM last_in l
JOIN first_in f ON f.name_key = l.name_key AND f.unit_key = l.unit_key
LEFT JOIN before_range b ON b.name_key = l.name_key AND b.unit_key = l.unit_key
WHERE l.unit_price <> COALESCE(b.unit_price, f.unit_price);

-- name: FindDuplicate :one
-- BR-021 possible_duplicate: the latest live transaction of the household on @day with
-- @total and exactly the item names @names (lower case, distinct, sorted).
SELECT t.id, t.total_amount, t.description,
       COALESCE((SELECT i.name FROM ledger.transaction_items i
                 WHERE i.transaction_id = t.id AND i.household_id = t.household_id
                 ORDER BY i.position LIMIT 1), '')::text AS first_item
FROM ledger.transactions t
WHERE t.household_id = @household_id AND t.deleted_at IS NULL AND t.transaction_date = @day AND t.total_amount = @total
  AND (SELECT array_agg(DISTINCT lower(i.name) ORDER BY lower(i.name)) FROM ledger.transaction_items i
       WHERE i.transaction_id = t.id AND i.household_id = t.household_id) = @names::text[]
ORDER BY t.created_at DESC
LIMIT 1;
