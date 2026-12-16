// Package I18n holds the texts of mails, PDFs and other server generated
// output. German is built in; an installation can replace any text by putting a
// strings.json file into the branding folder (see languages/README.md).
//
// Like Branding it reads the environment directly, because everything here is
// optional.
package I18n

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	fileName      = "strings.json"
	defaultDir    = "/branding"
	defaultLocale = "de-DE"
)

// Catalog is the resolved set of texts.
type Catalog struct {
	// Locale selects the date and number formats, e.g. "en-GB".
	Locale string
	// Frontend holds only the texts overridden by the file. The SPA has its own
	// German defaults.
	Frontend map[string]string
	backend  map[string]string
}

type stringsFile struct {
	Locale   string            `json:"locale"`
	Frontend map[string]string `json:"frontend"`
	Backend  map[string]string `json:"backend"`
}

// Current is the catalog of this installation, read once at startup.
var Current = Load(dirFromEnv())

func dirFromEnv() string {
	if dir := strings.TrimSpace(os.Getenv("BRANDING_DIR")); dir != "" {
		return dir
	}
	return defaultDir
}

// Default returns the built-in German catalog.
func Default() *Catalog {
	return &Catalog{Locale: defaultLocale, Frontend: map[string]string{}, backend: german}
}

// Load returns the German catalog overridden by dir/strings.json. A missing
// file is normal. A broken one is logged and ignored, so that a typo in a text
// file never keeps the server from starting.
func Load(dir string) *Catalog {
	c := Default()
	path := filepath.Join(dir, fileName)
	data, err := os.ReadFile(path) // #nosec G304 G703 -- operator directory and fixed file name
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Printf("strings: cannot read %s, using German: %v", path, err)
		}
		return c
	}
	var file stringsFile
	if err := json.Unmarshal(data, &file); err != nil {
		log.Printf("strings: %s is not valid, using German: %v", path, err)
		return c
	}

	if locale := strings.TrimSpace(file.Locale); locale != "" {
		c.Locale = locale
	}
	if file.Frontend != nil {
		c.Frontend = file.Frontend
	}

	merged := make(map[string]string, len(german))
	for k, v := range german {
		merged[k] = v
	}
	var unknown []string
	for k, v := range file.Backend {
		if _, ok := german[k]; !ok {
			unknown = append(unknown, k)
			continue
		}
		merged[k] = v
	}
	c.backend = merged
	if len(unknown) > 0 {
		sort.Strings(unknown)
		log.Printf("strings: %s has unknown backend keys: %s", path, strings.Join(unknown, ", "))
	}
	log.Printf("strings: using %s (locale %s)", path, c.Locale)
	return c
}

// Text returns the backend text for key with {name} placeholders replaced.
// args are name/value pairs.
func (c *Catalog) Text(key string, args ...string) string {
	text, ok := c.backend[key]
	if !ok {
		return key
	}
	if len(args) < 2 {
		return text
	}
	pairs := make([]string, 0, len(args))
	for i := 0; i+1 < len(args); i += 2 {
		pairs = append(pairs, "{"+args[i]+"}", args[i+1])
	}
	return strings.NewReplacer(pairs...).Replace(text)
}

// Date formats a date the way the locale writes it.
func (c *Catalog) Date(t time.Time) string {
	return t.Format(dateLayout(c.Locale))
}

func dateLayout(locale string) string {
	lower := strings.ToLower(locale)
	if lower == "en-us" {
		return "01/02/2006"
	}
	language, _, _ := strings.Cut(lower, "-")
	switch language {
	case "en", "es", "fr", "it", "pt":
		return "02/01/2006"
	case "nl":
		return "02-01-2006"
	default:
		return "02.01.2006"
	}
}

// T returns a text of the current catalog.
func T(key string, args ...string) string { return Current.Text(key, args...) }

// Date formats a date with the current catalog.
func Date(t time.Time) string { return Current.Date(t) }

// FileName returns a text that is safe inside a quoted download file name.
func FileName(key string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '_'
		case r == '"' || r == '\\' || r == '/' || r < 32:
			return -1
		}
		return r
	}, T(key))
}
