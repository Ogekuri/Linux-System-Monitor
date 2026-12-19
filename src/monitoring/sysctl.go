package monitoring

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// SysctlModuleName is the canonical identifier of the sysctl monitoring module.
	SysctlModuleName      = "sysctl"
	defaultSysctlInterval = 60 * time.Second
)

// SysctlCheck declares one kernel parameter assertion under /proc/sys/.
// @brief Configure a single exact or single-segment wildcard sysctl check for SysctlModule.
// @details Key uses dot notation (e.g., "net.ipv4.ip_forward" or "net.ipv4.conf.*.rp_filter"); path traversal is forbidden.
// @satisfies PRJ-022 CTN-025 DES-158 REQ-143 REQ-146
type SysctlCheck struct {
	Name         string `json:"name,omitempty"`
	Key          string `json:"key"`
	Expected     string `json:"expected"`
	SkipAlerting bool   `json:"skip_alerting,omitempty"`
}

// SysctlModuleOptions configures a SysctlModule instance.
// @brief Configure injectable procfs root, initial sysctl checks, and optional clock hook.
// @satisfies DES-158 REQ-146
type SysctlModuleOptions struct {
	ProcRoot string
	Checks   []SysctlCheck
	Now      func() time.Time
}

// SysctlModule probes runtime Linux kernel parameters under /proc/sys/ against expected values.
// @brief Implement the pluggable multi-target sysctl monitoring module without root privileges or subprocesses.
// @details Supports exact keys and single-segment '*' wildcards (such as net.ipv4.conf.*.accept_redirects) using Go stdlib only.
// @satisfies PRJ-022 CTN-025 CTN-019 DES-149 DES-158 REQ-142 REQ-146
type SysctlModule struct {
	procRoot string
	now      func() time.Time

	mu     sync.RWMutex
	checks []SysctlCheck
}

