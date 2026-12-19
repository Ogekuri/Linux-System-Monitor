package monitoring

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	// DiskModuleName is the canonical identifier of the disk monitoring module.
	DiskModuleName            = "disk"
	defaultDiskInterval       = 60 * time.Second
	defaultDiskMaxUsedPercent = 85.0
)

// DiskCheck declares one mount-point capacity threshold check.
// @brief Configure a single filesystem capacity probe for DiskModule.
// @details Path must be an absolute path; MaxUsedPercent defaults to 85 when neither MaxUsedPercent nor MinFreeBytes is set.
// @satisfies PRJ-022 CTN-025 DES-159 REQ-143 REQ-147
type DiskCheck struct {
	Name           string  `json:"name,omitempty"`
	Path           string  `json:"path"`
	MaxUsedPercent float64 `json:"max_used_percent,omitempty"`
	MinFreeBytes   uint64  `json:"min_free_bytes,omitempty"`
	SkipAlerting   bool    `json:"skip_alerting,omitempty"`
}

// DiskUsage holds total and available byte counts for one filesystem mount point.
// @brief Carry filesystem capacity measurements abstracted from syscall.Statfs.
// @satisfies DES-159 REQ-147
type DiskUsage struct {
	TotalBytes uint64
	FreeBytes  uint64
}

// DiskStatFunc queries filesystem capacity for path.
// @brief Abstract syscall.Statfs for deterministic disk monitoring unit tests.
// @satisfies DES-159 REQ-147
type DiskStatFunc func(path string) (DiskUsage, error)

// DiskModuleOptions configures a DiskModule instance.
// @brief Configure injectable statfs provider, initial mount checks, and optional clock hook.
// @satisfies DES-159 REQ-147
type DiskModuleOptions struct {
	Stat   DiskStatFunc
	Checks []DiskCheck
	Now    func() time.Time
}

// DiskModule probes configured Linux mount points against used-percent and free-bytes thresholds.
// @brief Implement the pluggable multi-target disk monitoring module using Go stdlib syscall.Statfs.
// @details Reports used_percent, free_bytes, and total_bytes metrics per mount point without root privileges.
// @satisfies PRJ-022 CTN-025 CTN-019 DES-149 DES-159 REQ-142 REQ-147
type DiskModule struct {
	stat DiskStatFunc
	now  func() time.Time

	mu     sync.RWMutex
	checks []DiskCheck
}

// NewDiskModule constructs a DiskModule from the provided options.
// @brief Create a pluggable disk monitoring module instance.
// @details Defaults Stat to DefaultDiskStat and Now to time.Now().UTC(). Complexity: O(N) over initial checks.
// @param opts DiskModuleOptions carrying Stat, Checks, and optional Now clock.
// @return Initialized DiskModule pointer.
// @satisfies PRJ-022 DES-159 REQ-147
func NewDiskModule(opts DiskModuleOptions) *DiskModule {
	statFn := opts.Stat
	if statFn == nil {
		statFn = DefaultDiskStat
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	spec := ChecksSpec{Disk: opts.Checks}.Clone()
	return &DiskModule{
		stat:   statFn,
		now:    nowFn,
		checks: spec.Disk,
	}
}

// DefaultDiskStat reads filesystem total and unprivileged-available bytes via syscall.Statfs.
// @brief Query total and available bytes for a Linux mount path.
// @details Uses Bavail (available to unprivileged users) for accurate capacity alerts. Complexity: O(1).
// @param path Absolute filesystem path to inspect.
// @return DiskUsage totals or OS syscall error.
// @satisfies CTN-025 DES-159 REQ-147
func DefaultDiskStat(path string) (DiskUsage, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return DiskUsage{}, err
	}
	bsize := uint64(st.Bsize)
	return DiskUsage{
		TotalBytes: st.Blocks * bsize,
		FreeBytes:  st.Bavail * bsize,
	}, nil
}

// Name returns the canonical monitoring module name ("disk").
// @brief Return the canonical disk module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-159
func (m *DiskModule) Name() string {
	return DiskModuleName
}

// Enabled reports whether the disk module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:disk-enabled is yes.
// @satisfies DES-159 REQ-142
func (m *DiskModule) Enabled(cfg Config) bool {
	return cfg.DiskEnabled
}

// Interval returns the independent polling cadence configured for disk.
// @brief Implement ScheduledModule to supply the disk polling interval.
// @details Falls back to 60s when cfg.DiskInterval is non-positive. Complexity: O(1).
// @param cfg Active monitoring Config.
// @return Positive polling interval duration.
// @satisfies DES-138 REQ-142
func (m *DiskModule) Interval(cfg Config) time.Duration {
	if cfg.DiskInterval > 0 {
		return cfg.DiskInterval
	}
	return defaultDiskInterval
}

