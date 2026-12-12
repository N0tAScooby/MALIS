package auth_v1

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"

	globals "github.com/N0tAScooby/MALIS/globals"
	"gopkg.in/guregu/null.v4"

	service "github.com/N0tAScooby/MALIS/api/auth/v1/service"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	db_connection "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	OIDC "github.com/N0tAScooby/MALIS/utils/OIDC"
)

var appConf = EnvManager.AppConfig()
var logger = Logger.NewLogger(appConf.Server.LogLevel)

// createProfileRequest is the body for POST /profile. The OIDC subject and role
// are never taken from the body — the subject comes from the session cookie and
// the role is derived from the admin allowlist (or defaults to user).
type createProfileRequest struct {
	Organisation string      `json:"organisation"`
	Firstname    string      `json:"firstname"`
	Lastname     string      `json:"lastname"`
	Telephone    null.String `json:"telephone"`
}

// roleFromAllowlist makes users listed in OIDC_ADMIN_IDENTIFIERS admins on first
// login. Afterwards only profile.role counts.
func roleFromAllowlist(oidcSubject, email, preferredUsername string) string {
	for _, id := range appConf.OIDC.AdminIdentifiersList() {
		if id == oidcSubject || id == email || id == preferredUsername {
			return globals.ADMIN
		}
	}
	return globals.USER
}

// CreateProfile godoc
// @Summary      Lets a User create their Profile and connects it to their OIDC identity
// @Tags         auth
// @Accept       json
// @Param        profile  body  createProfileRequest true  "Profile Params"
// @Success      200
// @Failure      400
// @Failure 	 401
// @Failure      500
// @Router /api/v1/profile [post]
func CreateProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	var req createProfileRequest
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	oidcSubject := OIDC.SubjectFromContext(r.Context())
	email := OIDC.EmailFromContext(r.Context())
	preferredUsername := OIDC.PreferredUsernameFromContext(r.Context())

	// telephone is optional: store an empty/unset one as NULL
	telephone := req.Telephone
	if !telephone.Valid || len(telephone.String) == 0 {
		telephone.Valid = false
		telephone.String = ""
	}

	params := sqlcmodels.CreateProfileForOIDCParams{
		Organisation: req.Organisation,
		Firstname:    req.Firstname,
		Lastname:     req.Lastname,
		Telephone:    telephone,
		Role:         roleFromAllowlist(oidcSubject, email, preferredUsername),
	}

	err := service.CreateProfile(db_connection.DBQueries, oidcSubject, email, params)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		logger.Error().Msgf("Error creating profile: %v", err)
		return
	}

	logger.Info().Msg("Succesfully created new profile for user")
	w.WriteHeader(http.StatusOK)
}

// profileResponse is the JSON shape returned by GET /profile. It is the profile
// row plus the OIDC email (taken from the session, since the profile table holds
// no email — the IdP owns it). The frontend User type matches this shape.
type profileResponse struct {
	Profileid    int32       `json:"profileid"`
	Organisation string      `json:"organisation"`
	Firstname    string      `json:"firstname"`
	Lastname     string      `json:"lastname"`
	Role         string      `json:"role"`
	Telephone    null.String `json:"telephone"`
	Isblocked    bool        `json:"isblocked"`
	Email        string      `json:"email"`
}

// noProfileResponse is returned by GET /profile when the user is authenticated
// at the IdP but has no app profile yet (first login). It carries the OIDC
// name/email claims so the frontend can prefill the register form.
type noProfileResponse struct {
	NoProfile  bool   `json:"no_profile"`
	GivenName  string `json:"given_name"`
	FamilyName string `json:"family_name"`
	Email      string `json:"email"`
}