// NewSysctlModule constructs a SysctlModule from the provided options.
// @brief Create a pluggable sysctl monitoring module instance.
// @details Defaults ProcRoot to "/proc" and Now to time.Now().UTC(). Complexity: O(N) over initial checks.
// @param opts SysctlModuleOptions carrying ProcRoot, Checks, and optional Now clock.
// @return Initialized SysctlModule pointer.
// @satisfies PRJ-022 DES-158 REQ-146
func NewSysctlModule(opts SysctlModuleOptions) *SysctlModule {
	procRoot := strings.TrimSpace(opts.ProcRoot)
	if procRoot == "" {
		procRoot = "/proc"
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	spec := ChecksSpec{Sysctl: opts.Checks}.Clone()
	return &SysctlModule{
		procRoot: procRoot,
		now:      nowFn,
		checks:   spec.Sysctl,
	}
}

// Name returns the canonical monitoring module name ("sysctl").
// @brief Return the canonical sysctl module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-158
func (m *SysctlModule) Name() string {
	return SysctlModuleName
}

// Enabled reports whether the sysctl module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:sysctl-enabled is yes.
// @satisfies DES-158 REQ-142
func (m *SysctlModule) Enabled(cfg Config) bool {
	return cfg.SysctlEnabled
}

// Interval returns the independent polling cadence configured for sysctl.
// @brief Implement ScheduledModule to supply the sysctl polling interval.
// @details Falls back to 60s when cfg.SysctlInterval is non-positive. Complexity: O(1).
// @param cfg Active monitoring Config.
// @return Positive polling interval duration.
// @satisfies DES-138 REQ-142
func (m *SysctlModule) Interval(cfg Config) time.Duration {
	if cfg.SysctlInterval > 0 {
		return cfg.SysctlInterval
	}
	return defaultSysctlInterval
}

// UpdateChecks replaces the active sysctl check list safely for live SIGHUP reloads.
// @brief Update configured sysctl checks under mutex.
// @details Complexity: O(N). Side effects: replaces check slice.
// @param spec Validated ChecksSpec containing updated Sysctl targets.
// @satisfies DES-158 DES-160 REQ-140
func (m *SysctlModule) UpdateChecks(spec ChecksSpec) {
	cp := spec.Clone().Sysctl
	m.mu.Lock()
	m.checks = cp
	m.mu.Unlock()
}

// Probe satisfies Module by returning the synthesized aggregate sample over ProbeAll.
// @brief Execute all configured sysctl checks and return an aggregate summary Sample.
// @param ctx Bounded probe context.
// @return Synthesized aggregate Sample.
// @satisfies DES-149 DES-158 REQ-135 REQ-146
func (m *SysctlModule) Probe(ctx context.Context) Sample {
	samples := m.ProbeAll(ctx)
	return aggregateSamples(SysctlModuleName, samples, m.now().UTC())
}

// ProbeAll reads all configured /proc/sys/ keys and returns one Sample per rule.
// @brief Evaluate exact and single-segment wildcard sysctl assertions under procRoot/sys.
// @details Emits key "sysctl:<name>" per rule. Complexity: O(R * M) over rules and matched wildcard entries.
// @param ctx Bounded probe context.
// @return Slice of per-rule Sample results in configuration order.
// @satisfies PRJ-022 CTN-025 DES-149 DES-158 REQ-135 REQ-146
func (m *SysctlModule) ProbeAll(ctx context.Context) []Sample {
	m.mu.RLock()
	checks := ChecksSpec{Sysctl: m.checks}.Clone().Sysctl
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

// @brief Evaluate one exact or single-segment wildcard sysctl rule.
// @satisfies DES-158 REQ-146
func (m *SysctlModule) probeOne(ctx context.Context, chk SysctlCheck) Sample {
	start := m.now().UTC()
	name := chk.Name
	if name == "" {
		name = chk.Key
	}
	key := SysctlModuleName + ":" + name
	if err := ctx.Err(); err != nil {
		return Sample{
			Module:       SysctlModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s: probe canceled", name),
			Error:        err.Error(),
			CheckedAt:    start.Format(time.RFC3339),
			SkipAlerting: chk.SkipAlerting,
		}
	}

	paths, err := resolveSysctlPaths(m.procRoot, chk.Key)
	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())
	if err != nil {
		return Sample{
			Module:       SysctlModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s: resolve failed", name),
			Error:        err.Error(),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	if len(paths) == 0 {
		return Sample{
			Module:       SysctlModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s: no matching /proc/sys entries", name),
			Error:        fmt.Sprintf("no matching sysctl entries for %s", chk.Key),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	var mismatches []string
	var readErrors []string
	for _, entry := range paths {
		raw, rErr := os.ReadFile(entry.path)
		if rErr != nil {
			readErrors = append(readErrors, fmt.Sprintf("%s: %v", entry.label, rErr))
			continue
		}
		val := strings.TrimSpace(string(raw))
		if val != chk.Expected {
			mismatches = append(mismatches, fmt.Sprintf("%s=%s", entry.label, val))
		}
	}

	now = m.now().UTC()
	elapsed = maxInt64(0, now.Sub(start).Milliseconds())

	if len(readErrors) > 0 {
		return Sample{
			Module:       SysctlModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s: unreadable sysctl entry (%s)", name, strings.Join(readErrors, "; ")),
			Error:        strings.Join(readErrors, "; "),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	if len(mismatches) > 0 {
		return Sample{
			Module:       SysctlModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: expected %s, mismatch: %s", name, chk.Expected, strings.Join(mismatches, ", ")),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	return Sample{
		Module:       SysctlModuleName,
		Key:          key,
		Healthy:      true,
		State:        StateRunning,
		Detail:       fmt.Sprintf("%s = %s (%d checked)", chk.Key, chk.Expected, len(paths)),
		Metrics:      map[string]float64{"checked_entries": float64(len(paths))},
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}

type sysctlEntry struct {
	label string
	path  string
}

// @brief Resolve a validated dot-separated sysctl key (with at most one '*' segment) to /proc/sys paths.
// @satisfies DES-158 REQ-146
func resolveSysctlPaths(procRoot, key string) ([]sysctlEntry, error) {
	segments := strings.Split(key, ".")
	wildIdx := -1
	for i, seg := range segments {
		if seg == "*" {
			if wildIdx >= 0 {
				return nil, fmt.Errorf("sysctl key %q contains multiple wildcards", key)
			}
			wildIdx = i
		}
	}
	sysBase := filepath.Join(procRoot, "sys")
	if wildIdx < 0 {
		parts := append([]string{sysBase}, segments...)
		return []sysctlEntry{{label: key, path: filepath.Join(parts...)}}, nil
	}

	prefixParts := append([]string{sysBase}, segments[:wildIdx]...)
	dirPath := filepath.Join(prefixParts...)
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}
	suffix := segments[wildIdx+1:]
	var matched []sysctlEntry
	for _, de := range entries {
		if !de.IsDir() {
			continue
		}
		parts := append([]string{dirPath, de.Name()}, suffix...)
		fullPath := filepath.Join(parts...)
		if info, statErr := os.Stat(fullPath); statErr == nil && !info.IsDir() {
			matched = append(matched, sysctlEntry{label: de.Name(), path: fullPath})
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].label < matched[j].label })
	return matched, nil
}
