// Package web implements the embedded HTTP web interface and REST API servers.
package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed assets
var assetsFS embed.FS

// HTTPConfig describes runtime UI settings exposed at GET /config.json.
// @brief Carry runtime configuration for the embedded web application.
// @details Serialized as JSON so the static JavaScript UI receives the REST base URL (empty string for same-origin polling) and polling interval.
// @satisfies DES-114 REQ-068
type HTTPConfig struct {
	RestBaseURL       string `json:"restBaseUrl"`
	RefreshIntervalMs int    `json:"refreshIntervalMs"`
}

// NewHTTPHandler builds the HTTP handler serving embedded web assets, PWA manifest, service worker, icons, and /config.json.
// @brief Construct the embedded HTTP server handler.
// @details Uses Go 1.22 ServeMux routing with no-store caching on /config.json, Content-Length/ETag/Accept-Ranges framing via http.ServeContent on /manifest.webmanifest, /sw.js (with Service-Worker-Allowed), /icons/ PNG routes, and explicit root /apple-touch-icon*.png aliases, and embedded static files at /.
// @param cfgFn Callback returning the current runtime HTTPConfig snapshot.
// @return Configured http.Handler.
// @satisfies PRJ-005 PRJ-013 CTN-005 CTN-014 CTN-016 DES-107 DES-114 DES-130 DES-131 DES-132 REQ-068 REQ-071 REQ-097 REQ-098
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
	mux.HandleFunc("GET /manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedAsset(w, r, sub, "manifest.webmanifest", "application/manifest+json; charset=utf-8", "no-cache")
	})
	mux.HandleFunc("GET /sw.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Service-Worker-Allowed", "/")
		serveEmbeddedAsset(w, r, sub, "sw.js", "application/javascript; charset=utf-8", "no-cache")
	})
	mux.HandleFunc("GET /icons/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\") {
			http.NotFound(w, r)
			return
		}
		if strings.HasSuffix(name, ".png") {
			servePNGAsset(w, r, sub, "icons/"+name)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
	for route, assetPath := range map[string]string{
		"/apple-touch-icon.png":                     "apple-touch-icon.png",
		"/apple-touch-icon-precomposed.png":         "apple-touch-icon.png",
		"/apple-touch-icon-180x180.png":             "icons/apple-touch-icon-180x180.png",
		"/apple-touch-icon-180x180-precomposed.png": "icons/apple-touch-icon-180x180.png",
		"/apple-touch-icon-167x167.png":             "icons/apple-touch-icon-167x167.png",
		"/apple-touch-icon-152x152.png":             "icons/apple-touch-icon-152x152.png",
		"/apple-touch-icon-152x152-precomposed.png": "icons/apple-touch-icon-152x152.png",
		"/apple-touch-icon-120x120.png":             "icons/apple-touch-icon-120x120.png",
		"/apple-touch-icon-120x120-precomposed.png": "icons/apple-touch-icon-120x120.png",
	} {
		target := assetPath
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			servePNGAsset(w, r, sub, target)
		})
	}
	mux.Handle("/", fileServer)
	return mux
}

// @brief Serve one embedded PNG asset with image/png content type, strong ETag, and daily cache control.
// @details Delegates to serveEmbeddedAsset so GET and HEAD responses carry exact Content-Length, Accept-Ranges, ETag, and no chunked framing.
// @satisfies DES-131 REQ-068 REQ-097
func servePNGAsset(w http.ResponseWriter, r *http.Request, sub fs.FS, assetPath string) {
	serveEmbeddedAsset(w, r, sub, assetPath, "image/png", "public, max-age=86400")
}

// @brief Serve one embedded static asset via http.ServeContent with deterministic strong ETag and exact Content-Length framing.
// @details Reads asset bytes from sub, computes a SHA-256 strong ETag, sets Content-Type, Cache-Control, and ETag before calling http.ServeContent so HTTP/1.1 GET avoids chunked encoding, HEAD returns exact Content-Length with an empty body, and If-None-Match returns 304 Not Modified.
// @satisfies DES-114 DES-130 DES-131 REQ-068 REQ-097
func serveEmbeddedAsset(w http.ResponseWriter, r *http.Request, sub fs.FS, assetPath, contentType, cacheControl string) {
	data, readErr := fs.ReadFile(sub, assetPath)
	if readErr != nil {
		http.NotFound(w, r)
		return
	}
	sum := sha256.Sum256(data)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", cacheControl)
	w.Header().Set("ETag", fmt.Sprintf("\"%x\"", sum))
	http.ServeContent(w, r, path.Base(assetPath), time.Time{}, bytes.NewReader(data))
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
