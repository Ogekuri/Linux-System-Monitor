// Package monitoring provides the modular monitoring framework and pluggable system-state probes.
package monitoring

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Canonical system-state constants normalized by monitoring modules.
// @brief Define canonical system state names reported in monitoring samples.
// @details Aligned with systemd is-system-running output tokens.
// @satisfies PRJ-014 DES-120 REQ-078
const (
	StateRunning      = "running"
	StateDegraded     = "degraded"
	StateStarting     = "starting"
	StateStopping     = "stopping"
	StateMaintenance  = "maintenance"
	StateInitializing = "initializing"
	StateOffline      = "offline"
	StateUnknown      = "unknown"
)

const (
	defaultPollInterval = 15 * time.Second
	defaultProbeTimeout = 5 * time.Second
	minProbeTimeout     = 100 * time.Millisecond
)

// LogSink receives structured monitoring diagnostic log messages.
// @brief Decouple monitoring logging from the concrete supervisor syslog logger.
// @details Implementations must be safe for concurrent invocation.
// @satisfies DES-120 CTN-019
type LogSink interface {
	Info(format string, args ...any)
	Warning(format string, args ...any)
	Error(format string, args ...any)
}

// Config holds runtime settings for the monitoring worker and its modules.
// @brief Carry validated monitoring polling interval and per-module enable flags.
// @details Updated live on SIGHUP reloads via Runner.UpdateConfig.
// @satisfies PRJ-014 DES-120 REQ-074 REQ-087
type Config struct {
	PollInterval     time.Duration
	SystemctlEnabled bool
	ProbeTimeout     time.Duration
}

// DefaultConfig returns a Config initialized with canonical schema defaults.
// @brief Construct default monitoring runtime settings.
// @details Defaults to 15s polling interval, systemctl module enabled, and 5s bounded probe timeout.
// @return Default Config value.
// @satisfies REQ-074 DES-121
func DefaultConfig() Config {
	return Config{
		PollInterval:     defaultPollInterval,
		SystemctlEnabled: true,
		ProbeTimeout:     defaultProbeTimeout,
	}
}

// @brief Normalize unset timing durations to safe bounded defaults.
// @satisfies DES-121 REQ-074
func (c Config) normalized() Config {
	if c.PollInterval <= 0 {
		c.PollInterval = defaultPollInterval
	}
	if c.ProbeTimeout <= 0 {
		c.ProbeTimeout = defaultProbeTimeout
	}
	if c.ProbeTimeout > c.PollInterval && c.PollInterval >= minProbeTimeout {
		c.ProbeTimeout = c.PollInterval
	}
	return c
}

// Sample represents one immutable observation emitted by a monitoring module.
// @brief Capture a single point-in-time probe result for observability and alerting handoff.
// @details Produced inside THR:main#monitoring and forwarded over a bounded channel to THR:main#alerting.
// @satisfies PRJ-014 DES-120 DES-121 DES-125 REQ-078 REQ-079 REQ-080
type Sample struct {
	Module      string   `json:"module"`
	Key         string   `json:"key"`
	Healthy     bool     `json:"healthy"`
	State       string   `json:"state"`
	Detail      string   `json:"detail,omitempty"`
	FailedUnits []string `json:"failed_units,omitempty"`
	Error       string   `json:"error,omitempty"`
	CheckedAt   string   `json:"checked_at"`
	DurationMs  int64    `json:"duration_ms"`
}

// @brief Create an isolated copy of a Sample slice-backed fields.
// @satisfies DES-121
func cloneSample(s Sample) Sample {
	if len(s.FailedUnits) > 0 {
		units := make([]string, len(s.FailedUnits))
		copy(units, s.FailedUnits)
		s.FailedUnits = units
	}
	return s
}

// ModuleStatus describes the latest observed state and counters for one registered module.
// @brief Represent per-module monitoring status in REST and Web UI snapshots.
// @details Stored under mutex inside Runner and cloned when Snapshot is queried.
// @satisfies DES-121 REQ-088
type ModuleStatus struct {
	Name       string  `json:"name"`
	Enabled    bool    `json:"enabled"`
	LastSample *Sample `json:"last_sample,omitempty"`
	LastError  string  `json:"last_error,omitempty"`
	CheckCount int64   `json:"check_count"`
	ErrorCount int64   `json:"error_count"`
}

