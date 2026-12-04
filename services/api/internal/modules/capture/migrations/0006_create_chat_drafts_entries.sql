-- capture: chat recording (MVP 2, M9.4a; SRS-CHT-003..005, SRS-DRF-006, BR-024, BR-025).
-- A chat draft is a message with blocking issues waiting for a fix: kept as its text,
-- reference date and the fixes applied so far, and parsed again on every fix. At most one
-- open draft per user; a new entry supersedes it. A chat entry is a transaction recorded
-- by chat (the target of `batal` without a reply). The outbox remembers which draft or
-- transaction a reply is about and the message ID Telegram gave it, so a reply to that
-- message targets it.
-- +goose Up
CREATE TABLE capture.chat_drafts (
    id                UUID        NOT NULL,
    user_id           UUID        NOT NULL,   -- identity user; no cross-schema FK (ADR-0005)
    household_id      UUID        NOT NULL,
    chat_id           BIGINT      NOT NULL,
    update_id         BIGINT      NOT NULL,
    text              TEXT        NOT NULL,
    ref_date          DATE        NOT NULL,   -- the day the message was sent (BR-018)
    fixes             JSONB       NOT NULL DEFAULT '[]',
    rev               INTEGER     NOT NULL DEFAULT 1,
    asked_at          TIMESTAMPTZ NOT NULL,
    expires_at        TIMESTAMPTZ NOT NULL,   -- asked_at + 24 h (SRS-DRF-006)
    closed_at         TIMESTAMPTZ,
    outcome           TEXT,
    transaction_id    UUID,                   -- ledger transaction when recorded
    CONSTRAINT pk_chat_drafts PRIMARY KEY (id),
    CONSTRAINT ck_chat_drafts_expiry CHECK (expires_at > asked_at),
    CONSTRAINT ck_chat_drafts_rev CHECK (rev >= 1),
    CONSTRAINT ck_chat_drafts_outcome CHECK (
        (closed_at IS NULL AND outcome IS NULL)
        OR (closed_at IS NOT NULL AND outcome IN ('recorded', 'discarded', 'superseded', 'expired'))),
    CONSTRAINT ck_chat_drafts_recorded CHECK ((outcome = 'recorded') = (transaction_id IS NOT NULL))
);
CREATE UNIQUE INDEX uq_chat_drafts_open ON capture.chat_drafts (user_id) WHERE closed_at IS NULL;

CREATE TABLE capture.chat_entries (
    transaction_id UUID        NOT NULL,   -- ledger transaction; no cross-schema FK (ADR-0005)
    household_id   UUID        NOT NULL,
    user_id        UUID        NOT NULL,
    chat_id        BIGINT      NOT NULL,
    update_id      BIGINT      NOT NULL,
    summary        TEXT        NOT NULL,   -- items and total, for the "Dibatalkan" reply
    recorded_at    TIMESTAMPTZ NOT NULL,
    cancelled_at   TIMESTAMPTZ,
    CONSTRAINT pk_chat_entries PRIMARY KEY (transaction_id)
);
CREATE INDEX ix_chat_entries_user_recent ON capture.chat_entries (user_id, recorded_at DESC, update_id DESC);

ALTER TABLE capture.outbox
    ADD COLUMN subject_id      UUID,       -- the draft or transaction the reply is about
    ADD COLUMN sent_message_id BIGINT;     -- message_id Telegram returned for sendMessage
CREATE INDEX ix_outbox_sent_message ON capture.outbox (chat_id, sent_message_id) WHERE sent_message_id IS NOT NULL;
CREATE INDEX ix_outbox_subject ON capture.outbox (subject_id) WHERE subject_id IS NOT NULL;

ALTER TABLE capture.telegram_updates
    DROP CONSTRAINT ck_telegram_updates_outcome,
    ADD CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN (
        'unlinked', 'private_only', 'ignored',
        'linked', 'link_invalid', 'link_conflict', 'link_limited', 'unlinked_by_user',
        'no_household', 'received',
        'recorded', 'draft', 'draft_fixed', 'discarded', 'expired', 'cancelled', 'refused',
        'not_understood', 'failed'));

-- +goose Down
UPDATE capture.telegram_updates SET outcome = 'received'
WHERE outcome IN ('recorded', 'draft', 'draft_fixed', 'discarded', 'expired', 'cancelled', 'refused', 'not_understood', 'failed');
ALTER TABLE capture.telegram_updates
    DROP CONSTRAINT ck_telegram_updates_outcome,
    ADD CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN (
        'unlinked', 'private_only', 'ignored',
        'linked', 'link_invalid', 'link_conflict', 'link_limited', 'unlinked_by_user',
        'no_household', 'received'));
DROP INDEX capture.ix_outbox_subject;
DROP INDEX capture.ix_outbox_sent_message;
ALTER TABLE capture.outbox DROP COLUMN sent_message_id, DROP COLUMN subject_id;
DROP TABLE capture.chat_entries;
DROP TABLE capture.chat_drafts;
