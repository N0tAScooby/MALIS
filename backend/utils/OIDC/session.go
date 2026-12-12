package OIDC

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// SessionCookieName is the name of the application session cookie minted after
// a successful OIDC login. It replaces the SuperTokens session cookies.
const SessionCookieName = "malis_session"

// sessionTTL is how long a session cookie stays valid before the user must
// re-authenticate with the OIDC provider.
const sessionTTL = 12 * time.Hour

type sessionPayload struct {
	Subject           string `json:"sub"`
	Email             string `json:"email,omitempty"`
	PreferredUsername string `json:"preferred_username,omitempty"`
	GivenName         string `json:"given_name,omitempty"`
	FamilyName        string `json:"family_name,omitempty"`
	Exp               int64  `json:"exp"`
}

// SessionManager handles the stateless, HMAC-signed session cookie. Blocked users
// are rejected per request by RoleChecker, so no session store is needed.
type SessionManager struct {
	key    []byte
	secure bool
}

func NewSessionManager(key []byte, secure bool) *SessionManager {
	return &SessionManager{key: ensureKeyLength(key, 32), secure: secure}
}

// Mint writes a fresh session cookie for the given OIDC subject/email/
// preferredUsername/givenName/familyName.
func (s *SessionManager) Mint(w http.ResponseWriter, subject, email, preferredUsername, givenName, familyName string) {
	p := sessionPayload{
		Subject:           subject,
		Email:             email,
		PreferredUsername: preferredUsername,
		GivenName:         givenName,
		FamilyName:        familyName,
		Exp:               time.Now().Add(sessionTTL).Unix(),
	}
	body, _ := json.Marshal(p)
	enc := base64.RawURLEncoding.EncodeToString(body)
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(enc))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- Secure follows the configuration, off only for local http
		Name:     SessionCookieName,
		Value:    enc + "." + sig,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// Read verifies the session cookie and returns the OIDC subject, email,
// preferredUsername, givenName and familyName. A non-nil error means the
// caller is not authenticated.
func (s *SessionManager) Read(r *http.Request) (subject, email, preferredUsername, givenName, familyName string, err error) {
	c, err := r.Cookie(SessionCookieName)
	if err != nil {
		return "", "", "", "", "", err
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 2 {
		return "", "", "", "", "", errors.New("malformed session cookie")
	}
	enc, sig := parts[0], parts[1]

	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(enc))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return "", "", "", "", "", errors.New("invalid session signature")
	}

	body, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return "", "", "", "", "", err
	}
	var p sessionPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return "", "", "", "", "", err
	}
	if time.Now().Unix() > p.Exp {
		return "", "", "", "", "", errors.New("session expired")
	}
	return p.Subject, p.Email, p.PreferredUsername, p.GivenName, p.FamilyName, nil
}

// Clear deletes the session cookie.
func (s *SessionManager) Clear(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- Secure follows the configuration, off only for local http
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
	})
}