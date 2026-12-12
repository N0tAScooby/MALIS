package TimeZoneUtils

import (
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	"time"
)

var TimeZone = LoadTimezone()

func LoadTimezone() *time.Location {
	appConf := EnvManager.AppConfig()
	logger := Logger.NewLogger(appConf.Server.LogLevel)

	//init the timezone of the server
	timezone, err := time.LoadLocation(appConf.Server.TimeZone)
	if err != nil {
		logger.Error().Msgf("Timezone could not be set: %v\n", err)
	}
	return timezone
}

func ConvertToLocalTime(time time.Time) time.Time {
	return time.In(TimeZone)
}
