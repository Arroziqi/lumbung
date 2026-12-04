-- capture: weekly recap per linked member (MVP 2, M10.2a; SRS-RCP-001..004, D2-11).
-- recap_enabled is the member's switch (default on); last_recap_week is the Monday of the
-- week in which the member's last recap was sent, claimed with a conditional update so a
-- recap is never sent twice, also with several API instances (SRS-RCP-003).
-- +goose Up
ALTER TABLE capture.channel_links
    ADD COLUMN recap_enabled   BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN last_recap_week DATE;

ALTER TABLE capture.telegram_updates
    DROP CONSTRAINT ck_telegram_updates_outcome,
    ADD CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN (
        'unlinked', 'private_only', 'ignored',
        'linked', 'link_invalid', 'link_conflict', 'link_limited', 'unlinked_by_user',
        'no_household', 'received',
        'recorded', 'draft', 'draft_fixed', 'discarded', 'expired', 'cancelled', 'refused',
        'not_understood', 'failed',
        'corrected', 'too_fast', 'rate_limited', 'media', 'help',
        'answered', 'recap_on', 'recap_off'));

-- +goose Down
UPDATE capture.telegram_updates SET outcome = 'help' WHERE outcome IN ('recap_on', 'recap_off');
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
ALTER TABLE capture.channel_links DROP COLUMN last_recap_week, DROP COLUMN recap_enabled;
