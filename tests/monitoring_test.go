package tests

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
)

// @satisfies TST-056 CTN-018 CTN-019 CTN-021
func TestArchitectureIsolationAndStdlibOnly(t *testing.T) {
	// Verify go.mod introduces zero new third-party dependencies beyond github.com/rivo/uniseg.
	goMod := read(t, filepath.Join("..", "go.mod"))
	for _, line := range strings.Split(goMod, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "require ") && !strings.Contains(trimmed, " v") {
			continue
		}
		if strings.HasPrefix(trimmed, "module ") || strings.HasPrefix(trimmed, "go ") {
			continue
		}
		if !strings.Contains(trimmed, "github.com/rivo/uniseg") {
			t.Fatalf("unexpected third-party dependency in go.mod: %s", trimmed)
		}
	}

	// Verify src/monitoring/ imports Go stdlib only, NEVER imports src/alerting or net/http,
	// and never references api.pushover.net.
	fset := token.NewFileSet()
	monDir := filepath.Join("..", "src", "monitoring")
	err := filepath.WalkDir(monDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return walkErr
		}
		src := read(t, path)
		if strings.Contains(src, "api.pushover.net") {
			t.Fatalf("%s must not reference Pushover endpoint", path)
		}
		file, parseErr := parser.ParseFile(fset, path, src, parser.ImportsOnly)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", path, parseErr)
		}
		for _, imp := range file.Imports {
			impPath := strings.Trim(imp.Path.Value, `"`)
			if strings.Contains(impPath, "/src/alerting") || impPath == "net/http" {
				t.Fatalf("%s must not import %q (monitoring/alerting isolation violated)", path, impPath)
			}
			if strings.Contains(impPath, ".") {
				t.Fatalf("%s must use Go standard library only; found import %q", path, impPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// Verify Pushover API endpoint literal lives exclusively inside src/alerting/pushover.go.
	srcRoot := filepath.Join("..", "src")
	var pushoverFiles []string
	err = filepath.WalkDir(srcRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return walkErr
		}
		if strings.Contains(read(t, path), "api.pushover.net") {
			rel, relErr := filepath.Rel(srcRoot, path)
			if relErr != nil {
				t.Fatal(relErr)
			}
			pushoverFiles = append(pushoverFiles, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(pushoverFiles) != 1 || pushoverFiles[0] != "alerting/pushover.go" {
		t.Fatalf("expected Pushover endpoint exclusively in alerting/pushover.go, found %v", pushoverFiles)
	}
}

// @satisfies TST-057 PRJ-014 DES-120 REQ-078
func TestSystemctlModuleCanonicalStatesAndNonZeroExit(t *testing.T) {
	cases := []struct {
		name        string
		stdout      string
		exitCode    int
		err         error
		wantState   string
		wantHealthy bool
	}{
		{name: "running", stdout: "running\n", exitCode: 0, wantState: monitoring.StateRunning, wantHealthy: true},
		{name: "degraded nonzero", stdout: "  DEGRADED \n", exitCode: 1, err: errors.New("exit 1"), wantState: monitoring.StateDegraded, wantHealthy: false},
		{name: "starting nonzero", stdout: "starting\n", exitCode: 1, err: errors.New("exit 1"), wantState: monitoring.StateStarting, wantHealthy: false},
		{name: "stopping nonzero", stdout: "stopping\n", exitCode: 1, err: errors.New("exit 1"), wantState: monitoring.StateStopping, wantHealthy: false},
		{name: "maintenance nonzero", stdout: "maintenance\n", exitCode: 1, err: errors.New("exit 1"), wantState: monitoring.StateMaintenance, wantHealthy: false},
		{name: "initializing nonzero", stdout: "initializing\n", exitCode: 1, err: errors.New("exit 1"), wantState: monitoring.StateInitializing, wantHealthy: false},
		{name: "offline nonzero", stdout: "offline\n", exitCode: 1, err: errors.New("exit 1"), wantState: monitoring.StateOffline, wantHealthy: false},
		{name: "unknown nonzero", stdout: "unknown\n", exitCode: 1, err: errors.New("exit 1"), wantState: monitoring.StateUnknown, wantHealthy: false},
		{name: "unexpected token", stdout: "custom-state\n", exitCode: 1, err: errors.New("exit 1"), wantState: monitoring.StateUnknown, wantHealthy: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mod := monitoring.NewSystemctlModule(func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
				if name == "systemctl" && len(args) > 0 && args[0] == "is-system-running" {
					return []byte(tc.stdout), nil, tc.exitCode, tc.err
				}
				return nil, nil, 0, nil
			})
			sample := mod.Probe(context.Background())
			equal(t, sample.Module, monitoring.SystemctlModuleName)
			equal(t, sample.Key, monitoring.SystemctlAlertKey)
			equal(t, sample.State, tc.wantState)
			if sample.Healthy != tc.wantHealthy {
				t.Fatalf("healthy=%v, want %v", sample.Healthy, tc.wantHealthy)
			}
			equal(t, sample.Error, "")
		})
	}
}

// @satisfies TST-057 DES-120 REQ-080
func TestSystemctlModuleDegradedFailedUnitsAndBestEffort(t *testing.T) {
	t.Run("collects failed unit names when degraded", func(t *testing.T) {
		var sawFailedArgs []string
		mod := monitoring.NewSystemctlModule(func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
			if len(args) > 0 && args[0] == "is-system-running" {
				return []byte("degraded\n"), nil, 1, errors.New("exit 1")
			}
			if len(args) > 0 && args[0] == "--failed" {
				sawFailedArgs = append([]string(nil), args...)
				out := "nginx.service   loaded failed failed Nginx Server\npostgresql.service loaded failed failed PostgreSQL\n"
				return []byte(out), nil, 0, nil
			}
			return nil, nil, 1, errors.New("unexpected")
		})
		sample := mod.Probe(context.Background())
		equal(t, sample.State, monitoring.StateDegraded)
		if sample.Healthy {
			t.Fatal("degraded sample must not be healthy")
		}
		equal(t, strings.Join(sawFailedArgs, " "), "--failed --no-legend --plain --no-pager")
		equal(t, strings.Join(sample.FailedUnits, ","), "nginx.service,postgresql.service")
		contains(t, sample.Detail, "nginx.service", "postgresql.service")
	})

	t.Run("preserves degraded state if --failed query errors", func(t *testing.T) {
		mod := monitoring.NewSystemctlModule(func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
			if len(args) > 0 && args[0] == "is-system-running" {
				return []byte("degraded\n"), nil, 1, errors.New("exit 1")
			}
			return nil, []byte("dbus error"), 1, errors.New("dbus unavailable")
		})
		sample := mod.Probe(context.Background())
		equal(t, sample.State, monitoring.StateDegraded)
		equal(t, sample.Error, "")
		if len(sample.FailedUnits) != 0 {
			t.Fatalf("expected empty failed units on --failed error, got %v", sample.FailedUnits)
		}
	})
}

