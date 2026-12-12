-- +migrate Up
-- +migrate StatementBegin
create table if not exists purchaseditem(
    ordereditemid integer primary key generated always as identity,
    itemid int not null,
    orderid int not null,
    amount int not null CHECK(amount > 0),
    price real CHECK(price >= 0.0),
    constraint fk_itemid foreign key(itemid) references item(itemid) on delete restrict,
    constraint fk_orderid foreign key(orderid) references purchase(orderid) on delete cascade
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS purchaseditem;
-- +migrate StatementEnd
