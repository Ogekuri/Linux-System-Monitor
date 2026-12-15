package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/service"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func syntheticProc(t *testing.T) string {
	t.Helper()
	proc := t.TempDir()
	write(t, filepath.Join(proc, "loadavg"), "0.10 0.20 0.30 1/100 123\n")
	write(t, filepath.Join(proc, "stat"), "cpu  100 0 50 850 0 0 0 0 0 0\n")
	write(t, filepath.Join(proc, "meminfo"), "MemTotal:       8192000 kB\nMemFree:        4096000 kB\nMemAvailable:   6144000 kB\nSwapTotal:      1024000 kB\nSwapFree:       1024000 kB\n")
	write(t, filepath.Join(proc, "uptime"), "500.00 1000.00\n")
	return proc
}

func waitUntil(t *testing.T, timeout time.Duration, cond func() bool, desc string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", desc)
}

// @satisfies TST-045 DES-110 REQ-062
func TestPIDFileLockStaleOverwriteAndSameFileRelease(t *testing.T) {
	dir := t.TempDir()
	pidPath := filepath.Join(dir, "run", "systemmonitor.pid")

	// Stale unlocked PID file must be overwritten cleanly.
	write(t, pidPath, "999999\n")
	pf, err := service.AcquirePIDFile(pidPath, 4242)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, strings.TrimSpace(read(t, pidPath)), "4242")

	// Concurrent second lock on same path must fail.
	if _, err := service.AcquirePIDFile(pidPath, 4343); err == nil || !strings.Contains(err.Error(), "already locked") {
		t.Fatalf("expected lock conflict error, got %v", err)
	}

	// Release removes the file when inode matches.
	if err := pf.Release(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pidPath); !os.IsNotExist(err) {
		t.Fatalf("expected PID file to be removed, err=%v", err)
	}

	// Verify os.SameFile safety: if path was replaced by another file, Release must not delete the replacement.
	pf2, err := service.AcquirePIDFile(pidPath, 5151)
	if err != nil {
		t.Fatal(err)
	}
	replacement := pidPath + ".new"
	write(t, replacement, "other\n")
	if err := os.Rename(replacement, pidPath); err != nil {
		t.Fatal(err)
	}
	if err := pf2.Release(); err != nil {
		t.Fatal(err)
	}
	equal(t, read(t, pidPath), "other\n")
}

// @satisfies TST-046 DES-111 REQ-063
func TestSyslogLoggerAndFallback(t *testing.T) {
	for _, fac := range []string{"daemon", "user", "local0", "local7"} {
		if _, err := service.ParseFacility(fac); err != nil {
			t.Fatalf("ParseFacility(%q) failed: %v", fac, err)
		}
	}
	if _, err := service.ParseFacility("invalid"); err == nil {
		t.Fatal("expected error for invalid facility")
	}

	var buf bytes.Buffer
	l := service.NewLogger(false, "sysmon-test", "daemon", &buf)
	if l.UsingSyslog() {
		t.Fatal("expected disabled syslog logger to use fallback")
	}
	l.Info("started pid=%d", 100)
	l.Warning("warn check")
	l.Error("err check")
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	contains(t, buf.String(), "[sysmon-test] INFO started pid=100", "[sysmon-test] WARNING warn check", "[sysmon-test] ERROR err check")

	// Invalid facility with syslog enabled falls back gracefully without crashing.
	var buf2 bytes.Buffer
	l2 := service.NewLogger(true, "sysmon-test", "bogus", &buf2)
	l2.Info("fallback alive")
	_ = l2.Close()
	contains(t, buf2.String(), "falling back", "fallback alive")
}

