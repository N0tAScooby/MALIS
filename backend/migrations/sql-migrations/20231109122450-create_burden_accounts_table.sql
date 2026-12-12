-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE IF NOT EXISTS burden_account(
    burden_account_id integer primary key generated always as identity,
    kst integer not null,
    name VARCHAR(512) not null CHECK(length(name) > 0),
    isdeleted BOOLEAN not null DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE NOT null DEFAULT now()
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS burden_account;
-- +migrate StatementEnd
