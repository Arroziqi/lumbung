-- capture: photos by chat (MVP 3, M17.2; SRS-PHO-006, BR-039, ADR-0035).
-- A chat draft read from a photo keeps the text BR-039 composed for the parser (never the
-- OCR text, SRS-PHO-002) and the description that replaces the drafts' one (the payee of
-- a payment proof, or the caption of a receipt). Two outcomes for photos that could not
-- be read: the OCR service is off or failing, or nothing could be read.
-- +goose Up
ALTER TABLE capture.chat_drafts ADD COLUMN description TEXT;

ALTER TABLE capture.telegram_updates
    DROP CONSTRAINT ck_telegram_updates_outcome,
    ADD CONSTRAINT ck_telegram_updates_outcome CHECK (outcome IN (
        'unlinked', 'private_only', 'ignored',
        'linked', 'link_invalid', 'link_conflict', 'link_limited', 'unlinked_by_user',
        'no_household', 'received',
        'recorded', 'draft', 'draft_fixed', 'discarded', 'expired', 'cancelled', 'refused',
        'not_understood', 'failed',
        'corrected', 'too_fast', 'rate_limited', 'media', 'help',
        'answered', 'recap_on', 'recap_off',
        'photo_unread', 'photo_unavailable'));

-- +goose Down
UPDATE capture.telegram_updates SET outcome = 'media' WHERE outcome IN ('photo_unread', 'photo_unavailable');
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
ALTER TABLE capture.chat_drafts DROP COLUMN description;
