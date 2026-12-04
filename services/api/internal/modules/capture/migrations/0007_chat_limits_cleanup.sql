-- capture: chat rate limit, media, help and corrections outcomes; cleanup indexes
-- (MVP 2, M9.4b; SRS-CHT-006, 008, 010, 011, 014).
-- +goose Up
CREATE INDEX ix_telegram_updates_from_received ON capture.telegram_updates (from_id, received_at);
CREATE INDEX ix_telegram_updates_text_received ON capture.telegram_updates (received_at) WHERE text IS NOT NULL;
CREATE INDEX ix_chat_drafts_asked ON capture.chat_drafts (asked_at);
CREATE INDEX ix_chat_entries_recorded ON capture.chat_entries (recorded_at);
CREATE INDEX ix_outbox_created ON capture.outbox (created_at);

ALTER TABLE capture.telegram_updates
    DROP CONSTRAINT ck_telegram_updates_outcome,
    ADD CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN (
        'unlinked', 'private_only', 'ignored',
        'linked', 'link_invalid', 'link_conflict', 'link_limited', 'unlinked_by_user',
        'no_household', 'received',
        'recorded', 'draft', 'draft_fixed', 'discarded', 'expired', 'cancelled', 'refused',
        'not_understood', 'failed',
        'corrected', 'too_fast', 'rate_limited', 'media', 'help'));

-- +goose Down
UPDATE capture.telegram_updates SET outcome = 'ignored'
WHERE outcome IN ('corrected', 'too_fast', 'rate_limited', 'media', 'help');
ALTER TABLE capture.telegram_updates
    DROP CONSTRAINT ck_telegram_updates_outcome,
    ADD CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN (
        'unlinked', 'private_only', 'ignored',
        'linked', 'link_invalid', 'link_conflict', 'link_limited', 'unlinked_by_user',
        'no_household', 'received',
        'recorded', 'draft', 'draft_fixed', 'discarded', 'expired', 'cancelled', 'refused',
        'not_understood', 'failed'));
DROP INDEX capture.ix_outbox_created;
DROP INDEX capture.ix_chat_entries_recorded;
DROP INDEX capture.ix_chat_drafts_asked;
DROP INDEX capture.ix_telegram_updates_text_received;
DROP INDEX capture.ix_telegram_updates_from_received;
