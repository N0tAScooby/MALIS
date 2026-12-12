-- +migrate Up
-- +migrate StatementBegin
create table if not exists purchase(
    orderid integer primary key generated always as identity,
    date date not null DEFAULT now(),
    comment text,
    usage text,
    profileid int,
    isclosed boolean not null DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE NOT null DEFAULT now(),
    burden_account_id INT DEFAULT NULL,
    category INT not null DEFAULT 1,
    constraint fk_userid foreign key(profileid) references profile(profileid) on delete SET NULL,
    CONSTRAINT fk_burden_account_id FOREIGN KEY (burden_account_id) REFERENCES burden_account (burden_account_id) ON DELETE RESTRICT
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS purchase;
-- +migrate StatementEnd
