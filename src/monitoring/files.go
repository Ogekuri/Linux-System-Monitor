package monitoring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// FilesModuleName is the canonical identifier of the files monitoring module.
	FilesModuleName       = "files"
	defaultFilesInterval  = 60 * time.Second
	maxStatusJSONFileSize = 256 << 10
)

// JSONFieldAssertion declares an equality or numeric range assertion on one dot-separated JSON field.
// @brief Assert a scalar equality or numeric min/max bound inside a JSON status file.
// @satisfies PRJ-023 DES-162 REQ-149 REQ-151
type JSONFieldAssertion struct {
	Field  string   `json:"field"`
	Equals any      `json:"equals,omitempty"`
	Min    *float64 `json:"min,omitempty"`
	Max    *float64 `json:"max,omitempty"`
}

// FileCheck declares one unprivileged file existence, absence, freshness, or JSON status check.
// @brief Configure a single file-state or decoupled JSON-status check for FilesModule.
// @details Mode must be "must_exist", "must_not_exist", or "json_status". Supports SkipAlerting for informational flags like /var/run/reboot-required.
// @satisfies PRJ-023 CTN-026 DES-162 REQ-149 REQ-151
type FileCheck struct {
	Name           string               `json:"name"`
	Path           string               `json:"path"`
	Mode           string               `json:"mode"`
	MaxAgeSec      int64                `json:"max_age_sec,omitempty"`
	TimestampField string               `json:"timestamp_field,omitempty"`
	JSONAssertions []JSONFieldAssertion `json:"json_assertions,omitempty"`
	SkipAlerting   bool                 `json:"skip_alerting,omitempty"`
}

// FilesModuleOptions configures a FilesModule instance.
// @brief Configure initial file checks and optional clock hook.
// @satisfies DES-162 REQ-151
type FilesModuleOptions struct {
	Checks []FileCheck
	Now    func() time.Time
}

// FilesModule probes unprivileged file existence/absence, freshness, and exported JSON status documents.
// @brief Implement the pluggable multi-target files monitoring module without violating NoNewPrivileges=true.
// @details Enables monitoring /var/run/reboot-required, log freshness, and read-only exported status files from isolated background jobs.
// @satisfies PRJ-023 CTN-026 CTN-019 DES-149 DES-162 REQ-148 REQ-151
type FilesModule struct {
	now func() time.Time

	mu     sync.RWMutex
	checks []FileCheck
}

// NewFilesModule constructs a FilesModule from the provided options.
// @brief Create a pluggable files monitoring module instance.
// @details Defaults Now to time.Now().UTC(). Complexity: O(N) over initial checks.
// @param opts FilesModuleOptions carrying Checks and optional Now clock.
// @return Initialized FilesModule pointer.
// @satisfies PRJ-023 DES-162 REQ-151
func NewFilesModule(opts FilesModuleOptions) *FilesModule {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	spec := ChecksSpec{Files: opts.Checks}.Clone()
	return &FilesModule{
		now:    nowFn,
		checks: spec.Files,
	}
}

// Name returns the canonical monitoring module name ("files").
// @brief Return the canonical files module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-162
func (m *FilesModule) Name() string {
	return FilesModuleName
}

// Enabled reports whether the files module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:files-enabled is yes.
// @satisfies DES-162 REQ-148
func (m *FilesModule) Enabled(cfg Config) bool {
	return cfg.FilesEnabled
}

// Interval returns the independent polling cadence configured for files.
// @brief Implement ScheduledModule to supply the files polling interval.
// @details Falls back to 60s when cfg.FilesInterval is non-positive. Complexity: O(1).
// @param cfg Active monitoring Config.
// @return Positive polling interval duration.
// @satisfies DES-138 REQ-148
func (m *FilesModule) Interval(cfg Config) time.Duration {
	if cfg.FilesInterval > 0 {
		return cfg.FilesInterval
	}
	return defaultFilesInterval
}

// UpdateChecks replaces the active file check list safely for live SIGHUP reloads.
// @brief Update configured file checks under mutex.
// @details Complexity: O(N). Side effects: replaces check slice.
// @param spec Validated ChecksSpec containing updated Files targets.
// @satisfies DES-162 DES-163 REQ-140
func (m *FilesModule) UpdateChecks(spec ChecksSpec) {
	cp := spec.Clone().Files
	m.mu.Lock()
	m.checks = cp
	m.mu.Unlock()
}

// Probe satisfies Module by returning the synthesized aggregate sample over ProbeAll.
// @brief Execute all configured file checks and return an aggregate summary Sample.
// @param ctx Bounded probe context.
// @return Synthesized aggregate Sample.
// @satisfies DES-149 DES-162 REQ-135 REQ-151
func (m *FilesModule) Probe(ctx context.Context) Sample {
	samples := m.ProbeAll(ctx)
	return aggregateSamples(FilesModuleName, samples, m.now().UTC())
}

