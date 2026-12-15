package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/alerting"
	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
	"github.com/Ogekuri/Linux-System-Monitor/src/service"
	"github.com/Ogekuri/Linux-System-Monitor/src/storage"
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

// @satisfies TST-048 TST-049 TST-050 TST-051 TST-052 DES-112 DES-119 REQ-056 REQ-059 REQ-060 REQ-061 REQ-064 REQ-065 REQ-066 REQ-067 REQ-068 REQ-069
func TestSupervisorLifecycleSignalsAndPanicRecovery(t *testing.T) {
	// Verify invalid single-listener configuration rejection before startup (stdout must stay empty).
	badCfg := service.DefaultConfig(t.TempDir(), "")
	badCfg.HTTPHost = ""
	var badOut, badErr bytes.Buffer
	if code := service.NewSupervisor(service.Options{Config: badCfg, Stdout: &badOut, Stderr: &badErr}).Run(); code != service.ExitError {
		t.Fatalf("expected ExitError for empty listen host, got %d", code)
	}
	equal(t, badOut.String(), "")
	contains(t, badErr.String(), "http_server:host must not be empty")

	badPortCfg := service.DefaultConfig(t.TempDir(), "")
	badPortCfg.HTTPPort = 70000
	var badPortOut, badPortErr bytes.Buffer
	if code := service.NewSupervisor(service.Options{Config: badPortCfg, Stdout: &badPortOut, Stderr: &badPortErr}).Run(); code != service.ExitError {
		t.Fatalf("expected ExitError for out-of-range port, got %d", code)
	}
	equal(t, badPortOut.String(), "")
	contains(t, badPortErr.String(), "http_server:port out of range")

	// Full lifecycle test on ONE ephemeral loopback port:
	// startup -> HTTP+REST on single port -> SIGHUP invalid -> SIGHUP valid rebind -> SIGHUP bind-failure rollback -> SIGUSR1 soft restart -> SIGTERM graceful stop.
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
		CORSOrigin:      "",
	}

	var cfgMu sync.Mutex
	reloadCfg := baseCfg
	var reloadErr error

	sigCh := make(chan os.Signal, 8)
	ready := make(chan *service.Supervisor, 1)
	var outBuf syncBuffer
	var logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Version:  "0.2.0",
		Config:   baseCfg,
		ProcRoot: proc,
		Stdout:   &outBuf,
		Stderr:   &logBuf,
		Signals:  sigCh,
		CommandRunner: func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
			return []byte("running\n"), nil, 0, nil
		},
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

	// Verify single bound address is shared across ListenAddress, HTTPAddress, and RESTAddress.
	initialAddr := s.ListenAddress()
	if initialAddr == "" {
		t.Fatal("expected non-empty ListenAddress")
	}
	equal(t, s.HTTPAddress(), initialAddr)
	equal(t, s.RESTAddress(), initialAddr)
	contains(t, outBuf.String(), "System Monitor listening on http://"+initialAddr)

	// Verify all 4 workers are in expected states.
	threads := s.Threads()
	if len(threads) != 4 {
		t.Fatalf("expected 4 workers, got %d", len(threads))
	}
	wantStates := map[string]string{
		service.WorkerHTTP:       service.StateRunning,
		service.WorkerREST:       service.StateRunning,
		service.WorkerMonitoring: service.StateRunning,
		service.WorkerAlerting:   service.StateRunning,
	}
	for _, th := range threads {
		equal(t, th.State, wantStates[th.ID])
		if !th.Implemented {
			t.Fatalf("expected worker %s to report Implemented=true", th.ID)
		}
		if th.ID == service.WorkerMonitoring {
			equal(t, th.Name, "Monitoring")
		}
	}

	client := &http.Client{Timeout: 3 * time.Second}

	// Verify BOTH embedded HTTP UI and REST API respond through the SAME single TCP port.
	httpResp, err := client.Get("http://" + initialAddr + "/config.json")
	if err != nil {
		t.Fatal(err)
	}
	if httpResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /config.json returned %d", httpResp.StatusCode)
	}
	var uiCfg struct {
		RestBaseURL       string `json:"restBaseUrl"`
		RefreshIntervalMs int    `json:"refreshIntervalMs"`
	}
	if err := json.NewDecoder(httpResp.Body).Decode(&uiCfg); err != nil {
		t.Fatal(err)
	}
	_ = httpResp.Body.Close()
	equal(t, uiCfg.RestBaseURL, "")
	if uiCfg.RefreshIntervalMs <= 0 {
		t.Fatalf("expected positive refreshIntervalMs, got %d", uiCfg.RefreshIntervalMs)
	}

	// Verify same-origin relative REST path resolves against the active listener regardless of Host header
	// (covers 127.0.0.1, localhost, reverse-proxy/HTTPS, port-forwarding, and wildcard binds).
	restReq, err := http.NewRequest(http.MethodGet, "http://"+initialAddr+uiCfg.RestBaseURL+"/api/v1/status", nil)
	if err != nil {
		t.Fatal(err)
	}
	restReq.Host = "localhost:18080"
	restResp, err := client.Do(restReq)
	if err != nil {
		t.Fatal(err)
	}
	if restResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/status returned %d", restResp.StatusCode)
	}
	equal(t, restResp.Header.Get("Access-Control-Allow-Origin"), "http://"+initialAddr)
	var statusPayload struct {
		Application struct {
			ListenAddress string `json:"listen_address"`
			HTTPAddress   string `json:"http_address"`
			RESTAddress   string `json:"rest_address"`
		} `json:"application"`
	}
	if err := json.NewDecoder(restResp.Body).Decode(&statusPayload); err != nil {
		t.Fatal(err)
	}
	_ = restResp.Body.Close()
	equal(t, statusPayload.Application.ListenAddress, initialAddr)
	equal(t, statusPayload.Application.HTTPAddress, initialAddr)
	equal(t, statusPayload.Application.RESTAddress, initialAddr)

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
	equal(t, s.ListenAddress(), initialAddr)

	// SIGHUP with valid config updates CORS origin and rebinds the single shared listener to a new port.
	newPort := freePort(t)
	cfgMu.Lock()
	reloadErr = nil
	reloadCfg = baseCfg
	reloadCfg.HTTPPort = newPort
	reloadCfg.CORSOrigin = "http://reloaded.local:8080"
	cfgMu.Unlock()
	sigCh <- syscall.SIGHUP
	wantAddr := "127.0.0.1:" + strconv.Itoa(newPort)
	waitUntil(t, 3*time.Second, func() bool {
		return s.AppStatus().ReloadCount == 1 &&
			s.CORSOrigin() == "http://reloaded.local:8080" &&
			s.ListenAddress() == wantAddr &&
			strings.Contains(outBuf.String(), "System Monitor listening on http://"+wantAddr)
	}, "valid SIGHUP reload and single-listener rebind")
	equal(t, s.AppStatus().LastReloadError, "")
	equal(t, s.HTTPAddress(), wantAddr)
	equal(t, s.RESTAddress(), wantAddr)
	contains(t, outBuf.String(), "System Monitor listening on http://"+wantAddr)

	// Verify both HTTP UI and REST API serve on the rebound single port.
	reboundCfgResp, err := client.Get("http://" + wantAddr + "/config.json")
	if err != nil {
		t.Fatal(err)
	}
	var reboundUICfg struct {
		RestBaseURL       string `json:"restBaseUrl"`
		RefreshIntervalMs int    `json:"refreshIntervalMs"`
	}
	if err := json.NewDecoder(reboundCfgResp.Body).Decode(&reboundUICfg); err != nil {
		t.Fatal(err)
	}
	_ = reboundCfgResp.Body.Close()
	equal(t, reboundUICfg.RestBaseURL, "")
	if reboundUICfg.RefreshIntervalMs <= 0 {
		t.Fatalf("expected positive refreshIntervalMs on rebound listener, got %d", reboundUICfg.RefreshIntervalMs)
	}

	reboundRestResp, err := client.Get("http://" + wantAddr + reboundUICfg.RestBaseURL + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	if reboundRestResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/health on rebound port returned %d", reboundRestResp.StatusCode)
	}
	equal(t, reboundRestResp.Header.Get("Access-Control-Allow-Origin"), "http://reloaded.local:8080")
	_ = reboundRestResp.Body.Close()

	// SIGHUP bind-failure rollback: occupy a port and try to rebind to it; active listener must survive unchanged.
	occupiedLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = occupiedLn.Close() }()
	occupiedPort := occupiedLn.Addr().(*net.TCPAddr).Port

	cfgMu.Lock()
	reloadErr = nil
	reloadCfg = baseCfg
	reloadCfg.HTTPPort = occupiedPort
	reloadCfg.CORSOrigin = "http://should-rollback.local"
	cfgMu.Unlock()
	sigCh <- syscall.SIGHUP
	waitUntil(t, 3*time.Second, func() bool {
		return s.AppStatus().LastReloadError != ""
	}, "SIGHUP bind-failure rollback error recording")
	equal(t, s.ListenAddress(), wantAddr)
	equal(t, s.CORSOrigin(), "http://reloaded.local:8080")
	if s.AppStatus().ReloadCount != 1 {
		t.Fatalf("expected ReloadCount 1 after bind-failure rollback, got %d", s.AppStatus().ReloadCount)
	}

	// Verify active listener kept serving both HTTP and REST after rollback.
	stillAlive, err := client.Get("http://" + wantAddr + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	if stillAlive.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on active listener after rollback, got %d", stillAlive.StatusCode)
	}
	_ = stillAlive.Body.Close()

	// Restore valid reloadCfg for SIGUSR1 soft restart.
	cfgMu.Lock()
	reloadErr = nil
	reloadCfg = baseCfg
	reloadCfg.HTTPPort = newPort
	reloadCfg.CORSOrigin = "http://reloaded.local:8080"
	cfgMu.Unlock()

	// SIGUSR1 soft restart restarts entry point and all 4 workers under the same PID and increments counters.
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

	afterRestartResp, err := client.Get("http://" + s.ListenAddress() + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	if afterRestartResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after SIGUSR1 soft restart, got %d", afterRestartResp.StatusCode)
	}
	_ = afterRestartResp.Body.Close()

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

