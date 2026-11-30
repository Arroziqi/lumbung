-- name: CreateCategory :exec
INSERT INTO ledger.categories (id, household_id, name, icon, color, sort_order, is_default, created_at, updated_at)
VALUES (@id, @household_id, @name, @icon, @color, @sort_order, @is_default, @created_at, @created_at);

-- name: ListCategories :many
SELECT id, household_id, name, icon, color, sort_order, is_default, archived_at
FROM ledger.categories
WHERE household_id = @household_id AND (@include_archived::boolean OR archived_at IS NULL)
ORDER BY sort_order, lower(name), id;

-- name: GetCategoryForUpdate :one
SELECT id, household_id, name, icon, color, sort_order, is_default, archived_at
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
SELECT id, household_id, name, icon, color, sort_order, is_default, archived_at
FROM ledger.categories
WHERE id = @id AND household_id = @household_id
FOR SHARE;

-- name: InsertTransaction :exec
INSERT INTO ledger.transactions (id, household_id, category_id, type, source, description, transaction_date, notes,
    total_amount, item_count, version, created_by, updated_by, created_at, updated_at)
VALUES (@id, @household_id, @category_id, 'expense', 'web', @description, @transaction_date, @notes,
    @total_amount, @item_count, 1, @created_by, @created_by, @created_at, @created_at);

-- name: InsertItem :exec
INSERT INTO ledger.transaction_items (id, transaction_id, household_id, position, name, quantity, unit, price_basis, unit_price, subtotal, created_at)
VALUES (@id, @transaction_id, @household_id, @position, @name, (@quantity::text)::numeric, @unit, @price_basis, @unit_price, @subtotal, @created_at);