// @satisfies TST-057 DES-121 REQ-079
func TestSystemctlModuleProbeErrorsAndTimeout(t *testing.T) {
	t.Run("empty stdout records probe error", func(t *testing.T) {
		mod := monitoring.NewSystemctlModule(func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
			return []byte("   \n"), []byte("System has not been booted with systemd"), 1, nil
		})
		sample := mod.Probe(context.Background())
		equal(t, sample.State, monitoring.StateUnknown)
		if sample.Healthy {
			t.Fatal("empty stdout must not be healthy")
		}
		contains(t, sample.Error, "empty stdout", "System has not been booted with systemd")
	})

	t.Run("start failure records probe error", func(t *testing.T) {
		mod := monitoring.NewSystemctlModule(func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
			return nil, nil, -1, exec.ErrNotFound
		})
		sample := mod.Probe(context.Background())
		equal(t, sample.State, monitoring.StateUnknown)
		contains(t, sample.Error, "failed to start")
	})

	t.Run("timeout records probe error", func(t *testing.T) {
		mod := monitoring.NewSystemctlModule(func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
			<-ctx.Done()
			return nil, nil, -1, ctx.Err()
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		sample := mod.Probe(ctx)
		equal(t, sample.State, monitoring.StateUnknown)
		contains(t, sample.Error, "timeout/canceled")
	})
}

