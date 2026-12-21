package alerting

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
)

// Alert lifecycle state constants tracked per alert key.
// @brief Enumerate per-key alert evaluation states.
// @details Reported in REST API and Web UI snapshots.
// @satisfies DES-122 REQ-081 REQ-082
const (
	StateOK      = "ok"
	StatePending = "pending"
	StateFiring  = "firing"
)

// Notification delivery outcome constants recorded in recent alert events.
// @brief Enumerate notification delivery statuses recorded by the alerting engine.
// @details Reported in REST API and Web UI snapshots without exposing credentials.
// @satisfies DES-122 REQ-086 REQ-088
const (
	DeliverySent       = "sent"
	DeliverySkipped    = "skipped"
	DeliveryFailed     = "failed"
	DeliverySuppressed = "suppressed"
)

// Alert event type constants recorded in the bounded recent-events ring buffer.
// @brief Enumerate alert and service lifecycle notification event types.
// @satisfies DES-122 DES-143 DES-148 REQ-081 REQ-082 REQ-083 REQ-118 REQ-119 REQ-120 REQ-121 REQ-130
const (
	EventFiring   = "firing"
	EventRepeat   = "repeat"
	EventResolved = "resolved"
	EventStartup  = "startup"
	EventReload   = "reload"
	EventShutdown = "shutdown"
	EventUpdate   = "update"
)

// Lifecycle notification key and module identifiers.
// @brief Identify service lifecycle notification events in recent_events and Web Push payloads.
// @satisfies DES-143 REQ-118 REQ-119 REQ-120 REQ-121
const (
	LifecycleKey    = "service:lifecycle"
	LifecycleModule = "service"
)

// testNotificationTitle labels the dashboard test notification identically on every delivery channel.
// @brief Title the Send Test Notification payload on both Pushover and Web Push.
// @satisfies REQ-158
const testNotificationTitle = "System Monitor test notification"

const (
	defaultFailThreshold           = 3
	defaultRecoveryThreshold       = 2
	defaultCooldown                = 300 * time.Second
	defaultRepeatInterval          = 3600 * time.Second
	defaultMaxNotificationsPerHour = 20
	defaultEventRingCapacity       = 50
	defaultLifecycleQueueCapacity  = 16
	deliveryTimeout                = 10 * time.Second
)

// LogSink receives structured alerting log messages (never including credentials).
// @brief Decouple alerting logging from the concrete supervisor syslog logger.
// @details Implementations must be safe for concurrent invocation.
// @satisfies CTN-020 DES-122
type LogSink interface {
	Info(format string, args ...any)
	Warning(format string, args ...any)
	Error(format string, args ...any)
}

// Config holds validated runtime settings for the alerting engine, Pushover, and Web Push delivery.
// @brief Carry hysteresis thresholds, anti-flood intervals, rate caps, Pushover, and Web Push settings.
// @details PushoverToken and PushoverUser are strictly internal and never serialized into snapshots or logs.
// @satisfies PRJ-015 CTN-020 DES-122 REQ-075 REQ-076 REQ-077 REQ-087 REQ-089 REQ-090 REQ-091
type Config struct {
	Enabled                 bool
	FailThreshold           int
	RecoveryThreshold       int
	Cooldown                time.Duration
	RepeatInterval          time.Duration
	MaxNotificationsPerHour int
	PushoverToken           string
	PushoverUser            string
	PushoverPriority        int
	WebPushEnabled          bool
	WebPushSubject          string
	WebPushStateFile        string
}

// DefaultConfig returns a Config initialized with canonical schema defaults.
// @brief Construct default alerting runtime settings.
// @details Sets fail=3, recovery=2, cooldown=300s, repeat=3600s, rate=20/h, priority=0, empty credentials, and Web Push enabled with default subject.
// @return Default Config value.
// @satisfies REQ-075 REQ-076 REQ-077 REQ-089
func DefaultConfig() Config {
	return Config{
		Enabled:                 true,
		FailThreshold:           defaultFailThreshold,
		RecoveryThreshold:       defaultRecoveryThreshold,
		Cooldown:                defaultCooldown,
		RepeatInterval:          defaultRepeatInterval,
		MaxNotificationsPerHour: defaultMaxNotificationsPerHour,
		PushoverToken:           "",
		PushoverUser:            "",
		PushoverPriority:        0,
		WebPushEnabled:          true,
		WebPushSubject:          DefaultWebPushSubject,
		WebPushStateFile:        "",
	}
}

// PushoverConfigured reports whether both Pushover token and user key are non-empty.
// @brief Indicate Pushover credential readiness without exposing secret values.
// @details Complexity: O(1). Side effects: none.
// @return True when both PushoverToken and PushoverUser are non-empty after trimming.
// @satisfies CTN-020 REQ-086 REQ-088
func (c Config) PushoverConfigured() bool {
	return strings.TrimSpace(c.PushoverToken) != "" && strings.TrimSpace(c.PushoverUser) != ""
}

// @brief Normalize unset positive-only numeric fields and default Web Push subject to safe schema defaults.
// @satisfies REQ-075 REQ-076 REQ-077 REQ-089
func (c Config) normalized() Config {
	if c.FailThreshold <= 0 {
		c.FailThreshold = defaultFailThreshold
	}
	if c.RecoveryThreshold <= 0 {
		c.RecoveryThreshold = defaultRecoveryThreshold
	}
	if c.Cooldown < 0 {
		c.Cooldown = 0
	}
	if c.RepeatInterval < 0 {
		c.RepeatInterval = 0
	}
	if c.MaxNotificationsPerHour <= 0 {
		c.MaxNotificationsPerHour = defaultMaxNotificationsPerHour
	}
	if c.PushoverPriority < -2 {
		c.PushoverPriority = -2
	}
	if c.PushoverPriority > 2 {
		c.PushoverPriority = 2
	}
	if strings.TrimSpace(c.WebPushSubject) == "" {
		c.WebPushSubject = DefaultWebPushSubject
	} else {
		c.WebPushSubject = strings.TrimSpace(c.WebPushSubject)
	}
	c.WebPushStateFile = strings.TrimSpace(c.WebPushStateFile)
	return c
}

// AlertKeySnapshot represents the observable alert state for one monitored key.
// @brief Expose per-key hysteresis counters and state without credentials.
// @details Serialized into GET /api/v1/alerts and GET /api/v1/status.
// @satisfies CTN-020 DES-122 REQ-088
type AlertKeySnapshot struct {
	Key                   string `json:"key"`
	Module                string `json:"module"`
	State                 string `json:"state"`
	LastSampleState       string `json:"last_sample_state"`
	ConsecutiveFailures   int    `json:"consecutive_failures"`
	ConsecutiveRecoveries int    `json:"consecutive_recoveries"`
	NotifiedFiring        bool   `json:"notified_firing"`
	LastTransitionAt      string `json:"last_transition_at,omitempty"`
	LastNotificationAt    string `json:"last_notification_at,omitempty"`
	LastError             string `json:"last_error,omitempty"`
}