// @satisfies TST-048 DES-112 DES-119 REQ-061 REQ-068 REQ-069
func TestSupervisorWorkerIsolation503AndPanicRecovery(t *testing.T) {
	t.Run("rest-server panic yields 503 for /api while http-server keeps serving UI", func(t *testing.T) {
		proc := syntheticProc(t)
		pidPath := filepath.Join(t.TempDir(), "iso-rest.pid")
		cfg := service.Config{
			PIDFile:         pidPath,
			SyslogEnabled:   false,
			SyslogTag:       "systemmonitor",
			SyslogFacility:  "daemon",
			ShutdownTimeout: 5 * time.Second,
			HTTPHost:        "127.0.0.1",
			HTTPPort:        0,
		}
		sigCh := make(chan os.Signal, 4)
		ready := make(chan *service.Supervisor, 1)
		var logBuf syncBuffer

		sup := service.NewSupervisor(service.Options{
			Version:  "0.2.0",
			Config:   cfg,
			ProcRoot: proc,
			Stdout:   &syncBuffer{},
			Stderr:   &logBuf,
			Signals:  sigCh,
			WorkerHooks: map[string]func(context.Context) error{
				service.WorkerREST: func(ctx context.Context) error {
					panic("simulated rest worker crash")
				},
			},
			OnReady: func(s *service.Supervisor) { ready <- s },
		})

		exitCh := make(chan int, 1)
		go func() { exitCh <- sup.Run() }()
		s := <-ready

		waitUntil(t, 2*time.Second, func() bool {
			for _, th := range s.Threads() {
				if th.ID == service.WorkerREST {
					return th.State == service.StateError && strings.Contains(th.LastError, "simulated rest worker crash")
				}
			}
			return false
		}, "rest-server panic recovery")

		client := &http.Client{Timeout: 3 * time.Second}
		base := "http://" + s.ListenAddress()

		// UI routes dispatched to http-server MUST remain operational (200 OK).
		uiResp, err := client.Get(base + "/config.json")
		if err != nil {
			t.Fatal(err)
		}
		if uiResp.StatusCode != http.StatusOK {
			t.Fatalf("expected HTTP 200 for /config.json while rest-server errored, got %d", uiResp.StatusCode)
		}
		_ = uiResp.Body.Close()

		// REST routes dispatched to rest-server MUST return HTTP 503 Service Unavailable with CORS headers.
		apiResp, err := client.Get(base + "/api/v1/status")
		if err != nil {
			t.Fatal(err)
		}
		if apiResp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("expected HTTP 503 for /api/v1/status when rest-server unavailable, got %d", apiResp.StatusCode)
		}
		equal(t, apiResp.Header.Get("Access-Control-Allow-Origin"), base)
		equal(t, apiResp.Header.Get("Vary"), "Origin")
		equal(t, apiResp.Header.Get("Cache-Control"), "no-store")
		_ = apiResp.Body.Close()

		sigCh <- syscall.SIGTERM
		if code := <-exitCh; code != service.ExitOK {
			t.Fatalf("expected ExitOK, got %d", code)
		}
	})

	t.Run("http-server panic yields 503 for UI while rest-server keeps serving /api", func(t *testing.T) {
		proc := syntheticProc(t)
		pidPath := filepath.Join(t.TempDir(), "iso-http.pid")
		cfg := service.Config{
			PIDFile:         pidPath,
			SyslogEnabled:   false,
			SyslogTag:       "systemmonitor",
			SyslogFacility:  "daemon",
			ShutdownTimeout: 5 * time.Second,
			HTTPHost:        "127.0.0.1",
			HTTPPort:        0,
		}
		sigCh := make(chan os.Signal, 4)
		ready := make(chan *service.Supervisor, 1)
		var logBuf syncBuffer

		sup := service.NewSupervisor(service.Options{
			Version:  "0.2.0",
			Config:   cfg,
			ProcRoot: proc,
			Stdout:   &syncBuffer{},
			Stderr:   &logBuf,
			Signals:  sigCh,
			WorkerHooks: map[string]func(context.Context) error{
				service.WorkerHTTP: func(ctx context.Context) error {
					panic("simulated http worker crash")
				},
			},
			OnReady: func(s *service.Supervisor) { ready <- s },
		})

		exitCh := make(chan int, 1)
		go func() { exitCh <- sup.Run() }()
		s := <-ready

		waitUntil(t, 2*time.Second, func() bool {
			for _, th := range s.Threads() {
				if th.ID == service.WorkerHTTP {
					return th.State == service.StateError && strings.Contains(th.LastError, "simulated http worker crash")
				}
			}
			return false
		}, "http-server panic recovery")

		client := &http.Client{Timeout: 3 * time.Second}
		base := "http://" + s.ListenAddress()

		// UI routes dispatched to http-server MUST return HTTP 503 Service Unavailable.
		uiResp, err := client.Get(base + "/config.json")
		if err != nil {
			t.Fatal(err)
		}
		if uiResp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("expected HTTP 503 for /config.json when http-server unavailable, got %d", uiResp.StatusCode)
		}
		_ = uiResp.Body.Close()

		// REST routes dispatched to rest-server MUST remain operational (200 OK).
		apiResp, err := client.Get(base + "/api/v1/threads")
		if err != nil {
			t.Fatal(err)
		}
		if apiResp.StatusCode != http.StatusOK {
			t.Fatalf("expected HTTP 200 for /api/v1/threads while http-server errored, got %d", apiResp.StatusCode)
		}
		_ = apiResp.Body.Close()

		sigCh <- syscall.SIGTERM
		if code := <-exitCh; code != service.ExitOK {
			t.Fatalf("expected ExitOK, got %d", code)
		}
	})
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
	}

	sigCh := make(chan os.Signal, 4)
	ready := make(chan *service.Supervisor, 1)
	var logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Version:  "0.2.0",
		Config:   cfg,
		ProcRoot: proc,
		Stdout:   &syncBuffer{},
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

