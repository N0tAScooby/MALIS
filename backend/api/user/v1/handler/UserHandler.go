package user_v1

import (
	"encoding/json"
	"net/http"

	globals "github.com/N0tAScooby/MALIS/globals"
	num "github.com/N0tAScooby/MALIS/utils/Num"

	service "github.com/N0tAScooby/MALIS/api/user/v1/service"
	"github.com/N0tAScooby/MALIS/docs"
	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	OIDC "github.com/N0tAScooby/MALIS/utils/OIDC"
	"github.com/go-chi/chi/v5"
)

var appConf = EnvManager.AppConfig()
var logger = Logger.NewLogger(appConf.Server.LogLevel)

// GetUser godoc
// @Summary Retrieves user based on given ID, if user is not admin they can only get their own info
// @Produce json
// @Tags users
// @Param id path integer true "User ID"
// @Success 200 {object} sqlcmodels.GetProfileByIDRow
// @Router /api/v1/user/{id} [get]
func GetUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	// fetch the url parameter `"userID"` from the request of a matching
	// routing pattern.
	id := chi.URLParam(r, "UserID")
	profileId_to_get, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("GetUser() requested with invalid UserID: %v\n", err)
		return
	}

	userID := OIDC.SubjectFromContext(r.Context())

	UserProfile, err := service.GetUser(db.DBQueries, profileId_to_get, userID)
	if err != nil {
		if err == service.ErrIllegalUserAccess {
			logger.Error().Msgf("%v", err)
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		logger.Error().Msgf("Failed to retrieve profile: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(UserProfile)
	if err != nil {
		logger.Error().Msgf("Error Marshalling Profile: %v", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))

}

// GetRoles godoc
// @Security AuthCookie with token
// @Summary Admin Accounts can retrieve all possible assignable roles
// @Tags User
// @Success 200  {object} []docs.Roles
// @Failure 401
// @Failure 500
// @Router /api/v1/users/roles/all/ [get]
func GetAllRoles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	roles := docs.Roles{
		Roles: globals.AllRoles,
	}

	json, err := json.Marshal(roles)
	if err != nil {
		logger.Error().Msgf("Error Marshalling roles: %v", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(json)
}

// GetAdminRoles godoc
// @Security AuthCookie with token
// @Summary Returns the admin roles
// @Tags User
// @Success 200 {object} []docs.Roles
// @Failure 401
// @Failure 500
// @Router /api/v1/users/roles/admin [get]
func GetAdminRoles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	roles := docs.Roles{
		Roles: globals.AdminRoles,
	}

	json, err := json.Marshal(roles)
	if err != nil {
		logger.Error().Msgf("Error Marshalling roles: %v", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(json)
}

// GetClothesRoles godoc
// @Security AuthCookie with token
// @Summary Returns the clothesMaster roles
// @Tags User
// @Success 200 {object} []docs.Roles
// @Failure 401
// @Failure 500
// @Router /api/v1/users/roles/clothes [get]
func GetClothesRoles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	roles := docs.Roles{
		Roles: globals.ClothesRoles,
	}

	json, err := json.Marshal(roles)
	if err != nil {
		logger.Error().Msgf("Error Marshalling roles: %v", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(json)
}

// UpdateProfileInfos godoc
// @Summary Let's User update general infos
// @Security AuthCookie with token
// @Produce json
// @Accepts json
// @Tags users
// @Param UpdateProfileInfos body service.UpdateProfileStruct true "Params for Info Change"
// @Success 200
// @Failure 400
// @Failure 403
// @Failure 500
// @Router /api/v1/user/updateinfo/ [put]
func UpdateUserInfos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params service.UpdateProfileStruct
	// unpack r.body into params
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to change user infos: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	userID := OIDC.SubjectFromContext(r.Context())

	err := service.UpdateProfileInfos(db.DBQueries, params, userID)
	if err != nil {
		if err == service.ErrIllegalUserAccess {
			logger.Warn().Msg(err.Error())
			w.WriteHeader(http.StatusForbidden)
			return
		}
		logger.Error().Msgf("updating user infos failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// DeleteOwnAccount godoc
// @Summary Lets the logged in user delete (anonymize) their own account
// @Description DSGVO Art. 17. Name/telephone become "Gelöschter Nutzer", the organisation and order history are kept, the OIDC login is unlinked and the session cookie is cleared. 409 "last_admin" if the user is the last unblocked admin.
// @Security AuthCookie with token
// @Tags users
// @Success 200
// @Failure 409
// @Failure 500
// @Router /api/v1/user/me [delete]
func DeleteOwnAccount(provider *OIDC.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		oidcSubject := OIDC.SubjectFromContext(r.Context())

		err := service.DeleteOwnAccount(db.SQLDB, db.DBQueries, oidcSubject)
		if err != nil {
			if err == service.ErrLastAdmin {
				w.WriteHeader(http.StatusConflict)
				w.Write([]byte("last_admin"))
				return
			}
			logger.Error().Msgf("deleting own account failed: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		logger.Info().Msgf("user %v deleted (anonymized) their account", oidcSubject)
		provider.Session.Clear(w)
		w.WriteHeader(http.StatusOK)
	}
}
