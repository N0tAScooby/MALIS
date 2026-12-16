package purchase_v1

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/N0tAScooby/MALIS/utils/I18n"
	"io"
	"net/http"
	"os"
	"strconv"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	"github.com/N0tAScooby/MALIS/utils/Branding"
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	"github.com/N0tAScooby/MALIS/utils/MailingService"
	num "github.com/N0tAScooby/MALIS/utils/Num"
	OIDC "github.com/N0tAScooby/MALIS/utils/OIDC"
	pdfgenerator "github.com/N0tAScooby/MALIS/utils/PDFGenerator"
	"github.com/go-chi/chi/v5"
	"gopkg.in/guregu/null.v4"

	service "github.com/N0tAScooby/MALIS/api/purchase/v1/service"
	"github.com/badoux/checkmail"

	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"
)

var appConf = EnvManager.AppConfig()
var logger = Logger.NewLogger(appConf.Server.LogLevel)

// CreatePurchase godoc
// @Summary Creates a new purchase
// @Security AuthCookie with token
// @Accepts json
// @Tags Purchase
// @Param CreatePurchase body service.Data true "Params for Purchase Creation"
// @Success 200 {integer} purchaseid
// @Failure 500
// @Router /api/v1/purchases/ [post]
func CreatePurchase(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params service.Data
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to create purchase: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	userID := OIDC.SubjectFromContext(r.Context())
	billingEmail := OIDC.EmailFromContext(r.Context())

	orderid, err := service.CreatePurchase(db.SQLDB, db.DBQueries, params, userID, billingEmail)
	if err != nil {
		if err == service.ErrNoItemsPurchased {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("no_items_in_order"))
			return
		} else if err == service.ErrItemNotAvailableForOrder {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("item_not_for_order"))
			return
		} else if err == service.ErrCantMixCategories {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("cant_mix_categories"))
			return
		}
		logger.Error().Msgf("Failed to create purchase: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Write([]byte(fmt.Sprintf("%v", orderid)))
	w.WriteHeader(http.StatusOK)
}

