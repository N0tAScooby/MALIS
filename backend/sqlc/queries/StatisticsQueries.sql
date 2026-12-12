-- name: GetTopItems :many
SELECT i.name, i.manufacturer_id, i.deliverer, i.unitsize, Sum(hi.amount)  FROM item AS i 
JOIN handoutitem AS hi ON hi.itemid=i.itemid
WHERE isdeleted=false AND isavailablefororder=true
GROUP BY i.name, i.unitsize
FETCH FIRST 15 ROWS ONLY;

-- name: GetTotalEarnings :one
SELECT Sum(price) FROM handoutitem;
