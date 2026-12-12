-- +migrate Up
-- +migrate StatementBegin
ALTER TABLE email_queue ADD COLUMN retry_count INT NOT NULL DEFAULT 0;
ALTER TABLE email_queue ADD COLUMN wont_send BOOL NOT NULL DEFAULT false;
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE email_queue DROP COLUMN retry_count;
ALTER TABLE email_queue DROP COLUMN wont_send;
-- +migrate StatementEnd
