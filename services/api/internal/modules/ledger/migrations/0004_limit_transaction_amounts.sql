-- ledger: amount limits so every stored amount fits a JavaScript number exactly
-- (OQ-14 resolved (a), SRS-TRX-004, database schema 1.8.0):
--   item subtotal ≤ 1 000 000 000, transaction total ≤ 100 000 000 000 (100 items).
-- The stored unit price of a total-basis item is derived, round_half_up(t ÷ q) (BR-002);
-- with t ≤ 10^9 and q ≥ 0.001 it reaches 10^12, which the old check rejected (a 500).
-- +goose Up
ALTER TABLE ledger.transaction_items
    DROP CONSTRAINT ck_items_price,
    ADD CONSTRAINT ck_items_price CHECK (unit_price BETWEEN 0 AND 1000000000000),
    DROP CONSTRAINT ck_items_subtotal,
    ADD CONSTRAINT ck_items_subtotal CHECK (subtotal BETWEEN 0 AND 1000000000);
ALTER TABLE ledger.transactions
    DROP CONSTRAINT ck_transactions_total,
    ADD CONSTRAINT ck_transactions_total CHECK (total_amount BETWEEN 0 AND 100000000000);

-- +goose Down
ALTER TABLE ledger.transactions
    DROP CONSTRAINT ck_transactions_total,
    ADD CONSTRAINT ck_transactions_total CHECK (total_amount >= 0);
ALTER TABLE ledger.transaction_items
    DROP CONSTRAINT ck_items_subtotal,
    ADD CONSTRAINT ck_items_subtotal CHECK (subtotal BETWEEN 0 AND 1000000000000000),
    DROP CONSTRAINT ck_items_price,
    ADD CONSTRAINT ck_items_price CHECK (unit_price BETWEEN 0 AND 1000000000);
