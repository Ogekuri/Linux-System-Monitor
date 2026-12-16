package tests

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"io/fs"
	"math"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
)

// @satisfies TST-056 TST-075 CTN-018 CTN-019 CTN-021 DES-137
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

type fakeHistoryStore struct {
	mu      sync.Mutex
	batches int
	series  map[string][]monitoring.MetricPoint
}

func newFakeHistoryStore() *fakeHistoryStore {
	return &fakeHistoryStore{
		series: make(map[string][]monitoring.MetricPoint),
	}
}

func (f *fakeHistoryStore) RecordBatch(ts time.Time, metrics map[string]float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.batches++
	sec := ts.UTC().Unix()
	for k, v := range metrics {
		f.series[k] = append(f.series[k], monitoring.MetricPoint{Timestamp: sec, Value: v})
	}
}

func (f *fakeHistoryStore) Query(series string, from, to time.Time) []monitoring.MetricPoint {
	f.mu.Lock()
	defer f.mu.Unlock()
	pts := f.series[series]
	out := make([]monitoring.MetricPoint, 0, len(pts))
	for _, pt := range pts {
		if !from.IsZero() && pt.Timestamp < from.UTC().Unix() {
			continue
		}
		if !to.IsZero() && pt.Timestamp > to.UTC().Unix() {
			continue
		}
		out = append(out, pt)
	}
	return out
}

func (f *fakeHistoryStore) BatchCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.batches
}

