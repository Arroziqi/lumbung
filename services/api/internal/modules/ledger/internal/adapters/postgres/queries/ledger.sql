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
