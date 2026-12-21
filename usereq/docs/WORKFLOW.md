# systemmonitor Runtime Workflow

## Execution Units Index

| ID | Type | Parent process | Role | Entrypoint(s) | Defining file(s) |
| --- | --- | --- | --- | --- | --- |
| `PROC:main` | Process | Shell or systemd user manager | Check versions, dispatch CLI commands, or supervise the shared TCP/IP entry point and four-thread daemon (`--serve`) | `main`, `cli.Run`, `Supervisor.Run` | `cmd/systemmonitor/main.go`, `cmd/sysmon/main.go`, `src/cli/core.go`, `src/service/supervisor.go` |
| `PROC:go-manage` | Process | `PROC:main` | Install both programs or locate installed executables on Linux | External Go toolchain | `src/cli/management.go` |
| `PROC:go-update` | Process | `PROC:main` | Build and stage versioned `systemmonitor` and `sysmon` binaries into an isolated temporary `GOBIN` directory during automatic service self-update | External Go toolchain | `src/updater/updater.go` |
| `PROC:systemctl` | Process | `PROC:main` | Report systemd running state and best-effort failed unit names on Linux | External `systemctl` executable | `src/monitoring/systemctl.go` |
| `THR:main#tcp-entrypoint` | Thread (goroutine) | `PROC:main` | Accept all incoming TCP/HTTP traffic on the single configured listener (`http_server:host:port`) and dispatch requests via internal channels to `http-server` or `rest-server` | `startEntryPointWithListener`, `dispatchRequest` | `src/service/supervisor.go` |
| `THR:main#http-server` | Thread (goroutine) | `PROC:main` | Consume dispatched UI jobs from its internal channel and serve the embedded PWA (`index.html`, `app.js`, `style.css`, `sw.js`, `manifest.webmanifest`, icons) and runtime `/config.json` | `startDispatchWorker`, `web.NewHTTPHandler` | `src/service/supervisor.go`, `src/web/http_server.go` |
| `THR:main#rest-server` | Thread (goroutine) | `PROC:main` | Consume dispatched `/api` and `/api/*` jobs from its internal channel and serve versioned REST API endpoints (`/api/v1/*`) including monitoring, bucketed CPU/memory/swap history, alerting, and Web Push subscription management | `startDispatchWorker`, `web.NewRESTHandler` | `src/service/supervisor.go`, `src/web/rest_server.go`, `src/web/history.go`, `src/sysinfo/metrics.go`, `src/monitoring/monitoring.go`, `src/storage/database.go`, `src/alerting/engine.go`, `src/alerting/webpush.go` |
| `THR:main#monitoring` | Thread (goroutine) | `PROC:main` | Execute modular periodic single- and multi-target monitoring probes (`systemctl`, `resources`, `systemd_units`, `http_tls`, `dns`, `sockets`, `network`, `sysctl`, `disk`, `ntp`, `files`, `certificates`) at independent per-module cadences, record CPU/memory/swap history into `storage.Store`, maintain mutex-protected snapshots with per-check sub-results, and publish alertable samples non-blockingly to alerting | `startMonitoringWorker`, `monitoring.Runner.Run` | `src/service/supervisor.go`, `src/monitoring/monitoring.go`, `src/monitoring/checks_config.go`, `src/monitoring/systemctl.go`, `src/monitoring/resources.go`, `src/monitoring/systemd_units.go`, `src/monitoring/http_tls.go`, `src/monitoring/dns.go`, `src/monitoring/sockets.go`, `src/monitoring/network.go`, `src/monitoring/sysctl.go`, `src/monitoring/disk.go`, `src/monitoring/ntp.go`, `src/monitoring/files.go`, `src/monitoring/certificates.go` |
| `THR:main#alerting` | Thread (goroutine) | `PROC:main` | Consume monitoring samples and service lifecycle requests, evaluate per-key hysteresis and anti-flood controls, store recent events, and execute parallel Pushover and Web Push HTTPS delivery | `startAlertingWorker`, `alerting.Engine.Run` | `src/service/supervisor.go`, `src/alerting/engine.go`, `src/alerting/pushover.go`, `src/alerting/webpush.go` |
| `THR:main#storage-sync` | Thread (goroutine) | `PROC:main` | Periodically purge expired records and flush dirty in-memory monitoring database snapshots atomically to disk on `database:save-interval-sec` ticks | `startStorageSync`, `storage.Store.Run` | `src/service/supervisor.go`, `src/storage/database.go` |
| `THR:main#auto-update` | Thread (goroutine) | `PROC:main` | Periodically query the Go module proxy for newer releases, build and verify staged binaries on Linux, atomically replace executables, and trigger graceful restart exit `75` | `startAutoUpdate`, `updater.Updater.Run` | `src/service/supervisor.go`, `src/updater/updater.go` |

## Execution Units

### PROC:main

**Entrypoints** — Both command packages (`cmd/systemmonitor/main.go`, `cmd/sysmon/main.go`) pass arguments and standard streams to `cli.Run` and exit with its status. The command packages are outside the shared source tree.

**Lifecycle** — One invocation evaluates command precedence. A version report (`--ver`/`--version`) bypasses the version gate and takes precedence over help and `--serve`. When `--serve` is requested (and neither `--ver`/`--version` nor `--help` is present), the process bypasses the online version check, loads and validates service configuration, acquires an exclusively `flock`-locked PID file, initializes syslog (with structured stderr fallback), launches all four supervised workers, and runs a POSIX signal loop handling `SIGHUP` (reload), `SIGUSR1` (soft in-process restart), `SIGUSR2` (immediate hard restart returning exit status 75), and `SIGTERM`/`SIGINT` (graceful shutdown returning exit status 0, or immediate abort returning 1 on a second termination signal). Otherwise, help takes precedence over upgrades, removal, and configuration commands; unrecognized commands display help.

**Internal Call-Trace Tree**

