package authservice_v1

import (
	"context"

	"gopkg.in/guregu/null.v4"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
)

// GetIdentity resolves the oidc_identity row for the given OIDC subject.
func GetIdentity(DBQueries *sqlcmodels.Queries, oidcSubject string) (sqlcmodels.OidcIdentity, error) {
	return DBQueries.GetOIDCIdentityBySubject(context.Background(), oidcSubject)
}

// GetProfile resolves the application profile for the given OIDC subject via
// oidc_identity. It replaces the old SuperTokens GetProfileBySupertokensID path.
func GetProfile(DBQueries *sqlcmodels.Queries, oidcSubject string) (sqlcmodels.GetProfileByIDRow, error) {
	identity, err := DBQueries.GetOIDCIdentityBySubject(context.Background(), oidcSubject)
	if err != nil {
		return sqlcmodels.GetProfileByIDRow{}, err
	}
	return DBQueries.GetProfileByID(context.Background(), identity.Profileid)
}

// GetProfileWithLink returns the profile plus the linked (old) profile id, used
// by the "my purchases/handouts" queries to UNION a new OIDC user's history with
// the old SuperTokens user they were linked to.
func GetProfileWithLink(DBQueries *sqlcmodels.Queries, oidcSubject string) (sqlcmodels.GetProfileByIDRow, null.Int, error) {
	identity, err := DBQueries.GetOIDCIdentityBySubject(context.Background(), oidcSubject)
	if err != nil {
		return sqlcmodels.GetProfileByIDRow{}, null.Int{}, err
	}
	profile, err := DBQueries.GetProfileByID(context.Background(), identity.Profileid)
	if err != nil {
		return sqlcmodels.GetProfileByIDRow{}, null.Int{}, err
	}
	return profile, identity.LinkedProfileid, nil
}

// GetProfileID resolves the profile id for the given OIDC subject.
func GetProfileID(DBQueries *sqlcmodels.Queries, oidcSubject string) (int32, error) {
	identity, err := DBQueries.GetOIDCIdentityBySubject(context.Background(), oidcSubject)
	if err != nil {
		return 0, err
	}
	return identity.Profileid, nil
}

// CreateProfile creates a fresh profile (no SuperTokens id) plus the matching
// oidc_identity row for a new OIDC user. The role is decided by the caller
// (allowlist → admin, otherwise user). email comes from the userinfo response.
func CreateProfile(DBQueries *sqlcmodels.Queries, oidcSubject, email string, params sqlcmodels.CreateProfileForOIDCParams) error {
	profileid, err := DBQueries.CreateProfileForOIDC(context.Background(), params)
	if err != nil {
		return err
	}
	return DBQueries.CreateOIDCIdentity(context.Background(), sqlcmodels.CreateOIDCIdentityParams{
		OidcSubject: oidcSubject,
		Profileid:   profileid,
		Email:       null.NewString(email, email != ""),
	})
}

// SyncOIDCEmail updates the email stored on oidc_identity from the latest
// userinfo response, so admin-mail cron and profile lookups stay current.
func SyncOIDCEmail(DBQueries *sqlcmodels.Queries, oidcSubject, email string) error {
	return DBQueries.UpdateOIDCEmail(context.Background(), sqlcmodels.UpdateOIDCEmailParams{
		Email:       null.NewString(email, email != ""),
		OidcSubject: oidcSubject,
	})
}

// LinkUser links a new OIDC user (by subject) to an old SuperTokens profile so
// the user's old history becomes visible via the linked_profileid UNION queries.
func LinkUser(DBQueries *sqlcmodels.Queries, oidcSubject string, oldProfileID int32) error {
	return DBQueries.SetLinkedProfileID(context.Background(), sqlcmodels.SetLinkedProfileIDParams{
		LinkedProfileid: null.IntFrom(int64(oldProfileID)),
		OidcSubject:     oidcSubject,
	})
}

// UnlinkUser removes the linked old profile from an OIDC user (reversible merge).
func UnlinkUser(DBQueries *sqlcmodels.Queries, oidcSubject string) error {
	return DBQueries.UnlinkProfile(context.Background(), oidcSubject)
}

// GetUnlinkedNewUsers lists new OIDC users that have not yet been linked to an
// old profile (admin User Linking page).
func GetUnlinkedNewUsers(DBQueries *sqlcmodels.Queries) ([]sqlcmodels.GetUnlinkedNewUsersRow, error) {
	return DBQueries.GetUnlinkedNewUsers(context.Background())
}

// GetOldUsersForMerge lists old SuperTokens users not yet linked to a new OIDC
// identity (admin User Linking page).
func GetOldUsersForMerge(DBQueries *sqlcmodels.Queries) ([]sqlcmodels.GetOldUsersForMergeRow, error) {
	return DBQueries.GetOldUsersForMerge(context.Background())
}