// Event records one alert notification or suppression entry in the bounded recent-event ring buffer.
// @brief Capture one recent alert evaluation/delivery outcome for observability.
// @details Contains zero credentials; error details are pre-redacted.
// @satisfies CTN-020 DES-122 REQ-086 REQ-088
type Event struct {
	Timestamp      string `json:"timestamp"`
	Key            string `json:"key"`
	Module         string `json:"module"`
	Type           string `json:"type"`
	SampleState    string `json:"sample_state"`
	DeliveryStatus string `json:"delivery_status"`
	Channels       string `json:"channels,omitempty"`
	Reason         string `json:"reason,omitempty"`
	Detail         string `json:"detail,omitempty"`
}

// Snapshot captures the complete credential-free state of the alerting subsystem.
// @brief Represent point-in-time alerting configuration summary, active alerts, and recent events.
// @details Exposes pushover_configured, web_push_enabled, and web_push_subscribers only and never contains secret strings.
// @satisfies CTN-020 DES-122 DES-126 REQ-088
type Snapshot struct {
	Enabled                 bool               `json:"enabled"`
	PushoverConfigured      bool               `json:"pushover_configured"`
	PushoverPriority        int                `json:"pushover_priority"`
	WebPushEnabled          bool               `json:"web_push_enabled"`
	WebPushSubscribers      int                `json:"web_push_subscribers"`
	FailThreshold           int                `json:"fail_threshold"`
	RecoveryThreshold       int                `json:"recovery_threshold"`
	CooldownSec             int                `json:"cooldown_sec"`
	RepeatIntervalSec       int                `json:"repeat_interval_sec"`
	MaxNotificationsPerHour int                `json:"max_notifications_per_hour"`
	NotificationsLastHour   int                `json:"notifications_last_hour"`
	ActiveAlerts            int                `json:"active_alerts"`
	LastDeliveryStatus      string             `json:"last_delivery_status,omitempty"`
	LastDeliveryAt          string             `json:"last_delivery_at,omitempty"`
	LastDeliveryError       string             `json:"last_delivery_error,omitempty"`
	Alerts                  []AlertKeySnapshot `json:"alerts"`
	RecentEvents            []Event            `json:"recent_events"`
}

// EngineOptions configures an alerting Engine instance.
// @brief Configure alerting rules, Pushover client, Web Push client/store, event buffer capacity, and test hooks.
// @details Optional Now callback, Hostname, Client, WebPushClient, and WebPushStore support fully deterministic tests.
// @satisfies DES-122 DES-123 DES-127 DES-128
type EngineOptions struct {
	Config        Config
	Client        *PushoverClient
	WebPushClient *WebPushClient
	WebPushStore  *WebPushStore
	Hostname      string
	Now           func() time.Time
	Logger        LogSink
	EventCapacity int
}

type keyState struct {
	key                   string
	module                string
	state                 string
	lastSampleState       string
	lastError             string
	consecutiveFailures   int
	consecutiveRecoveries int
	notifiedFiring        bool
	notifiedExpired       bool
	lastTransitionAt      time.Time
	lastFiringNotifiedAt  time.Time
	lastNotifiedAt        time.Time
}

type lifecycleRequest struct {
	eventType string
	detail    string
	ctx       context.Context
	done      chan struct{}
}

// Engine evaluates monitoring samples with hysteresis and anti-flood rules and delivers Pushover and Web Push notifications in parallel.
// @brief Execute alert state evaluation, lifecycle notification dispatch, and parallel Pushover + Web Push delivery inside THR:main#alerting.
// @details Thread-safe; supports live SIGHUP configuration updates and exposes credential-free snapshots and Web Push subscription management.
// @satisfies PRJ-015 PRJ-019 CTN-018 CTN-020 CTN-021 DES-122 DES-123 DES-127 DES-128 DES-129 DES-143 REQ-081 REQ-082 REQ-083 REQ-084 REQ-085 REQ-086 REQ-087 REQ-091 REQ-092 REQ-093 REQ-094 REQ-118 REQ-119 REQ-120 REQ-121
type Engine struct {
	client        *PushoverClient
	webPushClient *WebPushClient
	hostname      string
	now           func() time.Time
	eventCap      int
	lifecycleCh   chan lifecycleRequest

	mu                 sync.RWMutex
	cfg                Config
	webPushStore       *WebPushStore
	logger             LogSink
	keyOrder           []string
	states             map[string]*keyState
	sentTimestamps     []time.Time
	events             []Event
	lastDeliveryStatus string
	lastDeliveryAt     time.Time
	lastDeliveryError  string
}

