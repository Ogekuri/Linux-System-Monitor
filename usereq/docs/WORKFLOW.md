# systemmonitor Runtime Workflow

## Execution Units Index

| ID | Type | Parent process | Role | Entrypoint(s) | Defining file(s) |
| --- | --- | --- | --- | --- | --- |
| `PROC:main` | Process | Shell or systemd user manager | Check versions, dispatch CLI commands, or supervise the four-thread daemon (`--serve`) | `main`, `cli.Run`, `Supervisor.Run` | `cmd/systemmonitor/main.go`, `cmd/sysmon/main.go`, `src/cli/core.go`, `src/service/supervisor.go` |
| `PROC:go-manage` | Process | `PROC:main` | Install both programs or locate installed executables on Linux | External Go toolchain | `src/cli/management.go` |
| `THR:main#http-server` | Thread (goroutine) | `PROC:main` | Serve the embedded web interface and runtime `/config.json` over HTTP | `startServerWorker`, `web.NewHTTPHandler` | `src/service/supervisor.go`, `src/web/http_server.go` |
| `THR:main#rest-server` | Thread (goroutine) | `PROC:main` | Serve versioned REST API endpoints (`/api/v1/*`) with CORS and live Linux metrics | `startServerWorker`, `web.NewRESTHandler` | `src/service/supervisor.go`, `src/web/rest_server.go`, `src/sysinfo/metrics.go` |
| `THR:main#data-capture` | Thread (goroutine) | `PROC:main` | Structured standby worker slot reserved for future data-capture and monitoring module | `startStandbyWorker` | `src/service/supervisor.go` |
| `THR:main#alerting` | Thread (goroutine) | `PROC:main` | Structured standby worker slot reserved for future alerting module | `startStandbyWorker` | `src/service/supervisor.go` |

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
      - `LoadServiceConfig(...)`: `Read, validate, and resolve service, HTTP, and REST settings from config.json` [`src/cli/config.go`]
        - `load(...)`: `Decode the JSON object when config.json exists` [`src/cli/config.go`]
        - `validate(...)`: `Verify schema sections, parameter names, and typed constraints` [`src/cli/config.go`]
        - `resolve(...)`: `Look up canonical schema sections for service, http_server, and rest_server` [`src/cli/config.go`]
        - `effective(...)`: `Resolve stored overrides against schema defaults` [`src/cli/config.go`]
        - `ResolveCORSOrigin(...)`: `Derive default CORS origin from HTTP bind host and port when unset` [`src/service/config.go`]
        - `ResolvePIDFile(...)`: `Derive default PID path from XDG_RUNTIME_DIR or home fallback when unset` [`src/service/config.go`]
        - `Validate(...)`: `Verify runtime invariants including non-conflicting HTTP and REST bind addresses` [`src/service/config.go`]
          - `HTTPAddr(...)`: `Format HTTP bind host and port` [`src/service/config.go`]
          - `RESTAddr(...)`: `Format REST bind host and port` [`src/service/config.go`]
          - `ParseFacility(...)`: `Validate canonical syslog facility name` [`src/service/syslog.go`]
      - `NewSupervisor(...)`: `Construct the supervisor with four canonical worker slots and a procfs collector` [`src/service/supervisor.go`]
        - `NewCollector(...)`: `Initialize the Linux procfs metrics collector` [`src/sysinfo/metrics.go`]
      - `Run(...)`: `Validate config, open syslog, acquire PID lock, start workers, and dispatch OS signals` [`src/service/supervisor.go`]
        - `Validate(...)`: `Re-verify runtime service configuration invariants` [`src/service/config.go`]
        - `NewLogger(...)`: `Open Linux syslog writer or fall back to structured stderr logging` [`src/service/syslog.go`]
          - `ParseFacility(...)`: `Map facility name to syslog priority` [`src/service/syslog.go`]
          - `writeFallback(...)`: `Emit a structured fallback notice under mutex` [`src/service/syslog.go`]
            - `writeFallbackLocked(...)`: `Format and write a timestamped fallback record` [`src/service/syslog.go`]
        - `setLogger(...)`: `Store the active logger and close any replaced writer` [`src/service/supervisor.go`]
          - `Close(...)`: `Close an open syslog connection` [`src/service/syslog.go`]
        - `AcquirePIDFile(...)`: `Create parent directories, acquire non-blocking flock, write PID, and fsync` [`src/service/pidfile.go`]
        - `Info(...)`: `Emit informational lifecycle log records` [`src/service/syslog.go`]
          - `log(...)`: `Dispatch formatted message to syslog or fallback writer` [`src/service/syslog.go`]
        - `startAll(...)`: `Launch REST, HTTP, data-capture, and alerting workers in canonical order` [`src/service/supervisor.go`]
          - `startWorker(...)`: `Prepare worker state and launch the matching server or standby goroutine` [`src/service/supervisor.go`]
            - `currentConfig(...)`: `Read the active configuration copy under read lock` [`src/service/supervisor.go`]
            - `setWorkerState(...)`: `Update worker snapshot and log state transition` [`src/service/supervisor.go`]
            - `startServerWorker(...)`: `Bind TCP listener and spawn THR:main#http-server or THR:main#rest-server` [`src/service/supervisor.go`]
              - `NewHTTPHandler(...)`: `Construct the HTTP ServeMux for /config.json and embedded assets` [`src/web/http_server.go`]
              - `NewRESTHandler(...)`: `Construct the REST ServeMux with CORS middleware` [`src/web/rest_server.go`]
            - `startStandbyWorker(...)`: `Spawn THR:main#data-capture or THR:main#alerting in standby mode` [`src/service/supervisor.go`]
        - `handleReload(...)`: `Reload config on SIGHUP, update syslog if changed, and rebind changed HTTP/REST listeners` [`src/service/supervisor.go`]
          - `LoadServiceConfig(...)`: `Reload and validate configuration via injected loader` [`src/cli/config.go`]
          - `stopWorker(...)`: `Gracefully shut down a single worker before rebinding` [`src/service/supervisor.go`]
          - `startWorker(...)`: `Relaunch a rebound server worker or restore previous bind on failure` [`src/service/supervisor.go`]
        - `handleSoftRestart(...)`: `Stop all four workers, reload config, and relaunch all workers in-process on SIGUSR1` [`src/service/supervisor.go`]
          - `stopAll(...)`: `Concurrently shut down all four workers within ShutdownTimeout` [`src/service/supervisor.go`]
            - `stopWorker(...)`: `Shut down one server or cancel one standby worker` [`src/service/supervisor.go`]
          - `LoadServiceConfig(...)`: `Reload and validate configuration before worker relaunch` [`src/cli/config.go`]
          - `startAll(...)`: `Relaunch all four workers with incremented restart counters` [`src/service/supervisor.go`]
        - `handleGracefulShutdown(...)`: `Wait for graceful worker stop on SIGTERM/SIGINT or force immediate abort on second signal` [`src/service/supervisor.go`]
          - `stopAll(...)`: `Drain HTTP/REST servers and cancel standby workers` [`src/service/supervisor.go`]
          - `abortAll(...)`: `Close listeners and cancel workers immediately without waiting for drain` [`src/service/supervisor.go`]
        - `abortAll(...)`: `Abort all workers immediately on startup failure or SIGUSR2 hard restart` [`src/service/supervisor.go`]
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

