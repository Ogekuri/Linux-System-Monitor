package tests

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/alerting"
	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
)

type fakeClock struct {
	mu  sync.Mutex
	cur time.Time
}

func newFakeClock(start time.Time) *fakeClock {
	return &fakeClock{cur: start.UTC()}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cur
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.cur = c.cur.Add(d)
	c.mu.Unlock()
}

type alertingLogCapture struct {
	mu      sync.Mutex
	entries []string
}

func (l *alertingLogCapture) Info(format string, args ...any)    { l.add("INFO", format, args...) }
func (l *alertingLogCapture) Warning(format string, args ...any) { l.add("WARNING", format, args...) }
func (l *alertingLogCapture) Error(format string, args ...any)   { l.add("ERROR", format, args...) }
func (l *alertingLogCapture) add(level, format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, level+" "+fmt.Sprintf(format, args...))
}
func (l *alertingLogCapture) Joined() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.entries, "\n")
}

func sampleDegraded() monitoring.Sample {
	return monitoring.Sample{
		Module:      "systemctl",
		Key:         "systemctl:system",
		Healthy:     false,
		State:       monitoring.StateDegraded,
		Detail:      "systemd state: degraded (failed units: ssh.service)",
		FailedUnits: []string{"ssh.service"},
	}
}

func sampleRunning() monitoring.Sample {
	return monitoring.Sample{
		Module:  "systemctl",
		Key:     "systemctl:system",
		Healthy: true,
		State:   monitoring.StateRunning,
		Detail:  "systemd state: running",
	}
}

// @satisfies TST-058 PRJ-015 DES-122 REQ-081 REQ-082 REQ-083
func TestAlertingHysteresisDeduplicationAndRecoveryReset(t *testing.T) {
	var mu sync.Mutex
	var sent []url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		cp := url.Values{}
		for k, v := range r.PostForm {
			cp[k] = append([]string(nil), v...)
		}
		mu.Lock()
		sent = append(sent, cp)
		mu.Unlock()
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer srv.Close()

	clk := newFakeClock(time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC))
	engine := alerting.NewEngine(alerting.EngineOptions{
		Config: alerting.Config{
			Enabled:                 true,
			FailThreshold:           3,
			RecoveryThreshold:       2,
			Cooldown:                0,
			RepeatInterval:          0,
			MaxNotificationsPerHour: 20,
			PushoverToken:           "tok-hyst",
			PushoverUser:            "usr-hyst",
			PushoverPriority:        0,
		},
		Client:   alerting.NewPushoverClient(srv.URL, srv.Client()),
		Hostname: "node-1",
		Now:      clk.Now,
	})

	ctx := context.Background()
	// 1st and 2nd unhealthy samples => pending, zero notifications.
	engine.ProcessSample(ctx, sampleDegraded())
	engine.ProcessSample(ctx, sampleDegraded())
	snap := engine.Snapshot()
	if snap.ActiveAlerts != 0 || len(sent) != 0 {
		t.Fatalf("expected 0 active alerts and 0 notifications before fail-threshold; got active=%d sent=%d", snap.ActiveAlerts, len(sent))
	}
	equal(t, snap.Alerts[0].State, alerting.StatePending)

	// 3rd unhealthy sample => firing, exactly 1 Pushover alert.
	clk.Advance(15 * time.Second)
	engine.ProcessSample(ctx, sampleDegraded())
	if len(sent) != 1 {
		t.Fatalf("expected 1 firing notification, got %d", len(sent))
	}
	contains(t, sent[0].Get("title"), "[ALERT]", "node-1", "systemctl:system")

	// Steady-state unhealthy samples (repeat=0) => deduplicated, still 1 notification.
	clk.Advance(15 * time.Second)
	engine.ProcessSample(ctx, sampleDegraded())
	clk.Advance(15 * time.Second)
	engine.ProcessSample(ctx, sampleDegraded())
	if len(sent) != 1 {
		t.Fatalf("expected steady-state deduplication (1 sent), got %d", len(sent))
	}

	// 1 healthy sample increments recovery counter to 1 without resolving.
	clk.Advance(15 * time.Second)
	engine.ProcessSample(ctx, sampleRunning())
	snap = engine.Snapshot()
	equal(t, snap.Alerts[0].State, alerting.StateFiring)
	if snap.Alerts[0].ConsecutiveRecoveries != 1 || len(sent) != 1 {
		t.Fatalf("expected consecutive_recoveries=1 and still 1 sent; got %+v sent=%d", snap.Alerts[0], len(sent))
	}

	// Unhealthy sample resets recovery counter to 0 WITHOUT duplicate firing notification.
	clk.Advance(15 * time.Second)
	engine.ProcessSample(ctx, sampleDegraded())
	snap = engine.Snapshot()
	equal(t, snap.Alerts[0].State, alerting.StateFiring)
	if snap.Alerts[0].ConsecutiveRecoveries != 0 || len(sent) != 1 {
		t.Fatalf("expected recovery counter reset without duplicate firing alert; got %+v sent=%d", snap.Alerts[0], len(sent))
	}

	// Two consecutive healthy samples resolve alert and send 1 recovery notification.
	clk.Advance(15 * time.Second)
	engine.ProcessSample(ctx, sampleRunning())
	if len(sent) != 1 {
		t.Fatalf("expected no recovery yet after 1/2 healthy samples, got %d", len(sent))
	}
	clk.Advance(15 * time.Second)
	engine.ProcessSample(ctx, sampleRunning())
	snap = engine.Snapshot()
	equal(t, snap.Alerts[0].State, alerting.StateOK)
	if snap.ActiveAlerts != 0 || len(sent) != 2 {
		t.Fatalf("expected resolved state and 2 total notifications, got active=%d sent=%d", snap.ActiveAlerts, len(sent))
	}
	contains(t, sent[1].Get("title"), "[RESOLVED]", "node-1")
}

