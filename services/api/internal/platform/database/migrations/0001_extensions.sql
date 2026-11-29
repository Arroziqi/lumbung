-- Platform bootstrap (database schema doc §2). Runs before all modules.
-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- +goose Down
-- Extensions are shared; never dropped automatically.
SELECT 1;
