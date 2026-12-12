package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/mileusna/crontab"

	userservice_v1 "github.com/N0tAScooby/MALIS/api/user/v1/service"
	"github.com/N0tAScooby/MALIS/router"
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	"github.com/N0tAScooby/MALIS/utils/MailingService"
	OIDC "github.com/N0tAScooby/MALIS/utils/OIDC"
	"github.com/N0tAScooby/MALIS/utils/TimeZoneUtils"

	"github.com/N0tAScooby/MALIS/migrations"
	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"
)

// @title MALIS Swagger API
// @version 0.1
// @description Swagger API for MALIS
// @termsOfService See Licensing

// @contact.name API Support

// @license.name GPL 3.0
// @license.url https://www.gnu.org/licenses/gpl-3.0.html

// @host localhost:8080

// @BasePath /
func main() {
	appConf := EnvManager.AppConfig()
	logger := Logger.NewLogger(appConf.Server.LogLevel)

	logger.Info().Msg("Setting up OIDC Authentication!")
	provider, err := initializeOIDC(appConf)
	if err != nil {
		logger.Fatal().Msgf("Error connecting to OIDC provider! : %v", err)
	}
	logger.Info().Msg("OIDC Authentication Setup Successfully")

	//instantiate the global db connection
	db.GetDBConnection()
	db.MakeDBQuueriesObject(db.SQLDB)

	migrations.CheckAndRunMigrations(db.SQLDB, db.DBQueries, "./migrations/sql-migrations/")

	newpath := filepath.Join(".", "Rechnungen")
	err = os.MkdirAll(newpath, 0o750)
	if err != nil {
		logger.Error().Msg("Error creating Invoices Folder")
	}

	newpath = filepath.Join(".", "Inventurausdrucke")
	err = os.MkdirAll(newpath, 0o750)
	if err != nil {
		logger.Error().Msg("Error creating Inventory Printouts Folder")
	}

	applyRetentionSettings(logger)
	setupCronJobs(appConf, logger)

	logger.Info().Msg("Starting server on port " + strconv.Itoa(appConf.Server.Port) + "...")
	logger.Info().Msgf("Current Timezone is: %v\n", TimeZoneUtils.TimeZone)

	router.EnableSwagger = appConf.Server.DEBUG
	apiRouter := router.Router(appConf.Server.BaseUrl, appConf.Server.BasePath, provider, logger)

	// define a type http.Server to call ListenandServe from
	// this allows us to not bother passing values to ListenandServe as the http.server struct contains them
	srv := &http.Server{
		Addr:         ":" + strconv.Itoa(appConf.Server.Port),
		Handler:      apiRouter,
		ReadTimeout:  appConf.Server.TimeoutRead,
		WriteTimeout: appConf.Server.TimeoutWrite,
		IdleTimeout:  appConf.Server.TimeoutIdle,
	}

	// Log Server Failures
	err = srv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		logger.Fatal().Err(err).Msg("Server startup failed")
	}
}

func setupCronJobs(conf *EnvManager.Conf, logger *Logger.Logger) {
	ctab := crontab.New() // create cron table
	// send Mails every x minutes
	err := ctab.AddJob(fmt.Sprintf("*/%v * * * *", conf.SMTPMail.SendInterval), MailingService.SendUnsentMails, *db.DBQueries, logger)
	if err != nil {
		logger.Error().Msgf("Cronjob Error : %v", err)
		return
	}
	// DSGVO retention: delete old queued/sent mails, daily at 03:15
	err = ctab.AddJob("15 3 * * *", MailingService.PurgeOldMails, *db.DBQueries, logger)
	if err != nil {
		logger.Error().Msgf("Cronjob Error : %v", err)
		return
	}
	MailingService.PurgeOldMails(*db.DBQueries, logger) // also once at startup
	// DSGVO retention: anonymize long inactive profiles, daily at 03:30
	err = ctab.AddJob("30 3 * * *", userservice_v1.AnonymizeInactiveUsers, db.SQLDB, db.DBQueries, logger)
	if err != nil {
		logger.Error().Msgf("Cronjob Error : %v", err)
		return
	}
	// send a Mail about the unfinished Orders (default: Saturdays at 08:00)
	reminderSchedule := os.Getenv("ORDER_REMINDER_CRON")
	if reminderSchedule == "" {
		reminderSchedule = "0 8 * * 6"
	}
	err = ctab.AddJob(reminderSchedule, MailingService.QueueOpenOrderReminderMail, *db.DBQueries, logger)
	if err != nil {
		logger.Error().Msgf("Cronjob Error : %v", err)
		return
	}
}

// applyRetentionSettings overrides the retention periods from the environment.
func applyRetentionSettings(logger *Logger.Logger) {
	apply := func(key string, target *time.Duration) {
		v := os.Getenv(key)
		if v == "" {
			return
		}
		days, err := strconv.Atoi(v)
		// zero or negative would delete everything on the next run
		if err != nil || days <= 0 {
			logger.Error().Msgf("Ignoring %s=%q: expected a positive number of days", key, v)
			return
		}
		*target = time.Duration(days) * 24 * time.Hour
	}
	apply("MAIL_RETENTION_DAYS", &MailingService.MailRetention)
	apply("INACTIVITY_RETENTION_DAYS", &userservice_v1.InactivityRetention)
}

// initializeOIDC builds the generic OIDC relying party + session cookie manager
// from OIDC_* configuration. Any standards-compliant OIDC provider works.
func initializeOIDC(conf *EnvManager.Conf) (*OIDC.Provider, error) {
	return OIDC.NewProvider(
		context.Background(),
		conf.OIDC.Issuer,
		conf.OIDC.PublicIssuer,
		conf.OIDC.ClientID,
		conf.OIDC.ClientSecret,
		conf.OIDC.RedirectURI,
		conf.OIDC.ScopesList(),
		conf.OIDC.PKCE,
		conf.OIDC.CookieSecure(),
	)
}
