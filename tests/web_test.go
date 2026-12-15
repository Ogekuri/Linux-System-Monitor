package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/sysinfo"
	"github.com/Ogekuri/Linux-System-Monitor/src/web"
)

type fakeProvider struct {
	origin string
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
		{ID: "data-capture", Name: "Data-Capture and Monitoring", Implemented: false, State: "standby"},
		{ID: "alerting", Name: "Alerting", Implemented: false, State: "standby"},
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

func (f fakeProvider) CORSOrigin() string { return f.origin }
func (f fakeProvider) Now() time.Time     { return time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC) }

// @satisfies TST-052 PRJ-012 PRJ-013 CTN-016 DES-107 DES-113 DES-114 REQ-068 REQ-069 REQ-071
func TestHTTPAndRESTHandlers(t *testing.T) {
	httpHandler := web.NewHTTPHandler(func() web.HTTPConfig {
		return web.HTTPConfig{RestBaseURL: "", RefreshIntervalMs: 1500}
	})

	// Verify embedded static assets (zero external CDN URLs).
	for _, asset := range []struct {
		path, fragment string
	}{
		{"/", "Linux System Monitor"},
		{"/app.js", "/api/v1/status"},
		{"/style.css", "--panel"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, asset.path, nil)
		httpHandler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", asset.path, rec.Code)
		}
		contains(t, rec.Body.String(), asset.fragment)
		if asset.path == "/" {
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
		{"/api/v1/status", []string{"timestamp", "application", "threads", "system"}},
		{"/api/v1/threads", []string{"timestamp", "threads"}},
		{"/api/v1/system", []string{"timestamp", "system"}},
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
