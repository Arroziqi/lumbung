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