// @satisfies TST-048 TST-049 TST-050 TST-051 DES-112 DES-119 REQ-060 REQ-061 REQ-064 REQ-065 REQ-066 REQ-067
func TestSupervisorLifecycleSignalsAndPanicRecovery(t *testing.T) {
	// Verify bind conflict rejection before startup.
	badCfg := service.DefaultConfig(t.TempDir(), "")
	badCfg.HTTPHost = "127.0.0.1"
	badCfg.HTTPPort = 9090
	badCfg.RESTHost = "127.0.0.1"
	badCfg.RESTPort = 9090
	var badErr bytes.Buffer
	if code := service.NewSupervisor(service.Options{Config: badCfg, Stderr: &badErr}).Run(); code != service.ExitError {
		t.Fatalf("expected ExitError for bind conflict, got %d", code)
	}
	contains(t, badErr.String(), "same address")

	// Full lifecycle test: startup -> HTTP/REST check -> SIGHUP invalid -> SIGHUP valid -> SIGUSR1 soft restart -> SIGTERM graceful stop.
	proc := syntheticProc(t)
	pidPath := filepath.Join(t.TempDir(), "systemmonitor.pid")
	baseCfg := service.Config{
		PIDFile:         pidPath,
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 5 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		RESTHost:        "127.0.0.1",
		RESTPort:        0,
		CORSOrigin:      "",
	}

	var cfgMu sync.Mutex
	reloadCfg := baseCfg
	var reloadErr error

	sigCh := make(chan os.Signal, 8)
	ready := make(chan *service.Supervisor, 1)
	var logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Version:  "0.2.0",
		Config:   baseCfg,
		ProcRoot: proc,
		Stderr:   &logBuf,
		Signals:  sigCh,
		LoadConfig: func() (service.Config, error) {
			cfgMu.Lock()
			defer cfgMu.Unlock()
			return reloadCfg, reloadErr
		},
		OnReady: func(s *service.Supervisor) {
			ready <- s
		},
	})

	exitCh := make(chan int, 1)
	go func() {
		exitCh <- sup.Run()
	}()

	s := <-ready

	// Verify PID file exists and holds current PID.
	equal(t, strings.TrimSpace(read(t, pidPath)), strconv.Itoa(os.Getpid()))

	// Verify all 4 workers are in expected states.
	threads := s.Threads()
	if len(threads) != 4 {
		t.Fatalf("expected 4 workers, got %d", len(threads))
	}
	wantStates := map[string]string{
		service.WorkerHTTP:        service.StateRunning,
		service.WorkerREST:        service.StateRunning,
		service.WorkerDataCapture: service.StateStandby,
		service.WorkerAlerting:    service.StateStandby,
	}
	for _, th := range threads {
		equal(t, th.State, wantStates[th.ID])
	}

	// Verify live HTTP /config.json and REST /api/v1/status endpoints.
	httpResp, err := http.Get("http://" + s.HTTPAddress() + "/config.json")
	if err != nil {
		t.Fatal(err)
	}
	var uiCfg struct {
		RestBaseURL string `json:"restBaseUrl"`
	}
	if err := json.NewDecoder(httpResp.Body).Decode(&uiCfg); err != nil {
		t.Fatal(err)
	}
	_ = httpResp.Body.Close()
	equal(t, uiCfg.RestBaseURL, "http://"+s.RESTAddress())

	restResp, err := http.Get(uiCfg.RestBaseURL + "/api/v1/status")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, restResp.Header.Get("Access-Control-Allow-Origin"), "http://"+s.HTTPAddress())
	_ = restResp.Body.Close()

	// SIGHUP with invalid config keeps active config intact and records error.
	cfgMu.Lock()
	reloadErr = errors.New("synthetic invalid json")
	cfgMu.Unlock()
	sigCh <- syscall.SIGHUP
	waitUntil(t, 2*time.Second, func() bool {
		return strings.Contains(s.AppStatus().LastReloadError, "synthetic invalid json")
	}, "invalid SIGHUP error recording")
	if s.AppStatus().ReloadCount != 0 {
		t.Fatalf("expected ReloadCount 0 after failed SIGHUP, got %d", s.AppStatus().ReloadCount)
	}

	// SIGHUP with valid config updates CORS origin and HTTP bind port, restarting http-server cleanly.
	newHTTPPort := freePort(t)
	cfgMu.Lock()
	reloadErr = nil
	reloadCfg = baseCfg
	reloadCfg.HTTPPort = newHTTPPort
	reloadCfg.CORSOrigin = "http://reloaded.local:8080"
	cfgMu.Unlock()
	sigCh <- syscall.SIGHUP
	wantHTTPAddr := "127.0.0.1:" + strconv.Itoa(newHTTPPort)
	waitUntil(t, 3*time.Second, func() bool {
		return s.AppStatus().ReloadCount == 1 && s.CORSOrigin() == "http://reloaded.local:8080" && s.HTTPAddress() == wantHTTPAddr
	}, "valid SIGHUP reload and HTTP rebind")
	equal(t, s.AppStatus().LastReloadError, "")

	// SIGUSR1 soft restart restarts all 4 workers under the same PID and increments counters.
	sigCh <- syscall.SIGUSR1
	waitUntil(t, 3*time.Second, func() bool {
		if s.AppStatus().SoftRestartCount != 1 {
			return false
		}
		for _, th := range s.Threads() {
			if th.Restarts < 1 || th.State != wantStates[th.ID] {
				return false
			}
		}
		return true
	}, "SIGUSR1 soft restart completion")
	equal(t, strings.TrimSpace(read(t, pidPath)), strconv.Itoa(os.Getpid()))

	// SIGTERM graceful stop exits 0 and removes PID file.
	sigCh <- syscall.SIGTERM
	select {
	case code := <-exitCh:
		if code != service.ExitOK {
			t.Fatalf("expected ExitOK (0), got %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for SIGTERM exit")
	}
	if _, err := os.Stat(pidPath); !os.IsNotExist(err) {
		t.Fatalf("expected PID file removed after SIGTERM")
	}
}