// GetProfile godoc
// @Summary      Returns the authenticated user's profile
// @Tags         auth
// @Accept       json
// @Success 	 200 {object} profileResponse
// @Failure      400
// @Failure      500
// @Router /api/v1/profile [get]
func GetProfile(w http.ResponseWriter, r *http.Request) {
	oidcSubject := OIDC.SubjectFromContext(r.Context())
	email := OIDC.EmailFromContext(r.Context())

	profile, err := service.GetProfile(db_connection.DBQueries, oidcSubject)
	if err != nil {
		if err == sql.ErrNoRows {
			// Authenticated at the IdP but no app profile yet — return the OIDC
			// claims so the frontend can prefill the register form.
			resp := noProfileResponse{
				NoProfile:  true,
				GivenName:  OIDC.GivenNameFromContext(r.Context()),
				FamilyName: OIDC.FamilyNameFromContext(r.Context()),
				Email:      email,
			}
			body, marshalErr := json.Marshal(resp)
			if marshalErr != nil {
				logger.Error().Msgf("Failed to marshal no_profile: %v", marshalErr)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write(body)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		logger.Error().Msgf("Error getting profile: %v", err)
		return
	}

	resp := profileResponse{
		Profileid:    profile.Profileid,
		Organisation: profile.Organisation,
		Firstname:    profile.Firstname,
		Lastname:     profile.Lastname,
		Role:         profile.Role,
		Telephone:    profile.Telephone,
		Isblocked:    profile.Isblocked,
		Email:        email,
	}

	// marshal to json and send
	json, err := json.Marshal(resp)
	if err != nil {
		logger.Error().Msgf("Failed to marhsal profile %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(json)
	w.WriteHeader(http.StatusOK)

}

// OIDCCallbackHandler creates the session, syncs the email of known users and
// redirects to the frontend.
func OIDCCallbackHandler(provider *OIDC.Provider) http.HandlerFunc {
	cb := func(w http.ResponseWriter, r *http.Request, subject, email, preferredUsername, givenName, familyName string) {
		_, err := db_connection.DBQueries.GetOIDCIdentityBySubject(context.Background(), subject)
		if err == nil {
			// existing user: keep the email in sync with the IdP userinfo and stamp
			// the login (drives the inactivity anonymization cron)
			if syncErr := service.SyncOIDCEmail(db_connection.DBQueries, subject, email); syncErr != nil {
				logger.Warn().Msgf("Failed to sync oidc email: %v", syncErr)
			}
			if touchErr := db_connection.DBQueries.TouchLastLogin(context.Background(), subject); touchErr != nil {
				logger.Warn().Msgf("Failed to update last login: %v", touchErr)
			}
		} else if err != sql.ErrNoRows {
			logger.Error().Msgf("Error looking up oidc identity: %v", err)
		}

		provider.Session.Mint(w, subject, email, preferredUsername, givenName, familyName)
		http.Redirect(w, r, appConf.OIDC.FrontendURL+"/home", http.StatusSeeOther)
	}
	return provider.CallbackHandler(cb)
}

// LinkUser godoc
// @Summary      Links a new OIDC user to an old profile so the old history becomes visible
// @Tags         admin
// @Accept       json
// @Param        body  body  linkUserRequest true  "Link Params"
// @Success      200
// @Failure      400
// @Failure      500
// @Router /api/v1/admin/link-user [post]
type linkUserRequest struct {
	OidcSubject  string `json:"oidc_subject"`
	OldProfileID int32  `json:"old_profile_id"`
}

func LinkUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var req linkUserRequest
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := service.LinkUser(db_connection.DBQueries, req.OidcSubject, req.OldProfileID); err != nil {
		logger.Error().Msgf("Failed to link user: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// UnlinkUser godoc
// @Summary      Removes the linked old profile from an OIDC user (reversible merge)
// @Tags         admin
// @Accept       json
// @Param        body  body  unlinkUserRequest true  "Unlink Params"
// @Success      200
// @Failure      400
// @Failure      500
// @Router /api/v1/admin/unlink-user [post]
type unlinkUserRequest struct {
	OidcSubject string `json:"oidc_subject"`
}

func UnlinkUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var req unlinkUserRequest
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := service.UnlinkUser(db_connection.DBQueries, req.OidcSubject); err != nil {
		logger.Error().Msgf("Failed to unlink user: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// GetUsersForMerge godoc
// @Summary      Returns new OIDC users and old SuperTokens users for the admin User Linking page
// @Tags         admin
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Failure      500
// @Router /api/v1/admin/users-for-merge [get]
func GetUsersForMerge(w http.ResponseWriter, r *http.Request) {
	newUsers, err := service.GetUnlinkedNewUsers(db_connection.DBQueries)
	if err != nil {
		logger.Error().Msgf("Failed to get unlinked new users: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	oldUsers, err := service.GetOldUsersForMerge(db_connection.DBQueries)
	if err != nil {
		logger.Error().Msgf("Failed to get old users for merge: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	payload := struct {
		NewUsers []sqlcmodels.GetUnlinkedNewUsersRow `json:"new_users"`
		OldUsers []sqlcmodels.GetOldUsersForMergeRow `json:"old_users"`
	}{
		NewUsers: newUsers,
		OldUsers: oldUsers,
	}

	json, err := json.Marshal(payload)
	if err != nil {
		logger.Error().Msgf("Error marshalling users for merge: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(json)
}