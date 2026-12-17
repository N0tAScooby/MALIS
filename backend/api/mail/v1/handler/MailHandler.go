package mail

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/N0tAScooby/MALIS/utils/I18n"
	"net/http"

	service "github.com/N0tAScooby/MALIS/api/mail/v1/service"
	"github.com/N0tAScooby/MALIS/utils/Branding"
	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	num "github.com/N0tAScooby/MALIS/utils/Num"
	"github.com/go-chi/chi/v5"
)

var appConf = EnvManager.AppConfig()
var logger = Logger.NewLogger(appConf.Server.LogLevel)

// GetAllMails godoc
// @Summary Returns all mails
// @Tags MailsAdmin
// @Success 200
// @Failure 500
// @Router /api/v1/mail/all/ [get]
func GetAllMails(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	rows, err := service.GetAllMails(db.DBQueries)
	if err != nil {
		logger.Error().Msg(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// marshal to json and send
	json, err := json.Marshal(rows)
	if err != nil {
		logger.Error().Msgf("Failed to marshal %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(json))
	w.WriteHeader(http.StatusOK)
}

// GetPDFAttachment godoc
// @Summary Returns pdf mail attachment
// @Tags MailsAdmin
// @Success 200
// @Failure 500
// @Router /api/v1/mail/attachment/{emailid} [get]
func GetPDFAttachment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	id := chi.URLParam(r, "emailid")
	emailid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	pdfString, err := service.GetPDFAttachment(db.DBQueries, emailid)
	if err != nil {
		logger.Error().Msgf("%v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if !pdfString.Valid {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	dec, err := base64.StdEncoding.DecodeString(pdfString.String)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	//Set header
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s_%s\"", Branding.Get().FileNamePrefix(), I18n.FileName("filename.invoice")))
	w.Header().Set("Content-type", "application/pdf")
	w.Write([]byte(dec))
	w.WriteHeader(http.StatusOK)
}