// @satisfies TST-075 PRJ-017 DES-137 REQ-108 REQ-109 REQ-110 REQ-111
func TestResourcesModuleProbeClampingBatchAndErrors(t *testing.T) {
	fixedNow := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)

	t.Run("records valid batch with two-decimal rounding and single UTC timestamp", func(t *testing.T) {
		hist := newFakeHistoryStore()
		mod := monitoring.NewResourcesModule(monitoring.ResourcesModuleOptions{
			Sampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
				return monitoring.ResourceReading{
					CPUUsagePercent:   42.346,
					MemoryUsedPercent: 67.894,
					SwapUsedPercent:   12.345,
				}, nil
			},
			History: hist,
			Now:     func() time.Time { return fixedNow },
		})

		equal(t, mod.Name(), monitoring.ResourcesModuleName)
		if !mod.Enabled(monitoring.DefaultConfig()) {
			t.Fatal("expected resources module enabled by default")
		}
		if mod.Interval(monitoring.DefaultConfig()) != 10*time.Second {
			t.Fatalf("expected default 10s interval, got %v", mod.Interval(monitoring.DefaultConfig()))
		}

		sample := mod.Probe(context.Background())
		equal(t, sample.Module, monitoring.ResourcesModuleName)
		equal(t, sample.Key, monitoring.ResourcesSampleKey)
		equal(t, sample.State, monitoring.StateRunning)
		equal(t, sample.Error, "")
		if !sample.Healthy {
			t.Fatal("expected healthy resources sample")
		}
		if !sample.SkipAlerting {
			t.Fatal("expected SkipAlerting=true for telemetry-only resources sample")
		}
		equal(t, sample.Detail, "cpu: 42.35%, memory: 67.89%, swap: 12.35%")
		if sample.Metrics[monitoring.SeriesCPUUsagePercent] != 42.35 {
			t.Fatalf("cpu metric=%v, want 42.35", sample.Metrics[monitoring.SeriesCPUUsagePercent])
		}
		if sample.Metrics[monitoring.SeriesMemoryUsedPercent] != 67.89 {
			t.Fatalf("memory metric=%v, want 67.89", sample.Metrics[monitoring.SeriesMemoryUsedPercent])
		}
		if sample.Metrics[monitoring.SeriesSwapUsedPercent] != 12.35 {
			t.Fatalf("swap metric=%v, want 12.35", sample.Metrics[monitoring.SeriesSwapUsedPercent])
		}

		if hist.BatchCount() != 1 {
			t.Fatalf("expected 1 RecordBatch call, got %d", hist.BatchCount())
		}
		cpuPts := hist.Query(monitoring.SeriesCPUUsagePercent, time.Time{}, time.Time{})
		memPts := hist.Query(monitoring.SeriesMemoryUsedPercent, time.Time{}, time.Time{})
		swapPts := hist.Query(monitoring.SeriesSwapUsedPercent, time.Time{}, time.Time{})
		if len(cpuPts) != 1 || len(memPts) != 1 || len(swapPts) != 1 {
			t.Fatalf("expected 1 point per series, got cpu=%v mem=%v swap=%v", cpuPts, memPts, swapPts)
		}
		if cpuPts[0].Timestamp != fixedNow.Unix() || memPts[0].Timestamp != fixedNow.Unix() || swapPts[0].Timestamp != fixedNow.Unix() {
			t.Fatalf("expected shared UTC timestamp %d, got cpu=%d mem=%d swap=%d", fixedNow.Unix(), cpuPts[0].Timestamp, memPts[0].Timestamp, swapPts[0].Timestamp)
		}
		if cpuPts[0].Value != 42.35 || memPts[0].Value != 67.89 || swapPts[0].Value != 12.35 {
			t.Fatalf("unexpected stored values cpu=%v mem=%v swap=%v", cpuPts[0].Value, memPts[0].Value, swapPts[0].Value)
		}
	})

	t.Run("clamps percentages to [0, 100]", func(t *testing.T) {
		hist := newFakeHistoryStore()
		mod := monitoring.NewResourcesModule(monitoring.ResourcesModuleOptions{
			Sampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
				return monitoring.ResourceReading{
					CPUUsagePercent:   -12.5,
					MemoryUsedPercent: 145.678,
					SwapUsedPercent:   188.999,
				}, nil
			},
			History: hist,
			Now:     func() time.Time { return fixedNow },
		})

		sample := mod.Probe(context.Background())
		if !sample.Healthy {
			t.Fatalf("expected healthy sample after clamping, got error %q", sample.Error)
		}
		if sample.Metrics[monitoring.SeriesCPUUsagePercent] != 0 ||
			sample.Metrics[monitoring.SeriesMemoryUsedPercent] != 100 ||
			sample.Metrics[monitoring.SeriesSwapUsedPercent] != 100 {
			t.Fatalf("expected clamped 0, 100, and 100, got %+v", sample.Metrics)
		}
		if hist.BatchCount() != 1 {
			t.Fatalf("expected 1 batch stored, got %d", hist.BatchCount())
		}

		// Negative swap clamps to 0.0%.
		negMod := monitoring.NewResourcesModule(monitoring.ResourcesModuleOptions{
			Sampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
				return monitoring.ResourceReading{
					CPUUsagePercent:   5.0,
					MemoryUsedPercent: 10.0,
					SwapUsedPercent:   -3.25,
				}, nil
			},
			History: hist,
			Now:     func() time.Time { return fixedNow.Add(time.Second) },
		})
		negSample := negMod.Probe(context.Background())
		if !negSample.Healthy || negSample.Metrics[monitoring.SeriesSwapUsedPercent] != 0 {
			t.Fatalf("expected negative swap clamped to 0, got %+v", negSample)
		}
	})

	t.Run("records probe error without writing history on failure, nil sampler, cancel, or non-finite values", func(t *testing.T) {
		errorCases := []struct {
			name    string
			sampler monitoring.ResourceSampler
			cancel  bool
			wantErr string
		}{
			{
				name:    "nil sampler",
				sampler: nil,
				wantErr: "sampler not configured",
			},
			{
				name: "sampler error",
				sampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
					return monitoring.ResourceReading{}, errors.New("procfs read failed")
				},
				wantErr: "procfs read failed",
			},
			{
				name: "canceled context",
				sampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
					return monitoring.ResourceReading{CPUUsagePercent: 10, MemoryUsedPercent: 20}, nil
				},
				cancel:  true,
				wantErr: "canceled",
			},
			{
				name: "NaN cpu",
				sampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
					return monitoring.ResourceReading{CPUUsagePercent: math.NaN(), MemoryUsedPercent: 20}, nil
				},
				wantErr: "non-finite",
			},
			{
				name: "Inf memory",
				sampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
					return monitoring.ResourceReading{CPUUsagePercent: 20, MemoryUsedPercent: math.Inf(1)}, nil
				},
				wantErr: "non-finite",
			},
			{
				name: "NaN swap",
				sampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
					return monitoring.ResourceReading{CPUUsagePercent: 20, MemoryUsedPercent: 30, SwapUsedPercent: math.NaN()}, nil
				},
				wantErr: "non-finite",
			},
			{
				name: "Inf swap",
				sampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
					return monitoring.ResourceReading{CPUUsagePercent: 20, MemoryUsedPercent: 30, SwapUsedPercent: math.Inf(-1)}, nil
				},
				wantErr: "non-finite",
			},
		}

		for _, tc := range errorCases {
			t.Run(tc.name, func(t *testing.T) {
				hist := newFakeHistoryStore()
				mod := monitoring.NewResourcesModule(monitoring.ResourcesModuleOptions{
					Sampler: tc.sampler,
					History: hist,
					Now:     func() time.Time { return fixedNow },
				})
				ctx := context.Background()
				if tc.cancel {
					var cancel context.CancelFunc
					ctx, cancel = context.WithCancel(ctx)
					cancel()
				}
				sample := mod.Probe(ctx)
				if sample.Healthy {
					t.Fatal("expected unhealthy error sample")
				}
				if !sample.SkipAlerting {
					t.Fatal("expected SkipAlerting=true on resources error sample")
				}
				equal(t, sample.State, monitoring.StateUnknown)
				contains(t, sample.Error, tc.wantErr)
				if hist.BatchCount() != 0 {
					t.Fatalf("expected 0 history writes on error, got %d", hist.BatchCount())
				}
			})
		}
	})
}

