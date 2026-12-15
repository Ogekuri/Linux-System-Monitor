package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/alerting"
	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
	"github.com/Ogekuri/Linux-System-Monitor/src/sysinfo"
)

const maxPushRequestBodyBytes = 16384

// ThreadSnapshot captures the observable lifecycle status of one supervised worker.
// @brief Represent a point-in-time worker thread state snapshot.
// @details Returned by /api/v1/threads and embedded in /api/v1/status.
// @satisfies PRJ-012 DES-112 REQ-061 REQ-069
type ThreadSnapshot struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Implemented bool   `json:"implemented"`
	State       string `json:"state"`
	Restarts    int    `json:"restarts"`
	StartedAt   string `json:"started_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
	LastError   string `json:"last_error,omitempty"`
	Detail      string `json:"detail,omitempty"`
}

// AppStatusSnapshot captures process-level metadata for the running service.
// @brief Represent a point-in-time service status snapshot.
// @details Returned inside /api/v1/status alongside threads and system metrics.
// @satisfies PRJ-012 REQ-069 REQ-071
type AppStatusSnapshot struct {
	Program          string  `json:"program"`
	Version          string  `json:"version"`
	PID              int     `json:"pid"`
	PIDFile          string  `json:"pid_file"`
	StartedAt        string  `json:"started_at"`
	UptimeSeconds    float64 `json:"uptime_seconds"`
	ReloadCount      int     `json:"reload_count"`
	SoftRestartCount int     `json:"soft_restart_count"`
	LastReloadAt     string  `json:"last_reload_at,omitempty"`
	LastReloadError  string  `json:"last_reload_error,omitempty"`
	ListenAddress    string  `json:"listen_address"`
	HTTPAddress      string  `json:"http_address"`
	RESTAddress      string  `json:"rest_address"`
}

// StatusProvider supplies runtime snapshots, historical telemetry queries, Web Push subscription operations, and CORS policy to the REST server.
// @brief Decouple REST handlers from the concrete supervisor implementation.
// @details All methods must be safe for concurrent HTTP handler invocation.
// @satisfies DES-107 DES-113 DES-126 DES-140 REQ-069 REQ-088 REQ-092 REQ-093 REQ-112 REQ-113
type StatusProvider interface {
	AppStatus() AppStatusSnapshot
	Threads() []ThreadSnapshot
	SystemMetrics() (sysinfo.SystemMetrics, error)
	MonitoringStatus() monitoring.Snapshot
	MonitoringHistory(series string, from, to time.Time) []monitoring.MetricPoint
	AlertingStatus() alerting.Snapshot
	WebPushConfig() alerting.WebPushConfigSnapshot
	SubscribeWebPush(sub alerting.WebPushSubscription) (alerting.WebPushConfigSnapshot, error)
	UnsubscribeWebPush(endpoint string) (bool, alerting.WebPushConfigSnapshot, error)
	CORSOrigin() string
	Now() time.Time
}

type unsubscribeRequest struct {
	Endpoint string `json:"endpoint"`
}

// NewRESTHandler constructs the Go 1.22 ServeMux REST API handler with CORS middleware.
// @brief Build the REST API HTTP handler.
// @details Registers GET /api/v1/{health,status,threads,system,monitoring,monitoring/history,alerts,push/config} and POST /api/v1/push/{subscribe,unsubscribe} with CORS and no-store headers.
// @param provider Thread-safe StatusProvider supplying application, thread, system, monitoring, history, alerting, and Web Push state.
// @return Configured http.Handler.
// @satisfies PRJ-005 PRJ-012 PRJ-018 CTN-005 CTN-014 CTN-020 DES-107 DES-113 DES-126 DES-140 REQ-069 REQ-088 REQ-092 REQ-093 REQ-112 REQ-113
func NewRESTHandler(provider StatusProvider) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		app := provider.AppStatus()
		writeJSON(w, http.StatusOK, map[string]any{
			"status":    "ok",
			"program":   app.Program,
			"version":   app.Version,
			"timestamp": provider.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("GET /api/v1/threads", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"timestamp": provider.Now().UTC().Format(time.RFC3339),
			"threads":   provider.Threads(),
		})
	})

	mux.HandleFunc("GET /api/v1/system", func(w http.ResponseWriter, r *http.Request) {
		metrics, err := provider.SystemMetrics()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error":     err.Error(),
				"timestamp": provider.Now().UTC().Format(time.RFC3339),
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"timestamp": provider.Now().UTC().Format(time.RFC3339),
			"system":    metrics,
		})
	})

	mux.HandleFunc("GET /api/v1/monitoring", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"timestamp":  provider.Now().UTC().Format(time.RFC3339),
			"monitoring": provider.MonitoringStatus(),
		})
	})

	mux.HandleFunc("GET /api/v1/monitoring/history", handleMonitoringHistory(provider))

	mux.HandleFunc("GET /api/v1/alerts", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"timestamp": provider.Now().UTC().Format(time.RFC3339),
			"alerting":  provider.AlertingStatus(),
		})
	})

	mux.HandleFunc("GET /api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		metrics, err := provider.SystemMetrics()
		resp := map[string]any{
			"timestamp":   provider.Now().UTC().Format(time.RFC3339),
			"application": provider.AppStatus(),
			"threads":     provider.Threads(),
			"monitoring":  provider.MonitoringStatus(),
			"alerting":    provider.AlertingStatus(),
		}
		if err != nil {
			resp["system_error"] = err.Error()
		} else {
			resp["system"] = metrics
		}
		writeJSON(w, http.StatusOK, resp)
	})

	mux.HandleFunc("GET /api/v1/push/config", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, provider.WebPushConfig())
	})

	mux.HandleFunc("POST /api/v1/push/subscribe", func(w http.ResponseWriter, r *http.Request) {
		var sub alerting.WebPushSubscription
		dec := json.NewDecoder(io.LimitReader(r.Body, maxPushRequestBodyBytes))
		if err := dec.Decode(&sub); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "invalid JSON subscription payload",
			})
			return
		}
		if sub.UserAgent == "" {
			sub.UserAgent = r.UserAgent()
		}
		cfg, err := provider.SubscribeWebPush(sub)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, alerting.ErrWebPushDisabled) {
				status = http.StatusConflict
			}
			writeJSON(w, status, map[string]any{
				"error": alerting.RedactSecretList(err.Error(), sub.Keys.Auth, sub.Keys.P256DH),
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status":          "subscribed",
			"enabled":         cfg.Enabled,
			"subscriberCount": cfg.SubscriberCount,
		})
	})

	handleUnsubscribe := func(w http.ResponseWriter, r *http.Request) {
		var req unsubscribeRequest
		dec := json.NewDecoder(io.LimitReader(r.Body, maxPushRequestBodyBytes))
		if err := dec.Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "invalid JSON unsubscribe payload",
			})
			return
		}
		if strings.TrimSpace(req.Endpoint) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "subscription endpoint must not be empty",
			})
			return
		}
		removed, cfg, err := provider.UnsubscribeWebPush(req.Endpoint)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": err.Error(),
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status":          "unsubscribed",
			"removed":         removed,
			"subscriberCount": cfg.SubscriberCount,
		})
	}
	mux.HandleFunc("POST /api/v1/push/unsubscribe", handleUnsubscribe)
	mux.HandleFunc("DELETE /api/v1/push/subscribe", handleUnsubscribe)

	return corsMiddleware(provider, mux)
}

// @brief Apply configured CORS headers and handle OPTIONS preflight requests.
// @satisfies DES-113 REQ-059 REQ-069
func corsMiddleware(provider StatusProvider, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := provider.CORSOrigin()
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