- `Run(...)`: `Resolve home and initialize the HTTP client, clock, streams, and process runner` [`src/cli/core.go`]
  - `dispatch(...)`: `Apply version gating, command precedence, and dispatch the selected mode` [`src/cli/core.go`]
    - `checkDisabled(...)`: `Read the version-check switch without creating configuration files` [`src/cli/config.go`]
      - `load(...)`: `Decode the JSON object` [`src/cli/config.go`]
        - `validSurrogates(...)`: `Reject isolated UTF-16 surrogate escapes` [`src/cli/config.go`]
        - `jsonType(...)`: `Name an invalid root type` [`src/cli/config.go`]
    - `checkVersions(...)`: `Run a gated check or an unconditional two-source report` [`src/cli/version_check.go`]
      - `idle(...)`: `Compare the cached deadline with the current epoch` [`src/cli/version_check.go`]
      - `fetch(...)`: `Request the module version or GitHub release tag` [`src/cli/version_check.go`]
        - `networkError(...)`: `Classify timeout and transport failures` [`src/cli/version_check.go`]
        - `trimVersion(...)`: `Strip the tag prefix` [`src/cli/version_check.go`]
      - `versionTuple(...)`: `Parse leading integers for version comparison` [`src/cli/version_check.go`]
        - `trimVersion(...)`: `Strip the version prefix` [`src/cli/version_check.go`]
      - `notify(...)`: `Write a colored status message` [`src/cli/version_check.go`]
      - `saveCache(...)`: `Persist four timestamps based on the proxy result` [`src/cli/version_check.go`]
    - `serve(...)`: `Load validated service configuration and execute the supervised daemon runtime` [`src/cli/core.go`]
      - `LoadServiceConfig(...)`: `Read, validate, and resolve service, shared entry-point, REST CORS, monitoring, alerting, database, and auto_update settings from config.json` [`src/cli/config.go`]
        - `load(...)`: `Decode the JSON object when config.json exists` [`src/cli/config.go`]
        - `validate(...)`: `Verify schema sections, parameter names, and typed constraints` [`src/cli/config.go`]
        - `resolve(...)`: `Look up canonical schema sections for service, http_server, rest_server, monitoring, alerting, database, and auto_update` [`src/cli/config.go`]
        - `effective(...)`: `Resolve stored overrides against schema defaults` [`src/cli/config.go`]
        - `ResolveCORSOrigin(...)`: `Derive default CORS origin from shared bind host and port when unset` [`src/service/config.go`]
        - `ResolvePIDFile(...)`: `Derive default PID path from XDG_RUNTIME_DIR or home fallback when unset` [`src/service/config.go`]
        - `ResolveWebPushStateFile(...)`: `Derive default Web Push state file path under $HOME/.local/state/systemmonitor/webpush.json when unset` [`src/service/config.go`]
        - `ResolveDatabaseFile(...)`: `Derive default monitoring database file path under $HOME/.local/state/systemmonitor/monitoring.db.gz when unset` [`src/service/config.go`]
        - `Validate(...)`: `Verify runtime invariants for PID file, shared listen host/port, shutdown timeout, syslog facility, monitoring, alerting, database, and auto_update bounds` [`src/service/config.go`]
          - `ParseFacility(...)`: `Validate canonical syslog facility name` [`src/service/syslog.go`]
      - `NewSupervisor(...)`: `Construct the supervisor with four active worker slots, procfs collectors, in-memory database store, monitoring runner with systemctl and resources modules, alerting engine, auto-updater, and bounded sample channel` [`src/service/supervisor.go`]
        - `NewStore(...)`: `Construct the thread-safe in-memory monitoring time-series database` [`src/storage/database.go`]
        - `newProcResourceSampler(...)`: `Construct a dedicated sysinfo.Collector-backed resource sampler isolated from REST polling` [`src/service/supervisor.go`]
          - `NewCollector(...)`: `Initialize the dedicated procfs metrics collector for resources monitoring` [`src/sysinfo/metrics.go`]
        - `NewRegistry(...)`: `Initialize the pluggable monitoring module registry` [`src/monitoring/monitoring.go`]
        - `NewSystemctlModule(...)`: `Construct the systemctl system-state monitoring module` [`src/monitoring/systemctl.go`]
        - `NewResourcesModule(...)`: `Construct the pluggable CPU, memory, and swap monitoring module backed by storageHistoryAdapter` [`src/monitoring/resources.go`]
        - `NewSystemdUnitsModule(...)`: `Construct the multi-target systemd_units monitoring module` [`src/monitoring/systemd_units.go`]
        - `NewHTTPTLSModule(...)`: `Construct the pure-net/tls multi-target http_tls monitoring module` [`src/monitoring/http_tls.go`]
        - `NewDNSModule(...)`: `Construct the multi-target system/UDP/TCP dns monitoring module` [`src/monitoring/dns.go`]
        - `NewSocketsModule(...)`: `Construct the procfs /proc/net listening-sockets monitoring module` [`src/monitoring/sockets.go`]
        - `NewNetworkModule(...)`: `Construct the interface and /proc/net/route IPv4 routing monitoring module` [`src/monitoring/network.go`]
        - `NewSysctlModule(...)`: `Construct the /proc/sys runtime kernel-parameter monitoring module` [`src/monitoring/sysctl.go`]
        - `NewDiskModule(...)`: `Construct the syscall.Statfs mount-point capacity monitoring module` [`src/monitoring/disk.go`]
        - `NewNTPModule(...)`: `Construct the read-only syscall.Adjtimex kernel NTP synchronization monitoring module` [`src/monitoring/ntp.go`]
        - `NewFilesModule(...)`: `Construct the unprivileged file-existence, freshness, and JSON-status monitoring module` [`src/monitoring/files.go`]
        - `NewCertificatesModule(...)`: `Construct the unprivileged TLS endpoint and PEM file X.509 certificate expiration monitoring module` [`src/monitoring/certificates.go`]
        - `NewRunner(...)`: `Construct the per-module scheduled monitoring probe runner with HistoryStore and bounded sample channel` [`src/monitoring/monitoring.go`]
        - `NewPushoverClient(...)`: `Construct the Pushover v1 HTTPS delivery client` [`src/alerting/pushover.go`]
        - `NewWebPushClient(...)`: `Construct the pure-stdlib RFC 8291/8292 Web Push delivery client` [`src/alerting/webpush.go`]
        - `NewEngine(...)`: `Construct the hysteresis and anti-flood alerting engine and initialize the WebPushStore when enabled` [`src/alerting/engine.go`]
          - `NewWebPushStore(...)`: `Load existing VAPID keys and subscriptions or generate and persist a P-256 keypair with 0600 permissions` [`src/alerting/webpush.go`]
        - `New(...)`: `Construct the pure-stdlib periodic auto-updater with configured proxy, platform, executable path, and Go toolchain hooks` [`src/updater/updater.go`]
        - `NewCollector(...)`: `Initialize the Linux procfs metrics collector for REST API polling` [`src/sysinfo/metrics.go`]
      - `Run(...)`: `Validate config, open syslog, acquire PID lock, reload monitoring database, start shared listener, workers, storage sync, and auto-update, and dispatch OS signals and update restarts` [`src/service/supervisor.go`]
        - `Validate(...)`: `Re-verify runtime service configuration invariants` [`src/service/config.go`]
        - `NewLogger(...)`: `Open Linux syslog writer or fall back to structured stderr logging` [`src/service/syslog.go`]
          - `ParseFacility(...)`: `Map facility name to syslog priority` [`src/service/syslog.go`]
          - `writeFallback(...)`: `Emit a structured fallback notice under mutex` [`src/service/syslog.go`]
            - `writeFallbackLocked(...)`: `Format and write a timestamped fallback record` [`src/service/syslog.go`]
        - `setLogger(...)`: `Store the active logger, propagate it to monitoring, alerting, storage, and auto-update subsystems, and close any replaced writer` [`src/service/supervisor.go`]
          - `SetLogger(...)`: `Update monitoring runner log sink` [`src/monitoring/monitoring.go`]
          - `SetLogger(...)`: `Update alerting engine log sink` [`src/alerting/engine.go`]
          - `SetLogger(...)`: `Update storage store log sink` [`src/storage/database.go`]
          - `SetLogger(...)`: `Update auto-updater log sink` [`src/updater/updater.go`]
          - `Close(...)`: `Close an open syslog connection` [`src/service/syslog.go`]
        - `AcquirePIDFile(...)`: `Create parent directories, acquire non-blocking flock, write PID, and fsync` [`src/service/pidfile.go`]
        - `Load(...)`: `Reload persisted gzip-JSON monitoring database on boot and apply retention purge, failing startup without modifying corrupted files` [`src/storage/database.go`]
          - `normalizePoints(...)`: `Sort and deduplicate loaded series samples by timestamp` [`src/storage/database.go`]
          - `purgeLocked(...)`: `Remove records strictly older than retention-days` [`src/storage/database.go`]
        - `Stats(...)`: `Read startup series and point totals for informational logging` [`src/storage/database.go`]
        - `Info(...)`: `Emit informational lifecycle log records` [`src/service/syslog.go`]
          - `log(...)`: `Dispatch formatted message to syslog or fallback writer` [`src/service/syslog.go`]
        - `startAll(...)`: `Bind one shared TCP listener, launch all four active workers (alerting before monitoring), launch THR:main#storage-sync, and start the entry-point HTTP server` [`src/service/supervisor.go`]
          - `currentConfig(...)`: `Read the active configuration copy under read lock` [`src/service/supervisor.go`]
          - `ListenAddr(...)`: `Format the single shared TCP/IP bind host and port` [`src/service/config.go`]
          - `startWorker(...)`: `Prepare worker state and launch the matching dispatch, monitoring, or alerting goroutine` [`src/service/supervisor.go`]
            - `setWorkerState(...)`: `Update worker snapshot and log state transition` [`src/service/supervisor.go`]
            - `startDispatchWorker(...)`: `Create internal job channel and spawn THR:main#http-server or THR:main#rest-server` [`src/service/supervisor.go`]
              - `NewHTTPHandler(...)`: `Construct the HTTP ServeMux for /config.json and embedded assets` [`src/web/http_server.go`]
              - `NewRESTHandler(...)`: `Construct the REST ServeMux with CORS middleware` [`src/web/rest_server.go`]
            - `startAlertingWorker(...)`: `Spawn THR:main#alerting consuming samples and delivering Pushover alerts` [`src/service/supervisor.go`]
            - `startMonitoringWorker(...)`: `Spawn THR:main#monitoring running periodic probes` [`src/service/supervisor.go`]
          - `startStorageSync(...)`: `Spawn THR:main#storage-sync for periodic database purge and dirty flush` [`src/service/supervisor.go`]
          - `startAutoUpdate(...)`: `Spawn THR:main#auto-update for periodic Go proxy update checking and atomic binary replacement` [`src/service/supervisor.go`]
          - `startEntryPointWithListener(...)`: `Spawn THR:main#tcp-entrypoint serving the single TCP listener` [`src/service/supervisor.go`]
        - `printListeningURL(...)`: `Print the bound HTTP application URL to stdout once the shared listener is ready` [`src/service/supervisor.go`]
        - `notifyLifecycleAsync(...)`: `Enqueue a non-blocking startup notification into THR:main#alerting when running` [`src/service/supervisor.go`]
          - `alertingWorkerRunningDone(...)`: `Check whether THR:main#alerting is currently running and retrieve its completion channel` [`src/service/supervisor.go`]
          - `lifecycleDetail(...)`: `Format non-secret program, version, PID, and listening address metadata` [`src/service/supervisor.go`]
          - `EnqueueLifecycle(...)`: `Push a non-blocking lifecycle request onto Engine.lifecycleCh` [`src/alerting/engine.go`]
        - `handleReload(...)`: `Reload config on SIGHUP, update syslog if changed, propagate monitoring and alerting settings live, rebind the single shared listener with rollback on bind failure, and enqueue a reload notification` [`src/service/supervisor.go`]
          - `LoadServiceConfig(...)`: `Reload and validate configuration via injected loader` [`src/cli/config.go`]
          - `ListenAddr(...)`: `Compare previous and updated shared bind endpoints` [`src/service/config.go`]
          - `stopEntryPoint(...)`: `Stop the previous entry-point listener when same-port host change requires release before rebind` [`src/service/supervisor.go`]
          - `startEntryPointWithListener(...)`: `Swap in the newly bound shared entry-point server or restore previous listener on rollback` [`src/service/supervisor.go`]
          - `shutdownEntryServer(...)`: `Gracefully drain the replaced entry-point HTTP server` [`src/service/supervisor.go`]
          - `updateDispatchWorkerDetails(...)`: `Update running HTTP and REST worker details with the rebound address` [`src/service/supervisor.go`]
          - `applyRuntimeSubconfigs(...)`: `Propagate reloaded monitoring, alerting, database, and auto_update settings live and refresh worker details` [`src/service/supervisor.go`]
            - `UpdateConfig(...)`: `Apply reloaded monitoring poll/resources intervals and module toggles live` [`src/monitoring/monitoring.go`]
            - `UpdateConfig(...)`: `Apply reloaded alerting thresholds, anti-flood limits, and Pushover settings live` [`src/alerting/engine.go`]
            - `UpdateConfig(...)`: `Apply reloaded database save interval and retention period live and immediately enforce retention` [`src/storage/database.go`]
            - `UpdateConfig(...)`: `Apply reloaded auto_update enabled flag and check interval live` [`src/updater/updater.go`]
          - `printListeningURL(...)`: `Print the rebound HTTP application URL to stdout after SIGHUP listener rebind` [`src/service/supervisor.go`]
          - `notifyLifecycleAsync(...)`: `Enqueue a non-blocking reload notification using newly applied alerting settings` [`src/service/supervisor.go`]
        - `handleSoftRestart(...)`: `Drain the entry point, stop all four workers, halt storage sync and flush database, reload config, and relaunch entry point, workers, and storage sync in-process on SIGUSR1` [`src/service/supervisor.go`]
          - `stopAll(...)`: `Cancel auto-update, drain the shared entry point, concurrently stop all four workers, halt THR:main#storage-sync, and flush a final purged database snapshot` [`src/service/supervisor.go`]
            - `stopAutoUpdate(...)`: `Cancel THR:main#auto-update and wait for exit` [`src/service/supervisor.go`]
            - `stopEntryPoint(...)`: `Gracefully shut down the single shared entry-point HTTP server` [`src/service/supervisor.go`]
              - `shutdownEntryServer(...)`: `Drain in-flight connections or close on timeout` [`src/service/supervisor.go`]
            - `stopWorker(...)`: `Cancel one dispatch or worker goroutine and wait for exit` [`src/service/supervisor.go`]
            - `stopStorageSync(...)`: `Cancel THR:main#storage-sync and wait for exit` [`src/service/supervisor.go`]
            - `Purge(...)`: `Remove records strictly older than retention-days before final flush` [`src/storage/database.go`]
            - `Save(...)`: `Persist the final gzip-JSON database snapshot atomically to disk` [`src/storage/database.go`]
          - `LoadServiceConfig(...)`: `Reload and validate configuration before worker relaunch` [`src/cli/config.go`]
          - `startAll(...)`: `Rebind shared listener and relaunch all four workers with incremented restart counters (with rollback on failure)` [`src/service/supervisor.go`]
        - `handleAutoUpdateRestart(...)`: `Log completed update, emit bounded second-signal-abortable update lifecycle notification, stop workers and flush database, and exit 75 for systemd restart` [`src/service/supervisor.go`]
          - `alertingWorkerRunningDone(...)`: `Guard update notification against an inactive alerting worker` [`src/service/supervisor.go`]
          - `shutdownNotifyTimeout(...)`: `Compute bounded update notification timeout min(5s, max(500ms, shutdownTimeout/2))` [`src/service/supervisor.go`]
          - `updateLifecycleDetail(...)`: `Format non-secret program, previous version, new version, PID, and exit 75 metadata` [`src/service/supervisor.go`]
          - `EnqueueLifecycleWait(...)`: `Enqueue update notification into THR:main#alerting and wait until completion or context cancellation` [`src/alerting/engine.go`]
          - `stopAll(...)`: `Cancel auto-update, drain the shared entry point, stop all four workers, halt storage sync, and flush the purged database` [`src/service/supervisor.go`]
          - `abortAll(...)`: `Close the shared listener and cancel all workers immediately on termination signal during restart` [`src/service/supervisor.go`]
        - `handleGracefulShutdown(...)`: `Emit a bounded second-signal-abortable shutdown notification before draining the entry point and stopping workers on SIGTERM/SIGINT` [`src/service/supervisor.go`]
          - `alertingWorkerRunningDone(...)`: `Guard shutdown notification against an inactive alerting worker` [`src/service/supervisor.go`]
          - `shutdownNotifyTimeout(...)`: `Compute bounded shutdown notification timeout min(5s, max(500ms, shutdownTimeout/2))` [`src/service/supervisor.go`]
          - `lifecycleDetail(...)`: `Format non-secret shutdown runtime metadata` [`src/service/supervisor.go`]
          - `EnqueueLifecycleWait(...)`: `Enqueue shutdown notification into THR:main#alerting and wait until completion or context cancellation` [`src/alerting/engine.go`]
          - `stopAll(...)`: `Drain the shared entry point and stop all four workers` [`src/service/supervisor.go`]
          - `abortAll(...)`: `Close the shared listener and cancel all workers immediately without waiting for drain` [`src/service/supervisor.go`]
        - `abortAll(...)`: `Abort the shared listener and all workers immediately on startup failure or SIGUSR2 hard restart` [`src/service/supervisor.go`]
        - `Release(...)`: `Verify PID inode via os.SameFile, unlink PID file, unlock flock, and close descriptor` [`src/service/pidfile.go`]
    - `upgrade(...)`: `Choose proxy or direct installation and optionally create a private module cache` [`src/cli/management.go`]
      - `manual(...)`: `Print non-Linux installation instructions` [`src/cli/management.go`]
      - `fail(...)`: `Report installer failures` [`src/cli/core.go`]
    - `uninstall(...)`: `Check both binary identities before removal` [`src/cli/management.go`]
      - `manual(...)`: `Print non-Linux removal instructions` [`src/cli/management.go`]
      - `fail(...)`: `Report lookup or removal errors` [`src/cli/core.go`]
    - `configure(...)`: `Check arity and execute the selected configuration command` [`src/cli/config.go`]
      - `usage(...)`: `Build usage examples from defaults` [`src/cli/config.go`]
        - `effective(...)`: `Resolve schema defaults` [`src/cli/config.go`]
        - `compact(...)`: `Encode section values as JSON` [`src/cli/config.go`]
      - `bootstrap(...)`: `Create an absent configuration file` [`src/cli/config.go`]
        - `persist(...)`: `Flush and replace a file in its own directory` [`src/cli/config.go`]
      - `load(...)`: `Decode the document except in raw mode` [`src/cli/config.go`]
        - `validSurrogates(...)`: `Validate escaped code units` [`src/cli/config.go`]
        - `jsonType(...)`: `Describe a root type error` [`src/cli/config.go`]
      - `validate(...)`: `Check stored sections, parameters, and typed values` [`src/cli/config.go`]
        - `unknown(...)`: `List unknown keys` [`src/cli/config.go`]
        - `sectionNames(...)`: `Read schema section names` [`src/cli/config.go`]
        - `names(...)`: `Read parameter names` [`src/cli/config.go`]
        - `jsonType(...)`: `Describe a type mismatch` [`src/cli/config.go`]
        - `validateValue(...)`: `Check selection, string, or integer bounds constraints` [`src/cli/config.go`]
          - `asInt(...)`: `Verify integral numeric values` [`src/cli/config.go`]
          - `compact(...)`: `Encode invalid values for diagnostics` [`src/cli/config.go`]
      - `resolve(...)`: `Resolve section and parameter tokens` [`src/cli/config.go`]
        - `sectionNames(...)`: `List sections` [`src/cli/config.go`]
        - `names(...)`: `List parameters` [`src/cli/config.go`]
      - `effective(...)`: `Read resolved values for get` [`src/cli/config.go`]
      - `compact(...)`: `Encode JSON output` [`src/cli/config.go`]
      - `render(...)`: `Build a full or selected configuration tree` [`src/cli/render.go`]
        - `effective(...)`: `Resolve values or documentation defaults` [`src/cli/config.go`]
        - `printNode(...)`: `Describe the current typed value` [`src/cli/render.go`]
          - `compact(...)`: `Quote selection or string values` [`src/cli/config.go`]
          - `table(...)`: `Measure and format value rows` [`src/cli/render.go`]
        - `infoNode(...)`: `Describe valid values, bounds, and example commands` [`src/cli/render.go`]
          - `compact(...)`: `Encode the default` [`src/cli/config.go`]
          - `table(...)`: `Measure and format documentation rows` [`src/cli/render.go`]
        - `write(...)`: `Recursively write node and detail lines` [`src/cli/render.go`]
      - `update(...)`: `Set or reset a section or parameter` [`src/cli/config.go`]
        - `parseCLIValue(...)`: `Parse a typed CLI operand for selection, string, or integer parameters` [`src/cli/config.go`]
        - `prune(...)`: `Remove default-valued parameters, normalize integers, and omit empty sections` [`src/cli/config.go`]
          - `isDefault(...)`: `Compare a stored parameter value against its schema default` [`src/cli/config.go`]
          - `asInt(...)`: `Normalize integral JSON numbers` [`src/cli/config.go`]
        - `validate(...)`: `Recheck the sparse object using the validation subtree above` [`src/cli/config.go`]
      - `persist(...)`: `Commit a validated mutation atomically` [`src/cli/config.go`]
    - `fail(...)`: `Write a diagnostic and return one` [`src/cli/core.go`]

