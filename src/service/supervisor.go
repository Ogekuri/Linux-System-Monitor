package service

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/alerting"
	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
	"github.com/Ogekuri/Linux-System-Monitor/src/storage"
	"github.com/Ogekuri/Linux-System-Monitor/src/sysinfo"
	"github.com/Ogekuri/Linux-System-Monitor/src/updater"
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
	WorkerHTTP       = "http-server"
	WorkerREST       = "rest-server"
	WorkerMonitoring = "monitoring"
	WorkerAlerting   = "alerting"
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

const (
	dispatchQueueCapacity         = 64
	monitoringSampleQueueCapacity = 256
)

// ConfigLoader reloads and validates the runtime Config on SIGHUP and SIGUSR1.
// @brief Supply live configuration reloading to the supervisor.
// @details Injected by the CLI package to avoid circular imports.
// @satisfies REQ-064 REQ-065
type ConfigLoader func() (Config, error)

// Options configures a Supervisor instance.
// @brief Configure supervisor version, initial config, hooks, monitoring/alerting/auto-update test injectors, and signal injection.
// @details Optional Signals, OnReady, WorkerHooks, CommandRunner, ResourceSampler, PushoverEndpoint, PushoverHTTPClient, Now, ProbeTimeout, MonitoringModules, and AutoUpdate* hooks enable deterministic testing without external network access.
// @satisfies DES-105 DES-112 DES-124 DES-139 DES-145 DES-146 DES-166 CTN-021 REQ-060
type Options struct {
	Program                  string
	Version                  string
	Config                   Config
	LoadConfig               ConfigLoader
	ProcRoot                 string
	Stdout                   io.Writer
	Stderr                   io.Writer
	Signals                  chan os.Signal
	OnReady                  func(*Supervisor)
	WorkerHooks              map[string]func(context.Context) error
	CommandRunner           monitoring.CommandRunner
	ResourceSampler         monitoring.ResourceSampler
	HTTPTLSRootCAs          *x509.CertPool
	HTTPTLSDialContext      monitoring.HTTPDialFunc
	CertificatesRootCAs     *x509.CertPool
	CertificatesDialContext monitoring.CertDialFunc
	DNSSystemLookup          monitoring.DNSLookupFunc
	DNSDialContext           monitoring.DNSDialFunc
	NetworkInterfaceProvider monitoring.InterfaceProvider
	DiskStat                 monitoring.DiskStatFunc
	NTPStatus                monitoring.NTPStatusFunc
	PushoverEndpoint         string
	PushoverHTTPClient       *http.Client
	WebPushHTTPClient        *http.Client
	Now                      func() time.Time
	ProbeTimeout             time.Duration
	MonitoringModules        []monitoring.Module
	AutoUpdateProxyURL       string
	AutoUpdateHTTPClient     *http.Client
	AutoUpdateCommandRunner  updater.CommandRunner
	AutoUpdateExecutablePath func() (string, error)
	AutoUpdatePlatform       string
	AutoUpdateCheckInterval  time.Duration
}

type storageHistoryAdapter struct {
	store *storage.Store
}

// @brief Record a batch of timestamped monitoring metrics into storage.Store.
// @satisfies DES-139 REQ-109
func (a storageHistoryAdapter) RecordBatch(ts time.Time, metrics map[string]float64) {
	if a.store == nil {
		return
	}
	a.store.RecordBatch(ts, metrics)
}

// @brief Query historical points from storage.Store and map them to monitoring.MetricPoint values.
// @satisfies DES-139 REQ-110
func (a storageHistoryAdapter) Query(series string, from, to time.Time) []monitoring.MetricPoint {
	if a.store == nil {
		return []monitoring.MetricPoint{}
	}
	pts := a.store.Query(series, from, to)
	out := make([]monitoring.MetricPoint, len(pts))
	for i, pt := range pts {
		out[i] = monitoring.MetricPoint{
			Timestamp: pt.Timestamp,
			Value:     pt.Value,
		}
	}
	return out
}

// @brief Build a default ResourceSampler backed by a dedicated sysinfo.Collector isolated from REST polling.
// @satisfies DES-139 REQ-108
func newProcResourceSampler(procRoot string) monitoring.ResourceSampler {
	resCollector := sysinfo.NewCollector(procRoot)
	return func(ctx context.Context) (monitoring.ResourceReading, error) {
		if err := ctx.Err(); err != nil {
			return monitoring.ResourceReading{}, err
		}
		m, err := resCollector.Collect()
		if err != nil {
			return monitoring.ResourceReading{}, err
		}
		return monitoring.ResourceReading{
			CPUUsagePercent:   m.CPU.UsagePercent,
			CPUUserPercent:    m.CPU.UserPercent,
			CPUSystemPercent:  m.CPU.SystemPercent,
			CPUIdlePercent:    m.CPU.IdlePercent,
			MemoryUsedPercent: m.Memory.UsedPercent,
			MemoryUsedBytes:   m.Memory.UsedBytes,
			MemoryTotalBytes:  m.Memory.TotalBytes,
			SwapUsedPercent:   m.Memory.SwapUsedPercent,
			SwapUsedBytes:     m.Memory.SwapUsedBytes,
			SwapTotalBytes:    m.Memory.SwapTotalBytes,
		}, nil
	}
}

type responseTracker struct {
	http.ResponseWriter
	wroteHeader bool
}

// @brief Record that HTTP response headers have been committed.
func (rt *responseTracker) WriteHeader(code int) {
	rt.wroteHeader = true
	rt.ResponseWriter.WriteHeader(code)
}

// @brief Record implicit header commit on first body write.
func (rt *responseTracker) Write(p []byte) (int, error) {
	rt.wroteHeader = true
	return rt.ResponseWriter.Write(p)
}

type dispatchJob struct {
	w        *responseTracker
	r        *http.Request
	done     chan struct{}
	panicked bool
}

type workerSlot struct {
	snapshot web.ThreadSnapshot
	cancel   context.CancelFunc
	jobs     chan *dispatchJob
	done     chan struct{}
}

// Supervisor orchestrates the single TCP/IP entry point, four service workers, in-memory database sync loop, periodic auto-updater, PID file, syslog logger, and OS signals.
// @brief Coordinate one shared TCP/IP listener, four supervised goroutines, background database persistence, periodic auto-update, and signal-driven lifecycle transitions.
// @details Thread-safe implementation of web.StatusProvider with mutex-protected worker registry, channel dispatch, active monitoring and alerting workers, background storage sync, background auto-updater, and WaitGroup tracking.
// @satisfies PRJ-010 PRJ-014 PRJ-015 PRJ-016 PRJ-020 CTN-005 CTN-014 CTN-018 CTN-022 CTN-023 DES-105 DES-112 DES-119 DES-124 DES-125 DES-136 DES-146 REQ-060 REQ-061 REQ-064 REQ-065 REQ-066 REQ-067 REQ-087 REQ-102 REQ-104 REQ-105 REQ-106 REQ-129 REQ-131
type Supervisor struct {
	opts          Options
	collector     *sysinfo.Collector
	store         *storage.Store
	sampleCh      chan monitoring.Sample
	monitorRunner *monitoring.Runner
	alertEngine   *alerting.Engine
	autoUpdater   *updater.Updater
	updateCh      chan updater.Result

	mu               sync.RWMutex
	cfg              Config
	logger           *Logger
	pidFile          *PIDFile
	startedAt        time.Time
	reloadCount      int
	softRestartCount int
	lastReloadAt     time.Time
	lastReloadError  string
	listenAddr       string
	entryServer      *http.Server
	entryListener    net.Listener
	entryDone        chan struct{}
	storageCancel    context.CancelFunc
	storageDone      chan struct{}
	autoUpdateCancel context.CancelFunc
	autoUpdateDone   chan struct{}
	workerOrder      []string
	workers          map[string]*workerSlot
	wg               sync.WaitGroup
}

