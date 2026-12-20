package tests

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/alerting"
	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
	"github.com/Ogekuri/Linux-System-Monitor/src/sysinfo"
	"github.com/Ogekuri/Linux-System-Monitor/src/web"
)

type fakeProvider struct {
	origin       string
	webPushStore *alerting.WebPushStore
	webPushOff   bool
	history      map[string][]monitoring.MetricPoint
	monitoring   *monitoring.Snapshot
	now          time.Time
}

func (f fakeProvider) AppStatus() web.AppStatusSnapshot {
	return web.AppStatusSnapshot{
		Program:       "systemmonitor",
		Version:       "0.2.0",
		PID:           1234,
		PIDFile:       "/tmp/systemmonitor.pid",
		StartedAt:     "2026-12-15T00:00:00Z",
		ListenAddress: "127.0.0.1:8080",
		HTTPAddress:   "127.0.0.1:8080",
		RESTAddress:   "127.0.0.1:8080",
	}
}

func (f fakeProvider) Threads() []web.ThreadSnapshot {
	return []web.ThreadSnapshot{
		{ID: "http-server", Name: "HTTP Server", Implemented: true, State: "running"},
		{ID: "rest-server", Name: "REST API Server", Implemented: true, State: "running"},
		{ID: "monitoring", Name: "Monitoring", Implemented: true, State: "running"},
		{ID: "alerting", Name: "Alerting", Implemented: true, State: "running"},
	}
}

func (f fakeProvider) SystemMetrics() (sysinfo.SystemMetrics, error) {
	return sysinfo.SystemMetrics{
		Timestamp:     "2026-12-15T00:00:01Z",
		Hostname:      "test-host",
		UptimeSeconds: 3600,
		Load:          sysinfo.LoadAvg{Load1: 0.5, Load5: 0.4, Load15: 0.3},
		CPU:           sysinfo.CPUStats{Cores: 4, UsagePercent: 25.0, UserPercent: 20.0, SystemPercent: 5.0, IdlePercent: 75.0},
		Memory:        sysinfo.MemoryStats{TotalBytes: 8 << 30, AvailableBytes: 4 << 30, UsedBytes: 4 << 30, UsedPercent: 50.0},
	}, nil
}

func (f fakeProvider) MonitoringStatus() monitoring.Snapshot {
	if f.monitoring != nil {
		return *f.monitoring
	}
	sample := monitoring.Sample{
		Module:      "systemctl",
		Key:         "systemctl:system",
		Healthy:     false,
		State:       monitoring.StateDegraded,
		Detail:      "systemd state: degraded (failed units: nginx.service)",
		FailedUnits: []string{"nginx.service"},
		CheckedAt:   "2026-12-15T12:00:00Z",
		DurationMs:  12,
	}
	return monitoring.Snapshot{
		PollIntervalSec: 15,
		ActiveModules:   1,
		DroppedSamples:  0,
		UpdatedAt:       "2026-12-15T12:00:00Z",
		Modules: []monitoring.ModuleStatus{
			{
				Name:       "systemctl",
				Enabled:    true,
				LastSample: &sample,
				CheckCount: 4,
				ErrorCount: 0,
			},
		},
	}
}

func (f fakeProvider) AlertingStatus() alerting.Snapshot {
	subs := 0
	if f.webPushStore != nil {
		subs = f.webPushStore.SubscriberCount()
	}
	return alerting.Snapshot{
		Enabled:                 true,
		PushoverConfigured:      true,
		PushoverPriority:        1,
		WebPushEnabled:          !f.webPushOff,
		WebPushSubscribers:      subs,
		FailThreshold:           3,
		RecoveryThreshold:       2,
		CooldownSec:             300,
		RepeatIntervalSec:       3600,
		MaxNotificationsPerHour: 20,
		NotificationsLastHour:   1,
		ActiveAlerts:            1,
		LastDeliveryStatus:      alerting.DeliverySent,
		LastDeliveryAt:          "2026-12-15T12:00:00Z",
		Alerts: []alerting.AlertKeySnapshot{
			{
				Key:                 "systemctl:system",
				Module:              "systemctl",
				State:               alerting.StateFiring,
				LastSampleState:     monitoring.StateDegraded,
				ConsecutiveFailures: 3,
				NotifiedFiring:      true,
				LastTransitionAt:    "2026-12-15T12:00:00Z",
			},
		},
		RecentEvents: []alerting.Event{
			{
				Timestamp:      "2026-12-15T12:00:00Z",
				Key:            "systemctl:system",
				Module:         "systemctl",
				Type:           alerting.EventFiring,
				SampleState:    monitoring.StateDegraded,
				DeliveryStatus: alerting.DeliverySent,
				Detail:         "systemd state: degraded (failed units: nginx.service)",
			},
		},
	}
}

func (f fakeProvider) WebPushConfig() alerting.WebPushConfigSnapshot {
	snap := alerting.WebPushConfigSnapshot{
		Enabled: !f.webPushOff,
		Subject: alerting.DefaultWebPushSubject,
	}
	if f.webPushStore != nil {
		snap.PublicKey = f.webPushStore.PublicKey()
		snap.SubscriberCount = f.webPushStore.SubscriberCount()
	}
	return snap
}

func (f fakeProvider) SubscribeWebPush(sub alerting.WebPushSubscription) (alerting.WebPushConfigSnapshot, error) {
	if f.webPushOff {
		return f.WebPushConfig(), alerting.ErrWebPushDisabled
	}
	if _, err := f.webPushStore.Subscribe(sub); err != nil {
		return f.WebPushConfig(), err
	}
	return f.WebPushConfig(), nil
}

func (f fakeProvider) UnsubscribeWebPush(endpoint string) (bool, alerting.WebPushConfigSnapshot, error) {
	removed, err := f.webPushStore.Unsubscribe(endpoint)
	return removed, f.WebPushConfig(), err
}

func (f fakeProvider) MonitoringHistory(series string, from, to time.Time) []monitoring.MetricPoint {
	pts := f.history[series]
	out := make([]monitoring.MetricPoint, 0, len(pts))
	for _, pt := range pts {
		if !from.IsZero() && pt.Timestamp < from.UTC().Unix() {
			continue
		}
		if !to.IsZero() && pt.Timestamp > to.UTC().Unix() {
			continue
		}
		out = append(out, pt)
	}
	return out
}

func (f fakeProvider) CORSOrigin() string { return f.origin }
func (f fakeProvider) Now() time.Time {
	if !f.now.IsZero() {
		return f.now
	}
	return time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
}

