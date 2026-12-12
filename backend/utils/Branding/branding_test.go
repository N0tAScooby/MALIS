package Branding

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultsAndFallbacks(t *testing.T) {
	for _, k := range []string{"BRAND_NAME", "BRAND_SHORT_NAME", "BRAND_WEBSITE", "PUBLIC_URL"} {
		t.Setenv(k, "")
	}
	t.Setenv("OIDC_FRONTEND_URL", "https://stock.example.org/")
	t.Setenv("BRAND_PRIMARY_COLOR", "red; }")

	b := Get()
	if b.Name != "MALIS" || b.ShortName != "MALIS" {
		t.Fatalf("unexpected names: %q / %q", b.Name, b.ShortName)
	}
	if b.PublicURL != "https://stock.example.org" || b.Website != "stock.example.org" {
		t.Fatalf("unexpected URL/website: %q / %q", b.PublicURL, b.Website)
	}
	if b.PrimaryColor != defaultPrimaryColor {
		t.Fatalf("invalid colour was accepted: %q", b.PrimaryColor)
	}
}

func TestSecondaryColorFollowsPrimary(t *testing.T) {
	t.Setenv("BRAND_PRIMARY_COLOR", "#c86400")
	t.Setenv("BRAND_SECONDARY_COLOR", "")
	if got := Get().SecondaryColor; got != "#5a2d00" {
		t.Fatalf("derived secondary = %q", got)
	}
	t.Setenv("BRAND_SECONDARY_COLOR", "#002d55")
	if got := Get().SecondaryColor; got != "#002d55" {
		t.Fatalf("explicit secondary = %q", got)
	}
}

func TestCategoryTexts(t *testing.T) {
	for _, k := range []string{"BRAND_CATEGORY1_NAME", "BRAND_CATEGORY1_BUTTON", "BRAND_CATEGORY1_TITLE"} {
		t.Setenv(k, "")
	}
	t.Setenv("BRAND_CATEGORY2_NAME", "Werkzeug")
	t.Setenv("BRAND_CATEGORY2_BUTTON", "Werkzeug ausleihen")
	t.Setenv("BRAND_CATEGORY2_TITLE", "")

	got := Get().Categories
	if got[0] != (Category{Button: "Material bestellen", Title: "Neue Bestellung: Material", ShortName: "Material"}) {
		t.Fatalf("defaults = %+v", got[0])
	}
	if got[1] != (Category{Button: "Werkzeug ausleihen", Title: "Neue Bestellung: Werkzeug", ShortName: "Werkzeug"}) {
		t.Fatalf("configured = %+v", got[1])
	}
}

func TestPublicJSONHidesInternalFields(t *testing.T) {
	t.Setenv("BRAND_ADDRESS", "Example Street 1")
	t.Setenv("BRANDING_DIR", "/secret/dir")
	out, err := json.Marshal(Get())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "Example Street") || strings.Contains(string(out), "/secret/dir") {
		t.Fatalf("internal field leaked: %s", out)
	}
}

func TestPDFLogoAndFileName(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("BRANDING_DIR", dir)
	t.Setenv("BRAND_SHORT_NAME", `My "Central" Store`)

	b := Get()
	if got := b.FileNamePrefix(); got != "My_Central_Store" {
		t.Fatalf("FileNamePrefix = %q", got)
	}
	if _, _, ok := b.PDFLogo(); ok {
		t.Fatal("expected no logo in an empty directory")
	}
	if err := os.WriteFile(filepath.Join(dir, "logo-pdf.png"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, isPNG, ok := b.PDFLogo(); !ok || !isPNG {
		t.Fatal("expected the PNG logo to be found")
	}
}
