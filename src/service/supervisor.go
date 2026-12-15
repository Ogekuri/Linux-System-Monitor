package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/sysinfo"
	"github.com/Ogekuri/Linux-System-Monitor/src/web"
)

// Exit status constants returned by Supervisor.Run.
// @brief Define standard service exit status codes.
// @details ExitHardRestart (75) triggers systemd RestartForceExitStatus=75.
// @satisfies DES-116 REQ-060 REQ-066 REQ-067
const (
	ExitOK          = 0
	ExitError       = 1
	ExitHardRestart = 75
)

// Worker identifier constants for the four supervised service threads.
// @brief Identify the four canonical supervised worker threads.
// @details Ordered deterministically in status snapshots.
// @satisfies PRJ-010 DES-112 REQ-061
const (
	WorkerHTTP        = "http-server"
	WorkerREST        = "rest-server"
	WorkerDataCapture = "data-capture"
	WorkerAlerting    = "alerting"
)

// Worker lifecycle state constants.
// @brief Enumerate supervised worker lifecycle states.
// @details Reported in REST API snapshots and logged on transitions.
// @satisfies DES-112 REQ-061
const (
	StateStopped    = "stopped"
	StateStarting   = "starting"
	StateRunning    = "running"
	StateStandby    = "standby"
	StateRestarting = "restarting"
	StateStopping   = "stopping"
	StateError      = "error"
)

// ConfigLoader reloads and validates the runtime Config on SIGHUP and SIGUSR1.
// @brief Supply live configuration reloading to the supervisor.
// @details Injected by the CLI package to avoid circular imports.
// @satisfies REQ-064 REQ-065
type ConfigLoader func() (Config, error)

// Options configures a Supervisor instance.
// @brief Configure supervisor version, initial config, hooks, and signal injection.
// @details Optional Signals, OnReady, and WorkerHooks enable deterministic testing without global state.
// @satisfies DES-105 DES-112 REQ-060
type Options struct {
	Program     string
	Version     string
	Config      Config
	LoadConfig  ConfigLoader
	ProcRoot    string
	Stderr      io.Writer
	Signals     chan os.Signal
	OnReady     func(*Supervisor)
	WorkerHooks map[string]func(context.Context) error
}

type workerSlot struct {
	snapshot web.ThreadSnapshot
	cancel   context.CancelFunc
	server   *http.Server
	listener net.Listener
	done     chan struct{}
}

// Supervisor orchestrates the four service workers, PID file, syslog logger, and OS signals.
// @brief Coordinate four supervised goroutines and signal-driven lifecycle transitions.
// @details Thread-safe implementation of web.StatusProvider with mutex-protected worker registry and WaitGroup tracking.
// @satisfies PRJ-010 CTN-005 CTN-014 DES-105 DES-112 REQ-060 REQ-061 REQ-064 REQ-065 REQ-066 REQ-067
type Supervisor struct {
	opts      Options
	collector *sysinfo.Collector

	mu               sync.RWMutex
	cfg              Config
	logger           *Logger
	pidFile          *PIDFile
	startedAt        time.Time
	reloadCount      int
	softRestartCount int
	lastReloadAt     time.Time
	lastReloadError  string
	httpAddr         string
	restAddr         string
	workerOrder      []string
	workers          map[string]*workerSlot
	wg               sync.WaitGroup
}