// @satisfies TST-058 DES-122 REQ-083 REQ-084
func TestAlertingCooldownRepeatRateCapAndRecoveryGating(t *testing.T) {
	var mu sync.Mutex
	var sent []url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		cp := url.Values{}
		for k, v := range r.PostForm {
			cp[k] = append([]string(nil), v...)
		}
		mu.Lock()
		sent = append(sent, cp)
		mu.Unlock()
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer srv.Close()

	clk := newFakeClock(time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC))
	engine := alerting.NewEngine(alerting.EngineOptions{
		Config: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			Cooldown:                300 * time.Second,
			RepeatInterval:          120 * time.Second,
			MaxNotificationsPerHour: 3,
			PushoverToken:           "tok-anti",
			PushoverUser:            "usr-anti",
			PushoverPriority:        1,
		},
		Client:        alerting.NewPushoverClient(srv.URL, srv.Client()),
		Hostname:      "node-2",
		Now:           clk.Now,
		EventCapacity: 5,
	})
	ctx := context.Background()

	// t=0: firing sent (count=1/3).
	engine.ProcessSample(ctx, sampleDegraded())
	if len(sent) != 1 {
		t.Fatalf("expected 1st firing sent, got %d", len(sent))
	}

	// t=60s: resolved sent because firing was previously sent (count=2/3).
	clk.Advance(60 * time.Second)
	engine.ProcessSample(ctx, sampleRunning())
	if len(sent) != 2 {
		t.Fatalf("expected recovery sent after firing, got %d", len(sent))
	}

	// t=100s: flap within 300s cooldown => firing suppressed!
	clk.Advance(40 * time.Second)
	engine.ProcessSample(ctx, sampleDegraded())
	if len(sent) != 2 {
		t.Fatalf("expected flap firing suppressed by cooldown, got %d", len(sent))
	}
	snap := engine.Snapshot()
	equal(t, snap.LastDeliveryStatus, alerting.DeliverySuppressed)
	contains(t, snap.RecentEvents[0].Reason, "cooldown active")

	// t=120s: resolve after suppressed firing => NO recovery notification emitted (REQ-084)!
	clk.Advance(20 * time.Second)
	engine.ProcessSample(ctx, sampleRunning())
	if len(sent) != 2 {
		t.Fatalf("expected no recovery notification when firing was not sent, got %d", len(sent))
	}

	// t=360s: cooldown elapsed => firing sent (count=3/3, hitting hourly rate cap!).
	clk.Advance(240 * time.Second)
	engine.ProcessSample(ctx, sampleDegraded())
	if len(sent) != 3 {
		t.Fatalf("expected firing sent after cooldown expiry, got %d", len(sent))
	}

	// t=500s: repeat-interval (120s) elapsed while still firing, but hourly cap (3/3) reached => suppressed!
	clk.Advance(140 * time.Second)
	engine.ProcessSample(ctx, sampleDegraded())
	if len(sent) != 3 {
		t.Fatalf("expected repeat suppressed by hourly rate cap, got %d", len(sent))
	}
	snap = engine.Snapshot()
	equal(t, snap.LastDeliveryStatus, alerting.DeliverySuppressed)
	contains(t, snap.RecentEvents[0].Reason, "hourly rate limit reached")

	// Advance +61m so sliding window prunes old timestamps => repeat reminder now sends!
	clk.Advance(61 * time.Minute)
	engine.ProcessSample(ctx, sampleDegraded())
	if len(sent) != 4 {
		t.Fatalf("expected repeat sent after sliding hour window pruned, got %d", len(sent))
	}
	contains(t, sent[3].Get("title"), "[ONGOING]")

	// Verify bounded event ring buffer capacity (5).
	snap = engine.Snapshot()
	if len(snap.RecentEvents) > 5 {
		t.Fatalf("expected bounded recent_events <= 5, got %d", len(snap.RecentEvents))
	}
}

// @satisfies TST-059 CTN-020 CTN-021 DES-123 REQ-085 REQ-086
func TestPushoverClientPayloadPriority2MissingCredsErrorsAndRedaction(t *testing.T) {
	// Default endpoint must be hardcoded to production Pushover v1 URL (CTN-021).
	defClient := alerting.NewPushoverClient("", nil)
	equal(t, defClient.Endpoint(), "https://api.pushover.net/1/messages.json")

	const (
		tok = "secret-token-xyz-999"
		usr = "secret-user-abc-888"
	)

	// 1) Verify form-encoded fields for normal priority (no retry/expire) and priority=2 (retry=60, expire=1800).
	var gotContentType string
	var gotForms []url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		_ = r.ParseForm()
		cp := url.Values{}
		for k, v := range r.PostForm {
			cp[k] = append([]string(nil), v...)
		}
		gotForms = append(gotForms, cp)
		_, _ = w.Write([]byte(`{"status":1,"request":"ok"}`))
	}))
	defer srv.Close()

	client := alerting.NewPushoverClient(srv.URL, srv.Client())
	ts := time.Date(2026, 12, 15, 12, 30, 0, 0, time.UTC)

	if err := client.Send(context.Background(), tok, usr, alerting.PushoverMessage{
		Title:     "Normal Alert",
		Message:   "state degraded",
		Priority:  -2,
		Timestamp: ts,
	}); err != nil {
		t.Fatal(err)
	}
	if err := client.Send(context.Background(), tok, usr, alerting.PushoverMessage{
		Title:     "Emergency Alert",
		Message:   "state offline",
		Priority:  2,
		Timestamp: ts,
	}); err != nil {
		t.Fatal(err)
	}

	contains(t, gotContentType, "application/x-www-form-urlencoded")
	equal(t, gotForms[0].Get("token"), tok)
	equal(t, gotForms[0].Get("user"), usr)
	equal(t, gotForms[0].Get("priority"), "-2")
	equal(t, gotForms[0].Get("timestamp"), "1797337800")
	equal(t, gotForms[0].Get("retry"), "")
	equal(t, gotForms[0].Get("expire"), "")

	equal(t, gotForms[1].Get("priority"), "2")
	equal(t, gotForms[1].Get("retry"), "60")
	equal(t, gotForms[1].Get("expire"), "1800")

	// 2) Verify missing credentials skip delivery with warning log and recorded skipped status.
	calledWhenSkipped := false
	skipSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calledWhenSkipped = true
		w.WriteHeader(http.StatusOK)
	}))
	defer skipSrv.Close()

	skipLogs := &alertingLogCapture{}
	skipEngine := alerting.NewEngine(alerting.EngineOptions{
		Config: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			MaxNotificationsPerHour: 10,
			PushoverToken:           "",
			PushoverUser:            usr,
		},
		Client: alerting.NewPushoverClient(skipSrv.URL, skipSrv.Client()),
		Logger: skipLogs,
	})
	skipEngine.ProcessSample(context.Background(), sampleDegraded())
	if calledWhenSkipped {
		t.Fatal("Pushover HTTP endpoint must not be called when token is empty")
	}
	skipSnap := skipEngine.Snapshot()
	if skipSnap.PushoverConfigured {
		t.Fatal("expected pushover_configured=false when token is empty")
	}
	equal(t, skipSnap.LastDeliveryStatus, alerting.DeliverySkipped)
	contains(t, skipLogs.Joined(), "WARNING", "pushover credentials not configured")
	if strings.Contains(skipLogs.Joined(), usr) {
		t.Fatalf("user secret leaked into skip log: %s", skipLogs.Joined())
	}

	// 3) Verify API error echoing secrets is sanitized everywhere (error, snapshot, logs) without crashing engine.
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprintf(w, `{"status":0,"errors":["invalid token %s for user %s"]}`, tok, usr)
	}))
	defer errSrv.Close()

	errLogs := &alertingLogCapture{}
	errEngine := alerting.NewEngine(alerting.EngineOptions{
		Config: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			MaxNotificationsPerHour: 10,
			PushoverToken:           tok,
			PushoverUser:            usr,
		},
		Client: alerting.NewPushoverClient(errSrv.URL, errSrv.Client()),
		Logger: errLogs,
	})
	errEngine.ProcessSample(context.Background(), sampleDegraded())
	errSnap := errEngine.Snapshot()
	equal(t, errSnap.LastDeliveryStatus, alerting.DeliveryFailed)
	contains(t, errSnap.LastDeliveryError, "[REDACTED]")
	for _, surface := range []string{errSnap.LastDeliveryError, errSnap.RecentEvents[0].Reason, errLogs.Joined()} {
		if strings.Contains(surface, tok) || strings.Contains(surface, usr) {
			t.Fatalf("secret leaked in failure surface: %s", surface)
		}
	}
}

func makeTestSubscriber(t *testing.T, endpoint string) (*ecdh.PrivateKey, []byte, alerting.WebPushSubscription) {
	t.Helper()
	priv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	if _, err := rand.Read(auth); err != nil {
		t.Fatal(err)
	}
	return priv, auth, alerting.WebPushSubscription{
		Endpoint: endpoint,
		Keys: alerting.WebPushKeys{
			P256DH: base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes()),
			Auth:   base64.RawURLEncoding.EncodeToString(auth),
		},
	}
}

