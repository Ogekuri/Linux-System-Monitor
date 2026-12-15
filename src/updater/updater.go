// Package updater provides pure-stdlib automatic periodic self-update from the Go module proxy for the Linux service runtime.
package updater

import (
	"context"
	"debug/buildinfo"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Canonical defaults and boundaries for the service auto-updater.
// @brief Define default module metadata, Go proxy endpoint, timeouts, and check interval bounds.
// @details Used by updater.Config normalization, CLI schema defaults, and service config validation.
// @satisfies PRJ-020 CTN-023 DES-145 REQ-123 REQ-124 REQ-126
const (
	DefaultModule         = "github.com/Ogekuri/Linux-System-Monitor"
	DefaultProxyBaseURL   = "https://proxy.golang.org"
	DefaultProgram        = "systemmonitor"
	DefaultShortName      = "sysmon"
	DefaultCheckInterval  = 300 * time.Second
	MinCheckInterval      = 60 * time.Second
	MaxCheckInterval      = 86400 * time.Second
	DefaultHTTPTimeout    = 10 * time.Second
	DefaultInstallTimeout = 5 * time.Minute

	maxProxyResponseBytes = 10 << 20
	execWaitDelay         = 2 * time.Second
	binaryFilePerm        = 0o755
)

var defaultGoFallbacks = []string{
	"/usr/local/go/bin/go",
	"/usr/bin/go",
	"/snap/bin/go",
}

// LogSink receives structured diagnostic log messages from the auto-updater subsystem.
// @brief Decouple updater logging from the concrete supervisor syslog logger.
// @details Implementations must be safe for concurrent invocation.
// @satisfies DES-145 REQ-125 REQ-128
type LogSink interface {
	Info(format string, args ...any)
	Warning(format string, args ...any)
	Error(format string, args ...any)
}

// CommandRunner executes the Go toolchain command to build staged release binaries.
// @brief Abstract external go install execution for deterministic testing.
// @details Implementations must honor ctx cancellation and return combined diagnostic output on failure.
// @param ctx Cancellation context bounding command execution.
// @param goBinary Resolved path to the go executable.
// @param args Command arguments passed to go.
// @param env Full environment variable slice including GOPROXY and GOBIN.
// @return Combined stdout/stderr output bytes and any execution error.
// @satisfies DES-145 DES-147 REQ-126 REQ-129
type CommandRunner func(ctx context.Context, goBinary string, args []string, env []string) ([]byte, error)

// Config holds runtime settings for automatic periodic self-updates.
// @brief Carry auto-update enablement flag and periodic check interval.
// @details Both fields can be updated live on SIGHUP via Updater.UpdateConfig.
// @satisfies PRJ-020 DES-145 REQ-123 REQ-129
type Config struct {
	Enabled       bool
	CheckInterval time.Duration
}

// DefaultConfig returns a Config initialized with canonical schema defaults.
// @brief Construct default auto-update settings (enabled=yes, check-interval-sec=300).
// @details Complexity: O(1). Side effects: none.
// @return Default Config instance.
// @satisfies PRJ-020 REQ-123
func DefaultConfig() Config {
	return Config{
		Enabled:       true,
		CheckInterval: DefaultCheckInterval,
	}
}

// @brief Normalize unset or out-of-range check intervals to canonical bounds.
// @satisfies DES-145 REQ-123
func (c Config) normalized() Config {
	if c.CheckInterval <= 0 {
		c.CheckInterval = DefaultCheckInterval
	} else if c.CheckInterval < MinCheckInterval {
		c.CheckInterval = MinCheckInterval
	} else if c.CheckInterval > MaxCheckInterval {
		c.CheckInterval = MaxCheckInterval
	}
	return c
}

// Options configures an Updater instance and optional test injectors.
// @brief Configure module coordinates, runtime settings, and injectable platform/HTTP/command/path hooks.
// @details Production callers pass Program, Version, and Config; tests inject ProxyBaseURL, HTTPClient, CommandRunner, ExecutablePath, Platform, LookPath, GoFallbacks, and CheckIntervalOverride.
// @satisfies CTN-023 DES-145 DES-147 REQ-124 REQ-125 REQ-126 REQ-127
type Options struct {
	Module                string
	Program               string
	ShortName             string
	Version               string
	Config                Config
	ProxyBaseURL          string
	HTTPClient            *http.Client
	HTTPTimeout           time.Duration
	InstallTimeout        time.Duration
	CheckIntervalOverride time.Duration
	Platform              string
	ExecutablePath        func() (string, error)
	LookPath              func(string) (string, error)
	GoFallbacks           []string
	CommandRunner         CommandRunner
	Logger                LogSink
}

// Result describes the outcome of one CheckAndUpdate execution.
// @brief Report version check, skip, and atomic replacement results.
// @details Contains strictly non-secret version and target directory metadata.
// @satisfies DES-145 REQ-124 REQ-125 REQ-127 REQ-128 REQ-131
type Result struct {
	Checked        bool
	UpdateFound    bool
	Updated        bool
	Skipped        bool
	SkipReason     string
	CurrentVersion string
	LatestVersion  string
	TargetDir      string
}

// Updater checks the Go module proxy for newer releases, stages verified binaries, and replaces executables atomically.
// @brief Orchestrate periodic Linux service self-updates with concurrency guarding and live SIGHUP reload.
// @details Pure Go standard library implementation compatible with systemd user units (NoNewPrivileges=true, TimeoutStopSec=20, RestartForceExitStatus=75).
// @satisfies PRJ-020 CTN-023 DES-145 DES-146 DES-147 REQ-124 REQ-125 REQ-126 REQ-127 REQ-128 REQ-129
type Updater struct {
	module                string
	program               string
	shortName             string
	currentVersion        string
	proxyBaseURL          string
	httpClient            *http.Client
	httpTimeout           time.Duration
	installTimeout        time.Duration
	checkIntervalOverride time.Duration
	platform              string
	executablePath        func() (string, error)
	lookPath              func(string) (string, error)
	goFallbacks           []string
	commandRunner         CommandRunner

	mu       sync.RWMutex
	cfg      Config
	logger   LogSink
	reloadCh chan struct{}
	inFlight atomic.Bool
}

// New constructs an Updater configured with defaults and any provided test injectors.
// @brief Create a new Updater instance.
// @details Applies canonical defaults for module, proxy URL, HTTP/install timeouts, platform, executable path resolver, Go binary lookup, and command runner.
// @param opts Updater configuration and optional dependency injectors.
// @return Initialized Updater pointer.
// @satisfies CTN-023 DES-145 REQ-123 REQ-124 REQ-126
func New(opts Options) *Updater {
	mod := strings.TrimSpace(opts.Module)
	if mod == "" {
		mod = DefaultModule
	}
	prog := strings.TrimSpace(opts.Program)
	if prog == "" {
		prog = DefaultProgram
	}
	short := strings.TrimSpace(opts.ShortName)
	if short == "" {
		short = DefaultShortName
	}
	proxyBase := strings.TrimRight(strings.TrimSpace(opts.ProxyBaseURL), "/")
	if proxyBase == "" {
		proxyBase = DefaultProxyBaseURL
	}
	httpTimeout := opts.HTTPTimeout
	if httpTimeout <= 0 {
		httpTimeout = DefaultHTTPTimeout
	}
	installTimeout := opts.InstallTimeout
	if installTimeout <= 0 {
		installTimeout = DefaultInstallTimeout
	}
	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: httpTimeout}
	}
	platform := strings.TrimSpace(opts.Platform)
	if platform == "" {
		platform = runtime.GOOS
	}
	execFn := opts.ExecutablePath
	if execFn == nil {
		execFn = os.Executable
	}
	lookFn := opts.LookPath
	if lookFn == nil {
		lookFn = exec.LookPath
	}
	fallbacks := append([]string(nil), defaultGoFallbacks...)
	if opts.GoFallbacks != nil {
		fallbacks = append([]string(nil), opts.GoFallbacks...)
	}
	runner := opts.CommandRunner
	if runner == nil {
		runner = defaultCommandRunner
	}

	return &Updater{
		module:                mod,
		program:               prog,
		shortName:             short,
		currentVersion:        trimVersion(strings.TrimSpace(opts.Version)),
		proxyBaseURL:          proxyBase,
		httpClient:            client,
		httpTimeout:           httpTimeout,
		installTimeout:        installTimeout,
		checkIntervalOverride: opts.CheckIntervalOverride,
		platform:              platform,
		executablePath:        execFn,
		lookPath:              lookFn,
		goFallbacks:           fallbacks,
		commandRunner:         runner,
		cfg:                   opts.Config.normalized(),
		logger:                opts.Logger,
		reloadCh:              make(chan struct{}, 1),
	}
}

