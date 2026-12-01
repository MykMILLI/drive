package fbhttp

import (
	"encoding/json"
	"net/http"
	"path"
	"strings"
)

// driveManifest is the web app manifest browsers use to offer "Install app".
// It is served as a real file because browsers don't treat a manifest built
// in the page (a blob: address) as installable.
func driveManifest(name, color, baseURL string) map[string]any {
	if strings.TrimSpace(name) == "" {
		name = "Drive"
	}
	if strings.TrimSpace(color) == "" {
		color = "#2f6fed"
	}
	root := strings.TrimRight(baseURL, "/") + "/"
	static := path.Join(baseURL, "/static")
	icon := func(size string) map[string]any {
		return map[string]any{
			"src":     static + "/img/icons/android-chrome-" + size + "x" + size + ".png?v=millitop-brand-1",
			"sizes":   size + "x" + size,
			"type":    "image/png",
			"purpose": "any",
		}
	}
	return map[string]any{
		"name":             name,
		"short_name":       name,
		"id":               root,
		"start_url":        root,
		"scope":            root,
		"display":          "standalone",
		"background_color": "#ffffff",
		"theme_color":      color,
		"icons":            []any{icon("192"), icon("512")},
	}
}

// manifestHandler is public on purpose: browsers fetch a manifest without
// the signed-in user's token.
var manifestHandler = func(w http.ResponseWriter, r *http.Request, d *data) (int, error) {
	if r.Method != http.MethodGet {
		return http.StatusNotFound, nil
	}
	w.Header().Set("Content-Type", "application/manifest+json")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if err := json.NewEncoder(w).Encode(driveManifest(d.settings.Branding.Name, d.settings.Branding.Color, d.server.BaseURL)); err != nil {
		return http.StatusInternalServerError, err
	}
	return 0, nil
}
