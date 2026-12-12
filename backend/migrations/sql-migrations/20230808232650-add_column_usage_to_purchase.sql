-- +migrate Up
-- +migrate StatementBegin
ALTER TABLE purchase ADD COLUMN usage text;
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE purchase DROP COLUMN usage;
-- +migrate StatementEnd
