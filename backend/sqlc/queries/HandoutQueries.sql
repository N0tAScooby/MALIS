-- name: CreateHandout :one
INSERT INTO handout( profileidadmin, profileidcustomer, orderid,expirationcleanup, comment) VALUES ($1, $2, $3, $4, $5) RETURNING handoutid;

-- name: FillHandoutItems :exec
INSERT INTO handoutitem(itemid, handoutid, amount) VALUES ($1, $2, $3);

-- name: GetHandoutItemsIdByOrderIdAndItemId :many
SELECT  hi.handoutid  FROM handoutitem hi 
JOIN handout h ON hi.handoutid=h.handoutid
LEFT JOIN purchase p ON h.orderid=p.orderid
WHERE p.orderid=$1 AND hi.itemid=$2;

-- name: CheckHandedOutItemsPriceStatus :one
SELECT count(*) FROM handoutitem WHERE price IS NULL AND handoutid=$1;


-- name: GetCountOfItemsWithoutPriceForOrder :one
SELECT count(*) FROM purchaseditem pi
WHERE pi.price IS NULL AND pi.orderid=$1;

-- name: GetFirstHandouts :many
SELECT h.handoutid, a.firstname as admin_user_firstname,a.lastname as admin_user_lastname, u.firstname as customer_firstname, u.lastname as customer_lastname, u.organisation as customer_organisation , o.created_at as orderdate, o.comment as order_comment, h.expirationcleanup, h.comment as handout_comment, h.created_at as handoutdate  
FROM handout as h 
JOIN profile as a ON h.profileidadmin=a.profileid 
JOIN profile as u ON h.profileidcustomer=u.profileid
LEFT JOIN purchase as o ON h.orderid=o.orderid 
ORDER BY h.created_at DESC, h.handoutid DESC
FETCH FIRST 25 ROWS ONLY;

-- name: GetFirstUserHandouts :many
SELECT h.handoutid, a.firstname as admin_user_firstname,a.lastname as admin_user_lastname, u.firstname as customer_firstname, u.lastname as customer_lastname, u.organisation as customer_organisation , o.created_at as orderdate, o.comment as order_comment, h.expirationcleanup, h.comment as handout_comment, h.created_at as handoutdate  
 FROM handout as h 
JOIN profile as a ON h.profileidadmin=a.profileid 
JOIN profile as u ON h.profileidcustomer=u.profileid
LEFT JOIN purchase as o ON h.orderid=o.orderid 
WHERE (h.profileidcustomer=$1 OR h.profileidcustomer=$2)
ORDER BY h.created_at DESC, h.handoutid DESC
FETCH FIRST 25 ROWS ONLY;

-- name: GetFirstAdminHandouts :many
SELECT h.handoutid, a.firstname as admin_user_firstname,a.lastname as admin_user_lastname, u.firstname as customer_firstname, u.lastname as customer_lastname, u.organisation as customer_organisation , o.created_at as orderdate, o.comment as order_comment, h.expirationcleanup, h.comment as handout_comment,  h.created_at as handoutdate  
FROM handout as h 
JOIN profile as a ON h.profileidadmin=a.profileid 
JOIN profile as u ON h.profileidcustomer=u.profileid
LEFT JOIN purchase as o ON h.orderid=o.orderid 
WHERE h.profileidadmin=$1 
ORDER BY h.created_at DESC, h.handoutid DESC
FETCH FIRST 25 ROWS ONLY;

-- name: GetFirstExpirationCleanouts :many
SELECT h.handoutid, a.firstname as admin_user_firstname, a.lastname as admin_user_lastname, h.expirationcleanup, h.comment as handout_comment, h.created_at as handoutdate  
FROM handout as h
JOIN profile as a ON h.profileidadmin=a.profileid
WHERE h.expirationcleanup=true
ORDER BY h.created_at DESC, h.handoutid DESC
FETCH FIRST 25 ROWS ONLY;

-- name: GetHandoutsPaginated :many
SELECT h.handoutid, a.firstname as admin_user_firstname,a.lastname as admin_user_lastname, u.firstname as customer_firstname, u.lastname as customer_lastname, u.organisation as customer_organisation , o.created_at as orderdate, o.comment as order_comment, h.expirationcleanup, h.comment as handout_comment,  h.created_at as handoutdate  
FROM handout as h 
JOIN profile as a ON h.profileidadmin=a.profileid 
JOIN profile as u ON h.profileidcustomer=u.profileid
LEFT JOIN purchase as o ON h.orderid=o.orderid 
WHERE h.created_at < $1 AND h.handoutid < $2
ORDER BY h.created_at DESC, h.handoutid DESC
FETCH FIRST 25 ROWS ONLY;

-- name: GetUserHandoutsPaginated :many
SELECT h.handoutid, a.firstname as admin_user_firstname,a.lastname as admin_user_lastname, u.firstname as customer_firstname, u.lastname as customer_lastname, u.organisation as customer_organisation , o.created_at as orderdate, o.comment as order_comment, h.expirationcleanup, h.comment as handout_comment,  h.created_at as handoutdate  
 FROM handout as h 
JOIN profile as a ON h.profileidadmin=a.profileid 
JOIN profile as u ON h.profileidcustomer=u.profileid
LEFT JOIN purchase as o ON h.orderid=o.orderid 
WHERE (h.profileidcustomer=$1 OR h.profileidcustomer=$2) AND h.created_at < $3 AND h.handoutid < $4
ORDER BY h.created_at DESC, h.handoutid DESC
FETCH FIRST 25 ROWS ONLY;