// NewEngine constructs an alerting Engine initialized with the provided options.
// @brief Create a new alerting Engine with Pushover and Web Push support.
// @details Defaults to DefaultPushoverEndpoint client, pure-stdlib WebPushClient, auto-generated WebPushStore when enabled, OS hostname, UTC clock, and 50-event ring buffer.
// @param opts EngineOptions specifying configuration, Pushover/Web Push clients, store, and optional test hooks.
// @return Initialized Engine pointer.
// @satisfies DES-122 DES-123 DES-127 DES-128 REQ-091
func NewEngine(opts EngineOptions) *Engine {
	client := opts.Client
	if client == nil {
		client = NewPushoverClient("", nil)
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	wpClient := opts.WebPushClient
	if wpClient == nil {
		wpClient = NewWebPushClient(nil)
		wpClient.now = nowFn
	} else if opts.Now != nil {
		wpClient.now = nowFn
	}
	host := strings.TrimSpace(opts.Hostname)
	if host == "" {
		if h, err := os.Hostname(); err == nil && strings.TrimSpace(h) != "" {
			host = h
		} else {
			host = "localhost"
		}
	}
	capEvents := opts.EventCapacity
	if capEvents <= 0 {
		capEvents = defaultEventRingCapacity
	}

	normCfg := opts.Config.normalized()
	wpStore := opts.WebPushStore
	if wpStore == nil && normCfg.WebPushEnabled {
		store, err := NewWebPushStore(normCfg.WebPushStateFile)
		if err != nil {
			emitLog(opts.Logger, "error", "alerting web push store initialization failed: %v", err)
		} else {
			wpStore = store
		}
	}

	return &Engine{
		client:        client,
		webPushClient: wpClient,
		hostname:      host,
		now:           nowFn,
		eventCap:      capEvents,
		lifecycleCh:   make(chan lifecycleRequest, defaultLifecycleQueueCapacity),
		cfg:           normCfg,
		webPushStore:  wpStore,
		logger:        opts.Logger,
		states:        make(map[string]*keyState),
		events:        make([]Event, 0, capEvents),
	}
}

// SetLogger updates the active log sink safely for live syslog reconfiguration.
// @brief Replace the alerting engine log sink under mutex.
// @details Complexity: O(1).
// @param logger New LogSink implementation (may be nil).
// @satisfies DES-122 REQ-087
func (e *Engine) SetLogger(logger LogSink) {
	e.mu.Lock()
	e.logger = logger
	e.mu.Unlock()
}

// UpdateConfig applies new alerting thresholds, anti-flood intervals, Pushover, and Web Push settings live.
// @brief Update alerting configuration without restarting the process.
// @details Thread-safe; preserves active per-key alert states and sliding hourly window, and initializes or reloads WebPushStore when Web Push is enabled or its state file changes.
// @param cfg Updated alerting Config.
// @satisfies DES-122 DES-127 REQ-075 REQ-076 REQ-077 REQ-087 REQ-089 REQ-090 REQ-091
func (e *Engine) UpdateConfig(cfg Config) {
	norm := cfg.normalized()

	e.mu.RLock()
	curStore := e.webPushStore
	logger := e.logger
	e.mu.RUnlock()

	var newStore *WebPushStore
	var loadErr error
	if norm.WebPushEnabled {
		needStore := curStore == nil || (norm.WebPushStateFile != "" && curStore.StatePath() != norm.WebPushStateFile)
		if needStore {
			newStore, loadErr = NewWebPushStore(norm.WebPushStateFile)
		}
	}

	e.mu.Lock()
	e.cfg = norm
	if newStore != nil {
		e.webPushStore = newStore
	}
	e.mu.Unlock()

	if loadErr != nil {
		emitLog(logger, "error", "alerting web push store reload failed: %v", loadErr)
	}
}

// WebPushConfig returns public, secret-free Web Push configuration for browser clients.
// @brief Return active Web Push enabled state, VAPID public key, subject, and subscriber count.
// @details Never exposes VAPID private key or subscriber secret material.
// @return WebPushConfigSnapshot copy.
// @satisfies CTN-020 REQ-092
func (e *Engine) WebPushConfig() WebPushConfigSnapshot {
	e.mu.RLock()
	cfg := e.cfg
	store := e.webPushStore
	e.mu.RUnlock()

	if cfg.WebPushEnabled && store == nil {
		if created, err := NewWebPushStore(cfg.WebPushStateFile); err == nil {
			e.mu.Lock()
			if e.webPushStore == nil {
				e.webPushStore = created
			}
			store = e.webPushStore
			e.mu.Unlock()
		}
	}

	snap := WebPushConfigSnapshot{
		Enabled: cfg.WebPushEnabled,
		Subject: cfg.WebPushSubject,
	}
	if store != nil {
		snap.PublicKey = store.PublicKey()
		snap.SubscriberCount = store.SubscriberCount()
	}
	return snap
}

// SubscribeWebPush validates and persists a browser Web Push subscription.
// @brief Register or update a Web Push subscription in the engine's store.
// @details Rejects subscriptions with ErrWebPushDisabled when Web Push is disabled in configuration.
// @param sub Candidate browser WebPushSubscription.
// @return Updated WebPushConfigSnapshot and any validation/persistence error.
// @satisfies CTN-020 DES-127 REQ-093
func (e *Engine) SubscribeWebPush(sub WebPushSubscription) (WebPushConfigSnapshot, error) {
	e.mu.RLock()
	cfg := e.cfg
	store := e.webPushStore
	e.mu.RUnlock()

	if !cfg.WebPushEnabled {
		return e.WebPushConfig(), ErrWebPushDisabled
	}
	if store == nil {
		created, err := NewWebPushStore(cfg.WebPushStateFile)
		if err != nil {
			return e.WebPushConfig(), err
		}
		e.mu.Lock()
		if e.webPushStore == nil {
			e.webPushStore = created
		}
		store = e.webPushStore
		e.mu.Unlock()
	}
	if _, err := store.Subscribe(sub); err != nil {
		return e.WebPushConfig(), err
	}
	return e.WebPushConfig(), nil
}

// UnsubscribeWebPush removes a browser Web Push subscription matching endpoint.
// @brief Unregister a Web Push subscription by endpoint URL.
// @details Safe and idempotent when endpoint is absent.
// @param endpoint Exact subscription endpoint URL to remove.
// @return Removed flag, updated WebPushConfigSnapshot, and any error.
// @satisfies DES-127 REQ-093
func (e *Engine) UnsubscribeWebPush(endpoint string) (bool, WebPushConfigSnapshot, error) {
	e.mu.RLock()
	store := e.webPushStore
	e.mu.RUnlock()

	if strings.TrimSpace(endpoint) == "" {
		return false, e.WebPushConfig(), fmt.Errorf("subscription endpoint must not be empty")
	}
	if store == nil {
		return false, e.WebPushConfig(), nil
	}
	removed, err := store.Unsubscribe(endpoint)
	return removed, e.WebPushConfig(), err
}

// TestNotificationResult summarizes the per-channel fan-out of one dashboard test notification.
// @brief Carry Pushover and Web Push delivery counts plus sanitized failure summaries for the test response.
// @details Contains zero credentials, subscription data, or raw provider detail; serialized by the REST test handler.
// @satisfies CTN-020 REQ-159
type TestNotificationResult struct {
	PushoverAttempted bool
	PushoverDelivered bool
	WebPushDelivered  int
	WebPushFailed     int
	Errors            []string
}

// Complete reports whether every attempted channel accepted the test notification.
// @brief Indicate full acceptance across all attempted Pushover and Web Push channels.
// @details Complexity: O(1). Side effects: none.
// @return True when no attempted channel failed.
// @satisfies REQ-159
func (r TestNotificationResult) Complete() bool {
	return (!r.PushoverAttempted || r.PushoverDelivered) && r.WebPushFailed == 0
}

// Channels lists the channels that accepted the test notification in canonical order.
// @brief Name the accepting channels ("pushover", "webpush") for the dashboard feedback.
// @details Complexity: O(1). Side effects: none.
// @return Non-nil channel name slice, possibly empty.
// @satisfies REQ-159
func (r TestNotificationResult) Channels() []string {
	channels := make([]string, 0, 2)
	if r.PushoverDelivered {
		channels = append(channels, "pushover")
	}
	if r.WebPushDelivered > 0 {
		channels = append(channels, "webpush")
	}
	return channels
}

// SendTestNotification delivers one server-generated test notification to every stored subscription and to Pushover when configured.
// @brief Fan out a dashboard test notification through the production Pushover and Web Push clients without recording an alert.
// @details Requires endpoint to name a stored subscription so only a registered browser can trigger the fan-out. Prunes every subscription rejected with HTTP 404/410, clamps Pushover priority to <= 0, and ignores alerting:enabled, hysteresis, hourly caps, recent_events, and monitoring state.
// @param ctx Request context bounding all outbound sends.
// @param endpoint The registered endpoint of the requesting browser.
// @return Per-channel delivery counts and sanitized failure summaries.
// @return ErrWebPushDisabled, ErrWebPushSubscriptionMissing, ErrSubscriptionGone (requesting subscription pruned), or a sanitized joined error when no channel accepted.
// @satisfies CTN-020 DES-129 DES-169 REQ-085 REQ-158 REQ-159 REQ-161
func (e *Engine) SendTestNotification(ctx context.Context, endpoint string) (TestNotificationResult, error) {
	var result TestNotificationResult
	e.mu.RLock()
	cfg, store := e.cfg, e.webPushStore
	e.mu.RUnlock()
	if !cfg.WebPushEnabled {
		return result, ErrWebPushDisabled
	}
	if store == nil {
		return result, errors.New("web push store is not initialized")
	}
	requested := strings.TrimSpace(endpoint)
	if _, found := store.subscription(requested); !found {
		return result, ErrWebPushSubscriptionMissing
	}
	subs := store.Subscriptions()
	if len(subs) == 0 {
		return result, ErrWebPushSubscriptionMissing
	}

	ts := e.now().UTC()
	sendCtx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()

	var (
		wg            sync.WaitGroup
		pushoverErr   error
		webPushErrs   []string
		goneEndpoints []string
		requestedGone bool
	)
	if cfg.PushoverConfigured() {
		result.PushoverAttempted = true
		wg.Add(1)
		go func() {
			defer wg.Done()
			pushoverErr = e.client.Send(sendCtx, cfg.PushoverToken, cfg.PushoverUser, PushoverMessage{
				Title:     testNotificationTitle,
				Message:   "This is a test notification from System Monitor delivered to every configured channel.",
				Priority:  clampLifecyclePriority(cfg.PushoverPriority),
				Timestamp: ts,
			})
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		payload := WebPushPayload{
			Title:     testNotificationTitle,
			Body:      "Web Push is working on this device.",
			Tag:       "systemmonitor:test",
			EventType: "test",
			Timestamp: ts.Format(time.RFC3339),
			URL:       "./",
		}
		for _, sub := range subs {
			err := e.webPushClient.Send(sendCtx, store, cfg.WebPushSubject, sub, payload)
			switch {
			case err == nil:
				result.WebPushDelivered++
			case errors.Is(err, ErrSubscriptionGone):
				goneEndpoints = append(goneEndpoints, sub.Endpoint)
				requestedGone = requestedGone || sub.Endpoint == requested
			default:
				webPushErrs = append(webPushErrs, WebPushTestFailure(err))
			}
		}
	}()
	wg.Wait()

	// Prune every subscription rejected with HTTP 404/410 outside the engine mutex.
	if len(goneEndpoints) > 0 {
		if _, pruneErr := store.RemoveEndpoints(goneEndpoints); pruneErr != nil {
			webPushErrs = append(webPushErrs, "prune expired subscriptions failed: "+pruneErr.Error())
		}
	}
	result.WebPushFailed = len(subs) - result.WebPushDelivered
	result.PushoverDelivered = result.PushoverAttempted && pushoverErr == nil
	if requestedGone {
		return result, ErrSubscriptionGone
	}

	secrets := collectAlertingSecrets(cfg, store, subs)
	if result.PushoverAttempted && pushoverErr != nil {
		result.Errors = append(result.Errors, "pushover: "+RedactSecretList(PushoverTestFailure(pushoverErr), secrets...))
	}
	if result.WebPushFailed > 0 {
		summary := fmt.Sprintf("webpush: %d of %d subscribers failed", result.WebPushFailed, len(subs))
		if len(webPushErrs) > 0 {
			summary += " (" + RedactSecretList(webPushErrs[0], secrets...) + ")"
		}
		result.Errors = append(result.Errors, summary)
	}
	if len(webPushErrs) > 1 {
		e.mu.RLock()
		logger := e.logger
		e.mu.RUnlock()
		emitLog(logger, "warning", "alerting test notification web push failures: %s", RedactSecretList(strings.Join(webPushErrs, "; "), secrets...))
	}
	if !result.PushoverDelivered && result.WebPushDelivered == 0 {
		return result, errors.New(strings.Join(result.Errors, "; "))
	}
	return result, nil
}

// Run consumes monitoring samples from samples and queued lifecycle notifications until ctx is canceled or samples closes.
// @brief Run the supervised alerting consumer loop inside THR:main#alerting.
// @details Processes monitoring samples with hysteresis/anti-flood controls and service lifecycle notifications sequentially via parallel Pushover and Web Push delivery.
// @param ctx Cancellation context owned by the supervisor.
// @param samples Read-only channel carrying monitoring.Sample values from THR:main#monitoring.
// @satisfies PRJ-015 PRJ-019 DES-122 DES-125 DES-143 REQ-081 REQ-085 REQ-087 REQ-118 REQ-119 REQ-120 REQ-121
func (e *Engine) Run(ctx context.Context, samples <-chan monitoring.Sample) {
	for {
		select {
		case <-ctx.Done():
			return
		case req := <-e.lifecycleCh:
			e.handleLifecycleRequest(ctx, req)
		case sample, ok := <-samples:
			if !ok {
				return
			}
			e.ProcessSample(ctx, sample)
		}
	}
}

// EnqueueLifecycle queues a service lifecycle notification non-blockingly for dispatch inside THR:main#alerting.
// @brief Enqueue an asynchronous startup, reload, or shutdown lifecycle notification.
// @details Non-blocking send onto the internal buffered lifecycle queue; drops with a warning log if the queue is full.
// @param eventType Lifecycle event type (EventStartup, EventReload, or EventShutdown).
// @param detail Non-secret human-readable runtime metadata describing the lifecycle transition.
// @return True when the request was enqueued; false when dropped or eventType is invalid.
// @satisfies PRJ-019 DES-143 REQ-118 REQ-119
func (e *Engine) EnqueueLifecycle(eventType, detail string) bool {
	if !isLifecycleEvent(eventType) || e.lifecycleCh == nil {
		return false
	}
	req := lifecycleRequest{
		eventType: eventType,
		detail:    detail,
	}
	select {
	case e.lifecycleCh <- req:
		return true
	default:
		e.mu.RLock()
		logger := e.logger
		e.mu.RUnlock()
		emitLog(logger, "warning", "alerting lifecycle queue full; dropped %s notification", eventType)
		return false
	}
}

// EnqueueLifecycleWait queues a service lifecycle notification into THR:main#alerting and waits until dispatch finishes or ctx expires.
// @brief Enqueue a bounded synchronous lifecycle notification processed inside THR:main#alerting.
// @details Respects ctx cancellation both while enqueueing and while awaiting outbound Pushover and Web Push delivery.
// @param ctx Context bounding queue wait and outbound notification delivery.
// @param eventType Lifecycle event type (EventStartup, EventReload, or EventShutdown).
// @param detail Non-secret human-readable runtime metadata describing the lifecycle transition.
// @return True when delivery completed before ctx expired; false on cancellation, timeout, or invalid eventType.
// @satisfies PRJ-019 DES-143 DES-148 REQ-120 REQ-130
func (e *Engine) EnqueueLifecycleWait(ctx context.Context, eventType, detail string) bool {
	if !isLifecycleEvent(eventType) || e.lifecycleCh == nil {
		return false
	}
	if ctx == nil {
		ctx = context.Background()
	}
	done := make(chan struct{})
	req := lifecycleRequest{
		eventType: eventType,
		detail:    detail,
		ctx:       ctx,
		done:      done,
	}
	select {
	case e.lifecycleCh <- req:
	case <-ctx.Done():
		return false
	}
	select {
	case <-done:
		return true
	case <-ctx.Done():
		return false
	}
}

// @brief Execute one queued lifecycle notification inside THR:main#alerting while honoring both worker and caller cancellation.
// @satisfies DES-143 REQ-118 REQ-119 REQ-120
func (e *Engine) handleLifecycleRequest(workerCtx context.Context, req lifecycleRequest) {
	if req.done != nil {
		defer close(req.done)
	}
	if req.ctx != nil && req.ctx.Err() != nil {
		return
	}
	dispatchCtx := workerCtx
	if req.ctx != nil {
		var cancel context.CancelFunc
		dispatchCtx, cancel = context.WithCancel(req.ctx)
		stop := context.AfterFunc(workerCtx, cancel)
		defer func() {
			stop()
			cancel()
		}()
	}
	e.NotifyLifecycle(dispatchCtx, req.eventType, req.detail)
}

// NotifyLifecycle dispatches a service lifecycle notification (startup, reload, shutdown, or update) via configured Pushover and Web Push channels.
// @brief Dispatch one service lifecycle notification bypassing hysteresis, cooldown, hourly rate caps, and AlertKeySnapshot state.
// @details Honors alerting:enabled, clamps Pushover priority to <= 0, uses Web Push normal urgency with distinct per-event tags, records recent_events, and redacts all secrets.
// @param ctx Context bounding outbound Pushover and Web Push HTTP calls.
// @param eventType Lifecycle event type (EventStartup, EventReload, EventShutdown, or EventUpdate).
// @param detail Non-secret human-readable runtime metadata describing the lifecycle transition.
// @satisfies PRJ-019 PRJ-020 CTN-020 DES-143 DES-148 REQ-118 REQ-119 REQ-120 REQ-121 REQ-130
func (e *Engine) NotifyLifecycle(ctx context.Context, eventType, detail string) {
	if !isLifecycleEvent(eventType) {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ts := e.now().UTC()

	e.mu.Lock()
	cfg := e.cfg
	logger := e.logger
	if !cfg.Enabled {
		e.mu.Unlock()
		return
	}

	pushoverReady := cfg.PushoverConfigured()
	var wpSubs []WebPushSubscription
	if cfg.WebPushEnabled && e.webPushStore != nil {
		wpSubs = e.webPushStore.Subscriptions()
	}
	webPushReady := cfg.WebPushEnabled && e.webPushStore != nil && len(wpSubs) > 0

	secrets := collectAlertingSecrets(cfg, e.webPushStore, wpSubs)
	cleanDetail := RedactSecretList(strings.TrimSpace(detail), secrets...)

	if !pushoverReady && !webPushReady {
		reason := "pushover credentials not configured and no web push subscribers"
		e.recordEventLocked(Event{
			Timestamp:      ts.Format(time.RFC3339),
			Key:            LifecycleKey,
			Module:         LifecycleModule,
			Type:           eventType,
			SampleState:    eventType,
			DeliveryStatus: DeliverySkipped,
			Reason:         reason,
			Detail:         cleanDetail,
		})
		e.lastDeliveryStatus = DeliverySkipped
		e.lastDeliveryAt = ts
		e.mu.Unlock()
		emitLog(logger, "warning", "alerting skipped lifecycle %s for key=%s: %s", eventType, LifecycleKey, reason)
		return
	}

	priority := clampLifecyclePriority(cfg.PushoverPriority)
	msg := e.formatLifecycleMessage(eventType, cleanDetail, priority, ts)
	toSend := &pendingNotification{
		key:           LifecycleKey,
		module:        LifecycleModule,
		eventType:     eventType,
		sampleState:   eventType,
		detail:        cleanDetail,
		tag:           "systemmonitor:" + LifecycleKey + ":" + eventType,
		lifecycle:     true,
		cfg:           cfg,
		ts:            ts,
		msg:           msg,
		pushoverReady: pushoverReady,
		webPushReady:  webPushReady,
		webPushStore:  e.webPushStore,
		webPushSubs:   wpSubs,
	}
	e.mu.Unlock()

	e.deliverNotification(ctx, toSend)
}

type pendingNotification struct {
	key           string
	module        string
	eventType     string
	sampleState   string
	detail        string
	tag           string
	lifecycle     bool
	isExpired     bool
	cfg           Config
	ts            time.Time
	msg           PushoverMessage
	pushoverReady bool
	webPushReady  bool
	webPushStore  *WebPushStore
	webPushSubs   []WebPushSubscription
}

// ProcessSample evaluates one monitoring sample against hysteresis and anti-flood rules and dispatches Pushover notifications if warranted.
// @brief Evaluate one monitoring sample and perform exclusive Pushover delivery when triggered.
// @details Releases internal mutex before network I/O so REST snapshot queries never block on Pushover latency. Escalates expiring-to-expired certificate transitions distinctly while already firing.
// @param ctx Context bounding any outbound Pushover HTTP call.
// @param sample Observed monitoring.Sample.
// @satisfies PRJ-015 PRJ-024 CTN-020 DES-122 DES-167 REQ-081 REQ-082 REQ-083 REQ-084 REQ-085 REQ-086 REQ-156
func (e *Engine) ProcessSample(ctx context.Context, sample monitoring.Sample) {
	ts := e.now().UTC()
	key := strings.TrimSpace(sample.Key)
	if key == "" {
		key = strings.TrimSpace(sample.Module)
	}
	if key == "" {
		key = "unknown"
	}
	module := strings.TrimSpace(sample.Module)
	if module == "" {
		module = key
	}

	var toSend *pendingNotification
	var logLevel, logFmt string
	var logArgs []any

	e.mu.Lock()
	cfg := e.cfg
	logger := e.logger
	st := e.ensureKeyLocked(key, module)
	st.module = module
	st.lastSampleState = sample.State
	st.lastError = sample.Error

	if !cfg.Enabled {
		e.mu.Unlock()
		return
	}

	unhealthy := !sample.Healthy || sample.State != monitoring.StateRunning || sample.Error != ""
	expiredCert := isExpiredCertificateSample(sample)
	if unhealthy {
		st.consecutiveRecoveries = 0
		st.consecutiveFailures++

		if st.state != StateFiring {
			if st.consecutiveFailures >= cfg.FailThreshold {
				st.state = StateFiring
				st.lastTransitionAt = ts
				toSend, logLevel, logFmt, logArgs = e.planNotificationLocked(cfg, st, sample, EventFiring, ts, true)
			} else {
				st.state = StatePending
			}
		} else if expiredCert && !st.notifiedExpired {
			// Escalate expiring -> expired distinctly, bypassing residual expiring cooldown while honoring hourly caps.
			toSend, logLevel, logFmt, logArgs = e.planNotificationLocked(cfg, st, sample, EventFiring, ts, false)
		} else if cfg.RepeatInterval > 0 {
			anchor := st.lastNotifiedAt
			if anchor.IsZero() {
				anchor = st.lastTransitionAt
			}
			cooldownOK := st.notifiedFiring || cfg.Cooldown == 0 || st.lastFiringNotifiedAt.IsZero() || ts.Sub(st.lastFiringNotifiedAt) >= cfg.Cooldown
			if !anchor.IsZero() && ts.Sub(anchor) >= cfg.RepeatInterval && cooldownOK {
				toSend, logLevel, logFmt, logArgs = e.planNotificationLocked(cfg, st, sample, EventRepeat, ts, false)
			}
		}
	} else {
		st.consecutiveFailures = 0
		switch st.state {
		case StatePending:
			st.state = StateOK
			st.consecutiveRecoveries = 0
			st.notifiedExpired = false
			st.lastTransitionAt = ts
		case StateFiring:
			st.consecutiveRecoveries++
			if st.consecutiveRecoveries >= cfg.RecoveryThreshold {
				wasNotified := st.notifiedFiring
				st.state = StateOK
				st.consecutiveRecoveries = 0
				st.notifiedFiring = false
				st.notifiedExpired = false
				st.lastTransitionAt = ts
				if wasNotified {
					toSend, logLevel, logFmt, logArgs = e.planNotificationLocked(cfg, st, sample, EventResolved, ts, false)
				}
			}
		}
	}
	e.mu.Unlock()

	emitLog(logger, logLevel, logFmt, logArgs...)

	if toSend != nil {
		e.deliverNotification(ctx, toSend)
	}
}

// @brief Decide whether a notification should be sent, skipped, or suppressed under cooldown and hourly rate cap.
// @satisfies CTN-020 REQ-083 REQ-084 REQ-086
func (e *Engine) planNotificationLocked(
	cfg Config,
	st *keyState,
	sample monitoring.Sample,
	eventType string,
	ts time.Time,
	checkCooldown bool,
) (*pendingNotification, string, string, []any) {
	if checkCooldown && cfg.Cooldown > 0 && !st.lastFiringNotifiedAt.IsZero() && ts.Sub(st.lastFiringNotifiedAt) < cfg.Cooldown {
		reason := "cooldown active"
		e.recordEventLocked(Event{
			Timestamp:      ts.Format(time.RFC3339),
			Key:            st.key,
			Module:         st.module,
			Type:           eventType,
			SampleState:    sample.State,
			DeliveryStatus: DeliverySuppressed,
			Reason:         reason,
			Detail:         sampleDetail(sample),
		})
		e.lastDeliveryStatus = DeliverySuppressed
		e.lastDeliveryAt = ts
		return nil, "warning", "alerting suppressed %s for key=%s: %s", []any{eventType, st.key, reason}
	}

	pushoverReady := cfg.PushoverConfigured()
	var wpSubs []WebPushSubscription
	if cfg.WebPushEnabled && e.webPushStore != nil {
		wpSubs = e.webPushStore.Subscriptions()
	}
	webPushReady := cfg.WebPushEnabled && e.webPushStore != nil && len(wpSubs) > 0

	if !pushoverReady && !webPushReady {
		reason := "pushover credentials not configured and no web push subscribers"
		e.recordEventLocked(Event{
			Timestamp:      ts.Format(time.RFC3339),
			Key:            st.key,
			Module:         st.module,
			Type:           eventType,
			SampleState:    sample.State,
			DeliveryStatus: DeliverySkipped,
			Reason:         reason,
			Detail:         sampleDetail(sample),
		})
		e.lastDeliveryStatus = DeliverySkipped
		e.lastDeliveryAt = ts
		return nil, "warning", "alerting skipped %s for key=%s: %s", []any{eventType, st.key, reason}
	}

	e.pruneSentLocked(ts)
	if len(e.sentTimestamps) >= cfg.MaxNotificationsPerHour {
		reason := "hourly rate limit reached"
		e.recordEventLocked(Event{
			Timestamp:      ts.Format(time.RFC3339),
			Key:            st.key,
			Module:         st.module,
			Type:           eventType,
			SampleState:    sample.State,
			DeliveryStatus: DeliverySuppressed,
			Reason:         reason,
			Detail:         sampleDetail(sample),
		})
		e.lastDeliveryStatus = DeliverySuppressed
		e.lastDeliveryAt = ts
		return nil, "warning", "alerting suppressed %s for key=%s: %s", []any{eventType, st.key, reason}
	}

	msg := e.formatMessage(st.key, eventType, sample, cfg.PushoverPriority, ts)
	expiredCert := isExpiredCertificateSample(sample)
	tag := "systemmonitor:" + st.key
	if expiredCert && eventType == EventFiring {
		tag += ":expired"
	}
	return &pendingNotification{
		key:           st.key,
		module:        st.module,
		eventType:     eventType,
		sampleState:   sample.State,
		detail:        sampleDetail(sample),
		tag:           tag,
		lifecycle:     false,
		isExpired:     expiredCert,
		cfg:           cfg,
		ts:            ts,
		msg:           msg,
		pushoverReady: pushoverReady,
		webPushReady:  webPushReady,
		webPushStore:  e.webPushStore,
		webPushSubs:   wpSubs,
	}, "", "", nil
}

// @brief Perform parallel outbound Pushover and Web Push delivery outside the mutex with fault isolation and secret redaction.
// @satisfies CTN-020 DES-123 DES-128 DES-129 DES-143 REQ-084 REQ-085 REQ-086 REQ-094 REQ-121
func (e *Engine) deliverNotification(ctx context.Context, p *pendingNotification) {
	sendCtx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()

	var (
		wg               sync.WaitGroup
		pushoverErr      error
		webPushSent      int
		webPushErrs      []string
		expiredEndpoints []string
	)

	if p.pushoverReady {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pushoverErr = e.client.Send(sendCtx, p.cfg.PushoverToken, p.cfg.PushoverUser, p.msg)
		}()
	}

	if p.webPushReady && p.webPushStore != nil && len(p.webPushSubs) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			payload := WebPushPayload{
				Title:     p.msg.Title,
				Body:      p.msg.Message,
				Tag:       p.tag,
				EventType: p.eventType,
				Key:       p.key,
				State:     p.sampleState,
				Timestamp: p.ts.UTC().Format(time.RFC3339),
				URL:       "/",
			}
			for _, sub := range p.webPushSubs {
				err := e.webPushClient.Send(sendCtx, p.webPushStore, p.cfg.WebPushSubject, sub, payload)
				if err == nil {
					webPushSent++
					continue
				}
				if errors.Is(err, ErrSubscriptionGone) {
					expiredEndpoints = append(expiredEndpoints, sub.Endpoint)
				}
				webPushErrs = append(webPushErrs, err.Error())
			}
		}()
	}

	wg.Wait()

	// Automatically prune expired HTTP 404/410 subscriptions outside the engine mutex.
	prunedCount := 0
	if len(expiredEndpoints) > 0 && p.webPushStore != nil {
		if removed, pruneErr := p.webPushStore.RemoveEndpoints(expiredEndpoints); pruneErr != nil {
			webPushErrs = append(webPushErrs, "prune expired subscriptions failed: "+pruneErr.Error())
		} else {
			prunedCount = removed
		}
	}

	secrets := collectAlertingSecrets(p.cfg, p.webPushStore, p.webPushSubs)

	pushoverOK := p.pushoverReady && pushoverErr == nil
	webPushOK := p.webPushReady && webPushSent > 0

	var errParts []string
	if p.pushoverReady && pushoverErr != nil {
		errParts = append(errParts, "pushover: "+pushoverErr.Error())
	}
	if p.webPushReady && len(webPushErrs) > 0 {
		errParts = append(errParts, "webpush: "+strings.Join(webPushErrs, "; "))
	}
	sanitizedErr := RedactSecretList(strings.Join(errParts, " | "), secrets...)

	var succeededChannels []string
	if pushoverOK {
		succeededChannels = append(succeededChannels, "pushover")
	}
	if webPushOK {
		succeededChannels = append(succeededChannels, "webpush")
	}
	var attemptedChannels []string
	if p.pushoverReady {
		attemptedChannels = append(attemptedChannels, "pushover")
	}
	if p.webPushReady {
		attemptedChannels = append(attemptedChannels, "webpush")
	}

	e.mu.Lock()
	logger := e.logger
	if !pushoverOK && !webPushOK {
		e.recordEventLocked(Event{
			Timestamp:      p.ts.Format(time.RFC3339),
			Key:            p.key,
			Module:         p.module,
			Type:           p.eventType,
			SampleState:    p.sampleState,
			DeliveryStatus: DeliveryFailed,
			Channels:       strings.Join(attemptedChannels, ","),
			Reason:         sanitizedErr,
			Detail:         p.detail,
		})
		e.lastDeliveryStatus = DeliveryFailed
		e.lastDeliveryAt = p.ts
		e.lastDeliveryError = sanitizedErr
		e.mu.Unlock()
		if prunedCount > 0 {
			emitLog(logger, "warning", "alerting pruned %d expired web push subscription(s)", prunedCount)
		}
		emitLog(logger, "error", "alerting notification delivery failed for key=%s type=%s channels=%s: %s", p.key, p.eventType, strings.Join(attemptedChannels, ","), sanitizedErr)
		return
	}

	if !p.lifecycle {
		st := e.ensureKeyLocked(p.key, p.module)
		e.pruneSentLocked(p.ts)
		e.sentTimestamps = append(e.sentTimestamps, p.ts)
		st.lastNotifiedAt = p.ts
		if p.eventType == EventFiring || p.eventType == EventRepeat {
			st.notifiedFiring = true
			if p.eventType == EventFiring {
				st.lastFiringNotifiedAt = p.ts
			}
			if p.isExpired {
				st.notifiedExpired = true
			}
		}
	}
	e.recordEventLocked(Event{
		Timestamp:      p.ts.Format(time.RFC3339),
		Key:            p.key,
		Module:         p.module,
		Type:           p.eventType,
		SampleState:    p.sampleState,
		DeliveryStatus: DeliverySent,
		Channels:       strings.Join(succeededChannels, ","),
		Reason:         sanitizedErr,
		Detail:         p.detail,
	})
	e.lastDeliveryStatus = DeliverySent
	e.lastDeliveryAt = p.ts
	e.lastDeliveryError = sanitizedErr
	e.mu.Unlock()

	if prunedCount > 0 {
		emitLog(logger, "warning", "alerting pruned %d expired web push subscription(s)", prunedCount)
	}
	if sanitizedErr != "" {
		emitLog(logger, "warning", "alerting notification sent with partial channel errors for key=%s type=%s channels=%s: %s", p.key, p.eventType, strings.Join(succeededChannels, ","), sanitizedErr)
		return
	}
	emitLog(logger, "info", "alerting notification sent for key=%s type=%s state=%s channels=%s", p.key, p.eventType, p.sampleState, strings.Join(succeededChannels, ","))
}