// Snapshot captures the complete thread-safe state of the monitoring subsystem.
// @brief Represent point-in-time monitoring status exposed via REST API and Web UI.
// @details Contains zero credentials and deep-copied module records.
// @satisfies DES-121 DES-126 REQ-088
type Snapshot struct {
	PollIntervalSec int            `json:"poll_interval_sec"`
	ActiveModules   int            `json:"active_modules"`
	DroppedSamples  int64          `json:"dropped_samples"`
	UpdatedAt       string         `json:"updated_at,omitempty"`
	Modules         []ModuleStatus `json:"modules"`
}

// Module defines the pluggable interface implemented by every monitoring probe.
// @brief Abstract a single modular monitoring check executed by Runner.
// @details Implementations must honor context cancellation and must not import or invoke alerting directly.
// @satisfies PRJ-014 CTN-019 DES-120
type Module interface {
	Name() string
	Enabled(cfg Config) bool
	Probe(ctx context.Context) Sample
}

// Registry maintains an ordered collection of pluggable monitoring modules.
// @brief Store and enumerate registered monitoring modules deterministically.
// @details Thread-safe for concurrent registration and enumeration.
// @satisfies PRJ-014 DES-120
type Registry struct {
	mu      sync.RWMutex
	order   []string
	modules map[string]Module
}

// NewRegistry creates an empty monitoring module Registry.
// @brief Construct a new Registry instance.
// @details Complexity: O(1). Side effects: none.
// @return Initialized Registry pointer.
// @satisfies DES-120
func NewRegistry() *Registry {
	return &Registry{
		modules: make(map[string]Module),
	}
}

// Register adds or replaces a monitoring module in deterministic order.
// @brief Register a pluggable monitoring module by its canonical name.
// @details Ignores nil modules or modules with empty names. Complexity: O(1).
// @param m Module implementation to register.
// @satisfies DES-120
func (r *Registry) Register(m Module) {
	if m == nil || m.Name() == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	name := m.Name()
	if _, exists := r.modules[name]; !exists {
		r.order = append(r.order, name)
	}
	r.modules[name] = m
}

// Modules returns all registered modules in registration order.
// @brief Return a snapshot slice of registered monitoring modules.
// @details Complexity: O(N) where N is the number of registered modules.
// @return Ordered slice of Module instances.
// @satisfies DES-120
func (r *Registry) Modules() []Module {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Module, 0, len(r.order))
	for _, name := range r.order {
		out = append(out, r.modules[name])
	}
	return out
}

// RunnerOptions configures a monitoring Runner instance.
// @brief Configure monitoring runner registry, initial settings, output channel, and optional test hooks.
// @details Optional Now callback and Logger enable deterministic testing without global state.
// @satisfies DES-120 DES-121 DES-125
type RunnerOptions struct {
	Registry *Registry
	Config   Config
	Output   chan<- Sample
	Now      func() time.Time
	Logger   LogSink
}

// Runner executes registered monitoring modules on a schedule with timeout, panic isolation, and snapshot storage.
// @brief Orchestrate periodic monitoring probes inside THR:main#monitoring.
// @details Maintains mutex-protected snapshots, supports live SIGHUP config updates, and emits samples non-blockingly over a bounded channel.
// @satisfies PRJ-014 CTN-018 CTN-019 DES-120 DES-121 DES-125 REQ-074 REQ-087
type Runner struct {
	registry *Registry
	out      chan<- Sample
	now      func() time.Time
	reloadCh chan struct{}

	mu        sync.RWMutex
	cfg       Config
	logger    LogSink
	statuses  map[string]*ModuleStatus
	updatedAt time.Time
	dropped   int64
}