Package initialization calls `proxyURL(...)` to escape uppercase letters in the module path and loads the embedded notification palette from `src/cli/colors.json`. Both declarations are in `src/cli/version_check.go`.

**External boundaries** — Go runtime, Linux kernel (signals, `flock`, sockets, `/proc`), Linux syslog daemon (`log/syslog`), systemd user manager, standard streams, filesystem, HTTP transport, Unicode display-width library, and the Go executable.

### PROC:go-manage

**Entrypoint** — The external `go` executable selected from PATH.

**Lifecycle** — On Linux, upgrades run one `go install` for both commands. Removal uses `go env -json GOBIN GOPATH` to find the installation directory. The parent waits for completion and checks the result.

**Internal Call-Trace Tree** — No internal functions. The external process starts in `upgrade(...)` or `uninstall(...)` in `src/cli/management.go`.

**External boundaries** — Go module proxy, checksum database, GitHub repository, and local toolchain directories.

### PROC:go-update

**Entrypoint** — The external `go` executable resolved from `PATH` or standard Linux fallbacks (`/usr/local/go/bin/go`, `/usr/bin/go`, `/snap/bin/go`) by `Updater.ResolveGoBinary` and launched under `context.Context` cancellation via `defaultCommandRunner`.

**Lifecycle** — Spawned on Linux from `THR:main#auto-update` when the Go module proxy reports a strictly newer version, running `GOPROXY=https://proxy.golang.org GOBIN=<stageDir> go install github.com/Ogekuri/Linux-System-Monitor/cmd/systemmonitor@v<latest> github.com/Ogekuri/Linux-System-Monitor/cmd/sysmon@v<latest>`. Killed immediately if the service shutdown context is canceled.

**Internal Call-Trace Tree** — No internal functions. The external process starts in `defaultCommandRunner(...)` in `src/updater/updater.go`.

**External boundaries** — Go module proxy (`https://proxy.golang.org`), Go checksum database, Go toolchain build cache, and the temporary staging directory.

### PROC:systemctl

**Entrypoint** — The external `systemctl` executable invoked under bounded context timeout by `DefaultCommandRunner`.

**Lifecycle** — Spawned periodically from `THR:main#monitoring` to execute `systemctl is-system-running` and, best-effort when state is `degraded`, `systemctl --failed --no-legend --plain --no-pager`. Terminated automatically when the probe context expires.

