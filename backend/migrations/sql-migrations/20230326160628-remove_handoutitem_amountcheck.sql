-- +migrate Up
-- +migrate StatementBegin
ALTER TABLE handoutitem DROP CONSTRAINT handoutitem_amount_check;
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE handoutitem ADD CONSTRAINT handoutitem_amount_check CHECK(amount > 0);
-- +migrate StatementEnd
