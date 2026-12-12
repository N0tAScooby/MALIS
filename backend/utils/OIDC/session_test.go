package OIDC

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func mintCookie(t *testing.T, s *SessionManager) *http.Cookie {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Mint(rec, "sub-1", "a@example.org", "alice", "Alice", "Example")
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected exactly one cookie, got %d", len(cookies))
	}
	return cookies[0]
}

func TestSessionRoundTrip(t *testing.T) {
	s := NewSessionManager([]byte(strings.Repeat("k", 32)), true)
	c := mintCookie(t, s)

	if c.Name != SessionCookieName || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Fatalf("unexpected cookie attributes: %+v", c)
	}

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(c)
	sub, email, pu, gn, fn, err := s.Read(r)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if sub != "sub-1" || email != "a@example.org" || pu != "alice" || gn != "Alice" || fn != "Example" {
		t.Fatalf("unexpected claims: %q %q %q %q %q", sub, email, pu, gn, fn)
	}
}

func TestSessionRejectsTamperedPayload(t *testing.T) {
	s := NewSessionManager([]byte(strings.Repeat("k", 32)), false)
	c := mintCookie(t, s)

	parts := strings.Split(c.Value, ".")
	// flip one character of the payload, keep the old signature
	b := []byte(parts[0])
	if b[0] == 'A' {
		b[0] = 'B'
	} else {
		b[0] = 'A'
	}
	c.Value = string(b) + "." + parts[1]

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(c)
	if _, _, _, _, _, err := s.Read(r); err == nil {
		t.Fatal("tampered cookie was accepted")
	}
}

func TestSessionRejectsForeignKey(t *testing.T) {
	a := NewSessionManager([]byte(strings.Repeat("a", 32)), false)
	b := NewSessionManager([]byte(strings.Repeat("b", 32)), false)
	c := mintCookie(t, a)

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(c)
	if _, _, _, _, _, err := b.Read(r); err == nil {
		t.Fatal("cookie signed with another key was accepted")
	}
}

func TestSessionRejectsMalformedAndMissing(t *testing.T) {
	s := NewSessionManager([]byte(strings.Repeat("k", 32)), false)

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if _, _, _, _, _, err := s.Read(r); err == nil {
		t.Fatal("missing cookie was accepted")
	}

	for _, v := range []string{"", "abc", "a.b.c", "!!!.???"} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.AddCookie(&http.Cookie{Name: SessionCookieName, Value: v})
		if _, _, _, _, _, err := s.Read(r); err == nil {
			t.Fatalf("malformed cookie %q was accepted", v)
		}
	}
}

func TestSessionClearExpiresCookie(t *testing.T) {
	s := NewSessionManager([]byte(strings.Repeat("k", 32)), false)
	rec := httptest.NewRecorder()
	s.Clear(rec)
	c := rec.Result().Cookies()
	if len(c) != 1 || c[0].MaxAge >= 0 || c[0].Value != "" {
		t.Fatalf("Clear did not expire the cookie: %+v", c)
	}
}

func TestIsPublic(t *testing.T) {
	cases := map[string]bool{
		"/auth/callback":   true,
		"/api/v1/login":    true,
		"/api/v1/logout":   true,
		"/api/v1/config":   true,
		"/health/alive":    true,
		"/swagger/x":       true,
		"/api/v1/items":    false,
		"/api/v1/login/x":  false,
		"/auth/callback/x": false,
	}
	for p, want := range cases {
		if got := isPublic(p); got != want {
			t.Errorf("isPublic(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestDerivedKeysDiffer(t *testing.T) {
	master := []byte(strings.Repeat("m", 40))
	a := deriveKey(master, "session")
	b := deriveKey(master, "oidc-state")
	if len(a) != 32 || len(b) != 32 {
		t.Fatalf("derived keys must be 32 bytes, got %d/%d", len(a), len(b))
	}
	if string(a) == string(b) {
		t.Fatal("session and state keys must differ")
	}
	if string(a) != string(deriveKey(master, "session")) {
		t.Fatal("key derivation must be deterministic")
	}
}

func TestMasterKeyIsRandom(t *testing.T) {
	a, err := newMasterKey()
	if err != nil || len(a) != 32 {
		t.Fatalf("len=%d err=%v", len(a), err)
	}
	b, _ := newMasterKey()
	if string(a) == string(b) {
		t.Fatal("master keys must be random per start")
	}
}
