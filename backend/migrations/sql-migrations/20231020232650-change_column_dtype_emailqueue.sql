-- +migrate Up
-- +migrate StatementBegin
ALTER TABLE email_queue
ALTER COLUMN subject  TYPE varchar(1024);
ALTER TABLE email_queue
ALTER COLUMN sentto  TYPE varchar(1024);
ALTER TABLE email_queue
ALTER COLUMN emailtype  TYPE varchar(1024);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
ALTER TABLE email_queue
ALTER COLUMN subject  TYPE varchar(64);
ALTER TABLE email_queue
ALTER COLUMN sentto  TYPE varchar(64);
ALTER TABLE email_queue
ALTER COLUMN emailtype  TYPE varchar(64);
-- +migrate StatementEnd