// @satisfies TST-052 PRJ-012 PRJ-013 CTN-016 DES-107 DES-113 DES-114 REQ-068 REQ-069 REQ-071
func TestHTTPAndRESTHandlers(t *testing.T) {
	httpHandler := web.NewHTTPHandler(func() web.HTTPConfig {
		return web.HTTPConfig{RestBaseURL: "", RefreshIntervalMs: 1500}
	})

	// Verify embedded static assets (zero external CDN URLs) and direct /index.html 200 OK with no-store.
	for _, asset := range []struct {
		path, fragment string
	}{
		{"/", "Linux System Monitor"},
		{"/index.html", "Linux System Monitor"},
		{"/app.js", "/api/v1/status"},
		{"/style.css", "--panel"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, asset.path, nil)
		httpHandler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", asset.path, rec.Code)
		}
		equal(t, rec.Header().Get("Cache-Control"), "no-store")
		contains(t, rec.Body.String(), asset.fragment)
		if asset.path == "/" || asset.path == "/index.html" {
			if body := rec.Body.String(); containsAny(body, "https://", "http://") {
				t.Fatalf("embedded index.html must not reference external URLs")
			}
		}
	}

	// Verify /config.json runtime discovery payload emits empty same-origin restBaseUrl.
	rec := httptest.NewRecorder()
	httpHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/config.json", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /config.json returned %d", rec.Code)
	}
	equal(t, rec.Header().Get("Cache-Control"), "no-store")
	contains(t, rec.Body.String(), `"restBaseUrl":""`)
	var uiCfg web.HTTPConfig
	if err := json.Unmarshal(rec.Body.Bytes(), &uiCfg); err != nil {
		t.Fatal(err)
	}
	equal(t, uiCfg.RestBaseURL, "")
	if uiCfg.RefreshIntervalMs != 1500 {
		t.Fatalf("unexpected refreshIntervalMs: %d", uiCfg.RefreshIntervalMs)
	}

	// Verify nil config callback defaults to same-origin empty restBaseUrl and 2000ms refresh.
	defaultRec := httptest.NewRecorder()
	web.NewHTTPHandler(nil).ServeHTTP(defaultRec, httptest.NewRequest(http.MethodGet, "/config.json", nil))
	if defaultRec.Code != http.StatusOK {
		t.Fatalf("default GET /config.json returned %d", defaultRec.Code)
	}
	var defaultCfg web.HTTPConfig
	if err := json.Unmarshal(defaultRec.Body.Bytes(), &defaultCfg); err != nil {
		t.Fatal(err)
	}
	equal(t, defaultCfg.RestBaseURL, "")
	if defaultCfg.RefreshIntervalMs != 2000 {
		t.Fatalf("unexpected default refreshIntervalMs: %d", defaultCfg.RefreshIntervalMs)
	}

	// Verify REST API endpoints and CORS preflight headers.
	restHandler := web.NewRESTHandler(fakeProvider{origin: "http://127.0.0.1:8080"})

	pre := httptest.NewRecorder()
	restHandler.ServeHTTP(pre, httptest.NewRequest(http.MethodOptions, "/api/v1/status", nil))
	if pre.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS returned %d", pre.Code)
	}
	equal(t, pre.Header().Get("Access-Control-Allow-Origin"), "http://127.0.0.1:8080")
	equal(t, pre.Header().Get("Cache-Control"), "no-store")

	for _, endpoint := range []struct {
		path string
		keys []string
	}{
		{"/api/v1/health", []string{"status", "program", "version", "timestamp"}},
		{"/api/v1/status", []string{"timestamp", "application", "threads", "system", "monitoring", "alerting"}},
		{"/api/v1/threads", []string{"timestamp", "threads"}},
		{"/api/v1/system", []string{"timestamp", "system"}},
		{"/api/v1/monitoring", []string{"timestamp", "monitoring"}},
		{"/api/v1/alerts", []string{"timestamp", "alerting"}},
	} {
		rr := httptest.NewRecorder()
		restHandler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, endpoint.path, nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", endpoint.path, rr.Code)
		}
		equal(t, rr.Header().Get("Access-Control-Allow-Origin"), "http://127.0.0.1:8080")
		equal(t, rr.Header().Get("Cache-Control"), "no-store")
		var obj map[string]any
		if err := json.Unmarshal(rr.Body.Bytes(), &obj); err != nil {
			t.Fatalf("GET %s invalid json: %v", endpoint.path, err)
		}
		for _, k := range endpoint.keys {
			if _, ok := obj[k]; !ok {
				t.Fatalf("GET %s missing key %q in %v", endpoint.path, k, obj)
			}
		}
	}
}

// @satisfies TST-061 CTN-020 DES-126 REQ-088
func TestRESTMonitoringAndAlertingEndpointsAndNoSecretLeak(t *testing.T) {
	restHandler := web.NewRESTHandler(fakeProvider{origin: "http://127.0.0.1:8080"})

	// Verify /api/v1/monitoring structure and failed units.
	monRec := httptest.NewRecorder()
	restHandler.ServeHTTP(monRec, httptest.NewRequest(http.MethodGet, "/api/v1/monitoring", nil))
	if monRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/monitoring returned %d", monRec.Code)
	}
	contains(t, monRec.Body.String(), `"systemctl"`, `"degraded"`, `"nginx.service"`)

	// Verify /api/v1/alerts exposes pushover_configured boolean and zero secret keys.
	alRec := httptest.NewRecorder()
	restHandler.ServeHTTP(alRec, httptest.NewRequest(http.MethodGet, "/api/v1/alerts", nil))
	if alRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/alerts returned %d", alRec.Code)
	}
	body := alRec.Body.String()
	contains(t, body, `"pushover_configured":true`, `"systemctl:system"`, `"firing"`, `"recent_events"`)
	for _, forbidden := range []string{"pushover_token", "pushover_user", "pushover-token", "pushover-user"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("GET /api/v1/alerts must never contain key %q: %s", forbidden, body)
		}
	}

	// Verify /config.json does not expose any Pushover credentials.
	httpHandler := web.NewHTTPHandler(func() web.HTTPConfig {
		return web.HTTPConfig{RestBaseURL: "", RefreshIntervalMs: 2000}
	})
	cfgRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(cfgRec, httptest.NewRequest(http.MethodGet, "/config.json", nil))
	if cfgRec.Code != http.StatusOK {
		t.Fatalf("GET /config.json returned %d", cfgRec.Code)
	}
	for _, forbidden := range []string{"pushover", "token", "user"} {
		if strings.Contains(strings.ToLower(cfgRec.Body.String()), forbidden) {
			t.Fatalf("GET /config.json must not expose %q: %s", forbidden, cfgRec.Body.String())
		}
	}
}

