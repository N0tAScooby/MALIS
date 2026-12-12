package userservice_v1

import (
	"context"
	"database/sql"
	"time"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	"github.com/N0tAScooby/MALIS/utils/Logger"
)

// InactivityRetention is how long a profile may go without a login before it
// is anonymized by AnonymizeInactiveUsers (DSGVO storage limitation).
var InactivityRetention = 365 * 24 * time.Hour

// AnonymizeInactiveUsers is the daily job that anonymizes users (role "user"
// only) who have not logged in within InactivityRetention.
func AnonymizeInactiveUsers(S *sql.DB, Q *sqlcmodels.Queries, logger *Logger.Logger) {
	profileIDs, err := Q.GetInactiveProfiles(context.Background(), time.Now().Add(-InactivityRetention))
	if err != nil {
		logger.Error().Msgf("Loading inactive profiles failed: %v", err)
		return
	}

	anonymized := 0
	for _, id := range profileIDs {
		if err := AnonymizeUser(S, Q, id); err != nil {
			logger.Error().Msgf("Anonymizing inactive profile %d failed: %v", id, err)
			continue
		}
		anonymized++
	}
	if anonymized > 0 {
		logger.Info().Msgf("Anonymized %d users without login for %v days", anonymized, int(InactivityRetention.Hours()/24))
	}
}