// NewSupervisor creates a Supervisor initialized with the four canonical worker slots.
// @brief Construct a new service Supervisor.
// @details Complexity: O(1). Side effects: none until Run is called.
// @param opts Supervisor configuration and optional test hooks.
// @return Initialized Supervisor pointer.
// @satisfies DES-105 DES-112 REQ-060 REQ-061
func NewSupervisor(opts Options) *Supervisor {
	if opts.Program == "" {
		opts.Program = "systemmonitor"
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}
	order := []string{WorkerHTTP, WorkerREST, WorkerDataCapture, WorkerAlerting}
	workers := map[string]*workerSlot{
		WorkerHTTP: {
			snapshot: web.ThreadSnapshot{
				ID:          WorkerHTTP,
				Name:        "HTTP Server",
				Implemented: true,
				State:       StateStopped,
			},
		},
		WorkerREST: {
			snapshot: web.ThreadSnapshot{
				ID:          WorkerREST,
				Name:        "REST API Server",
				Implemented: true,
				State:       StateStopped,
			},
		},
		WorkerDataCapture: {
			snapshot: web.ThreadSnapshot{
				ID:          WorkerDataCapture,
				Name:        "Data-Capture and Monitoring",
				Implemented: false,
				State:       StateStopped,
				Detail:      "future module not yet implemented",
			},
		},
		WorkerAlerting: {
			snapshot: web.ThreadSnapshot{
				ID:          WorkerAlerting,
				Name:        "Alerting",
				Implemented: false,
				State:       StateStopped,
				Detail:      "future module not yet implemented",
			},
		},
	}
	return &Supervisor{
		opts:        opts,
		collector:   sysinfo.NewCollector(opts.ProcRoot),
		cfg:         opts.Config,
		workerOrder: order,
		workers:     workers,
	}
}

// Run starts the service, supervises all four workers, handles OS signals, and returns the exit code.
// @brief Execute the supervised service lifecycle until terminated.
// @details Acquires the PID lock, launches all four workers, handles SIGHUP/SIGUSR1/SIGTERM/SIGINT/SIGUSR2, and cleans up resources.
// @return ExitOK (0) on graceful shutdown, ExitHardRestart (75) on SIGUSR2, or ExitError (1) on startup failure or forced abort.
// @satisfies PRJ-010 DES-110 DES-111 DES-112 DES-119 REQ-060 REQ-061 REQ-062 REQ-063 REQ-064 REQ-065 REQ-066 REQ-067
func (s *Supervisor) Run() int {
	s.mu.Lock()
	cfg := s.cfg
	s.startedAt = time.Now().UTC()
	s.mu.Unlock()

	if err := cfg.Validate(); err != nil {
		_, _ = fmt.Fprintln(s.opts.Stderr, "Error:", err)
		return ExitError
	}

	logger := NewLogger(cfg.SyslogEnabled, cfg.SyslogTag, cfg.SyslogFacility, s.opts.Stderr)
	s.setLogger(logger)
	defer func() {
		if l := s.getLogger(); l != nil {
			_ = l.Close()
		}
	}()

	pidFile, err := AcquirePIDFile(cfg.PIDFile, os.Getpid())
	if err != nil {
		logger.Error("service startup failed: %v", err)
		return ExitError
	}
	s.mu.Lock()
	s.pidFile = pidFile
	s.mu.Unlock()
	defer func() {
		_ = pidFile.Release()
	}()

	logger.Info("starting %s version=%s pid=%d pid_file=%s", s.opts.Program, s.opts.Version, pidFile.PID(), pidFile.Path())

	if err := s.startAll(false); err != nil {
		logger.Error("failed to start service workers: %v", err)
		s.abortAll()
		return ExitError
	}

	sigCh := s.opts.Signals
	if sigCh == nil {
		sigCh = make(chan os.Signal, 4)
		signal.Notify(sigCh, syscall.SIGHUP, syscall.SIGUSR1, syscall.SIGUSR2, syscall.SIGTERM, syscall.SIGINT)
		defer signal.Stop(sigCh)
	}

	if s.opts.OnReady != nil {
		s.opts.OnReady(s)
	}

	for sig := range sigCh {
		switch sig {
		case syscall.SIGHUP:
			s.handleReload()
		case syscall.SIGUSR1:
			s.handleSoftRestart()
		case syscall.SIGUSR2:
			s.getLogger().Warning("received SIGUSR2: performing hard restart (exit %d)", ExitHardRestart)
			s.abortAll()
			if err := pidFile.Release(); err != nil {
				s.getLogger().Error("pid file release error during hard restart: %v", err)
			}
			return ExitHardRestart
		case syscall.SIGTERM, syscall.SIGINT:
			s.getLogger().Info("received %v: initiating graceful shutdown", sig)
			code := s.handleGracefulShutdown(sigCh)
			if err := pidFile.Release(); err != nil {
				s.getLogger().Error("pid file release error during shutdown: %v", err)
			}
			s.getLogger().Info("service shutdown complete (exit %d)", code)
			return code
		}
	}

	s.stopAll(s.currentConfig().ShutdownTimeout, StateStopped)
	return ExitOK
}

