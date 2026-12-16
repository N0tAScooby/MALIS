package pdfgenerator

import (
	"encoding/base64"
	"fmt"
	"github.com/N0tAScooby/MALIS/utils/I18n"
	"strings"

	"github.com/N0tAScooby/MALIS/utils/Branding"
	"github.com/johnfercher/maroto/pkg/color"
	"github.com/johnfercher/maroto/pkg/consts"
	"github.com/johnfercher/maroto/pkg/pdf"
	"github.com/johnfercher/maroto/pkg/props"
)

type BillingCustomer struct {
	Organisation string `json:"organisation"`
	Firstname    string `json:"firstname"`
	Lastname     string `json:"lastname"`
}

type BillingData struct {
	Title             string          `json:"title"`
	Customer          BillingCustomer `json:"customer"`
	Admin             BillingCustomer `json:"admin"`
	OrderDate         string          `json:"orderdate"`
	HandoutDate       string          `json:"handoutdate"`
	OrderedItems      [][]string      `json:"ordereditems"`
	Total             string          `json:"total"`
	InvoiceNumber     int64           `json:"invoicenumber"`
	Usage             string          `json:"usage"`
	BurdenAccountName string          `json:"billingAccountName"`
}

type InventoryPrintout struct {
	Title          string          `json:"title"`
	Admin          BillingCustomer `json:"admin"`
	PrintoutDate   string          `json:"printoutdate"`
	InventoryItems [][]string      `json:"inventoryitems"`
}

var darkGrayColor = getDarkGrayColor()
var grayColor = getGrayColor()
var whiteColor = color.NewWhite()
var blueColor = brandColor(Branding.Get().SecondaryColor)
var redColor = brandColor(Branding.Get().PrimaryColor)

// addLetterhead draws the top row of every page: logo on the left, contact
// details on the right. Without a logo file the name is printed instead.
func addLetterhead(m pdf.Maroto) {
	brand := Branding.Get()

	m.Col(7, func() {
		data, isPNG, ok := brand.PDFLogo()
		if !ok {
			m.Text(brand.Name, props.Text{Size: 16, Style: consts.Bold, Color: blueColor})
			return
		}
		extension := consts.Jpg
		if isPNG {
			extension = consts.Png
		}
		_ = m.Base64Image(base64.StdEncoding.EncodeToString(data), extension, props.Rect{
			Center:  false,
			Percent: 100,
		})
	})

	m.ColSpace(1)

	m.Col(4, func() {
		m.Text(brand.ShortName, props.Text{
			Size:        10,
			Align:       consts.Right,
			Extrapolate: false,
			Color:       blueColor,
		})
		m.Text(brand.Address, props.Text{
			Size:        10,
			Top:         5,
			Align:       consts.Right,
			Extrapolate: false,
			Color:       blueColor,
		})
		m.Text(brand.Website, props.Text{
			Top:   10,
			Style: consts.BoldItalic,
			Size:  9,
			Align: consts.Right,
			Color: redColor,
		})
	})
}

func footerLine() string {
	brand := Branding.Get()
	return strings.TrimSpace(brand.ShortName + " " + brand.Address)
}

func (i *InventoryPrintout) ReturnInventoryPrintoutPDFBytes() ([]byte, error) {
	m := pdf.NewMaroto(consts.Portrait, consts.A4)
	m.SetPageMargins(10, 15, 10)

	AddInventoryHeader(m, i.Admin)
	AddInventoryFooter(m, i.PrintoutDate)

	AddTitle(m, i.Title, "", "")

	AddInventoryTable(m, i.InventoryItems, I18n.T("pdf.inventory.tableName"))

	buf, err := m.Output()
	if err != nil {
		return []byte(""), err
	}

	return buf.Bytes(), nil
}

func AddInventoryHeader(m pdf.Maroto, admin BillingCustomer) {

	m.RegisterHeader(func() {
		m.Row(20, func() {

			addLetterhead(m)
		})
		//spacing
		m.Row(5, func() { m.Col(12, func() {}) })
	})
}