// @satisfies TST-048 TST-051 DES-112 REQ-060 REQ-067
func TestSupervisorHardRestartAndWorkerPanicRecovery(t *testing.T) {
	proc := syntheticProc(t)
	pidPath := filepath.Join(t.TempDir(), "hard.pid")
	cfg := service.Config{
		PIDFile:         pidPath,
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 5 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		RESTHost:        "127.0.0.1",
		RESTPort:        0,
	}

	sigCh := make(chan os.Signal, 4)
	ready := make(chan *service.Supervisor, 1)
	var logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Version:  "0.2.0",
		Config:   cfg,
		ProcRoot: proc,
		Stderr:   &logBuf,
		Signals:  sigCh,
		WorkerHooks: map[string]func(context.Context) error{
			service.WorkerAlerting: func(ctx context.Context) error {
				panic("simulated alerting boom")
			},
		},
		OnReady: func(s *service.Supervisor) {
			ready <- s
		},
	})

	exitCh := make(chan int, 1)
	go func() {
		exitCh <- sup.Run()
	}()

	s := <-ready

	// Verify panic in alerting worker is recovered without crashing supervisor.
	waitUntil(t, 2*time.Second, func() bool {
		for _, th := range s.Threads() {
			if th.ID == service.WorkerAlerting {
				return th.State == service.StateError && strings.Contains(th.LastError, "simulated alerting boom")
			}
		}
		return false
	}, "worker panic recovery")

	// SIGUSR2 must perform hard restart (exit 75) and remove PID file.
	sigCh <- syscall.SIGUSR2
	select {
	case code := <-exitCh:
		if code != service.ExitHardRestart {
			t.Fatalf("expected ExitHardRestart (75), got %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for SIGUSR2 exit")
	}
	if _, err := os.Stat(pidPath); !os.IsNotExist(err) {
		t.Fatalf("expected PID file removed after SIGUSR2")
	}
}
