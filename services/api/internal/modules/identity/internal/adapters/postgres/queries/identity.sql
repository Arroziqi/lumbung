-- name: CreateUser :exec
INSERT INTO identity.users (id, email, password_hash, full_name, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5);

-- name: GetUserByEmail :one
SELECT u.id, u.email, u.password_hash, u.full_name, u.locale, a.etag AS avatar_etag
FROM identity.users u LEFT JOIN identity.user_avatars a ON a.user_id = u.id
WHERE lower(u.email) = lower(@email::text);

-- name: GetUserByID :one
SELECT u.id, u.email, u.password_hash, u.full_name, u.locale, a.etag AS avatar_etag
FROM identity.users u LEFT JOIN identity.user_avatars a ON a.user_id = u.id
WHERE u.id = $1;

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
SELECT u.id, u.email, u.full_name, a.etag AS avatar_etag
FROM identity.users u LEFT JOIN identity.user_avatars a ON a.user_id = u.id
WHERE u.id = ANY(@ids::uuid[]);

-- name: UpdateFullName :execrows
UPDATE identity.users SET full_name = $2, updated_at = $3 WHERE id = $1;

-- name: UpsertAvatar :exec
INSERT INTO identity.user_avatars (user_id, content_type, bytes, etag, updated_at)
VALUES ($1, 'image/webp', $2, $3, $4)
ON CONFLICT (user_id) DO UPDATE SET bytes = EXCLUDED.bytes, etag = EXCLUDED.etag, updated_at = EXCLUDED.updated_at;

-- name: DeleteAvatar :exec
DELETE FROM identity.user_avatars WHERE user_id = $1;

-- name: GetAvatar :one
SELECT bytes, etag FROM identity.user_avatars WHERE user_id = $1;
