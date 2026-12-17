package item_v1

import (
	"encoding/json"
	"fmt"
	"github.com/N0tAScooby/MALIS/utils/I18n"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/N0tAScooby/MALIS/utils/Branding"
	"github.com/N0tAScooby/MALIS/utils/EnvManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	num "github.com/N0tAScooby/MALIS/utils/Num"
	OIDC "github.com/N0tAScooby/MALIS/utils/OIDC"

	service "github.com/N0tAScooby/MALIS/api/item/v1/service"

	"github.com/N0tAScooby/MALIS/docs"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"
	"github.com/go-chi/chi/v5"
)

var appConf = EnvManager.AppConfig()
var logger = Logger.NewLogger(appConf.Server.LogLevel)

// GetItem godoc
// @Summary Retrieves item based on given ID
// @Security AuthCookie with token
// @Produce json
// @Tags Items
// @Param id path integer true "Item ID"
// @Success 200 {object} sqlcmodels.GetItemByIDRow
// @Failure 500
// @Router /api/v1/item/{id} [get]
func GetItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	// fetch the url parameter `"ItemID"` from the request of a matching
	// routing pattern.
	id := chi.URLParam(r, "ItemID")
	ItemID, err := num.Parse(id)
	print(ItemID)
	if err != nil {
		logger.Error().Msgf("GetItem() requested with invalid ItemID: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	item, err := service.GetItem(db.DBQueries, ItemID)
	if err != nil {
		logger.Error().Msgf("Error getting item with id: %v : %v \n", ItemID, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// marshal to json and send
	json, err := json.Marshal(item)
	if err != nil {
		logger.Error().Msgf("Failed to marhsal item %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(json))
	w.WriteHeader(http.StatusOK)

}

// GetItems godoc
// @Summary Retrieves all Items
// @Security AuthCookie with token
// @Produce json
// @Tags Items
// @Success 200 {object} []sqlcmodels.GetItemsRow
// @Failure 500
// @Router /api/v1/items/ [get]
func GetItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	items, err := service.GetItems(db.DBQueries)
	if err != nil {
		logger.Error().Msgf("Error getting Items: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	json, err := json.Marshal(items)
	if err != nil {
		logger.Error().Msgf("Error Marshalling Items: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(json))
	w.WriteHeader(http.StatusOK)
}

// GetInventoryPrintout godoc
// @Summary Generates and returns the inventory printout
// @Tags ItemsAdmin
// @Success 200
// @Failure 500
// @Router /api/v1/items/inventoryprintout/ [get]
func GetInventoryPrintout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	userID := OIDC.SubjectFromContext(r.Context())

	path, err := service.GetInventoryPrintout(db.DBQueries, userID)
	if err != nil {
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
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s_%s_%s\"", Branding.Get().FileNamePrefix(), I18n.FileName("filename.inventory"), time.Now().Format("2006-01-02")))
	w.Header().Set("Content-type", "application/pdf")
	if _, err := io.Copy(w, f); err != nil {
		logger.Error().Msgf("attaching pdf to response failed: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}

// GetDeletedItems godoc
// @Summary Retrieves all soft deleted Items
// @Produce json
// @Tags ItemsAdmin
// @Success 200 {object} []sqlcmodels.GetDeletedItemsRow
// @Failure 500
// @Router /api/v1/items/deleted/ [get]
func GetDeletedItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	items, err := service.GetDeletedItems(db.DBQueries)
	if err != nil {
		logger.Error().Msgf("Error getting deleted Items: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json, err := json.Marshal(items)
	if err != nil {
		logger.Error().Msgf("Error Marshalling deleted Items: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(json))
	w.WriteHeader(http.StatusOK)
}

// CreateItem godoc
// @Summary Creates a new item and sets it to available for ordering depending on input
// @Security AuthCookie with token
// @Accepts json
// @Tags ItemsAdmin
// @Param AddItem body sqlcmodels.CreateItemParams true "Params for Item Creation"
// @Success 200 {integer} itemid
// @Failure 500
// @Router /api/v1/items/ [post]
func CreateItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params sqlcmodels.CreateItemParams
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to create item: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if !(params.Category == 1 || params.Category == 2) {
		logger.Error().Msg("Failed to create item must be category 1 or 2\n")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("no_allowed_category"))
		return
	}

	itemid, err := service.CreateItem(db.DBQueries, params)
	if err != nil {

		if err == service.ErrItemAlreadyExists {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("item_exists"))
			return
		}

		logger.Error().Msgf("Failed to create item: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Write([]byte(fmt.Sprintf("%v", itemid)))
	w.WriteHeader(http.StatusOK)
}

// UpdateItem godoc
// @Summary Updates an Item
// @Security AuthCookie with token
// @Accepts json
// @Produce json
// @Tags ItemsAdmin
// @Param AddItem body sqlcmodels.UpdateItemParams true "Params for Item Update"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/items/ [put]
func UpdateItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params sqlcmodels.UpdateItemParams
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to update item: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err := service.UpdateItem(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Failed to update item: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// UpdateItemAvailability godoc
// @Summary Updates the availability of an Item
// @Security AuthCookie with token
// @Accepts json
// @Produce json
// @Tags ItemsAdmin
// @Param AddItem body sqlcmodels.UpdateAvailableStatusParams true "Params for availability Update"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/item/availability/ [put]
func UpdateAvailableStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params sqlcmodels.UpdateAvailableStatusParams
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to update item: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err := service.UpdateAvailableStatus(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Failed to update item: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// UpdateItemAmount godoc
// @Summary Updates the Amount of an Item
// @Security AuthCookie with token
// @Accepts json
// @Produce json
// @Tags ItemsAdmin
// @Param AddItem body sqlcmodels.UpdateAmountParams true "Params for Amount Change by Admin"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/item/amount/ [put]
func UpdateAmount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params sqlcmodels.UpdateAmountParams
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to update item amount: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err := service.UpdateItemAmount(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Failed to update item amount: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// SoftDeleteItem godoc
// @Summary Soft Deletes an item
// @Security AuthCookie with token
// @Accepts json
// @Produce json
// @Tags ItemsAdmin
// @Param AddItem body docs.SoftDeleteItem true "Params for SoftDelete"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/item/softdelete/ [put]
func SoftDeleteItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params docs.SoftDeleteItem
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to soft delete item: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := service.SoftDeleteItem(db.DBQueries, params.ItemID)
	if err != nil {
		logger.Error().Msgf("Failed to soft delete item: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// UndoSoftDeleteItem godoc
// @Summary Undoes an Item soft delete
// @Security AuthCookie with token
// @Accepts json
// @Produce json
// @Tags ItemsAdmin
// @Param AddItem body sqlcmodels.UndoSoftDeleteItemParams true "Params for SoftDelete undo"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/item/undosoftdelete/ [put]
func UndoSoftDeleteItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params sqlcmodels.UndoSoftDeleteItemParams
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to undo soft delete item: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err := service.UndoSoftDeleteItem(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Failed to undo soft delete item: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// UpdateWantedAmount godoc
// @Summary Updates the Amount that is wanted in stock at all times
// @Security AuthCookie with token
// @Accepts json
// @Produce json
// @Tags ItemsAdmin
// @Param AddItem body sqlcmodels.UpdateWantedAmountParams true "Params for Wanted Amount Change by Admin"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/item/wantedamount/ [put]
func UpdateWantedAmount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	var params sqlcmodels.UpdateWantedAmountParams
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	if err := decoder.Decode(&params); err != nil {
		logger.Error().Msgf("Failed to update item wantedamount: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := service.UpdateWantedAmount(db.DBQueries, params)
	if err != nil {
		logger.Error().Msgf("Failed to update item wantedamount: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// DeleteItem godoc
// @Summary Let's Admin Delete an Item
// @Security AuthCookie with token
// @Tags ItemsAdmin
// @Param id path int true "itemid"
// @Success 200
// @Failure 400
// @Failure 500
// @Router /api/v1/item/{itemid} [delete]
func DeleteItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	// fetch the url parameter  from the request of a matching
	// routing pattern.
	id := chi.URLParam(r, "itemid")
	itemid, err := num.Parse(id)
	if err != nil {
		logger.Error().Msgf("Failed to delete item: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = service.DeleteItemByID(db.DBQueries, itemid)
	if err != nil {
		logger.Error().Msgf("Failed to delete item: %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
