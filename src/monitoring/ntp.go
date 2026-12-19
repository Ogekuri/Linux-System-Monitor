package monitoring

import (
	"context"
	"fmt"
	"math"
	"sync"
	"syscall"
	"time"
)

const (
	// NTPModuleName is the canonical identifier of the ntp monitoring module.
	NTPModuleName          = "ntp"
	defaultNTPInterval     = 60 * time.Second
	defaultNTPMaxOffsetMs  = 500.0
	maxAllowedNTPOffsetMs  = 60000.0
	adjtimexStatusUnsync   = 0x0040
	adjtimexStatusNano     = 0x2000
	adjtimexStateTimeError = 5
)

// NTPCheck declares kernel NTP clock synchronization thresholds.
// @brief Configure kernel clock synchronization bounds for NTPModule.
// @details MaxOffsetMs defaults to 500 ms when omitted or zero.
// @satisfies PRJ-023 CTN-026 DES-161 REQ-149 REQ-150
type NTPCheck struct {
	MaxOffsetMs  float64 `json:"max_offset_ms,omitempty"`
	SkipAlerting bool    `json:"skip_alerting,omitempty"`
}

// NTPClockStatus captures read-only Linux kernel clock synchronization metrics.
// @brief Decouple NTPModule from syscall.Adjtimex for deterministic unit tests.
// @satisfies DES-161 REQ-150
type NTPClockStatus struct {
	Synced     bool
	OffsetMs   float64
	MaxErrorMs float64
}

// NTPStatusFunc queries kernel clock synchronization status in read-only mode.
// @brief Abstract read-only syscall.Adjtimex for deterministic NTP monitoring tests.
// @satisfies DES-161 REQ-150
type NTPStatusFunc func() (NTPClockStatus, error)

// NTPModuleOptions configures an NTPModule instance.
// @brief Configure injectable adjtimex provider, optional initial NTPCheck, and clock hook.
// @satisfies DES-161 REQ-150
type NTPModuleOptions struct {
	Status NTPStatusFunc
	Check  *NTPCheck
	Now    func() time.Time
}

// NTPModule probes Linux kernel NTP synchronization via read-only syscall.Adjtimex without root privileges.
// @brief Implement the pluggable ntp clock-synchronization monitoring module.
// @details Verifies STA_UNSYNC is clear and estimated offset stays within MaxOffsetMs using Go stdlib only.
// @satisfies PRJ-023 CTN-026 CTN-019 DES-149 DES-161 REQ-148 REQ-150
type NTPModule struct {
	status NTPStatusFunc
	now    func() time.Time

	mu    sync.RWMutex
	check *NTPCheck
}

