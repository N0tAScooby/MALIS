-- +migrate Up
-- +migrate StatementBegin
create table if not exists purchase(
    orderid integer primary key generated always as identity,
    date date not null DEFAULT now(),
    comment text,
    profileid int,
    isclosed boolean not null DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE NOT null DEFAULT now(),
    constraint fk_userid foreign key(profileid) references profile(profileid) on delete SET NULL
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS purchase;
-- +migrate StatementEnd
