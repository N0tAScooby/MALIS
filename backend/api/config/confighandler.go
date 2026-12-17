// Package config serves the public, installation specific frontend settings.
package config

import (
	"encoding/json"
	"github.com/N0tAScooby/MALIS/utils/I18n"
	"net/http"

	"github.com/N0tAScooby/MALIS/utils/Branding"
)

// settings is what the SPA needs before login: the branding and, if the
// installation has its own strings.json, its locale and frontend texts.
type settings struct {
	Branding.Branding
	Locale  string            `json:"locale"`
	Strings map[string]string `json:"strings"`
}

// HandleConfig godoc
// @Summary Returns the public branding and language settings.
// @Tags Config
// @Success 200
// @Router /api/v1/config [get]
func HandleConfig(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(settings{
		Branding: Branding.Get(),
		Locale:   I18n.Current.Locale,
		Strings:  I18n.Current.Frontend,
	})
}