**Internal Call-Trace Tree** — No internal functions. The external process starts in `DefaultCommandRunner(...)` in `src/monitoring/systemctl.go`.

**External boundaries** — Linux systemd manager (D-Bus / systemd socket) and OS process execution.

### THR:main#tcp-entrypoint

**Entrypoint** — Shared TCP/IP entry-point goroutine spawned by `Supervisor.startEntryPointWithListener` serving a single `http.Server` bound to `http_server:host:port` with handler `Supervisor.dispatchRequest`.

**Lifecycle** — Bound and started during `Supervisor.startAll` after the four workers are initialized, rebound with rollback on `SIGHUP` when `http_server:host` or `http_server:port` changes, drained and restarted on `SIGUSR1`, drained via `http.Server.Shutdown` before worker cancellation on `SIGTERM`/`SIGINT`, and closed immediately without draining on `SIGUSR2` or a second termination signal.

**Internal Call-Trace Tree**

- `startEntryPointWithListener(...)` (goroutine closure): `Accept incoming HTTP/REST requests on the single TCP listener until shutdown or close` [`src/service/supervisor.go`]
  - `dispatchRequest(...)`: `Route /api and /api/* to THR:main#rest-server and all other paths to THR:main#http-server over internal channels, returning HTTP 503 if unavailable` [`src/service/supervisor.go`]
    - `isRESTPath(...)`: `Classify whether request path targets /api or /api/*` [`src/service/supervisor.go`]
    - `writeServiceUnavailable(...)`: `Write HTTP 503 no-store JSON error (with configured CORS headers for REST routes) when the target worker is stopped, errored, or panicked` [`src/service/supervisor.go`]
      - `CORSOrigin(...)`: `Resolve active Access-Control-Allow-Origin for REST 503 responses` [`src/service/supervisor.go`]
        - `ResolveCORSOrigin(...)`: `Derive fallback HTTP origin when explicit origin is empty` [`src/service/config.go`]

**External boundaries** — Go `net/http` server, single TCP listener socket, and external web browsers or API HTTP clients.

### THR:main#http-server

**Entrypoint** — Worker goroutine spawned by `Supervisor.startDispatchWorker` reading `dispatchJob` items from its internal Go channel and executing `web.NewHTTPHandler`.

**Lifecycle** — Started during `Supervisor.startAll`, stays running across `SIGHUP` listener rebinds with updated detail metadata, restarted in-process on `SIGUSR1`, and stopped via `context.Context` cancellation after entry-point drain on `SIGTERM`/`SIGINT` (or immediately on `SIGUSR2` / second termination signal). Recovers worker panics into `error` state while closing `job.done` so callers receive HTTP 503 without hanging.

**Internal Call-Trace Tree**

- `startDispatchWorker(...)` (goroutine closure): `Consume HTTP UI dispatch jobs from internal channel until context cancellation` [`src/service/supervisor.go`]
  - `workerHook(...)`: `Check for optional injected test hook` [`src/service/supervisor.go`]
  - `executeDispatchJob(...)`: `Execute HTTP handler for one job and close job.done in defer even on panic` [`src/service/supervisor.go`]
    - `NewHTTPHandler(...)` (`GET /{$}`, `/index.html`, `/style.css`, `/app.js`, `/config.json`, `/manifest.webmanifest`, `/sw.js`, `/favicon.ico`, `/icons/favicon.ico`, `/icons/{name}`, `/apple-touch-icon*.png`, and static fallback): `Serve direct 200 OK no-store app-shell/manifest/Service-Worker assets, dynamic runtime UI config, and immutable favicon/PNG icon routes` [`src/web/http_server.go`]
      - `httpRuntimeConfig(...)`: `Return empty same-origin restBaseUrl and polling interval for /config.json` [`src/service/supervisor.go`]
      - `serveNoStoreAsset(...)`: `Serve embedded HTML/CSS/JS/manifest/SW bytes with Cache-Control: no-store, exact Content-Length, HEAD empty body, and no redirects or ETag` [`src/web/http_server.go`]
      - `servePNGAsset(...)`: `Serve embedded PNG icon bytes with Content-Type: image/png, strong ETag, and immutable daily Cache-Control` [`src/web/http_server.go`]
        - `serveEmbeddedAsset(...)`: `Serve embedded immutable icon/favicon bytes via http.ServeContent with deterministic SHA-256 ETag, exact Content-Length, Accept-Ranges, HEAD, and 304 support` [`src/web/http_server.go`]
      - `serveEmbeddedAsset(...)`: `Serve /favicon.ico and /icons/favicon.ico as image/x-icon via http.ServeContent with immutable daily Cache-Control, SHA-256 ETag, Accept-Ranges, HEAD, and 304 support` [`src/web/http_server.go`]
      - `writeJSON(...)`: `Serialize JSON response with UTF-8 content type and Cache-Control: no-store` [`src/web/http_server.go`]
  - `setWorkerState(...)`: `Record running or error state transition` [`src/service/supervisor.go`]
  - `markStoppedIfNotRestarting(...)`: `Transition worker to stopped state on normal shutdown` [`src/service/supervisor.go`]
  - `recoverWorkerPanic(...)`: `Catch panics and record error state` [`src/service/supervisor.go`]

**External boundaries** — Go `net/http` `http.FileServer`, embedded static assets (`src/web/assets/index.html`, `src/web/assets/app.js`, `src/web/assets/style.css`, `src/web/assets/sw.js`, `src/web/assets/manifest.webmanifest`, `src/web/assets/favicon.ico`, `src/web/assets/apple-touch-icon.png`, `src/web/assets/icons/*` compiled via `embed.FS`), and Go runtime channel scheduler.

### THR:main#rest-server

**Entrypoint** — Worker goroutine spawned by `Supervisor.startDispatchWorker` reading `dispatchJob` items from its internal Go channel and executing `web.NewRESTHandler`.

**Lifecycle** — Started during `Supervisor.startAll`, stays running across `SIGHUP` listener rebinds with updated detail metadata, restarted in-process on `SIGUSR1`, and stopped via `context.Context` cancellation after entry-point drain on `SIGTERM`/`SIGINT` (or immediately on `SIGUSR2` / second termination signal). Recovers worker panics into `error` state while closing `job.done` so callers receive HTTP 503 without affecting `THR:main#http-server`.

**Internal Call-Trace Tree**

