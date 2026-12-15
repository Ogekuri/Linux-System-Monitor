package monitoring

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	// SystemctlModuleName is the canonical identifier of the systemctl monitoring module.
	SystemctlModuleName = "systemctl"
	// SystemctlAlertKey is the canonical alert key emitted by the systemctl monitoring module.
	SystemctlAlertKey = "systemctl:system"
	failedUnitsLimit  = 25
	failedUnitsBudget = 2 * time.Second
)

// CommandRunner abstracts external command execution for deterministic unit testing.
// @brief Execute an external command bounded by context and return stdout, stderr, exit code, and start/context error.
// @details Injected into SystemctlModule so tests never invoke host systemctl binaries.
// @satisfies DES-120 REQ-078 REQ-079 REQ-080
type CommandRunner func(ctx context.Context, name string, args ...string) (stdout []byte, stderr []byte, exitCode int, err error)

// DefaultCommandRunner executes a command via os/exec.CommandContext using only Go standard library packages.
// @brief Run an OS command with context cancellation and capture stdout, stderr, and exit status.
// @details Distinguishes non-zero exit codes (returned via exitCode and *exec.ExitError) from command start or timeout errors.
// @param ctx Context controlling execution timeout and cancellation.
// @param name Executable name or path.
// @param args Command-line arguments.
// @return Captured stdout bytes, stderr bytes, numeric exit code, and execution error if any.
// @satisfies CTN-018 DES-120 REQ-078 REQ-079
func DefaultCommandRunner(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if err == nil {
		return outBuf.Bytes(), errBuf.Bytes(), 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return outBuf.Bytes(), errBuf.Bytes(), exitErr.ExitCode(), err
	}
	return outBuf.Bytes(), errBuf.Bytes(), -1, err
}

// SystemctlModule probes systemd health via `systemctl is-system-running` and optional degraded unit listing.
// @brief Implement the pluggable systemctl system-state monitoring module.
// @details Parses trimmed lowercase stdout even on non-zero exit codes, records probe errors on empty output/timeout/start failure, and collects failed units best-effort when degraded.
// @satisfies PRJ-014 CTN-018 CTN-019 DES-120 DES-121 REQ-078 REQ-079 REQ-080
type SystemctlModule struct {
	run CommandRunner
}

// NewSystemctlModule constructs a SystemctlModule with an optional injectable CommandRunner.
// @brief Create a systemctl monitoring module instance.
// @details Uses DefaultCommandRunner when runner is nil.
// @param runner Optional CommandRunner override for deterministic tests.
// @return Initialized SystemctlModule pointer.
// @satisfies DES-120 REQ-078
func NewSystemctlModule(runner CommandRunner) *SystemctlModule {
	if runner == nil {
		runner = DefaultCommandRunner
	}
	return &SystemctlModule{run: runner}
}

// Name returns the canonical monitoring module name ("systemctl").
// @brief Return the module identifier.
// @details Complexity: O(1).
// @return Canonical module name string.
// @satisfies DES-120
func (m *SystemctlModule) Name() string {
	return SystemctlModuleName
}

// Enabled reports whether the systemctl module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1).
// @param cfg Active monitoring Config.
// @return True when monitoring:systemctl-enabled is yes.
// @satisfies DES-120 REQ-074
func (m *SystemctlModule) Enabled(cfg Config) bool {
	return cfg.SystemctlEnabled
}

