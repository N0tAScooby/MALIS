package pdfgenerator

import (
	"testing"
)

func TestPDFGenerator(t *testing.T) {
	b := BillingData{
		Title: "Rechnung / Lieferschein",
		Customer: BillingCustomer{
			Organisation: "Example Unit",
			Firstname:    "Erika",
			Lastname:     "Mustermann",
		},
		InvoiceNumber: 1001,
		OrderDate:     "12.10.22",
		HandoutDate:   "14.10.12",
		Total:         "20,00€",
		OrderedItems: [][]string{
			{"1", "Pflaster", "3x1cm", "12", "1.00€", "12,00€"},
			{"2", "Eispack", "klein", "4", "2.00€", "8,00€"},
		},
	}
	for i := 0; i < 60; i++ {
		b.OrderedItems = append(b.OrderedItems, []string{"3", "Mullbinde", "6cm", "1", "1.00€", "1,00€"})
	}
	_, err := b.ReturnBillingPDFBytes()
	if err != nil {
		t.Fatal(err)
	}
}