// UpdateChecks replaces the active disk check list safely for live SIGHUP reloads.
// @brief Update configured disk checks under mutex.
// @details Complexity: O(N). Side effects: replaces check slice.
// @param spec Validated ChecksSpec containing updated Disk targets.
// @satisfies DES-159 DES-160 REQ-140
func (m *DiskModule) UpdateChecks(spec ChecksSpec) {
	cp := spec.Clone().Disk
	m.mu.Lock()
	m.checks = cp
	m.mu.Unlock()
}

// Probe satisfies Module by returning the synthesized aggregate sample over ProbeAll.
// @brief Execute all configured disk checks and return an aggregate summary Sample.
// @param ctx Bounded probe context.
// @return Synthesized aggregate Sample.
// @satisfies DES-149 DES-159 REQ-135 REQ-147
func (m *DiskModule) Probe(ctx context.Context) Sample {
	samples := m.ProbeAll(ctx)
	return aggregateSamples(DiskModuleName, samples, m.now().UTC())
}

// ProbeAll evaluates all configured mount points and returns one Sample per target.
// @brief Probe every configured mount point and compare capacity against configured thresholds.
// @details Emits key "disk:<name>" with used_percent, free_bytes, and total_bytes metrics.
// @param ctx Bounded probe context.
// @return Slice of per-mount Sample results in configuration order.
// @satisfies PRJ-022 CTN-025 DES-149 DES-159 REQ-135 REQ-147
func (m *DiskModule) ProbeAll(ctx context.Context) []Sample {
	m.mu.RLock()
	checks := ChecksSpec{Disk: m.checks}.Clone().Disk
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

// @brief Probe a single mount point against MaxUsedPercent and MinFreeBytes thresholds.
// @satisfies DES-159 REQ-147
func (m *DiskModule) probeOne(ctx context.Context, chk DiskCheck) Sample {
	start := m.now().UTC()
	name := chk.Name
	if name == "" {
		name = chk.Path
	}
	key := DiskModuleName + ":" + name
	if err := ctx.Err(); err != nil {
		return Sample{
			Module:       DiskModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s: probe canceled", name),
			Error:        err.Error(),
			CheckedAt:    start.Format(time.RFC3339),
			SkipAlerting: chk.SkipAlerting,
		}
	}

	usage, err := m.stat(chk.Path)
	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())
	if err != nil {
		return Sample{
			Module:       DiskModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s (%s): statfs failed", name, chk.Path),
			Error:        err.Error(),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	var usedPct float64
	if usage.TotalBytes > 0 {
		used := uint64(0)
		if usage.TotalBytes > usage.FreeBytes {
			used = usage.TotalBytes - usage.FreeBytes
		}
		usedPct = clampPercent2((float64(used) / float64(usage.TotalBytes)) * 100.0)
	}
	metrics := map[string]float64{
		"used_percent": usedPct,
		"free_bytes":   float64(usage.FreeBytes),
		"total_bytes":  float64(usage.TotalBytes),
	}

	var issues []string
	if chk.MaxUsedPercent > 0 && usedPct > chk.MaxUsedPercent {
		issues = append(issues, fmt.Sprintf("used %.2f%% > %.2f%%", usedPct, chk.MaxUsedPercent))
	}
	if chk.MinFreeBytes > 0 && usage.FreeBytes < chk.MinFreeBytes {
		issues = append(issues, fmt.Sprintf("free %d B < %d B", usage.FreeBytes, chk.MinFreeBytes))
	}

	if len(issues) > 0 {
		return Sample{
			Module:       DiskModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s (%s): %s", name, chk.Path, strings.Join(issues, "; ")),
			Metrics:      metrics,
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	return Sample{
		Module:       DiskModuleName,
		Key:          key,
		Healthy:      true,
		State:        StateRunning,
		Detail:       fmt.Sprintf("%s (%s): %.2f%% used (%s free)", name, chk.Path, usedPct, formatDiskBytes(usage.FreeBytes)),
		Metrics:      metrics,
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}

// @brief Format byte counts cleanly in human-readable binary units.
func formatDiskBytes(b uint64) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	val := float64(b)
	idx := 0
	for val >= 1024 && idx < len(units)-1 {
		val /= 1024
		idx++
	}
	if idx == 0 {
		return fmt.Sprintf("%d B", b)
	}
	return fmt.Sprintf("%.1f %s", val, units[idx])
}