// Snapshot returns a thread-safe, credential-free copy of alerting state and recent events.
// @brief Return point-in-time alerting status for REST API and Web UI consumers.
// @details Exposes pushover_configured boolean only and returns recent events newest-first.
// @return Credential-free Snapshot copy.
// @satisfies CTN-020 DES-122 DES-126 REQ-088
func (e *Engine) Snapshot() Snapshot {
	now := e.now().UTC()
	e.mu.Lock()
	e.pruneSentLocked(now)
	cfg := e.cfg
	sentCount := len(e.sentTimestamps)

	alerts := make([]AlertKeySnapshot, 0, len(e.keyOrder))
	active := 0
	for _, key := range e.keyOrder {
		st := e.states[key]
		if st.state == StateFiring {
			active++
		}
		var transAt, notifAt string
		if !st.lastTransitionAt.IsZero() {
			transAt = st.lastTransitionAt.UTC().Format(time.RFC3339)
		}
		if !st.lastNotifiedAt.IsZero() {
			notifAt = st.lastNotifiedAt.UTC().Format(time.RFC3339)
		}
		alerts = append(alerts, AlertKeySnapshot{
			Key:                   st.key,
			Module:                st.module,
			State:                 st.state,
			LastSampleState:       st.lastSampleState,
			ConsecutiveFailures:   st.consecutiveFailures,
			ConsecutiveRecoveries: st.consecutiveRecoveries,
			NotifiedFiring:        st.notifiedFiring,
			LastTransitionAt:      transAt,
			LastNotificationAt:    notifAt,
			LastError:             st.lastError,
		})
	}

	recent := make([]Event, len(e.events))
	for i := range e.events {
		recent[len(e.events)-1-i] = e.events[i]
	}

	var lastDeliveryAt string
	if !e.lastDeliveryAt.IsZero() {
		lastDeliveryAt = e.lastDeliveryAt.UTC().Format(time.RFC3339)
	}
	wpSubscribers := 0
	if e.webPushStore != nil {
		wpSubscribers = e.webPushStore.SubscriberCount()
	}
	snap := Snapshot{
		Enabled:                 cfg.Enabled,
		PushoverConfigured:      cfg.PushoverConfigured(),
		PushoverPriority:        cfg.PushoverPriority,
		WebPushEnabled:          cfg.WebPushEnabled,
		WebPushSubscribers:      wpSubscribers,
		FailThreshold:           cfg.FailThreshold,
		RecoveryThreshold:       cfg.RecoveryThreshold,
		CooldownSec:             int(cfg.Cooldown / time.Second),
		RepeatIntervalSec:       int(cfg.RepeatInterval / time.Second),
		MaxNotificationsPerHour: cfg.MaxNotificationsPerHour,
		NotificationsLastHour:   sentCount,
		ActiveAlerts:            active,
		LastDeliveryStatus:      e.lastDeliveryStatus,
		LastDeliveryAt:          lastDeliveryAt,
		LastDeliveryError:       e.lastDeliveryError,
		Alerts:                  alerts,
		RecentEvents:            recent,
	}
	e.mu.Unlock()
	return snap
}

