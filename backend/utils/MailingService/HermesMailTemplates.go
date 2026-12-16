package MailingService

import (
	"github.com/N0tAScooby/MALIS/utils/Branding"
	"github.com/N0tAScooby/MALIS/utils/I18n"
	"github.com/matcornic/hermes/v2"
)

var brand = Branding.Get()

var HermesMail = hermes.Hermes{
	Theme: &MalisTheme{},
	Product: hermes.Product{
		Name:        brand.MailProductName,
		Link:        brand.PublicURL + "/",
		Logo:        brand.PublicURL + "/branding/logo-light.png",
		Copyright:   "   ",
		TroubleText: I18n.T("mail.troubleText")},
}

var MailTemplates = hermesMails{
	OrderReceivedMail: orderReceivedMail,
	BillingMail:       billingMail,
	OpenOrderReminder: openOrderReminderMail,
}

// Holds all available predefined Emails
type hermesMails struct {
	OrderReceivedMail hermes.Email
	BillingMail       hermes.Email
	OpenOrderReminder hermes.Email
}

var orderReceivedMail = hermes.Email{
	Body: hermes.Body{
		Name:       "",
		Intros:     []string{I18n.T("mail.order.intro")},
		Dictionary: []hermes.Entry{},
		Table: hermes.Table{
			Data: [][]hermes.Entry{},
			Columns: hermes.Columns{
				CustomAlignment: map[string]string{
					I18n.T("mail.column.amount"): "right",
				},
			},
		},
		Actions: []hermes.Action{{
			Instructions: I18n.T("mail.order.instructions"),
			Button: hermes.Button{
				Color: brand.PrimaryColor,
				Text:  I18n.T("mail.order.button"),
				Link:  brand.PublicURL + "/home/orders",
			},
		}},
		Outros:    []string{},
		Greeting:  I18n.T("mail.greeting"),
		Title:     I18n.T("mail.order.title", "product", brand.MailProductName),
		Signature: I18n.T("mail.greeting"),
	},
}

var billingMail = hermes.Email{
	Body: hermes.Body{
		Name:       "",
		Intros:     []string{I18n.T("mail.billing.intro")},
		Dictionary: []hermes.Entry{},
		Table: hermes.Table{
			Data:    [][]hermes.Entry{},
			Columns: hermes.Columns{},
		},
		Actions: []hermes.Action{{
			Instructions: I18n.T("mail.billing.instructions"),
			Button: hermes.Button{
				Color: brand.PrimaryColor,
				Text:  I18n.T("mail.billing.button"),
				Link:  brand.PublicURL + "/login",
			},
		}},
		Outros:       []string{},
		Title:        I18n.T("mail.billing.title", "product", brand.MailProductName),
		Greeting:     I18n.T("mail.greeting"),
		FreeMarkdown: "",
		Signature:    I18n.T("mail.greeting"),
	},
}

var openOrderReminderMail = hermes.Email{
	Body: hermes.Body{
		Name:       "",
		Intros:     []string{I18n.T("mail.reminder.intro")},
		Dictionary: []hermes.Entry{},
		Table: hermes.Table{
			Data:    [][]hermes.Entry{},
			Columns: hermes.Columns{},
		},
		Outros:       []string{},
		Title:        I18n.T("mail.reminder.title", "product", brand.MailProductName),
		Greeting:     I18n.T("mail.greeting"),
		FreeMarkdown: "",
		Signature:    I18n.T("mail.greeting"),
	},
}