// @satisfies TST-067 DES-114 DES-130 DES-131 REQ-068 REQ-069 REQ-097 REQ-098 CTN-016
func TestHTTPPWAAssetsHeadersAndCORS(t *testing.T) {
	httpHandler := web.NewHTTPHandler(nil)

	// 1) /manifest.webmanifest MIME type, no-store header, relative paths, and standalone PWA fields.
	mRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil))
	if mRec.Code != http.StatusOK {
		t.Fatalf("GET /manifest.webmanifest returned %d", mRec.Code)
	}
	equal(t, mRec.Header().Get("Content-Type"), "application/manifest+json; charset=utf-8")
	equal(t, mRec.Header().Get("Cache-Control"), "no-store")
	if containsAny(mRec.Body.String(), "http://", "https://", "?v=2") {
		t.Fatalf("manifest.webmanifest must not contain external URLs or ?v=2 query strings")
	}
	var manifest map[string]any
	if err := json.Unmarshal(mRec.Body.Bytes(), &manifest); err != nil {
		t.Fatalf("invalid manifest JSON: %v", err)
	}
	equal(t, manifest["id"].(string), "./")
	equal(t, manifest["start_url"].(string), "./")
	equal(t, manifest["scope"].(string), "./")
	equal(t, manifest["display"].(string), "standalone")
	has180Icon := false
	if icons, ok := manifest["icons"].([]any); ok {
		for _, entry := range icons {
			if m, ok := entry.(map[string]any); ok {
				src, _ := m["src"].(string)
				if !strings.HasPrefix(src, "./icons/") {
					t.Fatalf("manifest icon src must be relative ./icons/..., got %q", src)
				}
				if m["sizes"] == "180x180" && src == "./icons/apple-touch-icon-180x180.png" {
					has180Icon = true
				}
			}
		}
	}
	if !has180Icon {
		t.Fatalf("manifest.webmanifest must include a clean relative 180x180 icon entry")
	}

	// 2) /sw.js Service-Worker-Allowed, Cache-Control: no-store, precaching, and fetch/push handlers.
	swRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(swRec, httptest.NewRequest(http.MethodGet, "/sw.js", nil))
	if swRec.Code != http.StatusOK {
		t.Fatalf("GET /sw.js returned %d", swRec.Code)
	}
	equal(t, swRec.Header().Get("Service-Worker-Allowed"), "/")
	equal(t, swRec.Header().Get("Cache-Control"), "no-store")
	contains(t, swRec.Body.String(), "systemmonitor-shell-v1", "./apple-touch-icon.png", "./icons/apple-touch-icon-180x180.png", "fetch", "push", "notificationclick", "showNotification")
	if containsAny(swRec.Body.String(), "http://", "https://") {
		t.Fatalf("sw.js must not contain external URLs")
	}

	// 3) /favicon.ico, /icons/favicon.ico, and all bundled + generated PNG icons with immutable cache control.
	for _, favPath := range []string{"/favicon.ico", "/icons/favicon.ico"} {
		favRec := httptest.NewRecorder()
		httpHandler.ServeHTTP(favRec, httptest.NewRequest(http.MethodGet, favPath, nil))
		if favRec.Code != http.StatusOK || favRec.Body.Len() < 100 {
			t.Fatalf("GET %s failed: status=%d len=%d", favPath, favRec.Code, favRec.Body.Len())
		}
		equal(t, favRec.Header().Get("Content-Type"), "image/x-icon")
		equal(t, favRec.Header().Get("Cache-Control"), "public, max-age=86400, immutable")
	}

	for _, iconPath := range []string{
		"/icons/icon-16x16.png",
		"/icons/icon-32x32.png",
		"/icons/icon-57x57.png",
		"/icons/icon-72x72.png",
		"/icons/icon-114x114.png",
		"/icons/icon-144x144.png",
		"/icons/icon-152x152.png",
		"/icons/icon-192x192.png",
		"/icons/icon-256x256.png",
		"/icons/icon-400x400.png",
		"/icons/icon-512x512.png",
		"/icons/apple-touch-icon-120x120.png",
		"/icons/apple-touch-icon-152x152.png",
		"/icons/apple-touch-icon-167x167.png",
		"/icons/apple-touch-icon-180x180.png",
		"/icons/icon-maskable-192x192.png",
		"/icons/icon-maskable-512x512.png",
	} {
		rec := httptest.NewRecorder()
		httpHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, iconPath, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", iconPath, rec.Code)
		}
		equal(t, rec.Header().Get("Content-Type"), "image/png")
		equal(t, rec.Header().Get("Cache-Control"), "public, max-age=86400, immutable")
		img, err := png.Decode(bytes.NewReader(rec.Body.Bytes()))
		if err != nil {
			t.Fatalf("GET %s invalid PNG: %v", iconPath, err)
		}
		if strings.Contains(iconPath, "apple-touch-icon") || strings.Contains(iconPath, "maskable") {
			_, _, _, a := img.At(0, 0).RGBA()
			if a != 0xffff {
				t.Fatalf("%s corner pixel must be opaque, got alpha=%d", iconPath, a)
			}
		}
	}

	// 3b) Explicit root iOS /apple-touch-icon*.png routes with image/png, immutable Cache-Control, exact sizes, and opaque corners (REQ-068, REQ-097, DES-130, DES-131).
	for _, tc := range []struct {
		route string
		size  int
	}{
		{"/apple-touch-icon.png", 180},
		{"/apple-touch-icon-precomposed.png", 180},
		{"/apple-touch-icon-180x180.png", 180},
		{"/apple-touch-icon-180x180-precomposed.png", 180},
		{"/apple-touch-icon-167x167.png", 167},
		{"/apple-touch-icon-152x152.png", 152},
		{"/apple-touch-icon-152x152-precomposed.png", 152},
		{"/apple-touch-icon-120x120.png", 120},
		{"/apple-touch-icon-120x120-precomposed.png", 120},
	} {
		rec := httptest.NewRecorder()
		httpHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.route, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", tc.route, rec.Code)
		}
		equal(t, rec.Header().Get("Content-Type"), "image/png")
		equal(t, rec.Header().Get("Cache-Control"), "public, max-age=86400, immutable")
		img, err := png.Decode(bytes.NewReader(rec.Body.Bytes()))
		if err != nil {
			t.Fatalf("GET %s invalid PNG: %v", tc.route, err)
		}
		bounds := img.Bounds()
		if bounds.Dx() != tc.size || bounds.Dy() != tc.size {
			t.Fatalf("GET %s expected %dx%d PNG, got %dx%d", tc.route, tc.size, tc.size, bounds.Dx(), bounds.Dy())
		}
		_, _, _, a := img.At(0, 0).RGBA()
		if a != 0xffff {
			t.Fatalf("%s corner pixel must be opaque, got alpha=%d", tc.route, a)
		}
	}

	// 4) REST CORS allows GET, POST, DELETE, OPTIONS.
	store, err := alerting.NewWebPushStore("")
	if err != nil {
		t.Fatal(err)
	}
	restHandler := web.NewRESTHandler(fakeProvider{origin: "http://127.0.0.1:8080", webPushStore: store})
	optRec := httptest.NewRecorder()
	restHandler.ServeHTTP(optRec, httptest.NewRequest(http.MethodOptions, "/api/v1/push/subscribe", nil))
	if optRec.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS /api/v1/push/subscribe returned %d", optRec.Code)
	}
	equal(t, optRec.Header().Get("Access-Control-Allow-Methods"), "GET, POST, DELETE, OPTIONS")
}

