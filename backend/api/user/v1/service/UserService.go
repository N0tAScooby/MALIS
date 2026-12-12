package userservice_v1

import (
	"context"
	"errors"

	authservice_v1 "github.com/N0tAScooby/MALIS/api/auth/v1/service"
	globals_roles "github.com/N0tAScooby/MALIS/globals"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
)

var ErrIllegalUserAccess = errors.New("user tried accessing other user")

/*
Returns only the user of the logged in account unless the account is an admin
*/
func GetUser(DBQueries *sqlcmodels.Queries, profileId int32, accessingUserOidcSubject string) (sqlcmodels.GetProfileByIDRow, error) {
	empty := sqlcmodels.GetProfileByIDRow{}

	profile, err := authservice_v1.GetProfile(DBQueries, accessingUserOidcSubject)
	if err != nil {
		return empty, err
	}

	if profile.Role == globals_roles.ADMIN {
		profile, err := DBQueries.GetProfileByID(context.Background(), profileId)
		if err != nil {
			return empty, err
		}
		return profile, nil
	}

	if profileId != profile.Profileid {
		return empty, ErrIllegalUserAccess
	}

	return DBQueries.GetProfileByID(context.Background(), profileId)
}

type UpdateProfileStruct struct {
	Email string `json:"email"`
	sqlcmodels.UpdateProfileInfosParams
}

// UpdateProfileInfos updates the mutable profile fields. The email is owned by
// the OIDC provider, so the Email field in UpdateProfileStruct is accepted for
// backward compatibility with the frontend payload but intentionally ignored —
// the app no longer updates email (or password); the IdP does.
func UpdateProfileInfos(DBQueries *sqlcmodels.Queries, params UpdateProfileStruct, oidcSubject string) error {

	profileID, err := authservice_v1.GetProfileID(DBQueries, oidcSubject)
	if err != nil {
		return err
	}

	if profileID != params.Profileid {
		return ErrIllegalUserAccess
	}

	// telephone is optional: store an empty one as NULL
	if params.Telephone.String == "" {
		params.Telephone.Valid = false
	}

	return DBQueries.UpdateProfileInfos(context.Background(), sqlcmodels.UpdateProfileInfosParams{
		Firstname:    params.Firstname,
		Lastname:     params.Lastname,
		Telephone:    params.Telephone,
		Organisation: params.Organisation,
		Profileid:    profileID,
	})
}