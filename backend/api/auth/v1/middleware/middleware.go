package auth_middleware_v1

import (
	"database/sql"
	"encoding/json"
	"net/http"

	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"

	authservice_v1 "github.com/N0tAScooby/MALIS/api/auth/v1/service"
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	OIDC "github.com/N0tAScooby/MALIS/utils/OIDC"
)

var appConf = EnvManager.AppConfig()
var logger = Logger.NewLogger(appConf.Server.LogLevel)

// ProfileCreated ensures the authenticated OIDC subject already has an
// application profile (an oidc_identity row) and is not blocked. Without a
// profile it short-circuits with a "no_profile" body so the frontend can prompt
// for profile creation; blocked users get 403 {"error":"user_blocked"}.
func ProfileCreated(next http.HandlerFunc) http.HandlerFunc {
	return profileCreated(false, next)
}

// ProfileCreatedAllowBlocked is ProfileCreated without the blocked check. Use it
// only for endpoints a blocked user must still reach (e.g. deleting their own
// account).
func ProfileCreatedAllowBlocked(next http.HandlerFunc) http.HandlerFunc {
	return profileCreated(true, next)
}

func profileCreated(allowBlocked bool, next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		oidcSubject := OIDC.SubjectFromContext(r.Context())

		profile, err := authservice_v1.GetProfile(db.DBQueries, oidcSubject)
		if err != nil {
			w.Header().Set("Content-Type", "text/plain")
			if err != sql.ErrNoRows {
				logger.Error().Msgf("profile check failed: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("Error in Profile Check"))
				return
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("no_profile"))
			return
		}

		if !allowBlocked && profile.Isblocked {
			writeBlocked(w)
			return
		}

		next(w, r)
	})
}

func writeBlocked(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	w.Write([]byte(`{"error":"user_blocked"}`))
}

type error struct {
	Error string `json:"error"`
}

// RoleChecker authorizes the request based on the authenticated user's
// profile.role (DB-driven, resolved via oidc_identity). Blocked-user gating and
// role membership are unchanged from the SuperTokens version; only the subject
// source switched from the SuperTokens session to the OIDC session cookie.
func RoleChecker(acceptedroles []string, allowblockeduser bool, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		oidcSubject := OIDC.SubjectFromContext(r.Context())

		profile, err := authservice_v1.GetProfile(db.DBQueries, oidcSubject)
		if err != nil {
			logger.Error().Msgf("Failed to get profile: %v\n", err)
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// if blocked users cant have access deny them access to the wrapped handler
		if !allowblockeduser && profile.Isblocked {
			writeBlocked(w)
			return
		}
		// only call next funtion if the role matches the accepted roles slice
		for _, i := range acceptedroles {
			if profile.Role == i {
				logger.Info().Msgf("Request from user: %v accepted", oidcSubject)
				// call wrapped function
				next(w, r)
				return
			}
		}
		// if the role is not in the acceptedroles slice we return without calling the next function
		w.Header().Set("Content-Type", "application/json")
		json, err := json.Marshal(error{
			Error: "You do not have the required rights to access this resource",
		})
		if err != nil {
			logger.Error().Msgf("Error Marshalling: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(json))
	}
}
