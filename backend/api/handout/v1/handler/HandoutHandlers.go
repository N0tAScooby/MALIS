package handout_v1

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	num "github.com/N0tAScooby/MALIS/utils/Num"
	OIDC "github.com/N0tAScooby/MALIS/utils/OIDC"

	authservice_v1 "github.com/N0tAScooby/MALIS/api/auth/v1/service"
	service "github.com/N0tAScooby/MALIS/api/handout/v1/service"
	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	"github.com/go-chi/chi/v5"
	"gopkg.in/guregu/null.v4"
)

var appConf = EnvManager.AppConfig()
var logger = Logger.NewLogger(appConf.Server.LogLevel)

// CreateHandout godoc
// @Summary Creates a new Handout. Has a Bug: When a ordered item is not handedout it may still set the order as completed.
// @Security AuthCookie with token
// @Accepts json
// @Tags Handouts-Admin
// @Param CreateHandout body service.HandoutStruct true "Params for Handout Creation"
// @Success 200 {integer} handoutid
// @Failure 500
// @Router /api/v1/handouts/ [post]
func CreateHandout(w http.ResponseWriter, r *http.Request) {
	var params service.HandoutStruct
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to create handout: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	userID := OIDC.SubjectFromContext(r.Context())

	adminProfile, err := authservice_v1.GetProfile(db.DBQueries, userID)
	if err != nil {
		logger.Error().Msgf("Failed to get profile: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	handoutid, shortages, err := service.CreateHandout(db.SQLDB, db.DBQueries, params, int64(adminProfile.Profileid))
	if err != nil {
		if err == service.ErrNoItemsInHandout {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("no_items_in_handout"))
			return
		} else if err == service.ErrNotEnoughItemsInStorage {
			// Return the shortage list as JSON so the frontend can show which
			// items are "not in stock" before the admin decides to book anyway.
			body, marshalErr := json.Marshal(struct {
				Error     string             `json:"error"`
				Shortages []service.Shortage `json:"shortages"`
			}{
				Error:     "not_enough_items_in_storage",
				Shortages: shortages,
			})
			if marshalErr != nil {
				logger.Error().Msgf("Failed to marshal shortages: %v\n", marshalErr)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			w.Write(body)
			return
		}
		logger.Error().Msgf("Failed to create handout: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(fmt.Sprintf("%v", handoutid)))
	w.WriteHeader(http.StatusOK)
}

// GetHandout godoc
// @Summary Gets a specific handout with all details
// @Security AuthCookie with token
// @Description Gets a specific handout with all details
// @Produces json
// @Tags Handouts
// @Param HandoutId path int true "HandoutId"
// @Success 200 {object} service.Handout
// @Failure 500
// @Failure 403
// @Router /api/v1/handout/{id} [get]
func GetHandout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	handoutid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("GetHandout() with invalid path param failed: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	handout, err := service.GetHandout(db.DBQueries, handoutid, OIDC.SubjectFromContext(r.Context()))
	if err != nil {
		if err == service.ErrIllegalAccess || err == sql.ErrNoRows {
			// same answer for "not yours" and "does not exist" — no id probing
			logger.Warn().Msgf("GetHandout %v denied: %v", handoutid, err)
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		logger.Error().Msgf("Getting handout with id %v failed : %v\n", handoutid, err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(handout)
	if err != nil {
		logger.Error().Msgf("Error Marshalling Handout: %v", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetHandoutsPaginated godoc
// @Summary Gets All Handouts with Pagination. It only searches for items with date and pk lower than those in the url
// @Security AuthCookie with token
// @Description Time is sent like 2006-01-02T15:04:05.999Z and id is sent as int
// @Produces json
// @Tags Handouts-Admin
// @Param Date path string true "Gets Sent like 2006-01-02T15:04:05.999Z "
// @Param HandoutId path int true "HandoutId"
// @Success 200 {object} []sqlcmodels.GetHandoutsPaginatedRow
// @Failure 500
// @Router /api/v1/handouts/all/{date}/{id} [get]
func GetHandoutsPaginated(w http.ResponseWriter, r *http.Request) {
	var params sqlcmodels.GetHandoutsPaginatedParams
	id := chi.URLParam(r, "id")
	handoutid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("GetHandoutsPaginated() with invalid path param failed: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	date := chi.URLParam(r, "date")

	// set path params in sqlc struct
	params.CreatedAt, err = time.Parse("2006-01-02T15:04:05.999Z", date)
	if err != nil {
		logger.Error().Msgf("Failed to get paginated Handouts (all): %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	params.Handoutid = handoutid

	handouts, err := service.GetHandoutsPaginated(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Failed to get paginated Handouts (all): %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(handouts)
	if err != nil {
		logger.Error().Msgf("Error Marshalling paginated Handouts (all): %v", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetFirstHandouts godoc
// @Summary Gets All Handouts
// @Security AuthCookie with token
// @Produces json
// @Tags Handouts-Admin
// @Success 200 {object} []sqlcmodels.GetFirstHandoutsRow
// @Failure 500
// @Router /api/v1/handouts/all/ [get]
func GetFirstHandouts(w http.ResponseWriter, r *http.Request) {
	handouts, err := service.GetFirstHandouts(db.DBQueries)
	if err != nil {
		logger.Error().Msgf("Failed to get all Handouts: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	json, err := json.Marshal(handouts)
	if err != nil {
		logger.Error().Msgf("Error Marshalling All Handouts: %v", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetUserHandoutsPaginated godoc
// @Summary Gets All Handouts for a specific user. It will override the sent userid if the request is not made by an admin
// @Description Time is sent as 2006-01-02T15:04:05.999Z and id is sent as int
// @Security AuthCookie with token
// @Produces json
// @Tags Handouts
// @Param Date path string true "Gets Sent like 2006-01-02T15:04:05.999Z"
// @Param HandoutId path int true "HandoutId"
// @Param UserId path int true "UserId"
// @Success 200 {object} []sqlcmodels.GetUserHandoutsPaginatedRow
// @Failure 500
// @Router /api/v1/handouts/{userid}/{date}/{id} [get]
func GetUserHandoutsPaginated(w http.ResponseWriter, r *http.Request) {
	var params sqlcmodels.GetUserHandoutsPaginatedParams
	u := chi.URLParam(r, "userid")
	userid, err := strconv.Atoi(u)
	if err != nil {
		logger.Error().Msgf("GetUserHandoutsPaginated() with invalid path param failed: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	id := chi.URLParam(r, "id")
	handoutid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("GetUserHandoutsPaginated() with invalid path param failed: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	date := chi.URLParam(r, "date")

	// set path params in sqlc struct except for user id
	params.CreatedAt, err = time.Parse("2006-01-02T15:04:05.999Z", date)
	if err != nil {
		logger.Error().Msgf("Failed to get paginated Handouts (User): %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	params.Handoutid = handoutid

	userID := OIDC.SubjectFromContext(r.Context())

	handouts, err := service.GetUserHandoutsPaginated(db.DBQueries, params, userID)
	if err != nil {
		logger.Error().Msgf("Failed to get paginated Handouts (User) for user with id %v: %v\n", userid, err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(handouts)
	if err != nil {
		logger.Error().Msgf("Error Marshalling get paginated Handouts (User) for user with id %v: %v\n", userid, err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetFirstUserHandouts godoc
// @Summary Gets All Handouts for a specific user. It will override the sent userid if the request is not made by an admin
// @Security AuthCookie with token
// @Produces json
// @Tags Handouts
// @Success 200 {object} []sqlcmodels.GetFirstUserHandoutsRow
// @Param UserId path int true "UserId"
// @Failure 500
// @Router /api/v1/handouts/{userid} [get]

func GetFirstUserHandouts(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userid, err := strconv.Atoi(id)
	if err != nil {
		logger.Error().Msgf("GetAllUserHandouts() with invalid path param failed: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	userID := OIDC.SubjectFromContext(r.Context())

	handouts, err := service.GetFirstUserHandouts(db.DBQueries, int64(userid), userID)
	if err != nil {
		logger.Error().Msgf("Failed to get all Handouts for user with id %v: %v\n", userid, err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(handouts)
	if err != nil {
		logger.Error().Msgf("Error Marshalling All Handouts for user with id %v: %v\n", userid, err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetAdminHandoutsPaginated godoc
// @Summary Gets All Handouts made by a specific Admin with Pagination Support.
// @Description Time is sent as 2006-01-02T15:04:05.999Z and id is sent as int
// @Security AuthCookie with token
// @Produces json
// @Tags Handouts-Admin
// @Success 200 {object} []sqlcmodels.GetAdminHandoutsPaginatedRow
// @Param date path string true "Gets Sent like 2006-01-02T15:04:05.999Z "
// @Param id path int true "HandoutId"
// @Param adminid path int true "AdminID"
// @Failure 500
// @Router /api/v1/handouts/admin/{adminid}/{date}/{id}/ [get]
func GetAdminHandoutsPaginated(w http.ResponseWriter, r *http.Request) {
	var params sqlcmodels.GetAdminHandoutsPaginatedParams
	u := chi.URLParam(r, "adminid")
	adminid, err := strconv.Atoi(u)
	if err != nil {
		logger.Error().Msgf("GetAdminHandoutsPaginated() with invalid path param failed: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	id := chi.URLParam(r, "id")
	handoutid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("GetAdminHandoutsPaginated() with invalid path param failed: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	date := chi.URLParam(r, "date")

	// set path params in sqlc struct except for user id
	params.CreatedAt, err = time.Parse("2006-01-02T15:04:05.999Z", date)
	if err != nil {
		logger.Error().Msgf("Failed to get paginated Handouts (Admin): %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	params.Handoutid = handoutid
	params.Profileidadmin = null.IntFrom(int64(adminid))

	handouts, err := service.GetAdminHandoutsPaginated(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Failed to get get paginated Handouts (Admin) for Admin with id %v: %v\n", adminid, err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(handouts)
	if err != nil {
		logger.Error().Msgf("Error Marshalling get paginated Handouts (Admin) for ADmin with id %v: %v\n", adminid, err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetFirstAdminHandouts godoc
// @Summary Gets First Handouts for a specific Admin.
// @Security AuthCookie with token
// @Produces json
// @Tags Handouts-Admin
// @Success 200 {object} []sqlcmodels.GetFirstAdminHandoutsRow
// @Param adminid path int true "AdminID"
// @Failure 500
// @Router /api/v1/handouts/admin/{adminid} [get]
func GetFirstAdminHandouts(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userid, err := strconv.Atoi(id)
	if err != nil {
		logger.Error().Msgf("GetFirstAdminHandouts() with invalid path param failed: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	handouts, err := service.GetFirstAdminHandouts(db.DBQueries, int64(userid))
	if err != nil {
		logger.Error().Msgf("Failed to get firsts Handouts for Admin with id %v: %v\n", userid, err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(handouts)
	if err != nil {
		logger.Error().Msgf("Error Marshalling first Handouts for ADmin with id %v: %v\n", userid, err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetExpirationCleanupsPaginated godoc
// @Summary Gets All Handouts that were marked as expiration cleanups with Pagination support.
// @Security AuthCookie with token
// @Description Time is sent as 2006-01-02T15:04:05.999Z and id is sent as int
// @Produces json
// @Tags Handouts-Admin
// @Success 200 {object} []sqlcmodels.GetExpirationCleanoutsPaginatedRow
// @Failure 500
// @Router /api/v1/handouts/cleanups/{created_at}/{handoutid} [get]
func GetExpirationCleanupsPaginated(w http.ResponseWriter, r *http.Request) {
	var params sqlcmodels.GetExpirationCleanoutsPaginatedParams
	id := chi.URLParam(r, "handoutid")
	handoutid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("GetExpirationCleanupsPaginated() with invalid path param failed: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	date := chi.URLParam(r, "created_at")

	// set path params in sqlc struct
	params.CreatedAt, err = time.Parse("2006-01-02T15:04:05.999Z", date)
	if err != nil {
		logger.Error().Msgf("Failed to get paginated Handouts (Expiration): %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	params.Handoutid = handoutid
	cleanups, err := service.GetExpirationCleanupsPaginated(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Failed to get paginated Handouts (Expiration): %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(cleanups)
	if err != nil {
		logger.Error().Msgf("Error Marshalling get paginated Handouts (Expiration): %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetFirstExpirationCleanouts godoc
// @Summary Gets Firsts Handouts that were marked as expiration cleanups.
// @Security AuthCookie with token
// @Produces json
// @Tags Handouts-Admin
// @Success 200 {object} []sqlcmodels.GetFirstExpirationCleanoutsRow
// @Failure 500
// @Router /api/v1/handouts/cleanups/ [get]
func GetFirstExpirationCleanouts(w http.ResponseWriter, r *http.Request) {

	cleanups, err := service.GetFirstExpirationCleanouts(db.DBQueries)
	if err != nil {
		logger.Error().Msgf("Failed to get First Cleanouts: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(cleanups)
	if err != nil {
		logger.Error().Msgf("Error Marshalling First Cleanouts: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(json)
}

// DeleteHandout godoc
// @Summary Deletes a Specific Handout.
// @Security AuthCookie with token
// @Produces json
// @Tags Handouts-Admin
// @Param id path int true "Handout Id"
// @Success 200
// @Failure 500
// @Router /api/v1/handout/{id} [delete]
func DeleteHandout(w http.ResponseWriter, r *http.Request) {
	/*
		Steps

		*Get OrderId and expiration flag to corresponding Handout
		* Delete actual Handout
		* IF it was not an expirationcleanup check if the order needs to be reopened
	*/

	id := chi.URLParam(r, "id")
	handoutid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("DeleteHandout() with invalid path param failed: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = service.DeleteHandout(db.SQLDB, db.DBQueries, handoutid)

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
}

// GetHandoutSummaryForOrder godoc
// @Summary Gets the Summary for a specific Order. CHnages Behaviour based on role
// @Security AuthCookie with token
// @Produces json
// @Tags Handouts
// @Success 200 {object} []sqlcmodels.HandoutSummaryForOrderRow
// @Param orderid path int true "OrderID"
// @Failure 401
// @Failure 500
// @Router /api/v1/handouts/summary/{orderid} [get]
func GetHandoutSummaryForOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	orderid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("GetHandoutSummaryForOrder() with invalid path param failed: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	userID := OIDC.SubjectFromContext(r.Context())

	handoutsum, err := service.GetHandoutSummaryForOrder(db.DBQueries, orderid, userID)
	if err != nil {
		logger.Error().Msgf("Failed to get Handout Summary for Order with id %v: %v\n", orderid, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	json, err := json.Marshal(handoutsum)
	if err != nil {
		logger.Error().Msgf("Error Marshalling Handout Summary for Order with with id %v: %v\n", orderid, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetHandoutsByOrder godoc
// @Summary Gets all Handouts that reference a specific Order. CHnages Behaviour based on role
// @Security AuthCookie with token
// @Produces json
// @Tags Handouts
// @Success 200 {object} []sqlcmodels.GetHandoutsByOrderRow
// @Param orderid path int true "OrderID"
// @Failure 401
// @Failure 500
// @Router /api/v1/handouts/order/{orderid} [get]
func GetHandoutsByOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	orderid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("GetHandoutSummaryForOrder() with invalid path param failed: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	userID := OIDC.SubjectFromContext(r.Context())

	handouts, err := service.GetHandoutsByOrder(db.DBQueries, orderid, userID)
	if err != nil {
		logger.Error().Msgf("Failed to get Handout Summary for Order with id %v: %v\n", orderid, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(handouts)
	if err != nil {
		logger.Error().Msgf("Error Marshalling Handout for Order with with id %v: %v\n", orderid, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(json)
}