func testHKDFSHA256(salt, ikm, info []byte, length int) []byte {
	ex := hmac.New(sha256.New, salt)
	_, _ = ex.Write(ikm)
	prk := ex.Sum(nil)
	out := make([]byte, 0, length)
	var prev []byte
	for c := byte(1); len(out) < length; c++ {
		m := hmac.New(sha256.New, prk)
		_, _ = m.Write(prev)
		_, _ = m.Write(info)
		_, _ = m.Write([]byte{c})
		prev = m.Sum(nil)
		out = append(out, prev...)
	}
	return out[:length]
}

func decryptAES128GCM(t *testing.T, uaPriv *ecdh.PrivateKey, authSecret, body []byte) []byte {
	t.Helper()
	if len(body) < 86+17 {
		t.Fatalf("aes128gcm body too short: %d", len(body))
	}
	salt := body[0:16]
	rs := binary.BigEndian.Uint32(body[16:20])
	if rs < 18 {
		t.Fatalf("invalid aes128gcm record size: %d", rs)
	}
	idLen := int(body[20])
	if idLen != 65 {
		t.Fatalf("expected 65-byte P-256 keyid, got %d", idLen)
	}
	asPubBytes := body[21:86]
	ciphertext := body[86:]

	asPub, err := ecdh.P256().NewPublicKey(asPubBytes)
	if err != nil {
		t.Fatalf("parse ephemeral sender public key: %v", err)
	}
	ecdhSecret, err := uaPriv.ECDH(asPub)
	if err != nil {
		t.Fatalf("compute ECDH: %v", err)
	}
	uaPubBytes := uaPriv.PublicKey().Bytes()
	keyInfo := append([]byte("WebPush: info\x00"), uaPubBytes...)
	keyInfo = append(keyInfo, asPubBytes...)
	ikm := testHKDFSHA256(authSecret, ecdhSecret, keyInfo, 32)
	cek := testHKDFSHA256(salt, ikm, []byte("Content-Encoding: aes128gcm\x00"), 16)
	nonce := testHKDFSHA256(salt, ikm, []byte("Content-Encoding: nonce\x00"), 12)

	block, err := aes.NewCipher(cek)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	plainRecord, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		t.Fatalf("AES-128-GCM decrypt failed: %v", err)
	}
	// Strip trailing 0x00 padding and final 0x02 delimiter per RFC 8188.
	end := len(plainRecord) - 1
	for end >= 0 && plainRecord[end] == 0x00 {
		end--
	}
	if end < 0 || plainRecord[end] != 0x02 {
		t.Fatalf("missing RFC 8188 0x02 final record delimiter")
	}
	return plainRecord[:end]
}

// @satisfies TST-064 DES-127 REQ-090 REQ-091
func TestWebPushStoreLifecyclePermissionsAndDeduplication(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state", "webpush.json")

	store1, err := alerting.NewWebPushStore(statePath)
	if err != nil {
		t.Fatal(err)
	}
	pub1 := store1.PublicKey()
	if pub1 == "" {
		t.Fatal("expected generated VAPID public key")
	}

	// File permissions must be 0600 and parent dir 0700.
	fi, err := os.Stat(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("expected webpush.json permissions 0600, got %o", fi.Mode().Perm())
	}
	di, err := os.Stat(filepath.Dir(statePath))
	if err != nil {
		t.Fatal(err)
	}
	if di.Mode().Perm() != 0o700 {
		t.Fatalf("expected parent dir permissions 0700, got %o", di.Mode().Perm())
	}

	// Add subscription and verify deduplication by endpoint.
	_, _, subA := makeTestSubscriber(t, "https://push.example/a")
	created, err := store1.Subscribe(subA)
	if err != nil || !created {
		t.Fatalf("first subscribe failed: created=%v err=%v", created, err)
	}
	_, _, subAUpdated := makeTestSubscriber(t, "https://push.example/a")
	created, err = store1.Subscribe(subAUpdated)
	if err != nil || created {
		t.Fatalf("duplicate endpoint must update without creating new entry: created=%v err=%v", created, err)
	}
	if store1.SubscriberCount() != 1 {
		t.Fatalf("expected subscriber count 1 after dedup, got %d", store1.SubscriberCount())
	}

	// Reload from disk: VAPID keypair and updated subscription must persist verbatim.
	store2, err := alerting.NewWebPushStore(statePath)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, store2.PublicKey(), pub1)
	if store2.SubscriberCount() != 1 {
		t.Fatalf("expected 1 persisted subscriber, got %d", store2.SubscriberCount())
	}
	equal(t, store2.Subscriptions()[0].Keys.Auth, subAUpdated.Keys.Auth)

	// Unsubscribe removes endpoint and persists.
	removed, err := store2.Unsubscribe("https://push.example/a")
	if err != nil || !removed {
		t.Fatalf("unsubscribe failed: removed=%v err=%v", removed, err)
	}
	if store2.SubscriberCount() != 0 {
		t.Fatalf("expected 0 subscribers after unsubscribe, got %d", store2.SubscriberCount())
	}
}

