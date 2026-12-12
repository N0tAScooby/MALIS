// Package config serves the public, installation specific frontend settings.
package config

import (
	"encoding/json"
	"net/http"

	"github.com/N0tAScooby/MALIS/utils/Branding"
)

// HandleConfig godoc
// @Summary Returns the public branding settings.
// @Tags Config
// @Success 200
// @Router /api/v1/config [get]
func HandleConfig(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(Branding.Get())
}
