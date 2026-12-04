-- name: RevokeUnusedLinkCodes :exec
-- A new code invalidates the user's earlier unused codes (SRS-CHN-001); they stay for
-- the hourly count.
UPDATE capture.link_codes SET revoked_at = @now
WHERE user_id = @user_id AND used_at IS NULL AND revoked_at IS NULL;

-- name: CountLinkCodesSince :one
-- BR-028: at most 5 codes per user per hour, whatever became of them.
SELECT count(*) FROM capture.link_codes WHERE user_id = @user_id AND created_at > @since;

-- name: CreateLinkCode :exec
INSERT INTO capture.link_codes (code_sha256, user_id, created_at, expires_at)
VALUES (@code_sha256, @user_id, @created_at, @expires_at);

-- name: UseLinkCode :one
-- Single use, not expired (SRS-CHN-002); the row lock serializes two /start with one code.
UPDATE capture.link_codes SET used_at = @now
WHERE code_sha256 = @code_sha256 AND used_at IS NULL AND revoked_at IS NULL AND expires_at > @now
RETURNING user_id;

-- name: GetChannelLinkByUser :one
SELECT user_id, telegram_user_id, telegram_name, telegram_username, linked_at, recap_enabled
FROM capture.channel_links WHERE user_id = @user_id;

-- name: GetChannelLinkByTelegram :one
SELECT user_id, telegram_user_id, telegram_name, telegram_username, linked_at, recap_enabled
FROM capture.channel_links WHERE telegram_user_id = @telegram_user_id;

-- name: SetRecapEnabled :execrows
-- SRS-RCP-004: /rekap nyala|mati and Profil.
UPDATE capture.channel_links SET recap_enabled = @recap_enabled WHERE user_id = @user_id;

-- name: RecapLinks :many
-- Members with the recap on and their last recap week (SRS-RCP-001).
SELECT user_id, telegram_user_id, last_recap_week FROM capture.channel_links
WHERE recap_enabled ORDER BY user_id;

-- name: ClaimRecapWeek :execrows
-- SRS-RCP-003: claims the week once; a concurrent or repeated run gets 0 rows.
UPDATE capture.channel_links SET last_recap_week = @week
WHERE user_id = @user_id AND recap_enabled AND (last_recap_week IS NULL OR last_recap_week < @week);

-- name: UpsertChannelLink :exec
-- Linking a user who already has a Telegram account replaces the old link (SRS-CHN-005).
INSERT INTO capture.channel_links (user_id, telegram_user_id, telegram_name, telegram_username, linked_at)
VALUES (@user_id, @telegram_user_id, @telegram_name, @telegram_username, @linked_at)
ON CONFLICT (user_id) DO UPDATE SET telegram_user_id = EXCLUDED.telegram_user_id,
    telegram_name = EXCLUDED.telegram_name, telegram_username = EXCLUDED.telegram_username, linked_at = EXCLUDED.linked_at;

-- name: DeleteChannelLinkByUser :execrows
DELETE FROM capture.channel_links WHERE user_id = @user_id;

-- name: DeleteChannelLinkByTelegram :execrows
DELETE FROM capture.channel_links WHERE telegram_user_id = @telegram_user_id;

-- name: CountStartAttemptsSince :one
-- BR-028: /start with a code at most 10 times per Telegram user per hour.
SELECT count(*) FROM capture.telegram_updates
WHERE from_id = @from_id AND received_at > @since AND outcome IN ('linked', 'link_invalid', 'link_conflict');

-- name: PeekLinkCode :one
-- The owner of a valid code, without using it (a refused link keeps the code).
SELECT user_id FROM capture.link_codes
WHERE code_sha256 = @code_sha256 AND used_at IS NULL AND revoked_at IS NULL AND expires_at > @now;