- `startDispatchWorker(...)` (goroutine closure): `Consume REST API dispatch jobs from internal channel until context cancellation` [`src/service/supervisor.go`]
  - `workerHook(...)`: `Check for optional injected test hook` [`src/service/supervisor.go`]
  - `executeDispatchJob(...)`: `Execute REST handler for one job and close job.done in defer even on panic` [`src/service/supervisor.go`]
    - `corsMiddleware(...)`: `Attach CORS and no-store headers and short-circuit OPTIONS preflight requests` [`src/web/rest_server.go`]
      - `CORSOrigin(...)`: `Resolve active Access-Control-Allow-Origin from config or bound shared address` [`src/service/supervisor.go`]
        - `ResolveCORSOrigin(...)`: `Derive fallback HTTP origin when explicit origin is empty` [`src/service/config.go`]
      - `NewRESTHandler(...)` (`GET /api/v1/{health,threads,system,monitoring,monitoring/history,alerts,status,push/config}`, `POST /api/v1/push/{subscribe,unsubscribe,test}`, `DELETE /api/v1/push/subscribe` handlers): `Build JSON payloads from StatusProvider snapshots, serve bucketed CPU/memory/swap history, and handle Web Push subscriptions and tests` [`src/web/rest_server.go`]
        - `AppStatus(...)`: `Return process metadata, PID, uptime, reload/restart counters, and shared listening address` [`src/service/supervisor.go`]
          - `PID(...)`: `Read locked PID value` [`src/service/pidfile.go`]
          - `Path(...)`: `Read locked PID file path` [`src/service/pidfile.go`]
        - `Threads(...)`: `Return ordered status snapshots for all four supervised workers` [`src/service/supervisor.go`]
        - `MonitoringStatus(...)`: `Return cloned modular monitoring status snapshot` [`src/service/supervisor.go`]
          - `Snapshot(...)`: `Copy per-module probe state, counters, and drop totals under read lock` [`src/monitoring/monitoring.go`]
            - `cloneSample(...)`: `Clone sample slices safely` [`src/monitoring/monitoring.go`]
        - `handleMonitoringHistory(...)`: `Validate window/from/to/buckets query parameters and return aggregated CPU, memory, and swap histogram JSON` [`src/web/history.go`]
          - `parseHistoryQuery(...)`: `Resolve preset window (1h..7d) or custom bounds and validate bucket limits` [`src/web/history.go`]
            - `parseHistoryTimestamp(...)`: `Parse Unix epoch seconds or RFC3339 timestamps into UTC seconds` [`src/web/history.go`]
          - `MonitoringHistory(...)`: `Query cpu.usage_percent, memory.used_percent, and swap.used_percent samples over [from, to]` [`src/service/supervisor.go`]
            - `History(...)`: `Delegate range query to configured HistoryStore` [`src/monitoring/monitoring.go`]
              - `Query(...)`: `Forward range query to storage.Store via storageHistoryAdapter` [`src/service/supervisor.go`]
                - `Query(...)`: `Binary-search timestamp-sorted in-memory series and return cloned points` [`src/storage/database.go`]
          - `BuildHistoryResponse(...)`: `Aggregate raw points into uniform buckets with avg/min/max/count, null empty buckets, summaries, and raw counts` [`src/web/history.go`]
            - `roundHistory2(...)`: `Round metric statistics to two decimal places` [`src/web/history.go`]
        - `AlertingStatus(...)`: `Return credential-free alerting state and recent event snapshot` [`src/service/supervisor.go`]
          - `Snapshot(...)`: `Prune hourly window and copy alert key states, pushover_configured, web_push_enabled, web_push_subscribers, and recent events` [`src/alerting/engine.go`]
            - `pruneSentLocked(...)`: `Drop delivery timestamps older than one hour` [`src/alerting/engine.go`]
        - `WebPushConfig(...)`: `Return secret-free Web Push enabled flag, public VAPID key, subject, and subscriber count` [`src/service/supervisor.go`]
          - `WebPushConfig(...)`: `Read public VAPID key and subscriber count from alerting engine` [`src/alerting/engine.go`]
        - `SubscribeWebPush(...)`: `Validate and persist a browser Web Push subscription via alerting engine` [`src/service/supervisor.go`]
          - `SubscribeWebPush(...)`: `Delegate validated subscription registration to WebPushStore` [`src/alerting/engine.go`]
            - `Subscribe(...)`: `Validate endpoint/p256dh/auth, deduplicate by endpoint, and persist webpush.json atomically with 0600 permissions` [`src/alerting/webpush.go`]
              - `ValidateWebPushSubscription(...)`: `Verify endpoint URL and P-256/auth cryptographic key lengths` [`src/alerting/webpush.go`]
              - `persistLocked(...)`: `Write webpush.json via temp file, chmod 0600, fsync, and atomic rename` [`src/alerting/webpush.go`]
        - `UnsubscribeWebPush(...)`: `Remove a browser Web Push subscription by endpoint via alerting engine` [`src/service/supervisor.go`]
          - `UnsubscribeWebPush(...)`: `Delegate endpoint removal to WebPushStore` [`src/alerting/engine.go`]
            - `Unsubscribe(...)`: `Delete matching subscription and persist atomically` [`src/alerting/webpush.go`]
        - `handleTestNotification(...)`: `Validate the JSON endpoint selector and return the per-channel test delivery outcome` [`src/web/rest_server.go`]
          - `SendTestNotification(...)`: `Delegate the dashboard test fan-out to the alerting engine` [`src/service/supervisor.go`]
            - `Complete(...)`: `Report whether every attempted channel accepted the test notification` [`src/alerting/engine.go`]
            - `Channels(...)`: `List the channels that accepted the test notification in canonical order` [`src/alerting/engine.go`]
            - `SendTestNotification(...)`: `Fan out one test notification to Pushover when configured and every stored subscription in parallel, recording no alert` [`src/alerting/engine.go`]
              - `subscription(...)`: `Verify the requesting browser endpoint names a stored subscription` [`src/alerting/webpush.go`]
              - `Subscriptions(...)`: `Copy every stored Web Push subscription for the fan-out` [`src/alerting/webpush.go`]
              - `clampLifecyclePriority(...)`: `Clamp the test Pushover priority to <= 0` [`src/alerting/engine.go`] -> see `clampLifecyclePriority(...)`
              - `Send(...)`: `POST the form-encoded test message to the Pushover API` [`src/alerting/pushover.go`]
              - `Send(...)`: `Sign and encrypt the test payload and POST it to every stored push service endpoint` [`src/alerting/webpush.go`]
              - `RemoveEndpoints(...)`: `Batch-prune every subscription rejected with HTTP 404/410 atomically` [`src/alerting/webpush.go`] -> see `RemoveEndpoints(...)`
              - `collectAlertingSecrets(...)`: `Gather Pushover, VAPID, and subscription secrets for redaction` [`src/alerting/engine.go`] -> see `collectAlertingSecrets(...)`
              - `PushoverTestFailure(...)`: `Reduce a Pushover error to a credential-free HTTP status summary` [`src/alerting/pushover.go`]
              - `WebPushTestFailure(...)`: `Summarize provider rejection without returning credentials or response body` [`src/alerting/webpush.go`]
              - `RedactSecretList(...)`: `Scrub configured secrets from the per-channel failure summaries` [`src/alerting/pushover.go`] -> see `RedactSecretList(...)`
        - `SystemMetrics(...)`: `Collect live Linux host metrics from procfs` [`src/service/supervisor.go`]
          - `Collect(...)`: `Read loadavg, stat, meminfo, and uptime and compute differential CPU usage` [`src/sysinfo/metrics.go`]
            - `readLoadAvg(...)`: `Parse 1m, 5m, and 15m load averages from /proc/loadavg` [`src/sysinfo/metrics.go`]
            - `readCPUSample(...)`: `Parse aggregate CPU counters from /proc/stat` [`src/sysinfo/metrics.go`]
            - `readMemInfo(...)`: `Parse RAM and swap counters from /proc/meminfo` [`src/sysinfo/metrics.go`]
            - `readUptime(...)`: `Parse host uptime seconds from /proc/uptime` [`src/sysinfo/metrics.go`]
            - `computeCPU(...)`: `Compute differential user, system, idle, and total CPU percentages` [`src/sysinfo/metrics.go`]
            - `round2(...)`: `Round floating-point metrics to two decimal places` [`src/sysinfo/metrics.go`]
        - `Now(...)`: `Return current UTC timestamp` [`src/service/supervisor.go`]
        - `writeJSON(...)`: `Serialize JSON response with UTF-8 content type and Cache-Control: no-store` [`src/web/http_server.go`]
  - `setWorkerState(...)`: `Record running or error state transition` [`src/service/supervisor.go`]
  - `markStoppedIfNotRestarting(...)`: `Transition worker to stopped state on normal shutdown` [`src/service/supervisor.go`]
  - `recoverWorkerPanic(...)`: `Catch panics and record error state` [`src/service/supervisor.go`]

**External boundaries** — Linux procfs (`/proc/loadavg`, `/proc/stat`, `/proc/meminfo`, `/proc/uptime`), OS hostname lookup, Go runtime channel scheduler, and the browser's Web Push provider.

### THR:main#monitoring

**Entrypoint** — Worker goroutine spawned by `Supervisor.startMonitoringWorker` executing `monitoring.Runner.Run`.

**Lifecycle** — Launched during `Supervisor.startAll`, transitions to `running` (`implemented: true`), runs an immediate probe cycle followed by single-timer independent per-module `ScheduledModule` cycles across all enabled registered modules (`systemctl` at `poll-interval-sec`, `resources` at `resources-interval-sec`), records CPU, memory, and swap utilization history into `storage.Store` under `cpu.usage_percent`, `memory.used_percent`, and `swap.used_percent` while suppressing alerting handoff for telemetry-only samples, updates intervals and module toggles live on `SIGHUP`, restarts cleanly on `SIGUSR1`, and stops cleanly on `SIGTERM`/`SIGINT`/`SIGUSR2`. Isolates probe panics per module and recovers worker panics into `error` state. Never imports `src/alerting` or sends Pushover notifications.

**Internal Call-Trace Tree**