// NewSupervisor creates a Supervisor initialized with the four canonical worker slots.
// @brief Construct a new service Supervisor with active HTTP, REST, monitoring, and alerting workers.
// @details Wires SystemctlModule and ResourcesModule (backed by a dedicated sysinfo.Collector and storage.Store history adapter) into monitoring.Runner. Complexity: O(1). Side effects: none until Run is called.
// @param opts Supervisor configuration and optional test hooks.
// @return Initialized Supervisor pointer.
// @satisfies PRJ-017 PRJ-021 PRJ-022 PRJ-023 PRJ-024 DES-105 DES-112 DES-124 DES-125 DES-139 DES-154 DES-160 DES-163 DES-166 REQ-060 REQ-061 REQ-108 REQ-109 REQ-140 REQ-142 REQ-148 REQ-152
func NewSupervisor(opts Options) *Supervisor {
	if opts.Program == "" {
		opts.Program = "systemmonitor"
	}
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}
	order := []string{WorkerHTTP, WorkerREST, WorkerMonitoring, WorkerAlerting}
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
		WorkerMonitoring: {
			snapshot: web.ThreadSnapshot{
				ID:          WorkerMonitoring,
				Name:        "Monitoring",
				Implemented: true,
				State:       StateStopped,
				Detail:      "modular monitoring worker",
			},
		},
		WorkerAlerting: {
			snapshot: web.ThreadSnapshot{
				ID:          WorkerAlerting,
				Name:        "Alerting",
				Implemented: true,
				State:       StateStopped,
				Detail:      "alerting and pushover delivery worker",
			},
		},
	}

	dbStore := storage.NewStore(storage.StoreOptions{
		Config: opts.Config.Database,
		Now:    opts.Now,
	})
	historyAdapter := storageHistoryAdapter{store: dbStore}
	resSampler := opts.ResourceSampler
	if resSampler == nil {
		resSampler = newProcResourceSampler(opts.ProcRoot)
	}

	sampleCh := make(chan monitoring.Sample, monitoringSampleQueueCapacity)
	reg := monitoring.NewRegistry()
	reg.Register(monitoring.NewSystemctlModule(opts.CommandRunner))
	reg.Register(monitoring.NewResourcesModule(monitoring.ResourcesModuleOptions{
		Sampler: resSampler,
		History: historyAdapter,
		Now:     opts.Now,
	}))
	reg.Register(monitoring.NewSystemdUnitsModule(monitoring.SystemdUnitsModuleOptions{
		Runner: opts.CommandRunner,
		Checks: opts.Config.Monitoring.Checks.SystemdUnits,
		Now:    opts.Now,
	}))
	reg.Register(monitoring.NewHTTPTLSModule(monitoring.HTTPTLSModuleOptions{
		Checks:      opts.Config.Monitoring.Checks.HTTPTLS,
		RootCAs:     opts.HTTPTLSRootCAs,
		DialContext: opts.HTTPTLSDialContext,
		Now:         opts.Now,
	}))
	reg.Register(monitoring.NewDNSModule(monitoring.DNSModuleOptions{
		Checks:       opts.Config.Monitoring.Checks.DNS,
		SystemLookup: opts.DNSSystemLookup,
		DialContext:  opts.DNSDialContext,
		Now:          opts.Now,
	}))
	reg.Register(monitoring.NewSocketsModule(monitoring.SocketsModuleOptions{
		ProcRoot: opts.ProcRoot,
		Checks:   opts.Config.Monitoring.Checks.Sockets,
		Now:      opts.Now,
	}))
	reg.Register(monitoring.NewNetworkModule(monitoring.NetworkModuleOptions{
		ProcRoot:          opts.ProcRoot,
		InterfaceProvider: opts.NetworkInterfaceProvider,
		Checks:            opts.Config.Monitoring.Checks.Network,
		Now:               opts.Now,
	}))
	reg.Register(monitoring.NewSysctlModule(monitoring.SysctlModuleOptions{
		ProcRoot: opts.ProcRoot,
		Checks:   opts.Config.Monitoring.Checks.Sysctl,
		Now:      opts.Now,
	}))
	reg.Register(monitoring.NewDiskModule(monitoring.DiskModuleOptions{
		Stat:   opts.DiskStat,
		Checks: opts.Config.Monitoring.Checks.Disk,
		Now:    opts.Now,
	}))
	reg.Register(monitoring.NewNTPModule(monitoring.NTPModuleOptions{
		Status: opts.NTPStatus,
		Check:  opts.Config.Monitoring.Checks.NTP,
		Now:    opts.Now,
	}))
	reg.Register(monitoring.NewFilesModule(monitoring.FilesModuleOptions{
		Checks: opts.Config.Monitoring.Checks.Files,
		Now:    opts.Now,
	}))
	reg.Register(monitoring.NewCertificatesModule(monitoring.CertificatesModuleOptions{
		Checks:      opts.Config.Monitoring.Checks.Certificates,
		WarnDays:    opts.Config.Monitoring.CertificatesWarnDays,
		RootCAs:     opts.CertificatesRootCAs,
		DialContext: opts.CertificatesDialContext,
		Now:         opts.Now,
	}))
	for _, mod := range opts.MonitoringModules {
		reg.Register(mod)
	}
	monCfg := opts.Config.Monitoring
	if opts.ProbeTimeout > 0 {
		monCfg.ProbeTimeout = opts.ProbeTimeout
	}
	monRunner := monitoring.NewRunner(monitoring.RunnerOptions{
		Registry: reg,
		Config:   monCfg,
		Output:   sampleCh,
		History:  historyAdapter,
		Now:      opts.Now,
	})
	pushClient := alerting.NewPushoverClient(opts.PushoverEndpoint, opts.PushoverHTTPClient)
	webPushClient := alerting.NewWebPushClient(opts.WebPushHTTPClient)
	alertEng := alerting.NewEngine(alerting.EngineOptions{
		Config:        opts.Config.Alerting,
		Client:        pushClient,
		WebPushClient: webPushClient,
		Now:           opts.Now,
	})
	autoUpd := updater.New(updater.Options{
		Program:               opts.Program,
		Version:               opts.Version,
		Config:                opts.Config.AutoUpdate,
		ProxyBaseURL:          opts.AutoUpdateProxyURL,
		HTTPClient:            opts.AutoUpdateHTTPClient,
		CheckIntervalOverride: opts.AutoUpdateCheckInterval,
		Platform:              opts.AutoUpdatePlatform,
		ExecutablePath:        opts.AutoUpdateExecutablePath,
		CommandRunner:         opts.AutoUpdateCommandRunner,
	})

	return &Supervisor{
		opts:          opts,
		collector:     sysinfo.NewCollector(opts.ProcRoot),
		store:         dbStore,
		sampleCh:      sampleCh,
		monitorRunner: monRunner,
		alertEngine:   alertEng,
		autoUpdater:   autoUpd,
		updateCh:      make(chan updater.Result, 1),
		cfg:           opts.Config,
		workerOrder:   order,
		workers:       workers,
	}
}