func AddInventoryFooter(m pdf.Maroto, printoutDate string) {
	m.RegisterFooter(func() {
		m.Row(10, func() {
			m.Col(7, func() {
				m.Text(footerLine(), props.Text{
					Top:   3,
					Style: consts.BoldItalic,
					Size:  8,
					Align: consts.Left,
					Color: blueColor,
				})
				m.Text(Branding.Get().Website, props.Text{
					Top:   6,
					Style: consts.BoldItalic,
					Size:  8,
					Align: consts.Left,
					Color: redColor,
				})
			})
			m.Col(3, func() {
				m.Text(I18n.T("pdf.stockAsOf"), props.Text{
					Top:   6,
					Style: consts.BoldItalic,
					Size:  8,
					Align: consts.Left,
					Color: blueColor,
				})
			})
			m.Col(2, func() {
				m.Text(printoutDate, props.Text{
					Top:   6,
					Style: consts.BoldItalic,
					Size:  8,
					Align: consts.Right,
					Color: blueColor,
				})
			})
		})

	})
}

func AddInventoryTable(m pdf.Maroto, inventoryitems [][]string, title string) {
	m.SetBackgroundColor(blueColor)

	AddTableTopBar(m, title)

	m.SetBackgroundColor(whiteColor)

	grid := []uint{3, 4, 3, 2}
	m.TableList(getInventoryTableHeader(), inventoryitems, props.TableList{
		HeaderProp: props.TableListContent{
			Size:      10,
			GridSizes: grid,
		},
		ContentProp: props.TableListContent{
			Size:      9,
			GridSizes: grid,
		},
		Align:                consts.Left,
		AlternatedBackground: &grayColor,
		HeaderContentSpace:   2,
		Line:                 true,
	})
}

func getInventoryTableHeader() []string {
	return []string{I18n.T("pdf.column.itemNumber"), I18n.T("pdf.column.item"), I18n.T("pdf.column.variant"), I18n.T("pdf.column.amount")}
}

func (b *BillingData) ReturnBillingPDFBytes() ([]byte, error) {
	m := pdf.NewMaroto(consts.Portrait, consts.A4)
	m.SetPageMargins(10, 15, 10)

	AddBillingHeader(m, b.Customer, b.Admin, b.InvoiceNumber)
	AddBillingFooter(m, b.OrderDate, b.HandoutDate)

	AddTitle(m, b.Title, b.Usage, b.BurdenAccountName)

	AddBillingTable(m, b.OrderedItems, b.Total, I18n.T("pdf.orderedGoods"))

	buf, err := m.Output()
	if err != nil {
		return []byte(""), err
	}

	return buf.Bytes(), nil
}

