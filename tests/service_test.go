package tests

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"encoding/json"
	"errors"
	"io"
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
	"github.com/Ogekuri/Linux-System-Monitor/src/updater"
	"github.com/Ogekuri/Linux-System-Monitor/src/web"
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
	findFormByTitle := func(substr string) (url.Values, bool) {
		pushMu.Lock()
		defer pushMu.Unlock()
		for _, f := range receivedForms {
			if strings.Contains(f.Get("title"), substr) {
				return f, true
			}
		}
		return nil, false
	}

	waitUntil(t, 3*time.Second, func() bool {
		_, ok := findFormByTitle("[ALERT]")
		return ok
	}, "firing Pushover notification from THR:main#alerting")

	firingForm, ok := findFormByTitle("[ALERT]")
	if !ok {
		t.Fatal("missing [ALERT] Pushover form")
	}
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
		_, ok := findFormByTitle("[RESOLVED]")
		return ok
	}, "recovery Pushover notification")

	resolvedForm, ok := findFormByTitle("[RESOLVED]")
	if !ok {
		t.Fatal("missing [RESOLVED] Pushover form")
	}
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

// @satisfies TST-076 PRJ-017 DES-139 REQ-108 REQ-109 REQ-110 REQ-111
func TestSupervisorResourcesMonitoringEndToEndAndPersistence(t *testing.T) {
	// Part A: Real procfs differential sampling via dedicated sysinfo.Collector isolated from REST polling,
	// historical range queries, alerting suppression, live SIGHUP reload, and persistence across SIGTERM.
	workDir := t.TempDir()
	procDir := syntheticProc(t)
	dbPath := filepath.Join(workDir, "state", "monitoring.db.gz")

	var nonLifecyclePushoverCalls atomic.Int32
	pushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body bytes.Buffer
		_, _ = body.ReadFrom(r.Body)
		vals, _ := url.ParseQuery(body.String())
		title := vals.Get("title")
		if !strings.Contains(title, alerting.LifecycleKey) {
			nonLifecyclePushoverCalls.Add(1)
		}
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer pushSrv.Close()

	// Advancing deterministic clock: every Now() call moves forward by 10s so each probe writes a distinct UTC timestamp.
	var clockMu sync.Mutex
	curTime := time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC)
	nowFn := func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		curTime = curTime.Add(10 * time.Second)
		return curTime
	}

	baseCfg := service.Config{
		PIDFile:         filepath.Join(workDir, "resources-e2e.pid"),
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 5 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		Monitoring: monitoring.Config{
			PollInterval:      10 * time.Second,
			SystemctlEnabled:  false,
			ResourcesEnabled:  true,
			ResourcesInterval: 50 * time.Millisecond,
			ProbeTimeout:      time.Second,
		},
		Alerting: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			Cooldown:                0,
			RepeatInterval:          0,
			MaxNotificationsPerHour: 20,
			PushoverToken:           "tok-res-test",
			PushoverUser:            "usr-res-test",
			WebPushEnabled:          false,
		},
		Database: storage.Config{
			Path:          dbPath,
			SaveInterval:  time.Hour,
			RetentionDays: 30,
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
		ProcRoot:           procDir,
		Stdout:             &outBuf,
		Stderr:             &logBuf,
		Signals:            sigCh,
		Now:                nowFn,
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

	// Wait for initial resources sample (syntheticProc starts at CPU 35.0% and RAM 75.0%).
	waitUntil(t, 2*time.Second, func() bool {
		return len(s.MonitoringHistory(monitoring.SeriesCPUUsagePercent, time.Time{}, time.Time{})) >= 1
	}, "initial resources sample recorded in storage.Store")

	// Update /proc/stat (+60 user, +20 system, +20 idle => 80% differential CPU) and /proc/meminfo (50% RAM).
	// Interleave REST s.SystemMetrics() calls to verify the dedicated monitoring collector is completely isolated.
	write(t, filepath.Join(procDir, "stat"), "cpu  160 0 70 870 0 0 0 0 0 0\n")
	write(t, filepath.Join(procDir, "meminfo"), "MemTotal:       1000000 kB\nMemFree:         200000 kB\nMemAvailable:    500000 kB\nSwapTotal:       500000 kB\nSwapFree:        400000 kB\n")
	if _, err := s.SystemMetrics(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SystemMetrics(); err != nil {
		t.Fatal(err)
	}

	// Wait for resources module to capture the differential 80% CPU / 50% RAM / 20% Swap sample.
	waitUntil(t, 2*time.Second, func() bool {
		cpuPts := s.MonitoringHistory(monitoring.SeriesCPUUsagePercent, time.Time{}, time.Time{})
		memPts := s.MonitoringHistory(monitoring.SeriesMemoryUsedPercent, time.Time{}, time.Time{})
		swapPts := s.MonitoringHistory(monitoring.SeriesSwapUsedPercent, time.Time{}, time.Time{})
		for i := range cpuPts {
			if i < len(memPts) && i < len(swapPts) && cpuPts[i].Value == 80 && memPts[i].Value == 50 && swapPts[i].Value == 20 {
				return true
			}
		}
		return false
	}, "differential 80% CPU, 50% memory, and 20% swap sample captured independently of REST polling")

	// Verify MonitoringHistory range query and shared timestamps across all three series.
	allCPU := s.MonitoringHistory(monitoring.SeriesCPUUsagePercent, time.Time{}, time.Time{})
	allMEM := s.MonitoringHistory(monitoring.SeriesMemoryUsedPercent, time.Time{}, time.Time{})
	allSwap := s.MonitoringHistory(monitoring.SeriesSwapUsedPercent, time.Time{}, time.Time{})
	if len(allCPU) < 2 || len(allCPU) != len(allMEM) || len(allCPU) != len(allSwap) {
		t.Fatalf("expected matching >=2 points in cpu, memory, and swap series, got cpu=%d mem=%d swap=%d", len(allCPU), len(allMEM), len(allSwap))
	}
	for i := range allCPU {
		if allCPU[i].Timestamp != allMEM[i].Timestamp || allCPU[i].Timestamp != allSwap[i].Timestamp {
			t.Fatalf("timestamp mismatch at index %d: cpu=%d mem=%d swap=%d", i, allCPU[i].Timestamp, allMEM[i].Timestamp, allSwap[i].Timestamp)
		}
	}
	lastTS := time.Unix(allCPU[len(allCPU)-1].Timestamp, 0).UTC()
	ranged := s.MonitoringHistory(monitoring.SeriesCPUUsagePercent, lastTS, lastTS)
	if len(ranged) != 1 || ranged[0].Timestamp != allCPU[len(allCPU)-1].Timestamp {
		t.Fatalf("expected exact 1-point range query at %v, got %+v", lastTS, ranged)
	}

	// Verify MonitoringStatus exposes resources module (including swap metric) and AlertingStatus has zero resources alerts.
	monSnap := s.MonitoringStatus()
	var resStatus *monitoring.ModuleStatus
	for i := range monSnap.Modules {
		if monSnap.Modules[i].Name == monitoring.ResourcesModuleName {
			resStatus = &monSnap.Modules[i]
			break
		}
	}
	if resStatus == nil || !resStatus.Enabled || resStatus.LastSample == nil {
		t.Fatalf("expected enabled resources status with LastSample, got %+v", monSnap.Modules)
	}
	if _, ok := resStatus.LastSample.Metrics[monitoring.SeriesCPUUsagePercent]; !ok {
		t.Fatalf("missing cpu metric in MonitoringStatus: %+v", resStatus.LastSample.Metrics)
	}
	if _, ok := resStatus.LastSample.Metrics[monitoring.SeriesSwapUsedPercent]; !ok {
		t.Fatalf("missing swap metric in MonitoringStatus: %+v", resStatus.LastSample.Metrics)
	}
	if nonLifecyclePushoverCalls.Load() != 0 {
		t.Fatalf("expected 0 non-lifecycle alerting dispatches for telemetry-only resources module, got %d", nonLifecyclePushoverCalls.Load())
	}
	if len(s.AlertingStatus().Alerts) != 0 {
		t.Fatalf("expected 0 alerting keys from resources telemetry, got %+v", s.AlertingStatus().Alerts)
	}

	// Verify live SIGHUP toggles resources-enabled=false and updates resources-interval-sec.
	cfgMu.Lock()
	reloadCfg = baseCfg
	reloadCfg.Monitoring.ResourcesEnabled = false
	reloadCfg.Monitoring.ResourcesInterval = 120 * time.Second
	cfgMu.Unlock()

	sigCh <- syscall.SIGHUP
	waitUntil(t, 3*time.Second, func() bool {
		if s.AppStatus().ReloadCount != 1 {
			return false
		}
		snap := s.MonitoringStatus()
		for _, m := range snap.Modules {
			if m.Name == monitoring.ResourcesModuleName {
				return !m.Enabled && snap.ResourcesIntervalSec == 120 && m.IntervalSec == 120
			}
		}
		return false
	}, "SIGHUP disable and interval update for resources module")

	// Confirm 4 canonical workers remain intact in Threads().
	if len(s.Threads()) != 4 {
		t.Fatalf("expected exactly 4 canonical workers in Threads(), got %d", len(s.Threads()))
	}

	// Capture count before shutdown, then send SIGTERM and verify persisted database on disk matches.
	preStopCPU := s.MonitoringHistory(monitoring.SeriesCPUUsagePercent, time.Time{}, time.Time{})
	preStopMEM := s.MonitoringHistory(monitoring.SeriesMemoryUsedPercent, time.Time{}, time.Time{})
	preStopSwap := s.MonitoringHistory(monitoring.SeriesSwapUsedPercent, time.Time{}, time.Time{})

	sigCh <- syscall.SIGTERM
	select {
	case code := <-exitCh:
		if code != service.ExitOK {
			t.Fatalf("expected ExitOK on SIGTERM, got %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for SIGTERM shutdown")
	}

	diskStore := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{Path: dbPath, SaveInterval: time.Minute, RetentionDays: 30},
		Now:    func() time.Time { return lastTS },
	})
	if err := diskStore.Load(); err != nil {
		t.Fatalf("reload persisted database failed: %v", err)
	}
	diskCPU := diskStore.Query(monitoring.SeriesCPUUsagePercent, time.Time{}, time.Time{})
	diskMEM := diskStore.Query(monitoring.SeriesMemoryUsedPercent, time.Time{}, time.Time{})
	diskSwap := diskStore.Query(monitoring.SeriesSwapUsedPercent, time.Time{}, time.Time{})
	if len(diskCPU) != len(preStopCPU) || len(diskMEM) != len(preStopMEM) || len(diskSwap) != len(preStopSwap) {
		t.Fatalf("persisted point mismatch: disk=(%d,%d,%d) memory=(%d,%d,%d)", len(diskCPU), len(diskMEM), len(diskSwap), len(preStopCPU), len(preStopMEM), len(preStopSwap))
	}

	// Part B: Failing ResourceSampler records probe error without crashing, without storing invalid points, and without alerting.
	errDir := t.TempDir()
	errCfg := baseCfg
	errCfg.PIDFile = filepath.Join(errDir, "res-err.pid")
	errCfg.Database.Path = filepath.Join(errDir, "err.db.gz")
	errSigCh := make(chan os.Signal, 4)
	errReady := make(chan *service.Supervisor, 1)
	var errOut, errLog syncBuffer

	errSup := service.NewSupervisor(service.Options{
		Version:  "0.2.0",
		Config:   errCfg,
		ProcRoot: procDir,
		Stdout:   &errOut,
		Stderr:   &errLog,
		Signals:  errSigCh,
		ResourceSampler: func(ctx context.Context) (monitoring.ResourceReading, error) {
			return monitoring.ResourceReading{}, errors.New("synthetic procfs failure")
		},
		PushoverEndpoint:   pushSrv.URL,
		PushoverHTTPClient: pushSrv.Client(),
		OnReady:            func(s *service.Supervisor) { errReady <- s },
	})
	errExit := make(chan int, 1)
	go func() { errExit <- errSup.Run() }()
	es := <-errReady

	waitUntil(t, 2*time.Second, func() bool {
		for _, m := range es.MonitoringStatus().Modules {
			if m.Name == monitoring.ResourcesModuleName && m.ErrorCount >= 1 && strings.Contains(m.LastError, "synthetic procfs failure") {
				return true
			}
		}
		return false
	}, "resources probe error recorded in MonitoringStatus")

	if pts := es.MonitoringHistory(monitoring.SeriesCPUUsagePercent, time.Time{}, time.Time{}); len(pts) != 0 {
		t.Fatalf("expected 0 stored cpu points on sampler failure, got %+v", pts)
	}
	if nonLifecyclePushoverCalls.Load() != 0 {
		t.Fatalf("expected 0 non-lifecycle alerting dispatches on resources probe failure, got %d", nonLifecyclePushoverCalls.Load())
	}

	errSigCh <- syscall.SIGTERM
	select {
	case code := <-errExit:
		if code != service.ExitOK {
			t.Fatalf("expected ExitOK after resources error test, got %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for errSup SIGTERM exit")
	}
}

// @satisfies TST-078 PRJ-018 DES-119 DES-140 REQ-112 REQ-113
func TestSupervisorMonitoringHistoryEndpointEndToEnd(t *testing.T) {
	dir := t.TempDir()
	procDir := syntheticProc(t)

	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	dbPath := filepath.Join(dir, "history-e2e.db.gz")

	// Seed a real storage.Store on disk with multi-day samples (5 days ago + within last hour).
	seedStore := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{Path: dbPath, SaveInterval: time.Minute, RetentionDays: 30},
		Now:    func() time.Time { return now },
	})
	seedStore.RecordBatch(now.Add(-5*24*time.Hour), map[string]float64{
		monitoring.SeriesCPUUsagePercent:   18.5,
		monitoring.SeriesMemoryUsedPercent: 42.0,
		monitoring.SeriesSwapUsedPercent:   5.0,
	})
	seedStore.RecordBatch(now.Add(-40*time.Minute), map[string]float64{
		monitoring.SeriesCPUUsagePercent:   30.0,
		monitoring.SeriesMemoryUsedPercent: 55.0,
		monitoring.SeriesSwapUsedPercent:   10.0,
	})
	seedStore.RecordBatch(now.Add(-20*time.Minute), map[string]float64{
		monitoring.SeriesCPUUsagePercent:   50.0,
		monitoring.SeriesMemoryUsedPercent: 65.0,
		monitoring.SeriesSwapUsedPercent:   30.0,
	})
	if err := seedStore.Save(); err != nil {
		t.Fatalf("seed storage save failed: %v", err)
	}

	cfg := service.Config{
		PIDFile:         filepath.Join(dir, "history-e2e.pid"),
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 5 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        freePort(t),
		CORSOrigin:      "http://127.0.0.1",
		Monitoring: monitoring.Config{
			PollInterval:      10 * time.Second,
			SystemctlEnabled:  false,
			ResourcesEnabled:  false,
			ResourcesInterval: 10 * time.Second,
			ProbeTimeout:      time.Second,
		},
		Alerting: alerting.Config{
			Enabled:                 false,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			MaxNotificationsPerHour: 20,
		},
		Database: storage.Config{
			Path:          dbPath,
			SaveInterval:  time.Hour,
			RetentionDays: 30,
		},
	}

	sigCh := make(chan os.Signal, 4)
	readyCh := make(chan *service.Supervisor, 1)
	var out, errBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Version:  "0.2.0",
		Config:   cfg,
		ProcRoot: procDir,
		Stdout:   &out,
		Stderr:   &errBuf,
		Signals:  sigCh,
		Now:      func() time.Time { return now },
		OnReady:  func(s *service.Supervisor) { readyCh <- s },
	})

	exitCh := make(chan int, 1)
	go func() { exitCh <- sup.Run() }()

	s := <-readyCh
	baseURL := "http://" + s.ListenAddress()
	client := &http.Client{Timeout: 3 * time.Second}

	// 1) Preset 1h window through THR:main#tcp-entrypoint -> THR:main#rest-server sees only the 2 recent samples.
	resp1h, err := client.Get(baseURL + "/api/v1/monitoring/history?window=1h&buckets=12")
	if err != nil {
		t.Fatalf("GET 1h history failed: %v", err)
	}
	defer resp1h.Body.Close()
	if resp1h.StatusCode != http.StatusOK {
		t.Fatalf("GET 1h history status=%d", resp1h.StatusCode)
	}
	equal(t, resp1h.Header.Get("Cache-Control"), "no-store")
	equal(t, resp1h.Header.Get("Access-Control-Allow-Origin"), "http://127.0.0.1")
	var h1 web.HistoryResponse
	if err := json.NewDecoder(resp1h.Body).Decode(&h1); err != nil {
		t.Fatalf("decode 1h history failed: %v", err)
	}
	equal(t, h1.Window, "1h")
	if h1.RawCounts.CPU != 2 || h1.RawCounts.Memory != 2 || h1.RawCounts.Swap != 2 {
		t.Fatalf("expected 2 recent samples in 1h window, got %+v", h1.RawCounts)
	}
	if h1.Summary.CPU.Avg == nil || *h1.Summary.CPU.Avg != 40.0 ||
		h1.Summary.Memory.Avg == nil || *h1.Summary.Memory.Avg != 60.0 ||
		h1.Summary.Swap.Avg == nil || *h1.Summary.Swap.Avg != 20.0 {
		t.Fatalf("unexpected 1h summary: %+v", h1.Summary)
	}

	// 2) Preset 7d window includes the 5-day-old sample as well.
	resp7d, err := client.Get(baseURL + "/api/v1/monitoring/history?window=7d&buckets=72")
	if err != nil {
		t.Fatalf("GET 7d history failed: %v", err)
	}
	defer resp7d.Body.Close()
	if resp7d.StatusCode != http.StatusOK {
		t.Fatalf("GET 7d history status=%d", resp7d.StatusCode)
	}
	var h7 web.HistoryResponse
	if err := json.NewDecoder(resp7d.Body).Decode(&h7); err != nil {
		t.Fatalf("decode 7d history failed: %v", err)
	}
	equal(t, h7.Window, "7d")
	if h7.RawCounts.CPU != 3 || h7.RawCounts.Memory != 3 || h7.RawCounts.Swap != 3 {
		t.Fatalf("expected 3 total samples in 7d window, got %+v", h7.RawCounts)
	}

	// 3) Zoomed from/to query returns narrower bucket width and only matching sample(s).
	zoomFrom := now.Add(-30 * time.Minute).Unix()
	zoomTo := now.Add(-10 * time.Minute).Unix()
	zoomURL := baseURL + "/api/v1/monitoring/history?from=" + strconv.FormatInt(zoomFrom, 10) + "&to=" + strconv.FormatInt(zoomTo, 10) + "&buckets=10"
	respZoom, err := client.Get(zoomURL)
	if err != nil {
		t.Fatalf("GET zoomed history failed: %v", err)
	}
	defer respZoom.Body.Close()
	if respZoom.StatusCode != http.StatusOK {
		t.Fatalf("GET zoomed history status=%d", respZoom.StatusCode)
	}
	var hz web.HistoryResponse
	if err := json.NewDecoder(respZoom.Body).Decode(&hz); err != nil {
		t.Fatalf("decode zoomed history failed: %v", err)
	}
	equal(t, hz.Window, "custom")
	if hz.RawCounts.CPU != 1 || hz.RawCounts.Memory != 1 || hz.RawCounts.Swap != 1 {
		t.Fatalf("expected 1 sample in zoomed window, got %+v", hz.RawCounts)
	}
	if hz.BucketWidthSec >= h7.BucketWidthSec {
		t.Fatalf("zoomed bucket width (%d) must be finer than 7d bucket width (%d)", hz.BucketWidthSec, h7.BucketWidthSec)
	}

	// 4) Invalid window returns HTTP 400 through live supervisor.
	badResp, err := client.Get(baseURL + "/api/v1/monitoring/history?window=invalid")
	if err != nil {
		t.Fatalf("GET invalid history failed: %v", err)
	}
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected HTTP 400 for invalid window, got %d", badResp.StatusCode)
	}

	sigCh <- syscall.SIGTERM
	select {
	case code := <-exitCh:
		if code != service.ExitOK {
			t.Fatalf("expected ExitOK on SIGTERM, got %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for supervisor SIGTERM exit")
	}
}

