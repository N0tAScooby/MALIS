-- +migrate Up
-- +migrate StatementBegin
create table if not exists handout(
    handoutid integer primary key generated always as identity,
    date date not null DEFAULT now(),
    profileidadmin int,
    profileidcustomer int,
    orderid int,
    expirationcleanup boolean not null,
    comment varchar,
    created_at TIMESTAMP WITH TIME ZONE NOT null DEFAULT now(),
    constraint fk_profileidcustomer foreign key(profileidcustomer) references profile(profileid) on delete
    set
        null,
        constraint fk_profileidadmin foreign key(profileidadmin) references profile(profileid) on delete
    set
        null,
        constraint fk_orderid foreign key(orderid) references purchase(orderid) on delete restrict
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS handout;
-- +migrate StatementEnd
