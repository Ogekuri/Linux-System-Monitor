package monitoring

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	// SystemdUnitsModuleName is the canonical identifier of the systemd_units monitoring module.
	SystemdUnitsModuleName     = "systemd_units"
	defaultSystemdUnitsInterval = 15 * time.Second
	perUnitProbeBudget         = 3 * time.Second
)

// SystemdUnitsModule probes configured systemd units and timers via unprivileged `systemctl is-active`.
// @brief Implement the pluggable multi-target systemd_units monitoring module.
// @details Implements Module, ScheduledModule, MultiProbeModule, and ConfigurableModule using Go stdlib only and an injectable CommandRunner.
// @satisfies PRJ-021 CTN-024 CTN-019 DES-149 DES-151 REQ-133 REQ-136 REQ-140
type SystemdUnitsModule struct {
	run CommandRunner
	now func() time.Time

	mu     sync.RWMutex
	checks []SystemdUnitCheck
}

// SystemdUnitsModuleOptions configures a SystemdUnitsModule instance.
// @brief Configure injectable command runner, initial unit checks, and optional clock hook.
// @satisfies DES-151 REQ-136
type SystemdUnitsModuleOptions struct {
	Runner CommandRunner
	Checks []SystemdUnitCheck
	Now    func() time.Time
}

// NewSystemdUnitsModule constructs a SystemdUnitsModule from the provided options.
// @brief Create a pluggable systemd_units monitoring module instance.
// @details Defaults Runner to DefaultCommandRunner and Now to time.Now().UTC(). Complexity: O(N) over initial checks.
// @param opts SystemdUnitsModuleOptions carrying Runner, Checks, and optional Now clock.
// @return Initialized SystemdUnitsModule pointer.
// @satisfies PRJ-021 DES-151 REQ-136
func NewSystemdUnitsModule(opts SystemdUnitsModuleOptions) *SystemdUnitsModule {
	runner := opts.Runner
	if runner == nil {
		runner = DefaultCommandRunner
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	cp := make([]SystemdUnitCheck, len(opts.Checks))
	copy(cp, opts.Checks)
	return &SystemdUnitsModule{
		run:    runner,
		now:    nowFn,
		checks: cp,
	}
}

// Name returns the canonical monitoring module name ("systemd_units").
// @brief Return the canonical systemd_units module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-151
func (m *SystemdUnitsModule) Name() string {
	return SystemdUnitsModuleName
}

// Enabled reports whether the systemd_units module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:systemd-units-enabled is yes.
// @satisfies DES-151 REQ-133
func (m *SystemdUnitsModule) Enabled(cfg Config) bool {
	return cfg.SystemdUnitsEnabled
}

// Interval returns the independent polling cadence configured for systemd_units.
// @brief Implement ScheduledModule to supply the systemd_units polling interval.
// @details Falls back to 15s when cfg.SystemdUnitsInterval is non-positive. Complexity: O(1).
// @param cfg Active monitoring Config.
// @return Positive polling interval duration.
// @satisfies DES-138 REQ-133
func (m *SystemdUnitsModule) Interval(cfg Config) time.Duration {
	if cfg.SystemdUnitsInterval > 0 {
		return cfg.SystemdUnitsInterval
	}
	return defaultSystemdUnitsInterval
}

// UpdateChecks replaces the active unit check list safely for live SIGHUP reloads.
// @brief Update configured systemd unit targets under mutex.
// @details Complexity: O(N). Side effects: replaces unit check slice.
// @param spec Validated ChecksSpec containing updated SystemdUnits targets.
// @satisfies DES-151 REQ-140
func (m *SystemdUnitsModule) UpdateChecks(spec ChecksSpec) {
	cp := make([]SystemdUnitCheck, len(spec.SystemdUnits))
	copy(cp, spec.SystemdUnits)
	m.mu.Lock()
	m.checks = cp
	m.mu.Unlock()
}

// Probe satisfies Module by returning the synthesized aggregate sample over ProbeAll.
// @brief Execute all configured unit probes and return an aggregate summary Sample.
// @details Prefer Runner executing MultiProbeModule.ProbeAll for per-unit samples.
// @param ctx Bounded probe context.
// @return Synthesized aggregate Sample.
// @satisfies DES-149 DES-151 REQ-135 REQ-136
func (m *SystemdUnitsModule) Probe(ctx context.Context) Sample {
	samples := m.ProbeAll(ctx)
	return aggregateSamples(SystemdUnitsModuleName, samples, m.now().UTC())
}

// ProbeAll probes every configured systemd unit via `systemctl is-active` and returns one Sample per unit.
// @brief Execute `systemctl is-active <unit>` for each configured target without elevated privileges.
// @details Emits key "systemd_units:<unit>", healthy iff trimmed lowercase stdout equals expected_state (default "active").
// @param ctx Bounded probe context.
// @return Slice of per-unit Sample results in configuration order.
// @satisfies PRJ-021 CTN-024 DES-149 DES-151 REQ-135 REQ-136
func (m *SystemdUnitsModule) ProbeAll(ctx context.Context) []Sample {
	m.mu.RLock()
	checks := make([]SystemdUnitCheck, len(m.checks))
	copy(checks, m.checks)
	m.mu.RUnlock()

	if len(checks) == 0 {
		return nil
	}

	out := make([]Sample, 0, len(checks))
	for _, chk := range checks {
		out = append(out, m.probeOne(ctx, chk))
	}
	return out
}

// @brief Probe a single systemd unit with bounded sub-timeout.
// @satisfies DES-151 REQ-136
func (m *SystemdUnitsModule) probeOne(ctx context.Context, chk SystemdUnitCheck) Sample {
	start := m.now().UTC()
	key := SystemdUnitsModuleName + ":" + chk.Unit
	expected := chk.ExpectedState
	if expected == "" {
		expected = "active"
	}

	if ctx.Err() != nil {
		return Sample{
			Module:       SystemdUnitsModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("unit %s: probe canceled", chk.Unit),
			Error:        fmt.Sprintf("systemctl is-active %s canceled: %v", chk.Unit, ctx.Err()),
			CheckedAt:    start.Format(time.RFC3339),
			DurationMs:   0,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	unitCtx, cancel := context.WithTimeout(ctx, perUnitProbeBudget)
	stdout, stderr, exitCode, err := m.run(unitCtx, "systemctl", "is-active", chk.Unit)
	cancel()

	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())

	if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		reason := ctx.Err()
		if reason == nil {
			reason = err
		}
		return Sample{
			Module:       SystemdUnitsModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("unit %s: timeout", chk.Unit),
			Error:        fmt.Sprintf("systemctl is-active %s timeout/canceled: %v", chk.Unit, reason),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	raw := strings.ToLower(strings.TrimSpace(string(stdout)))
	if idx := strings.IndexByte(raw, '\n'); idx >= 0 {
		raw = strings.TrimSpace(raw[:idx])
	}
	if raw == "" {
		return Sample{
			Module:       SystemdUnitsModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("unit %s: probe error", chk.Unit),
			Error:        formatProbeError(stderr, exitCode, err),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	if raw == expected {
		return Sample{
			Module:       SystemdUnitsModuleName,
			Key:          key,
			Healthy:      true,
			State:        StateRunning,
			Detail:       fmt.Sprintf("unit %s: %s", chk.Unit, raw),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	return Sample{
		Module:       SystemdUnitsModuleName,
		Key:          key,
		Healthy:      false,
		State:        StateDegraded,
		Detail:       fmt.Sprintf("unit %s: %s (expected %s)", chk.Unit, raw, expected),
		FailedUnits:  []string{chk.Unit},
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}
