-- +migrate Up
-- +migrate StatementBegin
ALTER TABLE purchase
ADD COLUMN burden_account_id INT DEFAULT NULL,
ADD CONSTRAINT fk_burden_account_id
    FOREIGN KEY (burden_account_id)
    REFERENCES burden_account (burden_account_id)
    ON DELETE RESTRICT;
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE purchase DROP COLUMN burden_account_id;
-- +migrate StatementEnd