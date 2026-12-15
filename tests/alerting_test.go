package tests

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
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
