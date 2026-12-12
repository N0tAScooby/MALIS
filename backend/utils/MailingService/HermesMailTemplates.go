package MailingService

import (
	"github.com/N0tAScooby/MALIS/utils/Branding"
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
		TroubleText: "Falls der {ACTION}-Knopf bei ihnen nicht funktioniert, kopieren Sie folgenden Link und fügen Sie ihn in einem Browser ein."},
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
		Intros:     []string{"Vielen Dank für deine Bestellung. Hier findest du deine bestellte Ware aufgelistet."},
		Dictionary: []hermes.Entry{},
		Table: hermes.Table{
			Data: [][]hermes.Entry{},
			Columns: hermes.Columns{
				CustomAlignment: map[string]string{
					"Menge": "right",
				},
			},
		},
		Actions: []hermes.Action{{
			Instructions: "Du kannst deine Bestellung hier einsehen:",
			Button: hermes.Button{
				Color: brand.PrimaryColor,
				Text:  "Zur Bestellung",
				Link:  brand.PublicURL + "/home/orders",
			},
		}},
		Outros:    []string{},
		Greeting:  "Mit freundlichen Grüßen",
		Title:     "MALIS Bestellbestätigung",
		Signature: "Mit freundlichen Grüßen",
	},
}

var billingMail = hermes.Email{
	Body: hermes.Body{
		Name:       "",
		Intros:     []string{"Rechung / Lieferschein für Bestellung"},
		Dictionary: []hermes.Entry{},
		Table: hermes.Table{
			Data:    [][]hermes.Entry{},
			Columns: hermes.Columns{},
		},
		Actions: []hermes.Action{{
			Instructions: "Du kannst die Rechnung / Lieferschein auch in deinem Account sehen.",
			Button: hermes.Button{
				Color: brand.PrimaryColor,
				Text:  "Zum Login",
				Link:  brand.PublicURL + "/login",
			},
		}},
		Outros:       []string{},
		Title:        "MALIS Rechnung / Lieferschein",
		Greeting:     "Mit freundlichen Grüßen",
		FreeMarkdown: "",
		Signature:    "Mit freundlichen Grüßen",
	},
}

var openOrderReminderMail = hermes.Email{
	Body: hermes.Body{
		Name:       "",
		Intros:     []string{"Zu Bearbeitende Bestellungen"},
		Dictionary: []hermes.Entry{},
		Table: hermes.Table{
			Data:    [][]hermes.Entry{},
			Columns: hermes.Columns{},
		},
		Outros:       []string{},
		Title:        "MALIS Wöchentliche Bestellungseinsicht",
		Greeting:     "Mit freundlichen Grüßen",
		FreeMarkdown: "",
		Signature:    "Mit freundlichen Grüßen",
	},
}
