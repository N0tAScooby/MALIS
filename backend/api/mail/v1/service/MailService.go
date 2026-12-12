package mail

import (
	"context"
	"database/sql"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	"gopkg.in/guregu/null.v4"
)

type EmailQueueOverviewObject struct {
	sqlcmodels.EmailQueueOverviewRow
	Attachment bool `json:"has_attachment"`
}

func GetAllMails(DBQueries *sqlcmodels.Queries) ([]EmailQueueOverviewObject, error) {
	rows, err := DBQueries.EmailQueueOverview(context.Background())
	if err != nil {
		return nil, err
	}
	pdfRows, err := DBQueries.EmailQueueAttachmentsOnly(context.Background())
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	emailObjects := make([]EmailQueueOverviewObject, 0)
	var validPdf bool
	for i, row := range rows {
		if pdfRows[i].PdfAttachment.Valid {
			validPdf = true
		} else {
			validPdf = false
		}
		emailObjects = append(emailObjects, EmailQueueOverviewObject{
			EmailQueueOverviewRow: row,
			Attachment:            validPdf,
		})
	}

	return emailObjects, nil
}

func GetPDFAttachment(DBQueries *sqlcmodels.Queries, emailid int32) (null.String, error) {
	return DBQueries.GetPDFAttachment(context.Background(), emailid)
}