// EscapeModulePath escapes uppercase ASCII letters per the Go module proxy protocol.
// @brief Encode a Go module path for proxy.golang.org URLs.
// @details Replaces every uppercase ASCII letter 'A'..'Z' with '!' followed by its lowercase equivalent. Complexity: O(N).
// @param modPath Canonical Go module import path.
// @return Escaped module path safe for proxy URL construction.
// @satisfies CTN-023 DES-145 REQ-124
func EscapeModulePath(modPath string) string {
	var b strings.Builder
	b.Grow(len(modPath))
	for _, c := range modPath {
		if c >= 'A' && c <= 'Z' {
			b.WriteByte('!')
			c += 'a' - 'A'
		}
		b.WriteRune(c)
	}
	return b.String()
}

// VersionTuple parses dot-separated leading integer digits for tolerant version comparison.
// @brief Parse version string components into unsigned integer tuples.
// @details Strips one optional leading 'v'/'V' prefix; non-numeric or missing prefixes evaluate as zero. Complexity: O(N).
// @param v Raw version string (e.g. "v0.3.1", "0.3.1rc1").
// @return Slice of parsed uint64 components.
// @satisfies DES-145 REQ-047 REQ-124
func VersionTuple(v string) []uint64 {
	parts := strings.Split(trimVersion(strings.TrimSpace(v)), ".")
	numbers := make([]uint64, len(parts))
	for i, p := range parts {
		n := 0
		for n < len(p) && p[n] >= '0' && p[n] <= '9' {
			n++
		}
		numbers[i], _ = strconv.ParseUint(p[:n], 10, 64)
	}
	return numbers
}

