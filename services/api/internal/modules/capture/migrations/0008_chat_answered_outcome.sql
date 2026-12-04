-- capture: chat questions outcome (MVP 2, M10.1; BR-026).
-- +goose Up
ALTER TABLE capture.telegram_updates
    DROP CONSTRAINT ck_telegram_updates_outcome,
    ADD CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN (
        'unlinked', 'private_only', 'ignored',
        'linked', 'link_invalid', 'link_conflict', 'link_limited', 'unlinked_by_user',
        'no_household', 'received',
        'recorded', 'draft', 'draft_fixed', 'discarded', 'expired', 'cancelled', 'refused',
        'not_understood', 'failed',
        'corrected', 'too_fast', 'rate_limited', 'media', 'help',
        'answered'));

-- +goose Down
UPDATE capture.telegram_updates SET outcome = 'not_understood' WHERE outcome = 'answered';
ALTER TABLE capture.telegram_updates
    DROP CONSTRAINT ck_telegram_updates_outcome,
    ADD CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN (
        'unlinked', 'private_only', 'ignored',
        'linked', 'link_invalid', 'link_conflict', 'link_limited', 'unlinked_by_user',
        'no_household', 'received',
        'recorded', 'draft', 'draft_fixed', 'discarded', 'expired', 'cancelled', 'refused',
        'not_understood', 'failed',
        'corrected', 'too_fast', 'rate_limited', 'media', 'help'));