// @satisfies TST-067 DES-114 DES-130 DES-131 REQ-068 REQ-097 REQ-098
func TestHTTPPWAAssetsFramingHEADAndCaching(t *testing.T) {
	srv := httptest.NewServer(web.NewHTTPHandler(nil))
	defer srv.Close()
	client := &http.Client{
		Transport: srv.Client().Transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// A) App-shell, manifest, and Service Worker routes: direct 200 OK (no 301 redirect), Cache-Control: no-store, exact Content-Length, no ETag/304, HEAD empty body.
	noStoreCases := []struct {
		path        string
		contentType string
		swAllowed   string
	}{
		{"/", "text/html; charset=utf-8", ""},
		{"/index.html", "text/html; charset=utf-8", ""},
		{"/style.css", "text/css; charset=utf-8", ""},
		{"/app.js", "application/javascript; charset=utf-8", ""},
		{"/manifest.webmanifest", "application/manifest+json; charset=utf-8", ""},
		{"/sw.js", "application/javascript; charset=utf-8", "/"},
	}

	for _, tc := range noStoreCases {
		t.Run("no-store"+tc.path, func(t *testing.T) {
			getResp, err := client.Get(srv.URL + tc.path)
			if err != nil {
				t.Fatalf("GET %s error: %v", tc.path, err)
			}
			body, readErr := io.ReadAll(getResp.Body)
			_ = getResp.Body.Close()
			if readErr != nil {
				t.Fatalf("GET %s read error: %v", tc.path, readErr)
			}
			if getResp.StatusCode != http.StatusOK {
				t.Fatalf("GET %s status=%d (Location=%q), want direct 200", tc.path, getResp.StatusCode, getResp.Header.Get("Location"))
			}
			if len(body) == 0 {
				t.Fatalf("GET %s returned empty body", tc.path)
			}
			if len(getResp.TransferEncoding) != 0 {
				t.Fatalf("GET %s unexpected Transfer-Encoding=%v", tc.path, getResp.TransferEncoding)
			}
			if getResp.ContentLength != int64(len(body)) {
				t.Fatalf("GET %s ContentLength=%d, want %d", tc.path, getResp.ContentLength, len(body))
			}
			equal(t, getResp.Header.Get("Content-Length"), strconv.Itoa(len(body)))
			equal(t, getResp.Header.Get("Content-Type"), tc.contentType)
			equal(t, getResp.Header.Get("Cache-Control"), "no-store")
			equal(t, getResp.Header.Get("ETag"), "")
			if tc.swAllowed != "" {
				equal(t, getResp.Header.Get("Service-Worker-Allowed"), tc.swAllowed)
			}

			// HEAD returns 200 OK with exact Content-Length and empty body.
			headReq, err := http.NewRequest(http.MethodHead, srv.URL+tc.path, nil)
			if err != nil {
				t.Fatalf("HEAD %s new request error: %v", tc.path, err)
			}
			headResp, err := client.Do(headReq)
			if err != nil {
				t.Fatalf("HEAD %s error: %v", tc.path, err)
			}
			headBody, readErr := io.ReadAll(headResp.Body)
			_ = headResp.Body.Close()
			if readErr != nil {
				t.Fatalf("HEAD %s read error: %v", tc.path, readErr)
			}
			if headResp.StatusCode != http.StatusOK {
				t.Fatalf("HEAD %s status=%d, want 200", tc.path, headResp.StatusCode)
			}
			if len(headBody) != 0 {
				t.Fatalf("HEAD %s expected empty body, got %d bytes", tc.path, len(headBody))
			}
			equal(t, headResp.Header.Get("Content-Length"), strconv.Itoa(len(body)))
			equal(t, headResp.Header.Get("Content-Type"), tc.contentType)
			equal(t, headResp.Header.Get("Cache-Control"), "no-store")
			equal(t, headResp.Header.Get("ETag"), "")

			// Conditional GET with If-None-Match still returns 200 OK (never 304) for no-store shell assets.
			condReq, err := http.NewRequest(http.MethodGet, srv.URL+tc.path, nil)
			if err != nil {
				t.Fatalf("conditional GET %s new request error: %v", tc.path, err)
			}
			condReq.Header.Set("If-None-Match", `"any-etag"`)
			condResp, err := client.Do(condReq)
			if err != nil {
				t.Fatalf("conditional GET %s error: %v", tc.path, err)
			}
			condBody, readErr := io.ReadAll(condResp.Body)
			_ = condResp.Body.Close()
			if readErr != nil {
				t.Fatalf("conditional GET %s read error: %v", tc.path, readErr)
			}
			if condResp.StatusCode != http.StatusOK {
				t.Fatalf("conditional GET %s status=%d, want 200", tc.path, condResp.StatusCode)
			}
			if len(condBody) != len(body) {
				t.Fatalf("conditional GET %s body len=%d, want %d", tc.path, len(condBody), len(body))
			}
		})
	}

	// B) Immutable icon and favicon routes: public, max-age=86400, immutable, exact Content-Length, ETag, Accept-Ranges, HEAD, and 304 Not Modified.
	immutableCases := []struct {
		path         string
		contentType  string
		cacheControl string
	}{
		{"/favicon.ico", "image/x-icon", "public, max-age=86400, immutable"},
		{"/icons/favicon.ico", "image/x-icon", "public, max-age=86400, immutable"},
		{"/apple-touch-icon.png", "image/png", "public, max-age=86400, immutable"},
		{"/apple-touch-icon-precomposed.png", "image/png", "public, max-age=86400, immutable"},
		{"/apple-touch-icon-180x180.png", "image/png", "public, max-age=86400, immutable"},
		{"/icons/apple-touch-icon-180x180.png", "image/png", "public, max-age=86400, immutable"},
		{"/icons/icon-192x192.png", "image/png", "public, max-age=86400, immutable"},
	}

	for _, tc := range immutableCases {
		t.Run("immutable"+tc.path, func(t *testing.T) {
			// 1) HTTP/1.1 GET: exact Content-Length, no chunked framing, ETag, Accept-Ranges.
			getResp, err := client.Get(srv.URL + tc.path)
			if err != nil {
				t.Fatalf("GET %s error: %v", tc.path, err)
			}
			body, readErr := io.ReadAll(getResp.Body)
			_ = getResp.Body.Close()
			if readErr != nil {
				t.Fatalf("GET %s read error: %v", tc.path, readErr)
			}
			if getResp.StatusCode != http.StatusOK {
				t.Fatalf("GET %s status=%d, want 200", tc.path, getResp.StatusCode)
			}
			if len(body) == 0 {
				t.Fatalf("GET %s returned empty body", tc.path)
			}
			if len(getResp.TransferEncoding) != 0 {
				t.Fatalf("GET %s unexpected Transfer-Encoding=%v (must not be chunked)", tc.path, getResp.TransferEncoding)
			}
			if getResp.ContentLength != int64(len(body)) {
				t.Fatalf("GET %s ContentLength=%d, want %d", tc.path, getResp.ContentLength, len(body))
			}
			equal(t, getResp.Header.Get("Content-Length"), strconv.Itoa(len(body)))
			equal(t, getResp.Header.Get("Content-Type"), tc.contentType)
			equal(t, getResp.Header.Get("Cache-Control"), tc.cacheControl)
			equal(t, getResp.Header.Get("Accept-Ranges"), "bytes")
			etag := getResp.Header.Get("ETag")
			if len(etag) < 3 || etag[0] != '"' || etag[len(etag)-1] != '"' {
				t.Fatalf("GET %s expected strong quoted ETag, got %q", tc.path, etag)
			}

			// 2) HTTP/1.1 HEAD: 200 OK, exact Content-Length, empty body, matching Content-Type/ETag/Accept-Ranges.
			headReq, err := http.NewRequest(http.MethodHead, srv.URL+tc.path, nil)
			if err != nil {
				t.Fatalf("HEAD %s new request error: %v", tc.path, err)
			}
			headResp, err := client.Do(headReq)
			if err != nil {
				t.Fatalf("HEAD %s error: %v", tc.path, err)
			}
			headBody, readErr := io.ReadAll(headResp.Body)
			_ = headResp.Body.Close()
			if readErr != nil {
				t.Fatalf("HEAD %s read error: %v", tc.path, readErr)
			}
			if headResp.StatusCode != http.StatusOK {
				t.Fatalf("HEAD %s status=%d, want 200", tc.path, headResp.StatusCode)
			}
			if len(headBody) != 0 {
				t.Fatalf("HEAD %s expected empty body, got %d bytes", tc.path, len(headBody))
			}
			if headResp.ContentLength != int64(len(body)) {
				t.Fatalf("HEAD %s ContentLength=%d, want %d", tc.path, headResp.ContentLength, len(body))
			}
			equal(t, headResp.Header.Get("Content-Length"), strconv.Itoa(len(body)))
			equal(t, headResp.Header.Get("Content-Type"), tc.contentType)
			equal(t, headResp.Header.Get("Cache-Control"), tc.cacheControl)
			equal(t, headResp.Header.Get("Accept-Ranges"), "bytes")
			equal(t, headResp.Header.Get("ETag"), etag)

			// 3) Conditional GET with If-None-Match returns 304 Not Modified.
			condReq, err := http.NewRequest(http.MethodGet, srv.URL+tc.path, nil)
			if err != nil {
				t.Fatalf("conditional GET %s new request error: %v", tc.path, err)
			}
			condReq.Header.Set("If-None-Match", etag)
			condResp, err := client.Do(condReq)
			if err != nil {
				t.Fatalf("conditional GET %s error: %v", tc.path, err)
			}
			condBody, readErr := io.ReadAll(condResp.Body)
			_ = condResp.Body.Close()
			if readErr != nil {
				t.Fatalf("conditional GET %s read error: %v", tc.path, readErr)
			}
			if condResp.StatusCode != http.StatusNotModified {
				t.Fatalf("conditional GET %s status=%d, want 304", tc.path, condResp.StatusCode)
			}
			if len(condBody) != 0 {
				t.Fatalf("conditional GET %s expected empty body on 304, got %d bytes", tc.path, len(condBody))
			}
		})
	}
}

// @satisfies TST-068 CTN-020 REQ-088 REQ-092 REQ-093
func TestRESTWebPushEndpointsValidationAndNoSecretLeak(t *testing.T) {
	store, err := alerting.NewWebPushStore("")
	if err != nil {
		t.Fatal(err)
	}
	prov := fakeProvider{origin: "http://127.0.0.1:8080", webPushStore: store}
	restHandler := web.NewRESTHandler(prov)

	// GET /api/v1/push/config returns public VAPID key and zero secrets.
	cfgRec := httptest.NewRecorder()
	restHandler.ServeHTTP(cfgRec, httptest.NewRequest(http.MethodGet, "/api/v1/push/config", nil))
	if cfgRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/push/config returned %d", cfgRec.Code)
	}
	var pushCfg alerting.WebPushConfigSnapshot
	if err := json.Unmarshal(cfgRec.Body.Bytes(), &pushCfg); err != nil {
		t.Fatal(err)
	}
	if !pushCfg.Enabled || pushCfg.PublicKey == "" || pushCfg.SubscriberCount != 0 {
		t.Fatalf("unexpected push config: %+v", pushCfg)
	}
	pubBytes, err := base64.RawURLEncoding.DecodeString(pushCfg.PublicKey)
	if err != nil || len(pubBytes) != 65 || pubBytes[0] != 0x04 {
		t.Fatalf("publicKey must be 65-byte uncompressed base64url P-256 key, got len=%d err=%v", len(pubBytes), err)
	}
	for _, secret := range store.Secrets() {
		if strings.Contains(cfgRec.Body.String(), secret) {
			t.Fatalf("VAPID private secret leaked in /api/v1/push/config")
		}
	}

	// Reject malformed subscribe payloads.
	for _, badBody := range []string{
		`not-json`,
		`{"endpoint":"","keys":{"p256dh":"abc","auth":"def"}}`,
		`{"endpoint":"ftp://invalid.example/push","keys":{"p256dh":"abc","auth":"def"}}`,
		`{"endpoint":"https://push.example/sub1","keys":{"p256dh":"badkey","auth":"badauth"}}`,
	} {
		rec := httptest.NewRecorder()
		restHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/push/subscribe", strings.NewReader(badBody)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for bad subscribe payload %s, got %d", badBody, rec.Code)
		}
	}

	// Subscribe with a valid P-256 keypair and 16-byte auth secret.
	subPriv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	authRaw := make([]byte, 16)
	_, _ = rand.Read(authRaw)
	p256dh := base64.RawURLEncoding.EncodeToString(subPriv.PublicKey().Bytes())
	auth := base64.RawURLEncoding.EncodeToString(authRaw)
	subPayload := map[string]any{
		"endpoint": "https://push.example.invalid/device-1",
		"keys": map[string]string{
			"p256dh": p256dh,
			"auth":   auth,
		},
	}
	bodyBytes, _ := json.Marshal(subPayload)

	subRec := httptest.NewRecorder()
	restHandler.ServeHTTP(subRec, httptest.NewRequest(http.MethodPost, "/api/v1/push/subscribe", bytes.NewReader(bodyBytes)))
	if subRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/push/subscribe returned %d: %s", subRec.Code, subRec.Body.String())
	}
	contains(t, subRec.Body.String(), `"status":"subscribed"`, `"subscriberCount":1`)

	// Duplicate subscribe deduplicates cleanly.
	dupRec := httptest.NewRecorder()
	restHandler.ServeHTTP(dupRec, httptest.NewRequest(http.MethodPost, "/api/v1/push/subscribe", bytes.NewReader(bodyBytes)))
	if dupRec.Code != http.StatusOK {
		t.Fatalf("duplicate subscribe returned %d", dupRec.Code)
	}
	contains(t, dupRec.Body.String(), `"subscriberCount":1`)

	// /api/v1/status and /api/v1/alerts expose web_push_enabled and web_push_subscribers with zero secret leak.
	for _, ep := range []string{"/api/v1/status", "/api/v1/alerts", "/api/v1/push/config"} {
		rec := httptest.NewRecorder()
		restHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ep, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", ep, rec.Code)
		}
		text := rec.Body.String()
		for _, secret := range append(store.Secrets(), p256dh, auth) {
			if secret != "" && strings.Contains(text, secret) {
				t.Fatalf("secret leaked in %s response", ep)
			}
		}
		if ep != "/api/v1/push/config" {
			contains(t, text, `"web_push_enabled":true`, `"web_push_subscribers":1`)
		}
	}

	// Unsubscribe removes the endpoint cleanly.
	unsubRec := httptest.NewRecorder()
	restHandler.ServeHTTP(unsubRec, httptest.NewRequest(http.MethodPost, "/api/v1/push/unsubscribe", strings.NewReader(`{"endpoint":"https://push.example.invalid/device-1"}`)))
	if unsubRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/push/unsubscribe returned %d: %s", unsubRec.Code, unsubRec.Body.String())
	}
	contains(t, unsubRec.Body.String(), `"status":"unsubscribed"`, `"removed":true`, `"subscriberCount":0`)
}