// ProbeAll evaluates all configured file and JSON-status checks and returns one Sample per target.
// @brief Execute must_exist, must_not_exist, and json_status probes sequentially.
// @details Emits key "files:<name>" per rule with bounded file reads (256 KiB cap).
// @param ctx Bounded probe context.
// @return Slice of per-rule Sample results in configuration order.
// @satisfies PRJ-023 CTN-026 DES-149 DES-162 REQ-135 REQ-151
func (m *FilesModule) ProbeAll(ctx context.Context) []Sample {
	m.mu.RLock()
	checks := ChecksSpec{Files: m.checks}.Clone().Files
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

// @brief Evaluate one must_exist, must_not_exist, or json_status file rule.
// @satisfies DES-162 REQ-151
func (m *FilesModule) probeOne(ctx context.Context, chk FileCheck) Sample {
	start := m.now().UTC()
	key := FilesModuleName + ":" + chk.Name
	if err := ctx.Err(); err != nil {
		return Sample{
			Module:       FilesModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s: probe canceled", chk.Name),
			Error:        err.Error(),
			CheckedAt:    start.Format(time.RFC3339),
			SkipAlerting: chk.SkipAlerting,
		}
	}

	info, statErr := os.Stat(chk.Path)
	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())

	switch chk.Mode {
	case "must_not_exist":
		if statErr != nil {
			if errors.Is(statErr, os.ErrNotExist) {
				return Sample{
					Module:       FilesModuleName,
					Key:          key,
					Healthy:      true,
					State:        StateRunning,
					Detail:       fmt.Sprintf("%s: %s absent", chk.Name, chk.Path),
					CheckedAt:    now.Format(time.RFC3339),
					DurationMs:   elapsed,
					SkipAlerting: chk.SkipAlerting,
				}
			}
			return Sample{
				Module:       FilesModuleName,
				Key:          key,
				Healthy:      false,
				State:        StateUnknown,
				Detail:       fmt.Sprintf("%s: stat failed", chk.Name),
				Error:        statErr.Error(),
				CheckedAt:    now.Format(time.RFC3339),
				DurationMs:   elapsed,
				SkipAlerting: chk.SkipAlerting,
			}
		}
		return Sample{
			Module:       FilesModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: %s present", chk.Name, chk.Path),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}

	case "must_exist":
		if statErr != nil {
			state := StateDegraded
			errMsg := ""
			detail := fmt.Sprintf("%s: %s missing", chk.Name, chk.Path)
			if !errors.Is(statErr, os.ErrNotExist) {
				state = StateUnknown
				errMsg = statErr.Error()
				detail = fmt.Sprintf("%s: stat failed", chk.Name)
			}
			return Sample{
				Module:       FilesModuleName,
				Key:          key,
				Healthy:      false,
				State:        state,
				Detail:       detail,
				Error:        errMsg,
				CheckedAt:    now.Format(time.RFC3339),
				DurationMs:   elapsed,
				SkipAlerting: chk.SkipAlerting,
			}
		}
		if info.IsDir() {
			return Sample{
				Module:       FilesModuleName,
				Key:          key,
				Healthy:      false,
				State:        StateDegraded,
				Detail:       fmt.Sprintf("%s: %s is a directory", chk.Name, chk.Path),
				CheckedAt:    now.Format(time.RFC3339),
				DurationMs:   elapsed,
				SkipAlerting: chk.SkipAlerting,
			}
		}
		ageSec := math.Max(0, math.Round(now.Sub(info.ModTime().UTC()).Seconds()*10)/10)
		metrics := map[string]float64{"age_sec": ageSec}
		if chk.MaxAgeSec > 0 && ageSec > float64(chk.MaxAgeSec) {
			return Sample{
				Module:       FilesModuleName,
				Key:          key,
				Healthy:      false,
				State:        StateDegraded,
				Detail:       fmt.Sprintf("%s: %s stale (age %.0fs > %ds)", chk.Name, chk.Path, ageSec, chk.MaxAgeSec),
				Metrics:      metrics,
				CheckedAt:    now.Format(time.RFC3339),
				DurationMs:   elapsed,
				SkipAlerting: chk.SkipAlerting,
			}
		}
		return Sample{
			Module:       FilesModuleName,
			Key:          key,
			Healthy:      true,
			State:        StateRunning,
			Detail:       fmt.Sprintf("%s: %s present (age %.0fs)", chk.Name, chk.Path, ageSec),
			Metrics:      metrics,
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}

	case "json_status":
		return m.probeJSONStatus(chk, info, statErr, now, elapsed)

	default:
		return Sample{
			Module:       FilesModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s: unsupported file check mode %q", chk.Name, chk.Mode),
			Error:        fmt.Sprintf("unsupported file check mode %q", chk.Mode),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
}

// @brief Read and validate a bounded JSON status document with timestamp freshness and field assertions.
// @satisfies DES-162 REQ-151
func (m *FilesModule) probeJSONStatus(chk FileCheck, info os.FileInfo, statErr error, now time.Time, elapsed int64) Sample {
	key := FilesModuleName + ":" + chk.Name
	if statErr != nil {
		return Sample{
			Module:       FilesModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: cannot stat %s", chk.Name, chk.Path),
			Error:        statErr.Error(),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	if info.IsDir() || info.Size() > maxStatusJSONFileSize {
		return Sample{
			Module:       FilesModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: invalid or oversized status file %s", chk.Name, chk.Path),
			Error:        fmt.Sprintf("status file %s invalid or exceeds %d bytes", chk.Path, maxStatusJSONFileSize),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	data, err := os.ReadFile(chk.Path)
	if err != nil {
		return Sample{
			Module:       FilesModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s: cannot read %s", chk.Name, chk.Path),
			Error:        err.Error(),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return Sample{
			Module:       FilesModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: invalid JSON in %s", chk.Name, chk.Path),
			Error:        err.Error(),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	var issues []string
	refTime := info.ModTime().UTC()
	if chk.TimestampField != "" {
		rawTs, ok := lookupDotField(doc, chk.TimestampField)
		if !ok {
			issues = append(issues, fmt.Sprintf("missing timestamp field %s", chk.TimestampField))
		} else if parsedTs, ok := parseJSONTimestamp(rawTs); !ok {
			issues = append(issues, fmt.Sprintf("invalid timestamp %s", chk.TimestampField))
		} else {
			refTime = parsedTs
		}
	}
	ageSec := math.Max(0, math.Round(now.Sub(refTime).Seconds()*10)/10)
	metrics := map[string]float64{"age_sec": ageSec}
	if chk.MaxAgeSec > 0 && ageSec > float64(chk.MaxAgeSec) {
		issues = append(issues, fmt.Sprintf("stale age %.0fs > %ds", ageSec, chk.MaxAgeSec))
	}

	for _, assertion := range chk.JSONAssertions {
		val, ok := lookupDotField(doc, assertion.Field)
		if !ok {
			issues = append(issues, fmt.Sprintf("missing %s", assertion.Field))
			continue
		}
		if assertion.Equals != nil && !jsonScalarEqual(val, assertion.Equals) {
			issues = append(issues, fmt.Sprintf("%s=%v (expected %v)", assertion.Field, val, assertion.Equals))
		}
		if assertion.Min != nil || assertion.Max != nil {
			num, numOK := val.(float64)
			if !numOK {
				issues = append(issues, fmt.Sprintf("%s is not numeric", assertion.Field))
			} else {
				if assertion.Min != nil && num < *assertion.Min {
					issues = append(issues, fmt.Sprintf("%s=%v < %v", assertion.Field, num, *assertion.Min))
				}
				if assertion.Max != nil && num > *assertion.Max {
					issues = append(issues, fmt.Sprintf("%s=%v > %v", assertion.Field, num, *assertion.Max))
				}
			}
		}
	}

	if len(issues) > 0 {
		return Sample{
			Module:       FilesModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: %s", chk.Name, strings.Join(issues, "; ")),
			Metrics:      metrics,
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	return Sample{
		Module:       FilesModuleName,
		Key:          key,
		Healthy:      true,
		State:        StateRunning,
		Detail:       fmt.Sprintf("%s: json_status ok (age %.0fs, %d assertions)", chk.Name, ageSec, len(chk.JSONAssertions)),
		Metrics:      metrics,
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}

// @brief Resolve a dot-separated field path inside a decoded JSON object map.
// @satisfies DES-162 REQ-151
func lookupDotField(doc map[string]any, path string) (any, bool) {
	parts := strings.Split(path, ".")
	var cur any = doc
	for _, seg := range parts {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		v, exists := m[seg]
		if !exists {
			return nil, false
		}
		cur = v
	}
	return cur, true
}

// @brief Parse an RFC3339 string or Unix epoch numeric timestamp from JSON.
// @satisfies DES-162 REQ-151
func parseJSONTimestamp(raw any) (time.Time, bool) {
	switch v := raw.(type) {
	case string:
		trimmed := strings.TrimSpace(v)
		if t, err := time.Parse(time.RFC3339Nano, trimmed); err == nil {
			return t.UTC(), true
		}
		if t, err := time.Parse(time.RFC3339, trimmed); err == nil {
			return t.UTC(), true
		}
		if sec, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
			return time.Unix(sec, 0).UTC(), true
		}
	case float64:
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			return time.Unix(int64(v), 0).UTC(), true
		}
	}
	return time.Time{}, false
}

// @brief Compare two decoded JSON scalar values (bool, string, float64/int) safely.
// @satisfies DES-162 REQ-151
func jsonScalarEqual(actual, expected any) bool {
	if aNum, ok := toFloat64(actual); ok {
		if eNum, ok2 := toFloat64(expected); ok2 {
			return aNum == eNum
		}
	}
	return actual == expected
}

// @brief Convert numeric Go values to float64 for JSON comparison.
func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}