// CompareVersions compares two version strings using tolerant leading-integer tuple parsing.
// @brief Compare candidate and current version strings lexicographically by numeric tuple.
// @details Pads shorter tuples with trailing zeros so "1.2" equals "1.2.0". Complexity: O(max(|a|, |b|)).
// @param a First version string.
// @param b Second version string.
// @return -1 if a < b, 0 if a == b, or +1 if a > b.
// @satisfies DES-145 REQ-047 REQ-124
func CompareVersions(a, b string) int {
	ta := VersionTuple(a)
	tb := VersionTuple(b)
	n := max(len(ta), len(tb))
	for i := 0; i < n; i++ {
		var va, vb uint64
		if i < len(ta) {
			va = ta[i]
		}
		if i < len(tb) {
			vb = tb[i]
		}
		if va < vb {
			return -1
		}
		if va > vb {
			return 1
		}
	}
	return 0
}

// @brief Strip one optional leading v or V tag prefix.
// @satisfies REQ-124
func trimVersion(v string) string {
	if strings.HasPrefix(v, "v") || strings.HasPrefix(v, "V") {
		return v[1:]
	}
	return v
}

// SetLogger updates the active log sink safely under write lock.
// @brief Replace the updater log sink for live syslog reconfiguration.
// @details Complexity: O(1).
// @param logger New LogSink implementation (may be nil).
// @satisfies DES-145 REQ-129
func (u *Updater) SetLogger(logger LogSink) {
	u.mu.Lock()
	u.logger = logger
	u.mu.Unlock()
}

// @brief Read the active LogSink under read lock.
func (u *Updater) getLogger() LogSink {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.logger
}

// Config returns a copy of the active auto-update configuration.
// @brief Return the live enabled state and check interval under read lock.
// @details Complexity: O(1). Side effects: none.
// @return Copy of current Config.
// @satisfies DES-145 REQ-129
func (u *Updater) Config() Config {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.cfg
}

// UpdateConfig applies updated auto_update:enabled and auto_update:check-interval-sec settings live.
// @brief Update auto-update runtime settings without restarting the service.
// @details Thread-safe; signals the running periodic loop immediately so disabled/enabled toggles and interval changes take effect live on SIGHUP.
// @param cfg Updated auto-update Config.
// @satisfies DES-145 DES-146 REQ-123 REQ-129
func (u *Updater) UpdateConfig(cfg Config) {
	norm := cfg.normalized()
	u.mu.Lock()
	u.cfg = norm
	u.mu.Unlock()

	select {
	case u.reloadCh <- struct{}{}:
	default:
	}
}

// @brief Compute the effective sleep interval for the periodic loop (honoring test override if configured).
// @satisfies DES-145 REQ-124
func (u *Updater) effectiveInterval() (bool, time.Duration) {
	cfg := u.Config()
	if !cfg.Enabled {
		return false, 0
	}
	if u.checkIntervalOverride > 0 {
		return true, u.checkIntervalOverride
	}
	return true, cfg.CheckInterval
}

