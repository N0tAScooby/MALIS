-- +migrate Up
-- For the DSGVO inactivity cleanup. Existing rows get the migration time, so
-- nobody is anonymized right after the update.
-- +migrate StatementBegin
ALTER TABLE profile ADD COLUMN IF NOT EXISTS last_login_at timestamptz NOT NULL DEFAULT now();
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE profile DROP COLUMN IF EXISTS last_login_at;
-- +migrate StatementEnd
