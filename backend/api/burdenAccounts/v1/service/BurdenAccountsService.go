package burdenAccount_v1

import (
	"context"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
)

func CreateBurdenAccount(Q *sqlcmodels.Queries, params sqlcmodels.CreateBurdenAccountParams) (int32, error) {
	return Q.CreateBurdenAccount(context.Background(), params)
}

func GetBurdenAccounts(Q *sqlcmodels.Queries) ([]sqlcmodels.BurdenAccount, error) {
	return Q.GetBurdenAccounts(context.Background())
}

func DeleteBurdenAccount(Q *sqlcmodels.Queries, burdenaccountID int32) error {
	return Q.SoftDeleteBurdenAccount(context.Background(), burdenaccountID)
}