- `startMonitoringWorker(...)` (goroutine closure): `Run the supervised modular monitoring loop until context cancellation` [`src/service/supervisor.go`]
  - `workerHook(...)`: `Check for optional injected test hook` [`src/service/supervisor.go`]
  - `monitoringWorkerDetail(...)`: `Build credential-free monitoring worker detail text` [`src/service/supervisor.go`]
  - `setWorkerState(...)`: `Record running or error state transition` [`src/service/supervisor.go`]
  - `Run(...)`: `Execute initial probe cycle, single-timer independent per-module cycles, and live SIGHUP reload rescheduling` [`src/monitoring/monitoring.go`]
    - `RunOnce(...)`: `Iterate registered modules once via runModule` [`src/monitoring/monitoring.go`]
      - `Modules(...)`: `Enumerate registered modules in deterministic order` [`src/monitoring/monitoring.go`]
      - `runModule(...)`: `Evaluate enablement, execute bounded isolated single- or multi-target probe, update mutex-protected snapshot, and publish alertable samples non-blockingly` [`src/monitoring/monitoring.go`]
        - `runMultiModule(...)`: `Execute MultiProbeModule.ProbeAll with panic isolation, synthesize aggregate LastSample, store per-check Checks, and forward each alertable sample independently` [`src/monitoring/monitoring.go`]
          - `probeMultiIsolated(...)`: `Run MultiProbeModule.ProbeAll under bounded timeout and panic recovery` [`src/monitoring/monitoring.go`]
            - `ProbeAll(...)`: `Probe configured systemd units via systemctl is-active without elevated privileges` [`src/monitoring/systemd_units.go`]
            - `ProbeAll(...)`: `Probe configured HTTP/HTTPS endpoints and server TLS certificate expiry via net and crypto/tls` [`src/monitoring/http_tls.go`]
            - `ProbeAll(...)`: `Execute live system-stub and direct UDP/TCP DNS resolution probes via net.Resolver` [`src/monitoring/dns.go`]
            - `ProbeAll(...)`: `Verify required, loopback-only, and forbidden TCP/UDP listeners via /proc/net tables` [`src/monitoring/sockets.go`]
            - `ProbeAll(...)`: `Verify interface operational state and longest-prefix-match IPv4 routes via /proc/net/route` [`src/monitoring/network.go`]
            - `ProbeAll(...)`: `Verify exact and single-segment wildcard kernel parameters under /proc/sys` [`src/monitoring/sysctl.go`]
            - `ProbeAll(...)`: `Check filesystem mount capacity thresholds via syscall.Statfs` [`src/monitoring/disk.go`]
            - `ProbeAll(...)`: `Verify Linux kernel clock synchronization and offset bounds via read-only syscall.Adjtimex` [`src/monitoring/ntp.go`]
            - `ProbeAll(...)`: `Evaluate unprivileged file existence/absence, freshness, and exported JSON status assertions` [`src/monitoring/files.go`]
            - `ProbeAll(...)`: `Inspect TLS endpoints and bounded PEM files for X.509 certificate expiration and emit public CertificateInfo metadata` [`src/monitoring/certificates.go`]
              - `probeOne(...)`: `Dispatch one certificate target to TLS or PEM file inspection with effective warn_days` [`src/monitoring/certificates.go`]
              - `probeTLS(...)`: `Dial TLS 1.2+ endpoint, extract leaf X.509 even when expired, verify chain unless insecure_skip_verify, and classify status` [`src/monitoring/certificates.go`]
              - `probePEMFile(...)`: `Read up to 256 KiB from PEM file, parse first CERTIFICATE block without inspecting private keys, and classify status` [`src/monitoring/certificates.go`]
              - `classifyCertificate(...)`: `Classify leaf certificate as valid, expiring, or expired with days_remaining, not_after_unix, warn_days, expiring, and expired metrics` [`src/monitoring/certificates.go`]
              - `certErrorSample(...)`: `Construct error sample with public CertificateInfo metadata on probe or verification failure` [`src/monitoring/certificates.go`]
              - `buildCertInfo(...)`: `Extract public X.509 metadata fields into CertificateInfo without private-key exposure` [`src/monitoring/certificates.go`]
          - `aggregateSamples(...)`: `Synthesize module-level aggregate health sample from per-target results` [`src/monitoring/monitoring.go`]
          - `publishSample(...)`: `Forward one non-SkipAlerting sample onto Supervisor.sampleCh without blocking` [`src/monitoring/monitoring.go`]
        - `moduleInterval(...)`: `Resolve per-module ScheduledModule interval or fall back to PollInterval` [`src/monitoring/monitoring.go`]
          - `Interval(...)`: `Return configured resources sampling interval` [`src/monitoring/resources.go`]
        - `durationToSeconds(...)`: `Convert module schedule interval to positive whole seconds for snapshots` [`src/monitoring/monitoring.go`]
        - `Enabled(...)`: `Check module enablement against active monitoring config` [`src/monitoring/systemctl.go`, `src/monitoring/resources.go`]
        - `probeTimeoutForModule(...)`: `Bound per-probe timeout to the active module schedule` [`src/monitoring/monitoring.go`]
        - `probeModuleIsolated(...)`: `Bound module probe with per-probe timeout and panic recovery` [`src/monitoring/monitoring.go`]
          - `Probe(...)`: `Run systemctl is-system-running, normalize state, and collect failed units when degraded` [`src/monitoring/systemctl.go`]
            - `DefaultCommandRunner(...)`: `Execute bounded OS subprocess via os/exec.CommandContext` [`src/monitoring/systemctl.go`]
            - `normalizeSystemctlState(...)`: `Map trimmed lowercase stdout onto canonical systemd state` [`src/monitoring/systemctl.go`]
            - `collectFailedUnits(...)`: `Run bounded best-effort systemctl --failed --no-legend --plain --no-pager` [`src/monitoring/systemctl.go`]
            - `formatProbeError(...)`: `Format empty-stdout or command-start failure diagnostics` [`src/monitoring/systemctl.go`]
          - `Probe(...)`: `Sample aggregate CPU, RAM, and swap utilization, clamp to [0, 100], persist batch to HistoryStore, and mark sample SkipAlerting` [`src/monitoring/resources.go`]
            - `newProcResourceSampler(...)` (closure): `Collect differential CPU, memory, and swap readings from dedicated sysinfo.Collector` [`src/service/supervisor.go`]
              - `Collect(...)`: `Read Linux procfs counters and compute differential CPU, RAM, and swap usage` [`src/sysinfo/metrics.go`]
            - `clampPercent2(...)`: `Clamp finite percentage into [0, 100] rounded to two decimals` [`src/monitoring/resources.go`]
            - `RecordBatch(...)`: `Forward cpu.usage_percent, memory.used_percent, and swap.used_percent batch to storage.Store` [`src/service/supervisor.go`]
              - `RecordBatch(...)`: `Insert or upsert timestamp-sorted series samples atomically in memory` [`src/storage/database.go`]
        - `cloneSample(...)`: `Isolate sample slice and map copies for snapshot storage and alerting channel handoff` [`src/monitoring/monitoring.go`]
  - `markStoppedIfNotRestarting(...)`: `Transition worker to stopped state on shutdown` [`src/service/supervisor.go`]
  - `recoverWorkerPanic(...)`: `Catch worker panics and record error state` [`src/service/supervisor.go`]

**External boundaries** — External `systemctl` process (`PROC:systemctl`), Linux procfs (`/proc/loadavg`, `/proc/stat`, `/proc/meminfo`, `/proc/uptime`), in-memory `storage.Store`, Go runtime goroutine scheduler, timers, and bounded Go channel `Supervisor.sampleCh`.

### THR:main#alerting

**Entrypoint** — Worker goroutine spawned by `Supervisor.startAlertingWorker` executing `alerting.Engine.Run`.

**Lifecycle** — Launched during `Supervisor.startAll` (before `THR:main#monitoring`), transitions to `running` (`implemented: true`), consumes `monitoring.Sample` messages from `Supervisor.sampleCh` and service lifecycle requests (`startup`, `reload`, `shutdown`, `update`) from `Engine.lifecycleCh`, applies enter/exit hysteresis, steady-state deduplication, per-key cooldown, optional repeat reminders, global hourly rate caps (bypassed for lifecycle notifications with Pushover priority clamped `<= 0` and Web Push `normal` urgency), and parallel Pushover v1 + RFC 8291/8292 Web Push notification delivery with fault isolation, automatic HTTP `404`/`410` subscription pruning, and full secret redaction. Reloads settings (including Web Push state) live on `SIGHUP`, restarts cleanly on `SIGUSR1`, and stops cleanly on `SIGTERM`/`SIGINT`/`SIGUSR2`. Recovers worker panics into `error` state.

**Internal Call-Trace Tree**

- `startAlertingWorker(...)` (goroutine closure): `Run the supervised alerting consumer loop until context cancellation` [`src/service/supervisor.go`]
  - `workerHook(...)`: `Check for optional injected test hook` [`src/service/supervisor.go`]
  - `alertingWorkerDetail(...)`: `Build credential-free alerting worker detail text` [`src/service/supervisor.go`]
  - `setWorkerState(...)`: `Record running or error state transition` [`src/service/supervisor.go`]
  - `Run(...)`: `Consume monitoring samples from sampleCh and lifecycle requests from lifecycleCh until context cancellation` [`src/alerting/engine.go`]
    - `handleLifecycleRequest(...)`: `Honor both worker and caller cancellation and dispatch one queued lifecycle request` [`src/alerting/engine.go`]
      - `NotifyLifecycle(...)`: `Validate alerting enablement and channels, clamp Pushover priority <= 0, build distinct per-event Web Push tags, bypass hysteresis/caps, and dispatch in parallel` [`src/alerting/engine.go`]
        - `isLifecycleEvent(...)`: `Validate startup, reload, shutdown, or update lifecycle event type` [`src/alerting/engine.go`]
        - `PushoverConfigured(...)`: `Check whether both Pushover credentials are non-empty` [`src/alerting/engine.go`]
        - `Subscriptions(...)`: `Copy active Web Push subscriptions under store read lock` [`src/alerting/webpush.go`]
        - `collectAlertingSecrets(...)`: `Gather Pushover, VAPID, and subscription secrets for redaction` [`src/alerting/engine.go`]
        - `RedactSecretList(...)`: `Scrub configured secrets from lifecycle detail strings` [`src/alerting/pushover.go`]
        - `clampLifecyclePriority(...)`: `Clamp lifecycle Pushover priority to <= 0` [`src/alerting/engine.go`]
        - `formatLifecycleMessage(...)`: `Build credential-free lifecycle title and message body` [`src/alerting/engine.go`]
        - `recordEventLocked(...)`: `Record skipped lifecycle event when no channel is configured` [`src/alerting/engine.go`]
        - `deliverNotification(...)`: `Execute shared parallel Pushover and Web Push delivery without mutating AlertKeySnapshot states or hourly alert budget` [`src/alerting/engine.go`]
    - `ProcessSample(...)`: `Evaluate hysteresis, anti-flood transitions, and distinct expiring-to-expired certificate escalation, and plan notification dispatch` [`src/alerting/engine.go`]
      - `ensureKeyLocked(...)`: `Locate or initialize per-key alert state` [`src/alerting/engine.go`]
      - `isExpiredCertificateSample(...)`: `Detect expired X.509 certificate samples for distinct escalation while already firing` [`src/alerting/engine.go`]
      - `planNotificationLocked(...)`: `Enforce cooldown (bypassed for expiring-to-expired escalation), Pushover/Web Push channel readiness, and hourly rate cap` [`src/alerting/engine.go`]
        - `PushoverConfigured(...)`: `Check whether both Pushover credentials are non-empty` [`src/alerting/engine.go`]
        - `Subscriptions(...)`: `Copy active Web Push subscriptions under store read lock` [`src/alerting/webpush.go`]
        - `pruneSentLocked(...)`: `Prune sliding one-hour notification timestamp window` [`src/alerting/engine.go`]
        - `recordEventLocked(...)`: `Record skipped or suppressed event in bounded ring buffer` [`src/alerting/engine.go`]
        - `formatMessage(...)`: `Build credential-free alert title and message body` [`src/alerting/engine.go`]
      - `deliverNotification(...)`: `Execute parallel Pushover and Web Push HTTPS delivery via sync.WaitGroup outside lock, prune expired endpoints, and record redacted outcome` [`src/alerting/engine.go`]
        - `Send(...)`: `POST form-encoded Pushover v1 payload (adding retry=60 and expire=1800 for priority 2)` [`src/alerting/pushover.go`]
          - `RedactSecrets(...)`: `Scrub token and user values from any error string` [`src/alerting/pushover.go`]
        - `Send(...)`: `Sign RFC 8292 ES256 VAPID JWT, encrypt RFC 8291/8188 aes128gcm payload, and POST to browser push service` [`src/alerting/webpush.go`]
          - `BuildVAPIDAuthHeader(...)`: `Construct ES256-signed vapid Authorization header` [`src/alerting/webpush.go`]
          - `EncryptWebPushPayload(...)`: `Encrypt JSON notification payload using P-256 ECDH, HKDF-SHA-256, and AES-128-GCM` [`src/alerting/webpush.go`]
            - `deriveAES128GCMKeys(...)`: `Derive CEK and GCM nonce per RFC 8291` [`src/alerting/webpush.go`]
          - `RedactSecretList(...)`: `Scrub VAPID private key and subscription secrets from any error string` [`src/alerting/pushover.go`]
        - `RemoveEndpoints(...)`: `Batch-prune expired HTTP 404/410 subscriptions atomically` [`src/alerting/webpush.go`]
        - `RedactSecretList(...)`: `Ensure recorded failure reasons and logs contain zero secrets` [`src/alerting/pushover.go`]
        - `recordEventLocked(...)`: `Record sent or failed delivery event in bounded ring buffer` [`src/alerting/engine.go`]
  - `markStoppedIfNotRestarting(...)`: `Transition worker to stopped state on shutdown` [`src/service/supervisor.go`]
  - `recoverWorkerPanic(...)`: `Catch worker panics and record error state` [`src/service/supervisor.go`]

