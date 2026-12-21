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
	"sync"
	"testing"

	"github.com/Ogekuri/Linux-System-Monitor/src/alerting"
	"github.com/Ogekuri/Linux-System-Monitor/src/web"
)

type testNotificationProvider struct {
	fakeProvider
	engine *alerting.Engine
}

func (p testNotificationProvider) SendTestNotification(ctx context.Context, endpoint string) (alerting.TestNotificationResult, error) {
	return p.engine.SendTestNotification(ctx, endpoint)
}

// hitCounts records the outbound requests observed by the simulated Pushover and Web Push providers.
type hitCounts struct {
	pushover int
	webPush  map[string]int
}

// delta subtracts the earlier counts so each assertion checks only the requests issued by one call.
func (h hitCounts) delta(after hitCounts) hitCounts {
	d := hitCounts{pushover: after.pushover - h.pushover, webPush: map[string]int{}}
	for path, n := range after.webPush {
		if diff := n - h.webPush[path]; diff != 0 {
			d.webPush[path] = diff
		}
	}
	return d
}

func (h hitCounts) String() string {
	parts := []string{fmt.Sprintf("pushover=%d", h.pushover)}
	for _, path := range []string{"/selected", "/other", "/rejected", "/gone"} {
		parts = append(parts, fmt.Sprintf("%s=%d", path, h.webPush[path]))
	}
	return strings.Join(parts, " ")
}