// AppStatus implements web.StatusProvider returning current service metadata.
// @brief Return a thread-safe snapshot of application status.
// @details Complexity: O(1). Side effects: none.
// @return web.AppStatusSnapshot reflecting live counters and bound addresses.
// @satisfies PRJ-012 REQ-069 REQ-071
func (s *Supervisor) AppStatus() web.AppStatusSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pid := os.Getpid()
	pidPath := s.cfg.PIDFile
	if s.pidFile != nil {
		pid = s.pidFile.PID()
		pidPath = s.pidFile.Path()
	}
	var lastReload string
	if !s.lastReloadAt.IsZero() {
		lastReload = s.lastReloadAt.UTC().Format(time.RFC3339)
	}
	return web.AppStatusSnapshot{
		Program:          s.opts.Program,
		Version:          s.opts.Version,
		PID:              pid,
		PIDFile:          pidPath,
		StartedAt:        s.startedAt.UTC().Format(time.RFC3339),
		UptimeSeconds:    time.Since(s.startedAt).Seconds(),
		ReloadCount:      s.reloadCount,
		SoftRestartCount: s.softRestartCount,
		LastReloadAt:     lastReload,
		LastReloadError:  s.lastReloadError,
		HTTPAddress:      s.httpAddr,
		RESTAddress:      s.restAddr,
	}
}

// Threads implements web.StatusProvider returning snapshots of all four workers.
// @brief Return ordered status snapshots for all four supervised workers.
// @details Complexity: O(1) over four workers. Side effects: none.
// @return Slice of four web.ThreadSnapshot entries.
// @satisfies PRJ-012 DES-112 REQ-061 REQ-069
func (s *Supervisor) Threads() []web.ThreadSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]web.ThreadSnapshot, 0, len(s.workerOrder))
	for _, id := range s.workerOrder {
		out = append(out, s.workers[id].snapshot)
	}
	return out
}

// SystemMetrics implements web.StatusProvider collecting live Linux host metrics.
// @brief Collect host CPU, load, memory, and uptime metrics.
// @details Delegates to sysinfo.Collector.
// @return sysinfo.SystemMetrics snapshot or error.
// @satisfies PRJ-012 DES-106 REQ-070
func (s *Supervisor) SystemMetrics() (sysinfo.SystemMetrics, error) {
	return s.collector.Collect()
}

// CORSOrigin implements web.StatusProvider returning the active CORS origin.
// @brief Resolve the active CORS origin from current config and bound HTTP address.
// @details Automatically derives http://<bound-http-addr> when rest_server:cors-origin is empty.
// @return Configured or auto-derived CORS origin string.
// @satisfies REQ-059 REQ-069
func (s *Supervisor) CORSOrigin() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cfg.CORSOrigin != "" {
		return s.cfg.CORSOrigin
	}
	if s.httpAddr != "" {
		return "http://" + s.httpAddr
	}
	return ResolveCORSOrigin("", s.cfg.HTTPHost, s.cfg.HTTPPort)
}

// Now implements web.StatusProvider returning the current UTC time.
// @brief Return the current UTC timestamp.
// @details Complexity: O(1).
// @return Current time.Time in UTC.
// @satisfies REQ-069
func (s *Supervisor) Now() time.Time {
	return time.Now().UTC()
}

