package alerting

import (
	"context"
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
// @brief Enumerate alert notification event types.
// @satisfies DES-122 REQ-081 REQ-082 REQ-083
const (
	EventFiring   = "firing"
	EventRepeat   = "repeat"
	EventResolved = "resolved"
)

const (
	defaultFailThreshold           = 3
	defaultRecoveryThreshold       = 2
	defaultCooldown                = 300 * time.Second
	defaultRepeatInterval          = 3600 * time.Second
	defaultMaxNotificationsPerHour = 20
	defaultEventRingCapacity       = 50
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

// Config holds validated runtime settings for the alerting engine and Pushover delivery.
// @brief Carry hysteresis thresholds, anti-flood intervals, rate caps, and Pushover settings.
// @details PushoverToken and PushoverUser are strictly internal and never serialized into snapshots or logs.
// @satisfies PRJ-015 CTN-020 DES-122 REQ-075 REQ-076 REQ-077 REQ-087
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
}

// DefaultConfig returns a Config initialized with canonical schema defaults.
// @brief Construct default alerting runtime settings.
// @details Sets fail=3, recovery=2, cooldown=300s, repeat=3600s, rate=20/h, priority=0, empty credentials.
// @return Default Config value.
// @satisfies REQ-075 REQ-076 REQ-077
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

// @brief Normalize unset positive-only numeric fields to safe schema defaults.
// @satisfies REQ-075 REQ-076 REQ-077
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
	Reason         string `json:"reason,omitempty"`
	Detail         string `json:"detail,omitempty"`
}

