package router

import (
	"bytes"
	"database/sql/driver"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/N0tAScooby/MALIS/internal/testdb"
	db "github.com/N0tAScooby/MALIS/utils/DBConnectionManager"
	"github.com/N0tAScooby/MALIS/utils/Logger"
	OIDC "github.com/N0tAScooby/MALIS/utils/OIDC"
)

type fixtureUser struct {
	profileID int64
	role      string
	blocked   bool
}

// subjects known to the fake database. "noprofile" is authenticated at the IdP
// but has no oidc_identity row yet.
var fixtureUsers = map[string]fixtureUser{
	"admin":   {1, "admin", false},
	"user":    {2, "user", false},
	"blocked": {3, "user", true},
	"kleider": {4, "klamottenmeister", false},
	"hausel":  {5, "hausel", false},
}

func fakeDB(query string, args []driver.Value) (testdb.Result, error) {
	switch {
	case strings.Contains(query, "FROM oidc_identity WHERE oidc_subject"):
		sub, _ := args[0].(string)
		u, ok := fixtureUsers[sub]
		cols := []string{"oidc_subject", "profileid", "email", "linked_profileid", "created_at", "updated_at"}
		if !ok {
			return testdb.Result{Columns: cols}, nil // sql.ErrNoRows
		}
		now := time.Now()
		return testdb.Result{Columns: cols, Rows: [][]driver.Value{{sub, u.profileID, sub + "@example.org", nil, now, now}}}, nil

	case strings.Contains(query, "FROM profile a WHERE a.profileid"):
		id, _ := args[0].(int64)
		cols := []string{"profileid", "organisation", "firstname", "lastname", "role", "telephone", "isblocked"}
		for _, u := range fixtureUsers {
			if u.profileID == id {
				return testdb.Result{Columns: cols, Rows: [][]driver.Value{{u.profileID, "Org", "First", "Last", u.role, nil, u.blocked}}}, nil
			}
		}
		return testdb.Result{Columns: cols}, nil
	}
	// Anything past the auth layer is deliberately unmocked: the handler then
	// fails with a 4xx/5xx that is neither 401 nor 403, which proves the
	// request got through authorization.
	return testdb.Result{}, testdb.ErrUnmocked
}

func newTestRouter(t *testing.T) (http.Handler, *OIDC.Provider) {
	t.Helper()
	db.MakeDBQuueriesObject(testdb.Open(fakeDB))
	provider := &OIDC.Provider{Session: OIDC.NewSessionManager([]byte(strings.Repeat("t", 32)), false)}
	return Router("localhost", "/", provider, Logger.NewLogger(false)), provider
}

func sessionCookie(p *OIDC.Provider, subject string) *http.Cookie {
	rec := httptest.NewRecorder()
	p.Session.Mint(rec, subject, subject+"@example.org", subject, "", "")
	return rec.Result().Cookies()[0]
}