**External boundaries** — Pushover v1 HTTPS API (`https://api.pushover.net/1/messages.json`), browser Push Service HTTPS endpoints (Apple, FCM, Mozilla), local `webpush.json` state file, Go `net/http` client, OS hostname lookup, Go runtime goroutine scheduler, and bounded Go channel `Supervisor.sampleCh`.

### THR:main#storage-sync

**Entrypoint** — Supervisor-managed background goroutine spawned by `Supervisor.startStorageSync` executing `storage.Store.Run` (not listed in `Supervisor.Threads()`, which preserves the four canonical workers).

**Lifecycle** — Started during `Supervisor.startAll` after the four workers start, ticks at `database:save-interval-sec` (default 60s) to run retention purging and skip-if-clean atomic gzip-JSON saves, resets its ticker dynamically when `SIGHUP` triggers `Store.UpdateConfig`, stops cleanly after all workers halt during `Supervisor.stopAll` (`SIGTERM`/`SIGINT`/`SIGUSR1`) prior to the synchronous final flush, and cancels immediately on `SIGUSR2` / `abortAll`.

**Internal Call-Trace Tree**

- `startStorageSync(...)` (goroutine closure): `Run the periodic database sync loop with panic recovery until cancellation` [`src/service/supervisor.go`]
  - `Run(...)`: `Tick at save-interval-sec, dynamically reset ticker on reloadCh, and flush dirty database changes` [`src/storage/database.go`]
    - `saveInterval(...)`: `Read current save interval under read lock` [`src/storage/database.go`]
    - `SaveIfDirty(...)`: `Run retention purge and conditionally persist modified database snapshot` [`src/storage/database.go`]
      - `save(...)`: `Purge expired points, snapshot under lock, and write gzip-JSON outside the in-memory lock` [`src/storage/database.go`]
        - `purgeLocked(...)`: `Binary-search and drop points strictly older than retention-days` [`src/storage/database.go`]
        - `writeEnvelopeAtomic(...)`: `Create 0700 parent dirs, write versioned gzip-JSON to 0600 temp file, fsync, atomic rename, and sync parent dir` [`src/storage/database.go`]
    - `getLogger(...)`: `Read active log sink for save status or error logging` [`src/storage/database.go`]

**External boundaries** — Local filesystem (`database:path` or `$HOME/.local/state/systemmonitor/monitoring.db.gz`), Go `compress/gzip` / `encoding/json`, Go runtime timers, and goroutine scheduler.

### THR:main#auto-update

**Entrypoint** — Supervisor-managed background goroutine spawned by `Supervisor.startAutoUpdate` executing `updater.Updater.Run` (not listed in `Supervisor.Threads()`, which preserves the four canonical workers).

**Lifecycle** — Started during `Supervisor.startAll` after the four workers start, waits one full `auto_update:check-interval-sec` interval (default 300s) before the first proxy check, resets or parks dynamically when `SIGHUP` triggers `Updater.UpdateConfig`, logs transient errors without exiting, cancels any in-flight `go install` immediately on service shutdown (`stopAll` / `abortAll`), and signals `Supervisor.updateCh` once both `systemmonitor` and `sysmon` binaries are verified and atomically replaced.

**Internal Call-Trace Tree**

- `startAutoUpdate(...)` (goroutine closure): `Run the periodic auto-update loop with panic recovery until cancellation or completed update` [`src/service/supervisor.go`]
  - `Run(...)`: `Wait one configured interval, react to reloadCh live updates, invoke CheckAndUpdate, and signal onUpdated upon atomic binary replacement` [`src/updater/updater.go`]
    - `effectiveInterval(...)`: `Read enabled flag and effective check interval under read lock` [`src/updater/updater.go`]
    - `stopTimer(...)`: `Stop and drain timer safely on cancellation or reload` [`src/updater/updater.go`]
    - `CheckAndUpdate(...)`: `Guard concurrency via atomic inFlight flag, query Go proxy, verify Linux platform and directory writability, build staged binaries, verify buildinfo, and replace binaries atomically` [`src/updater/updater.go`]
      - `FetchLatestVersion(...)`: `Perform bounded HTTPS GET against escaped Go module proxy @latest endpoint with User-Agent: systemmonitor/<version>` [`src/updater/updater.go`]
        - `LatestURL(...)`: `Construct escaped proxy.golang.org @latest URL` [`src/updater/updater.go`]
          - `EscapeModulePath(...)`: `Escape uppercase ASCII letters per Go module proxy protocol` [`src/updater/updater.go`]
        - `classifyNetworkError(...)`: `Distinguish HTTP timeout and transport errors` [`src/updater/updater.go`]
        - `trimVersion(...)`: `Strip optional leading v/V prefix` [`src/updater/updater.go`]
      - `CompareVersions(...)`: `Compare candidate and current versions via tolerant dot-separated leading-integer tuple parsing` [`src/updater/updater.go`]
        - `VersionTuple(...)`: `Parse leading integer digits for each version component` [`src/updater/updater.go`]
      - `checkDirWritable(...)`: `Probe target executable directory writability under NoNewPrivileges=true before building` [`src/updater/updater.go`]
      - `ResolveGoBinary(...)`: `Resolve go executable from PATH or standard Linux fallbacks` [`src/updater/updater.go`]
      - `buildInstallEnv(...)`: `Construct child environment with explicit GOPROXY and temporary GOBIN` [`src/updater/updater.go`]
      - `defaultCommandRunner(...)`: `Execute context-cancellable go install for cmd/systemmonitor and cmd/sysmon` [`src/updater/updater.go`]
      - `verifyStagedBinary(...)`: `Verify staged binary exists, is non-empty, and matches expected module package path via debug/buildinfo.ReadFile` [`src/updater/updater.go`]
      - `replaceBinariesAtomic(...)`: `Stage all binaries in target directory and atomically rename them with directory fsync` [`src/updater/updater.go`]
        - `stageTempBinary(...)`: `Copy verified binary to same-directory temp file with 0755 permissions and fsync` [`src/updater/updater.go`]
    - `getLogger(...)`: `Read active log sink for diagnostic logging` [`src/updater/updater.go`]

**External boundaries** — Go module proxy (`https://proxy.golang.org`), external `go` toolchain (`PROC:go-update`), `debug/buildinfo`, local filesystem (active binary directory and temporary staging directory), Go runtime timers, and goroutine scheduler.

## Communication Edges

