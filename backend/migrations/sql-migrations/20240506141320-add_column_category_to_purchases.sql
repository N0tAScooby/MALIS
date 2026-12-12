-- +migrate Up
-- +migrate StatementBegin
ALTER TABLE purchase
ADD COLUMN category INT NOT NULL DEFAULT 1;
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE purchase DROP COLUMN category;
-- +migrate StatementEnd