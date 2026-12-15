package tests

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/updater"
)

// buildLocalTestBinaries compiles real ./cmd/systemmonitor and ./cmd/sysmon binaries into t.TempDir() from local repo sources (zero network) for authentic debug/buildinfo verification.
func buildLocalTestBinaries(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	sysMonBin := filepath.Join(dir, "systemmonitor")
	shortBin := filepath.Join(dir, "sysmon")
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	cmd1 := exec.Command("go", "build", "-o", sysMonBin, "./cmd/systemmonitor")
	cmd1.Dir = repoRoot
	if out, err := cmd1.CombinedOutput(); err != nil {
		t.Fatalf("build systemmonitor: %v: %s", err, string(out))
	}
	cmd2 := exec.Command("go", "build", "-o", shortBin, "./cmd/sysmon")
	cmd2.Dir = repoRoot
	if out, err := cmd2.CombinedOutput(); err != nil {
		t.Fatalf("build sysmon: %v: %s", err, string(out))
	}
	return sysMonBin, shortBin
}

func copyFileBytes(t *testing.T, src, dst string, mode os.FileMode) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, data, mode); err != nil {
		t.Fatal(err)
	}
}

func extractEnvValue(env []string, key string) string {
	prefix := key + "="
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			return strings.TrimPrefix(entry, prefix)
		}
	}
	return ""
}