// @brief Build a structured Pushover title and message body without credentials.
// @satisfies CTN-020 REQ-085
func (e *Engine) formatMessage(key, eventType string, sample monitoring.Sample, priority int, ts time.Time) PushoverMessage {
	prefix := "ALERT"
	switch eventType {
	case EventResolved:
		prefix = "RESOLVED"
	case EventRepeat:
		prefix = "ONGOING"
	}
	title := fmt.Sprintf("[%s] %s (%s)", prefix, e.hostname, key)
	var b strings.Builder
	fmt.Fprintf(&b, "Host: %s\nKey: %s\nState: %s", e.hostname, key, sample.State)
	if detail := sampleDetail(sample); detail != "" {
		fmt.Fprintf(&b, "\nDetail: %s", detail)
	}
	if len(sample.FailedUnits) > 0 {
		fmt.Fprintf(&b, "\nFailed units: %s", strings.Join(sample.FailedUnits, ", "))
	}
	return PushoverMessage{
		Title:     title,
		Message:   b.String(),
		Priority:  priority,
		Timestamp: ts,
	}
}

// @brief Build a structured lifecycle notification title and message body without credentials.
// @satisfies CTN-020 DES-143 REQ-118 REQ-119 REQ-120 REQ-121
func (e *Engine) formatLifecycleMessage(eventType, detail string, priority int, ts time.Time) PushoverMessage {
	prefix := strings.ToUpper(eventType)
	title := fmt.Sprintf("[%s] %s (%s)", prefix, e.hostname, LifecycleKey)
	var b strings.Builder
	fmt.Fprintf(&b, "Host: %s\nEvent: %s", e.hostname, eventType)
	if detail != "" {
		fmt.Fprintf(&b, "\nDetail: %s", detail)
	}
	return PushoverMessage{
		Title:     title,
		Message:   b.String(),
		Priority:  priority,
		Timestamp: ts,
	}
}

