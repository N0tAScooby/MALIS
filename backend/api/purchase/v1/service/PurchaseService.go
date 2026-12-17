package purchaseservice_v1

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/N0tAScooby/MALIS/utils/I18n"
	"io/ioutil"
	"math"

	authservice_v1 "github.com/N0tAScooby/MALIS/api/auth/v1/service"
	globals_roles "github.com/N0tAScooby/MALIS/globals"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	"github.com/N0tAScooby/MALIS/utils/MailingService"
	num "github.com/N0tAScooby/MALIS/utils/Num"
	pdfgenerator "github.com/N0tAScooby/MALIS/utils/PDFGenerator"
	"github.com/matcornic/hermes/v2"
	"gopkg.in/guregu/null.v4"
	"slices"
)

var ErrItemAlreadyExists = errors.New("item is already in purchase")
var ErrOrderNotFulfilled = errors.New("can't generate Bill for unfulfilled order")
var ErrItemsNotPriced = errors.New("can't generate Bill for order without prices for items")
var ErrOrderClosed = errors.New("can't generate Bill for closed order")
var ErrItemNotinOrder = errors.New("item is not ordered")
var ErrUserDoesNotOwnOrder = errors.New("user does not own this order")
var ErrItemNotAvailableForOrder = errors.New("item not available for order")
var ErrNoItemsPurchased = errors.New("order has no purchased items")
var ErrCantDelete = errors.New("cant delete this item it has been handed out")
var ErrCantMixCategories = errors.New("cant mix categories in purchases")

// -----------Structs for Purchase Creation ---------------

type Data struct {
	Comment         string `json:"comment"`
	Usage           string `json:"usage"`
	Items           []Item `json:"items"`
	BurdenAccountID int32  `json:"burden_account_id"`
	Category        int32  `json:"category"`
}

type Item struct {
	ID       int32 `json:"id"`
	Amount   int32 `json:"amount"`
	Category int32 `json:"category"`
}

// -----------Structs for Purchase Creation ---------------

func CreatePurchase(S *sql.DB, Q *sqlcmodels.Queries, params Data, oidcSubject, billingEmail string) (int32, error) {

	if len(params.Items) == 0 {
		return 0, ErrNoItemsPurchased
	}

	profileId, err := authservice_v1.GetProfileID(Q, oidcSubject)
	if err != nil {
		return -1, err
	}

	mailTable := make([][]hermes.Entry, 0)

	tx, err := S.Begin()
	if err != nil {
		return -1, err
	}
	defer tx.Rollback()

	qtx := Q.WithTx(tx)
	// Create Order in Purchase Table
	orderparams := sqlcmodels.CreateOrderParams{
		Comment:         null.StringFrom(params.Comment),
		Usage:           null.StringFrom(params.Usage),
		Profileid:       null.IntFrom(int64(profileId)),
		BurdenAccountID: null.IntFrom(int64(params.BurdenAccountID)),
		Category:        params.Category,
	}

	// use qtx to create order with transaction
	orderid, err := qtx.CreateOrder(context.Background(), orderparams)
	if err != nil {
		return -1, err
	}

	// Batch fill the purchaseditems table
	purchaseditemsparams := sqlcmodels.FillPurchasedItemsParams{}
	// for loop
	for _, item := range params.Items {
		if item.Category != params.Category {
			return -1, ErrCantMixCategories
		}

		//check if item is set to be available for order
		itemInfo, err := qtx.GetItemInfoForPurchaseCreation(context.Background(), item.ID)
		if err != nil {
			return -1, err
		}
		if !itemInfo.Available {
			return -1, ErrItemNotAvailableForOrder
		}

		mailTable = append(mailTable, []hermes.Entry{
			{Key: I18n.T("mail.column.item"), Value: itemInfo.Name},
			{Key: I18n.T("mail.column.variant"), Value: itemInfo.Unitsize},
			{Key: I18n.T("mail.column.amount"), Value: fmt.Sprintf("%d", item.Amount)},
		})

		purchaseditemsparams = sqlcmodels.FillPurchasedItemsParams{
			Itemid:  item.ID,
			Orderid: orderid,
			Amount:  item.Amount,
		}
		err = qtx.FillPurchasedItems(context.Background(), purchaseditemsparams)
		if err != nil {
			return -1, err
		}
	}
	err = tx.Commit()
	if err != nil {
		return -1, err
	}

	userInfoEmail := billingEmail

	template := MailingService.MailTemplates.OrderReceivedMail
	template.Body.Table.Data = mailTable
	html, _ := MailingService.HermesMail.GenerateHTML(template)

	plain, _ := MailingService.HermesMail.GeneratePlainText(template)

	// send mail to user
	orderMail := MailingService.Mail{
		Emailtype: "OrderReceipt",
		Subject:   I18n.T("mail.order.subject", "usage", params.Usage),
		Admin:     null.NewInt(0, false),
		Sentto:    userInfoEmail,
		Html:      html,
		Plain:     plain,
		PdfB64:    null.NewString("", false),
	}

	orderMail.EnqueueMail(*Q)

	// send mails to admin
	var adminMails []null.String
	if params.Category == 1 {
		adminMails, err = Q.GetMedicalAdminMails(context.Background())
	} else if params.Category == 2 {
		adminMails, err = Q.GetClothesAdminMails(context.Background())
	}
	if err == nil {
		for _, mail := range adminMails {
			if userInfoEmail != mail.ValueOrZero() { //no need to send admin admin mail if he orders it
				orderMail.Sentto = mail.ValueOrZero()
				orderMail.EnqueueMail(*Q)

			}
		}
	}
	return orderid, nil
}

