package EnvManager

import (
	"log"
	"strings"
	"time"

	"github.com/joeshaw/envdecode"
)

type Conf struct {
	Server   serverConf
	Database dbConf
	SMTPMail smtpSettings
	OIDC     oidcConf
}

// oidcConf holds the generic OIDC provider configuration that replaced
// SuperTokens. No IdP-specific (e.g. Keycloak) naming lives here — any
// standards-compliant OIDC provider works.
type oidcConf struct {
	Issuer           string `env:"OIDC_ISSUER,required"`
	PublicIssuer     string `env:"OIDC_PUBLIC_ISSUER"`
	ClientID         string `env:"OIDC_CLIENT_ID,required"`
	ClientSecret     string `env:"OIDC_CLIENT_SECRET"`
	RedirectURI      string `env:"OIDC_REDIRECT_URI,required"`
	Scopes           string `env:"OIDC_SCOPES"`
	AdminIdentifiers string `env:"OIDC_ADMIN_IDENTIFIERS"`
	PKCE             bool   `env:"OIDC_PKCE"`
	FrontendURL      string `env:"OIDC_FRONTEND_URL,required"`
}

type serverConf struct {
	BaseUrl      string        `env:"SERVER_BASE_URL,required"`
	BasePath     string        `env:"SERVER_BASE_PATH,required"`
	Port         int           `env:"SERVER_PORT,required"`
	TimeoutRead  time.Duration `env:"SERVER_TIMEOUT_READ,required"`
	TimeoutWrite time.Duration `env:"SERVER_TIMEOUT_WRITE,required"`
	TimeoutIdle  time.Duration `env:"SERVER_TIMEOUT_IDLE,required"`
	LogLevel     bool          `env:"SERVER_LOGLEVEL, required"`
	TimeZone     string        `env:"SERVER_TIMEZONE,required"`
	DEBUG        bool          `env:"SERVER_DEBUG,required"`
	LogPath      string        `env:"SERVER_LOGPATH"`
}

type dbConf struct {
	User        string `env:"POSTGRES_USER, required"`
	Password    string `env:"POSTGRES_PASSWORD, required"`
	Database    string `env:"POSTGRES_DB, required"`
	Port        int    `env:"POSTGRES_PORT, required"`
	ServiceName string `env:"POSTGRES_SERVICE_NAME, required"`
	SSLMode     string `env:"POSTGRES_SSLMODE, required"`
}

type smtpSettings struct {
	Host         string `env:"SMTP_HOST, required"`
	Port         int    `env:"SMTP_PORT, required"`
	Username     string `env:"SMTP_USERNAME, required"`
	Password     string `env:"SMTP_PASSWORD, required"`
	MALIS_Mail   string `env:"SMTP_MALIS_MAIL, required"`
	SendInterval int    `env:"SMTP_SEND_INTERVAL, required"`
}

func AppConfig() *Conf {
	var c Conf
	if err := envdecode.StrictDecode(&c); err != nil {
		log.Fatalf("Failed to decode: %s", err)
	}
	return &c
}

// ScopesList splits OIDC_SCOPES (space-separated) into a slice, defaulting to
// the standard "openid profile email" set when unset.
func (c oidcConf) ScopesList() []string {
	if c.Scopes == "" {
		return []string{"openid", "profile", "email"}
	}
	parts := strings.Fields(c.Scopes)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// AdminIdentifiersList splits OIDC_ADMIN_IDENTIFIERS (comma-separated emails or
// subjects) used to bootstrap the first admin profiles on first login.
func (c oidcConf) AdminIdentifiersList() []string {
	if c.AdminIdentifiers == "" {
		return nil
	}
	raw := strings.Split(c.AdminIdentifiers, ",")
	out := make([]string, 0, len(raw))
	for _, p := range raw {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// CookieSecure reports whether the session cookie should be marked Secure,
// derived from the OIDC_REDIRECT_URI scheme (https in prod, http in dev).
func (c oidcConf) CookieSecure() bool {
	return strings.HasPrefix(strings.ToLower(c.RedirectURI), "https://")
}