// Run starts the service, reloads the monitoring database, supervises the single TCP entry point and all four workers, handles OS signals, and returns the exit code.
// @brief Execute the supervised service lifecycle until terminated.
// @details Acquires the PID lock, reloads the persisted database, binds one shared TCP listener, launches all four workers plus background database sync, emits lifecycle notifications, handles SIGHUP/SIGUSR1/SIGTERM/SIGINT/SIGUSR2, and cleans up resources.
// @return ExitOK (0) on graceful shutdown, ExitHardRestart (75) on SIGUSR2, or ExitError (1) on startup failure or forced abort.
// @satisfies PRJ-010 PRJ-016 PRJ-019 PRJ-020 DES-110 DES-111 DES-112 DES-119 DES-136 DES-144 DES-146 REQ-060 REQ-061 REQ-062 REQ-063 REQ-064 REQ-065 REQ-066 REQ-067 REQ-102 REQ-104 REQ-105 REQ-106 REQ-118 REQ-129 REQ-130 REQ-131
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

	if err := s.store.Load(); err != nil {
		logger.Error("database boot reload failed: %v", err)
		return ExitError
	}
	dbStats := s.store.Stats()
	logger.Info("database ready path=%s series=%d points=%d save_interval_sec=%d retention_days=%d",
		dbStats.Path, dbStats.SeriesCount, dbStats.TotalPoints, dbStats.SaveIntervalSec, dbStats.RetentionDays)

	if err := s.startAll(false); err != nil {
		logger.Error("failed to start service workers: %v", err)
		s.abortAll()
		return ExitError
	}
	s.printListeningURL(s.ListenAddress())
	s.notifyLifecycleAsync(alerting.EventStartup, "started")

	sigCh := s.opts.Signals
	if sigCh == nil {
		sigCh = make(chan os.Signal, 4)
		signal.Notify(sigCh, syscall.SIGHUP, syscall.SIGUSR1, syscall.SIGUSR2, syscall.SIGTERM, syscall.SIGINT)
		defer signal.Stop(sigCh)
	}

	if s.opts.OnReady != nil {
		s.opts.OnReady(s)
	}

	for {
		select {
		case res := <-s.updateCh:
			code := s.handleAutoUpdateRestart(res, sigCh)
			if err := pidFile.Release(); err != nil {
				s.getLogger().Error("pid file release error during auto-update restart: %v", err)
			}
			s.getLogger().Info("auto-update restart complete (from=%s to=%s exit=%d)", res.CurrentVersion, res.LatestVersion, code)
			return code
		case sig, ok := <-sigCh:
			if !ok {
				s.stopAll(s.currentConfig().ShutdownTimeout, StateStopped)
				return ExitOK
			}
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
	}
}

// AppStatus implements web.StatusProvider returning current service metadata.
// @brief Return a thread-safe snapshot of application status.
// @details Complexity: O(1). Side effects: none. Reports the single shared TCP/IP listening address consistently across ListenAddress, HTTPAddress, and RESTAddress.
// @return web.AppStatusSnapshot reflecting live counters and bound listening endpoint.
// @satisfies PRJ-012 DES-119 REQ-069 REQ-071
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
		ListenAddress:    s.listenAddr,
		HTTPAddress:      s.listenAddr,
		RESTAddress:      s.listenAddr,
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

// MonitoringStatus implements web.StatusProvider returning the latest monitoring snapshot.
// @brief Return a thread-safe snapshot of modular monitoring state and module probe results.
// @details Delegates to monitoring.Runner.Snapshot.
// @return monitoring.Snapshot copy.
// @satisfies PRJ-014 DES-121 DES-126 REQ-088
func (s *Supervisor) MonitoringStatus() monitoring.Snapshot {
	return s.monitorRunner.Snapshot()
}

// AlertingStatus implements web.StatusProvider returning the latest credential-free alerting snapshot.
// @brief Return a thread-safe snapshot of alerting hysteresis states and recent delivery events.
// @details Delegates to alerting.Engine.Snapshot; never exposes Pushover or Web Push secrets.
// @return alerting.Snapshot copy.
// @satisfies PRJ-015 CTN-020 DES-122 DES-126 REQ-088
func (s *Supervisor) AlertingStatus() alerting.Snapshot {
	return s.alertEngine.Snapshot()
}

// WebPushConfig implements web.StatusProvider returning public Web Push VAPID configuration.
// @brief Return secret-free Web Push configuration and subscriber count.
// @details Delegates to alerting.Engine.WebPushConfig.
// @return alerting.WebPushConfigSnapshot copy.
// @satisfies CTN-020 REQ-092
func (s *Supervisor) WebPushConfig() alerting.WebPushConfigSnapshot {
	return s.alertEngine.WebPushConfig()
}

// SubscribeWebPush implements web.StatusProvider validating and persisting one Web Push subscription.
// @brief Register or update a browser Web Push subscription via the alerting engine.
// @details Delegates to alerting.Engine.SubscribeWebPush.
// @param sub Candidate browser WebPushSubscription.
// @return Updated alerting.WebPushConfigSnapshot and any error.
// @satisfies CTN-020 DES-127 REQ-093
func (s *Supervisor) SubscribeWebPush(sub alerting.WebPushSubscription) (alerting.WebPushConfigSnapshot, error) {
	return s.alertEngine.SubscribeWebPush(sub)
}

// UnsubscribeWebPush implements web.StatusProvider removing one Web Push subscription by endpoint.
// @brief Remove a browser Web Push subscription via the alerting engine.
// @details Delegates to alerting.Engine.UnsubscribeWebPush.
// @param endpoint Exact subscription endpoint URL to remove.
// @return Removed flag, updated alerting.WebPushConfigSnapshot, and any error.
// @satisfies DES-127 REQ-093
func (s *Supervisor) UnsubscribeWebPush(endpoint string) (bool, alerting.WebPushConfigSnapshot, error) {
	return s.alertEngine.UnsubscribeWebPush(endpoint)
}

// SendTestNotification delivers a dashboard test notification through the alerting engine.
// @brief Expose the engine's Pushover and Web Push test fan-out to the REST handler.
// @param ctx REST request context.
// @param endpoint Registered browser endpoint of the requesting device.
// @return Per-channel delivery summary or a request-level rejection error.
// @satisfies DES-169 REQ-158 REQ-159
func (s *Supervisor) SendTestNotification(ctx context.Context, endpoint string) (alerting.TestNotificationResult, error) {
	return s.alertEngine.SendTestNotification(ctx, endpoint)
}

