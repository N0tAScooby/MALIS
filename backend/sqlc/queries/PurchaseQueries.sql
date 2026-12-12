-- name: CreateOrder :one 
INSERT INTO purchase(comment, usage, profileid, burden_account_id, category) VALUES ($1, $2, $3, $4, $5) RETURNING orderid;

-- name: FillPurchasedItems :exec
INSERT INTO purchaseditem(itemid, orderid, amount) VALUES ($1, $2, $3);

-- name: GetCustomerByOrderID :one
SELECT ord.profileid FROM purchase AS ord
JOIN profile AS au ON ord.profileid=au.profileid WHERE ord.orderid=$1;

-- name: GetOrderById :one
SELECT ord.burden_account_id, ord.orderid, ord.created_at as date,ord.usage, ord.comment,ord.category,  ord.isclosed, au.profileid, au.firstname, au.lastname ,au.organisation FROM purchase AS ord
JOIN profile AS au ON ord.profileid=au.profileid 
WHERE ord.orderid=$1;

-- name: GetOrders :many
SELECT ord.burden_account_id, ord.orderid, ord.created_at as date,ord.usage, ord.comment, ord.category, ord.isclosed, au.profileid, au.firstname, au.lastname ,au.organisation FROM purchase AS ord
JOIN profile AS au ON ord.profileid=au.profileid ORDER BY ord.created_at DESC;

-- name: GetOpenOrders :many
SELECT ord.burden_account_id, ord.orderid, ord.created_at as date,ord.usage, ord.comment, ord.category, ord.isclosed, au.profileid, au.firstname, au.lastname ,au.organisation 
FROM purchase AS ord
JOIN profile AS au ON ord.profileid=au.profileid
WHERE ord.isclosed=false
ORDER BY ord.created_at DESC;

-- name: GetAllUserOrders :many
SELECT ord.burden_account_id, ord.orderid, ord.created_at as date, ord.comment, ord.usage,ord.category, ord.isclosed, au.profileid, au.firstname, au.lastname ,au.organisation FROM purchase AS ord
JOIN profile AS au ON ord.profileid=au.profileid WHERE (ord.profileid=$1 OR ord.profileid=$2) ORDER BY ord.created_at DESC;

-- name: GetUserOrdersByClosed :many
SELECT ord.burden_account_id, ord.orderid, ord.created_at as date, ord.comment, ord.usage,ord.category, ord.isclosed,au.profileid, au.firstname, au.lastname ,au.organisation FROM purchase AS ord
JOIN profile AS au ON ord.profileid=au.profileid WHERE (ord.profileid=$1 OR ord.profileid=$2) AND ord.isclosed=$3 ORDER BY ord.created_at DESC;

-- name: GetProfileIdForOrder :one
SELECT profileid FROM purchase WHERE orderid=$1;

-- name: GetPurchasedItem :one
SELECT  item.itemid,  item.manufacturer_id, item.deliverer, item.name,item.unitsize, pi.price, pi.amount, item.price as last_price, item.price_updated_at
FROM purchaseditem pi
JOIN item ON pi.itemid=item.itemid
WHERE pi.orderid=$1 AND pi.itemid=$2;

-- name: GetPurchasedItems :many
SELECT  item.itemid, item.manufacturer_id, item.deliverer, item.name,item.unitsize, pi.price, pi.amount, item.amount as amountInStorage, item.price as last_price, item.price_updated_at
FROM purchaseditem pi
JOIN item ON pi.itemid=item.itemid
WHERE pi.orderid=$1
ORDER BY item.name;

-- name: HardDeletePurchase :exec
-- will automatically delete corresponding items through cascade
DELETE FROM purchase WHERE orderid=$1;

-- name: MarkOrderClosed :exec
UPDATE purchase SET isclosed=true WHERE orderid=$1;

-- name: MarkOrderOpen :exec
UPDATE purchase SET isclosed=false WHERE orderid=$1;

-- name: GetOrderUsage :one
SELECT usage FROM purchase WHERE orderid=$1;

-- name: UpdateOrderUsage :exec
Update purchase SET usage=$1 WHERE orderid=$2;

-- name: GetOrderClosedStatus :one
SELECT isclosed FROM purchase WHERE orderid=$1;

-- name: GetOrderIdByHandoutId :one
SELECT p.orderid FROM purchase p 
JOIN handout h ON h.orderid=p.orderid
WHERE h.handoutid=$1;

-- name: AddPurchasedItemToOrder :exec
INSERT INTO purchaseditem(itemid, orderid, amount) VALUES ($1, $2, $3);

-- name: GetItemPriceForOrder :one
SELECT pi.price FROM purchaseditem pi
WHERE pi.itemid=$1 AND pi.orderid=$2
FETCH FIRST 1 ROWS ONLY;

-- name: UpdateHandoutItemPrice :exec
UPDATE purchaseditem pi SET price=$1 WHERE pi.orderid=$2 AND pi.itemid=$3;

-- name: UpdateHandoutItemAmount :exec
UPDATE purchaseditem pi SET amount=$1 WHERE pi.orderid=$2 AND pi.itemid=$3;

-- name: GetUnfulfilledItemsCountForOrder :one
SELECT count(*) FROM 
(SELECT count(p) c
FROM purchase as p
JOIN purchaseditem as pi ON p.orderid=pi.orderid
LEFT JOIN handout as h ON p.orderid=h.orderid
LEFT JOIN handoutitem as hi ON h.handoutid=hi.handoutid AND hi.itemid=pi.itemid
WHERE p.orderid=$1
GROUP BY pi.itemid, pi.amount
HAVING (pi.amount > SUM(hi.amount) OR SUM(hi.amount) is null)) src;

-- name: UpdatePurchasedItemAmount :exec
Update purchaseditem SET amount=$1 WHERE orderid=$2 AND itemid=$3;

-- name: DeletePurchasedItem :exec
DELETE FROM purchaseditem WHERE orderid=$1 AND itemid=$2;