// NewNTPModule constructs an NTPModule from the provided options.
// @brief Create a pluggable ntp monitoring module instance.
// @details Defaults Status to DefaultNTPStatus and Now to time.Now().UTC(). Complexity: O(1).
// @param opts NTPModuleOptions carrying Status, optional Check, and Now clock.
// @return Initialized NTPModule pointer.
// @satisfies PRJ-023 DES-161 REQ-150
func NewNTPModule(opts NTPModuleOptions) *NTPModule {
	statusFn := opts.Status
	if statusFn == nil {
		statusFn = DefaultNTPStatus
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	var cp *NTPCheck
	if opts.Check != nil {
		v := *opts.Check
		cp = &v
	}
	return &NTPModule{
		status: statusFn,
		now:    nowFn,
		check:  cp,
	}
}

// DefaultNTPStatus queries the Linux kernel clock state via read-only syscall.Adjtimex (Modes=0).
// @brief Read kernel NTP sync status, offset, and maximum error without elevated privileges.
// @details Complexity: O(1). Side effects: none (read-only adjtimex call).
// @return NTPClockStatus metrics or OS syscall error.
// @satisfies CTN-026 DES-161 REQ-150
func DefaultNTPStatus() (NTPClockStatus, error) {
	var tx syscall.Timex
	state, err := syscall.Adjtimex(&tx)
	if err != nil {
		return NTPClockStatus{}, err
	}
	synced := (tx.Status&adjtimexStatusUnsync) == 0 && state != adjtimexStateTimeError
	offsetVal := float64(tx.Offset)
	var offsetMs float64
	if (tx.Status & adjtimexStatusNano) != 0 {
		offsetMs = offsetVal / 1e6
	} else {
		offsetMs = offsetVal / 1e3
	}
	maxErrMs := float64(tx.Maxerror) / 1e3
	return NTPClockStatus{
		Synced:     synced,
		OffsetMs:   math.Round(offsetMs*1000) / 1000,
		MaxErrorMs: math.Round(maxErrMs*1000) / 1000,
	}, nil
}

// Name returns the canonical monitoring module name ("ntp").
// @brief Return the canonical ntp module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-161
func (m *NTPModule) Name() string {
	return NTPModuleName
}

// Enabled reports whether the ntp module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:ntp-enabled is yes.
// @satisfies DES-161 REQ-148
func (m *NTPModule) Enabled(cfg Config) bool {
	return cfg.NTPEnabled
}

// Interval returns the independent polling cadence configured for ntp.
// @brief Implement ScheduledModule to supply the ntp polling interval.
// @details Falls back to 60s when cfg.NTPInterval is non-positive. Complexity: O(1).
// @param cfg Active monitoring Config.
// @return Positive polling interval duration.
// @satisfies DES-138 REQ-148
func (m *NTPModule) Interval(cfg Config) time.Duration {
	if cfg.NTPInterval > 0 {
		return cfg.NTPInterval
	}
	return defaultNTPInterval
}

// UpdateChecks replaces the active NTP check configuration safely for live SIGHUP reloads.
// @brief Update configured NTP check under mutex.
// @details Complexity: O(1). Side effects: replaces check pointer.
// @param spec Validated ChecksSpec containing optional NTP target.
// @satisfies DES-161 DES-163 REQ-140
func (m *NTPModule) UpdateChecks(spec ChecksSpec) {
	var cp *NTPCheck
	if spec.NTP != nil {
		v := *spec.NTP
		cp = &v
	}
	m.mu.Lock()
	m.check = cp
	m.mu.Unlock()
}

// Probe satisfies Module by returning the synthesized aggregate sample over ProbeAll.
// @brief Execute the configured NTP probe and return an aggregate summary Sample.
// @param ctx Bounded probe context.
// @return Synthesized aggregate Sample.
// @satisfies DES-149 DES-161 REQ-135 REQ-150
func (m *NTPModule) Probe(ctx context.Context) Sample {
	samples := m.ProbeAll(ctx)
	return aggregateSamples(NTPModuleName, samples, m.now().UTC())
}

// ProbeAll probes Linux kernel NTP synchronization when configured in checks.json.
// @brief Evaluate kernel clock sync status and offset bounds emitting key "ntp:kernel".
// @details Returns nil when no ntp section is configured in checks.json so unconfigured hosts remain idle.
// @param ctx Bounded probe context.
// @return Single-element slice containing the ntp:kernel Sample, or nil if unconfigured.
// @satisfies PRJ-023 CTN-026 DES-149 DES-161 REQ-135 REQ-150
func (m *NTPModule) ProbeAll(ctx context.Context) []Sample {
	m.mu.RLock()
	var chk *NTPCheck
	if m.check != nil {
		v := *m.check
		chk = &v
	}
	m.mu.RUnlock()

	if chk == nil {
		return nil
	}

	start := m.now().UTC()
	const key = "ntp:kernel"
	if err := ctx.Err(); err != nil {
		return []Sample{{
			Module:       NTPModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       "ntp: probe canceled",
			Error:        err.Error(),
			CheckedAt:    start.Format(time.RFC3339),
			SkipAlerting: chk.SkipAlerting,
		}}
	}

	st, err := m.status()
	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())
	if err != nil {
		return []Sample{{
			Module:       NTPModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       "ntp: adjtimex read failed",
			Error:        err.Error(),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}}
	}

	syncedVal := 0.0
	if st.Synced {
		syncedVal = 1.0
	}
	metrics := map[string]float64{
		"synced":       syncedVal,
		"offset_ms":    st.OffsetMs,
		"max_error_ms": st.MaxErrorMs,
	}

	maxOffset := chk.MaxOffsetMs
	if maxOffset <= 0 {
		maxOffset = defaultNTPMaxOffsetMs
	}
	if !st.Synced {
		return []Sample{{
			Module:       NTPModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("kernel clock unsynchronized (offset %.3fms, max_error %.3fms)", st.OffsetMs, st.MaxErrorMs),
			Metrics:      metrics,
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}}
	}
	if math.Abs(st.OffsetMs) > maxOffset {
		return []Sample{{
			Module:       NTPModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("kernel clock offset %.3fms exceeds %.1fms", st.OffsetMs, maxOffset),
			Metrics:      metrics,
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}}
	}

	return []Sample{{
		Module:       NTPModuleName,
		Key:          key,
		Healthy:      true,
		State:        StateRunning,
		Detail:       fmt.Sprintf("kernel clock synchronized (offset %.3fms, max_error %.3fms)", st.OffsetMs, st.MaxErrorMs),
		Metrics:      metrics,
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}}
}