// @satisfies TST-060 PRJ-014 PRJ-015 CTN-020 CTN-021 DES-124 DES-125 REQ-078 REQ-080 REQ-081 REQ-082 REQ-085 REQ-087 REQ-088
func TestSupervisorMonitoringAlertingEndToEndAndReload(t *testing.T) {
	const (
		secretToken = "tok-super-secret-e2e-123"
		secretUser  = "usr-super-secret-e2e-456"
	)

	var pushMu sync.Mutex
	var receivedForms []url.Values
	pushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		cp := url.Values{}
		for k, v := range r.PostForm {
			cp[k] = append([]string(nil), v...)
		}
		pushMu.Lock()
		receivedForms = append(receivedForms, cp)
		pushMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":1,"request":"req-e2e"}`))
	}))
	defer pushSrv.Close()

	var degraded atomic.Bool
	degraded.Store(true)

	mockRunner := func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
		if name == "systemctl" && len(args) > 0 && args[0] == "is-system-running" {
			if degraded.Load() {
				return []byte("degraded\n"), nil, 1, errors.New("exit status 1")
			}
			return []byte("running\n"), nil, 0, nil
		}
		if name == "systemctl" && len(args) > 0 && args[0] == "--failed" {
			return []byte("nginx.service loaded failed failed Nginx Web Server\n"), nil, 0, nil
		}
		return nil, nil, 1, errors.New("unexpected command")
	}

	proc := syntheticProc(t)
	pidPath := filepath.Join(t.TempDir(), "mon-alert-e2e.pid")
	baseCfg := service.Config{
		PIDFile:         pidPath,
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 5 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		Monitoring: monitoring.Config{
			PollInterval:     60 * time.Millisecond,
			SystemctlEnabled: true,
			ProbeTimeout:     time.Second,
		},
		Alerting: alerting.Config{
			Enabled:                 true,
			FailThreshold:           2,
			RecoveryThreshold:       2,
			Cooldown:                0,
			RepeatInterval:          0,
			MaxNotificationsPerHour: 20,
			PushoverToken:           secretToken,
			PushoverUser:            secretUser,
			PushoverPriority:        2,
		},
	}

	var cfgMu sync.Mutex
	reloadCfg := baseCfg
	sigCh := make(chan os.Signal, 8)
	ready := make(chan *service.Supervisor, 1)
	var outBuf syncBuffer
	var logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Version:            "0.2.0",
		Config:             baseCfg,
		ProcRoot:           proc,
		Stdout:             &outBuf,
		Stderr:             &logBuf,
		Signals:            sigCh,
		CommandRunner:      mockRunner,
		PushoverEndpoint:   pushSrv.URL,
		PushoverHTTPClient: pushSrv.Client(),
		LoadConfig: func() (service.Config, error) {
			cfgMu.Lock()
			defer cfgMu.Unlock()
			return reloadCfg, nil
		},
		OnReady: func(s *service.Supervisor) { ready <- s },
	})

	exitCh := make(chan int, 1)
	go func() { exitCh <- sup.Run() }()
	s := <-ready

	// Wait for enter hysteresis (2 degraded samples) to fire one Pushover emergency notification.
	waitUntil(t, 3*time.Second, func() bool {
		pushMu.Lock()
		defer pushMu.Unlock()
		return len(receivedForms) >= 1
	}, "firing Pushover notification from THR:main#alerting")

	pushMu.Lock()
	firingForm := receivedForms[0]
	pushMu.Unlock()
	equal(t, firingForm.Get("token"), secretToken)
	equal(t, firingForm.Get("user"), secretUser)
	equal(t, firingForm.Get("priority"), "2")
	equal(t, firingForm.Get("retry"), "60")
	equal(t, firingForm.Get("expire"), "1800")
	contains(t, firingForm.Get("title"), "[ALERT]", "systemctl:system")
	contains(t, firingForm.Get("message"), "degraded", "nginx.service")

	// Verify REST endpoints and /config.json expose monitoring + alerting observability with zero secret leakage.
	client := &http.Client{Timeout: 3 * time.Second}
	base := "http://" + s.ListenAddress()
	for _, endpoint := range []string{"/config.json", "/api/v1/monitoring", "/api/v1/alerts", "/api/v1/status"} {
		resp, err := client.Get(base + endpoint)
		if err != nil {
			t.Fatal(err)
		}
		var raw bytes.Buffer
		_, _ = raw.ReadFrom(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s returned %d", endpoint, resp.StatusCode)
		}
		body := raw.String()
		if strings.Contains(body, secretToken) || strings.Contains(body, secretUser) {
			t.Fatalf("secret leaked in %s response: %s", endpoint, body)
		}
		if endpoint == "/api/v1/alerts" || endpoint == "/api/v1/status" {
			contains(t, body, `"pushover_configured":true`)
		}
		if endpoint == "/api/v1/monitoring" || endpoint == "/api/v1/status" {
			contains(t, body, `"nginx.service"`, `"degraded"`)
		}
	}

	// Switch systemctl back to running and wait for recovery notification.
	degraded.Store(false)
	waitUntil(t, 3*time.Second, func() bool {
		pushMu.Lock()
		defer pushMu.Unlock()
		return len(receivedForms) >= 2
	}, "recovery Pushover notification")

	pushMu.Lock()
	resolvedForm := receivedForms[1]
	pushMu.Unlock()
	contains(t, resolvedForm.Get("title"), "[RESOLVED]", "systemctl:system")
	contains(t, resolvedForm.Get("message"), "running")

	// Live SIGHUP reload disables systemctl module and changes priority to -1 without changing PID.
	cfgMu.Lock()
	reloadCfg = baseCfg
	reloadCfg.Monitoring.SystemctlEnabled = false
	reloadCfg.Alerting.PushoverPriority = -1
	reloadCfg.Alerting.PushoverToken = ""
	reloadCfg.Alerting.PushoverUser = ""
	cfgMu.Unlock()

	sigCh <- syscall.SIGHUP
	waitUntil(t, 3*time.Second, func() bool {
		mon := s.MonitoringStatus()
		al := s.AlertingStatus()
		return s.AppStatus().ReloadCount == 1 &&
			mon.ActiveModules == 0 &&
			!al.PushoverConfigured &&
			al.PushoverPriority == -1
	}, "SIGHUP propagation to monitoring and alerting workers")

	// SIGUSR1 soft restart restarts all 4 active workers cleanly under the same PID.
	sigCh <- syscall.SIGUSR1
	waitUntil(t, 3*time.Second, func() bool {
		if s.AppStatus().SoftRestartCount != 1 {
			return false
		}
		for _, th := range s.Threads() {
			if th.Restarts < 1 || th.State != service.StateRunning || !th.Implemented {
				return false
			}
		}
		return true
	}, "SIGUSR1 soft restart of active monitoring and alerting workers")

	// Verify stderr/syslog logs never leaked Pushover secrets.
	logs := logBuf.String()
	if strings.Contains(logs, secretToken) || strings.Contains(logs, secretUser) {
		t.Fatalf("secret leaked in service logs: %s", logs)
	}

	// Clean SIGTERM shutdown.
	sigCh <- syscall.SIGTERM
	select {
	case code := <-exitCh:
		if code != service.ExitOK {
			t.Fatalf("expected ExitOK, got %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for SIGTERM exit")
	}
}