// @satisfies TST-083 CTN-023 DES-145
func TestUpdaterStdlibOnlyAndNoNewDeps(t *testing.T) {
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

	fset := token.NewFileSet()
	updDir := filepath.Join("..", "src", "updater")
	err := filepath.WalkDir(updDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return walkErr
		}
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", path, parseErr)
		}
		for _, imp := range file.Imports {
			impPath := strings.Trim(imp.Path.Value, `"`)
			if strings.Contains(impPath, ".") {
				t.Fatalf("%s must use Go standard library only; found import %q", path, impPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// @satisfies TST-083 DES-145 REQ-047 REQ-124
func TestUpdaterEscapeModulePathAndVersionComparison(t *testing.T) {
	equal(t, updater.EscapeModulePath("github.com/Ogekuri/Linux-System-Monitor"), "github.com/!ogekuri/!linux-!system-!monitor")
	equal(t, updater.EscapeModulePath("example.com/mod/sub"), "example.com/mod/sub")

	cases := []struct {
		a, b string
		want int
	}{
		{"0.3.1", "0.3.0", 1},
		{"v0.3.1", "0.3.0", 1},
		{"0.3.0", "v0.3.0", 0},
		{"1.2", "1.2.0", 0},
		{"0.3.1rc1", "0.3.0", 1},
		{"0.3.0rc2", "0.3.0", 0},
		{"0.2.9", "0.3.0", -1},
		{"1.0.0", "0.99.99", 1},
		{"alpha", "0.0.0", 0},
	}
	for _, tc := range cases {
		got := updater.CompareVersions(tc.a, tc.b)
		if got != tc.want {
			t.Fatalf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

// @satisfies TST-083 DES-145 REQ-124
func TestUpdaterProxyFetchAndErrors(t *testing.T) {
	var (
		mu       sync.Mutex
		gotPath  string
		gotUA    string
		gotAcc   string
		respCode = http.StatusOK
		respBody = `{"Version":"v0.3.1","Time":"2026-12-15T12:00:00Z"}`
		delay    time.Duration
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotPath = r.URL.Path
		gotUA = r.Header.Get("User-Agent")
		gotAcc = r.Header.Get("Accept")
		code := respCode
		body := respBody
		d := delay
		mu.Unlock()
		if d > 0 {
			select {
			case <-time.After(d):
			case <-r.Context().Done():
				return
			}
		}
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	var runnerCalled atomic.Bool
	u := updater.New(updater.Options{
		Version:      "0.3.0",
		ProxyBaseURL: srv.URL,
		HTTPClient:   srv.Client(),
		HTTPTimeout:  150 * time.Millisecond,
		CommandRunner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
			runnerCalled.Store(true)
			return nil, nil
		},
	})

	ver, err := u.FetchLatestVersion(context.Background())
	if err != nil {
		t.Fatalf("FetchLatestVersion failed: %v", err)
	}
	equal(t, ver, "0.3.1")
	mu.Lock()
	equal(t, gotPath, "/github.com/!ogekuri/!linux-!system-!monitor/@latest")
	equal(t, gotUA, "systemmonitor/0.3.0")
	equal(t, gotAcc, "application/json")
	mu.Unlock()

	// Up-to-date response must NOT invoke installer.
	mu.Lock()
	respBody = `{"Version":"v0.3.0"}`
	mu.Unlock()
	res, err := u.CheckAndUpdate(context.Background())
	if err != nil {
		t.Fatalf("up-to-date CheckAndUpdate failed: %v", err)
	}
	if !res.Checked || res.UpdateFound || res.Updated || runnerCalled.Load() {
		t.Fatalf("expected no-op up-to-date result, got %+v runnerCalled=%v", res, runnerCalled.Load())
	}

	// HTTP 503 error.
	mu.Lock()
	respCode = http.StatusServiceUnavailable
	respBody = "unavailable"
	mu.Unlock()
	if _, err := u.FetchLatestVersion(context.Background()); err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("expected HTTP 503 error, got %v", err)
	}

	// Malformed JSON error.
	mu.Lock()
	respCode = http.StatusOK
	respBody = `{not-json`
	mu.Unlock()
	if _, err := u.FetchLatestVersion(context.Background()); err == nil || !strings.Contains(err.Error(), "invalid JSON") {
		t.Fatalf("expected invalid JSON error, got %v", err)
	}

	// Missing Version field error.
	mu.Lock()
	respBody = `{"Time":"2026-12-15T12:00:00Z"}`
	mu.Unlock()
	if _, err := u.FetchLatestVersion(context.Background()); err == nil || !strings.Contains(err.Error(), "missing Version") {
		t.Fatalf("expected missing Version error, got %v", err)
	}

	// Bounded HTTP timeout.
	mu.Lock()
	respBody = `{"Version":"v0.3.1"}`
	delay = 500 * time.Millisecond
	mu.Unlock()
	if _, err := u.FetchLatestVersion(context.Background()); err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("expected timeout error, got %v", err)
	}
}

// @satisfies TST-083 CTN-009 REQ-125
func TestUpdaterNonLinuxSkipsInstallWithWarning(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Version":"v0.4.0"}`))
	}))
	defer srv.Close()

	logs := &alertingLogCapture{}
	var runnerCalled atomic.Bool
	u := updater.New(updater.Options{
		Version:      "0.3.0",
		ProxyBaseURL: srv.URL,
		HTTPClient:   srv.Client(),
		Platform:     "darwin",
		Logger:       logs,
		CommandRunner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
			runnerCalled.Store(true)
			return nil, nil
		},
	})

	res, err := u.CheckAndUpdate(context.Background())
	if err != nil {
		t.Fatalf("expected non-Linux skip without error, got %v", err)
	}
	if !res.Checked || !res.UpdateFound || !res.Skipped || res.Updated {
		t.Fatalf("unexpected non-Linux skip result: %+v", res)
	}
	if runnerCalled.Load() {
		t.Fatal("CommandRunner must not be invoked on non-Linux platform")
	}
	contains(t, logs.Joined(), "WARNING", "auto-update skipped on darwin")
}

// @satisfies TST-083 DES-145 REQ-126
func TestUpdaterResolveGoBinaryFallbacks(t *testing.T) {
	dir := t.TempDir()
	fakeGo := filepath.Join(dir, "go")
	write(t, fakeGo, "#!/bin/sh\nexit 0\n")
	if err := os.Chmod(fakeGo, 0o755); err != nil {
		t.Fatal(err)
	}

	// 1) PATH hit takes precedence.
	u1 := updater.New(updater.Options{
		LookPath:    func(string) (string, error) { return "/custom/path/go", nil },
		GoFallbacks: []string{fakeGo},
	})
	got, err := u1.ResolveGoBinary()
	if err != nil {
		t.Fatal(err)
	}
	equal(t, got, "/custom/path/go")

	// 2) PATH miss falls back to executable Linux candidate.
	u2 := updater.New(updater.Options{
		LookPath:    func(string) (string, error) { return "", errors.New("not in PATH") },
		GoFallbacks: []string{filepath.Join(dir, "missing"), fakeGo},
	})
	got, err = u2.ResolveGoBinary()
	if err != nil {
		t.Fatal(err)
	}
	equal(t, got, fakeGo)

	// 3) Missing everywhere returns descriptive error.
	u3 := updater.New(updater.Options{
		LookPath:    func(string) (string, error) { return "", errors.New("not in PATH") },
		GoFallbacks: []string{filepath.Join(dir, "missing")},
	})
	if _, err := u3.ResolveGoBinary(); err == nil {
		t.Fatal("expected error when go binary is unavailable")
	}
}