// CORSOrigin implements web.StatusProvider returning the active CORS origin.
// @brief Resolve the active CORS origin from current config and the single bound listening address.
// @details Automatically derives http://<bound-addr> when rest_server:cors-origin is empty.
// @return Configured or auto-derived CORS origin string.
// @satisfies REQ-059 REQ-069
func (s *Supervisor) CORSOrigin() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cfg.CORSOrigin != "" {
		return s.cfg.CORSOrigin
	}
	if s.listenAddr != "" {
		return "http://" + s.listenAddr
	}
	return ResolveCORSOrigin("", s.cfg.HTTPHost, s.cfg.HTTPPort)
}

// Now implements web.StatusProvider returning the current UTC time.
// @brief Return the current UTC timestamp (using injected clock when configured).
// @details Complexity: O(1).
// @return Current time.Time in UTC.
// @satisfies REQ-069 DES-124
func (s *Supervisor) Now() time.Time {
	if s.opts.Now != nil {
		return s.opts.Now().UTC()
	}
	return time.Now().UTC()
}

// ListenAddress returns the actual bound host:port of the single shared TCP/IP entry point.
// @brief Return the live bound shared TCP/IP entry-point address.
// @details Useful when binding port 0 in tests or inspecting the single runtime endpoint.
// @return Bound host:port string.
// @satisfies DES-119 REQ-056 REQ-068 REQ-069
func (s *Supervisor) ListenAddress() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.listenAddr
}

// HTTPAddress returns the actual bound host:port serving HTTP UI traffic (shared TCP/IP entry point).
// @brief Return the live bound HTTP address on the shared listener.
// @details Equivalent to ListenAddress because HTTP and REST share one TCP/IP entry point.
// @return Bound host:port string.
// @satisfies DES-119 REQ-068
func (s *Supervisor) HTTPAddress() string {
	return s.ListenAddress()
}

// Storage returns the supervisor's in-memory monitoring time-series database.
// @brief Expose the supervised in-memory monitoring database Store.
// @details Complexity: O(1). Side effects: none.
// @return Pointer to the active storage.Store instance.
// @satisfies PRJ-016 DES-133 DES-136
func (s *Supervisor) Storage() *storage.Store {
	return s.store
}

// AutoUpdater returns the supervisor's periodic auto-updater instance.
// @brief Expose the supervised background Updater for diagnostics and testing.
// @details Complexity: O(1). Side effects: none.
// @return Pointer to the active updater.Updater instance.
// @satisfies PRJ-020 DES-145 DES-146 REQ-129
func (s *Supervisor) AutoUpdater() *updater.Updater {
	return s.autoUpdater
}

// MonitoringHistory implements web.StatusProvider returning historical time-series samples recorded by monitoring modules.
// @brief Provide thread-safe range-query access to historical monitoring metrics.
// @details Delegates to monitoring.Runner.History backed by storage.Store; returns an empty non-nil slice when unavailable.
// @param series Canonical metric series name (e.g., cpu.usage_percent, memory.used_percent, swap.used_percent).
// @param from Inclusive lower time bound (zero leaves lower bound open).
// @param to Inclusive upper time bound (zero leaves upper bound open).
// @return Cloned slice of monitoring.MetricPoint values.
// @satisfies PRJ-017 PRJ-018 DES-139 DES-140 REQ-110 REQ-112 REQ-113
func (s *Supervisor) MonitoringHistory(series string, from, to time.Time) []monitoring.MetricPoint {
	if s.monitorRunner == nil {
		return []monitoring.MetricPoint{}
	}
	return s.monitorRunner.History(series, from, to)
}

// RESTAddress returns the actual bound host:port serving REST API traffic (shared TCP/IP entry point).
// @brief Return the live bound REST address on the shared listener.
// @details Equivalent to ListenAddress because HTTP and REST share one TCP/IP entry point.
// @return Bound host:port string.
// @satisfies DES-119 REQ-069
func (s *Supervisor) RESTAddress() string {
	return s.ListenAddress()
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

// @brief Swap the active Logger safely under write lock and propagate to monitoring, alerting, and storage subsystems.
func (s *Supervisor) setLogger(l *Logger) {
	s.mu.Lock()
	old := s.logger
	s.logger = l
	s.mu.Unlock()
	if s.monitorRunner != nil {
		s.monitorRunner.SetLogger(l)
	}
	if s.alertEngine != nil {
		s.alertEngine.SetLogger(l)
	}
	if s.store != nil {
		s.store.SetLogger(l)
	}
	if s.autoUpdater != nil {
		s.autoUpdater.SetLogger(l)
	}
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

// @brief Classify whether a request path belongs to the REST API worker (/api or /api/*).
// @satisfies DES-119 REQ-068 REQ-069
func isRESTPath(path string) bool {
	return path == "/api" || strings.HasPrefix(path, "/api/")
}

// @brief Write an HTTP 503 Service Unavailable JSON response when a target worker is unavailable.
// @details Attaches configured CORS headers for REST worker routes so external cross-origin callers can read the 503 payload.
// @satisfies DES-119 REQ-059 REQ-069
func (s *Supervisor) writeServiceUnavailable(w http.ResponseWriter, workerID string) {
	if workerID == WorkerREST {
		if origin := s.CORSOrigin(); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusServiceUnavailable)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(map[string]string{
		"error": fmt.Sprintf("worker %s unavailable", workerID),
	})
}

// @brief Dispatch an incoming HTTP request from the single TCP entry point to the matching worker channel.
// @details Routes /api and /api/* to THR:main#rest-server and all other paths to THR:main#http-server; returns HTTP 503 if the target worker is unavailable or panics.
// @satisfies DES-119 REQ-068 REQ-069
func (s *Supervisor) dispatchRequest(w http.ResponseWriter, r *http.Request) {
	targetID := WorkerHTTP
	if isRESTPath(r.URL.Path) {
		targetID = WorkerREST
	}

	s.mu.RLock()
	slot := s.workers[targetID]
	state := slot.snapshot.State
	jobs := slot.jobs
	workerDone := slot.done
	s.mu.RUnlock()

	if state != StateRunning || jobs == nil || workerDone == nil {
		s.writeServiceUnavailable(w, targetID)
		return
	}

	tracker := &responseTracker{ResponseWriter: w}
	job := &dispatchJob{
		w:    tracker,
		r:    r,
		done: make(chan struct{}),
	}

	select {
	case jobs <- job:
	case <-workerDone:
		s.writeServiceUnavailable(w, targetID)
		return
	case <-r.Context().Done():
		return
	}

	select {
	case <-job.done:
		if job.panicked && !tracker.wroteHeader {
			s.writeServiceUnavailable(w, targetID)
		}
	case <-workerDone:
		select {
		case <-job.done:
			if job.panicked && !tracker.wroteHeader {
				s.writeServiceUnavailable(w, targetID)
			}
		default:
			if !tracker.wroteHeader {
				s.writeServiceUnavailable(w, targetID)
			}
		}
	}
}

// @brief Execute one dispatched HTTP request on the owning worker goroutine, always closing job.done even on panic.
// @satisfies DES-112 DES-119
func (s *Supervisor) executeDispatchJob(handler http.Handler, job *dispatchJob) {
	completed := false
	defer func() {
		if !completed {
			job.panicked = true
		}
		close(job.done)
	}()
	handler.ServeHTTP(job.w, job.r)
	completed = true
}

// @brief Launch the single shared TCP/IP entry-point HTTP server on a pre-bound listener.
// @satisfies DES-119 REQ-056 REQ-068 REQ-069
func (s *Supervisor) startEntryPointWithListener(ln net.Listener) (*http.Server, chan struct{}) {
	srv := &http.Server{
		Handler:           http.HandlerFunc(s.dispatchRequest),
		ReadHeaderTimeout: 10 * time.Second,
	}
	done := make(chan struct{})

	s.mu.Lock()
	oldSrv := s.entryServer
	oldDone := s.entryDone
	s.entryServer = srv
	s.entryListener = ln
	s.entryDone = done
	s.listenAddr = ln.Addr().String()
	s.mu.Unlock()

	go func() {
		defer close(done)
		err := srv.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			if l := s.getLogger(); l != nil {
				l.Error("shared TCP entry point exited with error: %v", err)
			}
		}
	}()

	return oldSrv, oldDone
}

// @brief Gracefully drain and stop a specific entry-point http.Server instance within timeout.
// @satisfies DES-119 REQ-064 REQ-065 REQ-066
func (s *Supervisor) shutdownEntryServer(srv *http.Server, done chan struct{}, timeout time.Duration) {
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		if err := srv.Shutdown(ctx); err != nil {
			_ = srv.Close()
		}
		cancel()
	}
	if done != nil {
		<-done
	}
}