// @satisfies TST-075 PRJ-017 DES-137 DES-138 DES-139 REQ-107 REQ-108 REQ-109 REQ-110 REQ-111
func TestMonitoringRunnerAlertingSuppressionAndIndependentScheduling(t *testing.T) {
	hist := newFakeHistoryStore()
	var slowCount atomic.Int32
	var fastCount atomic.Int32
	var tickSec atomic.Int64
	baseTime := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	nowFn := func() time.Time {
		return baseTime.Add(time.Duration(tickSec.Add(1)) * time.Second)
	}

	reg := monitoring.NewRegistry()
	reg.Register(stubModule{
		name:    "slow_alertable",
		enabled: true,
		probeFn: func(ctx context.Context) monitoring.Sample {
			slowCount.Add(1)
			return monitoring.Sample{
				Module:  "slow_alertable",
				Key:     "slow:key",
				Healthy: true,
				State:   monitoring.StateRunning,
				Detail:  "ok",
			}
		},
	})
	reg.Register(monitoring.NewResourcesModule(monitoring.ResourcesModuleOptions{
		Sampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
			n := fastCount.Add(1)
			return monitoring.ResourceReading{
				CPUUsagePercent:   float64(10 + n),
				MemoryUsedPercent: float64(50 + n),
				SwapUsedPercent:   float64(5 + n),
			}, nil
		},
		History: hist,
		Now:     nowFn,
	}))

	outCh := make(chan monitoring.Sample, 32)
	runner := monitoring.NewRunner(monitoring.RunnerOptions{
		Registry: reg,
		Config: monitoring.Config{
			PollInterval:      500 * time.Millisecond,
			SystemctlEnabled:  true,
			ResourcesEnabled:  true,
			ResourcesInterval: 40 * time.Millisecond,
			ProbeTimeout:      200 * time.Millisecond,
		},
		Output:  outCh,
		History: hist,
		Now:     nowFn,
	})

	// Nil-history runner returns empty non-nil slice.
	nilHistRunner := monitoring.NewRunner(monitoring.RunnerOptions{})
	if pts := nilHistRunner.History(monitoring.SeriesCPUUsagePercent, time.Time{}, time.Time{}); pts == nil || len(pts) != 0 {
		t.Fatalf("expected non-nil empty slice when history is nil, got %#v", pts)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		runner.Run(ctx)
	}()

	// Wait until fast resources module has executed at least 4 times while slow module ran only once.
	deadline := time.Now().Add(2 * time.Second)
	for fastCount.Load() < 4 && time.Now().Before(deadline) {
		time.Sleep(15 * time.Millisecond)
	}
	if fastCount.Load() < 4 {
		cancel()
		<-done
		t.Fatalf("expected resources module to tick independently >=4 times, got %d", fastCount.Load())
	}
	if slowCount.Load() != 1 {
		cancel()
		<-done
		t.Fatalf("expected slow module (500ms) to run only once during fast ticks, got %d", slowCount.Load())
	}

	// Verify alerting channel NEVER received any resources sample.
	closeCheck:
	for {
		select {
		case s := <-outCh:
			if s.Module == monitoring.ResourcesModuleName {
				cancel()
				<-done
				t.Fatalf("telemetry-only resources sample leaked into alerting channel: %+v", s)
			}
		default:
			break closeCheck
		}
	}

	// Verify Snapshot and Runner.History expose latest metrics and stored series.
	snap := runner.Snapshot()
	if snap.ResourcesIntervalSec != 1 {
		t.Fatalf("expected ResourcesIntervalSec=1 for sub-second test interval, got %d", snap.ResourcesIntervalSec)
	}
	var foundRes bool
	for _, m := range snap.Modules {
		if m.Name == monitoring.ResourcesModuleName {
			foundRes = true
			if !m.Enabled || m.LastSample == nil || m.LastSample.Metrics == nil {
				t.Fatalf("expected populated resources status snapshot, got %+v", m)
			}
			if _, ok := m.LastSample.Metrics[monitoring.SeriesCPUUsagePercent]; !ok {
				t.Fatalf("missing cpu metric in snapshot: %+v", m.LastSample.Metrics)
			}
			if _, ok := m.LastSample.Metrics[monitoring.SeriesMemoryUsedPercent]; !ok {
				t.Fatalf("missing memory metric in snapshot: %+v", m.LastSample.Metrics)
			}
			if _, ok := m.LastSample.Metrics[monitoring.SeriesSwapUsedPercent]; !ok {
				t.Fatalf("missing swap metric in snapshot: %+v", m.LastSample.Metrics)
			}
		}
	}
	if !foundRes {
		t.Fatalf("resources module missing from snapshot: %+v", snap.Modules)
	}
	if cpuHist := runner.History(monitoring.SeriesCPUUsagePercent, time.Time{}, time.Time{}); len(cpuHist) < 4 {
		t.Fatalf("expected >=4 cpu history points, got %d", len(cpuHist))
	}
	if swapHist := runner.History(monitoring.SeriesSwapUsedPercent, time.Time{}, time.Time{}); len(swapHist) < 4 {
		t.Fatalf("expected >=4 swap history points, got %d", len(swapHist))
	}

	// Live UpdateConfig disables resources module and stops further ticks.
	runner.UpdateConfig(monitoring.Config{
		PollInterval:      500 * time.Millisecond,
		SystemctlEnabled:  true,
		ResourcesEnabled:  false,
		ResourcesInterval: 40 * time.Millisecond,
		ProbeTimeout:      200 * time.Millisecond,
	})
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var disabled bool
		for _, m := range runner.Snapshot().Modules {
			if m.Name == monitoring.ResourcesModuleName && !m.Enabled {
				disabled = true
			}
		}
		if disabled {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	countAfterDisable := fastCount.Load()
	time.Sleep(110 * time.Millisecond)
	if fastCount.Load() != countAfterDisable {
		cancel()
		<-done
		t.Fatalf("expected resources ticks to stop when disabled; before=%d after=%d", countAfterDisable, fastCount.Load())
	}

	// Re-enable live with updated interval and verify probes resume immediately.
	runner.UpdateConfig(monitoring.Config{
		PollInterval:      500 * time.Millisecond,
		SystemctlEnabled:  true,
		ResourcesEnabled:  true,
		ResourcesInterval: 30 * time.Millisecond,
		ProbeTimeout:      200 * time.Millisecond,
	})
	deadline = time.Now().Add(2 * time.Second)
	for fastCount.Load() < countAfterDisable+2 && time.Now().Before(deadline) {
		time.Sleep(15 * time.Millisecond)
	}
	if fastCount.Load() < countAfterDisable+2 {
		cancel()
		<-done
		t.Fatalf("expected resources module to resume ticking after live re-enable; before=%d after=%d", countAfterDisable, fastCount.Load())
	}

	cancel()
	<-done
}