| Direction | Mechanism | Endpoint or channel | Payload | Declaration files |
| --- | --- | --- | --- | --- |
| Shell / systemd -> PROC:main | Process arguments | Both executables (`systemmonitor`, `sysmon`) | Flags (`--serve`, `--help`, `--ver`, `--version`, `--upgrade`, `--uninstall`, config ops), paths, and values | `cmd/systemmonitor/main.go`, `cmd/sysmon/main.go`, `src/cli/core.go` |
| Shell / systemd -> PROC:main | POSIX signals | `SIGHUP`, `SIGUSR1`, `SIGUSR2`, `SIGTERM`, `SIGINT` | Live config reload (`SIGHUP`), soft in-process restart (`SIGUSR1`), hard restart exit 75 (`SIGUSR2`), graceful shutdown (`SIGTERM`/`SIGINT`, second forces abort) | `src/service/supervisor.go` |
| PROC:main -> Shell / systemd | Standard streams and exit status | stdout, stderr, exit code (`0`, `1`, `75`, or installer status) | Help, bound `--serve` application URL (`http://<ip>:<port>`), notifications, reports, JSON, trees, fallback logs, or diagnostics | `src/cli/core.go`, `src/cli/management.go`, `src/cli/config.go`, `src/cli/render.go`, `src/cli/version_check.go`, `src/service/supervisor.go`, `src/service/syslog.go` |
| PROC:main -> Linux syslog | Local syslog socket (`log/syslog`) with stderr fallback | Configured facility (`daemon`, `user`, `local0`..`local7`) and tag | Structured INFO, WARNING, and ERROR lifecycle events | `src/service/syslog.go`, `src/service/supervisor.go` |
| PROC:main -> filesystem | Exclusive `flock` lock, write, fsync, and `os.SameFile`-checked unlink | Configured `service:pid-file`, `$XDG_RUNTIME_DIR/systemmonitor.pid`, or `$HOME/.local/state/systemmonitor/systemmonitor.pid` | Decimal process ID terminated by newline | `src/service/pidfile.go`, `src/service/config.go`, `src/service/supervisor.go` |
| PROC:main -> Go proxy | HTTPS GET | `https://proxy.golang.org/<escaped-module>/@latest` | JSON response with `Version` | `src/cli/version_check.go` |
| PROC:main -> GitHub | HTTPS GET | `https://api.github.com/repos/Ogekuri/Linux-System-Monitor/releases/latest` | JSON response with `tag_name` | `src/cli/version_check.go` |
| PROC:main -> filesystem | Read and write | `$HOME/.cache/systemmonitor/check_version_idle-time.json` | Epoch and UTC strings for the last check and next eligible check | `src/cli/version_check.go` |
| PROC:main -> filesystem | Read and atomic replacement | `$HOME/.config/systemmonitor/config.json` | Sparse configuration JSON (`version_check`, `service`, `http_server`, `rest_server`, `monitoring`, `alerting`, `database`, `auto_update`) | `src/cli/config.go` |
| PROC:main -> PROC:go-manage | Child process | `go install` | Both packages at `@latest` through the Go proxy or `@develop` directly, optional fresh cache | `src/cli/management.go` |
| PROC:go-manage -> PROC:main | Captured stdout and exit status | `go env` | JSON with GOBIN and GOPATH | `src/cli/management.go` |
| PROC:main -> filesystem | Build metadata read and removal | GOBIN or first GOPATH bin directory | Verified installed binaries | `src/cli/management.go` |
| PROC:main <-> THR:main#tcp-entrypoint, THR:main#http-server, THR:main#rest-server, THR:main#monitoring, THR:main#alerting, THR:main#storage-sync, THR:main#auto-update | In-process synchronization | `context.Context`, `http.Server.Shutdown`/`Close`, `sync.RWMutex`, `sync.WaitGroup`, `Store.reloadCh`, `Updater.reloadCh`, `Supervisor.updateCh` | Entry-point listener lifecycle, worker lifecycle control, database sync control, auto-update reload/restart signaling, runtime config snapshots, and thread state updates | `src/service/supervisor.go`, `src/storage/database.go`, `src/updater/updater.go` |
| Browser / HTTP / REST client <-> THR:main#tcp-entrypoint | HTTP GET / HEAD / POST / DELETE / OPTIONS over single TCP listener | Configured `http_server:host:port` (default `127.0.0.1:8080`) serving PWA UI (`/`, `/index.html`, `/style.css`, `/app.js`, `/config.json`, `/manifest.webmanifest`, `/sw.js`, `/favicon.ico`, `/icons/favicon.ico`, `/apple-touch-icon*.png`, `/icons/*`) and REST (`/api`, `/api/v1/*`) | `no-store` HTML/CSS/JS/manifest/SW/config assets, `public, max-age=86400, immutable` icon/favicon assets, `no-store` JSON payloads with CORS headers (`GET, POST, DELETE, OPTIONS`), or HTTP 503 on worker unavailability | `src/service/supervisor.go`, `src/web/http_server.go`, `src/web/rest_server.go` |
| THR:main#tcp-entrypoint <-> THR:main#http-server | In-process Go channels (`slot.jobs`, `job.done`) | Non-`/api` HTTP routes (`/`, `/index.html`, `/style.css`, `/app.js`, `/config.json`, `/manifest.webmanifest`, `/sw.js`, `/favicon.ico`, `/icons/favicon.ico`, `/apple-touch-icon*.png`, `/icons/*`) | `dispatchJob` (`*responseTracker`, `*http.Request`, `done` completion signal, panic flag) | `src/service/supervisor.go`, `src/web/http_server.go` |
| THR:main#tcp-entrypoint <-> THR:main#rest-server | In-process Go channels (`slot.jobs`, `job.done`) | `/api` and `/api/*` routes (`/api/v1/health`, `/api/v1/status`, `/api/v1/threads`, `/api/v1/system`, `/api/v1/monitoring`, `/api/v1/monitoring/history`, `/api/v1/alerts`, `/api/v1/push/config`, `/api/v1/push/subscribe`, `/api/v1/push/unsubscribe`, `/api/v1/push/test`) | `dispatchJob` (`*responseTracker`, `*http.Request`, `done` completion signal, panic flag) | `src/service/supervisor.go`, `src/web/rest_server.go`, `src/web/history.go` |
| THR:main#rest-server -> Web Push provider | Bounded VAPID-authenticated HTTP POST | Every stored browser subscription endpoint (fan-out from `/api/v1/push/test`) | One `aes128gcm` encrypted test notification per subscriber and provider acceptance or rejection (HTTP 404/410 pruned) | `src/alerting/engine.go`, `src/alerting/webpush.go` |
| THR:main#rest-server -> Pushover API | Bounded HTTPS POST (`application/x-www-form-urlencoded`) | `https://api.pushover.net/1/messages.json` (injectable in Go tests only) | `token`, `user`, `title`, `message`, `priority` (clamped `<= 0`), `timestamp` of the dashboard test notification | `src/alerting/engine.go`, `src/alerting/pushover.go` |
| THR:main#rest-server -> storage.Store | In-process thread-safe `MonitoringHistory` range query | In-memory time-series database (`Supervisor.store`) | Cloned `cpu.usage_percent`, `memory.used_percent`, and `swap.used_percent` samples over `[from, to]` aggregated into uniform histogram buckets | `src/web/history.go`, `src/service/supervisor.go`, `src/monitoring/monitoring.go`, `src/storage/database.go` |
| THR:main#rest-server -> Linux procfs | Read-only file I/O | `/proc/loadavg`, `/proc/stat`, `/proc/meminfo`, `/proc/uptime` | Host load averages, differential CPU percentages, RAM/swap bytes, and uptime seconds | `src/sysinfo/metrics.go`, `src/service/supervisor.go` |
| THR:main#monitoring -> PROC:systemctl | Bounded child process (`os/exec.CommandContext`) | `systemctl is-system-running` and best-effort `systemctl --failed --no-legend --plain --no-pager` | Normalized canonical systemd state (`running`, `degraded`, etc.) and optional failed unit names | `src/monitoring/systemctl.go` |
| THR:main#monitoring -> Linux procfs | Read-only file I/O via dedicated `sysinfo.Collector` | `/proc/loadavg`, `/proc/stat`, `/proc/meminfo`, `/proc/uptime` | Differential CPU utilization percentage, RAM utilization percentage, and swap utilization percentage isolated from REST polling | `src/monitoring/resources.go`, `src/service/supervisor.go`, `src/sysinfo/metrics.go` |
| THR:main#monitoring -> storage.Store | In-process thread-safe `HistoryStore.RecordBatch` via `storageHistoryAdapter` | In-memory time-series database (`Supervisor.store`) | Canonical `cpu.usage_percent`, `memory.used_percent`, and `swap.used_percent` metrics sharing one UTC timestamp | `src/monitoring/resources.go`, `src/service/supervisor.go`, `src/storage/database.go` |
| THR:main#monitoring -> TLS endpoints / local PEM files | Read-only TLS 1.2+ handshake (`crypto/tls`) and bounded 256 KiB file reads (`os.Open`) | Configured `certificates` targets (`host:port` or clean absolute PEM paths) | Public X.509 leaf certificate metadata (`CertificateInfo`: subject, issuer, serial, validity window, status, days remaining) without private keys | `src/monitoring/certificates.go`, `src/monitoring/checks_config.go` |
| THR:main#monitoring -> THR:main#alerting | Bounded non-blocking in-process Go channel | `Supervisor.sampleCh` (capacity 256) | Cloned alertable `monitoring.Sample` observations (`SkipAlerting == false`: `module`, `key`, `healthy`, `state`, `failed_units`, `metrics`, `certificate`, `error`, `checked_at`) | `src/service/supervisor.go`, `src/monitoring/monitoring.go`, `src/alerting/engine.go` |
| PROC:main -> THR:main#alerting | Bounded in-process Go channel (non-blocking async or bounded wait) | `Engine.lifecycleCh` (capacity 16) | `lifecycleRequest` (`eventType`: `startup`/`reload`/`shutdown`/`update`, non-secret runtime metadata `detail`, optional cancellation `ctx`, completion `done` channel) | `src/service/supervisor.go`, `src/alerting/engine.go` |
| PROC:main / THR:main#rest-server / THR:main#alerting -> filesystem | Atomic read/write (`0700` dir, `0600` file, fsync, rename) | Configured `alerting:web-push-state-file` or `$HOME/.local/state/systemmonitor/webpush.json` | JSON storing P-256 VAPID keypair and deduplicated browser Web Push subscriptions | `src/alerting/webpush.go`, `src/alerting/engine.go`, `src/service/config.go` |
| THR:main#alerting -> Pushover API | Parallel HTTPS POST (`application/x-www-form-urlencoded`) | `https://api.pushover.net/1/messages.json` (injectable in Go tests only) | `token`, `user`, `title`, `message`, `priority`, `timestamp` (plus `retry=60`, `expire=1800` when `priority == 2`) | `src/alerting/pushover.go`, `src/alerting/engine.go` |
| THR:main#alerting -> Browser Push Services | Parallel HTTPS POST (`Content-Encoding: aes128gcm`, RFC 8292 `vapid` Authorization) | Registered browser subscription endpoints | RFC 8291/8188 encrypted JSON notification payload (`title`, `body`, `tag`, `event_type`, `key`, `state`, `timestamp`, `url`) | `src/alerting/webpush.go`, `src/alerting/engine.go` |
| PROC:main / THR:main#storage-sync -> filesystem | Boot read and atomic gzip-JSON write (`0700` dir, `0600` file, fsync, rename) | Configured `database:path` or `$HOME/.local/state/systemmonitor/monitoring.db.gz` | Versioned gzip-compressed JSON envelope containing timestamp-sorted numeric monitoring series | `src/storage/database.go`, `src/service/config.go`, `src/service/supervisor.go` |
| THR:main#auto-update -> Go proxy | Bounded HTTPS GET (`User-Agent: systemmonitor/<version>`) | `https://proxy.golang.org/<escaped-module>/@latest` (injectable in tests) | JSON response with `Version` | `src/updater/updater.go` |
| THR:main#auto-update -> PROC:go-update | Context-cancellable child process (`os/exec.CommandContext`) | `GOPROXY=https://proxy.golang.org GOBIN=<stageDir> go install .../cmd/systemmonitor@v<latest> .../cmd/sysmon@v<latest>` | Compiled staged `systemmonitor` and `sysmon` binaries and combined diagnostic output | `src/updater/updater.go` |
| THR:main#auto-update -> filesystem | Writability probe, `debug/buildinfo.ReadFile`, same-dir `0755` `fsync`, and atomic `os.Rename` | Active executable directory (`filepath.Dir(evalSymlinks(os.Executable()))`) and isolated temporary staging directory | Verified `systemmonitor` and `sysmon` ELF binaries replacing running executables without `ETXTBSY` | `src/updater/updater.go` |
