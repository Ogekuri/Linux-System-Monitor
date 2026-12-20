// Package monitoring provides the modular monitoring framework and pluggable system-state probes.
package monitoring

import (
	"context"
	"fmt"
	"strings"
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
	defaultPollInterval      = 15 * time.Second
	defaultResourcesInterval = 10 * time.Second
	defaultProbeTimeout      = 5 * time.Second
	minProbeTimeout          = 100 * time.Millisecond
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
// @brief Carry validated monitoring polling intervals, per-module enable flags, certificate warning threshold, and declarative checks specification.
// @details Updated live on SIGHUP reloads via Runner.UpdateConfig.
// @satisfies PRJ-014 PRJ-017 PRJ-021 PRJ-024 DES-120 DES-138 DES-149 DES-150 DES-164 DES-166 REQ-074 REQ-087 REQ-107 REQ-111 REQ-133 REQ-134 REQ-140 REQ-152
type Config struct {
	PollInterval         time.Duration
	SystemctlEnabled     bool
	ResourcesEnabled     bool
	ResourcesInterval    time.Duration
	ChecksFile           string
	Checks               ChecksSpec
	SystemdUnitsEnabled  bool
	SystemdUnitsInterval time.Duration
	HTTPTLSEnabled       bool
	HTTPTLSInterval      time.Duration
	DNSEnabled           bool
	DNSInterval          time.Duration
	SocketsEnabled       bool
	SocketsInterval      time.Duration
	NetworkEnabled       bool
	NetworkInterval      time.Duration
	SysctlEnabled        bool
	SysctlInterval       time.Duration
	DiskEnabled          bool
	DiskInterval         time.Duration
	NTPEnabled           bool
	NTPInterval          time.Duration
	FilesEnabled         bool
	FilesInterval        time.Duration
	CertificatesEnabled  bool
	CertificatesInterval time.Duration
	CertificatesWarnDays int
	ProbeTimeout         time.Duration
}

// DefaultConfig returns a Config initialized with canonical schema defaults.
// @brief Construct default monitoring runtime settings.
// @details Defaults to 15s polling interval, all pluggable monitoring modules enabled, canonical per-module cadences, 7-day certificate warning threshold, and 5s bounded probe timeout.
// @return Default Config value.
// @satisfies REQ-074 REQ-107 REQ-133 REQ-142 REQ-148 REQ-152 DES-121 DES-138 DES-149 DES-166
func DefaultConfig() Config {
	return Config{
		PollInterval:         defaultPollInterval,
		SystemctlEnabled:     true,
		ResourcesEnabled:     true,
		ResourcesInterval:    defaultResourcesInterval,
		SystemdUnitsEnabled:  true,
		SystemdUnitsInterval: defaultSystemdUnitsInterval,
		HTTPTLSEnabled:       true,
		HTTPTLSInterval:      defaultHTTPTLSInterval,
		DNSEnabled:           true,
		DNSInterval:          defaultDNSInterval,
		SocketsEnabled:       true,
		SocketsInterval:      defaultSocketsInterval,
		NetworkEnabled:       true,
		NetworkInterval:      defaultNetworkInterval,
		SysctlEnabled:        true,
		SysctlInterval:       defaultSysctlInterval,
		DiskEnabled:          true,
		DiskInterval:         defaultDiskInterval,
		NTPEnabled:           true,
		NTPInterval:          defaultNTPInterval,
		FilesEnabled:         true,
		FilesInterval:        defaultFilesInterval,
		CertificatesEnabled:  true,
		CertificatesInterval: defaultCertificatesInterval,
		CertificatesWarnDays: defaultCertificatesWarnDays,
		ProbeTimeout:         defaultProbeTimeout,
	}
}

// @brief Normalize unset timing durations and thresholds to safe bounded defaults.
// @satisfies DES-121 DES-138 DES-149 DES-166 REQ-074 REQ-107 REQ-133 REQ-142 REQ-148 REQ-152
func (c Config) normalized() Config {
	if c.PollInterval <= 0 {
		c.PollInterval = defaultPollInterval
	}
	if c.ResourcesInterval <= 0 {
		c.ResourcesInterval = defaultResourcesInterval
	}
	if c.SystemdUnitsInterval <= 0 {
		c.SystemdUnitsInterval = defaultSystemdUnitsInterval
	}
	if c.HTTPTLSInterval <= 0 {
		c.HTTPTLSInterval = defaultHTTPTLSInterval
	}
	if c.DNSInterval <= 0 {
		c.DNSInterval = defaultDNSInterval
	}
	if c.SocketsInterval <= 0 {
		c.SocketsInterval = defaultSocketsInterval
	}
	if c.NetworkInterval <= 0 {
		c.NetworkInterval = defaultNetworkInterval
	}
	if c.SysctlInterval <= 0 {
		c.SysctlInterval = defaultSysctlInterval
	}
	if c.DiskInterval <= 0 {
		c.DiskInterval = defaultDiskInterval
	}
	if c.NTPInterval <= 0 {
		c.NTPInterval = defaultNTPInterval
	}
	if c.FilesInterval <= 0 {
		c.FilesInterval = defaultFilesInterval
	}
	if c.CertificatesInterval <= 0 {
		c.CertificatesInterval = defaultCertificatesInterval
	}
	if c.CertificatesWarnDays <= 0 {
		c.CertificatesWarnDays = defaultCertificatesWarnDays
	}
	if c.ProbeTimeout <= 0 {
		c.ProbeTimeout = defaultProbeTimeout
	}
	if c.ProbeTimeout > c.PollInterval && c.PollInterval >= minProbeTimeout {
		c.ProbeTimeout = c.PollInterval
	}
	c.Checks = c.Checks.Clone()
	return c
}

// CertificateInfo holds public X.509 certificate metadata exposed in monitoring samples.
// @brief Represent public X.509 metadata emitted by the certificates monitoring module without private-key exposure.
// @details Cloned by value in cloneSample and serialized additively in REST snapshots.
// @satisfies PRJ-024 CTN-027 DES-165 REQ-154 REQ-155 REQ-157
type CertificateInfo struct {
	Name          string  `json:"name"`
	Source        string  `json:"source"`
	Target        string  `json:"target"`
	Status        string  `json:"status"`
	Subject       string  `json:"subject,omitempty"`
	Issuer        string  `json:"issuer,omitempty"`
	Serial        string  `json:"serial,omitempty"`
	NotBefore     string  `json:"not_before,omitempty"`
	NotAfter      string  `json:"not_after,omitempty"`
	DaysRemaining float64 `json:"days_remaining"`
	WarnDays      int     `json:"warn_days"`
}

// Sample represents one immutable observation emitted by a monitoring module.
// @brief Capture a single point-in-time probe result for observability, telemetry, and alerting handoff.
// @details Produced inside THR:main#monitoring and forwarded over a bounded channel to THR:main#alerting unless SkipAlerting is true.
// @satisfies PRJ-014 PRJ-017 PRJ-024 DES-120 DES-121 DES-125 DES-139 DES-165 REQ-078 REQ-079 REQ-080 REQ-110 REQ-154 REQ-155
type Sample struct {
	Module       string             `json:"module"`
	Key          string             `json:"key"`
	Healthy      bool               `json:"healthy"`
	State        string             `json:"state"`
	Detail       string             `json:"detail,omitempty"`
	FailedUnits  []string           `json:"failed_units,omitempty"`
	Metrics      map[string]float64 `json:"metrics,omitempty"`
	Certificate  *CertificateInfo   `json:"certificate,omitempty"`
	Error        string             `json:"error,omitempty"`
	CheckedAt    string             `json:"checked_at"`
	DurationMs   int64              `json:"duration_ms"`
	SkipAlerting bool               `json:"-"`
}

// @brief Create an isolated copy of Sample slice-, map-, and pointer-backed fields.
// @satisfies DES-121 DES-165 REQ-110
func cloneSample(s Sample) Sample {
	if len(s.FailedUnits) > 0 {
		units := make([]string, len(s.FailedUnits))
		copy(units, s.FailedUnits)
		s.FailedUnits = units
	}
	if len(s.Metrics) > 0 {
		metrics := make(map[string]float64, len(s.Metrics))
		for k, v := range s.Metrics {
			metrics[k] = v
		}
		s.Metrics = metrics
	}
	if s.Certificate != nil {
		certCopy := *s.Certificate
		s.Certificate = &certCopy
	}
	return s
}

// ModuleStatus describes the latest observed state and counters for one registered module.
// @brief Represent per-module monitoring status and optional multi-target sub-checks in REST and Web UI snapshots.
// @details Stored under mutex inside Runner and cloned when Snapshot is queried.
// @satisfies DES-121 DES-138 DES-149 REQ-088 REQ-110 REQ-135 REQ-141
type ModuleStatus struct {
	Name        string   `json:"name"`
	Enabled     bool     `json:"enabled"`
	IntervalSec int      `json:"interval_sec,omitempty"`
	LastSample  *Sample  `json:"last_sample,omitempty"`
	Checks      []Sample `json:"checks,omitempty"`
	LastError   string   `json:"last_error,omitempty"`
	CheckCount  int64    `json:"check_count"`
	ErrorCount  int64    `json:"error_count"`
}

// Snapshot captures the complete thread-safe state of the monitoring subsystem.
// @brief Represent point-in-time monitoring status exposed via REST API and Web UI.
// @details Contains zero credentials and deep-copied module records.
// @satisfies DES-121 DES-126 DES-138 REQ-088 REQ-110
type Snapshot struct {
	PollIntervalSec      int            `json:"poll_interval_sec"`
	ResourcesIntervalSec int            `json:"resources_interval_sec,omitempty"`
	ActiveModules        int            `json:"active_modules"`
	DroppedSamples       int64          `json:"dropped_samples"`
	UpdatedAt            string         `json:"updated_at,omitempty"`
	Modules              []ModuleStatus `json:"modules"`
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

// ScheduledModule is an optional interface implemented by modules with an independent polling cadence.
// @brief Supply a per-module sampling interval to Runner.
// @details Modules not implementing ScheduledModule inherit Config.PollInterval.
// @satisfies DES-138 REQ-107
type ScheduledModule interface {
	Interval(cfg Config) time.Duration
}

// MultiProbeModule is an optional interface implemented by modules that emit one Sample per configured target.
// @brief Execute multiple target probes in one cycle and return one Sample per target for independent alerting.
// @details Runner synthesizes an aggregate ModuleStatus.LastSample while storing per-target results in ModuleStatus.Checks.
// @satisfies PRJ-021 DES-149 REQ-135
type MultiProbeModule interface {
	ProbeAll(ctx context.Context) []Sample
}

// ConfigurableModule is an optional interface implemented by declarative check modules reloaded on SIGHUP.
// @brief Receive updated ChecksSpec definitions live when Runner.UpdateConfig runs.
// @satisfies DES-150 REQ-140
type ConfigurableModule interface {
	UpdateChecks(spec ChecksSpec)
}

// ConfigAwareModule is an optional interface implemented by modules that consume global monitoring.Config fields.
// @brief Receive updated monitoring.Config values on Runner initialization and live SIGHUP reload.
// @satisfies DES-164 DES-166 REQ-152
type ConfigAwareModule interface {
	UpdateConfig(cfg Config)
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
// @brief Configure monitoring runner registry, initial settings, output channel, history store, and optional test hooks.
// @details Optional Now callback and Logger enable deterministic testing without global state.
// @satisfies DES-120 DES-121 DES-125 DES-137 REQ-110
type RunnerOptions struct {
	Registry *Registry
	Config   Config
	Output   chan<- Sample
	History  HistoryStore
	Now      func() time.Time
	Logger   LogSink
}

// Runner executes registered monitoring modules on independent schedules with timeout, panic isolation, history queries, and snapshot storage.
// @brief Orchestrate periodic monitoring probes inside THR:main#monitoring.
// @details Maintains mutex-protected snapshots, schedules modules independently via one timer without extra threads, supports live SIGHUP config updates, and emits non-telemetry samples non-blockingly over a bounded channel.
// @satisfies PRJ-014 PRJ-017 CTN-018 CTN-019 DES-120 DES-121 DES-125 DES-138 REQ-074 REQ-087 REQ-107 REQ-110 REQ-111
type Runner struct {
	registry *Registry
	out      chan<- Sample
	history  HistoryStore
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
// @param opts RunnerOptions specifying registry, config, channel, history store, and optional clock/logger.
// @return Initialized Runner pointer.
// @satisfies DES-120 DES-121 DES-138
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
		if cm, ok := m.(ConfigurableModule); ok {
			cm.UpdateChecks(cfg.Checks)
		}
		if cam, ok := m.(ConfigAwareModule); ok {
			cam.UpdateConfig(cfg)
		}
		statuses[m.Name()] = &ModuleStatus{
			Name:        m.Name(),
			Enabled:     m.Enabled(cfg),
			IntervalSec: durationToSeconds(moduleInterval(m, cfg)),
		}
	}
	return &Runner{
		registry: reg,
		out:      opts.Output,
		history:  opts.History,
		now:      nowFn,
		reloadCh: make(chan struct{}, 1),
		cfg:      cfg,
		logger:   opts.Logger,
		statuses: statuses,
	}
}

// History queries historical time-series samples recorded in the monitoring database.
// @brief Provide thread-safe historical range-query access through the monitoring runner.
// @details Returns an empty non-nil slice when no HistoryStore is configured. Complexity: O(log N + K) delegated to HistoryStore.Query.
// @param series Canonical metric series name (e.g., cpu.usage_percent, memory.used_percent, swap.used_percent).
// @param from Inclusive lower time bound (zero leaves lower bound open).
// @param to Inclusive upper time bound (zero leaves upper bound open).
// @return Cloned slice of matching MetricPoint entries.
// @satisfies PRJ-017 DES-137 REQ-110
func (r *Runner) History(series string, from, to time.Time) []MetricPoint {
	if r.history == nil {
		return []MetricPoint{}
	}
	pts := r.history.Query(series, from, to)
	if pts == nil {
		return []MetricPoint{}
	}
	return pts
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
// @brief Update polling intervals, module enablement, and declarative checks live without restarting the process.
// @details Thread-safe; propagates ChecksSpec to ConfigurableModule instances and wakes Run to reschedule per-module timers immediately.
// @param cfg Updated monitoring Config.
// @satisfies DES-121 DES-138 DES-149 REQ-074 REQ-087 REQ-107 REQ-111 REQ-140
func (r *Runner) UpdateConfig(cfg Config) {
	norm := cfg.normalized()
	mods := r.registry.Modules()
	for _, m := range mods {
		if cm, ok := m.(ConfigurableModule); ok {
			cm.UpdateChecks(norm.Checks)
		}
		if cam, ok := m.(ConfigAwareModule); ok {
			cam.UpdateConfig(norm)
		}
	}
	r.mu.Lock()
	r.cfg = norm
	for _, m := range mods {
		st, ok := r.statuses[m.Name()]
		if !ok {
			st = &ModuleStatus{Name: m.Name()}
			r.statuses[m.Name()] = st
		}
		st.Enabled = m.Enabled(norm)
		st.IntervalSec = durationToSeconds(moduleInterval(m, norm))
	}
	r.mu.Unlock()

	select {
	case r.reloadCh <- struct{}{}:
	default:
	}
}

// Run executes an immediate probe cycle and continues polling each enabled module at its own cadence until ctx is canceled.
// @brief Run the supervised per-module monitoring polling loop inside THR:main#monitoring until context cancellation.
// @details Uses a single monotonic time.Timer across all enabled modules so independent ScheduledModule intervals tick accurately without spawning extra worker threads, and reschedules live on reloadCh notifications.
// @param ctx Cancellation context owned by the supervisor.
// @satisfies PRJ-014 PRJ-017 DES-121 DES-125 DES-138 REQ-074 REQ-087 REQ-107 REQ-111
func (r *Runner) Run(ctx context.Context) {
	r.RunOnce(ctx)
	if ctx.Err() != nil {
		return
	}

	nextDue := make(map[string]time.Time)
	resetSchedule := func(now time.Time) {
		r.mu.RLock()
		cfg := r.cfg
		r.mu.RUnlock()
		clear(nextDue)
		for _, mod := range r.registry.Modules() {
			if !mod.Enabled(cfg) {
				continue
			}
			nextDue[mod.Name()] = now.Add(moduleInterval(mod, cfg))
		}
	}
	resetSchedule(time.Now())

	timer := time.NewTimer(time.Hour)
	defer timer.Stop()

	for {
		now := time.Now()
		var (
			hasNext  bool
			earliest time.Time
		)
		for _, due := range nextDue {
			if !hasNext || due.Before(earliest) {
				earliest = due
				hasNext = true
			}
		}

		var timerCh <-chan time.Time
		if hasNext {
			wait := earliest.Sub(now)
			if wait < 0 {
				wait = 0
			}
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(wait)
			timerCh = timer.C
		} else {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timerCh = nil
		}

		select {
		case <-ctx.Done():
			return
		case <-r.reloadCh:
			r.RunOnce(ctx)
			if ctx.Err() != nil {
				return
			}
			resetSchedule(time.Now())
		case <-timerCh:
			r.mu.RLock()
			cfg := r.cfg
			logger := r.logger
			r.mu.RUnlock()

			fireNow := time.Now()
			for _, mod := range r.registry.Modules() {
				if ctx.Err() != nil {
					return
				}
				name := mod.Name()
				if !mod.Enabled(cfg) {
					delete(nextDue, name)
					continue
				}
				due, ok := nextDue[name]
				if !ok {
					nextDue[name] = fireNow.Add(moduleInterval(mod, cfg))
					continue
				}
				if !fireNow.Before(due) {
					r.runModule(ctx, mod, cfg, logger)
					interval := moduleInterval(mod, cfg)
					after := time.Now()
					next := due.Add(interval)
					if !next.After(after) {
						next = after.Add(interval)
					}
					nextDue[name] = next
				}
			}
		}
	}
}

// RunOnce executes one isolated probe cycle across all enabled registered modules.
// @brief Probe every enabled module once with bounded timeout, panic isolation, and non-blocking delivery.
// @details Updates mutex-protected snapshots even when alerting channel is full or nil, and suppresses alerting handoff for telemetry-only samples.
// @param ctx Parent context bounded further by each module's probe timeout.
// @satisfies DES-120 DES-121 DES-125 DES-139 REQ-078 REQ-079 REQ-080 REQ-110
func (r *Runner) RunOnce(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	r.mu.RLock()
	cfg := r.cfg
	logger := r.logger
	r.mu.RUnlock()

	for _, mod := range r.registry.Modules() {
		if ctx.Err() != nil {
			return
		}
		r.runModule(ctx, mod, cfg, logger)
	}
}

// @brief Execute one module probe, update its mutex-protected status snapshot, and publish alertable samples non-blockingly.
// @satisfies DES-120 DES-121 DES-125 DES-138 DES-139 DES-149 REQ-110 REQ-135
func (r *Runner) runModule(ctx context.Context, mod Module, cfg Config, logger LogSink) {
	name := mod.Name()
	intervalSec := durationToSeconds(moduleInterval(mod, cfg))
	if !mod.Enabled(cfg) {
		r.mu.Lock()
		st := r.ensureStatusLocked(name)
		st.Enabled = false
		st.IntervalSec = intervalSec
		r.updatedAt = r.now().UTC()
		r.mu.Unlock()
		return
	}

	if multi, ok := mod.(MultiProbeModule); ok {
		r.runMultiModule(ctx, mod, multi, cfg, intervalSec, logger)
		return
	}

	sample := r.probeModuleIsolated(ctx, mod, probeTimeoutForModule(mod, cfg))
	sampleCopy := cloneSample(sample)

	r.mu.Lock()
	st := r.ensureStatusLocked(name)
	st.Enabled = true
	st.IntervalSec = intervalSec
	st.CheckCount++
	st.LastSample = &sampleCopy
	st.Checks = nil
	st.LastError = sampleCopy.Error
	if sampleCopy.Error != "" {
		st.ErrorCount++
	}
	r.updatedAt = r.now().UTC()
	r.mu.Unlock()

	if sampleCopy.Error != "" && logger != nil {
		logger.Warning("monitoring module=%s probe error: %s", name, sampleCopy.Error)
	}

	r.publishSample(sampleCopy, logger)
}

// @brief Execute one MultiProbeModule under bounded timeout/panic isolation, store per-check samples, and forward each alertable sample independently.
// @satisfies DES-149 REQ-135
func (r *Runner) runMultiModule(ctx context.Context, mod Module, multi MultiProbeModule, cfg Config, intervalSec int, logger LogSink) {
	name := mod.Name()
	timeout := probeTimeoutForModule(mod, cfg)
	if timeout < defaultProbeTimeout && moduleInterval(mod, cfg) >= defaultProbeTimeout {
		timeout = defaultProbeTimeout
	}
	// Multi-target modules may execute several sequential probes; allow bounded room up to the module interval.
	if modInterval := moduleInterval(mod, cfg); modInterval > timeout {
		multiBudget := 15 * time.Second
		if modInterval < multiBudget {
			multiBudget = modInterval
		}
		if multiBudget > timeout {
			timeout = multiBudget
		}
	}

	samples, panicked := r.probeMultiIsolated(ctx, name, multi, timeout)
	now := r.now().UTC()
	agg := aggregateSamples(name, samples, now)
	clonedChecks := make([]Sample, len(samples))
	for i, s := range samples {
		clonedChecks[i] = cloneSample(s)
	}

	r.mu.Lock()
	st := r.ensureStatusLocked(name)
	st.Enabled = true
	st.IntervalSec = intervalSec
	st.CheckCount++
	aggCopy := cloneSample(agg)
	st.LastSample = &aggCopy
	st.Checks = clonedChecks
	st.LastError = aggCopy.Error
	if panicked || aggCopy.Error != "" {
		st.ErrorCount++
	}
	r.updatedAt = now
	r.mu.Unlock()

	if aggCopy.Error != "" && logger != nil {
		logger.Warning("monitoring module=%s probe error: %s", name, aggCopy.Error)
	}

	for _, s := range clonedChecks {
		r.publishSample(s, logger)
	}
}

// @brief Forward one non-SkipAlerting sample onto the bounded alerting channel without blocking.
// @satisfies DES-121 DES-125 DES-149 REQ-135
func (r *Runner) publishSample(sampleCopy Sample, logger LogSink) {
	if r.out == nil || sampleCopy.SkipAlerting {
		return
	}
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

// @brief Execute MultiProbeModule.ProbeAll with bounded timeout, panic recovery, and sample normalization.
// @satisfies DES-149 REQ-135
func (r *Runner) probeMultiIsolated(ctx context.Context, modName string, multi MultiProbeModule, timeout time.Duration) (samples []Sample, panicked bool) {
	start := r.now().UTC()
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	defer func() {
		if rec := recover(); rec != nil {
			now := r.now().UTC()
			panicked = true
			samples = []Sample{{
				Module:     modName,
				Key:        modName + ":panic",
				Healthy:    false,
				State:      StateUnknown,
				Detail:     "monitoring probe recovered from panic",
				Error:      fmt.Sprintf("probe panic: %v", rec),
				CheckedAt:  now.Format(time.RFC3339),
				DurationMs: maxInt64(0, now.Sub(start).Milliseconds()),
			}}
		}
	}()

	raw := multi.ProbeAll(probeCtx)
	now := r.now().UTC()
	out := make([]Sample, 0, len(raw))
	for i, s := range raw {
		if s.Module == "" {
			s.Module = modName
		}
		if s.Key == "" {
			s.Key = fmt.Sprintf("%s:%d", s.Module, i)
		}
		if s.State == "" {
			s.State = StateUnknown
		}
		if s.CheckedAt == "" {
			s.CheckedAt = now.Format(time.RFC3339)
		}
		if s.DurationMs < 0 {
			s.DurationMs = 0
		}
		out = append(out, s)
	}
	return out, false
}

// @brief Synthesize a module-level aggregate Sample from per-target check samples.
// @satisfies DES-149 REQ-135
func aggregateSamples(modName string, samples []Sample, now time.Time) Sample {
	if len(samples) == 0 {
		return Sample{
			Module:       modName,
			Key:          modName,
			Healthy:      true,
			State:        StateRunning,
			Detail:       "no checks configured",
			CheckedAt:    now.Format(time.RFC3339),
			SkipAlerting: true,
		}
	}
	okCount := 0
	var failedKeys []string
	var firstErr string
	var totalMs int64
	for _, s := range samples {
		totalMs += maxInt64(0, s.DurationMs)
		if s.Healthy && s.State == StateRunning && s.Error == "" {
			okCount++
		} else {
			label := s.Key
			if strings.HasPrefix(label, modName+":") {
				label = strings.TrimPrefix(label, modName+":")
			}
			failedKeys = append(failedKeys, label)
			if firstErr == "" && s.Error != "" {
				firstErr = s.Error
			}
		}
	}
	if okCount == len(samples) {
		return Sample{
			Module:     modName,
			Key:        modName,
			Healthy:    true,
			State:      StateRunning,
			Detail:     fmt.Sprintf("%d/%d checks healthy", okCount, len(samples)),
			CheckedAt:  now.Format(time.RFC3339),
			DurationMs: totalMs,
		}
	}
	return Sample{
		Module:     modName,
		Key:        modName,
		Healthy:    false,
		State:      StateDegraded,
		Detail:     fmt.Sprintf("%d/%d checks healthy (failed: %s)", okCount, len(samples), strings.Join(failedKeys, ", ")),
		Error:      firstErr,
		CheckedAt:  now.Format(time.RFC3339),
		DurationMs: totalMs,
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
// @satisfies DES-121 DES-126 DES-138 REQ-088 REQ-110
func (r *Runner) Snapshot() Snapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()

	mods := r.registry.Modules()
	out := make([]ModuleStatus, 0, len(mods))
	active := 0
	for _, m := range mods {
		name := m.Name()
		intervalSec := durationToSeconds(moduleInterval(m, r.cfg))
		st, ok := r.statuses[name]
		if !ok {
			enabled := m.Enabled(r.cfg)
			if enabled {
				active++
			}
			out = append(out, ModuleStatus{
				Name:        name,
				Enabled:     enabled,
				IntervalSec: intervalSec,
			})
			continue
		}
		if st.Enabled {
			active++
		}
		cp := ModuleStatus{
			Name:        st.Name,
			Enabled:     st.Enabled,
			IntervalSec: intervalSec,
			LastError:   st.LastError,
			CheckCount:  st.CheckCount,
			ErrorCount:  st.ErrorCount,
		}
		if st.LastSample != nil {
			sc := cloneSample(*st.LastSample)
			cp.LastSample = &sc
		}
		if len(st.Checks) > 0 {
			cp.Checks = make([]Sample, len(st.Checks))
			for i, chk := range st.Checks {
				cp.Checks[i] = cloneSample(chk)
			}
		}
		out = append(out, cp)
	}

	var updated string
	if !r.updatedAt.IsZero() {
		updated = r.updatedAt.UTC().Format(time.RFC3339)
	}

	return Snapshot{
		PollIntervalSec:      durationToSeconds(r.cfg.PollInterval),
		ResourcesIntervalSec: durationToSeconds(r.cfg.ResourcesInterval),
		ActiveModules:        active,
		DroppedSamples:       r.dropped,
		UpdatedAt:            updated,
		Modules:              out,
	}
}

// @brief Resolve the active polling interval for mod using ScheduledModule when implemented.
// @satisfies DES-138 REQ-107
func moduleInterval(mod Module, cfg Config) time.Duration {
	if sm, ok := mod.(ScheduledModule); ok {
		if d := sm.Interval(cfg); d > 0 {
			return d
		}
	}
	return cfg.PollInterval
}

// @brief Compute the bounded per-probe timeout for one module without exceeding its schedule interval.
// @satisfies DES-121 DES-138
func probeTimeoutForModule(mod Module, cfg Config) time.Duration {
	timeout := cfg.ProbeTimeout
	interval := moduleInterval(mod, cfg)
	if timeout > interval && interval >= minProbeTimeout {
		timeout = interval
	}
	return timeout
}

// @brief Convert a positive duration to whole seconds with a minimum of 1 for sub-second test intervals.
// @satisfies DES-138 REQ-110
func durationToSeconds(d time.Duration) int {
	sec := int(d / time.Second)
	if sec <= 0 && d > 0 {
		sec = 1
	}
	return sec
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