// @brief Gracefully stop the active shared entry-point server within timeout.
// @satisfies DES-119 REQ-065 REQ-066
func (s *Supervisor) stopEntryPoint(timeout time.Duration) {
	s.mu.RLock()
	srv := s.entryServer
	done := s.entryDone
	s.mu.RUnlock()

	s.shutdownEntryServer(srv, done, timeout)

	s.mu.Lock()
	if s.entryServer == srv {
		s.entryServer = nil
		s.entryListener = nil
		s.entryDone = nil
	}
	s.mu.Unlock()
}

// @brief Update running dispatch worker detail strings after a shared listener rebind.
// @satisfies DES-119 REQ-064
func (s *Supervisor) updateDispatchWorkerDetails(addr string) {
	now := time.Now().UTC().Format(time.RFC3339)
	s.mu.Lock()
	for _, id := range []string{WorkerHTTP, WorkerREST} {
		slot := s.workers[id]
		if slot.snapshot.State == StateRunning {
			slot.snapshot.Detail = "dispatching via shared listener " + addr
			slot.snapshot.UpdatedAt = now
		}
	}
	s.mu.Unlock()
}

// @brief Launch the supervisor-managed background database periodic sync goroutine (THR:main#storage-sync).
// @satisfies DES-136 REQ-103 REQ-104
func (s *Supervisor) startStorageSync() {
	if s.store == nil {
		return
	}
	s.mu.Lock()
	if s.storageDone != nil {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.storageCancel = cancel
	s.storageDone = done
	s.mu.Unlock()

	go func() {
		defer close(done)
		defer func() {
			if r := recover(); r != nil {
				if l := s.getLogger(); l != nil {
					l.Error("storage sync goroutine recovered from panic: %v", r)
				}
			}
		}()
		s.store.Run(ctx)
	}()
}

// @brief Stop the supervisor-managed background database periodic sync goroutine and wait for exit.
// @satisfies DES-136 REQ-106
func (s *Supervisor) stopStorageSync() {
	s.mu.Lock()
	cancel := s.storageCancel
	done := s.storageDone
	s.storageCancel = nil
	s.storageDone = nil
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

// @brief Launch the supervisor-managed background auto-update goroutine (THR:main#auto-update).
// @satisfies PRJ-020 DES-146 REQ-124 REQ-129 REQ-131
func (s *Supervisor) startAutoUpdate() {
	if s.autoUpdater == nil {
		return
	}
	s.mu.Lock()
	if s.autoUpdateDone != nil {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.autoUpdateCancel = cancel
	s.autoUpdateDone = done
	s.mu.Unlock()

	go func() {
		defer close(done)
		defer func() {
			if r := recover(); r != nil {
				if l := s.getLogger(); l != nil {
					l.Error("auto-update goroutine recovered from panic: %v", r)
				}
			}
		}()
		s.autoUpdater.Run(ctx, func(res updater.Result) {
			select {
			case s.updateCh <- res:
			default:
			}
		})
	}()
}

// @brief Cancel the supervisor-managed background auto-update goroutine and wait for exit.
// @satisfies DES-146 REQ-129
func (s *Supervisor) stopAutoUpdate() {
	s.mu.Lock()
	cancel := s.autoUpdateCancel
	done := s.autoUpdateDone
	s.autoUpdateCancel = nil
	s.autoUpdateDone = nil
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

// @brief Bind the single shared TCP listener, launch all four supervised workers, start storage sync and auto-update, and start dispatching traffic.
// @satisfies DES-112 DES-119 DES-136 DES-146 REQ-061 REQ-104 REQ-124
func (s *Supervisor) startAll(isRestart bool) error {
	cfg := s.currentConfig()
	ln, err := net.Listen("tcp", cfg.ListenAddr())
	if err != nil {
		return fmt.Errorf("bind shared listener on %s: %w", cfg.ListenAddr(), err)
	}
	actualAddr := ln.Addr().String()

	s.mu.Lock()
	s.listenAddr = actualAddr
	s.mu.Unlock()

	order := []string{WorkerREST, WorkerHTTP, WorkerAlerting, WorkerMonitoring}
	for _, id := range order {
		if err := s.startWorker(id, isRestart); err != nil {
			_ = ln.Close()
			return err
		}
	}

	s.startStorageSync()
	s.startAutoUpdate()
	s.startEntryPointWithListener(ln)
	if l := s.getLogger(); l != nil {
		l.Info("shared TCP/IP entry point listening on http://%s", actualAddr)
	}
	return nil
}

// @brief Print the bound HTTP application URL to stdout.
// @satisfies REQ-060
func (s *Supervisor) printListeningURL(addr string) {
	if addr == "" || s.opts.Stdout == nil {
		return
	}
	_, _ = fmt.Fprintf(s.opts.Stdout, "System Monitor listening on http://%s\n", addr)
}

// @brief Launch one named worker goroutine with panic recovery and state tracking.
// @satisfies DES-112 DES-119 REQ-061 REQ-068 REQ-069
func (s *Supervisor) startWorker(id string, isRestart bool) error {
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
		s.startDispatchWorker(id, web.NewHTTPHandler(s.httpRuntimeConfig), ctx, cancel, done)
		return nil
	case WorkerREST:
		s.startDispatchWorker(id, web.NewRESTHandler(s), ctx, cancel, done)
		return nil
	case WorkerMonitoring:
		s.startMonitoringWorker(ctx, cancel, done)
		return nil
	case WorkerAlerting:
		s.startAlertingWorker(ctx, cancel, done)
		return nil
	default:
		cancel()
		return fmt.Errorf("unknown worker id: %s", id)
	}
}

// @brief Launch a supervised channel-dispatched worker goroutine for HTTP UI or REST API traffic.
// @satisfies DES-112 DES-119 REQ-068 REQ-069
func (s *Supervisor) startDispatchWorker(id string, handler http.Handler, ctx context.Context, cancel context.CancelFunc, done chan struct{}) {
	jobs := make(chan *dispatchJob, dispatchQueueCapacity)

	s.mu.Lock()
	slot := s.workers[id]
	slot.cancel = cancel
	slot.jobs = jobs
	slot.done = done
	addr := s.listenAddr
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

		s.setWorkerState(id, StateRunning, "dispatching via shared listener "+addr, "")
		close(ready)

		for {
			select {
			case <-ctx.Done():
				s.markStoppedIfNotRestarting(id)
				return
			case job := <-jobs:
				s.executeDispatchJob(handler, job)
			}
		}
	}()
	<-ready
}

// @brief Format a concise credential-free status detail string for the monitoring worker.
// @satisfies DES-124 DES-139 REQ-074 REQ-107
func monitoringWorkerDetail(cfg monitoring.Config) string {
	pollSec := int(cfg.PollInterval / time.Second)
	if pollSec <= 0 {
		pollSec = 15
	}
	sysState := "disabled"
	if cfg.SystemctlEnabled {
		sysState = "enabled"
	}
	resSec := int(cfg.ResourcesInterval / time.Second)
	if resSec <= 0 {
		resSec = 10
	}
	resState := "disabled"
	if cfg.ResourcesEnabled {
		resState = fmt.Sprintf("enabled/%ds", resSec)
	}
	return fmt.Sprintf("polling every %ds (systemctl: %s, resources: %s)", pollSec, sysState, resState)
}

// @brief Format a concise credential-free status detail string for the alerting worker.
// @satisfies CTN-020 DES-124 REQ-075 REQ-077 REQ-089
func alertingWorkerDetail(cfg alerting.Config) string {
	mode := "disabled"
	if cfg.Enabled {
		mode = "enabled"
	}
	pushover := "not configured"
	if cfg.PushoverConfigured() {
		pushover = "configured"
	}
	webPush := "disabled"
	if cfg.WebPushEnabled {
		webPush = "enabled"
	}
	return fmt.Sprintf("alerting %s (pushover: %s, web-push: %s)", mode, pushover, webPush)
}

// @brief Propagate updated monitoring, alerting, database, and auto-update configuration to active subsystems and refresh worker details.
// @satisfies DES-124 DES-136 DES-146 REQ-087 REQ-105 REQ-129
func (s *Supervisor) applyRuntimeSubconfigs(cfg Config) {
	monCfg := cfg.Monitoring
	if s.opts.ProbeTimeout > 0 {
		monCfg.ProbeTimeout = s.opts.ProbeTimeout
	}
	if s.monitorRunner != nil {
		s.monitorRunner.UpdateConfig(monCfg)
	}
	if s.alertEngine != nil {
		s.alertEngine.UpdateConfig(cfg.Alerting)
	}
	if s.store != nil {
		s.store.UpdateConfig(cfg.Database)
	}
	if s.autoUpdater != nil {
		s.autoUpdater.UpdateConfig(cfg.AutoUpdate)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	s.mu.Lock()
	if slot := s.workers[WorkerMonitoring]; slot != nil && slot.snapshot.State == StateRunning {
		slot.snapshot.Detail = monitoringWorkerDetail(monCfg)
		slot.snapshot.UpdatedAt = now
	}
	if slot := s.workers[WorkerAlerting]; slot != nil && slot.snapshot.State == StateRunning {
		slot.snapshot.Detail = alertingWorkerDetail(cfg.Alerting)
		slot.snapshot.UpdatedAt = now
	}
	s.mu.Unlock()
}

// @brief Launch the supervised modular monitoring goroutine (THR:main#monitoring).
// @satisfies PRJ-014 DES-112 DES-124 DES-125 REQ-061 REQ-074 REQ-087
func (s *Supervisor) startMonitoringWorker(ctx context.Context, cancel context.CancelFunc, done chan struct{}) {
	s.mu.Lock()
	slot := s.workers[WorkerMonitoring]
	slot.cancel = cancel
	slot.jobs = nil
	slot.done = done
	monCfg := s.cfg.Monitoring
	if s.opts.ProbeTimeout > 0 {
		monCfg.ProbeTimeout = s.opts.ProbeTimeout
	}
	s.mu.Unlock()

	s.monitorRunner.UpdateConfig(monCfg)

	ready := make(chan struct{})
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer close(done)
		defer s.recoverWorkerPanic(WorkerMonitoring)

		if hook := s.workerHook(WorkerMonitoring); hook != nil {
			close(ready)
			if err := hook(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.setWorkerState(WorkerMonitoring, StateError, "worker error", err.Error())
				return
			}
			s.markStoppedIfNotRestarting(WorkerMonitoring)
			return
		}

		s.setWorkerState(WorkerMonitoring, StateRunning, monitoringWorkerDetail(monCfg), "")
		close(ready)
		s.monitorRunner.Run(ctx)
		s.markStoppedIfNotRestarting(WorkerMonitoring)
	}()
	<-ready
}

// @brief Launch the supervised alerting and exclusive Pushover delivery goroutine (THR:main#alerting).
// @satisfies PRJ-015 CTN-020 DES-112 DES-124 DES-125 REQ-061 REQ-081 REQ-085 REQ-087
func (s *Supervisor) startAlertingWorker(ctx context.Context, cancel context.CancelFunc, done chan struct{}) {
	s.mu.Lock()
	slot := s.workers[WorkerAlerting]
	slot.cancel = cancel
	slot.jobs = nil
	slot.done = done
	alertCfg := s.cfg.Alerting
	s.mu.Unlock()

	s.alertEngine.UpdateConfig(alertCfg)

	ready := make(chan struct{})
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer close(done)
		defer s.recoverWorkerPanic(WorkerAlerting)

		if hook := s.workerHook(WorkerAlerting); hook != nil {
			close(ready)
			if err := hook(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.setWorkerState(WorkerAlerting, StateError, "worker error", err.Error())
				return
			}
			s.markStoppedIfNotRestarting(WorkerAlerting)
			return
		}

		s.setWorkerState(WorkerAlerting, StateRunning, alertingWorkerDetail(alertCfg), "")
		close(ready)
		s.alertEngine.Run(ctx, s.sampleCh)
		s.markStoppedIfNotRestarting(WorkerAlerting)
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

// @brief Transition a finished worker to StateStopped unless a restart or error is already recorded.
func (s *Supervisor) markStoppedIfNotRestarting(id string) {
	s.mu.RLock()
	cur := s.workers[id].snapshot.State
	s.mu.RUnlock()
	if cur != StateRestarting && cur != StateError {
		s.setWorkerState(id, StateStopped, "worker stopped", "")
	}
}

// @brief Provide current runtime HTTP UI configuration for same-origin REST polling.
// @details Returns an empty RestBaseURL so the embedded web application polls /api/v1/status against the active page origin across localhost, reverse proxies, HTTPS, port-forwarding, and wildcard binds.
// @return {web.HTTPConfig} Runtime configuration with empty RestBaseURL and default polling interval.
// @satisfies DES-119 REQ-068
func (s *Supervisor) httpRuntimeConfig() web.HTTPConfig {
	return web.HTTPConfig{
		RestBaseURL:       "",
		RefreshIntervalMs: 2000,
	}
}

// @brief Gracefully stop one supervised worker goroutine.
// @satisfies DES-112 REQ-065 REQ-066
func (s *Supervisor) stopWorker(id string, targetState string) {
	s.mu.Lock()
	slot := s.workers[id]
	cancel := slot.cancel
	done := slot.done
	slot.cancel = nil
	slot.jobs = nil
	slot.done = nil
	s.mu.Unlock()

	if done == nil {
		return
	}
	if targetState != "" {
		s.setWorkerState(id, targetState, "stopping worker", "")
	}
	if cancel != nil {
		cancel()
	}
	<-done
}

// @brief Gracefully cancel auto-update, drain the shared entry point, stop all four workers, halt storage sync, and flush the final purged database snapshot.
// @satisfies DES-112 DES-119 DES-136 DES-146 REQ-065 REQ-066 REQ-106 REQ-129 REQ-131
func (s *Supervisor) stopAll(timeout time.Duration, targetState string) {
	// Cancel any in-flight auto-update check/build immediately so shutdown respects TimeoutStopSec.
	s.stopAutoUpdate()

	// Drain the shared TCP entry point first while dispatch workers remain available to complete in-flight requests.
	s.stopEntryPoint(timeout)

	var stopWG sync.WaitGroup
	for _, id := range s.workerOrder {
		id := id
		stopWG.Add(1)
		go func() {
			defer stopWG.Done()
			s.stopWorker(id, targetState)
		}()
	}
	stopWG.Wait()
	s.wg.Wait()

	// Stop periodic database sync after all workers stopped writing, then flush a final purged snapshot.
	s.stopStorageSync()
	if s.store != nil {
		s.store.Purge(s.Now())
		if s.store.Path() != "" {
			if err := s.store.Save(); err != nil {
				if l := s.getLogger(); l != nil {
					l.Error("database final save failed: %v", err)
				}
			} else if l := s.getLogger(); l != nil {
				l.Info("database final save completed path=%s", s.store.Path())
			}
		}
	}
}

// @brief Immediately close the shared entry-point listener and cancel all workers, storage sync, and auto-update without waiting for drain.
// @satisfies DES-119 DES-136 DES-146 REQ-066 REQ-067 REQ-129
func (s *Supervisor) abortAll() {
	s.mu.Lock()
	srv := s.entryServer
	entryDone := s.entryDone
	storageCancel := s.storageCancel
	storageDone := s.storageDone
	autoUpdateCancel := s.autoUpdateCancel
	autoUpdateDone := s.autoUpdateDone
	s.entryServer = nil
	s.entryListener = nil
	s.entryDone = nil
	s.storageCancel = nil
	s.storageDone = nil
	s.autoUpdateCancel = nil
	s.autoUpdateDone = nil

	var cancels []context.CancelFunc
	for _, id := range s.workerOrder {
		slot := s.workers[id]
		if slot.cancel != nil {
			cancels = append(cancels, slot.cancel)
			slot.cancel = nil
		}
		slot.jobs = nil
		slot.done = nil
	}
	s.mu.Unlock()

	if srv != nil {
		_ = srv.Close()
	}
	if autoUpdateCancel != nil {
		autoUpdateCancel()
	}
	if storageCancel != nil {
		storageCancel()
	}
	for _, cancel := range cancels {
		cancel()
	}

	done := make(chan struct{})
	go func() {
		if entryDone != nil {
			<-entryDone
		}
		if autoUpdateDone != nil {
			<-autoUpdateDone
		}
		if storageDone != nil {
			<-storageDone
		}
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
	}
}

// @brief Reload configuration on SIGHUP and rebind the single shared listener with rollback on bind failure.
// @satisfies PRJ-019 DES-119 DES-144 REQ-063 REQ-064 REQ-119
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
	listenChanged := oldCfg.ListenAddr() != newCfg.ListenAddr()

	if oldCfg.PIDFile != newCfg.PIDFile {
		logger.Warning("pid-file changed in config (%s -> %s); active PID file remains %s until restart", oldCfg.PIDFile, newCfg.PIDFile, oldCfg.PIDFile)
		newCfg.PIDFile = oldCfg.PIDFile
	}
	if oldCfg.Database.Path != newCfg.Database.Path {
		logger.Warning("database:path changed in config (%s -> %s); active database path remains %s until restart", oldCfg.Database.Path, newCfg.Database.Path, oldCfg.Database.Path)
		newCfg.Database.Path = oldCfg.Database.Path
	}

	if listenChanged {
		newLn, bindErr := net.Listen("tcp", newCfg.ListenAddr())
		if bindErr != nil && oldCfg.HTTPPort == newCfg.HTTPPort && oldCfg.HTTPHost != newCfg.HTTPHost {
			// Same port with a different host (e.g. 127.0.0.1 -> 0.0.0.0) may collide with our own listener.
			s.stopEntryPoint(oldCfg.ShutdownTimeout)
			newLn, bindErr = net.Listen("tcp", newCfg.ListenAddr())
			if bindErr != nil {
				if oldLn, rbErr := net.Listen("tcp", oldCfg.ListenAddr()); rbErr == nil {
					s.startEntryPointWithListener(oldLn)
				} else {
					logger.Error("failed to restore previous listener %s after rollback: %v", oldCfg.ListenAddr(), rbErr)
				}
			}
		}
		if bindErr != nil {
			s.mu.Lock()
			s.lastReloadError = bindErr.Error()
			s.mu.Unlock()
			logger.Error("failed to rebind shared listener on %s; keeping active %s: %v", newCfg.ListenAddr(), s.ListenAddress(), bindErr)
			return
		}

		if syslogChanged {
			s.setLogger(NewLogger(newCfg.SyslogEnabled, newCfg.SyslogTag, newCfg.SyslogFacility, s.opts.Stderr))
			logger = s.getLogger()
		}

		oldSrv, oldDone := s.startEntryPointWithListener(newLn)
		actualAddr := newLn.Addr().String()

		s.mu.Lock()
		s.cfg = newCfg
		s.reloadCount++
		s.lastReloadAt = time.Now().UTC()
		s.lastReloadError = ""
		s.mu.Unlock()

		s.shutdownEntryServer(oldSrv, oldDone, newCfg.ShutdownTimeout)
		s.updateDispatchWorkerDetails(actualAddr)
		s.applyRuntimeSubconfigs(newCfg)
		s.printListeningURL(actualAddr)
		s.notifyLifecycleAsync(alerting.EventReload, "configuration reloaded")
		logger.Info("configuration reload completed (listen=http://%s)", actualAddr)
		return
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

	s.applyRuntimeSubconfigs(newCfg)
	s.notifyLifecycleAsync(alerting.EventReload, "configuration reloaded")
	logger.Info("configuration reload completed (listen=%s)", s.ListenAddress())
}

// @brief Gracefully stop and relaunch the shared entry point and all four workers in-process on SIGUSR1.
// @satisfies DES-119 REQ-063 REQ-065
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
			if oldCfg.Database.Path != newCfg.Database.Path {
				logger.Warning("database:path changed in config (%s -> %s); active database path remains %s until full restart", oldCfg.Database.Path, newCfg.Database.Path, oldCfg.Database.Path)
				newCfg.Database.Path = oldCfg.Database.Path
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
			if s.store != nil {
				s.store.UpdateConfig(newCfg.Database)
			}
			if s.autoUpdater != nil {
				s.autoUpdater.UpdateConfig(newCfg.AutoUpdate)
			}
		}
	}

	if err := s.startAll(true); err != nil {
		logger.Error("worker restart failed during SIGUSR1; attempting rollback to previous config: %v", err)
		s.mu.Lock()
		s.lastReloadError = err.Error()
		s.cfg = oldCfg
		s.mu.Unlock()
		if rbErr := s.startAll(false); rbErr != nil {
			logger.Error("rollback during SIGUSR1 also failed: %v", rbErr)
			return
		}
	}
	logger.Info("soft restart complete (pid=%d listen=%s)", os.Getpid(), s.ListenAddress())
}

// @brief Format non-secret runtime metadata for service lifecycle notifications.
// @satisfies CTN-020 DES-144 REQ-118 REQ-119 REQ-120
func (s *Supervisor) lifecycleDetail(action string) string {
	status := s.AppStatus()
	listen := status.ListenAddress
	if listen == "" {
		listen = "unbound"
	}
	return fmt.Sprintf("Service %s (program=%s, version=%s, pid=%d, listen=http://%s)",
		action, status.Program, status.Version, status.PID, listen)
}

// @brief Return the alerting worker completion channel and whether THR:main#alerting is currently running.
// @satisfies DES-144 REQ-120
func (s *Supervisor) alertingWorkerRunningDone() (<-chan struct{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	slot := s.workers[WorkerAlerting]
	if slot == nil || slot.snapshot.State != StateRunning || slot.done == nil || s.alertEngine == nil {
		return nil, false
	}
	return slot.done, true
}

// @brief Queue a non-blocking lifecycle notification when THR:main#alerting is running.
// @satisfies PRJ-019 DES-144 REQ-118 REQ-119
func (s *Supervisor) notifyLifecycleAsync(eventType, action string) {
	if _, ok := s.alertingWorkerRunningDone(); !ok {
		return
	}
	s.alertEngine.EnqueueLifecycle(eventType, s.lifecycleDetail(action))
}

// @brief Compute the bounded timeout for synchronous shutdown notification delivery.
// @satisfies DES-144 REQ-120
func shutdownNotifyTimeout(shutdownTimeout time.Duration) time.Duration {
	half := shutdownTimeout / 2
	if half < 500*time.Millisecond {
		half = 500 * time.Millisecond
	}
	if half > 5*time.Second {
		half = 5 * time.Second
	}
	return half
}

// @brief Format non-secret update metadata for automatic self-update lifecycle notifications.
// @satisfies CTN-020 DES-146 DES-148 REQ-130 REQ-131
func (s *Supervisor) updateLifecycleDetail(res updater.Result) string {
	status := s.AppStatus()
	return fmt.Sprintf("Service updated from %s to %s and restarting (program=%s, previous_version=%s, new_version=%s, pid=%d, exit_code=%d)",
		res.CurrentVersion, res.LatestVersion, status.Program, res.CurrentVersion, res.LatestVersion, status.PID, ExitHardRestart)
}

// @brief Execute the systemd-compatible graceful restart sequence after atomic binary replacement, returning ExitHardRestart (75).
// @satisfies PRJ-020 DES-116 DES-146 DES-148 REQ-130 REQ-131
func (s *Supervisor) handleAutoUpdateRestart(res updater.Result, sigCh chan os.Signal) int {
	s.getLogger().Info("auto-update completed (%s -> %s); initiating graceful restart (exit %d)",
		res.CurrentVersion, res.LatestVersion, ExitHardRestart)
	timeout := s.currentConfig().ShutdownTimeout

	if workerDone, ok := s.alertingWorkerRunningDone(); ok {
		notifyTimeout := shutdownNotifyTimeout(timeout)
		notifyCtx, cancelNotify := context.WithTimeout(context.Background(), notifyTimeout)
		notifyDone := make(chan struct{})
		detail := s.updateLifecycleDetail(res)
		go func() {
			defer close(notifyDone)
			_ = s.alertEngine.EnqueueLifecycleWait(notifyCtx, alerting.EventUpdate, detail)
		}()

		aborted := false
	notifyWait:
		for {
			select {
			case <-notifyDone:
				break notifyWait
			case <-workerDone:
				cancelNotify()
				<-notifyDone
				break notifyWait
			case sig, ok := <-sigCh:
				if !ok {
					<-notifyDone
					break notifyWait
				}
				if sig == syscall.SIGTERM || sig == syscall.SIGINT {
					s.getLogger().Warning("received %v during auto-update restart notification: forcing immediate abort", sig)
					cancelNotify()
					s.abortAll()
					<-notifyDone
					aborted = true
					break notifyWait
				}
			}
		}
		cancelNotify()
		if aborted {
			return ExitError
		}
	}

	done := make(chan struct{})
	go func() {
		s.stopAll(timeout, StateStopping)
		close(done)
	}()

	for {
		select {
		case <-done:
			return ExitHardRestart
		case sig, ok := <-sigCh:
			if !ok {
				<-done
				return ExitHardRestart
			}
			if sig == syscall.SIGTERM || sig == syscall.SIGINT {
				s.getLogger().Warning("received %v during auto-update graceful stop: forcing immediate abort", sig)
				s.abortAll()
				<-done
				return ExitError
			}
		}
	}
}

// @brief Perform graceful shutdown on SIGTERM/SIGINT, emitting a bounded shutdown notification before stopping workers and aborting immediately on a second signal.
// @satisfies PRJ-019 DES-144 REQ-063 REQ-066 REQ-120
func (s *Supervisor) handleGracefulShutdown(sigCh chan os.Signal) int {
	timeout := s.currentConfig().ShutdownTimeout

	if workerDone, ok := s.alertingWorkerRunningDone(); ok {
		notifyTimeout := shutdownNotifyTimeout(timeout)
		notifyCtx, cancelNotify := context.WithTimeout(context.Background(), notifyTimeout)
		notifyDone := make(chan struct{})
		detail := s.lifecycleDetail("shutting down")
		go func() {
			defer close(notifyDone)
			_ = s.alertEngine.EnqueueLifecycleWait(notifyCtx, alerting.EventShutdown, detail)
		}()

		aborted := false
	notifyWait:
		for {
			select {
			case <-notifyDone:
				break notifyWait
			case <-workerDone:
				cancelNotify()
				<-notifyDone
				break notifyWait
			case sig, ok := <-sigCh:
				if !ok {
					<-notifyDone
					break notifyWait
				}
				if sig == syscall.SIGTERM || sig == syscall.SIGINT {
					s.getLogger().Warning("received second %v during shutdown: forcing immediate abort", sig)
					cancelNotify()
					s.abortAll()
					<-notifyDone
					aborted = true
					break notifyWait
				}
			}
		}
		cancelNotify()
		if aborted {
			return ExitError
		}
	}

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
