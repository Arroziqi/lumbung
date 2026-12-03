-- ledger: transactions may come from the Telegram bot (MVP 2, SRS-TRX-015, ADR-0025).
-- Web text entry and import keep `web`; only the channel is recorded.
-- +goose Up
ALTER TABLE ledger.transactions
    DROP CONSTRAINT ck_transactions_source,
    ADD CONSTRAINT ck_transactions_source CHECK (source IN ('web', 'telegram'));

-- +goose Down
UPDATE ledger.transactions SET source = 'web' WHERE source = 'telegram';
ALTER TABLE ledger.transactions
    DROP CONSTRAINT ck_transactions_source,
    ADD CONSTRAINT ck_transactions_source CHECK (source IN ('web'));