// HTTPAddress returns the actual bound host:port of the HTTP server.
// @brief Return the live bound HTTP address.
// @details Useful when binding port 0 in tests or inspecting runtime endpoints.
// @return Bound host:port string.
// @satisfies REQ-068
func (s *Supervisor) HTTPAddress() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.httpAddr
}

// RESTAddress returns the actual bound host:port of the REST server.
// @brief Return the live bound REST address.
// @details Useful when binding port 0 in tests or inspecting runtime endpoints.
// @return Bound host:port string.
// @satisfies REQ-069
func (s *Supervisor) RESTAddress() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.restAddr
}

// @brief Return a copy of the active Config under read lock.
func (s *Supervisor) currentConfig() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

// @brief Return the active Logger under read lock.
func (s *Supervisor) getLogger() *Logger {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.logger
}

// @brief Swap the active Logger safely under write lock.
func (s *Supervisor) setLogger(l *Logger) {
	s.mu.Lock()
	old := s.logger
	s.logger = l
	s.mu.Unlock()
	if old != nil && old != l {
		_ = old.Close()
	}
}

// @brief Update a worker's observable state and log the transition.
// @satisfies DES-112 REQ-061 REQ-063
func (s *Supervisor) setWorkerState(id, state, detail, errMsg string) {
	now := time.Now().UTC().Format(time.RFC3339)
	s.mu.Lock()
	slot := s.workers[id]
	slot.snapshot.State = state
	slot.snapshot.UpdatedAt = now
	if state == StateRunning || state == StateStandby {
		slot.snapshot.StartedAt = now
	}
	if detail != "" {
		slot.snapshot.Detail = detail
	}
	slot.snapshot.LastError = errMsg
	s.mu.Unlock()
	if l := s.getLogger(); l != nil {
		if errMsg != "" {
			l.Error("worker=%s state=%s err=%s", id, state, errMsg)
		} else {
			l.Info("worker=%s state=%s detail=%s", id, state, detail)
		}
	}
}

// @brief Launch all four supervised workers in canonical order.
// @satisfies DES-112 REQ-061
func (s *Supervisor) startAll(isRestart bool) error {
	// Start REST first so HTTP /config.json immediately sees the live REST bind address.
	order := []string{WorkerREST, WorkerHTTP, WorkerDataCapture, WorkerAlerting}
	for _, id := range order {
		if err := s.startWorker(id, isRestart); err != nil {
			return err
		}
	}
	return nil
}

// @brief Launch one named worker goroutine with panic recovery and state tracking.
// @satisfies DES-112 REQ-061 REQ-068 REQ-069
func (s *Supervisor) startWorker(id string, isRestart bool) error {
	cfg := s.currentConfig()
	if isRestart {
		s.mu.Lock()
		s.workers[id].snapshot.Restarts++
		s.mu.Unlock()
	}
	s.setWorkerState(id, StateStarting, "initializing worker", "")

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	switch id {
	case WorkerHTTP:
		return s.startServerWorker(id, cfg.HTTPAddr(), web.NewHTTPHandler(s.httpRuntimeConfig), ctx, cancel, done)
	case WorkerREST:
		return s.startServerWorker(id, cfg.RESTAddr(), web.NewRESTHandler(s), ctx, cancel, done)
	case WorkerDataCapture, WorkerAlerting:
		s.startStandbyWorker(id, ctx, cancel, done)
		return nil
	default:
		cancel()
		return fmt.Errorf("unknown worker id: %s", id)
	}
}

