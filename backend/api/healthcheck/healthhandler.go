package healthcheck

import (
	"net/http"

	"github.com/N0tAScooby/MALIS/utils/Logger"

	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"
)

// HandleLive is an http.HandlerFunc that handles liveness checks by
// immediately responding with an HTTP 200 status.
func HandleAlive(w http.ResponseWriter, _ *http.Request) {
	writeHealthy(w)
}

// HandleReady is an http.HandlerFunc that handles readiness checks by
// responding with an HTTP 200 status if it is healthy, 500 otherwise.
func HandleDBAlive(w http.ResponseWriter, r *http.Request) {
	logger := Logger.NewLogger(false)
	err := db.SQLDB.Ping()
	if err != nil {
		logger.Fatal().Err(err).Msg("Database Health Check Failed")
		writeUnhealthy(w)
		return
	}
	writeHealthy(w)
}
func writeHealthy(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(""))
}
func writeUnhealthy(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte(""))
}
