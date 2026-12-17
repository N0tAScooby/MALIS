package I18n

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
	"time"
)

func load(t *testing.T, content string) *Catalog {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(dir)
}

func TestGermanWithoutFile(t *testing.T) {
	c := Load(t.TempDir())
	if c.Locale != "de-DE" || len(c.Frontend) != 0 {
		t.Fatalf("unexpected default: %q %v", c.Locale, c.Frontend)
	}
	if got := c.Text("mail.order.subject", "usage", "Fest"); got != "Neue Bestellung-Fest" {
		t.Fatalf("unexpected text: %q", got)
	}
}

func TestBrokenFileIsIgnored(t *testing.T) {
	c := load(t, `{"locale": "en-GB",`)
	if c.Locale != "de-DE" || c.Text("pdf.grandTotal") != "Insgesamt:" {
		t.Fatalf("a broken file must not change anything")
	}
}

func TestPartialFileKeepsGermanForTheRest(t *testing.T) {
	c := load(t, `{"backend": {"pdf.grandTotal": "Sum:", "no.such.key": "x"}, "frontend": {"common.ok": "Fine"}}`)
	if c.Text("pdf.grandTotal") != "Sum:" || c.Text("pdf.orderedBy") != "Bestellt von:" {
		t.Fatalf("override or fallback failed")
	}
	if c.Locale != "de-DE" || c.Frontend["common.ok"] != "Fine" {
		t.Fatalf("unexpected locale or frontend texts")
	}
	if Default().Text("pdf.grandTotal") != "Insgesamt:" {
		t.Fatalf("loading a file changed the built-in texts")
	}
}

func TestDateFollowsLocale(t *testing.T) {
	day := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	for locale, want := range map[string]string{
		"de-DE": "31.01.2026",
		"en-GB": "31/01/2026",
		"en-US": "01/31/2026",
		"nl-NL": "31-01-2026",
		"xx":    "31.01.2026",
	} {
		if got := (&Catalog{Locale: locale}).Date(day); got != want {
			t.Errorf("%s: got %s, want %s", locale, got, want)
		}
	}
}

// languages/en.json is the ready-made English; a new German text without a
// translation must fail the build.
func TestEnglishFileIsComplete(t *testing.T) {
	data, err := os.ReadFile("../../../languages/en.json")
	if err != nil {
		t.Fatal(err)
	}
	var file stringsFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	placeholder := regexp.MustCompile(`\{\w+\}`)
	for key, german := range german {
		english, ok := file.Backend[key]
		if !ok {
			t.Errorf("missing in en.json: %s", key)
			continue
		}
		want := placeholder.FindAllString(german, -1)
		got := placeholder.FindAllString(english, -1)
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(want, got) {
			t.Errorf("%s: placeholders %v, want %v", key, got, want)
		}
	}
	for key := range file.Backend {
		if _, ok := german[key]; !ok {
			t.Errorf("unknown key in en.json: %s", key)
		}
	}
}
