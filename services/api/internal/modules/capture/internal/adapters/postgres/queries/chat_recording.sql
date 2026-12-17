-- Chat recording (M9.4a): drafts, entries and reply targets.

-- name: SubjectOfMessage :one
-- The draft or transaction a bot message in this chat is about (BR-025 target).
SELECT subject_id::uuid FROM capture.outbox
WHERE chat_id = @chat_id AND sent_message_id = @message_id AND subject_id IS NOT NULL
ORDER BY created_at DESC
LIMIT 1;

-- name: MessageOfSubject :one
-- The latest message sent about a draft (the question to edit once it is recorded).
SELECT sent_message_id::bigint FROM capture.outbox
WHERE subject_id = @subject_id AND chat_id = @chat_id AND method = 'sendMessage' AND sent_message_id IS NOT NULL
ORDER BY created_at DESC
LIMIT 1;

-- name: InsertChatDraft :exec
INSERT INTO capture.chat_drafts (id, user_id, household_id, chat_id, update_id, text, description, ref_date, fixes, rev, asked_at, expires_at)
VALUES (@id, @user_id, @household_id, @chat_id, @update_id, @text, sqlc.narg('description'), @ref_date, @fixes, 1, @asked_at, @expires_at);

-- name: OpenChatDraft :one
-- The user's open draft, locked (one per user, uq_chat_drafts_open).
SELECT * FROM capture.chat_drafts WHERE user_id = @user_id AND closed_at IS NULL FOR UPDATE;

-- name: ChatDraftForUpdate :one
SELECT * FROM capture.chat_drafts WHERE id = @id FOR UPDATE;

-- name: UpdateChatDraftFixes :exec
UPDATE capture.chat_drafts SET fixes = @fixes, rev = rev + 1 WHERE id = @id AND closed_at IS NULL;

-- name: CloseChatDraft :exec
UPDATE capture.chat_drafts SET closed_at = @now, outcome = @outcome, transaction_id = sqlc.narg('transaction_id')
WHERE id = @id AND closed_at IS NULL;

-- name: InsertChatEntry :exec
INSERT INTO capture.chat_entries (transaction_id, household_id, user_id, chat_id, update_id, summary, recorded_at)
VALUES (@transaction_id, @household_id, @user_id, @chat_id, @update_id, @summary, @recorded_at);

-- name: ChatEntryForUpdate :one
SELECT * FROM capture.chat_entries WHERE transaction_id = @transaction_id FOR UPDATE;

-- name: LastChatEntry :one
-- The user's most recent chat entry in the household, cancelled or not (BR-025 target
-- without a reply; a cancelled one answers "sudah dibatalkan").
SELECT * FROM capture.chat_entries
WHERE user_id = @user_id AND household_id = @household_id
ORDER BY recorded_at DESC, update_id DESC
LIMIT 1
FOR UPDATE;

-- name: CancelChatEntry :exec
UPDATE capture.chat_entries SET cancelled_at = @now WHERE transaction_id = @transaction_id AND cancelled_at IS NULL;

-- name: RetargetReplies :exec
-- A draft recorded: replies to its question now target the transaction (BR-025).
UPDATE capture.outbox SET subject_id = @transaction_id WHERE subject_id = @draft_id;

-- name: UpdateChatEntrySummary :exec
UPDATE capture.chat_entries SET summary = @summary WHERE transaction_id = @transaction_id;

-- name: RecentUpdatesFrom :one
-- Updates of a Telegram user since a time, and how many were answered "terlalu cepat"
-- (SRS-CHT-011).
SELECT count(*)::int AS total, (count(*) FILTER (WHERE outcome = 'too_fast'))::int AS warned
FROM capture.telegram_updates
WHERE from_id = @from_id AND received_at > @since;
