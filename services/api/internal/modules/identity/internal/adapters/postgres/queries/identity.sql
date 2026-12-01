-- name: CreateUser :exec
INSERT INTO identity.users (id, email, password_hash, full_name, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5);

-- name: GetUserByEmail :one
SELECT id, email, password_hash, full_name, locale FROM identity.users WHERE lower(email) = lower(@email::text);

-- name: GetUserByID :one
SELECT id, email, password_hash, full_name, locale FROM identity.users WHERE id = $1;

-- name: UpdatePassword :exec
UPDATE identity.users SET password_hash = $2, updated_at = $3 WHERE id = $1;

-- name: CreateSession :exec
INSERT INTO identity.sessions (id, user_id, family_id, refresh_token_hash, user_agent, ip, expires_at, last_used_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8);

-- name: GetSessionByTokenHash :one
SELECT id, user_id, family_id, expires_at, rotated_at, revoked_at
FROM identity.sessions WHERE refresh_token_hash = $1;

-- name: RotateSession :execrows
UPDATE identity.sessions SET rotated_at = $2, last_used_at = $2
WHERE id = $1 AND rotated_at IS NULL AND revoked_at IS NULL;

-- name: RevokeFamily :exec
UPDATE identity.sessions SET revoked_at = $2 WHERE family_id = $1 AND revoked_at IS NULL;

-- name: RevokeUserSessions :exec
UPDATE identity.sessions SET revoked_at = $2 WHERE user_id = $1 AND revoked_at IS NULL;

-- name: InvalidateUnusedResets :exec
UPDATE identity.password_resets SET invalidated_at = $2
WHERE user_id = $1 AND used_at IS NULL AND invalidated_at IS NULL;

-- name: CreatePasswordReset :exec
INSERT INTO identity.password_resets (id, user_id, token_hash, requested_ip, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetPasswordResetByTokenHash :one
SELECT id, user_id, expires_at, used_at, invalidated_at
FROM identity.password_resets WHERE token_hash = $1;

-- name: MarkPasswordResetUsed :execrows
UPDATE identity.password_resets SET used_at = $2
WHERE id = $1 AND used_at IS NULL AND invalidated_at IS NULL;

-- name: GetUserSummaries :many
SELECT id, email, full_name FROM identity.users WHERE id = ANY(@ids::uuid[]);

-- name: UpdateFullName :execrows
UPDATE identity.users SET full_name = $2, updated_at = $3 WHERE id = $1;