### THR:main#http-server

**Entrypoint** — Worker goroutine spawned by `Supervisor.startServerWorker` serving `http.Server` backed by `web.NewHTTPHandler`.

**Lifecycle** — Started during `Supervisor.startAll`, reloaded if `http_server:host` or `http_server:port` changes on `SIGHUP`, restarted in-process on `SIGUSR1`, and drained via `http.Server.Shutdown` on `SIGTERM`/`SIGINT` (or closed immediately on `SIGUSR2` / second termination signal). Recovers worker panics into `error` state.

**Internal Call-Trace Tree**

- `startServerWorker(...)` (goroutine closure): `Serve HTTP requests on the bound TCP listener until shutdown or error` [`src/service/supervisor.go`]
  - `workerHook(...)`: `Check for optional injected test hook` [`src/service/supervisor.go`]
  - `NewHTTPHandler(...)` (`GET /config.json` handler): `Return dynamic runtime UI configuration without caching` [`src/web/http_server.go`]
    - `httpRuntimeConfig(...)`: `Read the live bound REST base URL and polling interval` [`src/service/supervisor.go`]
    - `writeJSON(...)`: `Serialize JSON response with UTF-8 content type and Cache-Control: no-store` [`src/web/http_server.go`]
  - `setWorkerState(...)`: `Record error state if listener serve exits unexpectedly` [`src/service/supervisor.go`]
  - `markStoppedIfNotRestarting(...)`: `Transition worker to stopped state on normal shutdown` [`src/service/supervisor.go`]
  - `recoverWorkerPanic(...)`: `Catch panics and record error state` [`src/service/supervisor.go`]

**External boundaries** — Go `net/http` server and `http.FileServer`, embedded static assets (`src/web/assets/index.html`, `src/web/assets/app.js`, `src/web/assets/style.css` compiled via `embed.FS`), TCP listener socket, and external web browsers or HTTP clients.

### THR:main#rest-server

**Entrypoint** — Worker goroutine spawned by `Supervisor.startServerWorker` serving `http.Server` backed by `web.NewRESTHandler`.