-- name: GetAdminHandoutsPaginated :many
SELECT h.handoutid, a.firstname as admin_user_firstname,a.lastname as admin_user_lastname, u.firstname as customer_firstname, u.lastname as customer_lastname, u.organisation as customer_organisation , o.created_at as orderdate, o.comment as order_comment, h.expirationcleanup, h.comment as handout_comment,  h.created_at as handoutdate  
FROM handout as h 
JOIN profile as a ON h.profileidadmin=a.profileid 
JOIN profile as u ON h.profileidcustomer=u.profileid
LEFT JOIN purchase as o ON h.orderid=o.orderid 
WHERE h.profileidadmin=$1 AND h.created_at < $2 AND h.handoutid < $3
ORDER BY h.created_at DESC, h.handoutid DESC
FETCH FIRST 25 ROWS ONLY;

-- name: GetExpirationCleanoutsPaginated :many
SELECT h.handoutid, a.firstname as admin_user_firstname, a.lastname as admin_user_lastname, h.expirationcleanup, h.comment as handout_comment,  h.created_at as handoutdate  
FROM handout as h 
JOIN profile as a ON h.profileidadmin=a.profileid 
WHERE h.expirationcleanup=true AND h.created_at < $1 AND h.handoutid < $2
ORDER BY h.created_at DESC, h.handoutid DESC
FETCH FIRST 25 ROWS ONLY;

-- name: GetHandout :one
SELECT h.handoutid, a.firstname as admin_user_firstname,a.lastname as admin_user_lastname, u.firstname as customer_firstname, u.lastname as customer_lastname, u.organisation as customer_organisation , o.created_at as orderdate, o.comment as order_comment, h.expirationcleanup, h.comment as handout_comment, h.created_at as handoutdate  
FROM handout as h 
JOIN profile as a ON h.profileidadmin=a.profileid 
JOIN profile as u ON h.profileidcustomer=u.profileid
LEFT JOIN purchase as o ON h.orderid=o.orderid
WHERE h.handoutid=$1;

-- name: GetHandedoutItems :many
SELECT item.itemid,  item.manufacturer_id, item.deliverer, item.name, item.unitsize, hi.amount FROM handoutitem as hi JOIN item ON hi.itemid=item.itemid WHERE hi.handoutid=$1;

-- name: GetHandedoutItemsByOrderId :many
SELECT item.itemid,  item.manufacturer_id, item.deliverer, item.name, item.unitsize, hi.amount
FROM handoutitem as hi 
JOIN handout h ON hi.handoutid=h.handoutid
JOIN item ON hi.itemid=item.itemid 
WHERE h.orderid=$1;


-- name: GetHandoutOrderIDAndExpirationFlag :one
SELECT orderid, expirationcleanup FROM handout WHERE handoutid=$1;

-- name: DeleteHandout :exec
-- will automatically delete corresponding items through cascade
DELETE FROM handout WHERE handoutid=$1;

-- name: HandoutSummaryForOrder :many
SELECT item.itemid as itemid, h.handoutid as handoutid,item.name as item, item.unitsize as unitsize , hi.amount as handedoutamount, pi.price as priceperunit, pi.amount as orderedamount, h.created_at as handoutdate 
FROM purchase as p
JOIN purchaseditem as pi ON p.orderid=pi.orderid
JOIN handout as h ON p.orderid=h.orderid
JOIN handoutitem as hi ON h.handoutid=hi.handoutid AND hi.itemid=pi.itemid
JOIN item ON hi.itemid=item.itemid
WHERE p.orderid=$1;

-- Data Needed for producing the bill
-- name: GetBillingSlipData :one
SELECT h.handoutid, h.created_at AS handoutdate, u.firstname, u.lastname, u.organisation, p.created_at AS purchasedate FROM handout as h 
JOIN profile AS u ON u.profileid=h.profileidcustomer 
LEFT JOIN purchase AS p ON p.orderid=h.orderid
WHERE p.orderid=$1;

-- name: GetBillingSlipItems :many
SELECT i.name, i.manufacturer_id, i.deliverer, i.unitsize, SUM(hi.amount) as amount, pi.price as price_per_unit 
FROM purchaseditem pi
JOIN item i ON pi.itemid=i.itemid
JOIN purchase p ON p.orderid=pi.orderid
JOIN handout h ON h.orderid=pi.orderid
JOIN handoutitem AS hi ON hi.handoutid=h.handoutid AND hi.itemid=pi.itemid
WHERE pi.orderid=$1
GROUP BY i.name,i.manufacturer_id, i.deliverer, i.unitsize, pi.price;

-- name: GetHandoutsByOrder :many
SELECT h.handoutid, a.firstname as admin_user_firstname,a.lastname as admin_user_lastname, u.firstname as customer_firstname, u.lastname as customer_lastname, u.organisation as customer_organisation , o.created_at as orderdate, o.comment as order_comment, h.expirationcleanup, h.comment as handout_comment,  h.created_at as handoutdate  
FROM handout as h 
JOIN profile as a ON h.profileidadmin=a.profileid 
JOIN profile as u ON h.profileidcustomer=u.profileid
LEFT JOIN purchase as o ON h.orderid=o.orderid
WHERE h.orderid=$1
ORDER BY h.created_at DESC;

-- name: GetHandoutCustomerID :one
SELECT profileidcustomer FROM handout WHERE handoutid=$1;
