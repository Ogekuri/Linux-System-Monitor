package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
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

// @brief Expose test notification fan-out for providers supporting the dashboard Send Test Notification action.
// @satisfies DES-169 REQ-158
type testNotificationSender interface {
	SendTestNotification(ctx context.Context, endpoint string) (alerting.TestNotificationResult, error)
}

// testNotificationResponse is the credential-free JSON body returned by POST /api/v1/push/test.
// @brief Report per-channel acceptance, subscriber counts, and sanitized failures for a test notification.
// @satisfies CTN-020 REQ-159
type testNotificationResponse struct {
	Status           string   `json:"status"`
	Channels         []string `json:"channels"`
	WebPushDelivered int      `json:"web_push_delivered"`
	WebPushFailed    int      `json:"web_push_failed,omitempty"`
	Errors           []string `json:"errors,omitempty"`
}

// NewRESTHandler constructs the Go 1.22 ServeMux REST API handler with CORS middleware.
// @brief Build the REST API HTTP handler.
// @details Registers GET /api/v1/{health,status,threads,system,monitoring,monitoring/history,alerts,push/config} and POST /api/v1/push/{subscribe,unsubscribe,test} with CORS and no-store headers.
// @param provider Thread-safe StatusProvider supplying application, thread, system, monitoring, history, alerting, and Web Push state.
// @return Configured http.Handler.
// @satisfies PRJ-005 PRJ-012 PRJ-018 CTN-005 CTN-014 CTN-020 DES-107 DES-113 DES-126 DES-140 REQ-069 REQ-088 REQ-092 REQ-093 REQ-112 REQ-113 REQ-158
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
	mux.HandleFunc("POST /api/v1/push/test", func(w http.ResponseWriter, r *http.Request) {
		sender, ok := provider.(testNotificationSender)
		if !ok {
			writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "Test notifications are unavailable"})
			return
		}
		handleTestNotification(sender, w, r)
	})

	return corsMiddleware(provider, mux)
}

// @brief Fan out a dashboard test notification and translate its per-channel outcome into a credential-free JSON response.
// @satisfies CTN-020 REQ-158 REQ-159 REQ-161
func handleTestNotification(sender testNotificationSender, w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Test notification requires application/json"})
		return
	}

	var request struct {
		Endpoint string `json:"endpoint"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxPushRequestBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil || decoder.Decode(new(any)) != io.EOF || strings.TrimSpace(request.Endpoint) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid test notification request"})
		return
	}

	result, err := sender.SendTestNotification(r.Context(), request.Endpoint)
	switch {
	case errors.Is(err, alerting.ErrWebPushDisabled):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Web Push is disabled on the server"})
	case errors.Is(err, alerting.ErrWebPushSubscriptionMissing):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "This device is not registered. Disable and enable Web Push to register again."})
	case errors.Is(err, alerting.ErrSubscriptionGone):
		writeJSON(w, http.StatusGone, map[string]string{"error": "This subscription has expired. Disable and enable Web Push to register again."})
	case err != nil:
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Test notification failed on every channel: " + err.Error()})
	case result.Complete():
		writeJSON(w, http.StatusOK, testNotificationResponse{Status: "accepted", Channels: result.Channels(), WebPushDelivered: result.WebPushDelivered})
	default:
		writeJSON(w, http.StatusOK, testNotificationResponse{Status: "partial", Channels: result.Channels(), WebPushDelivered: result.WebPushDelivered, WebPushFailed: result.WebPushFailed, Errors: result.Errors})
	}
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