// @satisfies TST-083 DES-145 DES-147 REQ-125 REQ-126 REQ-127 REQ-128 REQ-129
func TestUpdaterStagingBuildInfoAtomicReplacementAndFailures(t *testing.T) {
	realSysMon, realShort := buildLocalTestBinaries(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Version":"v0.3.1"}`))
	}))
	defer srv.Close()

	// Part A: Successful atomic replacement via symlinked executable path.
	binDir := t.TempDir()
	targetSysMon := filepath.Join(binDir, "systemmonitor")
	targetShort := filepath.Join(binDir, "sysmon")
	write(t, targetSysMon, "old-systemmonitor-binary")
	write(t, targetShort, "old-sysmon-binary")
	if err := os.Chmod(targetSysMon, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(targetShort, 0o755); err != nil {
		t.Fatal(err)
	}
	oldStat, err := os.Stat(targetSysMon)
	if err != nil {
		t.Fatal(err)
	}
	oldIno := oldStat.Sys().(*syscall.Stat_t).Ino

	symlinkDir := t.TempDir()
	symlinkExec := filepath.Join(symlinkDir, "systemmonitor-link")
	if err := os.Symlink(targetSysMon, symlinkExec); err != nil {
		t.Fatal(err)
	}

	var capturedGoBin string
	var capturedArgs []string
	var capturedStageDir string
	var capturedProxy string
	u := updater.New(updater.Options{
		Version:      "0.3.0",
		ProxyBaseURL: srv.URL,
		HTTPClient:   srv.Client(),
		Platform:     "linux",
		ExecutablePath: func() (string, error) {
			return symlinkExec, nil
		},
		LookPath: func(string) (string, error) { return "/usr/local/go/bin/go", nil },
		CommandRunner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
			capturedGoBin = goBin
			capturedArgs = append([]string(nil), args...)
			capturedProxy = extractEnvValue(env, "GOPROXY")
			capturedStageDir = extractEnvValue(env, "GOBIN")
			copyFileBytes(t, realSysMon, filepath.Join(capturedStageDir, "systemmonitor"), 0o755)
			copyFileBytes(t, realShort, filepath.Join(capturedStageDir, "sysmon"), 0o755)
			return []byte("ok"), nil
		},
	})

	res, err := u.CheckAndUpdate(context.Background())
	if err != nil {
		t.Fatalf("CheckAndUpdate failed: %v", err)
	}
	if !res.Checked || !res.UpdateFound || !res.Updated || res.LatestVersion != "0.3.1" || res.TargetDir != binDir {
		t.Fatalf("unexpected successful update result: %+v", res)
	}
	equal(t, capturedGoBin, "/usr/local/go/bin/go")
	equal(t, capturedProxy, srv.URL)
	wantArgs := []string{
		"install",
		"github.com/Ogekuri/Linux-System-Monitor/cmd/systemmonitor@v0.3.1",
		"github.com/Ogekuri/Linux-System-Monitor/cmd/sysmon@v0.3.1",
	}
	if !slices.Equal(capturedArgs, wantArgs) {
		t.Fatalf("unexpected go install args: got %v, want %v", capturedArgs, wantArgs)
	}
	// Staging directory must always be cleaned up.
	if _, statErr := os.Stat(capturedStageDir); !os.IsNotExist(statErr) {
		t.Fatalf("expected staging directory %s to be removed, err=%v", capturedStageDir, statErr)
	}
	// Target binaries must be atomically replaced (new inode, 0755 perms, exact new content).
	newStat, err := os.Stat(targetSysMon)
	if err != nil {
		t.Fatal(err)
	}
	newIno := newStat.Sys().(*syscall.Stat_t).Ino
	if newIno == oldIno {
		t.Fatal("expected atomic rename to replace inode rather than overwriting in-place")
	}
	if newStat.Mode().Perm() != 0o755 {
		t.Fatalf("expected 0755 permissions on replaced systemmonitor, got %o", newStat.Mode().Perm())
	}
	shortStat, err := os.Stat(targetShort)
	if err != nil {
		t.Fatal(err)
	}
	if shortStat.Mode().Perm() != 0o755 || shortStat.Size() == 0 {
		t.Fatalf("expected valid 0755 replaced sysmon binary, got mode=%o size=%d", shortStat.Mode().Perm(), shortStat.Size())
	}

	// Part B: Failure cases MUST preserve existing binaries untouched and clean staging dir.
	selfTestBin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	failureCases := []struct {
		name   string
		runner updater.CommandRunner
		errSub string
	}{
		{
			name: "go install nonzero failure",
			runner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
				return []byte("compile error"), errors.New("exit status 1")
			},
			errSub: "go install failed",
		},
		{
			name: "missing sysmon binary",
			runner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
				stage := extractEnvValue(env, "GOBIN")
				copyFileBytes(t, realSysMon, filepath.Join(stage, "systemmonitor"), 0o755)
				return nil, nil
			},
			errSub: "staged binary missing",
		},
		{
			name: "empty staged binary",
			runner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
				stage := extractEnvValue(env, "GOBIN")
				write(t, filepath.Join(stage, "systemmonitor"), "")
				copyFileBytes(t, realShort, filepath.Join(stage, "sysmon"), 0o755)
				return nil, nil
			},
			errSub: "invalid or empty",
		},
		{
			name: "non-go corrupt staged binary",
			runner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
				stage := extractEnvValue(env, "GOBIN")
				write(t, filepath.Join(stage, "systemmonitor"), "not an elf binary")
				copyFileBytes(t, realShort, filepath.Join(stage, "sysmon"), 0o755)
				return nil, nil
			},
			errSub: "buildinfo verification failed",
		},
		{
			name: "wrong buildinfo package path",
			runner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
				stage := extractEnvValue(env, "GOBIN")
				// Place test binary (wrong module package path) as systemmonitor.
				copyFileBytes(t, selfTestBin, filepath.Join(stage, "systemmonitor"), 0o755)
				copyFileBytes(t, realShort, filepath.Join(stage, "sysmon"), 0o755)
				return nil, nil
			},
			errSub: "package mismatch",
		},
		{
			name: "swapped systemmonitor and sysmon",
			runner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
				stage := extractEnvValue(env, "GOBIN")
				copyFileBytes(t, realShort, filepath.Join(stage, "systemmonitor"), 0o755)
				copyFileBytes(t, realSysMon, filepath.Join(stage, "sysmon"), 0o755)
				return nil, nil
			},
			errSub: "package mismatch",
		},
	}

	for _, fc := range failureCases {
		t.Run(fc.name, func(t *testing.T) {
			fDir := t.TempDir()
			origA := filepath.Join(fDir, "systemmonitor")
			origB := filepath.Join(fDir, "sysmon")
			write(t, origA, "preserve-a")
			write(t, origB, "preserve-b")
			var stageSeen string
			fu := updater.New(updater.Options{
				Version:        "0.3.0",
				ProxyBaseURL:   srv.URL,
				HTTPClient:     srv.Client(),
				Platform:       "linux",
				ExecutablePath: func() (string, error) { return origA, nil },
				LookPath:       func(string) (string, error) { return "/usr/bin/go", nil },
				CommandRunner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
					stageSeen = extractEnvValue(env, "GOBIN")
					return fc.runner(ctx, goBin, args, env)
				},
			})
			fRes, fErr := fu.CheckAndUpdate(context.Background())
			if fErr == nil || !strings.Contains(fErr.Error(), fc.errSub) {
				t.Fatalf("expected error containing %q, got res=%+v err=%v", fc.errSub, fRes, fErr)
			}
			if fRes.Updated {
				t.Fatalf("expected Updated=false on failure, got %+v", fRes)
			}
			equal(t, read(t, origA), "preserve-a")
			equal(t, read(t, origB), "preserve-b")
			if stageSeen != "" {
				if _, statErr := os.Stat(stageSeen); !os.IsNotExist(statErr) {
					t.Fatalf("staging dir %s leaked after failure", stageSeen)
				}
			}
		})
	}

	// Part C: Unwritable target directory fails BEFORE invoking go install (unless running as root).
	if os.Geteuid() != 0 {
		roDir := t.TempDir()
		roExec := filepath.Join(roDir, "systemmonitor")
		write(t, roExec, "readonly-orig")
		if err := os.Chmod(roDir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(roDir, 0o755) })

		var roRunnerCalled atomic.Bool
		roUpd := updater.New(updater.Options{
			Version:        "0.3.0",
			ProxyBaseURL:   srv.URL,
			HTTPClient:     srv.Client(),
			Platform:       "linux",
			ExecutablePath: func() (string, error) { return roExec, nil },
			LookPath:       func(string) (string, error) { return "/usr/bin/go", nil },
			CommandRunner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
				roRunnerCalled.Store(true)
				return nil, nil
			},
		})
		if _, err := roUpd.CheckAndUpdate(context.Background()); err == nil || !strings.Contains(err.Error(), "not writable") {
			t.Fatalf("expected not writable error, got %v", err)
		}
		if roRunnerCalled.Load() {
			t.Fatal("CommandRunner must not run when target binary directory is not writable")
		}
	}

	// Part D: Concurrency guard and context cancellation during go install.
	cDir := t.TempDir()
	cExec := filepath.Join(cDir, "systemmonitor")
	write(t, cExec, "orig-cancel")
	inRunner := make(chan struct{})
	releaseRunner := make(chan struct{})
	var stageCancel string
	cu := updater.New(updater.Options{
		Version:        "0.3.0",
		ProxyBaseURL:   srv.URL,
		HTTPClient:     srv.Client(),
		Platform:       "linux",
		ExecutablePath: func() (string, error) { return cExec, nil },
		LookPath:       func(string) (string, error) { return "/usr/bin/go", nil },
		CommandRunner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
			stageCancel = extractEnvValue(env, "GOBIN")
			close(inRunner)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-releaseRunner:
				return nil, nil
			}
		},
	})

	runCtx, cancelRun := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		_, runErr := cu.CheckAndUpdate(runCtx)
		errCh <- runErr
	}()
	<-inRunner

	// Concurrent second call must be skipped immediately without running a second build.
	dupRes, dupErr := cu.CheckAndUpdate(context.Background())
	if dupErr != nil || !dupRes.Skipped || dupRes.SkipReason != "update already in progress" {
		t.Fatalf("expected concurrent update skip, got res=%+v err=%v", dupRes, dupErr)
	}

	// Cancel first call and confirm prompt abort, cleanup, and preserved binary.
	cancelRun()
	select {
	case cErr := <-errCh:
		if cErr == nil || !strings.Contains(cErr.Error(), "canceled") {
			t.Fatalf("expected canceled error, got %v", cErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for canceled CheckAndUpdate")
	}
	close(releaseRunner)
	equal(t, read(t, cExec), "orig-cancel")
	if _, statErr := os.Stat(stageCancel); !os.IsNotExist(statErr) {
		t.Fatalf("expected staging dir %s removed after cancellation", stageCancel)
	}
}

// @satisfies TST-083 DES-146 REQ-124 REQ-128 REQ-129
func TestUpdaterPeriodicRunWaitsIntervalRecoversErrorsAndReloadsLive(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"Version":"v0.3.0"}`))
	}))
	defer srv.Close()

	logs := &alertingLogCapture{}
	u := updater.New(updater.Options{
		Version:               "0.3.0",
		Config:                updater.Config{Enabled: false, CheckInterval: 300 * time.Second},
		CheckIntervalOverride: 25 * time.Millisecond,
		ProxyBaseURL:          srv.URL,
		HTTPClient:            srv.Client(),
		Logger:                logs,
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		u.Run(ctx, nil)
	}()

	// While disabled, zero HTTP requests occur.
	time.Sleep(80 * time.Millisecond)
	if hits.Load() != 0 {
		t.Fatalf("expected 0 proxy requests while disabled, got %d", hits.Load())
	}

	// Enable live via UpdateConfig; verify loop retries after first 503 error without exiting.
	u.UpdateConfig(updater.Config{Enabled: true, CheckInterval: 120 * time.Second})
	waitUntil(t, 2*time.Second, func() bool {
		return hits.Load() >= 2
	}, "updater recovery after transient 503 error")

	equal(t, u.Config().CheckInterval.String(), (120 * time.Second).String())
	contains(t, logs.Joined(), "ERROR", "service remains running")

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Updater.Run to stop")
	}
}
