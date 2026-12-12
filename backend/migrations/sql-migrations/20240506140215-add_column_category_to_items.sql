-- +migrate Up
-- +migrate StatementBegin
ALTER TABLE item
ADD COLUMN category INT NOT NULL DEFAULT 1;
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE item DROP COLUMN category;
-- +migrate StatementEnd