**Lifecycle** — Started first during `Supervisor.startAll` so `THR:main#http-server` `/config.json` immediately observes the live REST address; rebound on `SIGHUP` if `rest_server:host` or `rest_server:port` changes, restarted in-process on `SIGUSR1`, and drained via `http.Server.Shutdown` on `SIGTERM`/`SIGINT` (or closed immediately on `SIGUSR2` / second termination signal). Recovers worker panics into `error` state.

**Internal Call-Trace Tree**

- `startServerWorker(...)` (goroutine closure): `Serve REST API requests on the bound TCP listener until shutdown or error` [`src/service/supervisor.go`]
  - `workerHook(...)`: `Check for optional injected test hook` [`src/service/supervisor.go`]
  - `corsMiddleware(...)`: `Attach CORS and no-store headers and short-circuit OPTIONS preflight requests` [`src/web/rest_server.go`]
    - `CORSOrigin(...)`: `Resolve active Access-Control-Allow-Origin from config or bound HTTP address` [`src/service/supervisor.go`]
      - `ResolveCORSOrigin(...)`: `Derive fallback HTTP origin when explicit origin is empty` [`src/service/config.go`]
    - `NewRESTHandler(...)` (`GET /api/v1/health`, `/api/v1/threads`, `/api/v1/system`, `/api/v1/status` handlers): `Build JSON payloads from StatusProvider snapshots` [`src/web/rest_server.go`]
      - `AppStatus(...)`: `Return process metadata, PID, uptime, reload/restart counters, and bound addresses` [`src/service/supervisor.go`]
        - `PID(...)`: `Read locked PID value` [`src/service/pidfile.go`]
        - `Path(...)`: `Read locked PID file path` [`src/service/pidfile.go`]
      - `Threads(...)`: `Return ordered status snapshots for all four supervised workers` [`src/service/supervisor.go`]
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
  - `setWorkerState(...)`: `Record error state if listener serve exits unexpectedly` [`src/service/supervisor.go`]
  - `markStoppedIfNotRestarting(...)`: `Transition worker to stopped state on normal shutdown` [`src/service/supervisor.go`]
  - `recoverWorkerPanic(...)`: `Catch panics and record error state` [`src/service/supervisor.go`]

**External boundaries** — Go `net/http` server, TCP listener socket, Linux procfs (`/proc/loadavg`, `/proc/stat`, `/proc/meminfo`, `/proc/uptime`), OS hostname lookup, and browser/API HTTP clients.

### THR:main#data-capture

**Entrypoint** — Worker goroutine spawned by `Supervisor.startStandbyWorker` with worker ID `data-capture`.

**Lifecycle** — Launched during `Supervisor.startAll`, transitions to `standby` (`implemented: false`), blocks on context cancellation, restarts cleanly on `SIGUSR1`, and stops cleanly on `SIGTERM`/`SIGINT`/`SIGUSR2`. Recovers panics into `error` state.

**Internal Call-Trace Tree**

- `startStandbyWorker(...)` (goroutine closure): `Hold the structured data-capture worker slot in standby until context cancellation` [`src/service/supervisor.go`]
  - `workerHook(...)`: `Check for optional injected test hook` [`src/service/supervisor.go`]
  - `setWorkerState(...)`: `Record standby or error state transition` [`src/service/supervisor.go`]
  - `markStoppedIfNotRestarting(...)`: `Transition worker to stopped state on shutdown` [`src/service/supervisor.go`]
  - `recoverWorkerPanic(...)`: `Catch panics and record error state` [`src/service/supervisor.go`]

**External boundaries** — Go runtime goroutine scheduler and `context.Context` cancellation channel.

### THR:main#alerting

**Entrypoint** — Worker goroutine spawned by `Supervisor.startStandbyWorker` with worker ID `alerting`.

**Lifecycle** — Launched during `Supervisor.startAll`, transitions to `standby` (`implemented: false`), blocks on context cancellation, restarts cleanly on `SIGUSR1`, and stops cleanly on `SIGTERM`/`SIGINT`/`SIGUSR2`. Recovers panics into `error` state.

**Internal Call-Trace Tree**

- `startStandbyWorker(...)` (goroutine closure): `Hold the structured alerting worker slot in standby until context cancellation` [`src/service/supervisor.go`]
  - `workerHook(...)`: `Check for optional injected test hook` [`src/service/supervisor.go`]
  - `setWorkerState(...)`: `Record standby or error state transition` [`src/service/supervisor.go`]
  - `markStoppedIfNotRestarting(...)`: `Transition worker to stopped state on shutdown` [`src/service/supervisor.go`]
  - `recoverWorkerPanic(...)`: `Catch panics and record error state` [`src/service/supervisor.go`]

**External boundaries** — Go runtime goroutine scheduler and `context.Context` cancellation channel.

## Communication Edges