// Snapshot captures the complete credential-free state of the alerting subsystem.
// @brief Represent point-in-time alerting configuration summary, active alerts, and recent events.
// @details Exposes pushover_configured boolean only and never contains token or user strings.
// @satisfies CTN-020 DES-122 DES-126 REQ-088
type Snapshot struct {
	Enabled                 bool               `json:"enabled"`
	PushoverConfigured      bool               `json:"pushover_configured"`
	PushoverPriority        int                `json:"pushover_priority"`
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
// @brief Configure alerting rules, Pushover client, event buffer capacity, and test hooks.
// @details Optional Now callback, Hostname, and Client support fully deterministic tests.
// @satisfies DES-122 DES-123
type EngineOptions struct {
	Config        Config
	Client        *PushoverClient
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
	lastTransitionAt      time.Time
	lastFiringNotifiedAt  time.Time
	lastNotifiedAt        time.Time
}

// Engine evaluates monitoring samples with hysteresis and anti-flood rules and delivers Pushover notifications.
// @brief Execute alert state evaluation and exclusive Pushover delivery inside THR:main#alerting.
// @details Thread-safe; supports live SIGHUP configuration updates and exposes credential-free snapshots.
// @satisfies PRJ-015 CTN-018 CTN-020 CTN-021 DES-122 DES-123 REQ-081 REQ-082 REQ-083 REQ-084 REQ-085 REQ-086 REQ-087
type Engine struct {
	client   *PushoverClient
	hostname string
	now      func() time.Time
	eventCap int

	mu                 sync.RWMutex
	cfg                Config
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
// @brief Create a new alerting Engine.
// @details Defaults to DefaultPushoverEndpoint client, OS hostname, UTC clock, and 50-event ring buffer.
// @param opts EngineOptions specifying configuration, Pushover client, and optional test hooks.
// @return Initialized Engine pointer.
// @satisfies DES-122 DES-123
func NewEngine(opts EngineOptions) *Engine {
	client := opts.Client
	if client == nil {
		client = NewPushoverClient("", nil)
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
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
	return &Engine{
		client:   client,
		hostname: host,
		now:      nowFn,
		eventCap: capEvents,
		cfg:      opts.Config.normalized(),
		logger:   opts.Logger,
		states:   make(map[string]*keyState),
		events:   make([]Event, 0, capEvents),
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

// UpdateConfig applies new alerting thresholds, anti-flood intervals, and Pushover settings live.
// @brief Update alerting configuration without restarting the process.
// @details Thread-safe; preserves active per-key alert states and sliding hourly window.
// @param cfg Updated alerting Config.
// @satisfies DES-122 REQ-075 REQ-076 REQ-077 REQ-087
func (e *Engine) UpdateConfig(cfg Config) {
	norm := cfg.normalized()
	e.mu.Lock()
	e.cfg = norm
	e.mu.Unlock()
}

// Run consumes monitoring samples from samples until ctx is canceled or the channel closes.
// @brief Run the supervised alerting consumer loop inside THR:main#alerting.
// @details Processes each sample sequentially with hysteresis, anti-flood controls, and Pushover delivery.
// @param ctx Cancellation context owned by the supervisor.
// @param samples Read-only channel carrying monitoring.Sample values from THR:main#monitoring.
// @satisfies PRJ-015 DES-122 DES-125 REQ-081 REQ-085 REQ-087
func (e *Engine) Run(ctx context.Context, samples <-chan monitoring.Sample) {
	for {
		select {
		case <-ctx.Done():
			return
		case sample, ok := <-samples:
			if !ok {
				return
			}
			e.ProcessSample(ctx, sample)
		}
	}
}

type pendingNotification struct {
	key       string
	module    string
	eventType string
	sample    monitoring.Sample
	cfg       Config
	ts        time.Time
	msg       PushoverMessage
}

// ProcessSample evaluates one monitoring sample against hysteresis and anti-flood rules and dispatches Pushover notifications if warranted.
// @brief Evaluate one monitoring sample and perform exclusive Pushover delivery when triggered.
// @details Releases internal mutex before network I/O so REST snapshot queries never block on Pushover latency.
// @param ctx Context bounding any outbound Pushover HTTP call.
// @param sample Observed monitoring.Sample.
// @satisfies PRJ-015 CTN-020 DES-122 REQ-081 REQ-082 REQ-083 REQ-084 REQ-085 REQ-086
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
			st.lastTransitionAt = ts
		case StateFiring:
			st.consecutiveRecoveries++
			if st.consecutiveRecoveries >= cfg.RecoveryThreshold {
				wasNotified := st.notifiedFiring
				st.state = StateOK
				st.consecutiveRecoveries = 0
				st.notifiedFiring = false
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

	if !cfg.PushoverConfigured() {
		reason := "pushover credentials not configured"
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
	return &pendingNotification{
		key:       st.key,
		module:    st.module,
		eventType: eventType,
		sample:    sample,
		cfg:       cfg,
		ts:        ts,
		msg:       msg,
	}, "", "", nil
}

// @brief Perform outbound Pushover HTTP delivery outside the mutex and record sanitized outcome.
// @satisfies CTN-020 DES-123 REQ-084 REQ-085 REQ-086
func (e *Engine) deliverNotification(ctx context.Context, p *pendingNotification) {
	sendCtx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()

	err := e.client.Send(sendCtx, p.cfg.PushoverToken, p.cfg.PushoverUser, p.msg)

	e.mu.Lock()
	logger := e.logger
	st := e.ensureKeyLocked(p.key, p.module)
	if err != nil {
		sanitized := RedactSecrets(err.Error(), p.cfg.PushoverToken, p.cfg.PushoverUser)
		e.recordEventLocked(Event{
			Timestamp:      p.ts.Format(time.RFC3339),
			Key:            p.key,
			Module:         p.module,
			Type:           p.eventType,
			SampleState:    p.sample.State,
			DeliveryStatus: DeliveryFailed,
			Reason:         sanitized,
			Detail:         sampleDetail(p.sample),
		})
		e.lastDeliveryStatus = DeliveryFailed
		e.lastDeliveryAt = p.ts
		e.lastDeliveryError = sanitized
		e.mu.Unlock()
		emitLog(logger, "error", "alerting pushover delivery failed for key=%s type=%s: %s", p.key, p.eventType, sanitized)
		return
	}

	e.pruneSentLocked(p.ts)
	e.sentTimestamps = append(e.sentTimestamps, p.ts)
	st.lastNotifiedAt = p.ts
	if p.eventType == EventFiring || p.eventType == EventRepeat {
		st.notifiedFiring = true
		if p.eventType == EventFiring {
			st.lastFiringNotifiedAt = p.ts
		}
	}
	e.recordEventLocked(Event{
		Timestamp:      p.ts.Format(time.RFC3339),
		Key:            p.key,
		Module:         p.module,
		Type:           p.eventType,
		SampleState:    p.sample.State,
		DeliveryStatus: DeliverySent,
		Detail:         sampleDetail(p.sample),
	})
	e.lastDeliveryStatus = DeliverySent
	e.lastDeliveryAt = p.ts
	e.lastDeliveryError = ""
	e.mu.Unlock()
	emitLog(logger, "info", "alerting pushover notification sent for key=%s type=%s state=%s", p.key, p.eventType, p.sample.State)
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
	snap := Snapshot{
		Enabled:                 cfg.Enabled,
		PushoverConfigured:      cfg.PushoverConfigured(),
		PushoverPriority:        cfg.PushoverPriority,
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