func do(h http.Handler, p *OIDC.Provider, subject, method, path string, body []byte) *httptest.ResponseRecorder {
	var r *http.Request
	if body != nil {
		r = httptest.NewRequest(method, path, bytes.NewReader(body))
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	if subject != "" {
		r.AddCookie(sessionCookie(p, subject))
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

type route struct{ method, path string }

// routes restricted to admin / hausel / klamottenmeister (clothesAndAdmins).
var staffRoutes = []route{
	{"GET", "/api/v1/items/inventoryprintout"},
	{"GET", "/api/v1/items/deleted"},
	{"PUT", "/api/v1/item/softdelete"},
	{"PUT", "/api/v1/item/undosoftdelete"},
	{"POST", "/api/v1/items"},
	{"PUT", "/api/v1/items"},
	{"PUT", "/api/v1/item/availability"},
	{"PUT", "/api/v1/item/amount"},
	{"PUT", "/api/v1/item/wantedamount"},
	{"DELETE", "/api/v1/item/1"},
	{"PUT", "/api/v1/purchase/close/1"},
	{"PUT", "/api/v1/purchase/open/1"},
	{"GET", "/api/v1/purchases"},
	{"PUT", "/api/v1/purchase/item/price"},
	{"DELETE", "/api/v1/purchase/1/item/1"},
	{"PUT", "/api/v1/purchase/1/usage"},
	{"GET", "/api/v1/purchase/1/usage"},
	{"PUT", "/api/v1/purchase/1/items/add"},
	{"POST", "/api/v1/purchase/bill/1"},
	{"GET", "/api/v1/purchase/picklist/1"},
	{"POST", "/api/v1/purchase/bill/mail/1"},
	{"GET", "/api/v1/handouts/all/2024-01-01T00:00:00.000Z/1"},
	{"GET", "/api/v1/handouts/all"},
	{"POST", "/api/v1/handouts"},
	{"GET", "/api/v1/handouts/admin/1"},
	{"GET", "/api/v1/handouts/admin/1/2024-01-01T00:00:00.000Z/1"},
	{"GET", "/api/v1/handouts/cleanups"},
	{"GET", "/api/v1/handouts/cleanups/2024-01-01T00:00:00.000Z/1"},
	{"DELETE", "/api/v1/handout/1"},
	{"GET", "/api/v1/mail/all"},
	{"GET", "/api/v1/mail/attachment/1"},
	{"POST", "/api/v1/burdenaccounts"},
	{"DELETE", "/api/v1/burdenaccounts/1"},
}

// routes restricted to admin / hausel (AdminRoles).
var adminRoutes = []route{
	{"GET", "/api/v1/admin/users"},
	{"PUT", "/api/v1/admin/user/role"},
	{"PUT", "/api/v1/admin/user/block"},
	{"DELETE", "/api/v1/admin/user/99"},
	{"GET", "/api/v1/admin/users-for-merge"},
	{"POST", "/api/v1/admin/link-user"},
	{"POST", "/api/v1/admin/unlink-user"},
}

// routes any non-blocked user with a profile may call.
var userRoutes = []route{
	{"GET", "/api/v1/users/roles/all"},
	{"GET", "/api/v1/items"},
	{"GET", "/api/v1/item/1"},
	{"GET", "/api/v1/burdenaccounts"},
	{"GET", "/api/v1/user/2"},
	{"PUT", "/api/v1/user/updateinfo"},
	{"POST", "/api/v1/purchases"},
	{"GET", "/api/v1/purchase/2"},
	{"GET", "/api/v1/purchase/items/1"},
	{"GET", "/api/v1/handouts/2"},
	{"GET", "/api/v1/handout/1"},
}

func isAuthzFailure(code int) bool {
	return code == http.StatusUnauthorized || code == http.StatusForbidden
}

func TestUnauthenticatedRequestsAreRejected(t *testing.T) {
	h, p := newTestRouter(t)
	all := append(append(append([]route{}, staffRoutes...), adminRoutes...), userRoutes...)
	all = append(all, route{"GET", "/api/v1/profile"}, route{"DELETE", "/api/v1/user/me"})
	for _, rt := range all {
		if rec := do(h, p, "", rt.method, rt.path, nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without session: got %d, want 401", rt.method, rt.path, rec.Code)
		}
	}
}

func TestPublicRoutesNeedNoSession(t *testing.T) {
	h, p := newTestRouter(t)
	if rec := do(h, p, "", "GET", "/health/alive", nil); rec.Code != http.StatusOK {
		t.Errorf("/health/alive: got %d, want 200", rec.Code)
	}
	// the login page needs the branding before there is a session
	if rec := do(h, p, "", "GET", "/api/v1/config", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"primaryColor"`) {
		t.Errorf("/api/v1/config: got %d %q, want 200 with branding", rec.Code, rec.Body.String())
	}
}

func TestSwaggerIsOffByDefault(t *testing.T) {
	h, p := newTestRouter(t)
	if rec := do(h, p, "", "GET", "/swagger/index.html", nil); rec.Code != http.StatusNotFound {
		t.Errorf("/swagger/index.html: got %d, want 404", rec.Code)
	}
}

func TestStaffRoutes(t *testing.T) {
	h, p := newTestRouter(t)
	for _, rt := range staffRoutes {
		if rec := do(h, p, "user", rt.method, rt.path, nil); rec.Code != http.StatusForbidden {
			t.Errorf("user %s %s: got %d, want 403", rt.method, rt.path, rec.Code)
		}
		if rec := do(h, p, "blocked", rt.method, rt.path, nil); rec.Code != http.StatusForbidden {
			t.Errorf("blocked %s %s: got %d, want 403", rt.method, rt.path, rec.Code)
		}
		for _, staff := range []string{"admin", "hausel", "kleider"} {
			if rec := do(h, p, staff, rt.method, rt.path, nil); isAuthzFailure(rec.Code) {
				t.Errorf("%s %s %s: got %d, want access", staff, rt.method, rt.path, rec.Code)
			}
		}
	}
}

func TestAdminRoutes(t *testing.T) {
	h, p := newTestRouter(t)
	for _, rt := range adminRoutes {
		for _, denied := range []string{"user", "blocked", "kleider"} {
			if rec := do(h, p, denied, rt.method, rt.path, nil); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s %s: got %d, want 403", denied, rt.method, rt.path, rec.Code)
			}
		}
		for _, admin := range []string{"admin", "hausel"} {
			if rec := do(h, p, admin, rt.method, rt.path, nil); isAuthzFailure(rec.Code) {
				t.Errorf("%s %s %s: got %d, want access", admin, rt.method, rt.path, rec.Code)
			}
		}
	}
}

func TestUserRoutes(t *testing.T) {
	h, p := newTestRouter(t)
	for _, rt := range userRoutes {
		if rec := do(h, p, "user", rt.method, rt.path, nil); isAuthzFailure(rec.Code) {
			t.Errorf("user %s %s: got %d, want access", rt.method, rt.path, rec.Code)
		}
		if rec := do(h, p, "blocked", rt.method, rt.path, nil); rec.Code != http.StatusForbidden {
			t.Errorf("blocked %s %s: got %d, want 403", rt.method, rt.path, rec.Code)
		}
	}
}

func TestNoProfileIsAskedToRegister(t *testing.T) {
	h, p := newTestRouter(t)
	rec := do(h, p, "noprofile", "GET", "/api/v1/items", nil)
	if rec.Code != http.StatusOK || rec.Body.String() != "no_profile" {
		t.Fatalf("got %d %q, want 200 no_profile", rec.Code, rec.Body.String())
	}
}

func TestBlockedUserMayStillDeleteOwnAccount(t *testing.T) {
	h, p := newTestRouter(t)
	if rec := do(h, p, "blocked", "DELETE", "/api/v1/user/me", nil); isAuthzFailure(rec.Code) {
		t.Fatalf("blocked user deleting own account: got %d, want access", rec.Code)
	}
}

func TestNoCORSHeaders(t *testing.T) {
	h, _ := newTestRouter(t)
	for _, method := range []string{"OPTIONS", "GET"} {
		r := httptest.NewRequest(method, "/health/alive", nil)
		r.Header.Set("Origin", "https://evil.example")
		r.Header.Set("Access-Control-Request-Method", "GET")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if v := rec.Header().Get("Access-Control-Allow-Origin"); v != "" {
			t.Errorf("%s: Access-Control-Allow-Origin = %q, want none", method, v)
		}
		if v := rec.Header().Get("Access-Control-Allow-Credentials"); v != "" {
			t.Errorf("%s: Access-Control-Allow-Credentials = %q, want none", method, v)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	h, p := newTestRouter(t)
	for _, rec := range []*httptest.ResponseRecorder{
		do(h, p, "", "GET", "/health/alive", nil),
		do(h, p, "", "GET", "/api/v1/items", nil), // 401 path
	} {
		want := map[string]string{
			"X-Content-Type-Options": "nosniff",
			"X-Frame-Options":        "DENY",
			"Referrer-Policy":        "strict-origin-when-cross-origin",
		}
		for k, v := range want {
			if got := rec.Header().Get(k); got != v {
				t.Errorf("%s = %q, want %q", k, got, v)
			}
		}
	}
}

func TestOversizedBodyRejected(t *testing.T) {
	h, p := newTestRouter(t)
	big := bytes.Repeat([]byte("a"), 2<<20)
	rec := do(h, p, "noprofile", "POST", "/api/v1/profile", big)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("got %d, want 413", rec.Code)
	}
}
