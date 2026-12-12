package migrations

import (
	"database/sql"

	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	migrate "github.com/rubenv/sql-migrate"
)

var appConf = EnvManager.AppConfig()
var logger = Logger.NewLogger(appConf.Server.LogLevel)

// Applies outstanding Migrations at Server Startup.
func CheckAndRunMigrations(SQLDB *sql.DB, DBQueries *sqlcmodels.Queries, path string) {

	logger.Info().Msg("Checking for outstanding migrations to apply...")

	migrations := &migrate.FileMigrationSource{
		Dir: path,
	}

	//migrate up until the profile table exists
	applied, err := migrate.ExecMax(SQLDB, "postgres", migrations, migrate.Up, 3)
	if err != nil {
		logger.Error().Msgf("Error applying Table Creation Migrations %v", err)
		return
	}
	if applied > 0 {
		logger.Info().Msgf("Applied %v Table Creation Migrations", applied)
	}

	//execute all other migrations
	applied, err = migrate.Exec(SQLDB, "postgres", migrations, migrate.Up)
	if err != nil {
		logger.Error().Msgf("Error applying Migrations %v", err)
		return
	}
	if applied > 0 {
		logger.Info().Msgf("Applied %v Migrations", applied)
	}

	// end of migrations
	logger.Info().Msg("All Migrations Applied")

}