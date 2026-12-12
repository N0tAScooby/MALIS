-- +migrate Up
-- +migrate StatementBegin
create table if not exists handoutitem(
    handoutitemid integer primary key generated always as identity,
    itemid int not null,
    handoutid int not null,
    amount int not null CHECK(amount > 0),
    constraint fk_itemid foreign key(itemid) references item(itemid) on delete restrict,
    constraint fk_handoutid foreign key(handoutid) references handout(handoutid) on delete cascade
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS handoutitem;
-- +migrate StatementEnd
