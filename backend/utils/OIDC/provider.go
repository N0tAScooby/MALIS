package OIDC

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"net/url"

	"github.com/google/uuid"
	"github.com/zitadel/oidc/v3/pkg/client/rp"
	httphelper "github.com/zitadel/oidc/v3/pkg/http"
)

// Provider bundles the OIDC relying party and the session cookie manager.
type Provider struct {
	RelyingParty rp.RelyingParty
	Session      *SessionManager
}

// NewProvider builds the OIDC relying party. issuer is the address the backend
// reaches the IdP at. publicIssuer, if set, replaces it only in the URL the
// browser is redirected to (e.g. localhost instead of Docker DNS in dev).
// PKCE is also enabled when clientSecret is empty.
func NewProvider(ctx context.Context, issuer, publicIssuer, clientID, clientSecret, redirectURI string, scopes []string, usePKCE bool, cookieSecure bool) (*Provider, error) {
	// Generated on every start: no secret to configure, but a restart ends all
	// sessions and only a single backend instance is possible.
	cookieKey, err := newMasterKey()
	if err != nil {
		return nil, err
	}

	cookieOpts := []httphelper.CookieHandlerOpt{}
	if !cookieSecure {
		cookieOpts = append(cookieOpts, httphelper.WithUnsecure())
	}
	// Independent keys per purpose, all derived from the per-start master key.
	cookieHandler := httphelper.NewCookieHandler(
		deriveKey(cookieKey, "oidc-state-hash"),
		deriveKey(cookieKey, "oidc-state-enc"),
		cookieOpts...,
	)

	options := []rp.Option{
		rp.WithCookieHandler(cookieHandler),
		rp.WithSigningAlgsFromDiscovery(),
	}
	if clientSecret == "" || usePKCE {
		options = append(options, rp.WithPKCE(cookieHandler))
	}

	relParty, err := rp.NewRelyingPartyOIDC(ctx, issuer, clientID, clientSecret, redirectURI, scopes, options...)
	if err != nil {
		return nil, err
	}

	if publicIssuer != "" {
		if err := overrideBrowserAuthURL(relParty, publicIssuer); err != nil {
			return nil, err
		}
	}

	return &Provider{
		RelyingParty: relParty,
		Session:      NewSessionManager(deriveKey(cookieKey, "session"), cookieSecure),
	}, nil
}

// overrideBrowserAuthURL moves the authorization endpoint to publicIssuer's
// scheme and host, keeping the discovered path.
func overrideBrowserAuthURL(relParty rp.RelyingParty, publicIssuer string) error {
	pub, err := url.Parse(publicIssuer)
	if err != nil {
		return err
	}
	auth, err := url.Parse(relParty.OAuthConfig().Endpoint.AuthURL)
	if err != nil {
		return err
	}
	auth.Scheme = pub.Scheme
	auth.Host = pub.Host
	relParty.OAuthConfig().Endpoint.AuthURL = auth.String()
	return nil
}

// StateFn generates a random state value for the auth request. The
// AuthURLHandler stores it in a cookie and round-trips it through the callback
// to prevent CSRF.
func StateFn() string {
	return uuid.NewString()
}

// newMasterKey returns 32 random bytes from crypto/rand.
func newMasterKey() ([]byte, error) {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return nil, fmt.Errorf("generating cookie key: %w", err)
	}
	return k, nil
}

// deriveKey derives an independent 32-byte key for the given purpose from the
// master key (HMAC-SHA256(master, purpose)), so the session cookie and the
// OIDC state cookie never share key material.
func deriveKey(master []byte, purpose string) []byte {
	mac := hmac.New(sha256.New, master)
	mac.Write([]byte("malis/" + purpose))
	return mac.Sum(nil)
}

// ensureKeyLength pads or trims the key to the requested length so it can be
// used for both HMAC-SHA256 (session cookie) and AES-256 (OIDC state cookie).
func ensureKeyLength(key []byte, n int) []byte {
	if len(key) >= n {
		return key[:n]
	}
	out := make([]byte, n)
	copy(out, key)
	return out
}