// @satisfies TST-065 CTN-018 CTN-020 DES-128 REQ-094
func TestWebPushProtocolVAPIDSignatureAES128GCMRoundTripAndPruning(t *testing.T) {
	store, err := alerting.NewWebPushStore(filepath.Join(t.TempDir(), "webpush.json"))
	if err != nil {
		t.Fatal(err)
	}

	var (
		gotAuthHeader string
		gotEncoding   string
		gotTTL        string
		gotUrgency    string
		gotBody       []byte
	)
	pushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			gotAuthHeader = r.Header.Get("Authorization")
			gotEncoding = r.Header.Get("Content-Encoding")
			gotTTL = r.Header.Get("TTL")
			gotUrgency = r.Header.Get("Urgency")
			gotBody, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusCreated)
		case "/gone":
			w.WriteHeader(http.StatusGone)
		case "/echo-secrets":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = fmt.Fprintf(w, "leaked=%s", strings.Join(store.Secrets(), ","))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer pushSrv.Close()

	uaPriv, uaAuth, subOK := makeTestSubscriber(t, pushSrv.URL+"/ok")
	if _, err := store.Subscribe(subOK); err != nil {
		t.Fatal(err)
	}

	wpClient := alerting.NewWebPushClient(pushSrv.Client())
	wantPayload := alerting.WebPushPayload{
		Title:     "[ALERT] host-1 (systemctl:system)",
		Body:      "Host: host-1\nState: degraded",
		Tag:       "systemmonitor:systemctl:system",
		EventType: alerting.EventFiring,
		Key:       "systemctl:system",
		State:     monitoring.StateDegraded,
		Timestamp: "2026-12-15T12:00:00Z",
		URL:       "/",
	}
	if err := wpClient.Send(context.Background(), store, "mailto:ops@example.com", subOK, wantPayload); err != nil {
		t.Fatalf("WebPushClient.Send failed: %v", err)
	}

	// Verify RFC 8291/8188 headers and full decryption round-trip.
	equal(t, gotEncoding, "aes128gcm")
	equal(t, gotTTL, "86400")
	equal(t, gotUrgency, "high")

	decrypted := decryptAES128GCM(t, uaPriv, uaAuth, gotBody)
	var gotPayload alerting.WebPushPayload
	if err := json.Unmarshal(decrypted, &gotPayload); err != nil {
		t.Fatalf("unmarshal decrypted Web Push JSON: %v", err)
	}
	equal(t, gotPayload.Title, wantPayload.Title)
	equal(t, gotPayload.Body, wantPayload.Body)
	equal(t, gotPayload.Tag, wantPayload.Tag)

	// Verify RFC 8292 Authorization header format and ES256 signature.
	if !strings.HasPrefix(gotAuthHeader, "vapid t=") || !strings.Contains(gotAuthHeader, ", k=") {
		t.Fatalf("unexpected Authorization header: %s", gotAuthHeader)
	}
	parts := strings.Split(strings.TrimPrefix(gotAuthHeader, "vapid t="), ", k=")
	if len(parts) != 2 {
		t.Fatalf("malformed vapid header: %s", gotAuthHeader)
	}
	jwtStr, pubB64 := parts[0], parts[1]
	equal(t, pubB64, store.PublicKey())

	jwtParts := strings.Split(jwtStr, ".")
	if len(jwtParts) != 3 {
		t.Fatalf("expected 3 JWT segments, got %d", len(jwtParts))
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(jwtParts[0])
	if err != nil {
		t.Fatal(err)
	}
	claimsBytes, err := base64.RawURLEncoding.DecodeString(jwtParts[1])
	if err != nil {
		t.Fatal(err)
	}
	sigBytes, err := base64.RawURLEncoding.DecodeString(jwtParts[2])
	if err != nil || len(sigBytes) != 64 {
		t.Fatalf("invalid ES256 signature bytes: len=%d err=%v", len(sigBytes), err)
	}

	var hdr map[string]string
	_ = json.Unmarshal(headerBytes, &hdr)
	equal(t, hdr["alg"], "ES256")
	equal(t, hdr["typ"], "JWT")

	var claims map[string]any
	_ = json.Unmarshal(claimsBytes, &claims)
	parsedSrv, _ := url.Parse(pushSrv.URL)
	equal(t, claims["aud"].(string), parsedSrv.Scheme+"://"+parsedSrv.Host)
	equal(t, claims["sub"].(string), "mailto:ops@example.com")

	pubBytes, _ := base64.RawURLEncoding.DecodeString(pubB64)
	pubKey := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     new(big.Int).SetBytes(pubBytes[1:33]),
		Y:     new(big.Int).SetBytes(pubBytes[33:65]),
	}
	digest := sha256.Sum256([]byte(jwtParts[0] + "." + jwtParts[1]))
	rVal := new(big.Int).SetBytes(sigBytes[0:32])
	sVal := new(big.Int).SetBytes(sigBytes[32:64])
	if !ecdsa.Verify(pubKey, digest[:], rVal, sVal) {
		t.Fatal("VAPID ES256 signature verification failed")
	}

	// Verify HTTP 410 and 404 return ErrSubscriptionGone.
	_, _, subGone := makeTestSubscriber(t, pushSrv.URL+"/gone")
	err = wpClient.Send(context.Background(), store, alerting.DefaultWebPushSubject, subGone, wantPayload)
	if !errors.Is(err, alerting.ErrSubscriptionGone) {
		t.Fatalf("expected ErrSubscriptionGone on 410, got %v", err)
	}
	_, _, subNotFound := makeTestSubscriber(t, pushSrv.URL+"/missing")
	err = wpClient.Send(context.Background(), store, alerting.DefaultWebPushSubject, subNotFound, wantPayload)
	if !errors.Is(err, alerting.ErrSubscriptionGone) {
		t.Fatalf("expected ErrSubscriptionGone on 404, got %v", err)
	}

	// Verify secret redaction when server echoes VAPID private key, auth, or p256dh.
	_, _, subEcho := makeTestSubscriber(t, pushSrv.URL+"/echo-secrets")
	_, _ = store.Subscribe(subEcho)
	err = wpClient.Send(context.Background(), store, alerting.DefaultWebPushSubject, subEcho, wantPayload)
	if err == nil {
		t.Fatal("expected error from HTTP 500 push endpoint")
	}
	contains(t, err.Error(), "[REDACTED]")
	for _, secret := range store.Secrets() {
		if secret != "" && strings.Contains(err.Error(), secret) {
			t.Fatalf("web push secret leaked in returned error: %s", err.Error())
		}
	}
}

// @satisfies TST-066 DES-129 CTN-020 REQ-085 REQ-086 REQ-094
func TestAlertingParallelPushoverAndWebPushFaultIsolationAndPruning(t *testing.T) {
	const (
		tok = "tok-parallel-secret"
		usr = "usr-parallel-secret"
	)

	var (
		mu             sync.Mutex
		pushoverHits   int
		webPushHits    int
		pushoverStatus = http.StatusOK
		webPushStatus  = http.StatusCreated
	)

	pushoverSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		pushoverHits++
		code := pushoverStatus
		mu.Unlock()
		if code != http.StatusOK {
			w.WriteHeader(code)
			_, _ = fmt.Fprintf(w, `{"status":0,"errors":["failed for %s %s"]}`, tok, usr)
			return
		}
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer pushoverSrv.Close()

	webPushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		webPushHits++
		code := webPushStatus
		mu.Unlock()
		w.WriteHeader(code)
	}))
	defer webPushSrv.Close()

	store, err := alerting.NewWebPushStore(filepath.Join(t.TempDir(), "webpush.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, _, sub := makeTestSubscriber(t, webPushSrv.URL+"/sub1")
	if _, err := store.Subscribe(sub); err != nil {
		t.Fatal(err)
	}

	clk := newFakeClock(time.Date(2026, 12, 15, 14, 0, 0, 0, time.UTC))
	logs := &alertingLogCapture{}
	engine := alerting.NewEngine(alerting.EngineOptions{
		Config: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			Cooldown:                0,
			RepeatInterval:          0,
			MaxNotificationsPerHour: 20,
			PushoverToken:           tok,
			PushoverUser:            usr,
			WebPushEnabled:          true,
			WebPushSubject:          alerting.DefaultWebPushSubject,
		},
		Client:        alerting.NewPushoverClient(pushoverSrv.URL, pushoverSrv.Client()),
		WebPushClient: alerting.NewWebPushClient(webPushSrv.Client()),
		WebPushStore:  store,
		Hostname:      "node-parallel",
		Now:           clk.Now,
		Logger:        logs,
	})

	// 1) Both Pushover and Web Push deliver in parallel on firing.
	engine.ProcessSample(context.Background(), sampleDegraded())
	if pushoverHits != 1 || webPushHits != 1 {
		t.Fatalf("expected parallel delivery (pushover=1, webpush=1), got (%d, %d)", pushoverHits, webPushHits)
	}
	snap := engine.Snapshot()
	equal(t, snap.LastDeliveryStatus, alerting.DeliverySent)
	equal(t, snap.RecentEvents[0].Channels, "pushover,webpush")
	if !snap.WebPushEnabled || snap.WebPushSubscribers != 1 {
		t.Fatalf("unexpected web push snapshot fields: enabled=%v subs=%d", snap.WebPushEnabled, snap.WebPushSubscribers)
	}

	// 2) Fault isolation: Pushover returns 500 while Web Push succeeds on recovery.
	mu.Lock()
	pushoverStatus = http.StatusInternalServerError
	mu.Unlock()
	clk.Advance(time.Minute)
	engine.ProcessSample(context.Background(), sampleRunning())
	if pushoverHits != 2 || webPushHits != 2 {
		t.Fatalf("expected both channels attempted on recovery, got (%d, %d)", pushoverHits, webPushHits)
	}
	snap = engine.Snapshot()
	equal(t, snap.LastDeliveryStatus, alerting.DeliverySent)
	equal(t, snap.RecentEvents[0].Channels, "webpush")
	contains(t, snap.LastDeliveryError, "[REDACTED]")
	if strings.Contains(snap.LastDeliveryError, tok) || strings.Contains(logs.Joined(), tok) {
		t.Fatalf("Pushover secret leaked during partial failure")
	}

	// 3) Fault isolation + 410 pruning: Web Push returns 410 Gone while Pushover succeeds.
	mu.Lock()
	pushoverStatus = http.StatusOK
	webPushStatus = http.StatusGone
	mu.Unlock()
	clk.Advance(time.Minute)
	engine.ProcessSample(context.Background(), sampleDegraded())
	snap = engine.Snapshot()
	equal(t, snap.LastDeliveryStatus, alerting.DeliverySent)
	equal(t, snap.RecentEvents[0].Channels, "pushover")
	if snap.WebPushSubscribers != 0 || store.SubscriberCount() != 0 {
		t.Fatalf("expected 410 subscription to be pruned automatically, remaining=%d", store.SubscriberCount())
	}
}