// @brief Bind a TCP listener and launch a supervised HTTP or REST server goroutine.
// @satisfies DES-112 REQ-068 REQ-069
func (s *Supervisor) startServerWorker(id, bindAddr string, handler http.Handler, ctx context.Context, cancel context.CancelFunc, done chan struct{}) error {
	ln, err := net.Listen("tcp", bindAddr)
	if err != nil {
		cancel()
		s.setWorkerState(id, StateError, "listener bind failed", err.Error())
		return fmt.Errorf("bind %s on %s: %w", id, bindAddr, err)
	}
	actualAddr := ln.Addr().String()
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	s.mu.Lock()
	slot := s.workers[id]
	slot.cancel = cancel
	slot.server = srv
	slot.listener = ln
	slot.done = done
	if id == WorkerHTTP {
		s.httpAddr = actualAddr
	} else if id == WorkerREST {
		s.restAddr = actualAddr
	}
	s.mu.Unlock()

	s.setWorkerState(id, StateRunning, "listening on "+actualAddr, "")

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer close(done)
		defer s.recoverWorkerPanic(id)

		if hook := s.workerHook(id); hook != nil {
			if err := hook(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.setWorkerState(id, StateError, "hook failed", err.Error())
			}
			_ = srv.Close()
			return
		}

		err := srv.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.setWorkerState(id, StateError, "server exited with error", err.Error())
			return
		}
		s.markStoppedIfNotRestarting(id)
	}()
	return nil
}

// @brief Launch a structured standby goroutine for future modules (data-capture, alerting).
// @satisfies DES-112 REQ-061
func (s *Supervisor) startStandbyWorker(id string, ctx context.Context, cancel context.CancelFunc, done chan struct{}) {
	s.mu.Lock()
	slot := s.workers[id]
	slot.cancel = cancel
	slot.server = nil
	slot.listener = nil
	slot.done = done
	s.mu.Unlock()

	ready := make(chan struct{})
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer close(done)
		defer s.recoverWorkerPanic(id)

		if hook := s.workerHook(id); hook != nil {
			close(ready)
			if err := hook(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.setWorkerState(id, StateError, "worker error", err.Error())
				return
			}
			s.markStoppedIfNotRestarting(id)
			return
		}

		s.setWorkerState(id, StateStandby, "standby (future module not yet implemented)", "")
		close(ready)
		<-ctx.Done()
		s.markStoppedIfNotRestarting(id)
	}()
	<-ready
}

// @brief Recover panics inside a worker goroutine and record StateError.
// @satisfies DES-112
func (s *Supervisor) recoverWorkerPanic(id string) {
	if r := recover(); r != nil {
		s.setWorkerState(id, StateError, "recovered from worker panic", fmt.Sprintf("panic: %v", r))
	}
}

// @brief Return an optional injected worker test hook.
func (s *Supervisor) workerHook(id string) func(context.Context) error {
	if s.opts.WorkerHooks == nil {
		return nil
	}
	return s.opts.WorkerHooks[id]
}

// @brief Transition a finished worker to StateStopped unless a restart is in progress.
func (s *Supervisor) markStoppedIfNotRestarting(id string) {
	s.mu.RLock()
	cur := s.workers[id].snapshot.State
	s.mu.RUnlock()
	if cur != StateRestarting && cur != StateError {
		s.setWorkerState(id, StateStopped, "worker stopped", "")
	}
}

// @brief Provide current runtime HTTP UI configuration pointing to the live REST server.
// @satisfies REQ-068
func (s *Supervisor) httpRuntimeConfig() web.HTTPConfig {
	s.mu.RLock()
	restAddr := s.restAddr
	if restAddr == "" {
		restAddr = s.cfg.RESTAddr()
	}
	s.mu.RUnlock()
	return web.HTTPConfig{
		RestBaseURL:       "http://" + restAddr,
		RefreshIntervalMs: 2000,
	}
}

