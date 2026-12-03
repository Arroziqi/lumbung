-- name: CreateImport :exec
INSERT INTO capture.imports (id, household_id, created_by, kind, content, content_sha256, created_at, expires_at)
VALUES (@id, @household_id, @created_by, @kind, @content, @content_sha256, @created_at, @expires_at);

-- name: GetImport :one
-- An import is its creator's working state (SRS MVP 2 §4); expired ones do not exist.
SELECT id, household_id, created_by, kind, content, content_sha256, created_at, expires_at
FROM capture.imports
WHERE id = @id AND household_id = @household_id AND created_by = @created_by AND expires_at > @now;

-- name: DeleteExpiredImports :execrows
-- Maintenance across households (SRS-IMP-011): runs when an import starts until the
-- cleanup job (M10) takes over. Uses ix_imports_expires.
DELETE FROM capture.imports WHERE expires_at <= @now;

-- name: GetImportForUpdate :one
SELECT id, household_id, created_by, kind, content, content_sha256, created_at, expires_at
FROM capture.imports
WHERE id = @id AND household_id = @household_id AND created_by = @created_by AND expires_at > @now
FOR UPDATE;

-- name: DeleteImport :exec
DELETE FROM capture.imports WHERE id = @id AND household_id = @household_id;

-- name: CreateImportRecord :exec
INSERT INTO capture.import_records (id, household_id, created_by, import_id, content_sha256, idempotency_key,
    row_count, skipped_count, transaction_count, total_amount, date_from, date_to, confirmed_at)
VALUES (@id, @household_id, @created_by, @import_id, @content_sha256, @idempotency_key,
    @row_count, @skipped_count, @transaction_count, @total_amount, @date_from, @date_to, @confirmed_at);

-- name: GetImportRecordByKey :one
-- Uses uq_import_records_key (BR-024).
SELECT * FROM capture.import_records
WHERE household_id = @household_id AND created_by = @created_by AND idempotency_key = @idempotency_key;

-- name: LatestImportRecordBySHA256 :one
-- Uses ix_import_records_sha256 (SRS-IMP-008).
SELECT * FROM capture.import_records
WHERE household_id = @household_id AND content_sha256 = @content_sha256
ORDER BY confirmed_at DESC
LIMIT 1;