// MarkOrderOpen godoc
// @Summary Opens an Order
// @Security AuthCookie with token
// @Produces json
// @Tags Purchase-Admin
// @Success 200
// @Failure 500
// @Router /api/v1/purchase/open/{orderid} [get]
func MarkOrderOpen(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	orderid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = service.MarkOrderOpen(db.DBQueries, orderid)
	if err != nil {
		logger.Error().Msg(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// MarkOrderClosed godoc
// @Summary Closes an Order
// @Security AuthCookie with token
// @Produces json
// @Tags Purchase-Admin
// @Success 200
// @Failure 500
// @Router /api/v1/purchase/close/{orderid} [get]
func MarkOrderClosed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	orderid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = service.MarkOrderClosed(db.DBQueries, orderid)
	if err != nil {
		logger.Error().Msg(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// DeletePurchasedItem godoc
// @Summary Deletes a purchased item from an order
// @Security AuthCookie with token
// @Produces json
// @Tags Purchase-Admin
// @Success 200
// @Failure 500
// @Router /api/v1/purchase/{orderid}/item/{itemid} [delete]
func DeletePurchasedItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	orderid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	id = chi.URLParam(r, "itemid")
	itemid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = service.DeletePurchasedItem(db.DBQueries, sqlcmodels.DeletePurchasedItemParams{
		Orderid: orderid,
		Itemid:  itemid,
	})
	if err != nil {
		if err == service.ErrCantDelete {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("cant_delete"))
			return
		}
		if err == service.ErrOrderClosed {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("order_closed"))
			return
		}

		logger.Error().Msg(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// GetPurchases godoc
// @Summary Gets All Purchases
// @Security AuthCookie with token
// @Produces json
// @Tags Purchase-Admin
// @Success 200 {object} []sqlcmodels.GetOrdersRow
// @Failure 500
// @Router /api/v1/purchases/ [get]
func GetPurchases(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	purchases, err := service.GetPurchases(db.DBQueries)
	if err != nil {
		logger.Error().Msgf("Error getting All Purchases: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(purchases)
	if err != nil {
		logger.Error().Msgf("Error Marshalling All Purchases: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetAllUserPurchases godoc
// @Summary Gets All Purchases for a specific user. It will override the sent userid if the request is not made by an admin
// @Security AuthCookie with token
// @Produces json
// @Tags Purchase
// @Success 200 {object} []sqlcmodels.GetAllUserOrdersRow
// @Failure 500
// @Router /api/v1/purchase/{id} [get]
func GetAllUserPurchases(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	profileId, err := strconv.Atoi(id)
	if err != nil {
		logger.Error().Msgf("GetAllUserPurchases() with invalid path param failed: %v\n", err)
		return
	}

	userID := OIDC.SubjectFromContext(r.Context())

	purchases, err := service.GetUserPurchases(db.DBQueries, int64(profileId), userID)
	if err != nil {
		logger.Error().Msgf("Failed to get all Orders for user with id %v: %v\n", profileId, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(purchases)
	if err != nil {
		logger.Error().Msgf("Error Marshalling All Purchases for user with id %v: %v\n", profileId, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetUserPurchasesByCompleted godoc
// @Summary Gets All Purchases for a User filtering for closed or not closed. It will override the sent userid if the request is not made by an admin
// @Security AuthCookie with token
// @Produces json
// @Tags Purchase
// @Success 200 {object} []sqlcmodels.GetUserOrdersByClosedRow
// @Failure 500
// @Failure 401
// @Router /api/v1/purchases/user/{id}/{closed} [get]
func GetUserPurchasesByClosed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	userid, err := strconv.Atoi(id)
	if err != nil {
		logger.Error().Msgf("GetClosedUserPurchases() with invalid path param failed: %v\n", err)
		return
	}

	c := chi.URLParam(r, "closed")
	closed, err := strconv.ParseBool(c)
	if err != nil {
		logger.Error().Msgf("GetClosedUserPurchases() with invalid path param failed: %v\n", err)
		return
	}

	params := sqlcmodels.GetUserOrdersByClosedParams{
		Profileid: null.IntFrom(int64(userid)),
		Isclosed:  closed,
	}

	userID := OIDC.SubjectFromContext(r.Context())

	purchases, err := service.GetUserOrdersByClosed(db.DBQueries, params, userID)
	if err != nil {
		logger.Error().Msgf("Error getting All completed Purchases for user with id %v: %v\n", userid, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	json, err := json.Marshal(purchases)
	if err != nil {
		logger.Error().Msgf("Error Marshalling All completed Purchases for user with id %v: %v\n", userid, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// GetPurchasedItems godoc
// @Summary Gets All purchased Items for an Order. It will override the sent orerid if the request is not made by an admin and the order does not belong to a user
// @Security AuthCookie with token
// @Produces json
// @Tags Purchase
// @Success 200 {object} []sqlcmodels.GetUserOrdersByClosedRow
// @Failure 403
// @Failure 500
// @Router /api/v1/purchase/items/{id}/ [get]
func GetPurchasedItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	orderid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("GetPurchaseditems() with invalid path param failed: %v\n", err)
		return
	}

	userID := OIDC.SubjectFromContext(r.Context())

	items, err_code, err := service.GetPurchasedItems(db.DBQueries, orderid, userID)
	if err != nil || err_code != 0 {
		switch err_code {
		case -1:
			logger.Error().Msgf("%v", err)
			w.WriteHeader(http.StatusInternalServerError)
		case 1:
			logger.Error().Msgf("invalid cookie: %v", err)
			w.WriteHeader(http.StatusBadRequest)
		case 2:
			logger.Warn().Msg("User tried accessing other users order")
			w.WriteHeader(http.StatusForbidden)
		}
	}

	json, err := json.Marshal(items)
	if err != nil {
		logger.Error().Msgf("Error Marshalling ordered items with orderid %v: %v\n", orderid, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))
}

// UpdatePurchasedItemAmount godoc
// @Summary Let's a User update the purchased amount
// @Security AuthCookie with token
// @Accepts json
// @Tags Purchase
// @Param itemid path int true "Id of item to be deleted"
// @Param amount path int true "Amount to be deleted"
// @Success 200
// @Failure 403
// @Failure 500
// @Router /api/v1/purchase/{orderid}/item/{itemid}/{amount} [put]
func UpdatePurchasedItemAmount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "itemid")
	itemId, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param failed: %v\n", err)
		return
	}
	id = chi.URLParam(r, "amount")
	newAmount, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param failed: %v\n", err)
		return
	}
	id = chi.URLParam(r, "orderid")
	orderId, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("with invalid path param failed: %v\n", err)
		return
	}

	closed, err := service.CheckIfOrderIsClosed(db.DBQueries, orderId)
	if err != nil {
		if err == sql.ErrNoRows {
			logger.Error().Msgf("Error getting Order Status: %v\n", err)
			w.WriteHeader(http.StatusBadRequest)
		}
		logger.Error().Msgf("Error getting Order Status: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
	}
	if closed {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("order_closed"))
		return
	}

	oidcSubject := OIDC.SubjectFromContext(r.Context())

	params := service.UpdatePurchasedAmountStruct{
		OrderId:   orderId,
		ItemId:    itemId,
		NewAmount: newAmount,
	}
	err = service.UpdatePurchasedAmount(db.DBQueries, params, oidcSubject)
	if err != nil {
		if err == service.ErrUserDoesNotOwnOrder {
			w.WriteHeader(http.StatusForbidden)
		}
		logger.Error().Msgf("Failed to update purchased amount: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
	} else {
		logger.Info().Msgf("succesfully updated amount of item %v in order %v to %v", itemId, orderId, newAmount)
	}
}

// UpdateHandoutItemsPrice godoc
// @Summary Updates the Price for a Handedoutitem across all handouts by the order. It knows the order from the gived handoutid. It will return an error if the order has been closed to prevent altering the order after the bill has been created.
// @Security AuthCookie with token
// @Produces json
// @Tags Handouts
// @Param UpdateHandoutItemsPrice body sqlcmodels.UpdateHandoutItemPriceParams true "Params for Price Update"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/purchase/item/price/ [put]
func UpdateHandoutItemPrice(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params sqlcmodels.UpdateHandoutItemPriceParams
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to update handedoutitem price: %v\n", err)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := service.UpdateHandoutItemPrice(db.SQLDB, db.DBQueries, params)
	if err != nil {
		if err == service.ErrOrderClosed {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("order_closed"))
			return
		}

		logger.Error().Msgf("Failed to update handedoutitem price: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
}

// MailBillingRequest is the body of POST /purchase/bill/mail/{orderid}. The
// customer data travels in the body so it never appears in URLs/request logs.
type MailBillingRequest struct {
	Firstname    string `json:"firstname"`
	Lastname     string `json:"lastname"`
	Organisation string `json:"organisation"`
	Mailaddress  string `json:"mailaddress"`
}

// MailBillingPDF godoc
// @Summary Mails the Billing Slip PDF.
// @Security AuthCookie with token
// @Tags Purchase-Admin
// @Accept json
// @Param orderid path int true "orderid"
// @Param body body MailBillingRequest true "Invoice recipient"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/purchase/bill/mail/{orderid} [post]
func MailBillingPDF(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	handoutid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var req MailBillingRequest
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error().Msgf("MailBillingPDF: invalid body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	firstname, lastname, organisation, mailaddress := req.Firstname, req.Lastname, req.Organisation, req.Mailaddress

	err = checkmail.ValidateFormat(mailaddress)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		logger.Info().Msg("Invalid mail")
		w.Write([]byte("invalid_mail"))
		return
	}

	logger.Info().Msg("Validated mail")

	customer := pdfgenerator.BillingCustomer{
		Organisation: organisation,
		Firstname:    firstname,
		Lastname:     lastname,
	}

	path, _, err := service.GetBillingPDF(db.DBQueries, handoutid, customer)
	if err != nil {
		if err == service.ErrOrderNotFulfilled {
			logger.Error().Msg(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("order_unfulfilled"))
			return
		} else if err == service.ErrItemsNotPriced {
			logger.Error().Msg(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("items_missing_price"))
			return
		}
		logger.Error().Msgf("getting Invoice PDF failed: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	f, err := os.Open(path) // #nosec G304 G703 -- path of a PDF the server just generated
	if err != nil {
		logger.Error().Msgf("unable to open pdf: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer f.Close()
	defer os.Remove(path)

	template := MailingService.MailTemplates.BillingMail
	html, _ := MailingService.HermesMail.GenerateHTML(template)

	plain, _ := MailingService.HermesMail.GeneratePlainText(template)

	// Read the contents of the PDF file
	pdfFileInfo, err := f.Stat()
	if err != nil {
		fmt.Println("Error getting file info:", err)
		return
	}
	pdfFileSize := pdfFileInfo.Size()
	pdfBuffer := make([]byte, pdfFileSize)
	_, err = f.Read(pdfBuffer)
	if err != nil {
		fmt.Println("Error reading PDF file:", err)
		return
	}

	// Encode the PDF content as base64
	pdfBase64 := base64.StdEncoding.EncodeToString(pdfBuffer)

	// send mail to user
	billingMail := MailingService.Mail{
		Emailtype: "BillingMail",
		Subject:   I18n.T("mail.billing.subject", "brand", Branding.Get().ShortName, "organisation", organisation),
		Admin:     null.NewInt(0, false),
		Sentto:    mailaddress,
		Html:      html,
		Plain:     plain,
		PdfB64:    null.StringFrom(pdfBase64),
	}

	billingMail.EnqueueMail(*db.DBQueries)

	w.WriteHeader(http.StatusOK)
}

// GetBillingPDF godoc
// @Summary Returns the Billing Slip PDF.
// @Security AuthCookie with token
// @Tags Purchase-Admin
// @Accept json
// @Param orderid path int true "orderid"
// @Param body body pdfgenerator.BillingCustomer true "Invoice recipient"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/purchase/bill/{orderid} [post]
func GetBillingPDF(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	handoutid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	// in the body, not the URL: names must not end up in request logs
	var customer pdfgenerator.BillingCustomer
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(&customer); err != nil {
		logger.Error().Msgf("GetBillingPDF: invalid body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	path, invoiceNumber, err := service.GetBillingPDF(db.DBQueries, handoutid, customer)
	if err != nil {
		if err == service.ErrOrderNotFulfilled {
			logger.Error().Msg(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("order_unfulfilled"))
			return
		} else if err == service.ErrItemsNotPriced {
			logger.Error().Msg(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("items_missing_price"))
			return
		}
		logger.Error().Msgf("getting Invoice PDF failed: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	f, err := os.Open(path) // #nosec G304 G703 -- path of a PDF the server just generated
	if err != nil {
		logger.Error().Msgf("unable to open pdf: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer f.Close()
	defer os.Remove(path)

	//Set header
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s_%s_%06d\"", Branding.Get().FileNamePrefix(), I18n.FileName("filename.invoice"), invoiceNumber))
	w.Header().Set("Content-type", "application/pdf")
	if _, err := io.Copy(w, f); err != nil {
		logger.Error().Msgf("attaching pdf to response failed: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

}

// GetPickListPDF godoc
// @Summary Returns the pick-list ("Sammelliste") PDF for an order.
// @Security AuthCookie with token
// @Tags Purchase-Admin
// @Param orderid path int true "orderid"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/purchase/picklist/{orderid} [get]
func GetPickListPDF(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	orderid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	path, err := service.GetPickListPDF(db.DBQueries, orderid)
	if err != nil {
		logger.Error().Msgf("getting pick-list PDF failed: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	f, err := os.Open(path) // #nosec G304 G703 -- path of a PDF the server just generated
	if err != nil {
		logger.Error().Msgf("unable to open pdf: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer f.Close()
	defer os.Remove(path)

	//Set header
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s_%s_%06d\"", Branding.Get().FileNamePrefix(), I18n.FileName("filename.pickList"), orderid))
	w.Header().Set("Content-type", "application/pdf")
	if _, err := io.Copy(w, f); err != nil {
		logger.Error().Msgf("attaching pdf to response failed: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

}

type Test struct {
	Items []sqlcmodels.AddPurchasedItemToOrderParams `json:"items"`
}

// AddItemsToOrder godoc
// @Summary Appends items to an existing order
// @Security AuthCookie with token
// @Produces json
// @Tags Purchase-Admin
// @Param AddItemsToOrder body []sqlcmodels.AddPurchasedItemToOrderParams true "Params for adding item to order"
// @Success 200
// @Failure 500
// @Router /api/v1/purchase/{orderid}/items/add [put]
func AddItemsToOrder(w http.ResponseWriter, r *http.Request) {
	var params Test

	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	orderid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	//check if order is closed
	closed, err := service.CheckIfOrderIsClosed(db.DBQueries, orderid)
	if err != nil {
		if err == sql.ErrNoRows {
			logger.Error().Msgf("Error getting Order Status: %v\n", err)
			w.WriteHeader(http.StatusBadRequest)
		}
		logger.Error().Msgf("Error getting Order Status: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
	}
	if closed {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("order_closed"))
		return
	}

	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to add items: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = service.AddItemsToOrder(db.SQLDB, db.DBQueries, params.Items)
	if err != nil {
		if err == service.ErrItemAlreadyExists {
			logger.Error().Msgf("item already exists: %v\n", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		logger.Error().Msgf("Failed to add items: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// GetOrderUsage godoc
// @Summary Get the usage title of an order
// @Security AuthCookie with token
// @Produces json
// @Tags Purchase-Admin
// @Success 200
// @Failure 500
// @Router /api/v1/purchase/{orderid}/usage [get]
func GetOrderUsage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	orderid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	usage, err := service.GetOrderUsage(db.DBQueries, orderid)
	if err != nil {
		logger.Error().Msgf("error getting order usage: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(usage)
	if err != nil {
		logger.Error().Msgf("Error Marshalling orderid usage %v: %v\n", orderid, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(json))

}

// UpdateOrderUsage godoc
// @Summary Update usage title of an order
// @Security AuthCookie with token
// @Produces json
// @Tags Purchase-Admin
// @Param UpdateOrderUsage body sqlcmodels.UpdateOrderUsageParams true "Params for Usage Update"
// @Success 200
// @Failure 500
// @Router /api/v1/purchase/{orderid}/usage [put]
func UpdateOrderUsage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	id := chi.URLParam(r, "id")
	orderid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("invalid path param: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var params sqlcmodels.UpdateOrderUsageParams
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to update usage: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	params.Orderid = orderid

	logger.Info().Msgf("%v", orderid)
	logger.Info().Msgf("%v, %v", params.Orderid, params.Usage)

	err = service.UpdateOrderUsage(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Error updating order usage: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
