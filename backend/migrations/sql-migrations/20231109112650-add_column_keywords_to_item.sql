-- +migrate Up
-- +migrate StatementBegin
ALTER TABLE item ADD COLUMN keywords text NOT NULL DEFAULT '';
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE item DROP COLUMN keywords;
-- +migrate StatementEnd
