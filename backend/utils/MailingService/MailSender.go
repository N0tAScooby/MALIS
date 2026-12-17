package MailingService

import (
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"github.com/N0tAScooby/MALIS/utils/I18n"
	"io/ioutil"
	"os"
	"strings"
	"time"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	"github.com/N0tAScooby/MALIS/utils/Branding"
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	"github.com/matcornic/hermes/v2"
	mail "github.com/xhit/go-simple-mail/v2"
	"gopkg.in/guregu/null.v4"
)

type Mail struct {
	Emailtype string
	Subject   string
	Admin     null.Int
	Sentto    string
	Html      string
	Plain     string
	PdfB64    null.String
}

func (m *Mail) EnqueueMail(Q sqlcmodels.Queries) error {
	params := sqlcmodels.AddToMailQueueParams{
		Emailtype:     m.Emailtype,
		Subject:       m.Subject,
		Sentbyadmin:   m.Admin,
		Sentto:        m.Sentto,
		Html:          m.Html,
		Plain:         m.Plain,
		PdfAttachment: m.PdfB64,
	}

	err := Q.AddToMailQueue(context.Background(), params)
	if err != nil {
		return err
	}
	return nil
}

func ClearSentMails(Q sqlcmodels.Queries) error {
	return Q.ClearSentMails(context.Background())
}

// MailRetention is how long queued/sent mails (incl. invoice PDFs and
// recipient addresses) are kept before PurgeOldMails deletes them (DSGVO).
var MailRetention = 90 * 24 * time.Hour

// PurgeOldMails deletes every email_queue row older than MailRetention.
// Runs daily as a cron job.
func PurgeOldMails(Q sqlcmodels.Queries, logger *Logger.Logger) {
	n, err := Q.DeleteMailsCreatedBefore(context.Background(), time.Now().Add(-MailRetention))
	if err != nil {
		logger.Error().Msgf("Purging old mails failed: %v", err)
		return
	}
	if n > 0 {
		logger.Info().Msgf("Purged %d mails older than %v days", n, int(MailRetention.Hours()/24))
	}
}

func ClearAllMails(Q sqlcmodels.Queries) error {
	return Q.ClearAllMails(context.Background())
}

func QueueOpenOrderReminderMail(Q sqlcmodels.Queries, logger *Logger.Logger) {

	logger.Info().Msg("Generating open order reminder mail")

	openOrders, err := Q.GetOpenOrders(context.Background())
	if err != nil {
		logger.Error().Msgf("Error getting open orders for mailing: %v", err)
	}

	// medical orders
	mailTable := make([][]hermes.Entry, 0)
	for _, order := range openOrders {
		if order.Category == 1 {
			mailTable = append(mailTable, []hermes.Entry{
				{Key: I18n.T("mail.column.organisation"), Value: order.Organisation},
				{Key: I18n.T("mail.column.usage"), Value: order.Usage.ValueOrZero()},
				{Key: I18n.T("mail.column.orderedBy"), Value: fmt.Sprintf("%v %v", order.Firstname, order.Lastname)},
				{Key: I18n.T("mail.column.date"), Value: I18n.Date(order.Date)},
			})
		}
	}

	template := MailTemplates.OpenOrderReminder
	template.Body.Table.Data = mailTable
	html, _ := HermesMail.GenerateHTML(template)
	plain, _ := HermesMail.GeneratePlainText(template)

	reminderMail := Mail{
		Emailtype: "ReminderMail",
		Subject:   I18n.T("mail.reminder.subject"),
		Admin:     null.NewInt(0, false),
		Sentto:    "",
		Html:      html,
		Plain:     plain,
		PdfB64:    null.NewString("", false),
	}
	// send mails to admins
	if len(mailTable) > 0 {
		adminMails, err := Q.GetMedicalAdminMails(context.Background())
		if err == nil {
			for _, mail := range adminMails {
				reminderMail.Sentto = mail.ValueOrZero()
				reminderMail.EnqueueMail(Q)
			}
		}
	} else {
		logger.Info().Msg("No open medical orders")
	}

	// clothes orders
	mailTable = make([][]hermes.Entry, 0)
	for _, order := range openOrders {
		if order.Category == 2 {
			mailTable = append(mailTable, []hermes.Entry{
				{Key: I18n.T("mail.column.organisation"), Value: order.Organisation},
				{Key: I18n.T("mail.column.usage"), Value: order.Usage.ValueOrZero()},
				{Key: I18n.T("mail.column.orderedBy"), Value: fmt.Sprintf("%v %v", order.Firstname, order.Lastname)},
				{Key: I18n.T("mail.column.date"), Value: I18n.Date(order.Date)},
			})
		}
	}
	template = MailTemplates.OpenOrderReminder
	template.Body.Table.Data = mailTable
	html, _ = HermesMail.GenerateHTML(template)
	plain, _ = HermesMail.GeneratePlainText(template)

	reminderMail = Mail{
		Emailtype: "ReminderMail",
		Subject:   I18n.T("mail.reminder.subject"),
		Admin:     null.NewInt(0, false),
		Sentto:    "",
		Html:      html,
		Plain:     plain,
		PdfB64:    null.NewString("", false),
	}
	// send mails to admins
	if len(mailTable) > 0 {
		adminMails, err := Q.GetClothesAdminMails(context.Background())
		if err == nil {
			for _, mail := range adminMails {
				reminderMail.Sentto = mail.ValueOrZero()
				reminderMail.EnqueueMail(Q)
			}
		}
	} else {
		logger.Info().Msg("No open clothes orders")
	}
}

