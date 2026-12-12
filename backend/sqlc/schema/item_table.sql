-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE IF NOT EXISTS item(
    itemid integer primary key generated always as identity,
    manufacturer_id VARCHAR(64)  not null CHECK(length(manufacturer_id) > 0),
    deliverer VARCHAR(512) not null CHECK(length(manufacturer_id) > 0),
    name VARCHAR(100) not null CHECK(length(name) > 0),
    unitsize VARCHAR(64) NOT NULL,
    amount INT not null CHECK(amount >= 0),
    wantedamount INT not null CHECK(wantedamount >= 0),
    isavailablefororder BOOLEAN not null,
    keywords TEXT not null DEFAULT '',
    isdeleted BOOLEAN not null DEFAULT false,
    category INT not null DEFAULT 1,
    price real CHECK(price IS NULL OR price >= 0.0),
    price_updated_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT null DEFAULT now()
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS item;
-- +migrate StatementEnd
