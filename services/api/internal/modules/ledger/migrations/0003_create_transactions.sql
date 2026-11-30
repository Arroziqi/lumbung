-- ledger: transactions and items (database schema §5, SRS-TRX-001..013, BR-002).
-- +goose Up
CREATE TABLE ledger.transactions (
    id                UUID PRIMARY KEY,
    household_id      UUID         NOT NULL,                   -- ref: household.households
    category_id       UUID         NOT NULL,
    type              VARCHAR(10)  NOT NULL DEFAULT 'expense',
    source            VARCHAR(20)  NOT NULL DEFAULT 'web',
    description       VARCHAR(255),
    transaction_date  DATE         NOT NULL,
    notes             VARCHAR(2000),
    total_amount      BIGINT       NOT NULL,
    item_count        SMALLINT     NOT NULL,
    version           INTEGER      NOT NULL DEFAULT 1,
    created_by        UUID         NOT NULL,                   -- ref: identity.users
    updated_by        UUID         NOT NULL,                   -- ref: identity.users
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    deleted_at        TIMESTAMPTZ,
    deleted_by        UUID,                                    -- ref: identity.users
    CONSTRAINT fk_transactions_category FOREIGN KEY (category_id, household_id)
        REFERENCES ledger.categories (id, household_id),
    CONSTRAINT ck_transactions_type   CHECK (type IN ('expense')),        -- 'income' in MVP 3
    CONSTRAINT ck_transactions_source CHECK (source IN ('web')),          -- channels in MVP 2
    CONSTRAINT ck_transactions_total  CHECK (total_amount >= 0),
    CONSTRAINT ck_transactions_items  CHECK (item_count BETWEEN 1 AND 100),
    CONSTRAINT ck_transactions_date   CHECK (transaction_date >= DATE '2000-01-01'),
    CONSTRAINT uq_transactions_identity UNIQUE (id, household_id)
);
CREATE INDEX ix_transactions_household_date ON ledger.transactions
    (household_id, transaction_date DESC, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX ix_transactions_household_category_date ON ledger.transactions
    (household_id, category_id, transaction_date) WHERE deleted_at IS NULL;
CREATE INDEX ix_transactions_description_trgm ON ledger.transactions
    USING gin (lower(description) gin_trgm_ops) WHERE deleted_at IS NULL;

CREATE TABLE ledger.transaction_items (
    id              UUID PRIMARY KEY,
    transaction_id  UUID          NOT NULL,
    household_id    UUID          NOT NULL,
    position        SMALLINT      NOT NULL,
    name            VARCHAR(200)  NOT NULL,
    quantity        NUMERIC(18,3) NOT NULL,
    unit            VARCHAR(30)   NOT NULL DEFAULT 'pcs',
    price_basis     VARCHAR(5)    NOT NULL,
    unit_price      BIGINT        NOT NULL,
    subtotal        BIGINT        NOT NULL,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT fk_items_transaction FOREIGN KEY (transaction_id, household_id)
        REFERENCES ledger.transactions (id, household_id) ON DELETE CASCADE,
    CONSTRAINT uq_items_position UNIQUE (transaction_id, position),
    CONSTRAINT ck_items_quantity CHECK (quantity > 0 AND quantity <= 1000000),
    CONSTRAINT ck_items_basis    CHECK (price_basis IN ('unit', 'total')),
    CONSTRAINT ck_items_price    CHECK (unit_price BETWEEN 0 AND 1000000000),
    CONSTRAINT ck_items_subtotal CHECK (subtotal BETWEEN 0 AND 1000000000000000)
);
CREATE INDEX ix_items_transaction ON ledger.transaction_items (transaction_id);
CREATE INDEX ix_items_name_trgm ON ledger.transaction_items
    USING gin (lower(name) gin_trgm_ops);
CREATE INDEX ix_items_household_name ON ledger.transaction_items (household_id, lower(name));

-- +goose StatementBegin
CREATE FUNCTION ledger.check_transaction_totals() RETURNS trigger AS $$
DECLARE t_id UUID := COALESCE(NEW.transaction_id, OLD.transaction_id);
        s BIGINT; c INT; tot BIGINT; cnt INT;
BEGIN
  SELECT COALESCE(SUM(subtotal),0), COUNT(*) INTO s, c
    FROM ledger.transaction_items WHERE transaction_id = t_id;
  SELECT total_amount, item_count INTO tot, cnt FROM ledger.transactions WHERE id = t_id;
  IF tot IS NOT NULL AND (s <> tot OR c <> cnt) THEN
    RAISE EXCEPTION 'transaction % totals mismatch (items %, %; header %, %)', t_id, s, c, tot, cnt;
  END IF;
  RETURN NULL;
END $$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE CONSTRAINT TRIGGER trg_items_totals
  AFTER INSERT OR UPDATE OR DELETE ON ledger.transaction_items
  DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION ledger.check_transaction_totals();

-- +goose Down
DROP TRIGGER trg_items_totals ON ledger.transaction_items;
DROP FUNCTION ledger.check_transaction_totals();
DROP TABLE ledger.transaction_items;
DROP TABLE ledger.transactions;