// @satisfies TST-077 PRJ-018 CTN-014 CTN-020 DES-140 REQ-112 REQ-113
func TestRESTMonitoringHistoryEndpoint(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	store, err := alerting.NewWebPushStore("")
	if err != nil {
		t.Fatal(err)
	}

	// Arrange deterministic CPU and memory samples spanning [now-60m, now] with deliberate empty gap buckets.
	base := now.Add(-time.Hour)
	prov := fakeProvider{
		origin:       "http://127.0.0.1:8080",
		webPushStore: store,
		now:          now,
		history: map[string][]monitoring.MetricPoint{
			monitoring.SeriesCPUUsagePercent: {
				{Timestamp: base.Add(1 * time.Minute).Unix(), Value: 10.0},
				{Timestamp: base.Add(5 * time.Minute).Unix(), Value: 20.0},
				{Timestamp: base.Add(10 * time.Minute).Unix(), Value: 30.0},
				// Bucket 1 (15m..30m) intentionally empty for CPU
				{Timestamp: base.Add(35 * time.Minute).Unix(), Value: 0.0}, // explicit 0% distinct from null
				{Timestamp: base.Add(55 * time.Minute).Unix(), Value: 80.555},
				{Timestamp: now.Unix(), Value: 50.0},
				{Timestamp: base.Add(2 * time.Minute).Unix(), Value: math.NaN()},
			},
			monitoring.SeriesMemoryUsedPercent: {
				{Timestamp: base.Add(2 * time.Minute).Unix(), Value: 40.0},
				{Timestamp: base.Add(12 * time.Minute).Unix(), Value: 60.0},
				{Timestamp: base.Add(58 * time.Minute).Unix(), Value: 75.25},
			},
			monitoring.SeriesSwapUsedPercent: {
				{Timestamp: base.Add(3 * time.Minute).Unix(), Value: 10.0},
				{Timestamp: base.Add(13 * time.Minute).Unix(), Value: 20.0},
				// Bucket 1 (15m..30m) intentionally empty for Swap
				{Timestamp: base.Add(36 * time.Minute).Unix(), Value: 0.0}, // explicit 0% swap distinct from null
				{Timestamp: base.Add(56 * time.Minute).Unix(), Value: 33.336},
				{Timestamp: base.Add(4 * time.Minute).Unix(), Value: math.NaN()},
			},
		},
	}
	restHandler := web.NewRESTHandler(prov)

	// 1) Default query (window=1h, buckets=72) + CORS + no-store + zero secrets.
	defRec := httptest.NewRecorder()
	restHandler.ServeHTTP(defRec, httptest.NewRequest(http.MethodGet, "/api/v1/monitoring/history", nil))
	if defRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/monitoring/history returned %d: %s", defRec.Code, defRec.Body.String())
	}
	equal(t, defRec.Header().Get("Access-Control-Allow-Origin"), "http://127.0.0.1:8080")
	equal(t, defRec.Header().Get("Cache-Control"), "no-store")
	for _, secret := range store.Secrets() {
		if secret != "" && strings.Contains(defRec.Body.String(), secret) {
			t.Fatalf("VAPID secret leaked in /api/v1/monitoring/history")
		}
	}
	for _, forbidden := range []string{"pushover_token", "pushover_user", "pushover-token", "pushover-user"} {
		if strings.Contains(defRec.Body.String(), forbidden) {
			t.Fatalf("forbidden secret key %q found in history response", forbidden)
		}
	}
	var defResp web.HistoryResponse
	if err := json.Unmarshal(defRec.Body.Bytes(), &defResp); err != nil {
		t.Fatalf("invalid history JSON: %v", err)
	}
	equal(t, defResp.Window, "1h")
	if defResp.ToUnix-defResp.FromUnix != 3600 {
		t.Fatalf("expected 3600s default span, got %d", defResp.ToUnix-defResp.FromUnix)
	}
	if len(defResp.Buckets) != 72 || defResp.BucketWidthSec != 50 {
		t.Fatalf("expected 72 buckets of 50s, got %d buckets of %ds", len(defResp.Buckets), defResp.BucketWidthSec)
	}

	// 2) All 6 preset windows resolve exact spans.
	for _, tc := range []struct {
		window  string
		spanSec int64
	}{
		{"1h", 3600},
		{"2h", 7200},
		{"6h", 21600},
		{"24h", 86400},
		{"3d", 259200},
		{"7d", 604800},
	} {
		rec := httptest.NewRecorder()
		restHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/monitoring/history?window="+tc.window, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("window=%s returned %d: %s", tc.window, rec.Code, rec.Body.String())
		}
		var resp web.HistoryResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("window=%s decode error: %v", tc.window, err)
		}
		equal(t, resp.Window, tc.window)
		if resp.ToUnix-resp.FromUnix != tc.spanSec {
			t.Fatalf("window=%s expected span %d, got %d", tc.window, tc.spanSec, resp.ToUnix-resp.FromUnix)
		}
	}

	// 3) Exact bucket aggregation accuracy (buckets=4 => 900s each) + explicit 0% vs null empty bucket.
	aggRec := httptest.NewRecorder()
	restHandler.ServeHTTP(aggRec, httptest.NewRequest(http.MethodGet, "/api/v1/monitoring/history?window=1h&buckets=4", nil))
	if aggRec.Code != http.StatusOK {
		t.Fatalf("buckets=4 returned %d: %s", aggRec.Code, aggRec.Body.String())
	}
	var aggResp web.HistoryResponse
	if err := json.Unmarshal(aggRec.Body.Bytes(), &aggResp); err != nil {
		t.Fatalf("buckets=4 decode error: %v", err)
	}
	if len(aggResp.Buckets) != 4 || aggResp.BucketWidthSec != 900 {
		t.Fatalf("expected 4 buckets of 900s, got len=%d width=%d", len(aggResp.Buckets), aggResp.BucketWidthSec)
	}
	// Bucket 0: CPU {10, 20, 30} => avg=20, min=10, max=30, count=3; Memory {40, 60} => avg=50, min=40, max=60, count=2.
	if aggResp.Buckets[0].CPU == nil || aggResp.Buckets[0].CPU.Avg != 20 || aggResp.Buckets[0].CPU.Min != 10 || aggResp.Buckets[0].CPU.Max != 30 || aggResp.Buckets[0].CPU.Count != 3 {
		t.Fatalf("unexpected bucket 0 CPU stats: %+v", aggResp.Buckets[0].CPU)
	}
	if aggResp.Buckets[0].Memory == nil || aggResp.Buckets[0].Memory.Avg != 50 || aggResp.Buckets[0].Memory.Count != 2 {
		t.Fatalf("unexpected bucket 0 Memory stats: %+v", aggResp.Buckets[0].Memory)
	}
	if aggResp.Buckets[0].Swap == nil || aggResp.Buckets[0].Swap.Avg != 15 || aggResp.Buckets[0].Swap.Min != 10 || aggResp.Buckets[0].Swap.Max != 20 || aggResp.Buckets[0].Swap.Count != 2 {
		t.Fatalf("unexpected bucket 0 Swap stats: %+v", aggResp.Buckets[0].Swap)
	}
	// Bucket 1: empty => CPU, Memory, and Swap MUST all be nil (JSON null).
	if aggResp.Buckets[1].CPU != nil || aggResp.Buckets[1].Memory != nil || aggResp.Buckets[1].Swap != nil {
		t.Fatalf("expected nil CPU/Memory/Swap on empty bucket 1, got cpu=%+v mem=%+v swap=%+v", aggResp.Buckets[1].CPU, aggResp.Buckets[1].Memory, aggResp.Buckets[1].Swap)
	}
	contains(t, aggRec.Body.String(), `"cpu":null,"memory":null,"swap":null`)
	// Bucket 2: CPU and Swap have explicit 0.0% samples => non-nil with avg=0, count=1.
	if aggResp.Buckets[2].CPU == nil || aggResp.Buckets[2].CPU.Avg != 0 || aggResp.Buckets[2].CPU.Count != 1 {
		t.Fatalf("expected explicit 0%% CPU bucket 2, got %+v", aggResp.Buckets[2].CPU)
	}
	if aggResp.Buckets[2].Swap == nil || aggResp.Buckets[2].Swap.Avg != 0 || aggResp.Buckets[2].Swap.Count != 1 {
		t.Fatalf("expected explicit 0%% Swap bucket 2, got %+v", aggResp.Buckets[2].Swap)
	}
	// Bucket 3: CPU {80.555, 50.0} (including boundary timestamp == toUnix) => avg=65.28, min=50, max=80.56, count=2; Swap {33.336} => avg=33.34.
	if aggResp.Buckets[3].CPU == nil || aggResp.Buckets[3].CPU.Avg != 65.28 || aggResp.Buckets[3].CPU.Min != 50 || aggResp.Buckets[3].CPU.Max != 80.56 || aggResp.Buckets[3].CPU.Count != 2 {
		t.Fatalf("unexpected bucket 3 CPU stats: %+v", aggResp.Buckets[3].CPU)
	}
	if aggResp.Buckets[3].Swap == nil || aggResp.Buckets[3].Swap.Avg != 33.34 || aggResp.Buckets[3].Swap.Count != 1 {
		t.Fatalf("unexpected bucket 3 Swap stats: %+v", aggResp.Buckets[3].Swap)
	}
	if aggResp.RawCounts.CPU != 6 || aggResp.RawCounts.Memory != 3 || aggResp.RawCounts.Swap != 4 {
		t.Fatalf("unexpected raw counts (NaN must be excluded): %+v", aggResp.RawCounts)
	}
	if aggResp.Summary.CPU.Samples != 6 || aggResp.Summary.CPU.Latest == nil || *aggResp.Summary.CPU.Latest != 50.0 || *aggResp.Summary.CPU.Min != 0 || *aggResp.Summary.CPU.Max != 80.56 {
		t.Fatalf("unexpected CPU summary: %+v", aggResp.Summary.CPU)
	}
	if aggResp.Summary.Memory.Samples != 3 || aggResp.Summary.Memory.Latest == nil || *aggResp.Summary.Memory.Latest != 75.25 {
		t.Fatalf("unexpected Memory summary: %+v", aggResp.Summary.Memory)
	}
	if aggResp.Summary.Swap.Samples != 4 || aggResp.Summary.Swap.Latest == nil || *aggResp.Summary.Swap.Latest != 33.34 || *aggResp.Summary.Swap.Min != 0 || *aggResp.Summary.Swap.Max != 33.34 {
		t.Fatalf("unexpected Swap summary: %+v", aggResp.Summary.Swap)
	}

	// 3b) Legacy database without swap.used_percent degrades gracefully with null swap buckets and zero swap count.
	legacyHandler := web.NewRESTHandler(fakeProvider{
		origin: "http://127.0.0.1:8080",
		now:    now,
		history: map[string][]monitoring.MetricPoint{
			monitoring.SeriesCPUUsagePercent:   {{Timestamp: base.Add(10 * time.Minute).Unix(), Value: 25.0}},
			monitoring.SeriesMemoryUsedPercent: {{Timestamp: base.Add(10 * time.Minute).Unix(), Value: 50.0}},
		},
	})
	legacyRec := httptest.NewRecorder()
	legacyHandler.ServeHTTP(legacyRec, httptest.NewRequest(http.MethodGet, "/api/v1/monitoring/history?window=1h&buckets=4", nil))
	if legacyRec.Code != http.StatusOK {
		t.Fatalf("legacy history returned %d: %s", legacyRec.Code, legacyRec.Body.String())
	}
	var legacyResp web.HistoryResponse
	if err := json.Unmarshal(legacyRec.Body.Bytes(), &legacyResp); err != nil {
		t.Fatal(err)
	}
	if legacyResp.RawCounts.CPU != 1 || legacyResp.RawCounts.Memory != 1 || legacyResp.RawCounts.Swap != 0 || legacyResp.Summary.Swap.Avg != nil {
		t.Fatalf("unexpected legacy swap handling: %+v", legacyResp)
	}
	for i, b := range legacyResp.Buckets {
		if b.Swap != nil {
			t.Fatalf("expected nil swap in legacy bucket %d, got %+v", i, b.Swap)
		}
	}

	// 4) Custom from/to via Unix seconds and RFC3339 timestamps.
	unixURL := "/api/v1/monitoring/history?from=" + strings.TrimSpace(time.Unix(base.Unix(), 0).UTC().Format("2006-01-02T15:04:05Z")) + "&to=" + now.Format(time.RFC3339) + "&buckets=6"
	rfcRec := httptest.NewRecorder()
	restHandler.ServeHTTP(rfcRec, httptest.NewRequest(http.MethodGet, unixURL, nil))
	if rfcRec.Code != http.StatusOK {
		t.Fatalf("RFC3339 custom query returned %d: %s", rfcRec.Code, rfcRec.Body.String())
	}
	var rfcResp web.HistoryResponse
	if err := json.Unmarshal(rfcRec.Body.Bytes(), &rfcResp); err != nil {
		t.Fatal(err)
	}
	equal(t, rfcResp.Window, "custom")
	if len(rfcResp.Buckets) != 6 || rfcResp.BucketWidthSec != 600 {
		t.Fatalf("expected 6 buckets of 600s, got %d of %ds", len(rfcResp.Buckets), rfcResp.BucketWidthSec)
	}

	epochRec := httptest.NewRecorder()
	restHandler.ServeHTTP(epochRec, httptest.NewRequest(http.MethodGet, "/api/v1/monitoring/history?from=1797332400&to=1797336000&buckets=10", nil))
	if epochRec.Code != http.StatusOK {
		t.Fatalf("Unix custom query returned %d: %s", epochRec.Code, epochRec.Body.String())
	}
	var epochResp web.HistoryResponse
	if err := json.Unmarshal(epochRec.Body.Bytes(), &epochResp); err != nil {
		t.Fatal(err)
	}
	equal(t, epochResp.Window, "custom")
	if epochResp.FromUnix != 1797332400 || epochResp.ToUnix != 1797336000 || len(epochResp.Buckets) != 10 {
		t.Fatalf("unexpected Unix custom response: from=%d to=%d len=%d", epochResp.FromUnix, epochResp.ToUnix, len(epochResp.Buckets))
	}

	// 5) Empty provider returns valid empty summary (nil stats, 0 samples) without error.
	emptyHandler := web.NewRESTHandler(fakeProvider{origin: "http://127.0.0.1:8080", now: now})
	emptyRec := httptest.NewRecorder()
	emptyHandler.ServeHTTP(emptyRec, httptest.NewRequest(http.MethodGet, "/api/v1/monitoring/history?window=1h&buckets=12", nil))
	if emptyRec.Code != http.StatusOK {
		t.Fatalf("empty history returned %d", emptyRec.Code)
	}
	var emptyResp web.HistoryResponse
	if err := json.Unmarshal(emptyRec.Body.Bytes(), &emptyResp); err != nil {
		t.Fatal(err)
	}
	if emptyResp.RawCounts.CPU != 0 || emptyResp.RawCounts.Memory != 0 || emptyResp.RawCounts.Swap != 0 ||
		emptyResp.Summary.CPU.Avg != nil || emptyResp.Summary.Memory.Avg != nil || emptyResp.Summary.Swap.Avg != nil {
		t.Fatalf("expected nil summary stats on empty history, got %+v", emptyResp)
	}

	// 6) HTTP 400 validation errors on malformed, unknown, inverted, or out-of-range parameters.
	for _, badQuery := range []string{
		"/api/v1/monitoring/history?window=15m",
		"/api/v1/monitoring/history?window=30d",
		"/api/v1/monitoring/history?buckets=0",
		"/api/v1/monitoring/history?buckets=361",
		"/api/v1/monitoring/history?buckets=abc",
		"/api/v1/monitoring/history?from=not-a-date&to=1797336000",
		"/api/v1/monitoring/history?from=1797332400&to=bad-date",
		"/api/v1/monitoring/history?from=-10&to=1797336000",
		"/api/v1/monitoring/history?from=1797336000&to=1797336000",
		"/api/v1/monitoring/history?from=1797336001&to=1797336000",
	} {
		rec := httptest.NewRecorder()
		restHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, badQuery, nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected HTTP 400 for %s, got %d (%s)", badQuery, rec.Code, rec.Body.String())
		}
		equal(t, rec.Header().Get("Cache-Control"), "no-store")
		contains(t, rec.Body.String(), `"error"`)
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if len(sub) > 0 && indexOf(s, sub) >= 0 {
			return true
		}
	}
	return false
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// @satisfies TST-101 DES-165 REQ-157 CTN-020
func TestRESTMonitoringAndStatusCertificatesMetadata(t *testing.T) {
	agg := monitoring.Sample{
		Module:    monitoring.CertificatesModuleName,
		Key:       monitoring.CertificatesModuleName,
		Healthy:   false,
		State:     monitoring.StateDegraded,
		Detail:    "1/4 checks healthy (failed: expiring-tls, expired-pem, err-pem)",
		CheckedAt: "2026-12-20T12:00:00Z",
	}
	monSnap := monitoring.Snapshot{
		PollIntervalSec: 15,
		ActiveModules:   1,
		UpdatedAt:       "2026-12-20T12:00:00Z",
		Modules: []monitoring.ModuleStatus{
			{
				Name:        monitoring.CertificatesModuleName,
				Enabled:     true,
				IntervalSec: 300,
				LastSample:  &agg,
				CheckCount:  2,
				ErrorCount:  1,
				Checks: []monitoring.Sample{
					{
						Module:    monitoring.CertificatesModuleName,
						Key:       "certificates:valid-tls",
						Healthy:   true,
						State:     monitoring.StateRunning,
						CheckedAt: "2026-12-20T12:00:00Z",
						Certificate: &monitoring.CertificateInfo{
							Name:          "valid-tls",
							Source:        "tls",
							Target:        "127.0.0.1:443",
							Status:        monitoring.CertStatusValid,
							Subject:       "CN=valid.example",
							Issuer:        "CN=Test CA",
							Serial:        "A1",
							NotBefore:     "2026-01-01T00:00:00Z",
							NotAfter:      "2027-01-20T00:00:00Z",
							DaysRemaining: 30.5,
							WarnDays:      7,
						},
					},
					{
						Module:    monitoring.CertificatesModuleName,
						Key:       "certificates:expiring-tls",
						Healthy:   false,
						State:     monitoring.CertStatusExpiring,
						CheckedAt: "2026-12-20T12:00:00Z",
						Certificate: &monitoring.CertificateInfo{
							Name:          "expiring-tls",
							Source:        "tls",
							Target:        "127.0.0.1:8443",
							Status:        monitoring.CertStatusExpiring,
							Subject:       "CN=expiring.example",
							Issuer:        "CN=Test CA",
							Serial:        "A2",
							NotBefore:     "2026-01-01T00:00:00Z",
							NotAfter:      "2026-12-24T00:00:00Z",
							DaysRemaining: 3.5,
							WarnDays:      7,
						},
					},
					{
						Module:    monitoring.CertificatesModuleName,
						Key:       "certificates:expired-pem",
						Healthy:   false,
						State:     monitoring.CertStatusExpired,
						CheckedAt: "2026-12-20T12:00:00Z",
						Certificate: &monitoring.CertificateInfo{
							Name:          "expired-pem",
							Source:        "pem_file",
							Target:        "/etc/ssl/expired.pem",
							Status:        monitoring.CertStatusExpired,
							Subject:       "CN=expired.example",
							Issuer:        "CN=Test CA",
							Serial:        "A3",
							NotBefore:     "2025-01-01T00:00:00Z",
							NotAfter:      "2026-12-18T00:00:00Z",
							DaysRemaining: -2.0,
							WarnDays:      7,
						},
					},
					{
						Module:    monitoring.CertificatesModuleName,
						Key:       "certificates:err-pem",
						Healthy:   false,
						State:     monitoring.CertStatusError,
						Error:     "cannot stat PEM file",
						CheckedAt: "2026-12-20T12:00:00Z",
						Certificate: &monitoring.CertificateInfo{
							Name:     "err-pem",
							Source:   "pem_file",
							Target:   "/etc/ssl/missing.pem",
							Status:   monitoring.CertStatusError,
							WarnDays: 7,
						},
					},
				},
			},
		},
	}

	handler := web.NewRESTHandler(fakeProvider{
		origin:     "http://127.0.0.1:8080",
		monitoring: &monSnap,
		now:        time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC),
	})

	for _, ep := range []string{"/api/v1/monitoring", "/api/v1/status"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ep, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", ep, rec.Code, rec.Body.String())
		}
		equal(t, rec.Header().Get("Cache-Control"), "no-store")
		body := rec.Body.String()
		contains(t, body,
			`"certificates"`,
			`"valid-tls"`,
			`"expiring-tls"`,
			`"expired-pem"`,
			`"err-pem"`,
			`"2027-01-20T00:00:00Z"`,
			`"days_remaining":30.5`,
			`"days_remaining":-2`,
			`"warn_days":7`,
		)
		if strings.Contains(body, "PRIVATE KEY") || strings.Contains(body, "pushover-token") {
			t.Fatalf("unexpected secret material in %s", ep)
		}
	}
}
