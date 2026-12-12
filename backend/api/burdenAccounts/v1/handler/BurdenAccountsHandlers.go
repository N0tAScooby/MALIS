package burdenAccount_v1

import (
	"encoding/json"
	"fmt"
	"net/http"

	service "github.com/N0tAScooby/MALIS/api/burdenAccounts/v1/service"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	num "github.com/N0tAScooby/MALIS/utils/Num"
	"github.com/go-chi/chi/v5"
)

var appConf = EnvManager.AppConfig()
var logger = Logger.NewLogger(appConf.Server.LogLevel)

// CreateBurdenAccount godoc
// @Summary Creates new Burden Account
// @Security AuthCookie with token
// @Accepts json
// @Tags BurdenAccounts-Admin
// @Param CreateBurdenAccount body sqlcmodels.CreateBurdenAccountParams true "bla"
// @Success 200 {integer} burdenaccountid
// @Failure 500
// @Router /api/v1/burdenaccounts/ [post]
func CreateBurdenAccount(w http.ResponseWriter, r *http.Request) {
	var params sqlcmodels.CreateBurdenAccountParams
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to create: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	burdenaccountID, err := service.CreateBurdenAccount(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Failed to create: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(fmt.Sprintf("%v", burdenaccountID)))
	w.WriteHeader(http.StatusOK)
}

// GetBurdenAccounts godoc
// @Summary Retrieves all Burden Accounts
// @Security AuthCookie with token
// @Produce json
// @Tags BurdenAccounts
// @Success 200 {object} []sqlcmodels.BurdenAccount
// @Failure 500
// @Router /api/v1/burdenaccounts/ [get]
func GetBurdenAccounts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	burdenAccounts, err := service.GetBurdenAccounts(db.DBQueries)
	if err != nil {
		logger.Error().Msgf("Error getting: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	json, err := json.Marshal(burdenAccounts)
	if err != nil {
		logger.Error().Msgf("Error Marshalling: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(json))
	w.WriteHeader(http.StatusOK)
}

// DeleteBurdenAccount godoc
// @Summary Deletes a Burden Account
// @Security AuthCookie with token
// @Produce json
// @Tags BurdenAccounts-Admin
// @Success 200
// @Failure 500
// @Router /api/v1/burdenaccounts/{id} [delete]
func DeleteBurdenAccount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "burdenAccountID")
	burdenAccountID, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("requested with invalid id: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	err = service.DeleteBurdenAccount(db.DBQueries, burdenAccountID)
	if err != nil {
		logger.Error().Msgf("Error getting: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