func SendUnsentMails(Q sqlcmodels.Queries, logger *Logger.Logger) {

	appConf := EnvManager.AppConfig()

	logger.Info().Msg("Checking for unsent Mails in Queue")

	mails, err := Q.GetUnsentMails(context.Background())
	if err != nil && err != sql.ErrNoRows {
		logger.Error().Msgf("failed to get unsent mails from queue: %v", err)
	}

	if len(mails) == 0 || err == sql.ErrNoRows {
		logger.Info().Msg("No outstanding Mails found")
		// do not put a continue statement here idiot
	}

	server := mail.NewSMTPClient()
	server.Host = appConf.SMTPMail.Host
	server.Port = appConf.SMTPMail.Port
	server.Username = appConf.SMTPMail.Username
	server.Password = appConf.SMTPMail.Password
	server.Encryption = smtpEncryption(os.Getenv("SMTP_ENCRYPTION"))

	for _, email := range mails {

		if !email.WontSend {
			smtpClient, err := server.Connect()
			if err != nil {
				logger.Error().Msgf("Error connecting to smtp mail server: %v", err)
				continue
			}
			logger.Info().Msgf("Sending Mail of Type: %v", email.Emailtype)
			if email.RetryCount > 3 {
				logger.Info().Msgf("Setting Mail with ID: %d to wont Send Status", email.Emailid)
				_ = Q.SetMailToWontSend(context.Background(), email.Emailid)
			}
			err = SendMail(smtpClient, email)
			if err != nil {
				logger.Error().Msgf("Error sending mail: %v", err)
				_ = Q.SetMailRetryCount(context.Background(), sqlcmodels.SetMailRetryCountParams{
					RetryCount: email.RetryCount + 1,
					Emailid:    email.Emailid,
				})

			} else {
				err = Q.SetMailToSent(context.Background(), email.Emailid)
				if err != nil {
					logger.Error().Msgf("Error sending mail: %v", err)
				}
			}
		}
		// so we don't run into any rate limiting restrictions from our smtp server
		time.Sleep(time.Millisecond * time.Duration(250))
	}
	logger.Info().Msg("Done checking and sending Mails")
}

// smtpEncryption maps SMTP_ENCRYPTION (starttls, ssl, none); STARTTLS is the default.
func smtpEncryption(setting string) mail.Encryption {
	switch strings.ToLower(setting) {
	case "ssl":
		return mail.EncryptionSSLTLS
	case "none":
		return mail.EncryptionNone
	default:
		return mail.EncryptionSTARTTLS
	}
}

// senderAddress builds the From header, dropping characters that would break it.
func senderAddress(name, address string) string {
	name = strings.NewReplacer("<", "", ">", "", `"`, "", ",", "").Replace(name)
	return name + " <" + address + ">"
}

func SendMail(smtpClient *mail.SMTPClient, unsentMail sqlcmodels.GetUnsentMailsRow) error {

	appConf := EnvManager.AppConfig()

	from_email := appConf.SMTPMail.MALIS_Mail

	// Create email
	email := mail.NewMSG()
	email.SetFrom(senderAddress(Branding.Get().MailSenderName, from_email))
	email.SetReturnPath(from_email)
	email.AddTo(unsentMail.Sentto)
	email.SetSubject(unsentMail.Subject)

	email.SetBody(mail.TextPlain, unsentMail.Plain)
	email.AddAlternative(mail.TextHTML, unsentMail.Html)

	if unsentMail.PdfAttachment.Valid {
		dec, err := base64.StdEncoding.DecodeString(unsentMail.PdfAttachment.String)
		if err != nil {
			return err
		}

		f, err := ioutil.TempFile("./", fmt.Sprintf("Attachment-%v.pdf", unsentMail.Sentto))
		if err != nil {
			return err
		}
		defer f.Close()
		defer os.Remove(f.Name())

		if _, err := f.Write(dec); err != nil {
			return err
		}
		if err := f.Sync(); err != nil {
			return err
		}

		var fileName string
		if unsentMail.Emailtype == "BillingMail" {
			fileName = I18n.T("mail.billing.attachment")
		} else if unsentMail.Emailtype == "OrderReceipt" {
			fileName = I18n.T("mail.order.attachment")
		}
		file := mail.File{
			FilePath: f.Name(),
			Name:     fileName,
			MimeType: "application/pdf",
			Inline:   false,
		}
		email.Attach(&file)
	}
	// Send email
	err := email.Send(smtpClient)
	if err != nil {
		return err
	}
	return nil

}
