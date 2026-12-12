-- +migrate Up
-- +migrate StatementBegin
ALTER TABLE item ADD COLUMN IF NOT EXISTS price real CHECK(price IS NULL OR price >= 0.0);
ALTER TABLE item ADD COLUMN IF NOT EXISTS price_updated_at timestamptz;
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE item DROP COLUMN IF EXISTS price_updated_at;
ALTER TABLE item DROP COLUMN IF EXISTS price;
-- +migrate StatementEnd