// @satisfies TST-080 PRJ-019 CTN-020 DES-143 REQ-118 REQ-119 REQ-120 REQ-121
func TestAlertingNotifyLifecycle(t *testing.T) {
	const (
		tok = "tok-lifecycle-secret-123"
		usr = "usr-lifecycle-secret-456"
	)

	type wpRecord struct {
		urgency string
		payload alerting.WebPushPayload
	}

	var (
		mu             sync.Mutex
		pushoverForms  []url.Values
		wpRecords      []wpRecord
		pushoverStatus = http.StatusOK
		webPushStatus  = http.StatusCreated
	)

	pushoverSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		vals, _ := url.ParseQuery(string(body))
		mu.Lock()
		code := pushoverStatus
		pushoverForms = append(pushoverForms, vals)
		mu.Unlock()
		if code != http.StatusOK {
			w.WriteHeader(code)
			_, _ = fmt.Fprintf(w, `{"status":0,"errors":["pushover fail %s %s"]}`, tok, usr)
			return
		}
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer pushoverSrv.Close()

	store, err := alerting.NewWebPushStore(filepath.Join(t.TempDir(), "webpush-lifecycle.json"))
	if err != nil {
		t.Fatal(err)
	}

	var uaPriv *ecdh.PrivateKey
	var uaAuth []byte
	webPushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		urgency := r.Header.Get("Urgency")
		mu.Lock()
		code := webPushStatus
		mu.Unlock()
		if code >= 200 && code < 300 {
			decrypted := decryptAES128GCM(t, uaPriv, uaAuth, body)
			var p alerting.WebPushPayload
			if uErr := json.Unmarshal(decrypted, &p); uErr != nil {
				t.Errorf("unmarshal decrypted lifecycle payload: %v", uErr)
			}
			mu.Lock()
			wpRecords = append(wpRecords, wpRecord{urgency: urgency, payload: p})
			mu.Unlock()
		}
		w.WriteHeader(code)
	}))
	defer webPushSrv.Close()

	var sub alerting.WebPushSubscription
	uaPriv, uaAuth, sub = makeTestSubscriber(t, webPushSrv.URL+"/lifecycle-sub")
	if _, err := store.Subscribe(sub); err != nil {
		t.Fatal(err)
	}

	clk := newFakeClock(time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC))
	logs := &alertingLogCapture{}
	baseCfg := alerting.Config{
		Enabled:                 true,
		FailThreshold:           1,
		RecoveryThreshold:       1,
		Cooldown:                5 * time.Minute,
		RepeatInterval:          0,
		MaxNotificationsPerHour: 1,
		PushoverToken:           tok,
		PushoverUser:            usr,
		PushoverPriority:        2, // Must be clamped to 0 for lifecycle notifications.
		WebPushEnabled:          true,
		WebPushSubject:          alerting.DefaultWebPushSubject,
	}

	engine := alerting.NewEngine(alerting.EngineOptions{
		Config:        baseCfg,
		Client:        alerting.NewPushoverClient(pushoverSrv.URL, pushoverSrv.Client()),
		WebPushClient: alerting.NewWebPushClient(webPushSrv.Client()),
		WebPushStore:  store,
		Hostname:      "node-life",
		Now:           clk.Now,
		Logger:        logs,
	})

	// 1) Startup notification via NotifyLifecycle with priority 2 clamped to 0, zero Alerts entries, and normal Web Push urgency.
	engine.NotifyLifecycle(context.Background(), alerting.EventStartup, "Service started (program=systemmonitor, version=0.2.0, pid=42, listen=http://127.0.0.1:8080)")

	mu.Lock()
	if len(pushoverForms) != 1 {
		t.Fatalf("expected 1 pushover startup form, got %d", len(pushoverForms))
	}
	startForm := pushoverForms[0]
	if len(wpRecords) != 1 {
		t.Fatalf("expected 1 webpush startup record, got %d", len(wpRecords))
	}
	startWP := wpRecords[0]
	mu.Unlock()

	equal(t, startForm.Get("token"), tok)
	equal(t, startForm.Get("user"), usr)
	equal(t, startForm.Get("priority"), "0")
	equal(t, startForm.Get("retry"), "")
	equal(t, startForm.Get("expire"), "")
	contains(t, startForm.Get("title"), "[STARTUP]", "node-life", alerting.LifecycleKey)
	contains(t, startForm.Get("message"), "Event: startup", "pid=42")

	equal(t, startWP.urgency, "normal")
	equal(t, startWP.payload.EventType, alerting.EventStartup)
	equal(t, startWP.payload.Key, alerting.LifecycleKey)
	equal(t, startWP.payload.Tag, "systemmonitor:service:lifecycle:startup")

	snap := engine.Snapshot()
	if len(snap.Alerts) != 0 {
		t.Fatalf("lifecycle notification must not create Alerts entries, got %+v", snap.Alerts)
	}
	if snap.NotificationsLastHour != 0 {
		t.Fatalf("expected 0 NotificationsLastHour after lifecycle startup, got %d", snap.NotificationsLastHour)
	}
	equal(t, snap.LastDeliveryStatus, alerting.DeliverySent)
	if len(snap.RecentEvents) != 1 {
		t.Fatalf("expected 1 recent event, got %d", len(snap.RecentEvents))
	}
	equal(t, snap.RecentEvents[0].Key, alerting.LifecycleKey)
	equal(t, snap.RecentEvents[0].Module, alerting.LifecycleModule)
	equal(t, snap.RecentEvents[0].Type, alerting.EventStartup)
	equal(t, snap.RecentEvents[0].Channels, "pushover,webpush")

	// 2) Saturate hourly alert budget (max=1) with a real monitoring alert, then verify reload and shutdown bypass cap & hysteresis.
	clk.Advance(time.Second)
	engine.ProcessSample(context.Background(), sampleDegraded())
	snap = engine.Snapshot()
	if snap.NotificationsLastHour != 1 || len(snap.Alerts) != 1 {
		t.Fatalf("expected 1 hourly notification and 1 alert key, got hourly=%d alerts=%d", snap.NotificationsLastHour, len(snap.Alerts))
	}

	// Set negative Pushover priority (-2) and confirm it is preserved without upward clamping.
	negCfg := baseCfg
	negCfg.PushoverPriority = -2
	engine.UpdateConfig(negCfg)

	// Exercise Engine.Run loop with EnqueueLifecycle (reload) and EnqueueLifecycleWait (shutdown).
	runCtx, cancelRun := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		engine.Run(runCtx, nil)
	}()

	clk.Advance(time.Second)
	if !engine.EnqueueLifecycle(alerting.EventReload, "Service configuration reloaded") {
		t.Fatal("EnqueueLifecycle(reload) returned false")
	}
	clk.Advance(time.Second)
	if !engine.EnqueueLifecycleWait(context.Background(), alerting.EventShutdown, "Service shutting down") {
		t.Fatal("EnqueueLifecycleWait(shutdown) returned false")
	}
	cancelRun()
	<-runDone

	mu.Lock()
	// 1 startup + 1 firing alert + 1 reload + 1 shutdown = 4 Pushover deliveries.
	if len(pushoverForms) != 4 {
		t.Fatalf("expected 4 pushover forms, got %d", len(pushoverForms))
	}
	reloadForm := pushoverForms[2]
	shutdownForm := pushoverForms[3]
	if len(wpRecords) != 4 {
		t.Fatalf("expected 4 webpush records, got %d", len(wpRecords))
	}
	reloadWP := wpRecords[2]
	shutdownWP := wpRecords[3]
	mu.Unlock()

	equal(t, reloadForm.Get("priority"), "-2")
	contains(t, reloadForm.Get("title"), "[RELOAD]", alerting.LifecycleKey)
	equal(t, shutdownForm.Get("priority"), "-2")
	contains(t, shutdownForm.Get("title"), "[SHUTDOWN]", alerting.LifecycleKey)

	equal(t, reloadWP.urgency, "normal")
	equal(t, reloadWP.payload.Tag, "systemmonitor:service:lifecycle:reload")
	equal(t, shutdownWP.urgency, "normal")
	equal(t, shutdownWP.payload.Tag, "systemmonitor:service:lifecycle:shutdown")

	snap = engine.Snapshot()
	if snap.NotificationsLastHour != 1 {
		t.Fatalf("lifecycle events must not consume hourly alert budget, got %d", snap.NotificationsLastHour)
	}
	if len(snap.Alerts) != 1 {
		t.Fatalf("expected only 1 monitoring alert key, got %+v", snap.Alerts)
	}

	// 3) Alerting disabled suppresses lifecycle notifications completely (no HTTP calls, no new events).
	disCfg := baseCfg
	disCfg.Enabled = false
	engine.UpdateConfig(disCfg)
	eventsBefore := len(engine.Snapshot().RecentEvents)
	engine.NotifyLifecycle(context.Background(), alerting.EventStartup, "should not send")
	mu.Lock()
	if len(pushoverForms) != 4 || len(wpRecords) != 4 {
		t.Fatalf("disabled alerting must suppress lifecycle notifications, got pushover=%d webpush=%d", len(pushoverForms), len(wpRecords))
	}
	mu.Unlock()
	if len(engine.Snapshot().RecentEvents) != eventsBefore {
		t.Fatalf("disabled alerting must not record lifecycle events: before=%d after=%d", eventsBefore, len(engine.Snapshot().RecentEvents))
	}

	// 4) Unconfigured (enabled=true, no Pushover creds, webpush disabled) records DeliverySkipped.
	unconfCfg := baseCfg
	unconfCfg.PushoverToken = ""
	unconfCfg.PushoverUser = ""
	unconfCfg.WebPushEnabled = false
	engine.UpdateConfig(unconfCfg)
	clk.Advance(time.Second)
	engine.NotifyLifecycle(context.Background(), alerting.EventReload, "no channels configured")
	snap = engine.Snapshot()
	equal(t, snap.LastDeliveryStatus, alerting.DeliverySkipped)
	equal(t, snap.RecentEvents[0].Key, alerting.LifecycleKey)
	equal(t, snap.RecentEvents[0].Type, alerting.EventReload)
	equal(t, snap.RecentEvents[0].DeliveryStatus, alerting.DeliverySkipped)

	// 5) Fault isolation + secret redaction (Pushover 500 echoing secrets while Web Push succeeds; secret in detail scrubbed).
	engine.UpdateConfig(baseCfg)
	mu.Lock()
	pushoverStatus = http.StatusInternalServerError
	mu.Unlock()
	clk.Advance(time.Second)
	engine.NotifyLifecycle(context.Background(), alerting.EventReload, "detail with leaked "+tok)
	snap = engine.Snapshot()
	equal(t, snap.LastDeliveryStatus, alerting.DeliverySent)
	equal(t, snap.RecentEvents[0].Channels, "webpush")
	contains(t, snap.LastDeliveryError, "[REDACTED]")
	contains(t, snap.RecentEvents[0].Detail, "[REDACTED]")
	if strings.Contains(snap.LastDeliveryError, tok) || strings.Contains(snap.LastDeliveryError, usr) ||
		strings.Contains(snap.RecentEvents[0].Detail, tok) || strings.Contains(logs.Joined(), tok) || strings.Contains(logs.Joined(), usr) {
		t.Fatalf("secret leaked in lifecycle event or logs: err=%q detail=%q logs=%q", snap.LastDeliveryError, snap.RecentEvents[0].Detail, logs.Joined())
	}

	// 6) Web Push 410 Gone prunes subscription while Pushover succeeds.
	mu.Lock()
	pushoverStatus = http.StatusOK
	webPushStatus = http.StatusGone
	mu.Unlock()
	clk.Advance(time.Second)
	engine.NotifyLifecycle(context.Background(), alerting.EventShutdown, "pruning test")
	snap = engine.Snapshot()
	equal(t, snap.LastDeliveryStatus, alerting.DeliverySent)
	equal(t, snap.RecentEvents[0].Channels, "pushover")
	if snap.WebPushSubscribers != 0 || store.SubscriberCount() != 0 {
		t.Fatalf("expected 410 subscription pruned, snap=%d store=%d", snap.WebPushSubscribers, store.SubscriberCount())
	}
}