// @brief Gracefully stop one worker within timeout.
// @satisfies DES-112 REQ-064 REQ-065 REQ-066
func (s *Supervisor) stopWorker(id string, timeout time.Duration, targetState string) {
	s.mu.Lock()
	slot := s.workers[id]
	srv := slot.server
	cancel := slot.cancel
	done := slot.done
	slot.server = nil
	slot.listener = nil
	slot.cancel = nil
	slot.done = nil
	s.mu.Unlock()

	if done == nil {
		return
	}
	if targetState != "" {
		s.setWorkerState(id, targetState, "stopping worker", "")
	}
	if srv != nil {
		ctx, shutCancel := context.WithTimeout(context.Background(), timeout)
		if err := srv.Shutdown(ctx); err != nil {
			_ = srv.Close()
		}
		shutCancel()
	}
	if cancel != nil {
		cancel()
	}
	<-done
}

// @brief Gracefully stop all four workers within timeout.
// @satisfies DES-112 REQ-065 REQ-066
func (s *Supervisor) stopAll(timeout time.Duration, targetState string) {
	var stopWG sync.WaitGroup
	for _, id := range s.workerOrder {
		id := id
		stopWG.Add(1)
		go func() {
			defer stopWG.Done()
			s.stopWorker(id, timeout, targetState)
		}()
	}
	stopWG.Wait()
	s.wg.Wait()
}

// @brief Immediately close all servers and cancel all workers without waiting for drain.
// @satisfies REQ-066 REQ-067
func (s *Supervisor) abortAll() {
	s.mu.Lock()
	var servers []*http.Server
	var cancels []context.CancelFunc
	for _, id := range s.workerOrder {
		slot := s.workers[id]
		if slot.server != nil {
			servers = append(servers, slot.server)
			slot.server = nil
			slot.listener = nil
		}
		if slot.cancel != nil {
			cancels = append(cancels, slot.cancel)
			slot.cancel = nil
		}
		slot.done = nil
	}
	s.mu.Unlock()

	for _, srv := range servers {
		_ = srv.Close()
	}
	for _, cancel := range cancels {
		cancel()
	}

	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
	}
}

// @brief Reload configuration on SIGHUP and restart affected servers if bind addresses changed.
// @satisfies DES-119 REQ-063 REQ-064
func (s *Supervisor) handleReload() {
	logger := s.getLogger()
	logger.Info("received SIGHUP: reloading configuration")
	if s.opts.LoadConfig == nil {
		logger.Warning("SIGHUP ignored: no configuration loader configured")
		return
	}
	newCfg, err := s.opts.LoadConfig()
	if err == nil {
		err = newCfg.Validate()
	}
	if err != nil {
		s.mu.Lock()
		s.lastReloadError = err.Error()
		s.mu.Unlock()
		logger.Error("configuration reload failed; keeping active config: %v", err)
		return
	}

	oldCfg := s.currentConfig()
	syslogChanged := oldCfg.SyslogEnabled != newCfg.SyslogEnabled ||
		oldCfg.SyslogTag != newCfg.SyslogTag ||
		oldCfg.SyslogFacility != newCfg.SyslogFacility
	httpChanged := oldCfg.HTTPAddr() != newCfg.HTTPAddr()
	restChanged := oldCfg.RESTAddr() != newCfg.RESTAddr()

	if oldCfg.PIDFile != newCfg.PIDFile {
		logger.Warning("pid-file changed in config (%s -> %s); active PID file remains %s until restart", oldCfg.PIDFile, newCfg.PIDFile, oldCfg.PIDFile)
		newCfg.PIDFile = oldCfg.PIDFile
	}

	if syslogChanged {
		s.setLogger(NewLogger(newCfg.SyslogEnabled, newCfg.SyslogTag, newCfg.SyslogFacility, s.opts.Stderr))
		logger = s.getLogger()
	}

	s.mu.Lock()
	s.cfg = newCfg
	s.reloadCount++
	s.lastReloadAt = time.Now().UTC()
	s.lastReloadError = ""
	s.mu.Unlock()

	if restChanged {
		s.stopWorker(WorkerREST, newCfg.ShutdownTimeout, StateRestarting)
		if err := s.startWorker(WorkerREST, true); err != nil {
			logger.Error("failed to rebind rest-server on %s; restoring %s: %v", newCfg.RESTAddr(), oldCfg.RESTAddr(), err)
			s.mu.Lock()
			s.cfg.RESTHost = oldCfg.RESTHost
			s.cfg.RESTPort = oldCfg.RESTPort
			s.lastReloadError = err.Error()
			s.mu.Unlock()
			_ = s.startWorker(WorkerREST, true)
		}
	}
	if httpChanged {
		s.stopWorker(WorkerHTTP, newCfg.ShutdownTimeout, StateRestarting)
		if err := s.startWorker(WorkerHTTP, true); err != nil {
			logger.Error("failed to rebind http-server on %s; restoring %s: %v", newCfg.HTTPAddr(), oldCfg.HTTPAddr(), err)
			s.mu.Lock()
			s.cfg.HTTPHost = oldCfg.HTTPHost
			s.cfg.HTTPPort = oldCfg.HTTPPort
			s.lastReloadError = err.Error()
			s.mu.Unlock()
			_ = s.startWorker(WorkerHTTP, true)
		}
	}
	logger.Info("configuration reload completed (http=%s rest=%s)", s.HTTPAddress(), s.RESTAddress())
}