// @satisfies TST-066 TST-067 TST-068 PRJ-013 PRJ-015 CTN-020 DES-129 DES-130 REQ-068 REQ-069 REQ-085 REQ-091 REQ-092 REQ-093 REQ-094
func TestSupervisorWebPushEndToEndAndSIGHUP(t *testing.T) {
	var (
		mu          sync.Mutex
		pushoverGot int
		webPushGot  int
		webPushAuth string
	)
	pushoverSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		pushoverGot++
		mu.Unlock()
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer pushoverSrv.Close()

	webPushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		webPushGot++
		webPushAuth = r.Header.Get("Authorization")
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	}))
	defer webPushSrv.Close()

	var degraded atomic.Bool
	degraded.Store(false)
	mockRunner := func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
		if name == "systemctl" && len(args) > 0 && args[0] == "is-system-running" {
			if degraded.Load() {
				return []byte("degraded\n"), nil, 1, errors.New("exit 1")
			}
			return []byte("running\n"), nil, 0, nil
		}
		if name == "systemctl" && len(args) > 0 && args[0] == "--failed" {
			return []byte("redis.service loaded failed failed Redis\n"), nil, 0, nil
		}
		return nil, nil, 0, nil
	}

	tmpDir := t.TempDir()
	stateFile := filepath.Join(tmpDir, "webpush.json")
	baseCfg := service.Config{
		PIDFile:         filepath.Join(tmpDir, "webpush-e2e.pid"),
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 5 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		Monitoring: monitoring.Config{
			PollInterval:     50 * time.Millisecond,
			SystemctlEnabled: true,
			ProbeTimeout:     time.Second,
		},
		Alerting: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			Cooldown:                0,
			RepeatInterval:          0,
			MaxNotificationsPerHour: 20,
			PushoverToken:           "tok-e2e-wp",
			PushoverUser:            "usr-e2e-wp",
			WebPushEnabled:          true,
			WebPushSubject:          "mailto:e2e@example.com",
			WebPushStateFile:        stateFile,
		},
	}

	var cfgMu sync.Mutex
	reloadCfg := baseCfg
	sigCh := make(chan os.Signal, 8)
	ready := make(chan *service.Supervisor, 1)
	var outBuf, logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Version:            "0.2.0",
		Config:             baseCfg,
		ProcRoot:           syntheticProc(t),
		Stdout:             &outBuf,
		Stderr:             &logBuf,
		Signals:            sigCh,
		CommandRunner:      mockRunner,
		PushoverEndpoint:   pushoverSrv.URL,
		PushoverHTTPClient: pushoverSrv.Client(),
		WebPushHTTPClient:  webPushSrv.Client(),
		LoadConfig: func() (service.Config, error) {
			cfgMu.Lock()
			defer cfgMu.Unlock()
			return reloadCfg, nil
		},
		OnReady: func(s *service.Supervisor) { ready <- s },
	})

	exitCh := make(chan int, 1)
	go func() { exitCh <- sup.Run() }()
	s := <-ready
	defer func() {
		sigCh <- syscall.SIGTERM
		<-exitCh
	}()

	client := &http.Client{Timeout: 3 * time.Second}
	base := "http://" + s.ListenAddress()

	// Verify PWA manifest and Service Worker through the shared listener.
	for _, check := range []struct {
		path, header, want string
	}{
		{"/manifest.webmanifest", "Content-Type", "application/manifest+json; charset=utf-8"},
		{"/sw.js", "Service-Worker-Allowed", "/"},
	} {
		resp, err := client.Get(base + check.path)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s returned %d", check.path, resp.StatusCode)
		}
		equal(t, resp.Header.Get(check.header), check.want)
	}

	// Verify /api/v1/push/config auto-generated and persisted VAPID keys at stateFile.
	cfgResp, err := client.Get(base + "/api/v1/push/config")
	if err != nil {
		t.Fatal(err)
	}
	var wpCfg alerting.WebPushConfigSnapshot
	if err := json.NewDecoder(cfgResp.Body).Decode(&wpCfg); err != nil {
		t.Fatal(err)
	}
	_ = cfgResp.Body.Close()
	if !wpCfg.Enabled || wpCfg.PublicKey == "" {
		t.Fatalf("expected enabled web push with generated public key, got %+v", wpCfg)
	}
	if fi, statErr := os.Stat(stateFile); statErr != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("expected persisted 0600 webpush.json at %s, err=%v", stateFile, statErr)
	}

	// Subscribe one browser endpoint via POST /api/v1/push/subscribe.
	_, _, sub := makeTestSubscriber(t, webPushSrv.URL+"/device")
	subBytes, _ := json.Marshal(sub)
	subResp, err := client.Post(base+"/api/v1/push/subscribe", "application/json", bytes.NewReader(subBytes))
	if err != nil {
		t.Fatal(err)
	}
	_ = subResp.Body.Close()
	if subResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/v1/push/subscribe returned %d", subResp.StatusCode)
	}

	// Trigger degraded sample and wait for parallel Pushover + Web Push delivery.
	degraded.Store(true)
	waitUntil(t, 3*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return pushoverGot >= 1 && webPushGot >= 1
	}, "parallel Pushover and Web Push alert delivery")

	mu.Lock()
	gotAuth := webPushAuth
	mu.Unlock()
	contains(t, gotAuth, "vapid t=", ", k="+wpCfg.PublicKey)

	// SIGHUP reloads alerting:web-push-enabled=false and updates subject live without PID change.
	cfgMu.Lock()
	reloadCfg = baseCfg
	reloadCfg.Alerting.WebPushEnabled = false
	reloadCfg.Alerting.WebPushSubject = "mailto:reloaded@example.com"
	cfgMu.Unlock()

	sigCh <- syscall.SIGHUP
	waitUntil(t, 3*time.Second, func() bool {
		c := s.WebPushConfig()
		return s.AppStatus().ReloadCount == 1 && !c.Enabled && c.Subject == "mailto:reloaded@example.com"
	}, "SIGHUP live reload of Web Push settings")
}