// Probe executes `systemctl is-system-running` and builds a normalized monitoring Sample.
// @brief Probe systemd system state and optionally collect failed unit names when degraded.
// @details Honors ctx deadlines, parses canonical states even on non-zero exit codes, and records probe errors when stdout is empty or execution fails/times out.
// @param ctx Bounded probe context.
// @return Normalized Sample ready for snapshot storage and alerting evaluation.
// @satisfies DES-120 DES-121 REQ-078 REQ-079 REQ-080
func (m *SystemctlModule) Probe(ctx context.Context) Sample {
	start := time.Now().UTC()
	stdout, stderr, exitCode, err := m.run(ctx, "systemctl", "is-system-running")
	elapsed := time.Since(start).Milliseconds()
	if elapsed < 0 {
		elapsed = 0
	}

	if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		reason := ctx.Err()
		if reason == nil {
			reason = err
		}
		return Sample{
			Module:     SystemctlModuleName,
			Key:        SystemctlAlertKey,
			Healthy:    false,
			State:      StateUnknown,
			Detail:     "systemctl probe failed",
			Error:      fmt.Sprintf("systemctl is-system-running timeout/canceled: %v", reason),
			CheckedAt:  time.Now().UTC().Format(time.RFC3339),
			DurationMs: elapsed,
		}
	}

	raw := strings.ToLower(strings.TrimSpace(string(stdout)))
	if raw == "" {
		errText := formatProbeError(stderr, exitCode, err)
		return Sample{
			Module:     SystemctlModuleName,
			Key:        SystemctlAlertKey,
			Healthy:    false,
			State:      StateUnknown,
			Detail:     "systemctl probe error",
			Error:      errText,
			CheckedAt:  time.Now().UTC().Format(time.RFC3339),
			DurationMs: elapsed,
		}
	}

	state, canonical := normalizeSystemctlState(raw)
	healthy := state == StateRunning
	detail := "systemd state: " + state
	if !canonical {
		detail = fmt.Sprintf("systemd state: %s (raw: %s)", state, raw)
	}

	var failedUnits []string
	if state == StateDegraded && ctx.Err() == nil {
		failedUnits = m.collectFailedUnits(ctx)
		if len(failedUnits) > 0 {
			detail = fmt.Sprintf("systemd state: degraded (failed units: %s)", strings.Join(failedUnits, ", "))
		}
	}

	return Sample{
		Module:      SystemctlModuleName,
		Key:         SystemctlAlertKey,
		Healthy:     healthy,
		State:       state,
		Detail:      detail,
		FailedUnits: failedUnits,
		CheckedAt:   time.Now().UTC().Format(time.RFC3339),
		DurationMs:  elapsed,
	}
}

// @brief Collect failed systemd unit names best-effort within a bounded sub-timeout.
// @satisfies DES-121 REQ-080
func (m *SystemctlModule) collectFailedUnits(parent context.Context) []string {
	subCtx, cancel := context.WithTimeout(parent, failedUnitsBudget)
	defer cancel()

	stdout, _, _, err := m.run(subCtx, "systemctl", "--failed", "--no-legend", "--plain", "--no-pager")
	if subCtx.Err() != nil {
		return nil
	}
	if err != nil && len(bytes.TrimSpace(stdout)) == 0 {
		return nil
	}

	lines := strings.Split(string(stdout), "\n")
	units := make([]string, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		unit := fields[0]
		if unit == "" {
			continue
		}
		units = append(units, unit)
		if len(units) >= failedUnitsLimit {
			break
		}
	}
	return units
}

// @brief Map trimmed lowercase systemctl output onto canonical state names.
// @satisfies REQ-078
func normalizeSystemctlState(raw string) (string, bool) {
	firstLine := raw
	if idx := strings.IndexByte(raw, '\n'); idx >= 0 {
		firstLine = strings.TrimSpace(raw[:idx])
	}
	switch firstLine {
	case StateRunning, StateDegraded, StateStarting, StateStopping, StateMaintenance, StateInitializing, StateOffline, StateUnknown:
		return firstLine, true
	default:
		return StateUnknown, false
	}
}

// @brief Build a clear probe error string when systemctl produced empty stdout.
// @satisfies REQ-079
func formatProbeError(stderr []byte, exitCode int, err error) string {
	errMsg := strings.TrimSpace(string(stderr))
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return fmt.Sprintf("systemctl is-system-running failed to start: %v", err)
		}
	}
	if errMsg != "" {
		return fmt.Sprintf("systemctl is-system-running returned empty stdout (exit %d): %s", exitCode, errMsg)
	}
	if err != nil {
		return fmt.Sprintf("systemctl is-system-running returned empty stdout (exit %d): %v", exitCode, err)
	}
	return "systemctl is-system-running returned empty stdout"
}
