package userservice_v1

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/N0tAScooby/MALIS/utils/I18n"
	"strings"

	authservice_v1 "github.com/N0tAScooby/MALIS/api/auth/v1/service"
	globals_roles "github.com/N0tAScooby/MALIS/globals"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	num "github.com/N0tAScooby/MALIS/utils/Num"
	"slices"
)

// ErrLastAdmin is returned when the only remaining (unblocked) user admin tries
// to delete their own account, which would leave nobody able to manage users.
var ErrLastAdmin = errors.New("the last admin cannot delete their own account")

// AnonymizeUser implements account deletion (DSGVO Art. 17) in one transaction.
// The profile row and organisation stay so order history survives; personal
// data, login links and mails to the user are wiped.
func AnonymizeUser(S *sql.DB, Q *sqlcmodels.Queries, profileID int32) error {
	tx, err := S.Begin()
	if err != nil {
		return fmt.Errorf("begin anonymize tx: %w", err)
	}
	defer tx.Rollback()

	if err := anonymizeInTx(Q.WithTx(tx), profileID); err != nil {
		return err
	}
	return tx.Commit()
}

func anonymizeInTx(qtx *sqlcmodels.Queries, profileID int32) error {
	ctx := context.Background()

	identities, err := qtx.GetOIDCIdentitiesForProfile(ctx, profileID)
	if err != nil {
		return fmt.Errorf("load oidc identities: %w", err)
	}

	profiles := []int32{profileID}
	emails := []string{}
	for _, id := range identities {
		if id.Email.Valid {
			emails = append(emails, id.Email.String)
		}
		if id.LinkedProfileid.Valid {
			linked := num.FromColumn(id.LinkedProfileid.Int64)
			if !slices.Contains(profiles, linked) {
				profiles = append(profiles, linked)
			}
		}
	}

	for _, pid := range profiles {
		stEmails, err := qtx.GetSupertokensEmailForProfile(ctx, pid)
		if err != nil {
			return fmt.Errorf("load legacy emails of profile %d: %w", pid, err)
		}
		for _, e := range stEmails {
			if e.Valid {
				emails = append(emails, e.String)
			}
		}
		if err := qtx.AnonymizeSupertokensUserForProfile(ctx, pid); err != nil {
			return fmt.Errorf("anonymize legacy user of profile %d: %w", pid, err)
		}
		if err := qtx.AnonymizeProfile(ctx, sqlcmodels.AnonymizeProfileParams{
			Firstname: I18n.T("data.anonymizedFirstName"),
			Lastname:  I18n.T("data.anonymizedLastName"),
			Profileid: pid,
		}); err != nil {
			return fmt.Errorf("anonymize profile %d: %w", pid, err)
		}
	}

	if err := qtx.DeleteOIDCIdentitiesForProfile(ctx, profileID); err != nil {
		return fmt.Errorf("unlink oidc identities: %w", err)
	}

	seen := map[string]bool{}
	for _, e := range emails {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" || seen[e] || strings.HasSuffix(e, "@invalid") {
			continue
		}
		seen[e] = true
		if err := qtx.AnonymizeMailsTo(ctx, e); err != nil {
			return fmt.Errorf("anonymize mails: %w", err)
		}
	}
	return nil
}

// DeleteOwnAccount anonymizes the profile of the given OIDC subject. The last
// unblocked admin/hausel may not delete themselves.
func DeleteOwnAccount(S *sql.DB, Q *sqlcmodels.Queries, oidcSubject string) error {
	profile, err := authservice_v1.GetProfile(Q, oidcSubject)
	if err != nil {
		return err
	}

	tx, err := S.Begin()
	if err != nil {
		return fmt.Errorf("begin delete-own-account tx: %w", err)
	}
	defer tx.Rollback()
	qtx := Q.WithTx(tx)

	if slices.Contains(globals_roles.AdminRoles, profile.Role) && !profile.Isblocked {
		admins, err := qtx.CountActiveUserAdmins(context.Background())
		if err != nil {
			return fmt.Errorf("count admins: %w", err)
		}
		if admins <= 1 {
			return ErrLastAdmin
		}
	}

	if err := anonymizeInTx(qtx, profile.Profileid); err != nil {
		return err
	}
	return tx.Commit()
}