// @satisfies TST-072 TST-073 PRJ-016 DES-136 REQ-102 REQ-103 REQ-104 REQ-105 REQ-106
func TestSupervisorDatabaseLifecycleReloadAndCorruptBoot(t *testing.T) {
	// Part A: Corrupt database file must fail startup cleanly without overwriting the file.
	corruptDir := t.TempDir()
	corruptDB := filepath.Join(corruptDir, "corrupt.db.gz")
	corruptPayload := []byte("not-a-valid-gzip-database")
	if err := os.WriteFile(corruptDB, corruptPayload, 0o600); err != nil {
		t.Fatal(err)
	}
	corruptCfg := service.Config{
		PIDFile:         filepath.Join(corruptDir, "systemmonitor.pid"),
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 3 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		Database: storage.Config{
			Path:          corruptDB,
			SaveInterval:  60 * time.Second,
			RetentionDays: 30,
		},
	}
	var corruptOut, corruptErr bytes.Buffer
	if code := service.NewSupervisor(service.Options{
		Config:   corruptCfg,
		ProcRoot: syntheticProc(t),
		Stdout:   &corruptOut,
		Stderr:   &corruptErr,
	}).Run(); code != service.ExitError {
		t.Fatalf("expected ExitError on corrupt database startup, got %d", code)
	}
	equal(t, corruptOut.String(), "")
	contains(t, corruptErr.String(), "database boot reload failed")
	afterCorrupt, err := os.ReadFile(corruptDB)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(afterCorrupt, corruptPayload) {
		t.Fatal("corrupt database file was modified on failed startup")
	}

	// Part B: Full supervisor lifecycle (boot reload + boot purge, periodic flush, SIGHUP live reload, SIGUSR1 soft restart, SIGTERM final flush).
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "state", "monitoring.db.gz")

	var clockMu sync.Mutex
	curTime := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	nowFn := func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return curTime
	}

	// Seed database at May 1 with a point that will be 40 days old once we boot on June 10.
	seeder := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{Path: dbPath, SaveInterval: time.Minute, RetentionDays: 60},
		Now:    nowFn,
	})
	bootTime := curTime.Add(40 * 24 * time.Hour)
	seeder.Record("cpu.total", curTime, 11.0)                       // 40d old at boot -> purged on boot
	seeder.Record("cpu.total", bootTime.Add(-20*24*time.Hour), 22.0) // 20d old at boot -> purged on SIGHUP tighten to 10d
	seeder.Record("cpu.total", bootTime.Add(-1*time.Hour), 33.0)     // 1h old at boot -> retained
	if err := seeder.Save(); err != nil {
		t.Fatal(err)
	}

	// Advance clock to June 10 before booting supervisor.
	clockMu.Lock()
	curTime = bootTime
	clockMu.Unlock()

	baseCfg := service.Config{
		PIDFile:         filepath.Join(workDir, "systemmonitor.pid"),
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 5 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		Monitoring: monitoring.Config{
			PollInterval:     time.Hour,
			SystemctlEnabled: false,
		},
		Alerting: alerting.Config{
			Enabled:                 false,
			FailThreshold:           3,
			RecoveryThreshold:       2,
			MaxNotificationsPerHour: 20,
			WebPushEnabled:          false,
		},
		Database: storage.Config{
			Path:          dbPath,
			SaveInterval:  40 * time.Millisecond,
			RetentionDays: 30,
		},
	}

	var cfgMu sync.Mutex
	reloadCfg := baseCfg

	sigCh := make(chan os.Signal, 8)
	ready := make(chan *service.Supervisor, 1)
	var outBuf, logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Version:  "0.2.0",
		Config:   baseCfg,
		ProcRoot: syntheticProc(t),
		Stdout:   &outBuf,
		Stderr:   &logBuf,
		Signals:  sigCh,
		Now:      nowFn,
		CommandRunner: func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
			return []byte("running\n"), nil, 0, nil
		},
		LoadConfig: func() (service.Config, error) {
			cfgMu.Lock()
			defer cfgMu.Unlock()
			return reloadCfg, nil
		},
		OnReady: func(s *service.Supervisor) { ready <- s },
	})

	exitCh := make(chan int, 1)
	go func() { exitCh <- sup.Run() }()
	s := <-ready

	// Verify exactly four canonical workers remain in Threads().
	if threads := s.Threads(); len(threads) != 4 {
		t.Fatalf("expected exactly 4 canonical workers in Threads(), got %d", len(threads))
	}

	// Verify boot reload loaded the 2 retained points and purged the 40d-old point.
	bootPts := s.Storage().Query("cpu.total", time.Time{}, time.Time{})
	if len(bootPts) != 2 || bootPts[0].Value != 22.0 || bootPts[1].Value != 33.0 {
		t.Fatalf("unexpected boot-reloaded points: %+v", bootPts)
	}

	// Record a live metric and verify periodic THR:main#storage-sync saves it automatically.
	s.Storage().Record("cpu.total", bootTime.Add(-30*time.Minute), 44.0)
	waitUntil(t, 2*time.Second, func() bool {
		st := s.Storage().Stats()
		return st.SaveCount >= 1 && !st.Dirty
	}, "periodic storage-sync flush")

	// SIGHUP: tighten retention to 10d, adjust save interval, and attempt path change (must warn & preserve active path).
	cfgMu.Lock()
	reloadCfg = baseCfg
	reloadCfg.Database.Path = filepath.Join(workDir, "ignored-new-path.db.gz")
	reloadCfg.Database.SaveInterval = 10 * time.Minute
	reloadCfg.Database.RetentionDays = 10
	cfgMu.Unlock()

	sigCh <- syscall.SIGHUP
	waitUntil(t, 3*time.Second, func() bool {
		return s.AppStatus().ReloadCount == 1
	}, "SIGHUP database config reload")

	equal(t, s.Storage().Path(), dbPath)
	contains(t, logBuf.String(), "database:path changed in config")
	afterSighup := s.Storage().Query("cpu.total", time.Time{}, time.Time{})
	if len(afterSighup) != 2 || afterSighup[0].Value != 33.0 || afterSighup[1].Value != 44.0 {
		t.Fatalf("expected 20d point purged immediately on SIGHUP retention tighten, got %+v", afterSighup)
	}

	// Record point and trigger SIGUSR1 soft restart; verify flush occurred during soft restart and 4 workers resume.
	s.Storage().Record("cpu.total", bootTime.Add(-15*time.Minute), 55.0)
	sigCh <- syscall.SIGUSR1
	waitUntil(t, 3*time.Second, func() bool {
		return s.AppStatus().SoftRestartCount == 1 && len(s.Threads()) == 4 && s.Threads()[0].State == service.StateRunning
	}, "SIGUSR1 soft restart with database flush")

	diskAfterRestart := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{Path: dbPath, SaveInterval: time.Minute, RetentionDays: 10},
		Now:    nowFn,
	})
	if err := diskAfterRestart.Load(); err != nil {
		t.Fatal(err)
	}
	if pts := diskAfterRestart.Query("cpu.total", time.Time{}, time.Time{}); len(pts) != 3 || pts[2].Value != 55.0 {
		t.Fatalf("expected SIGUSR1 soft restart to flush 55.0 to disk, got %+v", pts)
	}

	// Record one final point (with 10-minute periodic interval so periodic tick will not fire) and send SIGTERM.
	s.Storage().Record("cpu.total", bootTime.Add(-5*time.Minute), 66.0)
	sigCh <- syscall.SIGTERM
	select {
	case code := <-exitCh:
		if code != service.ExitOK {
			t.Fatalf("expected ExitOK on SIGTERM, got %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for supervisor SIGTERM shutdown")
	}

	// Verify final SIGTERM flush persisted 66.0 synchronously before exit.
	diskFinal := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{Path: dbPath, SaveInterval: time.Minute, RetentionDays: 10},
		Now:    nowFn,
	})
	if err := diskFinal.Load(); err != nil {
		t.Fatal(err)
	}
	finalPts := diskFinal.Query("cpu.total", time.Time{}, time.Time{})
	if len(finalPts) != 4 || finalPts[3].Value != 66.0 {
		t.Fatalf("expected SIGTERM final flush to persist 66.0, got %+v", finalPts)
	}
}
