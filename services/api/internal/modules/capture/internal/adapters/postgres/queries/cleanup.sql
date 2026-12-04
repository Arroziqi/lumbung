-- Cleanup job (M9.4b; SRS-CHT-010, SRS-IMP-011, database schema §6a).

-- name: ClearUpdateTexts :execrows
UPDATE capture.telegram_updates SET text = NULL WHERE text IS NOT NULL AND received_at < @before;

-- name: DeleteOldOutbox :execrows
DELETE FROM capture.outbox WHERE created_at < @before AND (sent_at IS NOT NULL OR failed_at IS NOT NULL);

-- name: DeleteOldChatDrafts :execrows
DELETE FROM capture.chat_drafts WHERE asked_at < @before;

-- name: DeleteOldChatEntries :execrows
DELETE FROM capture.chat_entries WHERE recorded_at < @before;

-- name: DeleteOldLinkCodes :execrows
DELETE FROM capture.link_codes WHERE created_at < @before;
