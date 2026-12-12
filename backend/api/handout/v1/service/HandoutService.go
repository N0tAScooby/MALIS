package handoutservice_v1

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	authservice_v1 "github.com/N0tAScooby/MALIS/api/auth/v1/service"
	globals_roles "github.com/N0tAScooby/MALIS/globals"
	num "github.com/N0tAScooby/MALIS/utils/Num"
	"github.com/lib/pq"

	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"

	"gopkg.in/guregu/null.v4"
)

var ErrIllegalAccess = errors.New("user tried accessing order they haven't made")
var ErrOrderClosed = errors.New("can't generate Bill for closed order")
var ErrNoItemsInHandout = errors.New("no items in handout")
var ErrNotEnoughItemsInStorage = errors.New("you can not hand out more items than there are in storage")

// -----------Structs for Handout Creation ---------------

type HandoutStruct struct {
	Customerid        int64    `json:"customerid"`
	Orderid           null.Int `json:"orderid"`
	Expirationcleanup bool     `json:"expirationcleanup"`
	Comment           string   `json:"comment"`
	Items             []P_Item `json:"items"`
	// Force = "book anyway": clamp overdrawn items' stock to 0 instead of
	// refusing the whole handout. The shortages that were clamped are returned
	// to the caller for display.
	Force bool `json:"force"`
}

type P_Item struct {
	Itemid int32 `json:"itemid"`
	Amount int32 `json:"amount"`
}

// Shortage describes an item the handout asked for more of than is in storage.
// Returned with ErrNotEnoughItemsInStorage so the frontend can list exactly
// which items are "not in stock" before the admin decides to book anyway.
type Shortage struct {
	Itemid    int32  `json:"itemid"`
	Name      string `json:"name"`
	Requested int32  `json:"requested"`
	InStorage int32  `json:"in_storage"`
}

// -----------Structs for Handout Creation ---------------

