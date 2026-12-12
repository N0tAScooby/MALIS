package adminservice_v1

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	authservice_v1 "github.com/N0tAScooby/MALIS/api/auth/v1/service"
	userservice_v1 "github.com/N0tAScooby/MALIS/api/user/v1/service"
	globals_roles "github.com/N0tAScooby/MALIS/globals"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	"slices"
)

var ErrSelfDelete = errors.New("user tried deleting himself")
var ErrRoleDoesNotExist = errors.New("tried assigning invalid role to user")

func AdminChangeUserRole(DBQueries *sqlcmodels.Queries, params sqlcmodels.UpdateUserRoleParams) error {

	if !slices.Contains(globals_roles.AllRoles, params.Role) {
		return ErrRoleDoesNotExist
	}

	return DBQueries.UpdateUserRole(context.Background(), params)
}

func SetUserBlockedStatus(DBQueries *sqlcmodels.Queries, params sqlcmodels.SetUserBlockedStatusParams) error {
	return DBQueries.SetUserBlockedStatus(context.Background(), params)
}

// AdminDeleteUser anonymizes another user (see userservice_v1.AnonymizeUser).
// The IdP account is not touched.
func AdminDeleteUser(S *sql.DB, DBQueries *sqlcmodels.Queries, profileId int32, oidcSubject string) error {
	pId, err := authservice_v1.GetProfileID(DBQueries, oidcSubject)
	if err != nil {
		return err
	}

	// deny admin deleting own account
	if pId == profileId {
		return ErrSelfDelete
	}

	return userservice_v1.AnonymizeUser(S, DBQueries, profileId)
}

func GetUsers(DBQueries *sqlcmodels.Queries) ([]sqlcmodels.GetUsersRow, error) {
	users, err := DBQueries.GetUsers(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get users Error: %v", err)
	}

	return users, nil
}