| Direction | Mechanism | Endpoint or channel | Payload | Declaration files |
| --- | --- | --- | --- | --- |
| Shell / systemd -> PROC:main | Process arguments | Both executables (`systemmonitor`, `sysmon`) | Flags (`--serve`, `--help`, `--ver`, `--version`, `--upgrade`, `--uninstall`, config ops), paths, and values | `cmd/systemmonitor/main.go`, `cmd/sysmon/main.go`, `src/cli/core.go` |
| Shell / systemd -> PROC:main | POSIX signals | `SIGHUP`, `SIGUSR1`, `SIGUSR2`, `SIGTERM`, `SIGINT` | Live config reload (`SIGHUP`), soft in-process restart (`SIGUSR1`), hard restart exit 75 (`SIGUSR2`), graceful shutdown (`SIGTERM`/`SIGINT`, second forces abort) | `src/service/supervisor.go` |
| PROC:main -> Shell / systemd | Standard streams and exit status | stdout, stderr, exit code (`0`, `1`, `75`, or installer status) | Help, notifications, reports, JSON, trees, fallback logs, or diagnostics | `src/cli/core.go`, `src/cli/management.go`, `src/cli/config.go`, `src/cli/render.go`, `src/cli/version_check.go`, `src/service/supervisor.go`, `src/service/syslog.go` |
| PROC:main -> Linux syslog | Local syslog socket (`log/syslog`) with stderr fallback | Configured facility (`daemon`, `user`, `local0`..`local7`) and tag | Structured INFO, WARNING, and ERROR lifecycle events | `src/service/syslog.go`, `src/service/supervisor.go` |
| PROC:main -> filesystem | Exclusive `flock` lock, write, fsync, and `os.SameFile`-checked unlink | Configured `service:pid-file`, `$XDG_RUNTIME_DIR/systemmonitor.pid`, or `$HOME/.local/state/systemmonitor/systemmonitor.pid` | Decimal process ID terminated by newline | `src/service/pidfile.go`, `src/service/config.go`, `src/service/supervisor.go` |
| PROC:main -> Go proxy | HTTPS GET | `https://proxy.golang.org/<escaped-module>/@latest` | JSON response with `Version` | `src/cli/version_check.go` |
| PROC:main -> GitHub | HTTPS GET | `https://api.github.com/repos/Ogekuri/Linux-System-Monitor/releases/latest` | JSON response with `tag_name` | `src/cli/version_check.go` |
| PROC:main -> filesystem | Read and write | `$HOME/.cache/systemmonitor/check_version_idle-time.json` | Epoch and UTC strings for the last check and next eligible check | `src/cli/version_check.go` |
| PROC:main -> filesystem | Read and atomic replacement | `$HOME/.config/systemmonitor/config.json` | Sparse configuration JSON (`version_check`, `service`, `http_server`, `rest_server`) | `src/cli/config.go` |
| PROC:main -> PROC:go-manage | Child process | `go install` | Both packages at `@latest` through the Go proxy or `@develop` directly, optional fresh cache | `src/cli/management.go` |
| PROC:go-manage -> PROC:main | Captured stdout and exit status | `go env` | JSON with GOBIN and GOPATH | `src/cli/management.go` |
| PROC:main -> filesystem | Build metadata read and removal | GOBIN or first GOPATH bin directory | Verified installed binaries | `src/cli/management.go` |
| PROC:main <-> THR:main#http-server, THR:main#rest-server, THR:main#data-capture, THR:main#alerting | In-process synchronization | `context.Context`, `http.Server.Shutdown`/`Close`, `sync.RWMutex`, `sync.WaitGroup` | Worker lifecycle control, runtime config snapshots, and thread state updates | `src/service/supervisor.go` |
| Browser / HTTP client <-> THR:main#http-server | HTTP GET over TCP | Configured `http_server:host:port` (default `127.0.0.1:8080`) routes `/` and `/config.json` | Embedded HTML/CSS/JS dashboard assets (`src/web/assets/*`) and `no-store` JSON `{restBaseUrl, refreshIntervalMs}` | `src/web/http_server.go`, `src/service/supervisor.go` |
| Browser / REST client <-> THR:main#rest-server | HTTP GET / OPTIONS over TCP with CORS | Configured `rest_server:host:port` (default `127.0.0.1:8081`) routes `/api/v1/health`, `/api/v1/status`, `/api/v1/threads`, `/api/v1/system` | `no-store` JSON payloads with `Access-Control-Allow-Origin` and `Vary: Origin` | `src/web/rest_server.go`, `src/web/http_server.go`, `src/service/supervisor.go` |
| THR:main#rest-server -> Linux procfs | Read-only file I/O | `/proc/loadavg`, `/proc/stat`, `/proc/meminfo`, `/proc/uptime` | Host load averages, differential CPU percentages, RAM/swap bytes, and uptime seconds | `src/sysinfo/metrics.go`, `src/service/supervisor.go` |