func CreateHandout(S *sql.DB, Q *sqlcmodels.Queries, params HandoutStruct, AdminId int64) (int32, []Shortage, error) {
	/*
		Steps:
		* pre-check stock per item; refuse (with the list of short items) unless
		  Force is set
		* use returned handoutid for next step
		* batch fill the handedoutitems table (records the requested amount)
		* decrease stock — clamp overdrawn items to 0 when Force is set
		* set purchase to closed if all handedoutamount = ordered amount otherwise don't set to completed
	*/

	if len(params.Items) == 0 {
		return 0, nil, ErrNoItemsInHandout
	}

	tx, err := S.Begin()
	if err != nil {
		return 0, nil, fmt.Errorf("failed to start db transaction at create handout: %v", err)
	}

	defer tx.Rollback()

	// use qtx to create order with transaction
	qtx := Q.WithTx(tx)

	// Pre-check stock before creating the handout row, so a refused attempt
	// leaves nothing behind. Read each item's current amount + name in-tx.
	shortages := make([]Shortage, 0)
	itemStock := make(map[int32]int32, len(params.Items))
	for _, item := range params.Items {
		row, err := qtx.GetItemByID(context.Background(), item.Itemid)
		if err != nil {
			return 0, nil, fmt.Errorf("failed to look up item %d: %v", item.Itemid, err)
		}
		itemStock[item.Itemid] = row.Amount
		if item.Amount > row.Amount {
			shortages = append(shortages, Shortage{
				Itemid:    item.Itemid,
				Name:      row.Name,
				Requested: item.Amount,
				InStorage: row.Amount,
			})
		}
	}

	if len(shortages) > 0 && !params.Force {
		// Refuse — no handout row created; deferred Rollback cleans up the tx.
		return 0, shortages, ErrNotEnoughItemsInStorage
	}

	// Create Handout
	handoutid, err := qtx.CreateHandout(context.Background(), sqlcmodels.CreateHandoutParams{
		Profileidadmin:    null.IntFrom(AdminId),
		Profileidcustomer: null.IntFrom(params.Customerid),
		Orderid:           params.Orderid,
		Expirationcleanup: params.Expirationcleanup,
		Comment:           null.StringFrom(params.Comment),
	})
	if err != nil {
		return handoutid, shortages, fmt.Errorf("failed to create handout: %v", err)
	}

	// Batch fill the handoutitems table and adjust stock.
	handoutitemsparams := sqlcmodels.FillHandoutItemsParams{}

	// for loop
	for _, item := range params.Items {

		// step one in for loop
		handoutitemsparams = sqlcmodels.FillHandoutItemsParams{
			Itemid:    item.Itemid,
			Handoutid: handoutid,
			Amount:    item.Amount,
		}
		err = qtx.FillHandoutItems(context.Background(), handoutitemsparams)
		if err != nil {
			return handoutid, shortages, fmt.Errorf("%v", err)
		}

		// Overdrawn items: when Force is set, clamp stock to 0 instead of
		// decreasing (which would violate the amount >= 0 CHECK). Otherwise
		// decrease normally; the CHECK is still the hard guard against races.
		if params.Force && item.Amount > itemStock[item.Itemid] {
			err = qtx.UpdateAmount(context.Background(), sqlcmodels.UpdateAmountParams{
				Amount: 0,
				Itemid: item.Itemid,
			})
		} else {
			err = qtx.DecreaseItemAmount(context.Background(), sqlcmodels.DecreaseItemAmountParams{
				Amount: item.Amount,
				Itemid: item.Itemid,
			})
		}
		if err != nil {
			var e *pq.Error
			if errors.As(err, &e) && e.Code == pq.ErrorCode("23514") {
				// Race: stock dropped between the pre-check and the decrease.
				// When forcing, clamp to 0; otherwise refuse.
				if params.Force {
					if clampErr := qtx.UpdateAmount(context.Background(), sqlcmodels.UpdateAmountParams{
						Amount: 0,
						Itemid: item.Itemid,
					}); clampErr != nil {
						return handoutid, shortages, fmt.Errorf("%v", clampErr)
					}
					continue
				}
				return handoutid, shortages, ErrNotEnoughItemsInStorage
			}
			return handoutid, shortages, fmt.Errorf("%v", err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return handoutid, shortages, fmt.Errorf("failed to commit transaction at handout creation: %v", err)
	}

	return handoutid, shortages, nil
}

// Struct for returning Handout

type Handout struct {
	Handout sqlcmodels.GetHandoutRow
	Items   []sqlcmodels.GetHandedoutItemsRow
}

// ------------------------
// GetHandout returns a handout with its items. Users with the plain "user" role
// may only read handouts addressed to them (or to their linked old profile);
// staff roles may read every handout.
func GetHandout(Q *sqlcmodels.Queries, handoutid int32, oidcSubject string) (Handout, error) {
	profile, linked, err := authservice_v1.GetProfileWithLink(Q, oidcSubject)
	if err != nil {
		return Handout{}, err
	}
	if profile.Role == globals_roles.USER {
		customer, err := Q.GetHandoutCustomerID(context.Background(), handoutid)
		if err != nil {
			return Handout{}, err
		}
		ownerMatch := customer.Valid && customer.Int64 == int64(profile.Profileid)
		linkedMatch := customer.Valid && linked.Valid && customer.Int64 == linked.Int64
		if !ownerMatch && !linkedMatch {
			return Handout{}, ErrIllegalAccess
		}
	}

	getHandout, err := Q.GetHandout(context.Background(), handoutid)
	if err != nil {
		return Handout{}, err
	}
	items, err := Q.GetHandedoutItems(context.Background(), handoutid)
	if err != nil {
		return Handout{}, err
	}

	return Handout{
		Handout: getHandout,
		Items:   items,
	}, nil

}

func GetHandoutsPaginated(Q *sqlcmodels.Queries, params sqlcmodels.GetHandoutsPaginatedParams) ([]sqlcmodels.GetHandoutsPaginatedRow, error) {
	handouts, err := Q.GetHandoutsPaginated(context.Background(), params)
	if err != nil {
		return handouts, fmt.Errorf("failed to get paginated Handouts (all): %v", err)
	}

	return handouts, nil
}

func GetFirstHandouts(Q *sqlcmodels.Queries) ([]sqlcmodels.GetFirstHandoutsRow, error) {
	handouts, err := Q.GetFirstHandouts(context.Background())
	if err != nil {
		return handouts, fmt.Errorf("failed to get all Handouts: %v", err)
	}

	return handouts, nil
}

func GetUserHandoutsPaginated(Q *sqlcmodels.Queries, params sqlcmodels.GetUserHandoutsPaginatedParams, oidcSubject string) ([]sqlcmodels.GetUserHandoutsPaginatedRow, error) {
	// resolve role + linked profile via the OIDC identity

	profile, linked, err := authservice_v1.GetProfileWithLink(Q, oidcSubject)
	if err != nil {
		return nil, err
	}

	if profile.Role == globals_roles.USER {
		params.Profileidcustomer = null.IntFrom(int64(profile.Profileid))
		params.Profileidcustomer_2 = linked
	} else {
		params.Profileidcustomer_2 = null.Int{}
	}

	handouts, err := Q.GetUserHandoutsPaginated(context.Background(), params)
	if err != nil {
		return handouts, fmt.Errorf("failed to get paginated User Handouts")
	}
	return handouts, nil
}

func GetFirstUserHandouts(Q *sqlcmodels.Queries, userid int64, oidcSubject string) ([]sqlcmodels.GetFirstUserHandoutsRow, error) {

	profile, linked, err := authservice_v1.GetProfileWithLink(Q, oidcSubject)
	if err != nil {
		return nil, err
	}
	// a non-admin may only get handouts that reference his order (plus the
	// linked old profile so merged history shows up)
	var queryParams sqlcmodels.GetFirstUserHandoutsParams
	if profile.Role == globals_roles.USER {
		queryParams = sqlcmodels.GetFirstUserHandoutsParams{
			Profileidcustomer:   null.IntFrom(int64(profile.Profileid)),
			Profileidcustomer_2: linked,
		}
	} else {
		queryParams = sqlcmodels.GetFirstUserHandoutsParams{
			Profileidcustomer:   null.IntFrom(userid),
			Profileidcustomer_2: null.Int{},
		}
	}

	handouts, err := Q.GetFirstUserHandouts(context.Background(), queryParams)
	if err != nil {
		return handouts, err
	}
	return handouts, nil

}

func GetAdminHandoutsPaginated(Q *sqlcmodels.Queries, params sqlcmodels.GetAdminHandoutsPaginatedParams) ([]sqlcmodels.GetAdminHandoutsPaginatedRow, error) {

	handouts, err := Q.GetAdminHandoutsPaginated(context.Background(), params)
	if err != nil {
		return handouts, err
	}

	return handouts, nil
}

func GetExpirationCleanupsPaginated(Q *sqlcmodels.Queries, params sqlcmodels.GetExpirationCleanoutsPaginatedParams) ([]sqlcmodels.GetExpirationCleanoutsPaginatedRow, error) {
	cleanups, err := Q.GetExpirationCleanoutsPaginated(context.Background(), params)
	if err != nil {
		return cleanups, err
	}
	return cleanups, nil
}

func GetFirstAdminHandouts(Q *sqlcmodels.Queries, userid int64) ([]sqlcmodels.GetFirstAdminHandoutsRow, error) {

	handouts, err := Q.GetFirstAdminHandouts(context.Background(), null.IntFrom(userid))
	if err != nil {
		return handouts, err
	}
	return handouts, nil
}

func GetFirstExpirationCleanouts(Q *sqlcmodels.Queries) ([]sqlcmodels.GetFirstExpirationCleanoutsRow, error) {
	cleanups, err := Q.GetFirstExpirationCleanouts(context.Background())
	if err != nil {
		return cleanups, err
	}
	return cleanups, nil
}

func GetHandoutSummaryForOrder(Q *sqlcmodels.Queries, orderid int32, oidcSubject string) ([]sqlcmodels.HandoutSummaryForOrderRow, error) {

	profile, linked, err := authservice_v1.GetProfileWithLink(Q, oidcSubject)
	if err != nil {
		return nil, err
	}

	if profile.Role == globals_roles.USER {
		useridOfOrder, err := Q.GetProfileIdForOrder(context.Background(), orderid)
		if err != nil {
			return nil, err
		}

		ownerMatch := useridOfOrder.Equal(null.IntFrom(int64(profile.Profileid)))
		linkedMatch := linked.Valid && useridOfOrder.Equal(null.IntFrom(int64(linked.Int64)))
		if !ownerMatch && !linkedMatch {
			return nil, ErrIllegalAccess
		}
	}

	summary, err := Q.HandoutSummaryForOrder(context.Background(), (orderid))
	if err != nil {
		return nil, err
	}

	return summary, nil
}

func DeleteHandout(S *sql.DB, Q *sqlcmodels.Queries, handoutid int32) error {
	tx, err := S.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	qtx := Q.WithTx(tx)

	row, err := qtx.GetHandoutOrderIDAndExpirationFlag(context.Background(), handoutid)
	if err != nil {
		return err
	}

	items, err := qtx.GetHandedoutItems(context.Background(), handoutid)
	if err != nil {
		return err
	}

	for _, item := range items {
		err = qtx.IncreaseItemAmount(context.Background(), sqlcmodels.IncreaseItemAmountParams{
			Amount: item.Amount,
			Itemid: item.Itemid,
		})
		if err != nil {
			return err
		}
	}

	err = qtx.DeleteHandout(context.Background(), handoutid)
	if err != nil {
		return err

	}

	if !row.Expirationcleanup {
		// returns a count of all items in an order that haven't been fulfilled through handouts (!!plural!!) yet
		count, err := qtx.GetUnfulfilledItemsCountForOrder(context.Background(), num.FromColumn(row.Orderid.ValueOrZero()))
		if err != nil && err != sql.ErrNoRows {
			return err
		}

		// This flag will be used to check if an order has been handed out completely
		var allItemsHandedOut bool
		if count == 0 {
			allItemsHandedOut = true
		} else {
			allItemsHandedOut = false
		}

		if !allItemsHandedOut {
			err = qtx.MarkOrderOpen(context.Background(), num.FromColumn(row.Orderid.ValueOrZero()))
			if err != nil {
				return err

			}
		}
	}
	err = tx.Commit()
	if err != nil {
		return err
	}
	return nil
}

func GetHandoutsByOrder(Q *sqlcmodels.Queries, orderid int32, oidcSubject string) ([]sqlcmodels.GetHandoutsByOrderRow, error) {

	identity, err := authservice_v1.GetIdentity(Q, oidcSubject)
	if err != nil {
		return nil, err
	}
	profileId := identity.Profileid

	customerId, err := Q.GetCustomerByOrderID(context.Background(), orderid)
	if err != nil {
		return nil, err
	}

	ownerMatch := profileId == num.FromColumn(customerId.ValueOrZero())
	linkedMatch := identity.LinkedProfileid.Valid && num.FromColumn(identity.LinkedProfileid.Int64) == num.FromColumn(customerId.ValueOrZero())
	if !ownerMatch && !linkedMatch {
		return nil, ErrIllegalAccess
	}

	handouts, err := Q.GetHandoutsByOrder(context.Background(), null.IntFrom(int64(orderid)))
	if err != nil {
		return nil, err
	}

	return handouts, nil
}