// NewRunner creates a Runner for executing registered monitoring modules.
// @brief Construct a new monitoring Runner.
// @details Initializes status entries for all currently registered modules.
// @param opts RunnerOptions specifying registry, config, channel, and optional clock/logger.
// @return Initialized Runner pointer.
// @satisfies DES-120 DES-121
func NewRunner(opts RunnerOptions) *Runner {
	reg := opts.Registry
	if reg == nil {
		reg = NewRegistry()
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	cfg := opts.Config.normalized()
	statuses := make(map[string]*ModuleStatus)
	for _, m := range reg.Modules() {
		statuses[m.Name()] = &ModuleStatus{
			Name:    m.Name(),
			Enabled: m.Enabled(cfg),
		}
	}
	return &Runner{
		registry: reg,
		out:      opts.Output,
		now:      nowFn,
		reloadCh: make(chan struct{}, 1),
		cfg:      cfg,
		logger:   opts.Logger,
		statuses: statuses,
	}
}

// SetLogger updates the active log sink safely for live syslog reconfiguration.
// @brief Replace the monitoring runner log sink under mutex.
// @details Complexity: O(1). Side effects: updates logger reference.
// @param logger New LogSink implementation (may be nil).
// @satisfies DES-120 REQ-087
func (r *Runner) SetLogger(logger LogSink) {
	r.mu.Lock()
	r.logger = logger
	r.mu.Unlock()
}

// UpdateConfig applies new monitoring configuration live and wakes the polling loop.
// @brief Update polling interval and module enablement live without restarting the process.
// @details Thread-safe; sends a non-blocking notification on reloadCh so Run resets its ticker immediately.
// @param cfg Updated monitoring Config.
// @satisfies DES-121 REQ-074 REQ-087
func (r *Runner) UpdateConfig(cfg Config) {
	norm := cfg.normalized()
	r.mu.Lock()
	r.cfg = norm
	for _, m := range r.registry.Modules() {
		st, ok := r.statuses[m.Name()]
		if !ok {
			st = &ModuleStatus{Name: m.Name()}
			r.statuses[m.Name()] = st
		}
		st.Enabled = m.Enabled(norm)
	}
	r.mu.Unlock()

	select {
	case r.reloadCh <- struct{}{}:
	default:
	}
}

// Run executes an immediate probe cycle and continues polling until ctx is canceled.
// @brief Run the supervised monitoring polling loop until context cancellation.
// @details Responds dynamically to live UpdateConfig notifications by resetting the polling ticker.
// @param ctx Cancellation context owned by the supervisor.
// @satisfies PRJ-014 DES-121 DES-125 REQ-074 REQ-087
func (r *Runner) Run(ctx context.Context) {
	r.RunOnce(ctx)

	r.mu.RLock()
	interval := r.cfg.PollInterval
	r.mu.RUnlock()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.RunOnce(ctx)
		case <-r.reloadCh:
			r.mu.RLock()
			newInterval := r.cfg.PollInterval
			r.mu.RUnlock()
			if newInterval != interval {
				ticker.Reset(newInterval)
				interval = newInterval
			}
			r.RunOnce(ctx)
		}
	}
}

// RunOnce executes one isolated probe cycle across all enabled registered modules.
// @brief Probe every enabled module once with bounded timeout, panic isolation, and non-blocking delivery.
// @details Updates mutex-protected snapshots even when alerting channel is full or nil.
// @param ctx Parent context bounded further by each module's ProbeTimeout.
// @satisfies DES-120 DES-121 DES-125 REQ-078 REQ-079 REQ-080
func (r *Runner) RunOnce(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	r.mu.RLock()
	cfg := r.cfg
	logger := r.logger
	r.mu.RUnlock()

	modules := r.registry.Modules()
	for _, mod := range modules {
		if ctx.Err() != nil {
			return
		}
		name := mod.Name()
		enabled := mod.Enabled(cfg)
		if !enabled {
			r.mu.Lock()
			st := r.ensureStatusLocked(name)
			st.Enabled = false
			r.updatedAt = r.now().UTC()
			r.mu.Unlock()
			continue
		}

		sample := r.probeModuleIsolated(ctx, mod, cfg.ProbeTimeout)
		sampleCopy := cloneSample(sample)

		r.mu.Lock()
		st := r.ensureStatusLocked(name)
		st.Enabled = true
		st.CheckCount++
		st.LastSample = &sampleCopy
		st.LastError = sampleCopy.Error
		if sampleCopy.Error != "" {
			st.ErrorCount++
		}
		r.updatedAt = r.now().UTC()
		r.mu.Unlock()

		if sampleCopy.Error != "" && logger != nil {
			logger.Warning("monitoring module=%s probe error: %s", name, sampleCopy.Error)
		}

		if r.out != nil {
			select {
			case r.out <- cloneSample(sampleCopy):
			default:
				r.mu.Lock()
				r.dropped++
				r.mu.Unlock()
				if logger != nil {
					logger.Warning("monitoring sample dropped: alerting channel full (module=%s key=%s)", sampleCopy.Module, sampleCopy.Key)
				}
			}
		}
	}
}

