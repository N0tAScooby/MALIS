package userservice_v1_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	service "github.com/N0tAScooby/MALIS/api/user/v1/service"
	sqlcmodels "github.com/N0tAScooby/MALIS/sqlc/postgresql"
)

func q(s string) string { return regexp.QuoteMeta(s) }

var identityCols = []string{"oidc_subject", "profileid", "email", "linked_profileid", "created_at", "updated_at"}
var profileCols = []string{"profileid", "organisation", "firstname", "lastname", "role", "telephone", "isblocked"}

func TestAnonymizeUserWithLinkedLegacyProfile(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	now := time.Now()

	mock.ExpectBegin()
	mock.ExpectQuery(q("FROM oidc_identity WHERE profileid=$1")).WithArgs(10).
		WillReturnRows(sqlmock.NewRows(identityCols).AddRow("sub-10", 10, "New@Example.org", 3, now, now))

	// own profile
	mock.ExpectQuery(q("SELECT seu.email FROM supertokens_emailpassword_users")).WithArgs(10).
		WillReturnRows(sqlmock.NewRows([]string{"email"}))
	mock.ExpectExec(q("UPDATE supertokens_emailpassword_users")).WithArgs(10).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(q("UPDATE profile SET firstname=$1, lastname=$2")).WithArgs("Gelöschter", "Nutzer", 10).WillReturnResult(sqlmock.NewResult(0, 1))

	// linked old SuperTokens profile of the same person
	mock.ExpectQuery(q("SELECT seu.email FROM supertokens_emailpassword_users")).WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"email"}).AddRow("old@example.org"))
	mock.ExpectExec(q("UPDATE supertokens_emailpassword_users")).WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(q("UPDATE profile SET firstname=$1, lastname=$2")).WithArgs("Gelöschter", "Nutzer", 3).WillReturnResult(sqlmock.NewResult(0, 1))

	// login unlinked, mails emptied (deduplicated, lower-cased)
	mock.ExpectExec(q("DELETE FROM oidc_identity WHERE profileid=$1")).WithArgs(10).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(q("UPDATE email_queue SET sentto='geloescht'")).WithArgs("new@example.org").WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(q("UPDATE email_queue SET sentto='geloescht'")).WithArgs("old@example.org").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	if err := service.AnonymizeUser(db, sqlcmodels.New(db), 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAnonymizeUserRollsBackOnError(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(q("FROM oidc_identity WHERE profileid=$1")).
		WillReturnRows(sqlmock.NewRows(identityCols))
	mock.ExpectQuery(q("SELECT seu.email")).WillReturnRows(sqlmock.NewRows([]string{"email"}))
	mock.ExpectExec(q("UPDATE supertokens_emailpassword_users")).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(q("UPDATE profile SET")).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()

	if err := service.AnonymizeUser(db, sqlcmodels.New(db), 5); err == nil {
		t.Fatal("expected an error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func expectOwnProfile(mock sqlmock.Sqlmock, role string, blocked bool) {
	now := time.Now()
	mock.ExpectQuery(q("FROM oidc_identity WHERE oidc_subject=$1")).WithArgs("me").
		WillReturnRows(sqlmock.NewRows(identityCols).AddRow("me", 7, nil, nil, now, now))
	mock.ExpectQuery(q("FROM profile a WHERE a.profileid=$1")).WithArgs(7).
		WillReturnRows(sqlmock.NewRows(profileCols).AddRow(7, "Org", "F", "L", role, nil, blocked))
}

func TestDeleteOwnAccountRefusesLastAdmin(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	expectOwnProfile(mock, "admin", false)
	mock.ExpectBegin()
	mock.ExpectQuery(q("SELECT count(*) FROM profile")).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectRollback()

	err := service.DeleteOwnAccount(db, sqlcmodels.New(db), "me")
	if !errors.Is(err, service.ErrLastAdmin) {
		t.Fatalf("got %v, want ErrLastAdmin", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func expectAnonymizeProfile7(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(q("FROM oidc_identity WHERE profileid=$1")).WithArgs(7).
		WillReturnRows(sqlmock.NewRows(identityCols).AddRow("me", 7, nil, nil, time.Now(), time.Now()))
	mock.ExpectQuery(q("SELECT seu.email")).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"email"}))
	mock.ExpectExec(q("UPDATE supertokens_emailpassword_users")).WithArgs(7).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(q("UPDATE profile SET")).WithArgs("Gelöschter", "Nutzer", 7).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(q("DELETE FROM oidc_identity")).WithArgs(7).WillReturnResult(sqlmock.NewResult(0, 1))
}

func TestDeleteOwnAccountAdminWithOtherAdmins(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	expectOwnProfile(mock, "hausel", false)
	mock.ExpectBegin()
	mock.ExpectQuery(q("SELECT count(*) FROM profile")).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	expectAnonymizeProfile7(mock)
	mock.ExpectCommit()

	if err := service.DeleteOwnAccount(db, sqlcmodels.New(db), "me"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteOwnAccountPlainUserSkipsAdminCount(t *testing.T) {
	for _, blocked := range []bool{false, true} {
		db, mock, _ := sqlmock.New()

		expectOwnProfile(mock, "user", blocked)
		mock.ExpectBegin()
		expectAnonymizeProfile7(mock)
		mock.ExpectCommit()

		if err := service.DeleteOwnAccount(db, sqlcmodels.New(db), "me"); err != nil {
			t.Fatalf("blocked=%v: unexpected error: %v", blocked, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("blocked=%v: %v", blocked, err)
		}
		db.Close()
	}
}
