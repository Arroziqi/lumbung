-- name: LogTelegramUpdate :execrows
-- A repeat of an update_id inserts nothing (SRS-CHT-009, BR-024).
INSERT INTO capture.telegram_updates (update_id, chat_id, message_id, from_id, received_at, text, outcome)
VALUES (@update_id, @chat_id, @message_id, @from_id, @received_at, @text, @outcome)
ON CONFLICT (update_id) DO NOTHING;

-- name: LastTelegramUpdateID :one
SELECT COALESCE(max(update_id), 0)::bigint FROM capture.telegram_updates;

-- name: EnqueueReply :exec
INSERT INTO capture.outbox (id, update_id, method, chat_id, payload, created_at, next_attempt_at, subject_id)
VALUES (@id, @update_id, @method, @chat_id, @payload, @created_at, @created_at, sqlc.narg('subject_id'));

-- name: DueReplies :many
-- Uses ix_outbox_due; SKIP LOCKED lets the poller and the retry job deliver side by side.
SELECT id, payload, attempts, created_at
FROM capture.outbox
WHERE sent_at IS NULL AND failed_at IS NULL AND next_attempt_at <= @now
ORDER BY next_attempt_at, created_at
LIMIT @lim
FOR UPDATE SKIP LOCKED;

-- name: MarkReplySent :exec
UPDATE capture.outbox SET sent_at = @now, attempts = attempts + 1, sent_message_id = sqlc.narg('sent_message_id') WHERE id = @id;

-- name: RetryReply :exec
UPDATE capture.outbox SET attempts = @attempts, next_attempt_at = @next_attempt_at, last_error = @last_error WHERE id = @id;

-- name: MarkReplyFailed :exec
UPDATE capture.outbox SET failed_at = @now, last_error = @last_error WHERE id = @id;