// @satisfies TST-081 PRJ-019 CTN-020 DES-144 REQ-118 REQ-119 REQ-120 REQ-121
func TestSupervisorLifecycleNotificationsEndToEnd(t *testing.T) {
	// Part A: Startup, valid SIGHUP reload (with newly reloaded credentials), failed SIGHUP (no notification),
	// SIGUSR1 (no notification), and graceful SIGTERM shutdown notification.
	dir := t.TempDir()
	procDir := syntheticProc(t)

	const (
		tokV1 = "tok-lifecycle-v1-secret"
		usrV1 = "usr-lifecycle-v1-secret"
		tokV2 = "tok-lifecycle-v2-secret"
		usrV2 = "usr-lifecycle-v2-secret"
	)

	var (
		pushMu sync.Mutex
		forms  []url.Values
	)
	pushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body bytes.Buffer
		_, _ = body.ReadFrom(r.Body)
		vals, _ := url.ParseQuery(body.String())
		pushMu.Lock()
		forms = append(forms, vals)
		pushMu.Unlock()
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer pushSrv.Close()

	baseCfg := service.Config{
		PIDFile:         filepath.Join(dir, "lifecycle.pid"),
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 4 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		Monitoring: monitoring.Config{
			PollInterval:      time.Hour,
			SystemctlEnabled:  false,
			ResourcesEnabled:  false,
			ResourcesInterval: time.Hour,
			ProbeTimeout:      time.Second,
		},
		Alerting: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			Cooldown:                0,
			RepeatInterval:          0,
			MaxNotificationsPerHour: 20,
			PushoverToken:           tokV1,
			PushoverUser:            usrV1,
			PushoverPriority:        2, // Must be clamped to 0 for lifecycle notifications.
			WebPushEnabled:          false,
		},
		Database: storage.Config{
			Path:          filepath.Join(dir, "lifecycle.db.gz"),
			SaveInterval:  time.Hour,
			RetentionDays: 30,
		},
	}

	var (
		cfgMu      sync.Mutex
		reloadCfg  = baseCfg
		reloadFail bool
	)
	sigCh := make(chan os.Signal, 8)
	readyCh := make(chan *service.Supervisor, 1)
	var outBuf, logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Program:            "systemmonitor",
		Version:            "0.2.0",
		Config:             baseCfg,
		ProcRoot:           procDir,
		Stdout:             &outBuf,
		Stderr:             &logBuf,
		Signals:            sigCh,
		PushoverEndpoint:   pushSrv.URL,
		PushoverHTTPClient: pushSrv.Client(),
		LoadConfig: func() (service.Config, error) {
			cfgMu.Lock()
			defer cfgMu.Unlock()
			if reloadFail {
				return service.Config{}, errors.New("synthetic config reload error")
			}
			return reloadCfg, nil
		},
		OnReady: func(s *service.Supervisor) { readyCh <- s },
	})

	exitCh := make(chan int, 1)
	go func() { exitCh <- sup.Run() }()
	s := <-readyCh

	// 1) Startup notification emitted after startAll succeeds with non-secret metadata and clamped priority.
	waitUntil(t, 3*time.Second, func() bool {
		pushMu.Lock()
		defer pushMu.Unlock()
		return len(forms) >= 1
	}, "startup lifecycle notification")

	pushMu.Lock()
	startupForm := forms[0]
	pushMu.Unlock()
	equal(t, startupForm.Get("token"), tokV1)
	equal(t, startupForm.Get("user"), usrV1)
	equal(t, startupForm.Get("priority"), "0")
	equal(t, startupForm.Get("retry"), "")
	contains(t, startupForm.Get("title"), "[STARTUP]", alerting.LifecycleKey)
	contains(t, startupForm.Get("message"), "program=systemmonitor", "version=0.2.0", "pid=", "listen=http://"+s.ListenAddress())
	if len(s.AlertingStatus().Alerts) != 0 {
		t.Fatalf("expected 0 Alerts entries after startup lifecycle notification, got %+v", s.AlertingStatus().Alerts)
	}

	// 2) Failed SIGHUP reload emits NO notification.
	cfgMu.Lock()
	reloadFail = true
	cfgMu.Unlock()
	sigCh <- syscall.SIGHUP
	waitUntil(t, 3*time.Second, func() bool {
		return strings.Contains(s.AppStatus().LastReloadError, "synthetic config reload error")
	}, "failed SIGHUP error recorded")
	time.Sleep(100 * time.Millisecond)
	pushMu.Lock()
	countAfterFailedReload := len(forms)
	pushMu.Unlock()
	if countAfterFailedReload != 1 {
		t.Fatalf("expected 1 notification after failed SIGHUP, got %d", countAfterFailedReload)
	}

	// 3) Valid SIGHUP reload updates credentials and emits reload notification using NEW credentials (tokV2/usrV2).
	cfgMu.Lock()
	reloadFail = false
	reloadCfg = baseCfg
	reloadCfg.Alerting.PushoverToken = tokV2
	reloadCfg.Alerting.PushoverUser = usrV2
	reloadCfg.Alerting.PushoverPriority = -1
	cfgMu.Unlock()
	sigCh <- syscall.SIGHUP

	waitUntil(t, 3*time.Second, func() bool {
		pushMu.Lock()
		defer pushMu.Unlock()
		return len(forms) >= 2
	}, "valid SIGHUP reload lifecycle notification")

	pushMu.Lock()
	reloadForm := forms[1]
	pushMu.Unlock()
	equal(t, reloadForm.Get("token"), tokV2)
	equal(t, reloadForm.Get("user"), usrV2)
	equal(t, reloadForm.Get("priority"), "-1")
	contains(t, reloadForm.Get("title"), "[RELOAD]", alerting.LifecycleKey)
	contains(t, reloadForm.Get("message"), "configuration reloaded")

	// 4) SIGUSR1 soft restart does NOT emit lifecycle notifications.
	sigCh <- syscall.SIGUSR1
	waitUntil(t, 3*time.Second, func() bool {
		if s.AppStatus().SoftRestartCount != 1 {
			return false
		}
		for _, th := range s.Threads() {
			if th.Restarts < 1 || th.State != service.StateRunning {
				return false
			}
		}
		return true
	}, "SIGUSR1 soft restart completion")
	time.Sleep(100 * time.Millisecond)
	pushMu.Lock()
	countAfterSoftRestart := len(forms)
	pushMu.Unlock()
	if countAfterSoftRestart != 2 {
		t.Fatalf("expected 2 notifications after SIGUSR1 soft restart, got %d", countAfterSoftRestart)
	}

	// 5) Graceful SIGTERM shutdown emits shutdown notification before stopping workers and exits ExitOK (0).
	sigCh <- syscall.SIGTERM
	select {
	case code := <-exitCh:
		if code != service.ExitOK {
			t.Fatalf("expected ExitOK on SIGTERM, got %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for graceful SIGTERM shutdown")
	}

	pushMu.Lock()
	if len(forms) != 3 {
		t.Fatalf("expected 3 notifications after graceful SIGTERM, got %d", len(forms))
	}
	shutdownForm := forms[2]
	pushMu.Unlock()
	equal(t, shutdownForm.Get("token"), tokV2)
	equal(t, shutdownForm.Get("user"), usrV2)
	equal(t, shutdownForm.Get("priority"), "-1")
	contains(t, shutdownForm.Get("title"), "[SHUTDOWN]", alerting.LifecycleKey)
	contains(t, shutdownForm.Get("message"), "shutting down")

	// Verify zero secret leakage in logs.
	logsText := logBuf.String()
	for _, secret := range []string{tokV1, usrV1, tokV2, usrV2} {
		if strings.Contains(logsText, secret) {
			t.Fatalf("secret %q leaked in supervisor logs", secret)
		}
	}

	// Part B: Slow/hanging Pushover endpoint on SIGTERM is bounded by min(5s, max(500ms, shutdownTimeout/2)) -> 500ms and exits ExitOK cleanly.
	blockShutdown := make(chan struct{})
	shutdownHit := make(chan struct{}, 2)
	slowSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body bytes.Buffer
		_, _ = body.ReadFrom(r.Body)
		vals, _ := url.ParseQuery(body.String())
		if strings.Contains(vals.Get("title"), "[SHUTDOWN]") {
			select {
			case shutdownHit <- struct{}{}:
			default:
			}
			select {
			case <-blockShutdown:
			case <-r.Context().Done():
				return
			}
		}
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer func() {
		close(blockShutdown)
		slowSrv.Close()
	}()

	slowCfg := baseCfg
	slowCfg.PIDFile = filepath.Join(dir, "slow-shutdown.pid")
	slowCfg.Database.Path = filepath.Join(dir, "slow-shutdown.db.gz")
	slowCfg.ShutdownTimeout = 1 * time.Second // notifyTimeout = 500ms
	slowSig := make(chan os.Signal, 4)
	slowReady := make(chan *service.Supervisor, 1)
	var slowOut, slowLog syncBuffer

	slowSup := service.NewSupervisor(service.Options{
		Program:            "systemmonitor",
		Version:            "0.2.0",
		Config:             slowCfg,
		ProcRoot:           procDir,
		Stdout:             &slowOut,
		Stderr:             &slowLog,
		Signals:            slowSig,
		PushoverEndpoint:   slowSrv.URL,
		PushoverHTTPClient: slowSrv.Client(),
		OnReady:            func(s *service.Supervisor) { slowReady <- s },
	})
	slowExit := make(chan int, 1)
	go func() { slowExit <- slowSup.Run() }()
	<-slowReady
	time.Sleep(50 * time.Millisecond)

	startTerm := time.Now()
	slowSig <- syscall.SIGTERM
	select {
	case code := <-slowExit:
		if code != service.ExitOK {
			t.Fatalf("expected ExitOK on slow shutdown, got %d", code)
		}
		elapsed := time.Since(startTerm)
		if elapsed > 2500*time.Millisecond {
			t.Fatalf("slow shutdown notification was not bounded: took %v", elapsed)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("slow shutdown hung past bounded notification timeout")
	}

	// Part C: Second SIGTERM during hanging shutdown notification aborts immediately with ExitError (1).
	abortCfg := baseCfg
	abortCfg.PIDFile = filepath.Join(dir, "abort-shutdown.pid")
	abortCfg.Database.Path = filepath.Join(dir, "abort-shutdown.db.gz")
	abortCfg.ShutdownTimeout = 10 * time.Second // notifyTimeout = 5s if not aborted
	abortSig := make(chan os.Signal, 4)
	abortReady := make(chan *service.Supervisor, 1)
	var abortOut, abortLog syncBuffer

	abortSup := service.NewSupervisor(service.Options{
		Program:            "systemmonitor",
		Version:            "0.2.0",
		Config:             abortCfg,
		ProcRoot:           procDir,
		Stdout:             &abortOut,
		Stderr:             &abortLog,
		Signals:            abortSig,
		PushoverEndpoint:   slowSrv.URL,
		PushoverHTTPClient: slowSrv.Client(),
		OnReady:            func(s *service.Supervisor) { abortReady <- s },
	})
	abortExit := make(chan int, 1)
	go func() { abortExit <- abortSup.Run() }()
	<-abortReady
	time.Sleep(50 * time.Millisecond)

	// Drain any previous shutdownHit token before starting Part C.
	for len(shutdownHit) > 0 {
		<-shutdownHit
	}

	abortSig <- syscall.SIGTERM
	select {
	case <-shutdownHit:
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown notification never reached slow server before second SIGTERM")
	}
	abortStart := time.Now()
	abortSig <- syscall.SIGTERM
	select {
	case code := <-abortExit:
		if code != service.ExitError {
			t.Fatalf("expected ExitError on second SIGTERM abort, got %d", code)
		}
		if elapsed := time.Since(abortStart); elapsed > 1500*time.Millisecond {
			t.Fatalf("second SIGTERM did not abort immediately: took %v", elapsed)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for second-SIGTERM immediate abort")
	}

	// Part D: SIGUSR2 exits immediately with ExitHardRestart (75) without emitting a shutdown notification.
	var usr2ShutdownCalls atomic.Int32
	usr2Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body bytes.Buffer
		_, _ = body.ReadFrom(r.Body)
		vals, _ := url.ParseQuery(body.String())
		if strings.Contains(vals.Get("title"), "[SHUTDOWN]") {
			usr2ShutdownCalls.Add(1)
		}
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer usr2Srv.Close()

	usr2Cfg := baseCfg
	usr2Cfg.PIDFile = filepath.Join(dir, "usr2.pid")
	usr2Cfg.Database.Path = filepath.Join(dir, "usr2.db.gz")
	usr2Sig := make(chan os.Signal, 4)
	usr2Ready := make(chan *service.Supervisor, 1)
	var usr2Out, usr2Log syncBuffer

	usr2Sup := service.NewSupervisor(service.Options{
		Program:            "systemmonitor",
		Version:            "0.2.0",
		Config:             usr2Cfg,
		ProcRoot:           procDir,
		Stdout:             &usr2Out,
		Stderr:             &usr2Log,
		Signals:            usr2Sig,
		PushoverEndpoint:   usr2Srv.URL,
		PushoverHTTPClient: usr2Srv.Client(),
		OnReady:            func(s *service.Supervisor) { usr2Ready <- s },
	})
	usr2Exit := make(chan int, 1)
	go func() { usr2Exit <- usr2Sup.Run() }()
	<-usr2Ready

	usr2Sig <- syscall.SIGUSR2
	select {
	case code := <-usr2Exit:
		if code != service.ExitHardRestart {
			t.Fatalf("expected ExitHardRestart (75) on SIGUSR2, got %d", code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for SIGUSR2 hard restart exit 75")
	}
	if usr2ShutdownCalls.Load() != 0 {
		t.Fatalf("expected 0 shutdown notifications on SIGUSR2, got %d", usr2ShutdownCalls.Load())
	}
}

// @satisfies TST-085 PRJ-010 PRJ-020 CTN-020 DES-116 DES-146 DES-148 REQ-061 REQ-129 REQ-130 REQ-131
func TestSupervisorAutoUpdateLiveReloadAndRestartExit75(t *testing.T) {
	realSysMon, realShort := buildLocalTestBinaries(t)
	dir := t.TempDir()
	procDir := syntheticProc(t)

	const (
		tok = "tok-autoupd-secret-111"
		usr = "usr-autoupd-secret-222"
	)

	// Part A: SIGHUP live reload -> proxy check -> atomic replacement -> EventUpdate (Pushover + Web Push + redaction) -> DB flush -> PID release -> exit 75.
	var (
		pushMu        sync.Mutex
		pushoverForms []url.Values
		wpMu          sync.Mutex
		wpUrgencies   []string
		wpPayloads    []alerting.WebPushPayload
		proxyHits     atomic.Int32
	)

	pushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		vals, _ := url.ParseQuery(string(body))
		pushMu.Lock()
		pushoverForms = append(pushoverForms, vals)
		pushMu.Unlock()
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer pushSrv.Close()

	var uaPriv *ecdh.PrivateKey
	var uaAuth []byte
	webPushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urgency := r.Header.Get("Urgency")
		body, _ := io.ReadAll(r.Body)
		decrypted := decryptAES128GCM(t, uaPriv, uaAuth, body)
		var payload alerting.WebPushPayload
		if err := json.Unmarshal(decrypted, &payload); err != nil {
			t.Errorf("unmarshal webpush update payload: %v", err)
		}
		wpMu.Lock()
		wpUrgencies = append(wpUrgencies, urgency)
		wpPayloads = append(wpPayloads, payload)
		wpMu.Unlock()
		w.WriteHeader(http.StatusCreated)
	}))
	defer webPushSrv.Close()

	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits.Add(1)
		_, _ = w.Write([]byte(`{"Version":"v0.3.1"}`))
	}))
	defer proxySrv.Close()

	binDir := filepath.Join(dir, "bin")
	targetSysMon := filepath.Join(binDir, "systemmonitor")
	targetShort := filepath.Join(binDir, "sysmon")
	write(t, targetSysMon, "old-service-bin")
	write(t, targetShort, "old-short-bin")

	pidPath := filepath.Join(dir, "autoupdate.pid")
	dbPath := filepath.Join(dir, "autoupdate.db.gz")
	wpStatePath := filepath.Join(dir, "webpush.json")

	baseCfg := service.DefaultConfig(dir, "")
	baseCfg.PIDFile = pidPath
	baseCfg.SyslogEnabled = false
	baseCfg.HTTPPort = 0
	baseCfg.ShutdownTimeout = 5 * time.Second
	baseCfg.Monitoring.PollInterval = 60 * time.Second
	baseCfg.Monitoring.ResourcesInterval = 60 * time.Second
	baseCfg.Alerting.Enabled = true
	baseCfg.Alerting.PushoverToken = tok
	baseCfg.Alerting.PushoverUser = usr
	baseCfg.Alerting.PushoverPriority = 2 // Must be clamped <= 0 for EventUpdate.
	baseCfg.Alerting.WebPushEnabled = true
	baseCfg.Alerting.WebPushStateFile = wpStatePath
	baseCfg.Database.Path = dbPath
	baseCfg.Database.SaveInterval = 60 * time.Second
	baseCfg.AutoUpdate = updater.Config{
		Enabled:       false, // Start disabled, then enable live via SIGHUP.
		CheckInterval: 300 * time.Second,
	}

	var cfgMu sync.Mutex
	reloadCfg := baseCfg

	sigCh := make(chan os.Signal, 4)
	readyCh := make(chan *service.Supervisor, 1)
	var outBuf, logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Program:            "systemmonitor",
		Version:            "0.3.0",
		Config:             baseCfg,
		ProcRoot:           procDir,
		Stdout:             &outBuf,
		Stderr:             &logBuf,
		Signals:            sigCh,
		PushoverEndpoint:   pushSrv.URL,
		PushoverHTTPClient: pushSrv.Client(),
		WebPushHTTPClient:  webPushSrv.Client(),
		LoadConfig: func() (service.Config, error) {
			cfgMu.Lock()
			defer cfgMu.Unlock()
			return reloadCfg, nil
		},
		AutoUpdateProxyURL:      proxySrv.URL,
		AutoUpdateHTTPClient:    proxySrv.Client(),
		AutoUpdatePlatform:      "linux",
		AutoUpdateCheckInterval: 25 * time.Millisecond,
		AutoUpdateExecutablePath: func() (string, error) {
			return targetSysMon, nil
		},
		AutoUpdateCommandRunner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
			stage := extractEnvValue(env, "GOBIN")
			copyFileBytes(t, realSysMon, filepath.Join(stage, "systemmonitor"), 0o755)
			copyFileBytes(t, realShort, filepath.Join(stage, "sysmon"), 0o755)
			return []byte("installed"), nil
		},
		OnReady: func(s *service.Supervisor) {
			readyCh <- s
		},
	})

	exitCh := make(chan int, 1)
	go func() { exitCh <- sup.Run() }()

	s := <-readyCh
	// Register a Web Push subscriber so both Pushover and Web Push deliver EventUpdate.
	var sub alerting.WebPushSubscription
	uaPriv, uaAuth, sub = makeTestSubscriber(t, webPushSrv.URL+"/svc-upd-sub")
	if _, err := s.SubscribeWebPush(sub); err != nil {
		t.Fatal(err)
	}

	// Verify Supervisor.Threads() strictly remains the 4 canonical workers (PRJ-010, DES-146).
	threads := s.Threads()
	if len(threads) != 4 {
		t.Fatalf("expected exactly 4 canonical workers in Supervisor.Threads(), got %d: %+v", len(threads), threads)
	}
	for i, wantID := range []string{service.WorkerHTTP, service.WorkerREST, service.WorkerMonitoring, service.WorkerAlerting} {
		equal(t, threads[i].ID, wantID)
	}

	// Record a monitoring metric at a distinct past timestamp into storage.Store to verify final DB flush occurs before exit 75.
	sampleTS := time.Now().UTC().Truncate(time.Second).Add(-10 * time.Second)
	s.Storage().Record("cpu.usage_percent", sampleTS, 42.5)

	// Confirm zero proxy hits while disabled.
	time.Sleep(80 * time.Millisecond)
	if proxyHits.Load() != 0 {
		t.Fatalf("expected 0 proxy requests while auto_update disabled, got %d", proxyHits.Load())
	}

	// Live SIGHUP reload enables auto_update and changes interval without changing PID.
	pidBefore := s.AppStatus().PID
	cfgMu.Lock()
	reloadCfg = baseCfg
	reloadCfg.AutoUpdate = updater.Config{
		Enabled:       true,
		CheckInterval: 120 * time.Second,
	}
	cfgMu.Unlock()
	sigCh <- syscall.SIGHUP

	// Wait for supervisor to complete update, emit EventUpdate, flush DB, release PID, and exit 75.
	select {
	case code := <-exitCh:
		if code != service.ExitHardRestart {
			t.Fatalf("expected ExitHardRestart (%d) after auto-update, got %d (logs:\n%s)", service.ExitHardRestart, code, logBuf.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for auto-update exit 75 (logs:\n%s)", logBuf.String())
	}

	// Verify SIGHUP updated AutoUpdater config live and kept PID unchanged.
	if s.AutoUpdater().Config().CheckInterval != 120*time.Second || !s.AutoUpdater().Config().Enabled {
		t.Fatalf("expected live reloaded AutoUpdater config (enabled=true, 120s), got %+v", s.AutoUpdater().Config())
	}
	if s.AppStatus().PID != pidBefore {
		t.Fatalf("PID changed across SIGHUP reload: before=%d after=%d", pidBefore, s.AppStatus().PID)
	}

	// Verify both binaries were atomically replaced with real compiled Go binaries.
	if read(t, targetSysMon) == "old-service-bin" || read(t, targetShort) == "old-short-bin" {
		t.Fatal("expected both systemmonitor and sysmon binaries to be replaced")
	}

	// Verify PID file was released and unlinked.
	if _, err := os.Stat(pidPath); !os.IsNotExist(err) {
		t.Fatalf("expected PID file %s to be unlinked before exit 75, err=%v", pidPath, err)
	}

	// Verify final purged monitoring database was flushed to disk cleanly.
	verifyStore := storage.NewStore(storage.StoreOptions{Config: storage.Config{Path: dbPath, RetentionDays: 30}})
	if err := verifyStore.Load(); err != nil {
		t.Fatalf("failed to load flushed monitoring database after auto-update: %v", err)
	}
	pts := verifyStore.Query("cpu.usage_percent", sampleTS, sampleTS)
	if len(pts) != 1 || pts[0].Value != 42.5 {
		t.Fatalf("expected flushed cpu.usage_percent=42.5 at %d in persisted DB, got %+v", sampleTS.Unix(), pts)
	}

	// Verify EventUpdate notification was delivered to Pushover and Web Push with clamped priority and tag.
	pushMu.Lock()
	var foundPushoverUpdate url.Values
	for _, f := range pushoverForms {
		if strings.Contains(f.Get("title"), "[UPDATE]") {
			foundPushoverUpdate = f
			break
		}
	}
	pushMu.Unlock()
	if foundPushoverUpdate == nil {
		t.Fatalf("expected Pushover [UPDATE] notification, got forms=%+v", pushoverForms)
	}
	equal(t, foundPushoverUpdate.Get("priority"), "0")
	equal(t, foundPushoverUpdate.Get("retry"), "")
	equal(t, foundPushoverUpdate.Get("expire"), "")
	contains(t, foundPushoverUpdate.Get("message"),
		"Event: update",
		"program=systemmonitor",
		"previous_version=0.3.0",
		"new_version=0.3.1",
		"pid="+strconv.Itoa(pidBefore),
		"exit_code=75",
	)

	wpMu.Lock()
	var foundWPUpdate *alerting.WebPushPayload
	var foundWPUrgency string
	for i := range wpPayloads {
		if wpPayloads[i].EventType == alerting.EventUpdate {
			p := wpPayloads[i]
			foundWPUpdate = &p
			foundWPUrgency = wpUrgencies[i]
			break
		}
	}
	wpMu.Unlock()
	if foundWPUpdate == nil {
		t.Fatalf("expected Web Push update notification, got %+v", wpPayloads)
	}
	equal(t, foundWPUrgency, "normal")
	equal(t, foundWPUpdate.Tag, "systemmonitor:service:lifecycle:update")
	contains(t, foundWPUpdate.Body, "0.3.0", "0.3.1", "exit_code=75")

	// Verify completion log and zero secret leakage.
	logsText := logBuf.String()
	contains(t, logsText, "auto-update completed (0.3.0 -> 0.3.1)", "auto-update restart complete (from=0.3.0 to=0.3.1 exit=75)")
	for _, secret := range []string{tok, usr, sub.Keys.Auth, sub.Keys.P256DH} {
		if strings.Contains(logsText, secret) {
			t.Fatalf("secret %q leaked in supervisor auto-update logs", secret)
		}
	}

	// Part B: Service SIGTERM during an in-flight go install cancels the build immediately and exits ExitOK (0).
	inFlightBuild := make(chan struct{})
	buildCanceled := make(chan struct{})
	binDirB := filepath.Join(dir, "binB")
	targetB := filepath.Join(binDirB, "systemmonitor")
	write(t, targetB, "orig-bin-b")

	cfgB := baseCfg
	cfgB.PIDFile = filepath.Join(dir, "cancel-build.pid")
	cfgB.Database.Path = filepath.Join(dir, "cancel-build.db.gz")
	cfgB.Alerting.Enabled = false
	cfgB.AutoUpdate = updater.Config{Enabled: true, CheckInterval: 300 * time.Second}

	sigB := make(chan os.Signal, 4)
	var outB, logB syncBuffer
	supB := service.NewSupervisor(service.Options{
		Program:                  "systemmonitor",
		Version:                  "0.3.0",
		Config:                   cfgB,
		ProcRoot:                 procDir,
		Stdout:                   &outB,
		Stderr:                   &logB,
		Signals:                  sigB,
		AutoUpdateProxyURL:       proxySrv.URL,
		AutoUpdateHTTPClient:     proxySrv.Client(),
		AutoUpdatePlatform:       "linux",
		AutoUpdateCheckInterval:  20 * time.Millisecond,
		AutoUpdateExecutablePath: func() (string, error) { return targetB, nil },
		AutoUpdateCommandRunner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
			close(inFlightBuild)
			<-ctx.Done()
			close(buildCanceled)
			return nil, ctx.Err()
		},
	})
	exitB := make(chan int, 1)
	go func() { exitB <- supB.Run() }()

	select {
	case <-inFlightBuild:
	case <-time.After(3 * time.Second):
		t.Fatal("in-flight go install never started")
	}

	termStart := time.Now()
	sigB <- syscall.SIGTERM
	select {
	case <-buildCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("in-flight go install was not canceled on SIGTERM")
	}
	select {
	case code := <-exitB:
		if code != service.ExitOK {
			t.Fatalf("expected ExitOK when SIGTERM cancels in-flight build, got %d", code)
		}
		if elapsed := time.Since(termStart); elapsed > 2*time.Second {
			t.Fatalf("shutdown took too long after canceling build: %v", elapsed)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for SIGTERM shutdown during in-flight build")
	}
	equal(t, read(t, targetB), "orig-bin-b")

	// Part C: SIGTERM during a hanging EventUpdate notification aborts immediately with ExitError (1).
	updateNotifyHit := make(chan struct{}, 2)
	blockUpdateNotify := make(chan struct{})
	slowUpdatePush := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		vals, _ := url.ParseQuery(string(body))
		if strings.Contains(vals.Get("title"), "[UPDATE]") {
			select {
			case updateNotifyHit <- struct{}{}:
			default:
			}
			select {
			case <-blockUpdateNotify:
			case <-r.Context().Done():
				return
			}
		}
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer func() {
		close(blockUpdateNotify)
		slowUpdatePush.Close()
	}()

	binDirC := filepath.Join(dir, "binC")
	targetC := filepath.Join(binDirC, "systemmonitor")
	write(t, targetC, "orig-bin-c")
	write(t, filepath.Join(binDirC, "sysmon"), "orig-short-c")

	cfgC := baseCfg
	cfgC.PIDFile = filepath.Join(dir, "abort-update-notify.pid")
	cfgC.Database.Path = filepath.Join(dir, "abort-update-notify.db.gz")
	cfgC.ShutdownTimeout = 10 * time.Second
	cfgC.Alerting.WebPushEnabled = false
	cfgC.AutoUpdate = updater.Config{Enabled: true, CheckInterval: 300 * time.Second}

	sigC := make(chan os.Signal, 4)
	var outC, logC syncBuffer
	supC := service.NewSupervisor(service.Options{
		Program:                  "systemmonitor",
		Version:                  "0.3.0",
		Config:                   cfgC,
		ProcRoot:                 procDir,
		Stdout:                   &outC,
		Stderr:                   &logC,
		Signals:                  sigC,
		PushoverEndpoint:         slowUpdatePush.URL,
		PushoverHTTPClient:       slowUpdatePush.Client(),
		AutoUpdateProxyURL:       proxySrv.URL,
		AutoUpdateHTTPClient:     proxySrv.Client(),
		AutoUpdatePlatform:       "linux",
		AutoUpdateCheckInterval:  20 * time.Millisecond,
		AutoUpdateExecutablePath: func() (string, error) { return targetC, nil },
		AutoUpdateCommandRunner: func(ctx context.Context, goBin string, args, env []string) ([]byte, error) {
			stage := extractEnvValue(env, "GOBIN")
			copyFileBytes(t, realSysMon, filepath.Join(stage, "systemmonitor"), 0o755)
			copyFileBytes(t, realShort, filepath.Join(stage, "sysmon"), 0o755)
			return nil, nil
		},
	})
	exitC := make(chan int, 1)
	go func() { exitC <- supC.Run() }()

	select {
	case <-updateNotifyHit:
	case <-time.After(3 * time.Second):
		t.Fatal("EventUpdate notification never reached slow server")
	}
	abortStart := time.Now()
	sigC <- syscall.SIGTERM
	select {
	case code := <-exitC:
		if code != service.ExitError {
			t.Fatalf("expected ExitError on SIGTERM during hanging EventUpdate, got %d", code)
		}
		if elapsed := time.Since(abortStart); elapsed > 1500*time.Millisecond {
			t.Fatalf("SIGTERM did not abort hanging EventUpdate promptly: %v", elapsed)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for SIGTERM abort during EventUpdate")
	}
}

// @satisfies TST-090 PRJ-021 DES-154 REQ-140 REQ-141
func TestSupervisorMultiTargetChecksAndReload(t *testing.T) {
	dir := t.TempDir()
	procDir := syntheticProc(t)

	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer httpSrv.Close()

	checksPath := filepath.Join(dir, "checks.json")
	write(t, checksPath, `{
		"systemd_units": [{"unit": "nginx.service"}, {"unit": "bad.service"}],
		"http_tls": [{"name": "local-api", "url": "`+httpSrv.URL+`", "expected_status": [200]}],
		"dns": [{"name": "stub-ok", "query": "example.test", "mode": "system", "expected_ips": ["192.168.10.10"]}]
	}`)

	initialChecks, err := monitoring.LoadChecksFile(checksPath)
	if err != nil {
		t.Fatal(err)
	}

	baseCfg := service.Config{
		PIDFile:         filepath.Join(dir, "multi.pid"),
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 4 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		Monitoring: monitoring.Config{
			PollInterval:         50 * time.Millisecond,
			SystemctlEnabled:     false,
			ResourcesEnabled:     false,
			ResourcesInterval:    time.Hour,
			ChecksFile:           checksPath,
			Checks:               initialChecks,
			SystemdUnitsEnabled:  true,
			SystemdUnitsInterval: 40 * time.Millisecond,
			HTTPTLSEnabled:       true,
			HTTPTLSInterval:      40 * time.Millisecond,
			DNSEnabled:           true,
			DNSInterval:          40 * time.Millisecond,
			ProbeTimeout:         time.Second,
		},
		Alerting: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			Cooldown:                0,
			RepeatInterval:          0,
			MaxNotificationsPerHour: 20,
			WebPushEnabled:          false,
		},
		Database: storage.Config{
			Path:          filepath.Join(dir, "multi.db.gz"),
			SaveInterval:  time.Hour,
			RetentionDays: 30,
		},
	}

	var (
		cfgMu      sync.Mutex
		reloadCfg  = baseCfg
		reloadFail bool
	)
	sigCh := make(chan os.Signal, 8)
	readyCh := make(chan *service.Supervisor, 1)
	var outBuf, logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Program:  "systemmonitor",
		Version:  "0.3.4",
		Config:   baseCfg,
		ProcRoot: procDir,
		Stdout:   &outBuf,
		Stderr:   &logBuf,
		Signals:  sigCh,
		OnReady: func(s *service.Supervisor) {
			select {
			case readyCh <- s:
			default:
			}
		},
		LoadConfig: func() (service.Config, error) {
			cfgMu.Lock()
			defer cfgMu.Unlock()
			if reloadFail {
				return service.Config{}, errors.New("invalid checks.json")
			}
			spec, lErr := monitoring.LoadChecksFile(checksPath)
			if lErr != nil {
				return service.Config{}, lErr
			}
			c := reloadCfg
			c.Monitoring.Checks = spec
			return c, nil
		},
		CommandRunner: func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
			if len(args) == 2 && args[1] == "nginx.service" {
				return []byte("active\n"), nil, 0, nil
			}
			return []byte("inactive\n"), nil, 3, errors.New("exit status 3")
		},
		DNSSystemLookup: func(ctx context.Context, host string) ([]net.IPAddr, error) {
			return []net.IPAddr{{IP: net.ParseIP("192.168.10.10")}}, nil
		},
	})

	exitCh := make(chan int, 1)
	go func() { exitCh <- sup.Run() }()

	select {
	case <-readyCh:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for supervisor readiness")
	}

	baseURL := "http://" + sup.AppStatus().ListenAddress
	client := &http.Client{Timeout: 3 * time.Second}

	// Wait until bad.service alert fires and nginx.service stays ok independently.
	deadline := time.Now().Add(4 * time.Second)
	var alertSnap alerting.Snapshot
	for time.Now().Before(deadline) {
		alertSnap = sup.AlertingStatus()
		var badFiring, nginxOK bool
		for _, a := range alertSnap.Alerts {
			if a.Key == "systemd_units:bad.service" && a.State == alerting.StateFiring {
				badFiring = true
			}
			if a.Key == "systemd_units:nginx.service" && a.State == alerting.StateOK {
				nginxOK = true
			}
		}
		if badFiring && nginxOK {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if alertSnap.ActiveAlerts < 1 {
		t.Fatalf("expected active alert for bad.service, got %+v", alertSnap)
	}

	// Verify REST /api/v1/monitoring exposes additive per-check checks slice.
	resp, err := client.Get(baseURL + "/api/v1/monitoring")
	if err != nil {
		t.Fatal(err)
	}
	var monPayload struct {
		Monitoring monitoring.Snapshot `json:"monitoring"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&monPayload); err != nil {
		resp.Body.Close()
		t.Fatal(err)
	}
	resp.Body.Close()
	var foundUnits bool
	for _, m := range monPayload.Monitoring.Modules {
		if m.Name == monitoring.SystemdUnitsModuleName && len(m.Checks) == 2 {
			foundUnits = true
		}
	}
	if !foundUnits {
		t.Fatalf("expected systemd_units with 2 checks in /api/v1/monitoring, got %+v", monPayload.Monitoring.Modules)
	}

	// Invalid SIGHUP reload preserves prior 2 checks.
	write(t, checksPath, `{"unknown": true}`)
	sigCh <- syscall.SIGHUP
	time.Sleep(120 * time.Millisecond)
	for _, m := range sup.MonitoringStatus().Modules {
		if m.Name == monitoring.SystemdUnitsModuleName && len(m.Checks) != 2 {
			t.Fatalf("expected prior 2 checks preserved after invalid SIGHUP, got %d", len(m.Checks))
		}
	}

	// Valid SIGHUP reload updates checks to 1 healthy unit.
	write(t, checksPath, `{"systemd_units": [{"unit": "nginx.service"}]}`)
	sigCh <- syscall.SIGHUP
	deadline = time.Now().Add(3 * time.Second)
	updated := false
	for time.Now().Before(deadline) {
		for _, m := range sup.MonitoringStatus().Modules {
			if m.Name == monitoring.SystemdUnitsModuleName && len(m.Checks) == 1 && m.LastSample != nil && m.LastSample.Healthy {
				updated = true
			}
		}
		if updated {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !updated {
		t.Fatalf("expected live SIGHUP reload to update systemd_units checks, got %+v", sup.MonitoringStatus().Modules)
	}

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

// @satisfies TST-094 PRJ-022 DES-160 REQ-142 REQ-144 REQ-145 REQ-146 REQ-147
func TestSupervisorHostNetworkChecksAndReload(t *testing.T) {
	dir := t.TempDir()
	procDir := syntheticProc(t)
	if err := os.MkdirAll(filepath.Join(procDir, "net"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(procDir, "net", "tcp"), "  sl local rem st\n   0: 0100007F:46A1 00000000:0000 0A\n")
	write(t, filepath.Join(procDir, "net", "route"), "Iface\tDestination\tGateway\tFlags\tRefCnt\tUse\tMetric\tMask\tMTU\tWindow\tIRTT\nenp0s6\t00000000\t010A1AAC\t0003\t0\t0\t100\t00000000\t0\t0\t0\n")
	write(t, filepath.Join(procDir, "sys", "net", "ipv4", "ip_forward"), "0\n")

	checksPath := filepath.Join(dir, "p2-checks.json")
	write(t, checksPath, `{
		"sockets": [{"name": "backend", "proto": "tcp", "port": 18081, "loopback_only": true}],
		"network": [{"name": "default-route", "type": "route", "destination": "192.168.20.1", "expected_dev": "enp0s6"}],
		"sysctl": [{"name": "ip_forward", "key": "net.ipv4.ip_forward", "expected": "0"}],
		"disk": [{"name": "boot", "path": "/boot", "max_used_percent": 80}]
	}`)
	initialChecks, err := monitoring.LoadChecksFile(checksPath)
	if err != nil {
		t.Fatal(err)
	}

	cfg := service.Config{
		PIDFile:         filepath.Join(dir, "p2.pid"),
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 4 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		Monitoring: monitoring.Config{
			PollInterval:         50 * time.Millisecond,
			SystemctlEnabled:     false,
			ResourcesEnabled:     false,
			ResourcesInterval:    time.Hour,
			ChecksFile:           checksPath,
			Checks:               initialChecks,
			SystemdUnitsEnabled:  false,
			HTTPTLSEnabled:       false,
			DNSEnabled:           false,
			SocketsEnabled:       true,
			SocketsInterval:      40 * time.Millisecond,
			NetworkEnabled:       true,
			NetworkInterval:      40 * time.Millisecond,
			SysctlEnabled:        true,
			SysctlInterval:       40 * time.Millisecond,
			DiskEnabled:          true,
			DiskInterval:         40 * time.Millisecond,
			ProbeTimeout:         time.Second,
		},
		Alerting: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			MaxNotificationsPerHour: 20,
			WebPushEnabled:          false,
		},
		Database: storage.Config{
			Path:          filepath.Join(dir, "p2.db.gz"),
			SaveInterval:  time.Hour,
			RetentionDays: 30,
		},
	}

	sigCh := make(chan os.Signal, 8)
	readyCh := make(chan *service.Supervisor, 1)
	var outBuf, logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Program:  "systemmonitor",
		Version:  "0.3.4",
		Config:   cfg,
		ProcRoot: procDir,
		Stdout:   &outBuf,
		Stderr:   &logBuf,
		Signals:  sigCh,
		OnReady: func(s *service.Supervisor) {
			select {
			case readyCh <- s:
			default:
			}
		},
		LoadConfig: func() (service.Config, error) {
			spec, lErr := monitoring.LoadChecksFile(checksPath)
			if lErr != nil {
				return service.Config{}, lErr
			}
			c := cfg
			c.Monitoring.Checks = spec
			return c, nil
		},
		DiskStat: func(path string) (monitoring.DiskUsage, error) {
			return monitoring.DiskUsage{TotalBytes: 1000, FreeBytes: 100}, nil // 90% used -> fires >80%
		},
	})

	exitCh := make(chan int, 1)
	go func() { exitCh <- sup.Run() }()
	select {
	case <-readyCh:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for supervisor readiness")
	}

	deadline := time.Now().Add(4 * time.Second)
	var diskFiring, sockOK bool
	for time.Now().Before(deadline) {
		for _, a := range sup.AlertingStatus().Alerts {
			if a.Key == "disk:boot" && a.State == alerting.StateFiring {
				diskFiring = true
			}
			if a.Key == "sockets:backend" && a.State == alerting.StateOK {
				sockOK = true
			}
		}
		if diskFiring && sockOK {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !diskFiring || !sockOK {
		t.Fatalf("expected disk:boot firing and sockets:backend ok; alerts=%+v", sup.AlertingStatus().Alerts)
	}

	// Reload raising disk threshold to 95% resolves disk:boot cleanly.
	write(t, checksPath, `{
		"sockets": [{"name": "backend", "proto": "tcp", "port": 18081, "loopback_only": true}],
		"disk": [{"name": "boot", "path": "/boot", "max_used_percent": 95}]
	}`)
	sigCh <- syscall.SIGHUP
	deadline = time.Now().Add(3 * time.Second)
	resolved := false
	for time.Now().Before(deadline) {
		for _, a := range sup.AlertingStatus().Alerts {
			if a.Key == "disk:boot" && a.State == alerting.StateOK {
				resolved = true
			}
		}
		if resolved {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !resolved {
		t.Fatalf("expected disk:boot resolved after SIGHUP reload, got %+v", sup.AlertingStatus().Alerts)
	}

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

// @satisfies TST-097 PRJ-023 DES-163 REQ-148 REQ-150 REQ-151
func TestSupervisorNTPAndFilesChecksAndReload(t *testing.T) {
	dir := t.TempDir()
	procDir := syntheticProc(t)
	rebootFlag := filepath.Join(dir, "reboot-required")
	write(t, rebootFlag, "restart\n")
	statusPath := filepath.Join(dir, "backup-status.json")
	write(t, statusPath, `{"ok": false, "failures": 1}`)

	checksPath := filepath.Join(dir, "p3-checks.json")
	write(t, checksPath, `{
		"ntp": {"max_offset_ms": 50},
		"files": [
			{"name": "reboot-info", "path": "`+rebootFlag+`", "mode": "must_not_exist", "skip_alerting": true},
			{"name": "backup", "path": "`+statusPath+`", "mode": "json_status", "json_assertions": [{"field": "ok", "equals": true}]}
		]
	}`)
	initialChecks, err := monitoring.LoadChecksFile(checksPath)
	if err != nil {
		t.Fatal(err)
	}

	cfg := service.Config{
		PIDFile:         filepath.Join(dir, "p3.pid"),
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 4 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		Monitoring: monitoring.Config{
			PollInterval:         50 * time.Millisecond,
			SystemctlEnabled:     false,
			ResourcesEnabled:     false,
			ResourcesInterval:    time.Hour,
			ChecksFile:           checksPath,
			Checks:               initialChecks,
			SystemdUnitsEnabled:  false,
			HTTPTLSEnabled:       false,
			DNSEnabled:           false,
			SocketsEnabled:       false,
			NetworkEnabled:       false,
			SysctlEnabled:        false,
			DiskEnabled:          false,
			NTPEnabled:           true,
			NTPInterval:          40 * time.Millisecond,
			FilesEnabled:         true,
			FilesInterval:        40 * time.Millisecond,
			ProbeTimeout:         time.Second,
		},
		Alerting: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			MaxNotificationsPerHour: 20,
			WebPushEnabled:          false,
		},
		Database: storage.Config{
			Path:          filepath.Join(dir, "p3.db.gz"),
			SaveInterval:  time.Hour,
			RetentionDays: 30,
		},
	}

	sigCh := make(chan os.Signal, 8)
	readyCh := make(chan *service.Supervisor, 1)
	var outBuf, logBuf syncBuffer

	sup := service.NewSupervisor(service.Options{
		Program:  "systemmonitor",
		Version:  "0.3.4",
		Config:   cfg,
		ProcRoot: procDir,
		Stdout:   &outBuf,
		Stderr:   &logBuf,
		Signals:  sigCh,
		OnReady: func(s *service.Supervisor) {
			select {
			case readyCh <- s:
			default:
			}
		},
		LoadConfig: func() (service.Config, error) {
			spec, lErr := monitoring.LoadChecksFile(checksPath)
			if lErr != nil {
				return service.Config{}, lErr
			}
			c := cfg
			c.Monitoring.Checks = spec
			return c, nil
		},
		NTPStatus: func() (monitoring.NTPClockStatus, error) {
			return monitoring.NTPClockStatus{Synced: true, OffsetMs: 0.4, MaxErrorMs: 5.0}, nil
		},
	})

	exitCh := make(chan int, 1)
	go func() { exitCh <- sup.Run() }()
	select {
	case <-readyCh:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for supervisor readiness")
	}

	deadline := time.Now().Add(4 * time.Second)
	var backupFiring, ntpOK bool
	for time.Now().Before(deadline) {
		for _, a := range sup.AlertingStatus().Alerts {
			if a.Key == "files:backup" && a.State == alerting.StateFiring {
				backupFiring = true
			}
			if a.Key == "ntp:kernel" && a.State == alerting.StateOK {
				ntpOK = true
			}
			if a.Key == "files:reboot-info" {
				t.Fatalf("skip_alerting check files:reboot-info must not enter alerting state: %+v", a)
			}
		}
		if backupFiring && ntpOK {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !backupFiring || !ntpOK {
		t.Fatalf("expected files:backup firing and ntp:kernel ok; alerts=%+v", sup.AlertingStatus().Alerts)
	}

	// Fix backup status JSON and trigger live SIGHUP -> files:backup resolves.
	write(t, statusPath, `{"ok": true, "failures": 0}`)
	sigCh <- syscall.SIGHUP
	deadline = time.Now().Add(3 * time.Second)
	resolved := false
	for time.Now().Before(deadline) {
		for _, a := range sup.AlertingStatus().Alerts {
			if a.Key == "files:backup" && a.State == alerting.StateOK {
				resolved = true
			}
		}
		if resolved {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !resolved {
		t.Fatalf("expected files:backup resolved after status fix and SIGHUP, got %+v", sup.AlertingStatus().Alerts)
	}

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

// @satisfies TST-100 PRJ-024 DES-166 REQ-156 REQ-157
func TestSupervisorCertificatesEndToEndAndSIGHUP(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()
	caCert, caKey, caPool := makeTestCA(t, now)

	expiringBundle := makeTestSignedLeaf(t, caCert, caKey, caPool, 0x201, "pem.test", []string{"pem.test"}, nil, now.Add(-24*time.Hour), now.Add(3*24*time.Hour))
	expiredBundle := makeTestSignedLeaf(t, caCert, caKey, caPool, 0x202, "pem.test", []string{"pem.test"}, nil, now.Add(-30*24*time.Hour), now.Add(-2*24*time.Hour))
	validBundle := makeTestSignedLeaf(t, caCert, caKey, caPool, 0x203, "pem.test", []string{"pem.test"}, nil, now.Add(-24*time.Hour), now.Add(30*24*time.Hour))
	tlsBundle := makeTestSignedLeaf(t, caCert, caKey, caPool, 0x204, "edge.test", []string{"edge.test"}, []net.IP{net.ParseIP("127.0.0.1")}, now.Add(-24*time.Hour), now.Add(45*24*time.Hour))

	tlsAddr, stopTLS := startLocalTLSServer(t, tlsBundle.tlsCert)
	defer stopTLS()

	pemPath := filepath.Join(dir, "service.pem")
	write(t, pemPath, string(expiringBundle.certPEM))

	checksPath := filepath.Join(dir, "checks.json")
	write(t, checksPath, `{
		"certificates": [
			{"name": "local-cert", "source": "pem_file", "path": "`+pemPath+`"},
			{"name": "edge-tls", "source": "tls", "target": "`+tlsAddr+`", "server_name": "edge.test", "skip_alerting": true}
		]
	}`)
	initialSpec, err := monitoring.LoadChecksFile(checksPath)
	if err != nil {
		t.Fatal(err)
	}

	var (
		pushMu sync.Mutex
		forms  []url.Values
	)
	pushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		vals, _ := url.ParseQuery(string(body))
		pushMu.Lock()
		forms = append(forms, vals)
		pushMu.Unlock()
		_, _ = w.Write([]byte(`{"status":1}`))
	}))
	defer pushSrv.Close()

	hasPushMessage := func(substr string) bool {
		pushMu.Lock()
		defer pushMu.Unlock()
		for _, f := range forms {
			if strings.Contains(f.Get("message"), substr) || strings.Contains(f.Get("title"), substr) {
				return true
			}
		}
		return false
	}

	var cfgMu sync.Mutex
	warnDays := 7
	cfg := service.Config{
		PIDFile:         filepath.Join(dir, "sysmon.pid"),
		SyslogEnabled:   false,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 5 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        0,
		Monitoring: monitoring.Config{
			PollInterval:         100 * time.Millisecond,
			CertificatesEnabled:  true,
			CertificatesInterval: 80 * time.Millisecond,
			CertificatesWarnDays: 7,
			ChecksFile:           checksPath,
			Checks:               initialSpec,
			ProbeTimeout:         2 * time.Second,
		},
		Alerting: alerting.Config{
			Enabled:                 true,
			FailThreshold:           1,
			RecoveryThreshold:       1,
			Cooldown:                5 * time.Minute,
			RepeatInterval:          0,
			MaxNotificationsPerHour: 20,
			PushoverToken:           "svc-cert-token",
			PushoverUser:            "svc-cert-user",
			PushoverPriority:        0,
			WebPushEnabled:          false,
		},
		Database: storage.Config{
			Path:          filepath.Join(dir, "db.gz"),
			SaveInterval:  time.Minute,
			RetentionDays: 7,
		},
		AutoUpdate: updater.Config{Enabled: false, CheckInterval: 5 * time.Minute},
	}

	sigCh := make(chan os.Signal, 4)
	readyCh := make(chan *service.Supervisor, 1)
	sup := service.NewSupervisor(service.Options{
		Version:             "0.3.1",
		Config:              cfg,
		ProcRoot:            syntheticProc(t),
		Stdout:              &syncBuffer{},
		Stderr:              &syncBuffer{},
		Signals:             sigCh,
		OnReady:             func(s *service.Supervisor) { readyCh <- s },
		PushoverEndpoint:    pushSrv.URL,
		PushoverHTTPClient:  pushSrv.Client(),
		CertificatesRootCAs: caPool,
		LoadConfig: func() (service.Config, error) {
			spec, lErr := monitoring.LoadChecksFile(checksPath)
			if lErr != nil {
				return service.Config{}, lErr
			}
			cfgMu.Lock()
			wd := warnDays
			cfgMu.Unlock()
			c := cfg
			c.Monitoring.CertificatesWarnDays = wd
			c.Monitoring.Checks = spec
			return c, nil
		},
	})

	exitCh := make(chan int, 1)
	go func() { exitCh <- sup.Run() }()
	s := <-readyCh

	// 1) Wait for expiring Pushover notification and verify /api/v1/monitoring & /api/v1/status expose CertificateInfo.
	waitUntil(t, 4*time.Second, func() bool {
		return hasPushMessage("State: expiring")
	}, "expiring certificate Pushover notification")

	addr := s.ListenAddress()
	for _, ep := range []string{"/api/v1/monitoring", "/api/v1/status"} {
		resp, gErr := http.Get("http://" + addr + ep)
		if gErr != nil {
			t.Fatalf("GET %s failed: %v", ep, gErr)
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		body := string(raw)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s returned %d", ep, resp.StatusCode)
		}
		contains(t, body, `"certificates"`, `"local-cert"`, `"edge-tls"`, `"expiring"`, `"not_after"`, `"days_remaining"`)
		if strings.Contains(body, "PRIVATE KEY") || strings.Contains(body, "svc-cert-token") {
			t.Fatalf("unexpected secret leakage in %s", ep)
		}
	}

	// 2) Replace PEM with expired certificate -> distinct expired escalation fires despite 5m cooldown and RepeatInterval==0.
	write(t, pemPath, string(expiredBundle.certPEM))
	waitUntil(t, 4*time.Second, func() bool {
		return hasPushMessage("State: expired")
	}, "expired certificate escalation notification")

	// 3) Replace PEM with valid 30d certificate and raise warn_days via SIGHUP to 10 -> resolves cleanly and reflects warn_days=10.
	write(t, pemPath, string(validBundle.certPEM))
	cfgMu.Lock()
	warnDays = 10
	cfgMu.Unlock()
	sigCh <- syscall.SIGHUP

	waitUntil(t, 4*time.Second, func() bool {
		if !hasPushMessage("[RESOLVED]") {
			return false
		}
		for _, mod := range s.MonitoringStatus().Modules {
			if mod.Name == monitoring.CertificatesModuleName {
				for _, chk := range mod.Checks {
					if chk.Key == "certificates:local-cert" && chk.Certificate != nil &&
						chk.Certificate.Status == monitoring.CertStatusValid && chk.Certificate.WarnDays == 10 {
						return true
					}
				}
			}
		}
		return false
	}, "certificate renewal resolved and SIGHUP warn_days=10 propagation")

	// Confirm skip_alerting TLS check never entered alerting keys.
	for _, a := range s.AlertingStatus().Alerts {
		if a.Key == "certificates:edge-tls" {
			t.Fatalf("skip_alerting check certificates:edge-tls must not enter alerting state: %+v", a)
		}
	}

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
