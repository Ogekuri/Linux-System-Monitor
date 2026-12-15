// Package web implements the embedded HTTP web interface and REST API servers.
package web

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
)

//go:embed assets/*
var assetsFS embed.FS

// HTTPConfig describes runtime UI settings exposed at GET /config.json.
// @brief Carry runtime configuration for the embedded web application.
// @details Serialized as JSON so the static JavaScript UI receives the REST base URL (empty string for same-origin polling) and polling interval.
// @satisfies DES-114 REQ-068
type HTTPConfig struct {
	RestBaseURL       string `json:"restBaseUrl"`
	RefreshIntervalMs int    `json:"refreshIntervalMs"`
}

// NewHTTPHandler builds the HTTP handler serving embedded web assets and /config.json.
// @brief Construct the embedded HTTP server handler.
// @details Uses Go 1.22 ServeMux routing with no-store caching on /config.json and embedded static files at /.
// @param cfgFn Callback returning the current runtime HTTPConfig snapshot.
// @return Configured http.Handler.
// @satisfies PRJ-005 PRJ-013 CTN-005 CTN-014 CTN-016 DES-107 DES-114 REQ-068 REQ-071
func NewHTTPHandler(cfgFn func() HTTPConfig) http.Handler {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /config.json", func(w http.ResponseWriter, r *http.Request) {
		cfg := HTTPConfig{RefreshIntervalMs: 2000}
		if cfgFn != nil {
			cfg = cfgFn()
		}
		if cfg.RefreshIntervalMs <= 0 {
			cfg.RefreshIntervalMs = 2000
		}
		writeJSON(w, http.StatusOK, cfg)
	})
	mux.Handle("/", fileServer)
	return mux
}

// @brief Encode one JSON payload with UTF-8 content type and no-store cache headers.
// @satisfies DES-113 REQ-068 REQ-069
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}
