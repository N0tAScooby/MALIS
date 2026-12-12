package itemservice_v1

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/ioutil"
	"time"

	"slices"

	authservice_v1 "github.com/N0tAScooby/MALIS/api/auth/v1/service"
	globals_roles "github.com/N0tAScooby/MALIS/globals"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	pdfgenerator "github.com/N0tAScooby/MALIS/utils/PDFGenerator"
)

var ErrItemAlreadyExists error = errors.New("item exists already")

func GetItem(DBQueries *sqlcmodels.Queries, ItemID int32) (sqlcmodels.GetItemByIDRow, error) {
	item, err := DBQueries.GetItemByID(context.Background(), ItemID)
	if err != nil {
		return item, err
	}

	return item, nil
}

func GetItems(DBQueries *sqlcmodels.Queries) ([]sqlcmodels.GetItemsRow, error) {
	items, err := DBQueries.GetItems(context.Background())
	if err != nil {
		return items, err
	}

	return items, nil
}

func GetDeletedItems(DBQueries *sqlcmodels.Queries) ([]sqlcmodels.GetDeletedItemsRow, error) {
	items, err := DBQueries.GetDeletedItems(context.Background())
	if err != nil {
		return items, err
	}
	return items, nil
}

func GetInventoryPrintout(DBQueries *sqlcmodels.Queries, oidcSubject string) (string, error) {

	profile, err := authservice_v1.GetProfile(DBQueries, oidcSubject)
	if err != nil {
		return "", err
	}

	//check role
	var category int32
	if slices.Contains(globals_roles.AdminRoles, profile.Role) {
		category = 1 // Medical Items
	} else if slices.Contains(globals_roles.ClothesRoles, profile.Role) {
		category = 2 // Clothes
	}

	items, err := DBQueries.GetItemsWithCategory(context.Background(), category)
	if err != nil {
		return "", err
	}

	var inventoryItems [][]string
	for _, row := range items {
		inventoryItems = append(inventoryItems, []string{
			row.ManufacturerID,
			row.Name,
			row.Unitsize,
			fmt.Sprint(row.Amount),
		})
	}

	inventoryStruct := pdfgenerator.InventoryPrintout{
		Title: fmt.Sprintf("Inventur vom %s", time.Now().Format("02_01_2006")),
		Admin: pdfgenerator.BillingCustomer{
			Organisation: profile.Organisation,
			Firstname:    profile.Firstname,
			Lastname:     profile.Lastname,
		},
		PrintoutDate:   time.Now().Format("02.01.2006"),
		InventoryItems: inventoryItems,
	}

	pdf, err := inventoryStruct.ReturnInventoryPrintoutPDFBytes()
	if err != nil {
		return "", err
	}

	f, err := ioutil.TempFile("./Inventurausdrucke", fmt.Sprintf("Inventur-%s.pdf", inventoryStruct.PrintoutDate))
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := f.Write(pdf); err != nil {
		return "", err
	}
	if err := f.Sync(); err != nil {
		return "", err
	}

	filepath := f.Name()

	return filepath, nil
}

func CreateItem(DBQueries *sqlcmodels.Queries, params sqlcmodels.CreateItemParams) (int32, error) {

	//check if item exists
	_, err := DBQueries.GetItemByManufacturerID(context.Background(), params.ManufacturerID)
	// if err is nil item exists already
	if err == nil {
		return 0, ErrItemAlreadyExists
	} else if err != sql.ErrNoRows {
		// if there is any error apart from no rows (item does not exists) we need to handle it
		return 0, err
	}

	itemid, err := DBQueries.CreateItem(context.Background(), params)
	if err != nil {
		return itemid, err
	}
	return itemid, nil
}

func GetItemByManufacturerID(DBQueries *sqlcmodels.Queries, manufacturer_id string) (sqlcmodels.GetItemByManufacturerIDRow, error) {
	item, err := DBQueries.GetItemByManufacturerID(context.Background(), manufacturer_id)
	if err != nil {
		return sqlcmodels.GetItemByManufacturerIDRow{}, err
	}
	return item, nil
}

func UpdateItem(DBQueries *sqlcmodels.Queries, params sqlcmodels.UpdateItemParams) error {
	err := DBQueries.UpdateItem(context.Background(), params)
	if err != nil {
		return err
	}
	return nil
}

func UpdateAvailableStatus(DBQueries *sqlcmodels.Queries, params sqlcmodels.UpdateAvailableStatusParams) error {
	err := DBQueries.UpdateAvailableStatus(context.Background(), params)
	if err != nil {
		return err
	}
	return nil
}

func UpdateItemAmount(DBQueries *sqlcmodels.Queries, params sqlcmodels.UpdateAmountParams) error {
	err := DBQueries.UpdateAmount(context.Background(), params)
	if err != nil {
		return err
	}
	return nil
}

func SoftDeleteItem(DBQueries *sqlcmodels.Queries, itemid int32) error {
	err := DBQueries.SoftDeleteItem(context.Background(), itemid)
	if err != nil {
		return err
	}
	return nil
}

func UndoSoftDeleteItem(DBQueries *sqlcmodels.Queries, params sqlcmodels.UndoSoftDeleteItemParams) error {
	err := DBQueries.UndoSoftDeleteItem(context.Background(), params)
	if err != nil {
		return err
	}
	return nil
}

func UpdateWantedAmount(DBQueries *sqlcmodels.Queries, params sqlcmodels.UpdateWantedAmountParams) error {
	err := DBQueries.UpdateWantedAmount(context.Background(), params)
	if err != nil {
		return err
	}
	return nil
}

func DeleteItemByID(DBQueries *sqlcmodels.Queries, itemid int32) error {
	err := DBQueries.DeleteItemById(context.Background(), itemid)
	if err != nil {
		return err
	}
	return nil
}
