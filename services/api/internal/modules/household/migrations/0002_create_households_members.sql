-- household: households and members (database schema §4, SRS-HH-001..005, BR-013).
-- +goose Up
CREATE TABLE household.households (
    id          UUID PRIMARY KEY,
    name        VARCHAR(150) NOT NULL,
    timezone    VARCHAR(64)  NOT NULL DEFAULT 'Asia/Jakarta',  -- IANA, validated in app
    currency    CHAR(3)      NOT NULL DEFAULT 'IDR',
    created_by  UUID         NOT NULL,                         -- ref: identity.users
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT ck_households_name CHECK (char_length(name) BETWEEN 2 AND 150),
    CONSTRAINT ck_households_currency CHECK (currency = 'IDR')
);

CREATE TABLE household.members (
    id            UUID PRIMARY KEY,
    household_id  UUID        NOT NULL,
    user_id       UUID        NOT NULL,                        -- ref: identity.users
    role          VARCHAR(10) NOT NULL,
    joined_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    removed_at    TIMESTAMPTZ,
    removed_by    UUID,                                        -- ref: identity.users
    CONSTRAINT fk_members_household FOREIGN KEY (household_id) REFERENCES household.households(id),
    CONSTRAINT ck_members_role CHECK (role IN ('owner', 'member'))
);
CREATE UNIQUE INDEX uq_members_active ON household.members (household_id, user_id)
    WHERE removed_at IS NULL;
CREATE INDEX ix_members_user ON household.members (user_id) WHERE removed_at IS NULL;

-- +goose Down
DROP TABLE household.members;
DROP TABLE household.households;