// @brief Report whether eventType is a recognized service lifecycle notification type.
// @satisfies DES-143 DES-148 REQ-121 REQ-130
func isLifecycleEvent(eventType string) bool {
	return eventType == EventStartup || eventType == EventReload || eventType == EventShutdown || eventType == EventUpdate
}

// @brief Clamp Pushover priority for lifecycle notifications to <= 0 so emergency/high levels are never sent.
// @satisfies REQ-121
func clampLifecyclePriority(priority int) int {
	if priority > 0 {
		return 0
	}
	if priority < -2 {
		return -2
	}
	return priority
}

// @brief Collect all active Pushover and Web Push secret strings for redaction.
// @satisfies CTN-020 DES-143 REQ-121
func collectAlertingSecrets(cfg Config, store *WebPushStore, subs []WebPushSubscription) []string {
	secrets := []string{cfg.PushoverToken, cfg.PushoverUser}
	if store != nil {
		secrets = append(secrets, store.Secrets()...)
	}
	for _, sub := range subs {
		secrets = append(secrets, sub.Keys.Auth, sub.Keys.P256DH)
	}
	return secrets
}

// @brief Ensure a keyState entry exists in deterministic order while holding write lock.
func (e *Engine) ensureKeyLocked(key, module string) *keyState {
	st, ok := e.states[key]
	if !ok {
		st = &keyState{
			key:    key,
			module: module,
			state:  StateOK,
		}
		e.states[key] = st
		e.keyOrder = append(e.keyOrder, key)
	}
	return st
}