// @satisfies TST-084 PRJ-020 CTN-020 DES-148 REQ-130
func TestAlertingUpdateLifecycleNotification(t *testing.T) {
	const (
		tok = "tok-update-secret-999"
		usr = "usr-update-secret-888"
	)

	var (
		mu             sync.Mutex
		pushoverForms  []url.Values
		pushoverStatus = http.StatusOK
		wpUrgencies    []string
		wpPayloads     []alerting.WebPushPayload
	)

	pushoverSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		vals, _ := url.ParseQuery(string(body))
		mu.Lock()
		pushoverForms = append(pushoverForms, vals)
		code := pushoverStatus
		mu.Unlock()
		if code != http.StatusOK {
			w.WriteHeader(code)
			_, _ = w.Write([]byte("pushover error for " + tok + " / " + usr))
			return
		}
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer pushoverSrv.Close()

	statePath := filepath.Join(t.TempDir(), "webpush-update.json")
	store, err := alerting.NewWebPushStore(statePath)
	if err != nil {
		t.Fatal(err)
	}

	var uaPriv *ecdh.PrivateKey
	var uaAuth []byte
	webPushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urgency := r.Header.Get("Urgency")
		body, _ := io.ReadAll(r.Body)
		decrypted := decryptAES128GCM(t, uaPriv, uaAuth, body)
		var payload alerting.WebPushPayload
		if uErr := json.Unmarshal(decrypted, &payload); uErr != nil {
			t.Errorf("unmarshal decrypted update payload: %v", uErr)
		}
		mu.Lock()
		wpUrgencies = append(wpUrgencies, urgency)
		wpPayloads = append(wpPayloads, payload)
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	}))
	defer webPushSrv.Close()

	var sub alerting.WebPushSubscription
	uaPriv, uaAuth, sub = makeTestSubscriber(t, webPushSrv.URL+"/update-sub")
	if _, err := store.Subscribe(sub); err != nil {
		t.Fatal(err)
	}

	clk := newFakeClock(time.Date(2026, 12, 15, 17, 0, 0, 0, time.UTC))
	logs := &alertingLogCapture{}
	baseCfg := alerting.Config{
		Enabled:                 true,
		FailThreshold:           1,
		RecoveryThreshold:       1,
		Cooldown:                5 * time.Minute,
		RepeatInterval:          0,
		MaxNotificationsPerHour: 1,
		PushoverToken:           tok,
		PushoverUser:            usr,
		PushoverPriority:        2, // Must clamp to 0 for EventUpdate.
		WebPushEnabled:          true,
		WebPushSubject:          alerting.DefaultWebPushSubject,
	}

	engine := alerting.NewEngine(alerting.EngineOptions{
		Config:        baseCfg,
		Client:        alerting.NewPushoverClient(pushoverSrv.URL, pushoverSrv.Client()),
		WebPushClient: alerting.NewWebPushClient(webPushSrv.Client()),
		WebPushStore:  store,
		Hostname:      "node-upd",
		Now:           clk.Now,
		Logger:        logs,
	})

	// Saturate hourly budget with a monitoring alert first to confirm EventUpdate bypasses caps and hysteresis.
	engine.ProcessSample(context.Background(), sampleDegraded())
	if engine.Snapshot().NotificationsLastHour != 1 {
		t.Fatalf("expected hourly budget saturated at 1, got %d", engine.Snapshot().NotificationsLastHour)
	}

	runCtx, cancelRun := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		engine.Run(runCtx, nil)
	}()

	clk.Advance(time.Second)
	detail := "Service updated from 0.3.0 to 0.3.1 and restarting (program=systemmonitor, previous_version=0.3.0, new_version=0.3.1, pid=4242, exit_code=75)"
	if !engine.EnqueueLifecycleWait(context.Background(), alerting.EventUpdate, detail) {
		t.Fatal("EnqueueLifecycleWait(EventUpdate) returned false")
	}
	cancelRun()
	<-runDone

	mu.Lock()
	if len(pushoverForms) != 2 {
		t.Fatalf("expected 2 pushover forms (1 alert + 1 update), got %d", len(pushoverForms))
	}
	updForm := pushoverForms[1]
	if len(wpPayloads) != 2 {
		t.Fatalf("expected 2 webpush payloads, got %d", len(wpPayloads))
	}
	updUrgency := wpUrgencies[1]
	updPayload := wpPayloads[1]
	mu.Unlock()

	equal(t, updForm.Get("priority"), "0")
	equal(t, updForm.Get("retry"), "")
	equal(t, updForm.Get("expire"), "")
	contains(t, updForm.Get("title"), "[UPDATE]", "node-upd", alerting.LifecycleKey)
	contains(t, updForm.Get("message"), "Event: update", "0.3.0", "0.3.1", "pid=4242", "exit_code=75")

	equal(t, updUrgency, "normal")
	equal(t, updPayload.EventType, alerting.EventUpdate)
	equal(t, updPayload.Key, alerting.LifecycleKey)
	equal(t, updPayload.Tag, "systemmonitor:service:lifecycle:update")

	snap := engine.Snapshot()
	if snap.NotificationsLastHour != 1 {
		t.Fatalf("EventUpdate must not consume hourly budget, got %d", snap.NotificationsLastHour)
	}
	if len(snap.Alerts) != 1 {
		t.Fatalf("EventUpdate must not add Alerts entries, got %+v", snap.Alerts)
	}
	equal(t, snap.RecentEvents[0].Type, alerting.EventUpdate)
	equal(t, snap.RecentEvents[0].Key, alerting.LifecycleKey)
	equal(t, snap.RecentEvents[0].Channels, "pushover,webpush")

	// Alerting disabled suppresses EventUpdate.
	disCfg := baseCfg
	disCfg.Enabled = false
	engine.UpdateConfig(disCfg)
	engine.NotifyLifecycle(context.Background(), alerting.EventUpdate, "suppressed when disabled")
	mu.Lock()
	if len(pushoverForms) != 2 || len(wpPayloads) != 2 {
		t.Fatalf("disabled alerting must suppress EventUpdate, got pushover=%d webpush=%d", len(pushoverForms), len(wpPayloads))
	}
	mu.Unlock()

	// Secret redaction on error and detail.
	engine.UpdateConfig(baseCfg)
	mu.Lock()
	pushoverStatus = http.StatusInternalServerError
	mu.Unlock()
	clk.Advance(time.Second)
	engine.NotifyLifecycle(context.Background(), alerting.EventUpdate, "update detail leaking "+tok+" "+usr)
	snap = engine.Snapshot()
	equal(t, snap.LastDeliveryStatus, alerting.DeliverySent)
	equal(t, snap.RecentEvents[0].Type, alerting.EventUpdate)
	contains(t, snap.LastDeliveryError, "[REDACTED]")
	contains(t, snap.RecentEvents[0].Detail, "[REDACTED]")
	for _, secret := range []string{tok, usr, sub.Keys.Auth, sub.Keys.P256DH} {
		if strings.Contains(snap.LastDeliveryError, secret) ||
			strings.Contains(snap.RecentEvents[0].Detail, secret) ||
			strings.Contains(logs.Joined(), secret) {
			t.Fatalf("secret %q leaked in EventUpdate output", secret)
		}
	}
}