// LatestURL returns the escaped Go module proxy @latest URL queried by this Updater.
// @brief Build the Go module proxy @latest metadata URL.
// @details Complexity: O(N). Side effects: none.
// @return Full @latest endpoint URL string.
// @satisfies DES-145 REQ-124
func (u *Updater) LatestURL() string {
	return u.proxyBaseURL + "/" + EscapeModulePath(u.module) + "/@latest"
}

// FetchLatestVersion queries the Go module proxy @latest endpoint and returns the trimmed latest version.
// @brief Fetch the latest published module version from proxy.golang.org.
// @details Applies bounded HTTP timeout and User-Agent: <program>/<version>; rejects non-2xx status codes and malformed payloads.
// @param ctx Cancellation context bounding the HTTP request.
// @return Trimmed version string (without leading v) or a descriptive error.
// @satisfies CTN-023 DES-145 REQ-124
func (u *Updater) FetchLatestVersion(ctx context.Context) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	reqCtx, cancel := context.WithTimeout(ctx, u.httpTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u.LatestURL(), nil)
	if err != nil {
		return "", fmt.Errorf("build proxy request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	uaVersion := u.currentVersion
	if uaVersion == "" {
		uaVersion = "unknown"
	}
	req.Header.Set("User-Agent", u.program+"/"+uaVersion)

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return "", classifyNetworkError(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("proxy HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxProxyResponseBytes))
	if err != nil {
		return "", classifyNetworkError(err)
	}
	var payload struct {
		Version string `json:"Version"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return "", fmt.Errorf("proxy payload error: invalid JSON: %w", err)
	}
	ver := trimVersion(strings.TrimSpace(payload.Version))
	if ver == "" {
		return "", errors.New("proxy payload error: missing Version field")
	}
	return ver, nil
}

// @brief Classify timeout vs generic transport errors from HTTP client calls.
// @satisfies REQ-124
func classifyNetworkError(err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return fmt.Errorf("proxy timeout: %w", err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("proxy timeout: %w", err)
	}
	return fmt.Errorf("proxy network error: %w", err)
}

// ResolveGoBinary locates the go executable via PATH and standard Linux fallbacks.
// @brief Resolve the go toolchain executable for minimal systemd --user PATH environments.
// @details Checks LookPath("go") first, then verifies fallback executable paths (/usr/local/go/bin/go, /usr/bin/go, /snap/bin/go).
// @return Resolved absolute or PATH-located go binary path or an error.
// @satisfies DES-145 REQ-126
func (u *Updater) ResolveGoBinary() (string, error) {
	if path, err := u.lookPath("go"); err == nil && strings.TrimSpace(path) != "" {
		return path, nil
	}
	for _, candidate := range u.goFallbacks {
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return candidate, nil
		}
	}
	return "", errors.New("go toolchain binary not found in PATH or standard Linux fallback locations")
}

// CheckAndUpdate queries the module proxy and, if a newer version exists on Linux, builds, verifies, and atomically replaces both binaries.
// @brief Perform one guarded update check and atomic installation cycle.
// @details Serialized via atomic in-flight guard; preserves existing binaries on any error and always cleans staging directories.
// @param ctx Cancellation context immediately aborting HTTP or go install work on shutdown.
// @return Result describing check/update outcome and any error encountered.
// @satisfies PRJ-020 CTN-009 CTN-023 DES-145 DES-147 REQ-124 REQ-125 REQ-126 REQ-127 REQ-128 REQ-129
func (u *Updater) CheckAndUpdate(ctx context.Context) (Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if !u.inFlight.CompareAndSwap(false, true) {
		return Result{
			Skipped:        true,
			SkipReason:     "update already in progress",
			CurrentVersion: u.currentVersion,
		}, nil
	}
	defer u.inFlight.Store(false)

	res := Result{
		CurrentVersion: u.currentVersion,
	}

	latest, err := u.FetchLatestVersion(ctx)
	if err != nil {
		return res, err
	}
	res.Checked = true
	res.LatestVersion = latest

	if CompareVersions(latest, u.currentVersion) <= 0 {
		return res, nil
	}
	res.UpdateFound = true

	if u.platform != "linux" {
		res.Skipped = true
		res.SkipReason = "non-linux platform"
		if l := u.getLogger(); l != nil {
			l.Warning("auto-update skipped on %s (Linux required for installation): current=%s latest=%s", u.platform, u.currentVersion, latest)
		}
		return res, nil
	}

	execPath, err := u.executablePath()
	if err != nil {
		return res, fmt.Errorf("resolve executable path: %w", err)
	}
	resolvedExec, err := filepath.EvalSymlinks(execPath)
	if err != nil {
		return res, fmt.Errorf("resolve executable symlinks for %s: %w", execPath, err)
	}
	targetDir := filepath.Dir(resolvedExec)
	res.TargetDir = targetDir

	if err := checkDirWritable(targetDir); err != nil {
		return res, fmt.Errorf("target binary directory %s is not writable: %w", targetDir, err)
	}

	goBin, err := u.ResolveGoBinary()
	if err != nil {
		return res, err
	}

	stageDir, err := os.MkdirTemp("", "systemmonitor-autoupdate-*")
	if err != nil {
		return res, fmt.Errorf("create staging directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(stageDir) }()

	if l := u.getLogger(); l != nil {
		l.Info("auto-update found new version %s (current=%s); staging build into %s", latest, u.currentVersion, stageDir)
	}

	installCtx, cancelInstall := context.WithTimeout(ctx, u.installTimeout)
	defer cancelInstall()

	versionTag := "@v" + latest
	args := []string{
		"install",
		u.module + "/cmd/" + u.program + versionTag,
		u.module + "/cmd/" + u.shortName + versionTag,
	}
	env := buildInstallEnv(os.Environ(), u.proxyBaseURL, stageDir)
	out, err := u.commandRunner(installCtx, goBin, args, env)
	if err != nil {
		if ctx.Err() != nil {
			return res, fmt.Errorf("auto-update canceled during go install: %w", ctx.Err())
		}
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return res, fmt.Errorf("go install failed: %w (%s)", err, detail)
		}
		return res, fmt.Errorf("go install failed: %w", err)
	}

	stagedProgram := filepath.Join(stageDir, u.program)
	stagedShort := filepath.Join(stageDir, u.shortName)
	if err := u.verifyStagedBinary(stagedProgram, u.module+"/cmd/"+u.program); err != nil {
		return res, err
	}
	if err := u.verifyStagedBinary(stagedShort, u.module+"/cmd/"+u.shortName); err != nil {
		return res, err
	}

	if err := ctx.Err(); err != nil {
		return res, fmt.Errorf("auto-update canceled before binary replacement: %w", err)
	}

	var pairs []replacePair
	if filepath.Base(resolvedExec) == u.shortName {
		pairs = []replacePair{
			{src: stagedShort, dst: resolvedExec},
			{src: stagedProgram, dst: filepath.Join(targetDir, u.program)},
		}
	} else {
		pairs = []replacePair{
			{src: stagedProgram, dst: resolvedExec},
			{src: stagedShort, dst: filepath.Join(targetDir, u.shortName)},
		}
	}

	if err := replaceBinariesAtomic(pairs); err != nil {
		return res, err
	}

	res.Updated = true
	return res, nil
}

// Run executes the periodic auto-update loop until ctx is canceled or an update succeeds and invokes onUpdated.
// @brief Run the supervisor-managed background auto-update loop (THR:main#auto-update).
// @details Waits one configured check interval before the first check, reloads enabled/interval settings live on SIGHUP, logs errors without exiting, and invokes onUpdated once binaries are replaced atomically.
// @param ctx Cancellation context owned by the supervisor.
// @param onUpdated Callback invoked once atomic binary replacement succeeds.
// @satisfies PRJ-020 DES-146 REQ-124 REQ-128 REQ-129 REQ-131
func (u *Updater) Run(ctx context.Context, onUpdated func(Result)) {
	for {
		enabled, interval := u.effectiveInterval()
		if !enabled {
			select {
			case <-ctx.Done():
				return
			case <-u.reloadCh:
				continue
			}
		}

		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			stopTimer(timer)
			return
		case <-u.reloadCh:
			stopTimer(timer)
			continue
		case <-timer.C:
		}

		res, err := u.CheckAndUpdate(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			if l := u.getLogger(); l != nil {
				l.Error("auto-update check/install failed (service remains running): %v", err)
			}
			continue
		}
		if res.Updated {
			if onUpdated != nil {
				onUpdated(res)
			}
			return
		}
	}
}

// @brief Verify a staged binary exists, is non-empty, and matches the expected Go module package path via debug/buildinfo.
// @satisfies DES-145 REQ-127
func (u *Updater) verifyStagedBinary(path, expectedPkg string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("staged binary missing (%s): %w", path, err)
	}
	if info.IsDir() || info.Size() == 0 {
		return fmt.Errorf("staged binary is invalid or empty: %s", path)
	}
	bi, err := buildinfo.ReadFile(path)
	if err != nil {
		return fmt.Errorf("staged binary buildinfo verification failed (%s): %w", path, err)
	}
	if bi.Path != expectedPkg {
		return fmt.Errorf("staged binary package mismatch for %s: got %q, want %q", path, bi.Path, expectedPkg)
	}
	return nil
}

// @brief Verify the target binary directory is writable under current process privileges before building.
// @satisfies DES-117 REQ-125
func checkDirWritable(dir string) error {
	f, err := os.CreateTemp(dir, ".systemmonitor-writecheck-*")
	if err != nil {
		return err
	}
	name := f.Name()
	closeErr := f.Close()
	removeErr := os.Remove(name)
	if closeErr != nil {
		return closeErr
	}
	return removeErr
}

// @brief Build a clean child environment for go install with explicit GOPROXY and GOBIN overrides.
// @satisfies DES-147 REQ-126
func buildInstallEnv(baseEnv []string, proxyBaseURL, stageDir string) []string {
	out := make([]string, 0, len(baseEnv)+2)
	for _, kv := range baseEnv {
		if strings.HasPrefix(kv, "GOPROXY=") || strings.HasPrefix(kv, "GOBIN=") {
			continue
		}
		out = append(out, kv)
	}
	out = append(out, "GOPROXY="+proxyBaseURL, "GOBIN="+stageDir)
	return out
}

// @brief Execute the external go install command with bounded context cancellation and WaitDelay.
// @satisfies DES-147 REQ-126 REQ-129
func defaultCommandRunner(ctx context.Context, goBinary string, args []string, env []string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, goBinary, args...)
	cmd.Env = env
	cmd.WaitDelay = execWaitDelay
	return cmd.CombinedOutput()
}

type replacePair struct {
	src string
	dst string
}

type preparedTemp struct {
	tmp string
	dst string
}

// @brief Stage all replacement binaries as chmod 0755 fsynced same-directory temp files before atomically renaming them.
// @satisfies DES-147 REQ-127 REQ-128
func replaceBinariesAtomic(pairs []replacePair) error {
	prepared := make([]preparedTemp, 0, len(pairs))
	cleanup := func() {
		for _, p := range prepared {
			if p.tmp != "" {
				_ = os.Remove(p.tmp)
			}
		}
	}

	for _, pair := range pairs {
		tmpPath, err := stageTempBinary(pair.src, pair.dst)
		if err != nil {
			cleanup()
			return err
		}
		prepared = append(prepared, preparedTemp{tmp: tmpPath, dst: pair.dst})
	}

	syncedDirs := make(map[string]struct{}, len(prepared))
	for i := range prepared {
		if err := os.Rename(prepared[i].tmp, prepared[i].dst); err != nil {
			cleanup()
			return fmt.Errorf("atomic rename failed for %s: %w", prepared[i].dst, err)
		}
		prepared[i].tmp = ""
		syncedDirs[filepath.Dir(prepared[i].dst)] = struct{}{}
	}

	for dir := range syncedDirs {
		if d, err := os.Open(dir); err == nil {
			_ = d.Sync()
			_ = d.Close()
		}
	}
	return nil
}

// @brief Copy one verified binary into a same-directory temp file with 0755 permissions and fsync.
// @satisfies DES-147 REQ-127
func stageTempBinary(srcPath, dstPath string) (string, error) {
	src, err := os.Open(srcPath)
	if err != nil {
		return "", fmt.Errorf("open staged binary %s: %w", srcPath, err)
	}
	defer func() { _ = src.Close() }()

	dir := filepath.Dir(dstPath)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(dstPath)+".update-*")
	if err != nil {
		return "", fmt.Errorf("create temp file in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	success := false
	defer func() {
		if !success {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmp, src); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("copy staged binary %s to %s: %w", srcPath, tmpPath, err)
	}
	if err := tmp.Chmod(binaryFilePerm); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("chmod temp binary %s: %w", tmpPath, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("fsync temp binary %s: %w", tmpPath, err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("close temp binary %s: %w", tmpPath, err)
	}
	success = true
	return tmpPath, nil
}

// @brief Stop and drain a Go timer safely across Go 1.22+ runtimes.
func stopTimer(t *time.Timer) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
}