// @brief Exercise fan-out test delivery and per-channel diagnostic responses through the REST handler.
// @satisfies CTN-020 DES-129 DES-169 REQ-085 REQ-158 REQ-159 REQ-161 TST-102
func TestRESTTestNotificationFanOut(t *testing.T) {
	const (
		tok = "tok-fanout-secret"
		usr = "usr-fanout-secret"
	)
	type webPushDelivery struct {
		path, authHeader, encoding string
		body                       []byte
	}
	type pushoverForm struct {
		title, message, priority, token, user, retry, expire string
	}
	type testResponse struct {
		Status           string   `json:"status"`
		Channels         []string `json:"channels"`
		WebPushDelivered int      `json:"web_push_delivered"`
		WebPushFailed    int      `json:"web_push_failed"`
		Errors           []string `json:"errors"`
		Error            string   `json:"error"`
	}
	var (
		mu         sync.Mutex
		hits       = hitCounts{webPush: map[string]int{}}
		codes      = map[string]int{"/rejected": http.StatusForbidden, "/gone": http.StatusGone}
		forms      = make(chan pushoverForm, 16)
		deliveries = make(chan webPushDelivery, 32)
	)
	currentHits := func() hitCounts {
		mu.Lock()
		defer mu.Unlock()
		snapshot := hitCounts{pushover: hits.pushover, webPush: map[string]int{}}
		for path, n := range hits.webPush {
			snapshot.webPush[path] = n
		}
		return snapshot
	}
	setCodes := func(entries map[string]int) {
		mu.Lock()
		defer mu.Unlock()
		for key, code := range entries {
			codes[key] = code
		}
	}
	expectDelta := func(step string, before, want hitCounts) {
		t.Helper()
		if got := before.delta(currentHits()); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: outbound request delta = %s, want %s", step, got, want)
		}
	}

	pushoverSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mu.Lock()
		hits.pushover++
		code := codes["pushover"]
		mu.Unlock()
		if code == 0 {
			code = http.StatusOK
		}
		select {
		case forms <- pushoverForm{
			title: r.Form.Get("title"), message: r.Form.Get("message"), priority: r.Form.Get("priority"),
			token: r.Form.Get("token"), user: r.Form.Get("user"), retry: r.Form.Get("retry"), expire: r.Form.Get("expire"),
		}:
		default:
		}
		w.WriteHeader(code)
		if code == http.StatusOK {
			_, _ = w.Write([]byte(`{"status":1}`))
			return
		}
		_, _ = fmt.Fprintf(w, `{"status":0,"errors":["rejected %s %s"]}`, tok, usr)
	}))
	defer pushoverSrv.Close()

	pushSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits.webPush[r.URL.Path]++
		code := codes[r.URL.Path]
		mu.Unlock()
		if code == 0 {
			code = http.StatusCreated
		}
		w.WriteHeader(code)
		switch code {
		case http.StatusCreated:
			body, _ := io.ReadAll(r.Body)
			select {
			case deliveries <- webPushDelivery{r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Encoding"), body}:
			default:
			}
		case http.StatusForbidden:
			_, _ = fmt.Fprintf(w, `{"reason":"BadJwtToken","detail":%q}`, r.Header.Get("Authorization"))
		}
	}))
	defer pushSrv.Close()

	store, err := alerting.NewWebPushStore("")
	if err != nil {
		t.Fatal(err)
	}
	privateKey, authSecret, selected := makeTestSubscriber(t, pushSrv.URL+"/selected")
	_, _, other := makeTestSubscriber(t, pushSrv.URL+"/other")
	_, _, rejected := makeTestSubscriber(t, pushSrv.URL+"/rejected")
	_, _, gone := makeTestSubscriber(t, pushSrv.URL+"/gone")
	subscribe := func(subs ...alerting.WebPushSubscription) {
		t.Helper()
		for _, sub := range subs {
			if _, err := store.Subscribe(sub); err != nil {
				t.Fatal(err)
			}
		}
	}
	configured := alerting.Config{
		Enabled:          true,
		WebPushEnabled:   true,
		PushoverToken:    tok,
		PushoverUser:     usr,
		PushoverPriority: 2,
	}
	newEngine := func(cfg alerting.Config) *alerting.Engine {
		return alerting.NewEngine(alerting.EngineOptions{
			Config:        cfg,
			Client:        alerting.NewPushoverClient(pushoverSrv.URL, pushoverSrv.Client()),
			WebPushStore:  store,
			WebPushClient: alerting.NewWebPushClient(pushSrv.Client()),
		})
	}
	handlerFor := func(engine *alerting.Engine) http.Handler {
		return web.NewRESTHandler(testNotificationProvider{fakeProvider: fakeProvider{webPushStore: store}, engine: engine})
	}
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
	decode := func(response *httptest.ResponseRecorder) testResponse {
		t.Helper()
		var decoded testResponse
		if err := json.Unmarshal(response.Body.Bytes(), &decoded); err != nil {
			t.Fatalf("invalid JSON response %q: %v", response.Body.String(), err)
		}
		return decoded
	}
	assertNoSecrets := func(response *httptest.ResponseRecorder) {
		t.Helper()
		equal(t, response.Header().Get("Cache-Control"), "no-store")
		for _, secret := range []string{tok, usr, pushSrv.URL, pushoverSrv.URL, "vapid t="} {
			if strings.Contains(response.Body.String(), secret) {
				t.Fatalf("response leaked %q: %s", secret, response.Body.String())
			}
		}
	}

	full := newEngine(configured)

	// 1) Validation and gating rejections never reach the providers.
	for _, tc := range []struct {
		name, contentType, body string
		wantStatus              int
	}{
		{"wrong media type", "text/plain", selector(selected.Endpoint), http.StatusUnsupportedMediaType},
		{"empty endpoint", "application/json", selector(" "), http.StatusBadRequest},
		{"extra field", "application/json", `{"endpoint":"test","message":"custom"}`, http.StatusBadRequest},
		{"trailing data", "application/json", selector(selected.Endpoint) + "{}", http.StatusBadRequest},
		{"oversized body", "application/json", selector(selected.Endpoint) + strings.Repeat(" ", 16384), http.StatusBadRequest},
		{"unregistered endpoint", "application/json", selector(pushSrv.URL + "/unregistered"), http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := currentHits()
			response := post(handlerFor(full), tc.contentType, tc.body)
			if response.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d", response.Code, tc.wantStatus)
			}
			if got := before.delta(currentHits()); got.pushover != 0 || len(got.webPush) != 0 {
				t.Fatalf("rejected request reached providers: %s", got)
			}
		})
	}
	before := currentHits()
	if response := post(handlerFor(newEngine(alerting.Config{PushoverToken: tok, PushoverUser: usr})), "application/json", selector(selected.Endpoint)); response.Code != http.StatusConflict {
		t.Fatalf("disabled Web Push returned status %d", response.Code)
	}
	if response := post(web.NewRESTHandler(fakeProvider{webPushStore: store}), "application/json", selector(selected.Endpoint)); response.Code != http.StatusNotImplemented {
		t.Fatalf("provider without testing support returned status %d", response.Code)
	}
	expectDelta("gating", before, hitCounts{webPush: map[string]int{}})

	// 2) Pushover configured: the test reaches the Pushover account and every stored subscription in parallel.
	subscribe(selected, other)
	beforeSnapshot, before := full.Snapshot(), currentHits()
	response := post(handlerFor(full), "application/json; charset=utf-8", selector(selected.Endpoint))
	decoded := decode(response)
	if response.Code != http.StatusOK || decoded.Status != "accepted" || !reflect.DeepEqual(decoded.Channels, []string{"pushover", "webpush"}) ||
		decoded.WebPushDelivered != 2 || decoded.WebPushFailed != 0 || len(decoded.Errors) != 0 {
		t.Fatalf("unexpected fan-out response %d: %+v", response.Code, decoded)
	}
	expectDelta("fan-out", before, hitCounts{pushover: 1, webPush: map[string]int{"/selected": 1, "/other": 1}})
	assertNoSecrets(response)
	form := <-forms
	equal(t, form.title, "System Monitor test notification")
	equal(t, form.priority, "0")
	equal(t, form.retry, "")
	equal(t, form.expire, "")
	if form.token != tok || form.user != usr || form.message == "" {
		t.Fatalf("unexpected Pushover form: %+v", form)
	}
	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		got := <-deliveries
		seen[got.path] = true
		equal(t, got.encoding, "aes128gcm")
		if !strings.HasPrefix(got.authHeader, "vapid t=") {
			t.Fatalf("request to %s lacked VAPID authorization", got.path)
		}
		if got.path != "/selected" {
			continue
		}
		var payload alerting.WebPushPayload
		if err := json.Unmarshal(decryptAES128GCM(t, privateKey, authSecret, got.body), &payload); err != nil {
			t.Fatal(err)
		}
		equal(t, payload.Title, "System Monitor test notification")
		equal(t, payload.EventType, "test")
		equal(t, payload.URL, "./")
	}
	if !seen["/selected"] || !seen["/other"] {
		t.Fatalf("test notification did not reach every stored subscription: %v", seen)
	}
	if after := full.Snapshot(); !reflect.DeepEqual(beforeSnapshot, after) {
		t.Fatal("test deliveries altered the alerting snapshot")
	}

	// 3) alerting:enabled does not gate the test; without Pushover credentials only Web Push is attempted.
	alertingOff := configured
	alertingOff.Enabled = false
	before = currentHits()
	response = post(handlerFor(newEngine(alertingOff)), "application/json", selector(other.Endpoint))
	if decoded = decode(response); response.Code != http.StatusOK || !reflect.DeepEqual(decoded.Channels, []string{"pushover", "webpush"}) {
		t.Fatalf("alerting:enabled gated the test: %d %+v", response.Code, decoded)
	}
	expectDelta("alerting disabled", before, hitCounts{pushover: 1, webPush: map[string]int{"/selected": 1, "/other": 1}})
	noPushover := configured
	noPushover.PushoverToken, noPushover.PushoverUser = "", ""
	before = currentHits()
	response = post(handlerFor(newEngine(noPushover)), "application/json", selector(selected.Endpoint))
	if decoded = decode(response); response.Code != http.StatusOK || !reflect.DeepEqual(decoded.Channels, []string{"webpush"}) || decoded.WebPushDelivered != 2 {
		t.Fatalf("unexpected Pushover-less response: %d %+v", response.Code, decoded)
	}
	expectDelta("no pushover", before, hitCounts{webPush: map[string]int{"/selected": 1, "/other": 1}})

	// 4) Partial failure: Pushover rejects while every subscriber accepts.
	setCodes(map[string]int{"pushover": http.StatusInternalServerError})
	before = currentHits()
	response = post(handlerFor(full), "application/json", selector(selected.Endpoint))
	decoded = decode(response)
	if response.Code != http.StatusOK || decoded.Status != "partial" || !reflect.DeepEqual(decoded.Channels, []string{"webpush"}) ||
		!reflect.DeepEqual(decoded.Errors, []string{"pushover: Pushover provider returned HTTP 500"}) {
		t.Fatalf("unexpected Pushover failure response %d: %+v", response.Code, decoded)
	}
	assertNoSecrets(response)
	expectDelta("pushover failure", before, hitCounts{pushover: 1, webPush: map[string]int{"/selected": 1, "/other": 1}})

	// 4b) Partial failure: Pushover accepts while one subscriber's push service rejects.
	setCodes(map[string]int{"pushover": http.StatusOK})
	subscribe(rejected)
	before = currentHits()
	response = post(handlerFor(full), "application/json", selector(selected.Endpoint))
	decoded = decode(response)
	if response.Code != http.StatusOK || decoded.Status != "partial" || !reflect.DeepEqual(decoded.Channels, []string{"pushover", "webpush"}) ||
		decoded.WebPushDelivered != 2 || decoded.WebPushFailed != 1 ||
		!reflect.DeepEqual(decoded.Errors, []string{"webpush: 1 of 3 subscribers failed (Web Push provider returned HTTP 403 (BadJwtToken))"}) {
		t.Fatalf("unexpected subscriber failure response %d: %+v", response.Code, decoded)
	}
	assertNoSecrets(response)
	expectDelta("subscriber failure", before, hitCounts{pushover: 1, webPush: map[string]int{"/selected": 1, "/other": 1, "/rejected": 1}})

	// 5) Expired requesting subscription: 410 prunes it after the fan-out; repeating yields 404 without requests.
	subscribe(gone)
	equal(t, fmt.Sprint(store.SubscriberCount()), "4")
	before = currentHits()
	response = post(handlerFor(full), "application/json", selector(gone.Endpoint))
	if response.Code != http.StatusGone || store.SubscriberCount() != 3 {
		t.Fatalf("expired subscription returned status %d with %d subscribers, want 410 and three", response.Code, store.SubscriberCount())
	}
	assertNoSecrets(response)
	expectDelta("expired requester", before, hitCounts{pushover: 1, webPush: map[string]int{"/selected": 1, "/other": 1, "/rejected": 1, "/gone": 1}})
	before = currentHits()
	if response = post(handlerFor(full), "application/json", selector(gone.Endpoint)); response.Code != http.StatusNotFound {
		t.Fatalf("pruned subscription returned status %d", response.Code)
	}
	expectDelta("pruned requester", before, hitCounts{webPush: map[string]int{}})

	// 6) Total failure: every attempted channel rejects, yielding 502 with both sanitized channel summaries.
	setCodes(map[string]int{"pushover": http.StatusInternalServerError, "/selected": http.StatusForbidden, "/other": http.StatusForbidden})
	response = post(handlerFor(full), "application/json", selector(selected.Endpoint))
	decoded = decode(response)
	if response.Code != http.StatusBadGateway || decoded.Status != "" {
		t.Fatalf("total failure returned status %d: %+v", response.Code, decoded)
	}
	contains(t, decoded.Error, "Test notification failed on every channel", "pushover: Pushover provider returned HTTP 500", "webpush: 3 of 3 subscribers failed", "BadJwtToken")
	assertNoSecrets(response)
	if snapshot := full.Snapshot(); len(snapshot.RecentEvents) != 0 || snapshot.NotificationsLastHour != 0 || len(snapshot.Alerts) != 0 || snapshot.LastDeliveryStatus != "" {
		t.Fatalf("test deliveries mutated alerting state: %+v", snapshot)
	}
}
