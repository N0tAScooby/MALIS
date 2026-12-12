package handoutservice_v1_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	service "github.com/N0tAScooby/MALIS/api/handout/v1/service"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
	"gopkg.in/guregu/null.v4"
)

var itemCols = []string{"name", "manufacturer_id", "deliverer", "amount", "unitsize", "wantedamount", "isavailablefororder", "category", "price", "price_updated_at"}

func itemRow(amount int) *sqlmock.Rows {
	return sqlmock.NewRows(itemCols).AddRow("Handschuhe", "M-1", "Lieferant", amount, "Stk", 0, true, 1, nil, nil)
}

func q(s string) string { return regexp.QuoteMeta(s) }

func TestCreateHandoutWithoutItemsIsRefused(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	_, _, err := service.CreateHandout(db, sqlcmodels.New(db), service.HandoutStruct{}, 1)
	if !errors.Is(err, service.ErrNoItemsInHandout) {
		t.Fatalf("got %v, want ErrNoItemsInHandout", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateHandoutDecreasesStock(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(q("FROM item WHERE itemid=$1")).WithArgs(7).WillReturnRows(itemRow(10))
	mock.ExpectQuery(q("INSERT INTO handout(")).WillReturnRows(sqlmock.NewRows([]string{"handoutid"}).AddRow(42))
	mock.ExpectExec(q("INSERT INTO handoutitem(")).WithArgs(7, 42, 3).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(q("UPDATE item SET amount=amount - $1")).WithArgs(3, 7).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	id, shortages, err := service.CreateHandout(db, sqlcmodels.New(db), service.HandoutStruct{
		Customerid: 2,
		Orderid:    null.IntFrom(5),
		Items:      []service.P_Item{{Itemid: 7, Amount: 3}},
	}, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 42 || len(shortages) != 0 {
		t.Fatalf("got id=%d shortages=%v", id, shortages)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateHandoutRefusesShortageWithoutForce(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(q("FROM item WHERE itemid=$1")).WithArgs(7).WillReturnRows(itemRow(1))
	mock.ExpectRollback()

	_, shortages, err := service.CreateHandout(db, sqlcmodels.New(db), service.HandoutStruct{
		Customerid: 2,
		Items:      []service.P_Item{{Itemid: 7, Amount: 3}},
	}, 1)
	if !errors.Is(err, service.ErrNotEnoughItemsInStorage) {
		t.Fatalf("got %v, want ErrNotEnoughItemsInStorage", err)
	}
	if len(shortages) != 1 || shortages[0].Requested != 3 || shortages[0].InStorage != 1 {
		t.Fatalf("unexpected shortages: %+v", shortages)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateHandoutForceClampsStock(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(q("FROM item WHERE itemid=$1")).WithArgs(7).WillReturnRows(itemRow(1))
	mock.ExpectQuery(q("INSERT INTO handout(")).WillReturnRows(sqlmock.NewRows([]string{"handoutid"}).AddRow(43))
	mock.ExpectExec(q("INSERT INTO handoutitem(")).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(q("UPDATE item SET amount=")).WithArgs(0, 7).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	_, shortages, err := service.CreateHandout(db, sqlcmodels.New(db), service.HandoutStruct{
		Customerid: 2,
		Force:      true,
		Items:      []service.P_Item{{Itemid: 7, Amount: 3}},
	}, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(shortages) != 1 {
		t.Fatalf("expected the clamped shortage to be reported, got %+v", shortages)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// --- GetHandout ownership ---------------------------------------------------

var identityCols = []string{"oidc_subject", "profileid", "email", "linked_profileid", "created_at", "updated_at"}
var profileCols = []string{"profileid", "organisation", "firstname", "lastname", "role", "telephone", "isblocked"}
var handoutCols = []string{"handoutid", "admin_user_firstname", "admin_user_lastname", "customer_firstname", "customer_lastname", "customer_organisation", "orderdate", "order_comment", "expirationcleanup", "handout_comment", "handoutdate"}

func expectProfile(mock sqlmock.Sqlmock, profileID int, linked any, role string) {
	now := time.Now()
	mock.ExpectQuery(q("FROM oidc_identity WHERE oidc_subject=$1")).
		WillReturnRows(sqlmock.NewRows(identityCols).AddRow("sub", profileID, "u@example.org", linked, now, now))
	mock.ExpectQuery(q("FROM profile a WHERE a.profileid=$1")).
		WillReturnRows(sqlmock.NewRows(profileCols).AddRow(profileID, "Org", "F", "L", role, nil, false))
}

func expectHandoutBody(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(q("FROM handout as h")).
		WillReturnRows(sqlmock.NewRows(handoutCols).AddRow(1, "A", "A", "C", "C", "Org", nil, nil, false, nil, time.Now()))
	mock.ExpectQuery(q("FROM handoutitem")).WillReturnRows(sqlmock.NewRows([]string{"x"}))
}

func TestGetHandoutForeignHandoutIsDenied(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	expectProfile(mock, 2, nil, "user")
	mock.ExpectQuery(q("SELECT profileidcustomer FROM handout")).WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"profileidcustomer"}).AddRow(99))

	_, err := service.GetHandout(sqlcmodels.New(db), 1, "sub")
	if !errors.Is(err, service.ErrIllegalAccess) {
		t.Fatalf("got %v, want ErrIllegalAccess", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetHandoutOwnAndLinkedHandoutsAreAllowed(t *testing.T) {
	for name, tc := range map[string]struct {
		customer int
		linked   any
	}{
		"own":    {2, nil},
		"linked": {50, 50},
	} {
		t.Run(name, func(t *testing.T) {
			db, mock, _ := sqlmock.New()
			defer db.Close()

			expectProfile(mock, 2, tc.linked, "user")
			mock.ExpectQuery(q("SELECT profileidcustomer FROM handout")).
				WillReturnRows(sqlmock.NewRows([]string{"profileidcustomer"}).AddRow(tc.customer))
			expectHandoutBody(mock)

			if _, err := service.GetHandout(sqlcmodels.New(db), 1, "sub"); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestGetHandoutStaffSeesEverything(t *testing.T) {
	for _, role := range []string{"admin", "hausel", "klamottenmeister"} {
		db, mock, _ := sqlmock.New()

		expectProfile(mock, 1, nil, role)
		expectHandoutBody(mock) // no ownership query for staff

		if _, err := service.GetHandout(sqlcmodels.New(db), 1, "sub"); err != nil {
			t.Fatalf("%s: unexpected error: %v", role, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("%s: %v", role, err)
		}
		db.Close()
	}
}
