// Package Branding holds everything that differs between installations: names,
// texts, colours and the PDF logo. It reads the environment directly (not
// through EnvManager) because every value is optional.
package Branding

import (
	"fmt"
	"github.com/N0tAScooby/MALIS/utils/I18n"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	defaultName         = "MALIS"
	defaultPrimaryColor = "#1f5f99"
	defaultDir          = "/branding"
)

// Category holds the texts of one of the two order categories. Their icons are
// category<n>.svg and category<n>-light.svg in the branding folder.
type Category struct {
	Button    string `json:"button"`
	Title     string `json:"title"`
	ShortName string `json:"shortName"`
}

// Branding is the resolved configuration. The JSON fields are public: they are
// served to the not-yet-logged-in frontend.
type Branding struct {
	Name           string `json:"name"`
	ShortName      string `json:"shortName"`
	Description    string `json:"description"`
	LoginHint      string `json:"loginHint"`
	AccountName    string `json:"accountName"`
	PrimaryColor   string `json:"primaryColor"`
	SecondaryColor string `json:"-"`
	// Categories in the order of the stored category ids 1 and 2.
	Categories [2]Category `json:"categories"`

	Address         string `json:"-"`
	Website         string `json:"-"`
	PublicURL       string `json:"-"`
	MailSenderName  string `json:"-"`
	MailProductName string `json:"-"`
	Dir             string `json:"-"`
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Get reads the branding from the environment.
func Get() Branding {
	b := Branding{
		Name:         env("BRAND_NAME", defaultName),
		PrimaryColor: color("BRAND_PRIMARY_COLOR", defaultPrimaryColor),
		Description:  env("BRAND_DESCRIPTION", I18n.T("branding.description")),
		LoginHint:    env("BRAND_LOGIN_HINT", I18n.T("branding.loginHint")),
		AccountName:  env("BRAND_ACCOUNT_NAME", "SSO"),
		Address:      env("BRAND_ADDRESS", ""),
		PublicURL:    strings.TrimRight(env("PUBLIC_URL", env("OIDC_FRONTEND_URL", "http://localhost:4200")), "/"),
		Dir:          env("BRANDING_DIR", defaultDir),
	}
	b.Categories = [2]Category{category(1, I18n.T("branding.category1Name")), category(2, I18n.T("branding.category2Name"))}
	// the dark colour of mails and PDFs follows the primary colour unless set
	b.SecondaryColor = color("BRAND_SECONDARY_COLOR", darken(b.PrimaryColor, 45))
	b.ShortName = env("BRAND_SHORT_NAME", b.Name)
	b.MailSenderName = env("BRAND_MAIL_SENDER_NAME", b.Name)
	b.MailProductName = env("BRAND_MAIL_PRODUCT_NAME", b.ShortName)

	host := ""
	if u, err := url.Parse(b.PublicURL); err == nil {
		host = u.Host
	}
	b.Website = env("BRAND_WEBSITE", host)
	return b
}

// FileNamePrefix is the short name made safe for download file names.
func (b Branding) FileNamePrefix() string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '_'
		case r == '"' || r == '\\' || r == '/' || r < 32:
			return -1
		}
		return r
	}, b.ShortName)
}

// PDFLogo returns the content of logo-pdf.png or logo-pdf.jpg from the
// branding directory. ok is false if neither exists.
func (b Branding) PDFLogo() (data []byte, isPNG bool, ok bool) {
	for _, name := range []string{"logo-pdf.png", "logo-pdf.jpg"} {
		data, err := os.ReadFile(filepath.Join(b.Dir, name)) // #nosec G304 -- operator directory and fixed file names
		if err == nil {
			return data, strings.HasSuffix(name, ".png"), true
		}
	}
	return nil, false, false
}

// RGB splits a #rrggbb colour into its components.
func RGB(hex string) (r, g, b int) {
	v, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil {
		return 0, 0, 0
	}
	return int(v >> 16 & 0xff), int(v >> 8 & 0xff), int(v & 0xff)
}

// category reads BRAND_CATEGORY<id>_NAME, _BUTTON and _TITLE.
func category(id int, defaultName string) Category {
	prefix := fmt.Sprintf("BRAND_CATEGORY%d_", id)
	name := env(prefix+"NAME", defaultName)
	return Category{
		ShortName: name,
		Button:    env(prefix+"BUTTON", I18n.T("branding.categoryButton", "name", name)),
		Title:     env(prefix+"TITLE", I18n.T("branding.categoryTitle", "name", name)),
	}
}

// darken keeps the given percentage of every channel of a #rrggbb colour.
func darken(hex string, percent int) string {
	r, g, b := RGB(hex)
	return fmt.Sprintf("#%02x%02x%02x", r*percent/100, g*percent/100, b*percent/100)
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func color(key, fallback string) string {
	if v := env(key, fallback); hexColor.MatchString(v) {
		return v
	}
	return fallback
}
