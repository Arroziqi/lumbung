-- capture: Telegram update log (SRS-CHT-009, 010; BR-024) and the chat reply outbox
-- (ADR-0025 rule 5), M9.2. One bot per deployment, so update_id is the key.
-- +goose Up
CREATE TABLE capture.telegram_updates (
    update_id   BIGINT      NOT NULL,
    chat_id     BIGINT      NOT NULL,
    message_id  BIGINT,
    from_id     BIGINT,
    received_at TIMESTAMPTZ NOT NULL,
    text        TEXT,                    -- linked users only, removed after 30 days (SRS-CHT-010)
    outcome     TEXT        NOT NULL,
    CONSTRAINT pk_telegram_updates PRIMARY KEY (update_id),
    CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN ('unlinked', 'private_only', 'ignored'))
);

CREATE TABLE capture.outbox (
    id              UUID        NOT NULL,
    update_id       BIGINT,
    method          TEXT        NOT NULL,
    chat_id         BIGINT      NOT NULL,
    payload         JSONB       NOT NULL,   -- the Reply (text, buttons, message or callback id)
    created_at      TIMESTAMPTZ NOT NULL,
    attempts        INTEGER     NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL,
    sent_at         TIMESTAMPTZ,
    failed_at       TIMESTAMPTZ,
    last_error      TEXT,
    CONSTRAINT pk_outbox PRIMARY KEY (id),
    CONSTRAINT ck_outbox_method CHECK (method IN ('sendMessage', 'editMessageText', 'answerCallbackQuery')),
    CONSTRAINT ck_outbox_attempts CHECK (attempts >= 0),
    CONSTRAINT ck_outbox_done CHECK (sent_at IS NULL OR failed_at IS NULL)
);
CREATE INDEX ix_outbox_due ON capture.outbox (next_attempt_at) WHERE sent_at IS NULL AND failed_at IS NULL;

-- +goose Down
DROP TABLE capture.outbox;
DROP TABLE capture.telegram_updates;