// @brief Append an Event to the bounded recent-events ring buffer while holding write lock.
// @satisfies DES-122
func (e *Engine) recordEventLocked(ev Event) {
	if len(e.events) >= e.eventCap {
		copy(e.events, e.events[1:])
		e.events[len(e.events)-1] = ev
		return
	}
	e.events = append(e.events, ev)
}

// @brief Remove delivery timestamps older than one hour from the sliding rate-limit window.
// @satisfies REQ-084
func (e *Engine) pruneSentLocked(now time.Time) {
	cutoff := now.Add(-time.Hour)
	keep := e.sentTimestamps[:0]
	for _, ts := range e.sentTimestamps {
		if ts.After(cutoff) {
			keep = append(keep, ts)
		}
	}
	e.sentTimestamps = keep
}

// @brief Report whether sample represents an expired X.509 certificate requiring distinct escalation.
// @satisfies DES-167 REQ-156
func isExpiredCertificateSample(sample monitoring.Sample) bool {
	if sample.Certificate != nil && sample.Certificate.Status == monitoring.CertStatusExpired {
		return true
	}
	if sample.State == monitoring.CertStatusExpired {
		return true
	}
	if sample.Metrics != nil && sample.Metrics["expired"] >= 1 {
		return true
	}
	return false
}

// @brief Return the best non-empty diagnostic description from a Sample.
func sampleDetail(sample monitoring.Sample) string {
	if sample.Error != "" {
		return sample.Error
	}
	return sample.Detail
}

// @brief Emit a log line safely when a LogSink is configured.
func emitLog(logger LogSink, level, format string, args ...any) {
	if logger == nil || level == "" {
		return
	}
	switch level {
	case "info":
		logger.Info(format, args...)
	case "warning":
		logger.Warning(format, args...)
	case "error":
		logger.Error(format, args...)
	}
}
