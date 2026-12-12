package OIDC

import (
	"context"
	"net/http"
	"strings"

	"github.com/N0tAScooby/MALIS/utils/Logger"
)

type ctxKey int

const (
	ctxSubject ctxKey = iota
	ctxEmail
	ctxPreferredUsername
	ctxGivenName
	ctxFamilyName
)

// publicPrefixes are URL path prefixes served without a session cookie.
var publicPrefixes = []string{"/health/", "/swagger/"}

// publicExact are paths served without a session. /config only carries branding
// for the login page.
var publicExact = []string{"/auth/callback", "/api/v1/login", "/api/v1/logout", "/api/v1/config"}

func isPublic(path string) bool {
	for _, p := range publicExact {
		if path == p {
			return true
		}
	}
	for _, p := range publicPrefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// WithSubject stores the OIDC subject in the request context.
func WithSubject(ctx context.Context, subject string) context.Context {
	return context.WithValue(ctx, ctxSubject, subject)
}

// SubjectFromContext returns the OIDC subject established by SessionMiddleware.
// Returns "" when called outside an authenticated request.
func SubjectFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ctxSubject).(string); ok {
		return v
	}
	return ""
}

// WithEmail stores the OIDC email claim in the request context.
func WithEmail(ctx context.Context, email string) context.Context {
	return context.WithValue(ctx, ctxEmail, email)
}

// EmailFromContext returns the OIDC email claim established by SessionMiddleware.
func EmailFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ctxEmail).(string); ok {
		return v
	}
	return ""
}

// WithPreferredUsername stores the OIDC preferred_username claim in the request
// context. It is used to match OIDC_ADMIN_IDENTIFIERS at first-login bootstrap.
func WithPreferredUsername(ctx context.Context, preferredUsername string) context.Context {
	return context.WithValue(ctx, ctxPreferredUsername, preferredUsername)
}

// PreferredUsernameFromContext returns the OIDC preferred_username claim
// established by SessionMiddleware. Returns "" when not present.
func PreferredUsernameFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ctxPreferredUsername).(string); ok {
		return v
	}
	return ""
}

// WithGivenName stores the OIDC given_name claim in the request context. It
// is used to prefill the register form on first login.
func WithGivenName(ctx context.Context, givenName string) context.Context {
	return context.WithValue(ctx, ctxGivenName, givenName)
}

// GivenNameFromContext returns the OIDC given_name claim established by
// SessionMiddleware. Returns "" when not present.
func GivenNameFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ctxGivenName).(string); ok {
		return v
	}
	return ""
}

// WithFamilyName stores the OIDC family_name claim in the request context. It
// is used to prefill the register form on first login.
func WithFamilyName(ctx context.Context, familyName string) context.Context {
	return context.WithValue(ctx, ctxFamilyName, familyName)
}

// FamilyNameFromContext returns the OIDC family_name claim established by
// SessionMiddleware. Returns "" when not present.
func FamilyNameFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ctxFamilyName).(string); ok {
		return v
	}
	return ""
}

// SessionMiddleware requires a valid session cookie outside the public paths and
// puts the OIDC subject and email into the request context.
func (p *Provider) SessionMiddleware(logger *Logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isPublic(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			subject, email, preferredUsername, givenName, familyName, err := p.Session.Read(r)
			if err != nil {
				logger.Debug().Err(err).Str("path", r.URL.Path).Msg("unauthorized: no valid session")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}

			ctx := WithSubject(r.Context(), subject)
			ctx = WithEmail(ctx, email)
			ctx = WithPreferredUsername(ctx, preferredUsername)
			ctx = WithGivenName(ctx, givenName)
			ctx = WithFamilyName(ctx, familyName)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}