func AddBillingHeader(m pdf.Maroto, customer BillingCustomer, admin BillingCustomer, invoiceNumber int64) {

	m.RegisterHeader(func() {
		m.Row(20, func() {
			addLetterhead(m)
		})

		//spacing
		m.Row(3, func() { m.Col(12, func() {}) })

		m.Row(12, func() {
			m.Col(5, func() {
				m.Text(I18n.T("pdf.invoiceNumber", "number", fmt.Sprintf("%04d", invoiceNumber)), props.Text{
					Size:        10,
					Top:         5,
					Align:       consts.Left,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
			})
			m.ColSpace(2)
			m.Col(5, func() {
				m.Text(I18n.T("pdf.processedBy"), props.Text{
					Size:        10,
					Align:       consts.Right,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
				m.Text(fmt.Sprintf("%s %s", admin.Firstname, admin.Lastname), props.Text{
					Size:        10,
					Top:         4,
					Align:       consts.Right,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
				m.Text(admin.Organisation, props.Text{
					Size:        10,
					Top:         8,
					Align:       consts.Right,
					Extrapolate: false,
					Color:       darkGrayColor,
				})

			})
		})
		m.Row(12, func() {
			m.Col(4, func() {
				m.Text(I18n.T("pdf.orderedBy"), props.Text{
					Size:        10,
					Align:       consts.Left,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
				m.Text(fmt.Sprintf("%s %s", customer.Firstname, customer.Lastname), props.Text{
					Size:        10,
					Top:         4,
					Align:       consts.Left,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
				m.Text(customer.Organisation, props.Text{
					Size:        10,
					Top:         8,
					Align:       consts.Left,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
			})
		})

		//spacing
		m.Row(5, func() { m.Col(12, func() {}) })
	})
}

func AddBillingFooter(m pdf.Maroto, orderDate string, handoutDate string) {
	m.RegisterFooter(func() {
		m.Row(10, func() {
			m.Col(7, func() {
				m.Text(footerLine(), props.Text{
					Top:   3,
					Style: consts.BoldItalic,
					Size:  8,
					Align: consts.Left,
					Color: blueColor,
				})
				m.Text(Branding.Get().Website, props.Text{
					Top:   6,
					Style: consts.BoldItalic,
					Size:  8,
					Align: consts.Left,
					Color: redColor,
				})
			})
			m.Col(3, func() {
				m.Text(I18n.T("pdf.issuedOn"), props.Text{
					Top:   6,
					Style: consts.BoldItalic,
					Size:  8,
					Align: consts.Left,
					Color: blueColor,
				})
			})
			m.Col(2, func() {
				m.Text(handoutDate, props.Text{
					Top:   6,
					Style: consts.BoldItalic,
					Size:  8,
					Align: consts.Right,
					Color: blueColor,
				})
			})
		})

	})
}

func AddTitle(m pdf.Maroto, title string, usage string, burdenAccountName string) {

	m.Row(10, func() {
		m.Col(12, func() {
			m.Text(title, props.Text{
				Top:   3,
				Style: consts.Bold,
				Align: consts.Center,
				Size:  15,
			})
		})
	})

	m.Row(10, func() {
		m.Col(12, func() {
			m.Text(usage, props.Text{
				Top:   3,
				Style: consts.Bold,
				Align: consts.Center,
				Size:  14,
			})
		})
	})

	m.Row(10, func() {
		m.Col(12, func() {
			m.Text(I18n.T("pdf.costCentre", "name", burdenAccountName), props.Text{
				Top:   3,
				Style: consts.Bold,
				Align: consts.Center,
				Size:  14,
			})
		})
	})

	//spacing
	m.Row(5, func() { m.Col(12, func() {}) })

}

func AddTableTopBar(m pdf.Maroto, title string) {
	m.Row(7, func() {
		m.Col(3, func() {
			m.Text(title, props.Text{
				Top:   1.5,
				Size:  9,
				Style: consts.Bold,
				Align: consts.Center,
				Color: color.NewWhite(),
			})
		})
		m.ColSpace(9)
	})

	m.SetBackgroundColor(whiteColor)
	m.Row(2, func() { m.Col(12, func() {}) })

}

func AddBillingTable(m pdf.Maroto, orderedItems [][]string, total string, title string) {
	m.SetBackgroundColor(blueColor)

	AddTableTopBar(m, title)

	m.SetBackgroundColor(whiteColor)

	grid := []uint{2, 4, 3, 1, 1, 1}
	m.TableList(getBillingTableHeader(), orderedItems, props.TableList{
		HeaderProp: props.TableListContent{
			Size:      10,
			GridSizes: grid,
		},
		ContentProp: props.TableListContent{
			Size:      9,
			GridSizes: grid,
		},
		Align:                consts.Left,
		AlternatedBackground: &grayColor,
		HeaderContentSpace:   2,
		Line:                 true,
	})
	m.Row(20, func() {
		m.ColSpace(8)
		m.Col(2, func() {
			m.Text(I18n.T("pdf.grandTotal"), props.Text{
				Top:   5,
				Style: consts.Bold,
				Size:  10,
				Align: consts.Right,
			})
		})
		m.ColSpace(1)
		m.Col(1, func() {
			m.Text(total, props.Text{
				Top:   5,
				Style: consts.Bold,
				Size:  10,
				Align: consts.Left,
			})
		})
	})
}

func getBillingTableHeader() []string {
	return []string{I18n.T("pdf.column.itemNumber"), I18n.T("pdf.column.item"), I18n.T("pdf.column.variant"), I18n.T("pdf.column.amount"), I18n.T("pdf.column.unitPrice"), I18n.T("pdf.column.total")}
}

// PickListData is the input for the "Sammelliste" PDF: no prices, but a blank
// "Mitgenommen" column to fill in by hand.
type PickListData struct {
	Title             string          `json:"title"`
	Customer          BillingCustomer `json:"customer"`
	OrderNumber       int64           `json:"ordernumber"`
	OrderDate         string          `json:"orderdate"`
	Usage             string          `json:"usage"`
	BurdenAccountName string          `json:"billingAccountName"`
	PickItems         [][]string      `json:"pickitems"`
}

func (p *PickListData) ReturnPickListPDFBytes() ([]byte, error) {
	m := pdf.NewMaroto(consts.Portrait, consts.A4)
	m.SetPageMargins(10, 15, 10)

	AddPickListHeader(m, p.Customer, p.OrderNumber, p.OrderDate)
	AddPickListFooter(m)

	AddTitle(m, p.Title, p.Usage, p.BurdenAccountName)

	AddPickListTable(m, p.PickItems, I18n.T("pdf.orderedGoods"))

	buf, err := m.Output()
	if err != nil {
		return []byte(""), err
	}

	return buf.Bytes(), nil
}

func AddPickListHeader(m pdf.Maroto, customer BillingCustomer, orderNumber int64, orderDate string) {

	m.RegisterHeader(func() {
		m.Row(20, func() {
			addLetterhead(m)
		})

		//spacing
		m.Row(3, func() { m.Col(12, func() {}) })

		m.Row(12, func() {
			m.Col(5, func() {
				m.Text(I18n.T("pdf.orderNumber", "number", fmt.Sprintf("%06d", orderNumber)), props.Text{
					Size:        10,
					Top:         5,
					Align:       consts.Left,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
			})
			m.ColSpace(2)
			m.Col(5, func() {
				m.Text(I18n.T("pdf.orderedBy"), props.Text{
					Size:        10,
					Align:       consts.Right,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
				m.Text(fmt.Sprintf("%s %s", customer.Firstname, customer.Lastname), props.Text{
					Size:        10,
					Top:         4,
					Align:       consts.Right,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
				if customer.Organisation != "" {
					m.Text(customer.Organisation, props.Text{
						Size:        10,
						Top:         8,
						Align:       consts.Right,
						Extrapolate: false,
						Color:       darkGrayColor,
					})
				}
			})
		})
		m.Row(8, func() {
			m.Col(5, func() {
				m.Text(I18n.T("pdf.orderedOn"), props.Text{
					Size:        10,
					Align:       consts.Left,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
			})
			m.ColSpace(2)
			m.Col(5, func() {
				m.Text(orderDate, props.Text{
					Size:        10,
					Top:         0,
					Align:       consts.Right,
					Extrapolate: false,
					Color:       darkGrayColor,
				})
			})
		})

		//spacing
		m.Row(5, func() { m.Col(12, func() {}) })
	})
}

func AddPickListFooter(m pdf.Maroto) {
	m.RegisterFooter(func() {
		m.Row(10, func() {
			m.Col(12, func() {
				m.Text(footerLine(), props.Text{
					Top:   3,
					Style: consts.BoldItalic,
					Size:  8,
					Align: consts.Center,
					Color: blueColor,
				})
				m.Text(Branding.Get().Website, props.Text{
					Top:   6,
					Style: consts.BoldItalic,
					Size:  8,
					Align: consts.Center,
					Color: redColor,
				})
			})
		})

	})
}

func AddPickListTable(m pdf.Maroto, pickItems [][]string, title string) {
	m.SetBackgroundColor(blueColor)

	AddTableTopBar(m, title)

	m.SetBackgroundColor(whiteColor)

	grid := []uint{2, 4, 3, 1, 2}
	m.TableList(getPickListTableHeader(), pickItems, props.TableList{
		HeaderProp: props.TableListContent{
			Size:      10,
			GridSizes: grid,
		},
		ContentProp: props.TableListContent{
			Size:      9,
			GridSizes: grid,
		},
		Align:                consts.Left,
		AlternatedBackground: &grayColor,
		HeaderContentSpace:   2,
		Line:                 true,
	})
}

func getPickListTableHeader() []string {
	return []string{I18n.T("pdf.column.itemNumber"), I18n.T("pdf.column.item"), I18n.T("pdf.column.variant"), I18n.T("pdf.column.ordered"), I18n.T("pdf.column.issued")}
}

func getDarkGrayColor() color.Color {
	return color.Color{
		Red:   0,
		Green: 0,
		Blue:  50,
	}
}

func getGrayColor() color.Color {
	return color.Color{
		Red:   220,
		Green: 220,
		Blue:  220,
	}
}

func brandColor(hex string) color.Color {
	r, g, b := Branding.RGB(hex)
	return color.Color{Red: r, Green: g, Blue: b}
}