// @brief Gracefully stop and relaunch all four workers in-process on SIGUSR1.
// @satisfies REQ-063 REQ-065
func (s *Supervisor) handleSoftRestart() {
	logger := s.getLogger()
	logger.Info("received SIGUSR1: initiating in-process soft restart (pid=%d)", os.Getpid())

	oldCfg := s.currentConfig()
	s.mu.Lock()
	s.softRestartCount++
	s.mu.Unlock()

	s.stopAll(oldCfg.ShutdownTimeout, StateRestarting)

	if s.opts.LoadConfig != nil {
		newCfg, err := s.opts.LoadConfig()
		if err == nil {
			err = newCfg.Validate()
		}
		if err != nil {
			s.mu.Lock()
			s.lastReloadError = err.Error()
			s.mu.Unlock()
			logger.Error("config reload during soft restart failed; keeping previous config: %v", err)
		} else {
			if oldCfg.PIDFile != newCfg.PIDFile {
				newCfg.PIDFile = oldCfg.PIDFile
			}
			if oldCfg.SyslogEnabled != newCfg.SyslogEnabled || oldCfg.SyslogTag != newCfg.SyslogTag || oldCfg.SyslogFacility != newCfg.SyslogFacility {
				s.setLogger(NewLogger(newCfg.SyslogEnabled, newCfg.SyslogTag, newCfg.SyslogFacility, s.opts.Stderr))
				logger = s.getLogger()
			}
			s.mu.Lock()
			s.cfg = newCfg
			s.lastReloadAt = time.Now().UTC()
			s.lastReloadError = ""
			s.mu.Unlock()
		}
	}

	if err := s.startAll(true); err != nil {
		logger.Error("worker restart failed during SIGUSR1: %v", err)
		return
	}
	logger.Info("soft restart complete (pid=%d http=%s rest=%s)", os.Getpid(), s.HTTPAddress(), s.RESTAddress())
}

// @brief Perform graceful shutdown on SIGTERM/SIGINT, aborting immediately on a second SIGTERM.
// @satisfies REQ-063 REQ-066
func (s *Supervisor) handleGracefulShutdown(sigCh chan os.Signal) int {
	timeout := s.currentConfig().ShutdownTimeout
	done := make(chan struct{})
	go func() {
		s.stopAll(timeout, StateStopping)
		close(done)
	}()

	for {
		select {
		case <-done:
			return ExitOK
		case sig, ok := <-sigCh:
			if !ok {
				<-done
				return ExitOK
			}
			if sig == syscall.SIGTERM || sig == syscall.SIGINT {
				s.getLogger().Warning("received second %v during shutdown: forcing immediate abort", sig)
				s.abortAll()
				<-done
				return ExitError
			}
		}
	}
}
