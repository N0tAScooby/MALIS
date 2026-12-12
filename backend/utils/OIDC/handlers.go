package OIDC

import (
	"net/http"

	"github.com/zitadel/oidc/v3/pkg/client/rp"
	"github.com/zitadel/oidc/v3/pkg/oidc"
)

// LoginHandler redirects the user's browser to the OIDC provider's
// authorization endpoint. Mount it at GET /login.
func (p *Provider) LoginHandler() http.HandlerFunc {
	return rp.AuthURLHandler(StateFn, p.RelyingParty)
}

// AppCallback runs after a successful OIDC login. All values except subject may
// be empty if the IdP does not provide them.
type AppCallback func(w http.ResponseWriter, r *http.Request, subject, email, preferredUsername, givenName, familyName string)

// CallbackHandler handles the provider redirect (GET /auth/callback) and passes
// the userinfo to appCallback.
func (p *Provider) CallbackHandler(appCallback AppCallback) http.HandlerFunc {
	cb := func(w http.ResponseWriter, r *http.Request, tokens *oidc.Tokens[*oidc.IDTokenClaims], state string, provider rp.RelyingParty, info *oidc.UserInfo) {
		if info == nil || info.Subject == "" {
			http.Error(w, "oidc: no subject in userinfo", http.StatusUnauthorized)
			return
		}
		appCallback(w, r, info.Subject, info.Email, info.PreferredUsername, info.GivenName, info.FamilyName)
	}
	return rp.CodeExchangeHandler(rp.UserinfoCallback(cb), p.RelyingParty)
}

// LogoutHandler clears the session cookie and, if endSessionURL is set, also ends
// the IdP session.
func (p *Provider) LogoutHandler(endSessionURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p.Session.Clear(w)
		if endSessionURL != "" {
			http.Redirect(w, r, endSessionURL, http.StatusSeeOther)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}