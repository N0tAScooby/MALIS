package MailingService

import (
	"database/sql/driver"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	"github.com/N0tAScooby/MALIS/utils/Logger"
)

type cutoffNear struct{ want time.Time }

func (c cutoffNear) Match(v driver.Value) bool {
	t, ok := v.(time.Time)
	if !ok {
		return false
	}
	d := t.Sub(c.want)
	return d > -time.Minute && d < time.Minute
}

func TestPurgeOldMailsUses90DayCutoff(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM email_queue WHERE created_at < $1")).
		WithArgs(cutoffNear{time.Now().Add(-90 * 24 * time.Hour)}).
		WillReturnResult(sqlmock.NewResult(0, 3))

	PurgeOldMails(*sqlcmodels.New(db), Logger.NewLogger(false))

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
