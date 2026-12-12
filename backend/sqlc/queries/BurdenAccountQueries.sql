-- name: GetBurdenAccounts :many
SELECT burden_account_id, kst, name, isdeleted, created_at FROM burden_account WHERE isdeleted=false ORDER BY kst, name;

-- name: GetBurdenAccountByID :one
SELECT burden_account_id, kst, name, isdeleted, created_at FROM burden_account WHERE burden_account_id=$1;

-- name: SoftDeleteBurdenAccount :exec
UPDATE burden_account SET isdeleted=true WHERE burden_account_id=$1;

-- name: CreateBurdenAccount :one
INSERT INTO burden_account(name, kst) VALUES ($1, $2) RETURNING burden_account_id;
