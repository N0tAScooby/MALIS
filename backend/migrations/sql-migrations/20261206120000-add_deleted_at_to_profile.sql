-- +migrate Up
-- DSGVO: deleted users are anonymized instead of removed, and stamped here.
-- +migrate StatementBegin
ALTER TABLE profile ADD COLUMN IF NOT EXISTS deleted_at timestamptz NULL;
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE profile DROP COLUMN IF EXISTS deleted_at;
-- +migrate StatementEnd
