package router

import (
	"net/http"
	"strings"
)

// Rate limits per client IP and minute. Deliberately loose: if the reverse proxy
// does not forward the client IP, all users share one bucket.
const (
	GlobalRateLimitPerMinute = 6000 // all API requests
	AuthRateLimitPerMinute   = 300  // /api/v1/login, /auth/callback
	MailRateLimitPerMinute   = 120  // invoice mails
)

// MaxRequestBodyBytes caps request bodies. The API only accepts small JSON
// payloads (orders, items, profile data), so 1 MiB is plenty.
const MaxRequestBodyBytes int64 = 1 << 20

// SecurityHeaders sets conservative response headers on every API response.
// The API only serves JSON and PDFs, so it may never be framed and needs no
// browser features.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		// The swagger UI is an HTML app with inline scripts; keep the strict
		// CSP for everything else.
		if !strings.HasPrefix(r.URL.Path, "/swagger/") {
			h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		}
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// LimitRequestBody rejects requests whose declared Content-Length exceeds
// limit with 413 and wraps the body in http.MaxBytesReader so chunked uploads
// are cut off at the same size.
func LimitRequestBody(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > limit {
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}