// @satisfies TST-100 PRJ-024 DES-167 REQ-156
func TestAlertingCertificateExpiringToExpiredEscalation(t *testing.T) {
	var (
		mu    sync.Mutex
		forms []url.Values
	)
	pushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		vals, _ := url.ParseQuery(string(body))
		mu.Lock()
		forms = append(forms, vals)
		mu.Unlock()
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer pushSrv.Close()

	clk := newFakeClock(time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC))
	baseCfg := alerting.Config{
		Enabled:                 true,
		FailThreshold:           2,
		RecoveryThreshold:       2,
		Cooldown:                5 * time.Minute,
		RepeatInterval:          0,
		MaxNotificationsPerHour: 20,
		PushoverToken:           "cert-tok",
		PushoverUser:            "cert-usr",
		PushoverPriority:        1,
		WebPushEnabled:          false,
	}
	engine := alerting.NewEngine(alerting.EngineOptions{
		Config:   baseCfg,
		Client:   alerting.NewPushoverClient(pushSrv.URL, pushSrv.Client()),
		Hostname: "cert-host",
		Now:      clk.Now,
	})

	expiringSample := func() monitoring.Sample {
		return monitoring.Sample{
			Module:  monitoring.CertificatesModuleName,
			Key:     "certificates:edge-tls",
			Healthy: false,
			State:   monitoring.CertStatusExpiring,
			Detail:  "edge-tls: certificate expiring in 3.00d",
			Metrics: map[string]float64{"days_remaining": 3, "expiring": 1, "expired": 0, "warn_days": 7},
			Certificate: &monitoring.CertificateInfo{
				Name:          "edge-tls",
				Source:        "tls",
				Target:        "127.0.0.1:443",
				Status:        monitoring.CertStatusExpiring,
				DaysRemaining: 3,
				WarnDays:      7,
			},
			CheckedAt: clk.Now().Format(time.RFC3339),
		}
	}
	expiredSample := func() monitoring.Sample {
		return monitoring.Sample{
			Module:  monitoring.CertificatesModuleName,
			Key:     "certificates:edge-tls",
			Healthy: false,
			State:   monitoring.CertStatusExpired,
			Detail:  "edge-tls: certificate expired (-1.00d)",
			Metrics: map[string]float64{"days_remaining": -1, "expiring": 0, "expired": 1, "warn_days": 7},
			Certificate: &monitoring.CertificateInfo{
				Name:          "edge-tls",
				Source:        "tls",
				Target:        "127.0.0.1:443",
				Status:        monitoring.CertStatusExpired,
				DaysRemaining: -1,
				WarnDays:      7,
			},
			CheckedAt: clk.Now().Format(time.RFC3339),
		}
	}
	validSample := func() monitoring.Sample {
		return monitoring.Sample{
			Module:  monitoring.CertificatesModuleName,
			Key:     "certificates:edge-tls",
			Healthy: true,
			State:   monitoring.StateRunning,
			Detail:  "edge-tls: certificate valid (60.00d remaining)",
			Metrics: map[string]float64{"days_remaining": 60, "expiring": 0, "expired": 0, "warn_days": 7},
			Certificate: &monitoring.CertificateInfo{
				Name:          "edge-tls",
				Source:        "tls",
				Target:        "127.0.0.1:443",
				Status:        monitoring.CertStatusValid,
				DaysRemaining: 60,
				WarnDays:      7,
			},
			CheckedAt: clk.Now().Format(time.RFC3339),
		}
	}

	// 1) Hysteresis on expiring: 1st sample -> pending (0 sent), 2nd -> firing (1 sent).
	engine.ProcessSample(context.Background(), expiringSample())
	mu.Lock()
	if len(forms) != 0 {
		t.Fatalf("expected 0 notifications during pending hysteresis, got %d", len(forms))
	}
	mu.Unlock()

	clk.Advance(10 * time.Second)
	engine.ProcessSample(context.Background(), expiringSample())
	mu.Lock()
	if len(forms) != 1 || !strings.Contains(forms[0].Get("message"), "State: expiring") {
		t.Fatalf("expected 1 expiring firing notification, got %+v", forms)
	}
	mu.Unlock()

	// 2) Steady expiring sample deduplicated.
	clk.Advance(10 * time.Second)
	engine.ProcessSample(context.Background(), expiringSample())
	mu.Lock()
	if len(forms) != 1 {
		t.Fatalf("expected steady expiring sample deduplicated, got %d", len(forms))
	}
	mu.Unlock()

	// 3) Transition expiring -> expired while still in 5m cooldown & RepeatInterval==0 MUST escalate distinctly.
	clk.Advance(10 * time.Second)
	engine.ProcessSample(context.Background(), expiredSample())
	mu.Lock()
	if len(forms) != 2 || !strings.Contains(forms[1].Get("message"), "State: expired") {
		t.Fatalf("expected distinct expired escalation bypassing cooldown, got %+v", forms)
	}
	mu.Unlock()
	snap := engine.Snapshot()
	equal(t, snap.RecentEvents[0].Type, alerting.EventFiring)
	equal(t, snap.RecentEvents[0].SampleState, monitoring.CertStatusExpired)

	// 4) Subsequent steady expired samples MUST NOT duplicate notifications.
	clk.Advance(15 * time.Second)
	engine.ProcessSample(context.Background(), expiredSample())
	clk.Advance(15 * time.Second)
	engine.ProcessSample(context.Background(), expiredSample())
	mu.Lock()
	if len(forms) != 2 {
		t.Fatalf("expected steady expired samples deduplicated, got %d", len(forms))
	}
	mu.Unlock()

	// 5) Renewal (2 consecutive valid samples) resolves and resets notifiedExpired.
	clk.Advance(10 * time.Second)
	engine.ProcessSample(context.Background(), validSample())
	mu.Lock()
	if len(forms) != 2 {
		t.Fatalf("expected recovery hysteresis to hold until 2nd valid sample, got %d", len(forms))
	}
	mu.Unlock()
	clk.Advance(10 * time.Second)
	engine.ProcessSample(context.Background(), validSample())
	mu.Lock()
	if len(forms) != 3 || !strings.Contains(forms[2].Get("title"), "[RESOLVED]") {
		t.Fatalf("expected resolved notification on renewal, got %+v", forms)
	}
	mu.Unlock()

	// 6) After renewal and cooldown, a new expiring -> expired cycle escalates again (proving notifiedExpired reset on StateOK).
	clk.Advance(10 * time.Minute)
	engine.ProcessSample(context.Background(), expiringSample())
	clk.Advance(10 * time.Second)
	engine.ProcessSample(context.Background(), expiringSample())
	clk.Advance(10 * time.Second)
	engine.ProcessSample(context.Background(), expiredSample())
	mu.Lock()
	if len(forms) != 5 || !strings.Contains(forms[3].Get("message"), "State: expiring") || !strings.Contains(forms[4].Get("message"), "State: expired") {
		t.Fatalf("expected second cycle expiring+expired notifications after StateOK reset, got %d forms", len(forms))
	}
	mu.Unlock()

	// 7) Direct expired entry into StateFiring sets notifiedExpired so the next expired sample does not duplicate,
	//    and hourly rate cap still governs escalation.
	capCfg := baseCfg
	capCfg.FailThreshold = 1
	capCfg.MaxNotificationsPerHour = 1
	capEng := alerting.NewEngine(alerting.EngineOptions{
		Config:   capCfg,
		Client:   alerting.NewPushoverClient(pushSrv.URL, pushSrv.Client()),
		Hostname: "cert-cap",
		Now:      clk.Now,
	})
	clk.Advance(time.Second)
	capEng.ProcessSample(context.Background(), expiringSample())
	clk.Advance(time.Second)
	capEng.ProcessSample(context.Background(), expiredSample())
	capSnap := capEng.Snapshot()
	equal(t, capSnap.RecentEvents[0].DeliveryStatus, alerting.DeliverySuppressed)
	contains(t, capSnap.RecentEvents[0].Reason, "hourly rate limit")

	// Direct expired firing deduplication check.
	directCfg := baseCfg
	directCfg.FailThreshold = 1
	directEng := alerting.NewEngine(alerting.EngineOptions{
		Config:   directCfg,
		Client:   alerting.NewPushoverClient(pushSrv.URL, pushSrv.Client()),
		Hostname: "cert-direct",
		Now:      clk.Now,
	})
	mu.Lock()
	beforeDirect := len(forms)
	mu.Unlock()
	clk.Advance(time.Second)
	directEng.ProcessSample(context.Background(), expiredSample())
	clk.Advance(time.Second)
	directEng.ProcessSample(context.Background(), expiredSample())
	mu.Lock()
	if len(forms)-beforeDirect != 1 {
		t.Fatalf("expected exactly 1 notification for direct expired entry + duplicate, got %d", len(forms)-beforeDirect)
	}
	mu.Unlock()
}