// @brief Execute one module Probe with bounded timeout and panic recovery.
// @satisfies DES-121 REQ-079
func (r *Runner) probeModuleIsolated(ctx context.Context, mod Module, timeout time.Duration) (sample Sample) {
	start := r.now().UTC()
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	defer func() {
		if rec := recover(); rec != nil {
			now := r.now().UTC()
			sample = Sample{
				Module:     mod.Name(),
				Key:        mod.Name() + ":panic",
				Healthy:    false,
				State:      StateUnknown,
				Detail:     "monitoring probe recovered from panic",
				Error:      fmt.Sprintf("probe panic: %v", rec),
				CheckedAt:  now.Format(time.RFC3339),
				DurationMs: maxInt64(0, now.Sub(start).Milliseconds()),
			}
		}
	}()

	sample = mod.Probe(probeCtx)
	now := r.now().UTC()
	if sample.Module == "" {
		sample.Module = mod.Name()
	}
	if sample.Key == "" {
		sample.Key = sample.Module
	}
	if sample.State == "" {
		sample.State = StateUnknown
	}
	if sample.CheckedAt == "" {
		sample.CheckedAt = now.Format(time.RFC3339)
	}
	if sample.DurationMs < 0 {
		sample.DurationMs = 0
	}
	if sample.DurationMs == 0 {
		sample.DurationMs = maxInt64(0, now.Sub(start).Milliseconds())
	}
	return sample
}

// Snapshot returns a thread-safe deep copy of the monitoring status.
// @brief Return point-in-time monitoring status for REST API and Web UI consumers.
// @details Complexity: O(M) over M registered modules. Side effects: none.
// @return Copy of Snapshot with cloned module status entries.
// @satisfies DES-121 DES-126 REQ-088
func (r *Runner) Snapshot() Snapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()

	mods := r.registry.Modules()
	out := make([]ModuleStatus, 0, len(mods))
	active := 0
	for _, m := range mods {
		name := m.Name()
		st, ok := r.statuses[name]
		if !ok {
			enabled := m.Enabled(r.cfg)
			if enabled {
				active++
			}
			out = append(out, ModuleStatus{
				Name:    name,
				Enabled: enabled,
			})
			continue
		}
		if st.Enabled {
			active++
		}
		cp := ModuleStatus{
			Name:       st.Name,
			Enabled:    st.Enabled,
			LastError:  st.LastError,
			CheckCount: st.CheckCount,
			ErrorCount: st.ErrorCount,
		}
		if st.LastSample != nil {
			sc := cloneSample(*st.LastSample)
			cp.LastSample = &sc
		}
		out = append(out, cp)
	}

	var updated string
	if !r.updatedAt.IsZero() {
		updated = r.updatedAt.UTC().Format(time.RFC3339)
	}
	pollSec := int(r.cfg.PollInterval / time.Second)
	if pollSec <= 0 && r.cfg.PollInterval > 0 {
		pollSec = 1
	}

	return Snapshot{
		PollIntervalSec: pollSec,
		ActiveModules:   active,
		DroppedSamples:  r.dropped,
		UpdatedAt:       updated,
		Modules:         out,
	}
}

// @brief Ensure a ModuleStatus entry exists in statuses map while holding write lock.
func (r *Runner) ensureStatusLocked(name string) *ModuleStatus {
	st, ok := r.statuses[name]
	if !ok {
		st = &ModuleStatus{Name: name}
		r.statuses[name] = st
	}
	return st
}

// @brief Clamp int64 values to a non-negative lower bound.
func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
