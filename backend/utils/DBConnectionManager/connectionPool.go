package db_connection

import (
	"database/sql"
	"fmt"

	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	_ "github.com/lib/pq"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
)

var DBQueries *sqlcmodels.Queries

var SQLDB *sql.DB

//connects to db and passes the db connection to be wrapped as a sqlc Queries Struct
func MakeDBQuueriesObject(database *sql.DB) {
	db := sqlcmodels.New(database)

	DBQueries = db
}

func GetDBConnection() {
	appConf := EnvManager.AppConfig()
	logger := Logger.NewLogger(appConf.Server.LogLevel)

	ad := appConf.Database

	// Open the connection
	url := fmt.Sprintf("host=%v user=%v dbname=%v password=%v port=%v sslmode=%v", ad.ServiceName, ad.User, ad.Database, ad.Password, ad.Port, ad.SSLMode)
	database, err := sql.Open("postgres", url)
	if err != nil {
		logger.Fatal().Msg(fmt.Sprintf("Unable to connect to database: %v\n", err))
		return
	}
	err = database.Ping()
	if err != nil {
		logger.Fatal().Msg(fmt.Sprintf("Unable to connect to database: %v\n", err))
		return
	}

	logger.Info().Msg("Succesful DB Connection \n")

	SQLDB = database
}
