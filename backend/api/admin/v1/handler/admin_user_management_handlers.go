package admin_v1

import (
	"encoding/json"
	"fmt"
	"net/http"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	num "github.com/N0tAScooby/MALIS/utils/Num"
	OIDC "github.com/N0tAScooby/MALIS/utils/OIDC"
	"github.com/go-chi/chi/v5"

	service "github.com/N0tAScooby/MALIS/api/admin/v1/service"
	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"
)

var appConf = EnvManager.AppConfig()
var logger = Logger.NewLogger(appConf.Server.LogLevel)

// ChangeUserRole godoc
// @Security AuthCookie with token
// @Summary Let's Admin change user role
// @Description The change will only take effect after a new login, as the role is stored in the session
// @Accepts json
// @Tags Admin
// @Param ChangeRoleParams body sqlcmodels.UpdateUserRoleParams true "Params for Role Change"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/admin/user/role/ [put]
func AdminChangeUserRole(w http.ResponseWriter, r *http.Request) {
	var params sqlcmodels.UpdateUserRoleParams
	// unpack r.body into params
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to change user role: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := service.AdminChangeUserRole(db.DBQueries, params)
	if err != nil {
		if err == service.ErrRoleDoesNotExist {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		logger.Error().Msgf("%v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// role was changed
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
}

// SetUserBlockedStatus godoc
// @Security AuthCookie with token
// @Summary Let's Admin block or unblock user
// @Accepts json
// @Tags Admin
// @Param SetUserBlockedParams body sqlcmodels.SetUserBlockedStatusParams true "Params for User Block status"
// @Success 200
// @Failure 400
// @Failure 401
// @Failure 500
// @Router /api/v1/admin/user/block/ [put]
func SetUserBlockedStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params sqlcmodels.SetUserBlockedStatusParams
	// unpack r.body into params
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to unpack: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := service.SetUserBlockedStatus(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Failed to change role: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// DeleteUser godoc
// @Summary Let's Admin Delete (anonymize) a User
// @Description Anonymizes a user account (DSGVO): name/telephone become "Gelöschter Nutzer", the organisation and order history are kept, the OIDC login is unlinked.
// @Security AuthCookie with token
// @Tags Admin
// @Param id path int true "UserID"
// @Success 200
// @Failure 400
// @Failure 403
// @Failure 500
// @Router /api/v1/admin/user/{id} [delete]
func AdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	// fetch the url parameter `"userID"` from the request of a matching
	// routing pattern.
	id := chi.URLParam(r, "id")
	userID, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("Failed to delete user: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	oidcSubject := OIDC.SubjectFromContext(r.Context())

	err = service.AdminDeleteUser(db.SQLDB, db.DBQueries, userID, oidcSubject)
	if err != nil {
		if err == service.ErrSelfDelete {
			logger.Error().Msg(err.Error())
			w.WriteHeader(http.StatusForbidden)
			return
		}
		logger.Error().Msgf("Failed to delete user: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("User %v deleted", userID))) // #nosec G705 -- userID is a parsed number
}

// GetUsers godoc
// @Summary Get's all Users
// @Security AuthCookie with token
// @Produce json
// @Accepts json
// @Tags Admin
// @Success 200 {object} []sqlcmodels.GetUsersRow
// @Failure 400
// @Failure 500
// @Router /api/v1/admin/users/ [get]
func GetUsers(w http.ResponseWriter, r *http.Request) {

	users, err := service.GetUsers(db.DBQueries)
	if err != nil {
		logger.Error().Msgf("Failed to get users: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(users)
	if err != nil {
		logger.Error().Msgf("Error Marshalling Users: %v", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}
