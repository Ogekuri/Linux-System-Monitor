package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Ogekuri/Linux-System-Monitor/src/alerting"
	"github.com/Ogekuri/Linux-System-Monitor/src/web"
)

type webPushTestProvider struct {
	fakeProvider
	engine *alerting.Engine
}

func (p webPushTestProvider) SendWebPushTest(ctx context.Context, endpoint string) error {
	return p.engine.SendWebPushTest(ctx, endpoint)
}

// @brief Exercise targeted test delivery and diagnostic responses through the REST handler.
// @satisfies CTN-020 DES-169 REQ-158 REQ-159 TST-102
func TestRESTWebPushTestNotification(t *testing.T) {
	var calls atomic.Int32
	type delivery struct {
		method, path, authHeader, encoding string
		body                               []byte
	}
	deliveries := make(chan delivery, 1)
	push := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		switch r.URL.Path {
		case "/selected":
			body, _ := io.ReadAll(r.Body)
			select {
			case deliveries <- delivery{r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Encoding"), body}:
			default:
				t.Error("selected subscription received multiple requests")
			}
			w.WriteHeader(http.StatusCreated)
		case "/rejected":
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"reason": "BadJwtToken",
				"detail": r.Header.Get("Authorization") + " " + r.URL.Path,
			})
		case "/gone":
			w.WriteHeader(http.StatusGone)
		default:
			t.Errorf("unexpected provider request to %s", r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer push.Close()

	store, err := alerting.NewWebPushStore("")
	if err != nil {
		t.Fatal(err)
	}
	privateKey, authSecret, selected := makeTestSubscriber(t, push.URL+"/selected")
	_, _, rejected := makeTestSubscriber(t, push.URL+"/rejected")
	_, _, gone := makeTestSubscriber(t, push.URL+"/gone")
	for _, sub := range []alerting.WebPushSubscription{selected, rejected, gone} {
		if _, err := store.Subscribe(sub); err != nil {
			t.Fatal(err)
		}
	}

	engine := alerting.NewEngine(alerting.EngineOptions{
		Config: alerting.Config{
			Enabled:        true,
			WebPushEnabled: true,
			PushoverToken:  "test-pushover-token",
			PushoverUser:   "test-pushover-user",
		},
		Client:        alerting.NewPushoverClient(push.URL+"/pushover", push.Client()),
		WebPushStore:  store,
		WebPushClient: alerting.NewWebPushClient(push.Client()),
	})
	base := fakeProvider{webPushStore: store}
	handler := web.NewRESTHandler(webPushTestProvider{fakeProvider: base, engine: engine})
	post := func(handler http.Handler, contentType, body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/push/test", strings.NewReader(body))
		request.Header.Set("Content-Type", contentType)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	selector := func(endpoint string) string {
		return fmt.Sprintf(`{"endpoint":%q}`, endpoint)
	}

	for _, tc := range []struct {
		name        string
		contentType string
		body        string
		wantStatus  int
	}{
		{"wrong media type", "text/plain", selector(selected.Endpoint), http.StatusUnsupportedMediaType},
		{"empty endpoint", "application/json", selector(" "), http.StatusBadRequest},
		{"extra field", "application/json", `{"endpoint":"test","message":"custom"}`, http.StatusBadRequest},
		{"trailing data", "application/json", selector(selected.Endpoint) + "{}", http.StatusBadRequest},
		{"oversized body", "application/json", selector(selected.Endpoint) + strings.Repeat(" ", 16384), http.StatusBadRequest},
		{"unregistered endpoint", "application/json", selector(push.URL + "/unregistered"), http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := post(handler, tc.contentType, tc.body)
			if response.Code != tc.wantStatus || calls.Load() != 0 {
				t.Fatalf("got status %d and %d provider requests, want status %d and zero requests", response.Code, calls.Load(), tc.wantStatus)
			}
		})
	}
	disabledEngine := alerting.NewEngine(alerting.EngineOptions{WebPushStore: store})
	disabledHandler := web.NewRESTHandler(webPushTestProvider{fakeProvider: base, engine: disabledEngine})
	if got := post(disabledHandler, "application/json", selector(selected.Endpoint)).Code; got != http.StatusConflict {
		t.Fatalf("disabled Web Push returned status %d", got)
	}
	if got := post(web.NewRESTHandler(base), "application/json", selector(selected.Endpoint)).Code; got != http.StatusNotImplemented {
		t.Fatalf("provider without testing support returned status %d", got)
	}

	before := engine.Snapshot()
	success := post(handler, "application/json; charset=utf-8", selector(selected.Endpoint))
	if success.Code != http.StatusOK || calls.Load() != 1 {
		t.Fatalf("got status %d and %d provider requests, want 200 and one request", success.Code, calls.Load())
	}
	equal(t, success.Header().Get("Cache-Control"), "no-store")
	if !strings.Contains(success.Body.String(), `"status":"accepted"`) {
		t.Fatalf("unexpected success response: %s", success.Body.String())
	}
	select {
	case got := <-deliveries:
		equal(t, got.method, http.MethodPost)
		equal(t, got.path, "/selected")
		equal(t, got.encoding, "aes128gcm")
		if !strings.HasPrefix(got.authHeader, "vapid t=") {
			t.Fatal("test request lacked VAPID authorization")
		}
		var payload alerting.WebPushPayload
		if err := json.Unmarshal(decryptAES128GCM(t, privateKey, authSecret, got.body), &payload); err != nil {
			t.Fatal(err)
		}
		equal(t, payload.Title, "System Monitor test notification")
		equal(t, payload.EventType, "test")
		equal(t, payload.URL, "./")
	default:
		t.Fatal("no test notification reached the selected subscription")
	}

	providerFailure := post(handler, "application/json", selector(rejected.Endpoint))
	if providerFailure.Code != http.StatusBadGateway {
		t.Fatalf("provider rejection returned status %d", providerFailure.Code)
	}
	var failure map[string]string
	if err := json.Unmarshal(providerFailure.Body.Bytes(), &failure); err != nil {
		t.Fatal(err)
	}
	equal(t, failure["error"], "Web Push provider returned HTTP 403 (BadJwtToken)")

	if after := engine.Snapshot(); !reflect.DeepEqual(before, after) {
		t.Fatal("test deliveries altered the alerting snapshot")
	}
	if got := post(handler, "application/json", selector(gone.Endpoint)).Code; got != http.StatusGone {
		t.Fatalf("expired subscription returned status %d", got)
	}
	if got := post(handler, "application/json", selector(gone.Endpoint)).Code; got != http.StatusNotFound {
		t.Fatalf("pruned subscription returned status %d", got)
	}
	if store.SubscriberCount() != 2 || calls.Load() != 3 {
		t.Fatalf("got %d saved subscriptions and %d provider requests, want two subscriptions and three requests", store.SubscriberCount(), calls.Load())
	}
}
