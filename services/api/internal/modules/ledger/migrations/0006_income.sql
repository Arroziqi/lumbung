-- ledger: income (MVP 3, M12.1; SRS-INC-001..004). Categories get a kind; income
-- transactions have no items; every household gets the default income categories.
-- +goose Up
ALTER TABLE ledger.categories
    ADD COLUMN kind VARCHAR(10) NOT NULL DEFAULT 'expense',
    ADD CONSTRAINT ck_categories_kind CHECK (kind IN ('expense', 'income'));
DROP INDEX ledger.uq_categories_active_name;
CREATE UNIQUE INDEX uq_categories_active_name ON ledger.categories (household_id, kind, lower(name))
    WHERE archived_at IS NULL;

ALTER TABLE ledger.transactions
    DROP CONSTRAINT ck_transactions_type,
    ADD CONSTRAINT ck_transactions_type CHECK (type IN ('expense', 'income')),
    DROP CONSTRAINT ck_transactions_items,
    ADD CONSTRAINT ck_transactions_items CHECK (
        (type = 'expense' AND item_count BETWEEN 1 AND 100) OR (type = 'income' AND item_count = 0));
CREATE INDEX ix_transactions_household_type_date ON ledger.transactions (household_id, type, transaction_date)
    WHERE deleted_at IS NULL;

-- SRS-INC-002: Gaji, Usaha, Lainnya for every existing household (new ones are seeded by
-- ledger.SeedDefaultCategories).
INSERT INTO ledger.categories (id, household_id, name, icon, color, sort_order, is_default, kind)
SELECT gen_random_uuid(), h.household_id, d.name, d.icon, d.color, d.sort_order, true, 'income'
FROM (SELECT DISTINCT household_id FROM ledger.categories) h
CROSS JOIN (VALUES ('Gaji', 'briefcase', '#16A34A', 1), ('Usaha', 'store', '#2563EB', 2), ('Lainnya', 'circle-ellipsis', '#6B7280', 3))
    AS d(name, icon, color, sort_order);

-- +goose Down
DELETE FROM ledger.transactions WHERE type = 'income';
DELETE FROM ledger.categories WHERE kind = 'income';
DROP INDEX ledger.ix_transactions_household_type_date;
ALTER TABLE ledger.transactions
    DROP CONSTRAINT ck_transactions_items,
    ADD CONSTRAINT ck_transactions_items CHECK (item_count BETWEEN 1 AND 100),
    DROP CONSTRAINT ck_transactions_type,
    ADD CONSTRAINT ck_transactions_type CHECK (type IN ('expense'));
DROP INDEX ledger.uq_categories_active_name;
CREATE UNIQUE INDEX uq_categories_active_name ON ledger.categories (household_id, lower(name))
    WHERE archived_at IS NULL;
ALTER TABLE ledger.categories DROP CONSTRAINT ck_categories_kind, DROP COLUMN kind;