type stubModule struct {
	name    string
	enabled bool
	probeFn func(ctx context.Context) monitoring.Sample
}

func (s stubModule) Name() string                      { return s.name }
func (s stubModule) Enabled(_ monitoring.Config) bool  { return s.enabled }
func (s stubModule) Probe(ctx context.Context) monitoring.Sample {
	return s.probeFn(ctx)
}

type captureLogSink struct {
	mu    sync.Mutex
	lines []string
}

func (c *captureLogSink) Info(format string, args ...any)    { c.add("INFO", format, args...) }
func (c *captureLogSink) Warning(format string, args ...any) { c.add("WARNING", format, args...) }
func (c *captureLogSink) Error(format string, args ...any)   { c.add("ERROR", format, args...) }
func (c *captureLogSink) add(level, format string, args ...any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lines = append(c.lines, level+": "+format)
}

// @satisfies TST-057 DES-120 DES-121 DES-125 REQ-074 REQ-079
func TestMonitoringRunnerIsolationPanicAndNonBlockingDrop(t *testing.T) {
	reg := monitoring.NewRegistry()
	reg.Register(stubModule{
		name:    "panicker",
		enabled: true,
		probeFn: func(ctx context.Context) monitoring.Sample {
			panic("boom inside probe")
		},
	})
	reg.Register(stubModule{
		name:    "healthy_mod",
		enabled: true,
		probeFn: func(ctx context.Context) monitoring.Sample {
			return monitoring.Sample{
				Module:  "healthy_mod",
				Key:     "healthy_mod:ok",
				Healthy: true,
				State:   monitoring.StateRunning,
				Detail:  "all good",
			}
		},
	})

	// Bounded channel capacity 1: 2 probes emitted without consumer => 2nd sample drops non-blockingly.
	outCh := make(chan monitoring.Sample, 1)
	logs := &captureLogSink{}
	fixedNow := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	runner := monitoring.NewRunner(monitoring.RunnerOptions{
		Registry: reg,
		Config: monitoring.Config{
			PollInterval:     time.Second,
			SystemctlEnabled: true,
			ProbeTimeout:     200 * time.Millisecond,
		},
		Output: outCh,
		Now:    func() time.Time { return fixedNow },
		Logger: logs,
	})

	runner.RunOnce(context.Background())

	snap := runner.Snapshot()
	if snap.ActiveModules != 2 {
		t.Fatalf("expected 2 active modules, got %d", snap.ActiveModules)
	}
	if snap.DroppedSamples != 1 {
		t.Fatalf("expected 1 dropped sample on full channel, got %d", snap.DroppedSamples)
	}
	if len(snap.Modules) != 2 {
		t.Fatalf("expected 2 module snapshots, got %d", len(snap.Modules))
	}
	equal(t, snap.Modules[0].Name, "panicker")
	contains(t, snap.Modules[0].LastError, "probe panic: boom inside probe")
	if snap.Modules[0].ErrorCount != 1 {
		t.Fatalf("expected error_count=1 for panicker, got %d", snap.Modules[0].ErrorCount)
	}
	equal(t, snap.Modules[1].Name, "healthy_mod")
	if snap.Modules[1].LastSample == nil || !snap.Modules[1].LastSample.Healthy {
		t.Fatalf("expected sibling healthy_mod to succeed despite panic in panicker: %+v", snap.Modules[1])
	}

	// Verify channel holds first sample without blocking.
	s1 := <-outCh
	equal(t, s1.Module, "panicker")
}
