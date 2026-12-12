-- name: GetItemByID :one
SELECT name, manufacturer_id, deliverer, amount,unitsize, wantedamount, isavailablefororder, category, price, price_updated_at FROM item WHERE itemid=$1;

-- name: CreateItem :one
INSERT INTO item(name, manufacturer_id, deliverer, unitsize, amount, wantedamount, keywords, isavailablefororder, category) VALUES ($1, $2, $3, $4, $5, $6,$7, $8, $9) RETURNING itemid;

-- name: GetItemByName :one
SELECT name, manufacturer_id, deliverer, amount,unitsize, wantedamount, keywords, isavailablefororder, category, price, price_updated_at FROM item WHERE name=$1;

-- name: GetItemByManufacturerID :one
SELECT name, manufacturer_id, deliverer, amount,unitsize, wantedamount, keywords, isavailablefororder, category, price, price_updated_at FROM item WHERE manufacturer_id=$1;

-- name: GetItems :many
SELECT itemid, manufacturer_id, deliverer, name,unitsize, amount, wantedamount, keywords, isavailablefororder, category, price, price_updated_at FROM item WHERE isdeleted=false ORDER BY name, unitsize;

-- name: GetItemsWithCategory :many
SELECT itemid, manufacturer_id, deliverer, name,unitsize, amount, wantedamount, keywords, isavailablefororder, price, price_updated_at FROM item WHERE isdeleted=false AND category=$1 ORDER BY name, unitsize;

-- name: SetItemPrice :exec
-- The single place item.price_updated_at advances. Called when an admin
-- confirms a price for an item in an order flow, so the next order inherits
-- the last known price + the date it was last checked with the seller.
UPDATE item SET price=$1, price_updated_at=now() WHERE itemid=$2;


-- name: UpdateItem :exec
UPDATE item SET amount=$1, wantedamount=$2, isavailablefororder=$3, manufacturer_id=$4, deliverer=$5, name=$6, unitsize=$7, keywords=$8 WHERE itemid=$9;

-- name: UpdateAvailableStatus :exec
UPDATE item SET isavailablefororder=$1 WHERE itemid=$2;

-- name: GetItemAvailable :one
SELECT isavailablefororder FROM item where itemid=$1;

-- name: GetItemInfoForPurchaseCreation :one
SELECT isavailablefororder as available, name, unitsize FROM item WHERE itemid=$1; 

-- name: UpdateAmount :exec
UPDATE item SET amount=$1 WHERE itemid=$2;

-- name: DecreaseItemAmount :exec
UPDATE item SET amount=amount - $1 WHERE itemid=$2;

-- name: IncreaseItemAmount :exec
UPDATE item SET amount=amount + $1 WHERE itemid=$2;

-- name: UpdateWantedAmount :exec
UPDATE item SET wantedamount=$1 WHERE itemid=$2;

-- name: DeleteItemById :exec
DELETE FROM item WHERE itemid=$1;

-- name: SoftDeleteItem :exec
UPDATE item SET isdeleted=true, isavailablefororder=false WHERE itemid=$1;

-- name: UndoSoftDeleteItem :exec
UPDATE item SET isdeleted=false, isavailablefororder=$1 WHERE itemid=$2;

-- name: GetDeletedItems :many
SELECT itemid, name,unitsize, amount, wantedamount, keywords, category FROM item WHERE isdeleted=true ORDER BY name, unitsize;