func AddItemsToOrder(S *sql.DB, Q *sqlcmodels.Queries, params []sqlcmodels.AddPurchasedItemToOrderParams) error {

	tx, err := S.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	qtx := Q.WithTx(tx)

	for _, item := range params {
		// check if item exists in order already
		_, err := qtx.GetPurchasedItem(context.Background(), sqlcmodels.GetPurchasedItemParams{
			Orderid: item.Orderid,
			Itemid:  item.Itemid,
		})
		if err == nil {
			return ErrItemAlreadyExists
		}
	}

	for _, item := range params {
		err = qtx.AddPurchasedItemToOrder(context.Background(), item)
		if err != nil {
			return err
		}
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

func MarkOrderClosed(Q *sqlcmodels.Queries, orderid int32) error {
	return Q.MarkOrderClosed(context.Background(), orderid)
}

func DeletePurchasedItem(Q *sqlcmodels.Queries, params sqlcmodels.DeletePurchasedItemParams) error {
	isClosed, err := Q.GetOrderClosedStatus(context.Background(), int32(params.Orderid))
	if err != nil {
		return err
	}
	if isClosed {
		return ErrOrderClosed
	}

	items, err := Q.GetHandedoutItemsByOrderId(context.Background(), null.IntFrom(int64(params.Orderid)))
	if err != nil {
		return ErrCantDelete
	}

	for _, item := range items {
		if item.Itemid == params.Itemid {
			return ErrCantDelete
		}
	}

	err = Q.DeletePurchasedItem(context.Background(), params)
	if err != nil {
		return err
	}

	return nil
}

func MarkOrderOpen(Q *sqlcmodels.Queries, orderid int32) error {
	return Q.MarkOrderOpen(context.Background(), orderid)
}

func GetPurchases(Q *sqlcmodels.Queries) ([]sqlcmodels.GetOrdersRow, error) {
	purchases, err := Q.GetOrders(context.Background())
	if err != nil {
		return purchases, err
	}

	return purchases, nil
}

func GetUserPurchases(Q *sqlcmodels.Queries, Profileid int64, oidcSubject string) ([]sqlcmodels.GetAllUserOrdersRow, error) {

	profile, linked, err := authservice_v1.GetProfileWithLink(Q, oidcSubject)
	if err != nil {
		return nil, err
	}

	// standard users always search their own account (plus the linked old
	// profile so merged history shows up); admins search the requested id.
	var queryParams sqlcmodels.GetAllUserOrdersParams
	if profile.Role != globals_roles.USER {
		queryParams = sqlcmodels.GetAllUserOrdersParams{
			Profileid:   null.IntFrom(Profileid),
			Profileid_2: null.Int{},
		}
	} else {
		queryParams = sqlcmodels.GetAllUserOrdersParams{
			Profileid:   null.IntFrom(int64(profile.Profileid)),
			Profileid_2: linked,
		}
	}

	purchases, err := Q.GetAllUserOrders(context.Background(), queryParams)
	if err != nil {
		return purchases, err
	}
	return purchases, nil

}

func GetUserOrdersByClosed(Q *sqlcmodels.Queries, params sqlcmodels.GetUserOrdersByClosedParams, oidcSubject string) ([]sqlcmodels.GetUserOrdersByClosedRow, error) {
	profile, linked, err := authservice_v1.GetProfileWithLink(Q, oidcSubject)
	if err != nil {
		return nil, err
	}

	// standard users always search their own account (plus the linked old
	// profile so merged history shows up); admins keep the requested id.
	if profile.Role == globals_roles.USER {
		params.Profileid = null.IntFrom(int64(profile.Profileid))
		params.Profileid_2 = linked
	} else {
		params.Profileid_2 = null.Int{}
	}

	purchases, err := Q.GetUserOrdersByClosed(context.Background(), params)
	if err != nil {
		return nil, err
	}

	return purchases, nil
}

func GetPurchasedItems(Q *sqlcmodels.Queries, orderid int32, oidcSubject string) ([]sqlcmodels.GetPurchasedItemsRow, int8, error) {
	/*
		Error Codes:

			-1 internal server error while getting from db
			2 user tried accession order that he doesn't own
	*/

	orderProfileId, err := Q.GetProfileIdForOrder(context.Background(), orderid)
	if err != nil {
		return nil, -1, err
	}

	profile, linked, err := authservice_v1.GetProfileWithLink(Q, oidcSubject)
	if err != nil {
		return nil, -1, err
	}
	if profile.Role == globals_roles.USER {
		orderOwner := num.FromColumn(orderProfileId.ValueOrZero())
		linkedMatch := linked.Valid && num.FromColumn(linked.Int64) == orderOwner
		if profile.Profileid != orderOwner && !linkedMatch {
			return nil, -2, nil
		}
	}

	purchaseditems, err := Q.GetPurchasedItems(context.Background(), orderid)
	if err != nil {
		return nil, -1, err
	}
	return purchaseditems, 0, nil
}

type UpdatePurchasedAmountStruct struct {
	OrderId   int32
	ItemId    int32
	NewAmount int32
}

func UpdatePurchasedAmount(Q *sqlcmodels.Queries, p UpdatePurchasedAmountStruct, oidcSubject string) error {

	profile, linked, err := authservice_v1.GetProfileWithLink(Q, oidcSubject)
	if err != nil {
		return err
	}

	// not admin user
	if !slices.Contains(globals_roles.AdminRoles, profile.Role) {
		profileIdOfOrder, err := Q.GetProfileIdForOrder(context.Background(), p.OrderId)
		if err != nil {
			return err
		}
		orderOwner := num.FromColumn(profileIdOfOrder.ValueOrZero())
		linkedMatch := linked.Valid && num.FromColumn(linked.Int64) == orderOwner
		if orderOwner != profile.Profileid && !linkedMatch {
			return ErrUserDoesNotOwnOrder
		}
	}

	err = Q.UpdatePurchasedItemAmount(context.Background(), sqlcmodels.UpdatePurchasedItemAmountParams{
		Amount:  p.NewAmount,
		Orderid: p.OrderId,
		Itemid:  p.ItemId,
	})
	if err != nil {
		return err
	}

	return nil
}

func GetBillingPDF(Q *sqlcmodels.Queries, orderid int32, customer pdfgenerator.BillingCustomer) (string, int64, error) {
	/*
	* Check if there are unfulfilled items in the order and if there are abort
	* Check if every item has the respective cost
	* Create Bill PDF
	* Close the Order
	 */

	unfulfilledItems, err := Q.GetUnfulfilledItemsCountForOrder(context.Background(), orderid)
	if err != nil && err != sql.ErrNoRows {
		return "", 0, err
	}
	if unfulfilledItems > 0 {
		return "", 0, ErrOrderNotFulfilled
	}

	unpricedItems, err := Q.GetCountOfItemsWithoutPriceForOrder(context.Background(), orderid)
	if err != nil && err != sql.ErrNoRows {
		return "", 0, err
	}
	if unpricedItems > 0 {
		return "", 0, ErrItemsNotPriced
	}

	billingData, err := createBillingDataStruct(Q, orderid, customer)
	if err != nil {
		return "", 0, err
	}

	pdf, err := billingData.ReturnBillingPDFBytes()
	if err != nil {
		return "", 0, err
	}

	f, err := ioutil.TempFile("./Rechnungen", fmt.Sprintf("Rechnung-%06d.pdf", billingData.InvoiceNumber))
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	if _, err := f.Write(pdf); err != nil {
		return "", 0, err
	}
	if err := f.Sync(); err != nil {
		return "", 0, err
	}

	err = Q.MarkOrderClosed(context.Background(), orderid)
	if err != nil {
		return "", 0, err
	}
	filepath := f.Name()

	return filepath, billingData.InvoiceNumber, nil

}

func CheckIfOrderIsClosed(Q *sqlcmodels.Queries, orderid int32) (bool, error) {
	return Q.GetOrderClosedStatus(context.Background(), orderid)
}

// GetPickListPDF builds a "Sammelliste" picking list PDF for an order. Unlike
// GetBillingPDF there is no fulfillment/price gate — the list is just the
// ordered items + amounts with a blank "Mitgenommen" column, so it works at
// any order state for someone walking through storage.
func GetPickListPDF(Q *sqlcmodels.Queries, orderid int32) (string, error) {
	order, err := Q.GetOrderById(context.Background(), orderid)
	if err != nil {
		return "", err
	}

	purchaseditems, err := Q.GetPurchasedItems(context.Background(), orderid)
	if err != nil {
		return "", err
	}

	var pickItems [][]string
	for _, row := range purchaseditems {
		pickItems = append(pickItems, []string{
			row.ManufacturerID,
			row.Name,
			row.Unitsize,
			fmt.Sprint(row.Amount),
			"",
		})
	}

	if order.BurdenAccountID.Valid {
		_, err := Q.GetBurdenAccountByID(context.Background(), num.FromColumn(order.BurdenAccountID.ValueOrZero()))
		if err != nil {
			return "", err
		}
	}

	pickList := pdfgenerator.PickListData{
		Title: I18n.T("pdf.pickList.title"),
		Customer: pdfgenerator.BillingCustomer{
			Organisation: order.Organisation,
			Firstname:    order.Firstname,
			Lastname:     order.Lastname,
		},
		OrderNumber:       int64(orderid),
		OrderDate:         I18n.Date(order.Date),
		Usage:             order.Usage.ValueOrZero(),
		BurdenAccountName: "",
		PickItems:         pickItems,
	}

	pdfBytes, err := pickList.ReturnPickListPDFBytes()
	if err != nil {
		return "", err
	}

	f, err := ioutil.TempFile("./Rechnungen", fmt.Sprintf("Sammelliste-%06d.pdf", orderid))
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := f.Write(pdfBytes); err != nil {
		return "", err
	}
	if err := f.Sync(); err != nil {
		return "", err
	}

	return f.Name(), nil
}

func GetOrderUsage(Q *sqlcmodels.Queries, orderid int32) (null.String, error) {
	return Q.GetOrderUsage(context.Background(), orderid)
}

func UpdateOrderUsage(Q *sqlcmodels.Queries, params sqlcmodels.UpdateOrderUsageParams) error {
	return Q.UpdateOrderUsage(context.Background(), params)
}

func UpdateHandoutItemPrice(S *sql.DB, Q *sqlcmodels.Queries, params sqlcmodels.UpdateHandoutItemPriceParams) error {
	tx, err := S.Begin()
	if err != nil {
		return err
	}

	qtx := Q.WithTx(tx)

	isClosed, err := qtx.GetOrderClosedStatus(context.Background(), int32(params.Orderid))
	if err != nil {
		return err
	}
	if isClosed {
		return ErrOrderClosed
	}

	err = qtx.UpdateHandoutItemPrice(context.Background(), params)
	if err != nil {
		return err
	}

	// A confirmed price becomes the item's new default. A cleared price must not
	// wipe the last known one.
	if params.Price.Valid {
		err = qtx.SetItemPrice(context.Background(), sqlcmodels.SetItemPriceParams{
			Price:  params.Price,
			Itemid: params.Itemid,
		})
		if err != nil {
			return err
		}
	}

	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return err
	}

	return nil
}

//---------------------------------------------------------------

/*Fetches the data from DB and creates the struct needed to generate a billing pdf*/
func createBillingDataStruct(Q *sqlcmodels.Queries, orderid int32, customer pdfgenerator.BillingCustomer) (pdfgenerator.BillingData, error) {

	order, err := Q.GetOrderById(context.Background(), orderid)
	if err != nil {
		return pdfgenerator.BillingData{}, err
	}

	handout, err := Q.GetBillingSlipData(context.Background(), orderid)
	if err != nil {
		return pdfgenerator.BillingData{}, err
	}

	handedoutitems, err := Q.GetBillingSlipItems(context.Background(), orderid)
	if err != nil {
		return pdfgenerator.BillingData{}, err
	}

	var orderedItems [][]string
	var totalCents int64 // Total amount in smallest currency units (cents)
	for _, row := range handedoutitems {
		priceCents := int64(math.Round(row.PricePerUnit.ValueOrZero() * 100))
		amount := int64(row.Amount)
		itemTotalCents := priceCents * amount

		orderedItems = append(orderedItems, []string{
			row.ManufacturerID,
			row.Name,
			row.Unitsize,
			fmt.Sprint(row.Amount),
			money(priceCents),
			money(itemTotalCents),
		})

		totalCents += itemTotalCents
	}

	var burdenAccount sqlcmodels.BurdenAccount
	burdenAccount.Name = I18n.T("pdf.costCentreMissing") // in case we don't have one this will display in the Bill
	if order.BurdenAccountID.Valid {
		burdenAccount, err = Q.GetBurdenAccountByID(context.Background(), num.FromColumn(order.BurdenAccountID.ValueOrZero()))
		if err != nil {
			return pdfgenerator.BillingData{}, err
		}
	}

	return pdfgenerator.BillingData{
		Title:             I18n.T("pdf.invoice.title"),
		Customer:          pdfgenerator.BillingCustomer{Organisation: customer.Organisation, Firstname: customer.Firstname, Lastname: customer.Lastname},
		Admin:             pdfgenerator.BillingCustomer{Firstname: handout.Firstname, Lastname: handout.Lastname, Organisation: handout.Organisation},
		OrderDate:         I18n.Date(handout.Purchasedate.ValueOrZero()),
		HandoutDate:       I18n.Date(handout.Handoutdate),
		OrderedItems:      orderedItems,
		Total:             money(totalCents),
		InvoiceNumber:     int64(orderid),
		Usage:             order.Usage.ValueOrZero(),
		BurdenAccountName: burdenAccount.Name,
	}, nil
}

// money formats an amount in cents for the billing PDF.
func money(cents int64) string {
	return I18n.T("pdf.money", "amount", fmt.Sprintf("%.2f", float64(cents)/100))
}
