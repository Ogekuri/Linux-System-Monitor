> [!CAUTION]
> ### 🚨 STRICTLY EXPERIMENTAL — PROOF OF CONCEPT (PRE-ALPHA)
> 
> ![Status: Proof of Concept](https://img.shields.io/badge/Status-Proof_of_Concept-red?style=flat-square) ![Stage: Pre-Alpha](https://img.shields.io/badge/Stage-Pre--Alpha-critical?style=flat-square) ![Maintenance: Personal Use Only](https://img.shields.io/badge/Scope-Personal_Use_Only-important?style=flat-square) ![Issues: Closed](https://img.shields.io/badge/Issues_%26_PRs-Not_Accepted-inactive?style=flat-square)
>
> **PLEASE READ CAREFULLY BEFORE USING THIS SOFTWARE:**
> 
> * **Very Early Stage:** This project is currently a raw **Proof of Concept (PoC)** in a **pre-alpha** state. It is nowhere near production-ready and may contain severe bugs, breaking changes, or incomplete logic.
> * **Personal Use Only:** This repository is developed, maintained, and shared strictly for **personal use**. 
> * **No Support or Feature Requests:** Please **do not** open issues, bug reports, or feature requests. They will not be addressed or accepted at this stage of development.
> * **No Warranty:** This software is provided **"AS IS"**, without warranty of any kind, express or implied. You may use it strictly for **testing and evaluation purposes** at your own sole risk.

# systemmonitor / sysmon (0.6.3)
TODO: Once you have renamed the template using scripts/rename-me.sh, update and complete this README.md following the TODO instructions.

TODO: Update the badges and descriptions in this section to reflect the final application's purpose and functionality, without changing the formatting or structure. Keep the menu sections as they are.

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.22+">
  <img src="https://img.shields.io/github/v/release/Ogekuri/Linux-System-Monitor?style=flat-square" alt="GitHub release">

  <img src="https://img.shields.io/badge/license-GPL--3.0-491?style=flat-square" alt="License: GPL-3.0">
  <img src="https://img.shields.io/badge/platform-Linux-6A7EC2?style=flat-square&logo=terminal&logoColor=white" alt="Platforms">
</p>
<p align="center">
<strong>System Monitor for Linux</strong><br>One command-line interface, two executable names, and a shared JSON configuration. Install a tagged release through the Go module proxy or test the latest development branch directly from GitHub.

</p>

<p align="center">
  <a href="#feature-highlights">Feature Highlights</a> |
  <a href="#quick-start">Quick Start</a> |
  <a href="#requirements">Requirements</a> |
  <a href="#users-guide">User's Guide</a> |
  <a href="#acknowledgments">Acknowledgments</a>
</p>

<p align="center">
  🚧 <strong>STAGE:</strong> PRE-ALPHA 📝 - Proof-of-Concept 🏗️ 🚧<br>
  ⚠️ <strong>IMPORTANT NOTICE</strong>: Created with <a href="https://github.com/Ogekuri/PI-useReq"><strong>PI-useReq/pi-usereq</strong></a> 🤖✨ ⚠️
</p>

# Feature Highlights
TODO: Complete this section with a brief, easy-to-read paragraph. It must contain a bulleted list summarizing the main features of the application that provide the greatest value to the user.

- Run the same commands as `systemmonitor` or `sysmon`.
- Run as a supervised Linux background service (`--serve`) managed through `systemd --user` (`systemmonitor.service`).
- Serve an embedded responsive Progressive Web App (PWA) dashboard (`/`) with automatic and manual light/dark theming, iPhone/iPad Add-to-Home-Screen support, and a versioned REST API (`/api/v1/*`) through a single shared local TCP/IP entry point (`http://127.0.0.1:8080` by default) backed by four active supervised worker threads reporting service status, worker threads, live Linux host metrics, monitoring probes, and alerting state.
- Run a modular monitoring worker (`monitoring`) with built-in `systemctl` system-state (`running`, `degraded`, `starting`, `stopping`, `maintenance`, `initializing`, `offline`, `unknown`, plus failed unit details), `resources` CPU/memory history, and `certificates` TLS/X.509 expiration probes (remote TLS endpoints and local PEM files configured via `checks.json`) feeding a stateful `alerting` worker with hysteresis, deduplication, cooldown, repeat reminders, expired-certificate escalation, hourly anti-flood caps, parallel Pushover and background Web Push delivery (with auto-generated VAPID keys), and service lifecycle notifications (`startup`, `reload`, `shutdown`, `update`) with Web UI foreground fallback.
- Handle `SIGHUP` live configuration reloads (including listener rebind, monitoring schedule/toggles, alerting/Pushover/Web Push, database retention/sync, and auto-update settings), `SIGUSR1` soft in-process restarts, `SIGUSR2` hard restarts, and `SIGTERM`/`SIGINT` graceful shutdowns with `flock`-locked PID file protection and syslog logging.
- Automatically check for newer tagged releases from the Go module proxy in Linux service mode (`--serve`), build and verify `systemmonitor` and `sysmon` binaries via `debug/buildinfo`, replace them atomically, emit an `update` lifecycle notification, and trigger a clean `systemd --user` restart (`RestartForceExitStatus=75`).
- Compare the installed version with the Go module proxy and GitHub Releases.
- Upgrade from a stable tag or from the `develop` branch on Linux.
- Inspect configuration values, see examples and change settings atomically.
- Build checksummed binaries and source archives with one script.

# Quick Start
TODO: Complete this section with a paragraph with the information needed for the immediate bring-up of the application to simplify first-time use. The described process must follow the flow: Installation -> Configuration -> Execution. Instructions must be clear and simple: OMIT all optional configuration details (which will go in the User's Guide).

Install both commands from a tagged release. Add the Go binary directory to your PATH. The default configuration works immediately and serves both the local web dashboard (`/`) and REST API (`/api/v1/*`) through `http://127.0.0.1:8080`.

```bash
GOPROXY=https://proxy.golang.org go install github.com/Ogekuri/Linux-System-Monitor/cmd/systemmonitor@latest github.com/Ogekuri/Linux-System-Monitor/cmd/sysmon@latest
systemmonitor --help
sysmon --print
systemmonitor --serve
```

# Requirements
TODO: Complete this section with a list of prerequisites necessary for installing, configuring, or running the application, including dependencies on third-party applications or external services.

- Go 1.22 or later for installing, upgrading, uninstalling or building from source.
- Git for direct development installs and repository tooling.
- HTTPS access to the Go proxy, Go checksum database, and GitHub for downloads and online checks, plus `https://api.pushover.net` when Pushover alerting is configured and browser push services (Apple, FCM, Mozilla) when background Web Push subscriptions are registered.
- A secure HTTPS origin (for example via a TLS reverse proxy) when subscribing remote desktop or mobile browsers to background Web Push notifications; `http://localhost` / `http://127.0.0.1` works for local browser testing, and iPhone/iPad Web Push additionally requires installing the dashboard via Safari **Share -> Add to Home Screen** (iOS/iPadOS 16.4+).
- Linux for automatic upgrades, periodic service self-updates, removal, `/proc` host metrics, syslog integration, and background service execution. Other systems display manual instructions for management commands and skip automatic service self-update installation with a warning log.
- `systemd` (`systemctl`) on Linux for the built-in `systemctl` system-state monitoring module and `systemd --user` (`systemctl --user`) to install and manage `systemmonitor.service` as a user daemon (optional when running `systemmonitor --serve` directly).
- Bash and GNU tools for repository scripts. The pre-release script also requires `cli-usereq`.

# User's Guide
TODO: Complete this section with a description of detail in depth the installation, execution, and removal mechanisms of the application (Install/Uninstall). Include in this section all advanced configuration and customization aspects not described in the Quick Start.

## Install a stable release

```bash
GOPROXY=https://proxy.golang.org go install github.com/Ogekuri/Linux-System-Monitor/cmd/systemmonitor@latest github.com/Ogekuri/Linux-System-Monitor/cmd/sysmon@latest
```

The executables go in `go env GOBIN` when configured. Otherwise Go uses the first directory from `go env GOPATH` followed by `/bin`, typically `$HOME/go/bin`. For a standalone installation, verify the release checksums with `sha256sum -c SHA256SUMS`, unpack the matching binary bundle and put its `bin` directory on PATH.

## Install from GitHub for development

```bash
GOPROXY=direct go install github.com/Ogekuri/Linux-System-Monitor/cmd/systemmonitor@develop github.com/Ogekuri/Linux-System-Monitor/cmd/sysmon@develop
systemmonitor --upgrade --develop
```

Both commands resolve the head of the GitHub `develop` branch directly. Use `--upgrade` alone to return to the stable channel.

## Run locally from the repository

```bash
./scripts/systemmonitor.sh --help
go run ./cmd/sysmon --info
go install ./cmd/...
```

The launcher runs `go run -mod=readonly ./cmd/systemmonitor` from the repository root with your arguments. The first run may download dependencies.

## Command reference

The full help screen (printed by `--help` or by running the tool with no arguments):

```text
Usage: systemmonitor [command] [options] (0.6.3)

Service Commands:
  --serve     - Run systemmonitor as a supervised background service with HTTP and REST servers.

Management Commands:
  --upgrade   - Reinstall systemmonitor on Linux; print manual command elsewhere.
  --uninstall - Uninstall systemmonitor on Linux; print manual command elsewhere.
  --ver       - Print the systemmonitor version.
  --version   - Print the systemmonitor version.
  --help      - Print the full help screen.

Configuration Commands:
  --get       - Print the value at Path as one JSON document.
  --set       - Parse Value into the schema type and persist it at Path.
  --unset     - Restore Path to its schema default and persist atomically.
  --print     - Print current values as a box-drawing tree, whole schema or at Path.
  --info      - Print parameter documentation with defaults, constraints, and examples.
  --print-raw - Print the exact bytes of the configuration JSON file.

Options:
  --dev       - With --upgrade: install from the GitHub development source (alias of --develop).
  --develop   - With --upgrade: install from the GitHub development source.
  --force     - With --upgrade: force full re-download and reinstallation.
```

Running `systemmonitor --serve` (or `sysmon --serve`) bypasses the automatic online version check, loads and validates the configuration, acquires the PID file lock, starts all four active supervised worker threads, prints the bound application URL (`System Monitor listening on http://<ip>:<port>`) to stdout once the shared listener is ready, and stays in the foreground until stopped by a signal.

### Version report (`--ver` / `--version`)

Prints the three-row report with aligned version columns and always refreshes the source queries, bypassing the idle-time gate:

```text
Current Installed  : X1.Y1.Z1
Latest @ Go proxy  : X2.Y2.Z2
Latest @ GitHub    : X3.Y3.Z3
```

A failed source prints `unknown (<reason>)` in place of the version, with a bright red note naming that source. The GitHub row strips the `v` prefix from the latest release tag.

### `--upgrade` variants (Linux)

| Command | Executed command |
| --- | --- |
| `--upgrade` | `GOPROXY=https://proxy.golang.org go install github.com/Ogekuri/Linux-System-Monitor/cmd/systemmonitor@latest github.com/Ogekuri/Linux-System-Monitor/cmd/sysmon@latest` |
| `--upgrade --force` | `GOPROXY=https://proxy.golang.org go install -a -modcacherw github.com/Ogekuri/Linux-System-Monitor/cmd/systemmonitor@latest github.com/Ogekuri/Linux-System-Monitor/cmd/sysmon@latest` |
| `--upgrade --develop` | `GOPROXY=direct go install github.com/Ogekuri/Linux-System-Monitor/cmd/systemmonitor@develop github.com/Ogekuri/Linux-System-Monitor/cmd/sysmon@develop` |
| `--upgrade --develop --force` | `GOPROXY=direct go install -a -modcacherw github.com/Ogekuri/Linux-System-Monitor/cmd/systemmonitor@develop github.com/Ogekuri/Linux-System-Monitor/cmd/sysmon@develop` |

`--dev` is an alias of `--develop`. Forced installs use a fresh temporary `GOMODCACHE` and rebuild dependencies. The CLI removes the temporary cache after installation. On other platforms it prints the corresponding manual command.

### Uninstall

Run `systemmonitor --uninstall` on Linux. It checks both Go binaries' package paths before deleting either file. Configuration and cache files remain in place. For a manually unpacked release, delete the two binaries from the directory where you installed them.

## Background service (`--serve` and `systemd --user`)

### Install and manage the `systemd --user` service

Use the repository scripts to install or remove the `systemmonitor.service` user unit at `${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/systemmonitor.service`:

```bash
# Install, enable, and start systemmonitor.service (auto-detects or builds systemmonitor).
./scripts/systemctl_install.sh

# Or point the unit to a specific systemmonitor binary path.
./scripts/systemctl_install.sh --binary /path/to/systemmonitor

# Manage the running user service with systemctl.
systemctl --user status systemmonitor.service
systemctl --user start systemmonitor.service
systemctl --user stop systemmonitor.service
systemctl --user reload systemmonitor.service
systemctl --user restart systemmonitor.service

# Follow service logs in the systemd journal.
journalctl --user -u systemmonitor.service -f

# Stop, disable, and remove the unit file (preserves config.json and Go binaries).
./scripts/systemctl_uninstall.sh
```

The installed unit runs `Type=simple` with `ExecStart=<binary> --serve`, reloads configuration on `ExecReload=/bin/kill -HUP $MAINPID`, sends `SIGTERM` with `TimeoutStopSec=20`, logs to `journal` with `SyslogIdentifier=systemmonitor`, enables `NoNewPrivileges=true`, and restarts automatically on failure, `SIGUSR2` hard restart, or completed automatic self-update (`Restart=on-failure`, `RestartForceExitStatus=75`, `RestartSec=3`). `scripts/systemctl_uninstall.sh` is idempotent and leaves `$HOME/.config/systemmonitor/config.json` and the installed executables untouched.

### Signal handling

| Signal / Command | Mode | Behavior |
| --- | --- | --- |
| `SIGHUP` (`systemctl --user reload systemmonitor.service`) | Live configuration reload | Re-reads and validates `config.json`, updates syslog settings if changed, propagates `monitoring`, `alerting`, `database` (`save-interval-sec`, `retention-days`), and `auto_update` (`enabled`, `check-interval-sec`) settings live, rebinds the single shared TCP/IP listener (`http_server:host:port`) with rollback on bind failure when `http_server:host` or `http_server:port` changed (printing the updated `System Monitor listening on http://<ip>:<port>` URL to stdout on rebind), and emits a `reload` lifecycle notification. Invalid configuration or bind errors are logged while keeping the previous active configuration running. |
| `SIGUSR1` | Soft in-process restart | Gracefully stops all four supervised workers, flushes the purged monitoring database, reloads configuration, and relaunches all workers inside the same process without releasing the PID file or changing PID. |
| `SIGUSR2` | Hard restart | Aborts all workers immediately, releases and removes the PID file, and exits with status `75`, triggering `systemd --user` to restart the process via `RestartForceExitStatus=75`. |
| `systemctl --user restart systemmonitor.service` | Managed hard restart | Stops the running process via `SIGTERM` and starts a fresh instance under `systemd --user`. |
| `SIGTERM` / `SIGINT` | Graceful shutdown | Emits a bounded `shutdown` lifecycle notification, cancels any in-flight automatic self-update, drains active HTTP and REST connections, stops all four supervised workers within `service:shutdown-timeout-sec` (default 15 seconds), flushes the purged monitoring database, releases and removes the PID file, and exits with status `0`. Sending a second `SIGTERM` or `SIGINT` during shutdown forces an immediate abort with exit status `1`. |

### PID file and syslog behavior

- **PID file locking**: On startup `--serve` creates missing parent directories, opens the PID file, acquires an exclusive non-blocking `flock` lock (`LOCK_EX | LOCK_NB`), writes the decimal process ID, and calls `fsync`. If another instance already holds the lock, startup aborts cleanly with exit status `1`. Stale unlocked PID files are safely overwritten. On exit the PID file is unlinked only if it still refers to the same inode (`os.SameFile`), then unlocked and closed. When `service:pid-file` is empty, the path defaults to `$XDG_RUNTIME_DIR/systemmonitor.pid`, or `$HOME/.local/state/systemmonitor/systemmonitor.pid` when `XDG_RUNTIME_DIR` is unset.
- **Syslog with structured fallback**: When `service:syslog-enabled` is `yes` (default), lifecycle events (`INFO`, `WARNING`, `ERROR`) are sent to Linux syslog using `service:syslog-tag` (default `systemmonitor`) and `service:syslog-facility` (default `daemon`; supports `daemon`, `user`, `local0` through `local7`). If syslog is disabled or the local syslog socket is unreachable, the service logs a fallback notice and writes structured UTC-timestamped lines to stderr, which `systemd --user` captures in `journald`.

### Automatic periodic self-update (Linux)

When running in service mode (`--serve`) with `auto_update:enabled` set to `yes` (default), a supervisor-managed background loop periodically checks for newer tagged releases and updates both `systemmonitor` and `sysmon` atomically before requesting a `systemd --user` restart:

- **Periodic proxy check**: Waits one `auto_update:check-interval-sec` interval (default `300` seconds, range `60`..`86400`), then queries `https://proxy.golang.org/<escaped-module>/@latest` with a 10-second HTTP timeout and `User-Agent: systemmonitor/<version>`. Versions are compared using tolerant numeric tuple parsing; if the running version is current or newer, no action is taken.
- **Linux-only staged build and verification**: On non-Linux hosts, the updater logs a warning and skips installation while keeping the service running. On Linux, it verifies write access to the executable directory (compatible with `NoNewPrivileges=true`), locates the `go` toolchain on `PATH` or standard Linux fallbacks (`/usr/local/go/bin/go`, `/usr/bin/go`, `/snap/bin/go`), builds `cmd/systemmonitor@v<latest>` and `cmd/sysmon@v<latest>` via `GOPROXY=https://proxy.golang.org` into a temporary staging directory beside the running binary (5-minute timeout), validates both staged binaries are non-empty and match the expected module package paths via Go `debug/buildinfo`, and atomically replaces both executables.
- **Safety, reload, and cancellation**: Concurrent update runs are prevented by an in-flight guard; any check, build, verification, or replacement error preserves the existing binaries, cleans temporary staging directories unconditionally, and leaves the service running until the next tick. `SIGHUP` updates `auto_update:enabled` and `auto_update:check-interval-sec` live without changing PID, and `SIGTERM`/`SIGINT` cancels any in-flight HTTP check or `go install` immediately to stay within `TimeoutStopSec=20`.
- **Notification and `systemd` restart handoff**: After atomic replacement succeeds, the supervisor logs the version transition, dispatches a bounded synchronous `update` service lifecycle notification (aborted immediately if a termination signal arrives), gracefully stops all four workers, flushes the purged monitoring database, releases and removes the PID file, and exits with status `75`. Under `systemd --user`, `RestartForceExitStatus=75` (with `RestartSec=3`) automatically launches the newly installed binary.

## Web dashboard and REST API

### Embedded web dashboard (`http-server`)

The embedded UI is served by the `http-server` worker through the single shared TCP/IP entry point (`http://127.0.0.1:8080` by default) as a self-contained, responsive Progressive Web App (PWA) with HTML, CSS, vanilla JavaScript, Service Worker, manifest, and app icons embedded directly in the binary with no external assets.

- `GET /`: Serves the responsive monitoring PWA across desktop, tablet, iPad, and iPhone viewports (`viewport-fit=cover` safe-area support). The header provides an icon-derived color theme switcher (`Auto`, `Light`, `Dark`, persisted in `localStorage` and tracking `prefers-color-scheme` in `Auto` mode), live local and UTC clocks, and connection status. Cards display application status (program, PID, PID file, uptime, `SIGHUP` reloads, `SIGUSR1` soft restarts, `Listen Endpoint (Shared TCP)`, and `Dispatched Routes`), the four supervised worker threads table, live Linux host metrics (hostname, CPU cores, 1m/5m/15m load averages, host uptime, and CPU, memory, and swap meters), the conditional **TLS / X.509 Certificates** card (shown on the Dashboard tab only when `monitoring:certificates-enabled` is `yes` and at least one certificate check is configured in `checks.json`, showing summary counts and each certificate's name, source/target, `valid`/`expiring`/`expired`/`error` status badge, UTC expiration timestamp, and days remaining), the interactive **CPU and Memory History** histogram (`1h`..`7d` presets, hover/tap inspection, and drag/wheel zoom), the **Monitoring Modules** card (poll interval, active module count, dropped samples, and per-module state, check/error counters, detail/failed units, and last check timestamp), and the **Alerting & Notifications** card (engine status, secret-free Pushover and Web Push status/subscriber count, active alert count, hourly rate usage, last delivery status, interactive **Enable Web Push** / **Disable Web Push** controls with iOS/TLS guidance and a **Send Test Notification** button (enabled only while this browser is subscribed; it posts to `POST /api/v1/push/test` and renders per-channel feedback in the status line, for example `Test notification sent via pushover and webpush (2 subscribers).`, `Test notification partially sent via ...`, or `Test notification failed: ...`, and ignores repeated clicks while a send is in progress), deduplicated foreground browser fallback notifications for alert and service lifecycle events including `update`, evaluated alert keys table, and recent alert events table).
- `GET /config.json`: Returns a non-cached (`Cache-Control: no-store`) JSON document (`{"restBaseUrl":"","refreshIntervalMs":2000}`) with an empty `restBaseUrl` so the dashboard polls `/api/v1/status` on the same origin through the shared TCP/IP entry point across custom hosts or ports, wildcard binds, port-forwarding, and reverse proxies.
- `GET /manifest.webmanifest`, `GET /sw.js`, `GET /favicon.ico`, `GET /apple-touch-icon*.png`, and `GET /icons/*`: Serve the PWA web app manifest (`application/manifest+json; charset=utf-8`), the root-scoped Service Worker (`Service-Worker-Allowed: /`, registered at `./sw.js` with scope `./`) that precaches the app shell, handles background Web Push notifications, and resolves notification clicks relative to the active scope, and embedded favicons, maskable icons, and Apple touch icons (`180x180`, `167x167`, `152x152`, `120x120`, plus all nine root `/apple-touch-icon*.png` aliases). App-shell assets (`/`, `/index.html`, `/style.css`, `/app.js`, `/manifest.webmanifest`, `/sw.js`) and `/config.json` are served with `Cache-Control: no-store`, while `/favicon.ico`, `/icons/favicon.ico`, `/icons/*.png`, and `/apple-touch-icon*.png` carry `Cache-Control: public, max-age=86400, immutable` with strong SHA-256 `ETag` and exact `Content-Length` headers for both `GET` and `HEAD`.
- **iPhone & iPad installation (Add to Home Screen)**: Open the dashboard in Safari over HTTPS, tap **Share -> Add to Home Screen**, and launch the installed **SysMon** standalone app. Opening in standalone mode over HTTPS enables background Web Push notifications on iOS/iPadOS 16.4+.

### HTTPS reverse proxy deployment (nginx)

All embedded frontend assets, the Web App Manifest (`./manifest.webmanifest`), the Service Worker (`./sw.js`), runtime settings (`./config.json`), icon links (`./favicon.ico`, `./icons/*`), and REST API calls (`./api/v1/*`) use relative URLs over the single shared upstream listener (`http://127.0.0.1:8080` by default). TLS termination and user authentication (for example `auth_basic`, `auth_request`, or OIDC/SSO) belong in `nginx`, and the dashboard works unchanged either at the domain root (`/`) or under a subpath (such as `/sysmon/`).

Root deployment (`https://monitor.example.com/`):

```nginx
server {
    listen 443 ssl http2;
    server_name monitor.example.com;

    ssl_certificate     /etc/letsencrypt/live/monitor.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/monitor.example.com/privkey.pem;

    # Delegate authentication to nginx (HTTP Basic Auth, auth_request, or SSO).
    auth_basic "Linux System Monitor";
    auth_basic_user_file /etc/nginx/htpasswd-sysmon;

    # Allow iOS Safari LinkPresentation and SpringBoard to fetch non-sensitive PWA manifest and icons cleanly under HTTP Basic Auth.
    location ~ ^/(manifest\.webmanifest|apple-touch-icon(-[0-9]+x[0-9]+)?(-precomposed)?\.png|favicon\.ico|icons/) {
        auth_basic off;
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Host $http_host;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Host $http_host;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_buffering off;
    }
}
```

Subpath deployment (`https://monitor.example.com/sysmon/`):

```nginx
location = /sysmon {
    return 301 $scheme://$http_host/sysmon/;
}

# Allow iOS Safari LinkPresentation and SpringBoard to fetch non-sensitive PWA manifest and icons cleanly under HTTP Basic Auth.
location ~ ^/sysmon/(manifest\.webmanifest|apple-touch-icon(-[0-9]+x[0-9]+)?(-precomposed)?\.png|favicon\.ico|icons/) {
    auth_basic off;
    rewrite ^/sysmon/(.*)$ /$1 break;
    proxy_pass http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Host $http_host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
}

location /sysmon/ {
    # Delegate authentication to nginx (HTTP Basic Auth, auth_request, or SSO).
    auth_basic "Linux System Monitor";
    auth_basic_user_file /etc/nginx/htpasswd-sysmon;

    # Trailing slash strips /sysmon/ so upstream receives /, /index.html, /sw.js, /config.json, /api/v1/*, etc.
    proxy_pass http://127.0.0.1:8080/;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Host $http_host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_buffering off;
}
```

When using HTTP Basic Auth (`auth_basic`) with iOS Home Screen PWAs, allow unauthenticated access (`auth_basic off;`) for the non-sensitive static PWA metadata and icon routes (`manifest.webmanifest`, `apple-touch-icon*.png`, `favicon.ico`, and `icons/`) — or use cookie/SSO authentication — so iOS Safari LinkPresentation and SpringBoard can load the custom **SysMon** Home Screen icon and web manifest cleanly while `/`, `/index.html`, `/style.css`, `/app.js`, `/sw.js`, `/config.json`, and all `/api/v1/*` endpoints remain authenticated.

#### iOS Home Screen verification (`curl -I`) and Safari cache troubleshooting

Verify from outside the browser that non-sensitive icon and manifest routes return unauthenticated `HTTP 200` responses with expected `Content-Type` headers, while application, Service Worker, config, and REST routes remain protected (`HTTP 401` under `auth_basic`):

```bash
# Replace https://monitor.example.com with https://monitor.example.com/sysmon for subpath deployments.
curl -I https://monitor.example.com/manifest.webmanifest
curl -I https://monitor.example.com/apple-touch-icon.png
curl -I https://monitor.example.com/apple-touch-icon-180x180.png
curl -I https://monitor.example.com/icons/apple-touch-icon-180x180.png
curl -I https://monitor.example.com/favicon.ico

# Protected routes must still return HTTP 401 when credentials are omitted.
curl -I https://monitor.example.com/
curl -I https://monitor.example.com/sw.js
curl -I https://monitor.example.com/config.json
curl -I https://monitor.example.com/api/v1/health
```

Expected headers on the unauthenticated checks:
- `manifest.webmanifest`: `HTTP/2 200` (or `HTTP/1.1 200 OK`), `Content-Type: application/manifest+json; charset=utf-8`, `Cache-Control: no-store`.
- `apple-touch-icon.png`, `apple-touch-icon-180x180.png`, `icons/apple-touch-icon-180x180.png`: `HTTP 200`, `Content-Type: image/png`, `Cache-Control: public, max-age=86400, immutable`.
- `favicon.ico`: `HTTP 200`, `Content-Type: image/x-icon`, `Cache-Control: public, max-age=86400, immutable`.

- **Home Screen icon shows a fallback monogram letter (e.g., `S`)**: behind reverse-proxy `auth_basic` or SSO, iOS Safari LinkPresentation and SpringBoard fetch the manifest and Apple touch icons without prompting for credentials, so an `HTTP 401`/`403` causes iOS to fall back to a generic letter icon. Once the `auth_basic off;` nginx rules are applied and confirmed with `curl -I` above:
  1. Delete the existing **SysMon** icon from the iPhone or iPad Home Screen.
  2. Clear Safari website data for the host (**Settings > Apps > Safari > Advanced > Website Data**, or **Settings > Safari > Advanced > Website Data** on earlier iOS versions — search for your host and delete its entry).
  3. Reopen the HTTPS dashboard URL in Safari, authenticate, and tap **Share -> Add to Home Screen** to cache the custom icon cleanly.

### REST API endpoints (`rest-server`)

Requests matching `/api` and `/api/*` arrive on the single shared TCP/IP entry point (`http://127.0.0.1:8080` by default) and are dispatched via internal channels to the separate `rest-server` worker (returning HTTP `503 Service Unavailable` if the worker is unavailable). All endpoints return UTF-8 JSON with `Cache-Control: no-store` and CORS headers (`Access-Control-Allow-Origin` defaults to `http://<bound-addr>` unless overridden via `rest_server:cors-origin`, `Vary: Origin`, `Access-Control-Allow-Methods: GET, POST, DELETE, OPTIONS`, `Access-Control-Allow-Headers: Content-Type, Accept`, and `OPTIONS` preflight responses returning `204 No Content`).

| Endpoint | Description |
| --- | --- |
| `GET /api/v1/health` | Liveness check returning `status` (`"ok"`), `program`, `version`, and UTC `timestamp`. |
| `GET /api/v1/status` | Combined snapshot returning `timestamp`, `application` metadata, `threads` array, live `system` metrics, `monitoring` snapshot, and secret-free `alerting` snapshot. |
| `GET /api/v1/threads` | Ordered status snapshots (`id`, `name`, `implemented`, `state`, `restarts`, timestamps, `detail`) for all four active supervised workers (`http-server`, `rest-server`, `monitoring`, `alerting`). |
| `GET /api/v1/system` | Live Linux host metrics read from `/proc/loadavg`, `/proc/stat`, `/proc/meminfo`, and `/proc/uptime` (hostname, uptime, load averages, differential CPU percentages, RAM and swap bytes and percentages). |
| `GET /api/v1/monitoring` | Modular monitoring snapshot returning `poll_interval_sec`, `active_modules`, `dropped_samples`, `updated_at`, and per-module probe results (`name`, `enabled`, `interval_sec`, `last_sample` with `state`, `healthy`, `detail`, `failed_units`, `checked_at`, `duration_ms`, optional per-target `checks` including public X.509 `certificate` metadata without private keys, plus `check_count`, `error_count`, and `last_error`). |
| `GET /api/v1/monitoring/history` | Bucketed CPU and memory utilization history accepting preset `window` (`1h`, `2h`, `6h`, `24h`, `3d`, `7d`, default `1h`), optional `from`/`to` (Unix seconds or RFC3339), and `buckets` (`1`..`360`, default `72`). |
| `GET /api/v1/alerts` | Secret-free alerting snapshot returning `enabled`, `pushover_configured` (boolean only), `pushover_priority`, `web_push_enabled`, `web_push_subscribers`, hysteresis and anti-flood settings, `notifications_last_hour`, `active_alerts`, last delivery status/timestamp/error, per-key `alerts` states, and newest-first `recent_events` history. |
| `GET /api/v1/push/config` | Secret-free Web Push configuration returning `enabled`, the base64url VAPID `publicKey`, `subject`, and active `subscriberCount`. |
| `POST /api/v1/push/subscribe` | Validates and atomically registers a browser `PushSubscription` (`endpoint`, `keys.p256dh`, `keys.auth`, optional `user_agent`), deduplicating by endpoint; returns HTTP `409 Conflict` when Web Push is disabled. |
| `POST /api/v1/push/unsubscribe` | Removes a registered Web Push subscription by JSON body `{"endpoint":"..."}` and persists the updated state atomically (also accepts `DELETE /api/v1/push/subscribe`). |
| `POST /api/v1/push/test` | Delivers one server-generated test notification (triggered by the dashboard **Send Test Notification** button) to every registered browser subscription **and** to the Pushover account when both `alerting:pushover-token` and `alerting:pushover-user` are configured, independently of `alerting:enabled` and with Pushover priority clamped to `<= 0`. Requires `Content-Type: application/json` and body `{"endpoint":"<this browser's registered subscription endpoint>"}`; unknown fields, trailing data, an empty `endpoint`, or bodies over 16 KiB are rejected. Returns HTTP `200` `{"status":"accepted","channels":[...],"web_push_delivered":N}` when every attempted channel accepts (`channels` lists `pushover` and/or `webpush`), HTTP `200` `{"status":"partial","channels":[...],"web_push_delivered":N,"web_push_failed":M,"errors":[...]}` when some channel fails, `409 Conflict` when Web Push is disabled, `404 Not Found` when the requesting device is not registered, `410 Gone` when the requesting subscription expired (it is pruned; disable and re-enable Web Push), `415 Unsupported Media Type` without `application/json`, `400 Bad Request` for an invalid body, and `502 Bad Gateway` `{"error":"Test notification failed on every channel: ..."}` when no channel accepts. Subscriptions rejected with HTTP `404`/`410` are pruned automatically and alert history, hourly counters, and monitoring state stay untouched. |

Example queries:

```bash
curl -s http://127.0.0.1:8080/config.json
curl -s http://127.0.0.1:8080/api/v1/health
curl -s http://127.0.0.1:8080/api/v1/status
curl -s http://127.0.0.1:8080/api/v1/threads
curl -s http://127.0.0.1:8080/api/v1/system
curl -s http://127.0.0.1:8080/api/v1/monitoring
curl -s http://127.0.0.1:8080/api/v1/alerts
curl -s http://127.0.0.1:8080/api/v1/push/config
# Send a test notification to every registered browser and to Pushover; use this browser's own registered subscription endpoint.
curl -s -X POST -H 'Content-Type: application/json' -d '{"endpoint":"https://push.example.com/subscription-endpoint"}' http://127.0.0.1:8080/api/v1/push/test
```

## Monitoring and alerting

### Modular monitoring (`monitoring` worker)

The `monitoring` worker runs a pluggable module registry that probes every enabled module immediately at startup and then every `monitoring:poll-interval-sec` seconds (default `15`, range `1`..`3600`) under bounded per-probe timeouts and panic isolation. Samples are stored in a thread-safe snapshot for REST/UI queries and forwarded non-blockingly over a bounded internal channel to the `alerting` worker (incrementing `dropped_samples` if the channel is full).

- **Built-in `systemctl` module** (`monitoring:systemctl-enabled`, default `yes`, alert key `systemctl:system`): Executes `systemctl is-system-running` and normalizes stdout onto canonical systemd states: `running`, `degraded`, `starting`, `stopping`, `maintenance`, `initializing`, `offline`, and `unknown`. Only `running` is healthy; when `degraded`, the module runs a bounded best-effort `systemctl --failed --no-legend --plain --no-pager` check to include failed unit names (`failed_units`) in the sample and alert details. Probe timeouts, empty output, or execution failures report `unknown` with diagnostic errors.
- **Built-in `resources` module and persisted history** (`monitoring:resources-enabled`, default `yes`; `monitoring:resources-interval-sec`, default `10`): Samples aggregate CPU and RAM utilization percentages from `/proc/stat` and `/proc/meminfo` and stores them in the in-memory monitoring database persisted atomically as gzip-compressed JSON (`database:path`, default `$HOME/.local/state/systemmonitor/monitoring.db.gz`, flushed every `database:save-interval-sec` seconds and purged past `database:retention-days` days).
- **Built-in `certificates` module (TLS / X.509 expiration)** (`monitoring:certificates-enabled`, default `yes`; `monitoring:certificates-interval-sec`, default `300`, range `1`..`3600`; `monitoring:certificates-warn-days`, default `7`, range `1`..`3650`; alert key `certificates:<name>`): Probes configured remote TLS endpoints (`source: "tls"`) and local PEM certificate files (`source: "pem_file"`) declared in `checks.json` without requiring root privileges or private-key access. For `tls` targets, the probe performs a bounded TLS 1.2+ handshake, captures peer certificates so even expired leaf certificates report full public X.509 metadata (`subject`, `issuer`, `serial`, `not_before`, `not_after`, `days_remaining`, `warn_days`), and verifies the certificate chain against system roots unless `insecure_skip_verify` is `true`. For `pem_file` targets, the probe reads up to 256 KiB and parses only the first `CERTIFICATE` PEM block (ignoring any private keys). Each target is classified as `valid` (healthy, `days_remaining > warn_days`), `expiring` (unhealthy, within `warn_days` of `not_after`), `expired` (unhealthy, `now >= not_after`), or `error` (connection, handshake, chain verification, not-yet-valid, I/O, or PEM parsing failure). When no `certificates` checks are configured, the module stays idle with zero errors and the Web UI hides the **TLS / X.509 Certificates** dashboard card.
- **Declarative multi-target modules** (`systemd_units`, `http_tls`, `dns`, `sockets`, `network`, `sysctl`, `disk`, `ntp`, `files`; each enabled by default and polled at its own `monitoring:<module>-interval-sec` cadence): read optional target lists from `checks.json` (see the declarative checks section below), emit one sample per configured target under alert key `<module>:<name>` plus a synthesized module-level sample that is healthy only when every target is, forward each target independently to the alerting worker, and surface per-target `checks` results with status badges in the **Monitoring Modules** card and `GET /api/v1/monitoring`. A module with no configured targets stays idle with zero errors, and `skip_alerting: true` keeps any target visible in REST and the Web UI without creating alerts.

### TLS / X.509 certificate checks (`checks.json`)

Declarative multi-target checks live in `$HOME/.config/systemmonitor/checks.json` by default (override the path with `monitoring:checks-file`; changes are validated fail-closed and reloaded live on `SIGHUP`). An absent file or an omitted/empty `certificates` array leaves certificate monitoring idle without errors.

Each item in the top-level `certificates` array supports the following fields (`tls`-only and `pem_file`-only fields are mutually exclusive and unknown JSON fields are rejected):

| Field | Applies to | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `name` | Both | Yes | — | Unique identifier for the check (used in alert key `certificates:<name>` and dashboard rows). |
| `source` | Both | Yes | — | Probe source: `"tls"` for a remote TCP/TLS endpoint or `"pem_file"` for a local PEM certificate file. |
| `target` | `tls` | Yes (`tls`) | — | Remote endpoint in `host:port` form (port `1`..`65535`). |
| `server_name` | `tls` | No | Host from `target` | Optional TLS SNI and hostname-verification override (useful when dialing an IP address or internal proxy). |
| `timeout_sec` | `tls` | No | `5` | Bounded dial and TLS handshake timeout in seconds (`1`..`60`). |
| `insecure_skip_verify` | `tls` | No | `false` | When `true`, skips CA chain/hostname verification for self-signed or private-CA endpoints while still checking `NotBefore` and `NotAfter` expiration. |
| `path` | `pem_file` | Yes (`pem_file`) | — | Clean absolute filesystem path to a readable PEM file (maximum 256 KiB; only the first `CERTIFICATE` block is parsed). |
| `warn_days` | Both | No | `monitoring:certificates-warn-days` (`7`) | Per-check advance warning threshold in days (`0`..`3650`; `0` or omitted inherits `monitoring:certificates-warn-days`). |
| `skip_alerting` | Both | No | `false` | When `true`, displays the certificate in REST/UI snapshots without forwarding samples to the alerting engine. |

Example `$HOME/.config/systemmonitor/checks.json`:

```json
{
  "certificates": [
    {
      "name": "public-web",
      "source": "tls",
      "target": "monitor.example.com:443",
      "warn_days": 14,
      "timeout_sec": 5
    },
    {
      "name": "internal-gateway",
      "source": "tls",
      "target": "127.0.0.1:8443",
      "server_name": "monitor.example.com",
      "insecure_skip_verify": true
    },
    {
      "name": "nginx-fullchain",
      "source": "pem_file",
      "path": "/etc/letsencrypt/live/monitor.example.com/fullchain.pem",
      "warn_days": 7
    }
  ]
}
```

### Declarative host, network, and job-status checks (`checks.json`)

The same `$HOME/.config/systemmonitor/checks.json` file (or `monitoring:checks-file`, capped at 1 MiB) also drives the following optional sections. Validation is fail-closed (unknown fields, duplicate names, out-of-range values, and unsafe paths are rejected) and the file is reloaded live on `SIGHUP`, keeping the previously active checks when the new content fails to parse or validate. Every section is optional: an omitted or empty array leaves its module idle with zero errors. Each target emits its own sample under alert key `<module>:<name>` (`systemd_units:<unit>` and the single `ntp:kernel` key are the only naming exceptions) plus a module-level aggregate sample, and every entry accepts `skip_alerting` (`false` by default) to publish results in REST and the Web UI without forwarding them to the alerting worker.

- **`systemd_units`** (`monitoring:systemd-units-enabled`, default `yes`; `monitoring:systemd-units-interval-sec`, default `15`, range `1`..`3600`): Runs `systemctl is-active <unit>` without elevated privileges for every configured unit or timer; a target is healthy only when stdout equals `expected_state` (default `active`), while timeouts, empty output, or execution failures are reported as unhealthy with the diagnostic error.
- **`http_tls`** (`monitoring:http-tls-enabled`, default `yes`; `monitoring:http-tls-interval-sec`, default `30`, range `1`..`3600`): Sends a plain HTTP/1.1 `GET` or `HEAD` request over TCP/TLS without presenting client certificates and checks the returned `status_code` against `expected_status`, the optional `body_contains` substring, and (for `https` URLs) TLS certificate validity and `min_tls_expiry_days`; emits `latency_ms`, `status_code`, and (for `https`) `tls_days_remaining` metrics. `resolve_addr` dials an explicit `host:port` while preserving the URL host and TLS SNI, which enables live mTLS enforcement checks (for example expecting status `400` from a gateway that demands a client certificate), and `insecure_skip_verify` skips CA chain and hostname verification for private CAs while still checking expiration.
- **`dns`** (`monitoring:dns-enabled`, default `yes`; `monitoring:dns-interval-sec`, default `30`, range `1`..`3600`): Resolves `query` in `mode` `system` (default, through the system stub resolver), `udp`, or `tcp`, where the direct modes require `server` (`host` or `host:port`, default port `53`); healthy when the answers contain every `expected_ips` entry or, when none are configured, when at least one address is returned; emits `latency_ms` and `answer_count`.
- **`sockets`** (`monitoring:sockets-enabled`, default `yes`; `monitoring:sockets-interval-sec`, default `30`, range `1`..`3600`): Parses Linux `/proc/net/{tcp,tcp6,udp,udp6}` to require a listening or bound socket on `port` for `proto` `tcp` (default), `udp`, or `any`, optionally bound to the exact `bind_addr` or, with `loopback_only: true`, rejecting non-loopback binds on the same port; `forbidden: true` instead fails whenever anything listens on the port and must not set `bind_addr` or `loopback_only`. Emits no numeric metrics; the sample detail lists the matching or offending listener addresses.
- **`network`** (`monitoring:network-enabled`, default `yes`; `monitoring:network-interval-sec`, default `30`, range `1`..`3600`): `type: "interface"` checks that `interface` is operationally UP and, when `expected_ip` is set, that it holds that address; `type: "route"` verifies that the longest-prefix-match IPv4 route for `destination` (a plain IPv4 address) in `/proc/net/route` egresses through `expected_dev`. Emits no numeric metrics.
- **`sysctl`** (`monitoring:sysctl-enabled`, default `yes`; `monitoring:sysctl-interval-sec`, default `60`, range `1`..`3600`): Reads the runtime kernel parameter `key` (dot notation such as `net.ipv4.ip_forward`) under `/proc/sys` and requires every resolved value to equal `expected`; a single `*` segment (for example `net.ipv4.conf.*.rp_filter`) expands to every matching interface, and path traversal segments are rejected. `name` defaults to `key`.
- **`disk`** (`monitoring:disk-enabled`, default `yes`; `monitoring:disk-interval-sec`, default `60`, range `1`..`3600`): Queries the mount point at the absolute `path` through `statfs` and reports `used_percent`, `free_bytes`, and `total_bytes`; unhealthy when `used_percent > max_used_percent` (default `85` when neither threshold is set, range `0`..`100`) or `free_bytes < min_free_bytes`. `name` defaults to `path`.
- **`ntp`** (`monitoring:ntp-enabled`, default `yes`; `monitoring:ntp-interval-sec`, default `60`, range `1`..`3600`; alert key `ntp:kernel`): Reads the Linux kernel clock state through the read-only `adjtimex` syscall without an NTP daemon or privileges; unhealthy when the kernel reports `STA_UNSYNC` (clock unsynchronized) or the absolute offset exceeds `max_offset_ms` (default `500`, range `0`..`60000`); emits `synced`, `offset_ms`, and `max_error_ms`. The section is a single object, not an array, and the module stays idle when it is absent.
- **`files`** (`monitoring:files-enabled`, default `yes`; `monitoring:files-interval-sec`, default `60`, range `1`..`3600`): Evaluates unprivileged rules on the absolute `path`: `mode: "must_exist"` and `mode: "must_not_exist"` check presence, while `mode: "json_status"` reads up to 256 KiB of JSON and asserts `json_assertions` entries (dot-path `field` with `equals`, or numeric `min`/`max` bounds); `max_age_sec` applies a freshness window based on the file modification time or, for `json_status`, on the RFC3339 or Unix-seconds `timestamp_field`. Informational flags such as `/var/run/reboot-required` pair well with `skip_alerting: true`.

Section fields (every entry also accepts `skip_alerting`, Boolean, default `false`):

| Section | Field | Type | Required | Default | Validation |
| --- | --- | --- | --- | --- | --- |
| `systemd_units[]` | `unit` | String | Yes | — | Unit or timer name without a leading `-`, whitespace, `/`, or `\`; duplicates rejected. |
| `systemd_units[]` | `name` | String | No | `unit` | Display name; the alert key uses `unit`. |
| `systemd_units[]` | `expected_state` | String | No | `active` | Compared against trimmed lowercase `systemctl is-active` stdout. |
| `http_tls[]` | `name` | String | Yes | — | Unique within the section. |
| `http_tls[]` | `url` | String | Yes | — | Absolute `http` or `https` URL with host, optional port `1`..`65535`, no embedded credentials. |
| `http_tls[]` | `method` | String | No | `GET` | `GET` or `HEAD`. |
| `http_tls[]` | `resolve_addr` | String | No | — | `host:port` dialed instead of the URL address while preserving host and SNI. |
| `http_tls[]` | `expected_status` | Integer array | No | `[200]` | Each code within `100`..`599`. |
| `http_tls[]` | `body_contains` | String | No | — | Substring that must appear in the response body. |
| `http_tls[]` | `min_tls_expiry_days` | Integer | No | `0` (disabled) | `0`..`3650`; a value above `0` requires an `https` URL. |
| `http_tls[]` | `timeout_sec` | Integer | No | `5` | `1`..`60`. |
| `http_tls[]` | `insecure_skip_verify` | Boolean | No | `false` | Skip CA chain and hostname verification; expiration is still checked. |
| `dns[]` | `name` | String | Yes | — | Unique within the section. |
| `dns[]` | `query` | String | Yes | — | Non-empty hostname without whitespace. |
| `dns[]` | `mode` | String | No | `system` | `system`, `udp`, or `tcp`. |
| `dns[]` | `server` | String | `udp`/`tcp` only | port `53` | `host` or `host:port` for direct queries. |
| `dns[]` | `expected_ips` | String array | No | — | Valid IPv4/IPv6 addresses; when empty any non-empty answer passes. |
| `dns[]` | `timeout_sec` | Integer | No | `3` | `1`..`30`. |
| `sockets[]` | `name` | String | Yes | — | Unique within the section. |
| `sockets[]` | `proto` | String | No | `tcp` | `tcp`, `udp`, or `any`. |
| `sockets[]` | `port` | Integer | Yes | — | `1`..`65535`. |
| `sockets[]` | `bind_addr` | String | No | any address | Exact bind address; forbidden rules must not set it. |
| `sockets[]` | `loopback_only` | Boolean | No | `false` | Fail on non-loopback binds for the port; forbidden rules must not set it. |
| `sockets[]` | `forbidden` | Boolean | No | `false` | Fail whenever any listener exists on the port. |
| `network[]` | `name` | String | Yes | — | Unique within the section. |
| `network[]` | `type` | String | Yes | — | `interface` or `route`. |
| `network[]` | `interface` | String | `interface` only | — | Interface name without whitespace or `/`. |
| `network[]` | `expected_ip` | String | No | — | Address the interface must hold. |
| `network[]` | `destination` | String | `route` only | — | IPv4 address matched by longest prefix. |
| `network[]` | `expected_dev` | String | `route` only | — | Egress device name. |
| `sysctl[]` | `key` | String | Yes | — | Dot-separated with at least two segments, at most one `*` (never first or last), no `/`, `\`, or `..` segments. |
| `sysctl[]` | `name` | String | No | `key` | Unique within the section. |
| `sysctl[]` | `expected` | String | Yes | — | Non-empty value compared against every resolved parameter. |
| `disk[]` | `path` | String | Yes | — | Absolute mount-point path. |
| `disk[]` | `name` | String | No | `path` | Unique within the section. |
| `disk[]` | `max_used_percent` | Number | No | `85` when both thresholds are unset | `0`..`100`. |
| `disk[]` | `min_free_bytes` | Integer | No | `0` (disabled) | Minimum free bytes. |
| `ntp` | `max_offset_ms` | Number | No | `500` | `0`..`60000`. |
| `files[]` | `name` | String | Yes | — | Unique within the section. |
| `files[]` | `path` | String | Yes | — | Absolute file path. |
| `files[]` | `mode` | String | Yes | — | `must_exist`, `must_not_exist`, or `json_status`. |
| `files[]` | `max_age_sec` | Integer | No | `0` (disabled) | Non-negative freshness window. |
| `files[]` | `timestamp_field` | String | No | — | Dot-path JSON field (RFC3339 or Unix seconds) used for `json_status` freshness. |
| `files[]` | `json_assertions[].field` | String | Yes | — | Dot-path; empty or malformed paths are rejected. |
| `files[]` | `json_assertions[].equals` | Any | No | — | At least one of `equals`, `min`, or `max` is required per assertion. |
| `files[]` | `json_assertions[].min` / `.max` | Number | No | — | Numeric bounds; `min` must not exceed `max`. |

Example `$HOME/.config/systemmonitor/checks.json`:

```json
{
  "systemd_units": [{ "unit": "sshd.service" }, { "unit": "logrotate.timer" }],
  "http_tls": [
    { "name": "intranet-home", "url": "http://10.0.0.5/", "expected_status": [200, 302], "timeout_sec": 5 },
    { "name": "public-api", "url": "https://api.example.com/health", "min_tls_expiry_days": 21 },
    { "name": "mtls-gateway", "url": "https://gateway.internal/", "resolve_addr": "127.0.0.1:8443", "expected_status": [400] }
  ],
  "dns": [
    { "name": "resolver", "query": "example.com", "mode": "udp", "server": "10.0.0.53", "expected_ips": ["93.184.216.34"] },
    { "name": "system-resolver", "query": "api.example.com" }
  ],
  "sockets": [
    { "name": "ssh-loopback", "proto": "tcp", "port": 22, "loopback_only": true },
    { "name": "no-telnet", "proto": "tcp", "port": 23, "forbidden": true }
  ],
  "network": [
    { "name": "wan-up", "type": "interface", "interface": "enp1s0", "expected_ip": "192.168.1.10" },
    { "name": "default-route", "type": "route", "destination": "8.8.8.8", "expected_dev": "enp1s0" }
  ],
  "sysctl": [{ "key": "net.ipv4.ip_forward", "expected": "0" }, { "key": "net.ipv4.conf.*.rp_filter", "expected": "1" }],
  "disk": [{ "path": "/", "max_used_percent": 85 }, { "path": "/var/lib/systemmonitor", "max_used_percent": 90, "min_free_bytes": 1073741824 }],
  "ntp": { "max_offset_ms": 250 },
  "files": [
    { "name": "backup-flag", "path": "/var/lib/backup/last-success.json", "mode": "json_status", "max_age_sec": 90000, "timestamp_field": "finished_at", "json_assertions": [{ "field": "status", "equals": "ok" }] },
    { "name": "reboot-required", "path": "/var/run/reboot-required", "mode": "must_exist", "skip_alerting": true }
  ]
}
```

### Stateful alerting engine (`alerting` worker)

The `alerting` worker consumes monitoring samples and evaluates per-key alert lifecycles (`ok`, `pending`, `firing`) with anti-flood protection:

- **Enter and exit hysteresis**: Requires `alerting:fail-threshold` (default `3`) consecutive unhealthy samples before transitioning an alert to `firing`, and `alerting:recovery-threshold` (default `2`) consecutive healthy samples before resolving a firing alert back to `ok` (transient failures in `pending` clear silently without sending a notification).
- **Steady-state deduplication and cooldown**: Already-firing alerts do not re-notify on every poll; `alerting:cooldown-sec` (default `300`, `0` disables) enforces a minimum delay between repeated `firing` notifications for the same alert key.
- **Certificate warning and expired escalation**: Each certificate check (unless `skip_alerting: true`) evaluates under key `certificates:<name>`. When remaining validity enters the configured warning window (`warn_days` per check or `monitoring:certificates-warn-days`, default `7` days), `expiring` samples trigger a `firing` alert once `alerting:fail-threshold` consecutive unhealthy checks occur. If an already-firing `expiring` certificate later crosses its `NotAfter` expiration timestamp (`expired`), the alerting engine immediately emits a distinct escalated `firing` alert on the first `expired` transition — bypassing any active `expiring` cooldown (while still respecting `alerting:max-notifications-per-hour`) and tagging Web Push notifications with `systemmonitor:certificates:<name>:expired` so the expired escalation is delivered separately from the earlier pre-expiry warning. Renewing the certificate restores `valid` samples and emits a `RESOLVED` notification after `alerting:recovery-threshold` consecutive healthy checks.
- **Optional ongoing reminders**: When `alerting:repeat-interval-sec` is greater than `0` (default `3600`), the worker emits periodic `repeat` (`ONGOING`) reminders while an alert stays firing; setting it to `0` disables repeat reminders.
- **Global hourly rate limit**: Enforces a sliding one-hour cap of `alerting:max-notifications-per-hour` (default `20`) across all alert keys and records every delivery outcome (`sent`, `skipped`, `suppressed`, `failed`) in a bounded recent-events ring buffer.

### Parallel Pushover and Web Push notification delivery

Outbound alert delivery is executed exclusively by the `alerting` worker (the `monitoring` worker never sends notifications), dispatching **Pushover** and **Web Push** channels in parallel with per-channel fault isolation so an error on one channel does not block the other:

- **Pushover (`https://api.pushover.net/1/messages.json`)**: Configure `alerting:pushover-token` (application API token) and `alerting:pushover-user` (user or group key) to enable outbound Pushover delivery, and set `alerting:pushover-priority` between `-2` (lowest) and `2` (emergency, default `0`; emergency priority `2` automatically sends `retry=60` and `expire=1800` as required by the Pushover API).
- **Background Web Push (RFC 8291/8292)**: Enabled by default (`alerting:web-push-enabled=yes`) using pure Go standard-library `aes128gcm` payload encryption and ES256 VAPID signing with contact URI `alerting:web-push-subject` (default `mailto:systemmonitor@localhost`, must start with `mailto:` or `https://`). On startup the service loads or auto-generates a P-256 VAPID keypair and stores keys and deduplicated browser subscriptions atomically with `0600` file permissions (`0700` directory) in `alerting:web-push-state-file` (default `$HOME/.local/state/systemmonitor/webpush.json`). Expired subscriptions returning HTTP `404` or `410` are automatically pruned.
- **Browser TLS and iOS standalone notes**: Desktop browsers allow Web Push on `https://` origins and `http://localhost` / `http://127.0.0.1`; remote devices require serving the dashboard behind HTTPS (e.g., via a TLS reverse proxy), and iPhone/iPad additionally require adding the HTTPS dashboard to the Home Screen and launching the installed standalone PWA (iOS/iPadOS 16.4+). When neither Pushover credentials nor active Web Push subscriptions are configured, alert evaluation stays active and events are recorded as `skipped`.
- **Service lifecycle notifications (`startup`, `reload`, `shutdown`, `update`)**: In addition to monitoring alerts, the `alerting` worker dispatches non-secret service lifecycle events on startup, successful `SIGHUP` reload, graceful `SIGTERM`/`SIGINT` shutdown, and completed automatic self-update (`update`, containing program name, previous version, new version, PID, and exit code `75`). Lifecycle notifications honor `alerting:enabled`, bypass hysteresis, cooldown, hourly rate caps, and active `alerts` table entries, clamp Pushover priority to `<= 0` (never triggering emergency priority `2`), send Web Push with `normal` urgency and distinct per-event tags (`systemmonitor:service:lifecycle:<event>`, including `systemmonitor:service:lifecycle:update`), record entries in `recent_events`, and trigger deduplicated foreground browser fallback notifications in the open Web UI when background Web Push is not subscribed and browser Notification permission is granted.
- **Dashboard test notification (`Send Test Notification` button, `POST /api/v1/push/test`)**: A subscribed dashboard browser can trigger one server-generated test notification that is delivered through the same parallel channels as alerts: to every registered Web Push subscription (payload titled `System Monitor test notification`, tag `systemmonitor:test`) and to the Pushover account whenever both `alerting:pushover-token` and `alerting:pushover-user` are configured, independently of `alerting:enabled` and with the Pushover priority clamped to `<= 0` (never emergency `2`). Only a registered browser can trigger it (the request must carry its own stored subscription `endpoint`), subscriptions rejected with HTTP `404`/`410` are pruned automatically, and the test never touches alert history, `notifications_last_hour`, hysteresis state, or monitoring snapshots; the response distinguishes per-channel acceptance, partial failure, total failure (HTTP `502`), a disabled Web Push service (`409`), and a missing (`404`) or expired (`410`) requesting subscription, never exposing credentials, subscription data, or raw provider responses.
- **Credential and key privacy**: Pushover secrets (`alerting:pushover-token`, `alerting:pushover-user`) and Web Push secrets (VAPID private key and subscription `p256dh`/`auth` keys) are never exposed in REST API payloads (only `pushover_configured`, `web_push_enabled`, `web_push_subscribers`, and the public VAPID key are exposed), embedded Web UI views, or logs and error diagnostics (any secret values in transport/API errors are scrubbed to `[REDACTED]`).

## Configuration

### Configuration file

The global configuration lives at `$HOME/.config/systemmonitor/config.json`. The first configuration command creates an empty JSON object. Only overrides are stored. Setting a default or unsetting a value removes the override. Updates are validated and saved atomically. No project-local configuration layer exists.

### Configuration schema

| Section | Parameter | Type | Allowed values | Default | Description |
| --- | --- | --- | --- | --- | --- |
| `version_check` | `disable-version-check` | Selection | `no`, `yes` | `no` | Disable the automatic online version check executed before argument parsing; `--ver` and `--version` stay active. |
| `service` | `pid-file` | String | Any path (empty for auto) | `""` | PID file path; empty uses `$XDG_RUNTIME_DIR/systemmonitor.pid` or `$HOME/.local/state/systemmonitor/systemmonitor.pid`. |
| `service` | `syslog-enabled` | Selection | `yes`, `no` | `yes` | Send service lifecycle and error logs to Linux syslog (falls back to stderr when unavailable). |
| `service` | `syslog-tag` | String | Any string | `"systemmonitor"` | Syslog identifier tag emitted with service log messages. |
| `service` | `syslog-facility` | Selection | `daemon`, `user`, `local0`..`local7` | `daemon` | Syslog facility used when syslog logging is enabled. |
| `service` | `shutdown-timeout-sec` | Integer | `1`..`300` | `15` | Graceful shutdown timeout in seconds for stopping supervised workers. |
| `http_server` | `host` | String | Non-empty host/IP | `"127.0.0.1"` | Bind address for the shared HTTP and REST TCP/IP entry point. |
| `http_server` | `port` | Integer | `1024`..`65535` | `8080` | TCP port for the shared HTTP and REST TCP/IP entry point. |
| `rest_server` | `cors-origin` | String | Any origin (empty for auto) | `""` | Allowed CORS origin for REST API responses; empty resolves to `http://<bound-addr>`. |
| `monitoring` | `poll-interval-sec` | Integer | `1`..`3600` | `15` | Polling interval in seconds between monitoring probe cycles. |
| `monitoring` | `systemctl-enabled` | Selection | `yes`, `no` | `yes` | Enable the `systemctl is-system-running` system-state monitoring module. |
| `monitoring` | `resources-enabled` | Selection | `yes`, `no` | `yes` | Enable the CPU and memory load monitoring module storing historical metrics in the monitoring database. |
| `monitoring` | `resources-interval-sec` | Integer | `1`..`3600` | `10` | Sampling interval in seconds for the CPU and memory load monitoring module. |
| `monitoring` | `checks-file` | String | Any path (empty for auto) | `""` | Declarative monitoring checks JSON file path; empty uses `$HOME/.config/systemmonitor/checks.json`. |
| `monitoring` | `systemd-units-enabled` | Selection | `yes`, `no` | `yes` | Enable the `systemd_units` module checking configured systemd units and timers via `systemctl is-active`. |
| `monitoring` | `systemd-units-interval-sec` | Integer | `1`..`3600` | `15` | Polling interval in seconds for the `systemd_units` monitoring module. |
| `monitoring` | `http-tls-enabled` | Selection | `yes`, `no` | `yes` | Enable the `http_tls` module probing configured HTTP/HTTPS endpoints and TLS certificate expiration. |
| `monitoring` | `http-tls-interval-sec` | Integer | `1`..`3600` | `30` | Polling interval in seconds for the `http_tls` monitoring module. |
| `monitoring` | `dns-enabled` | Selection | `yes`, `no` | `yes` | Enable the `dns` module executing live system-stub and direct UDP/TCP DNS resolution probes. |
| `monitoring` | `dns-interval-sec` | Integer | `1`..`3600` | `30` | Polling interval in seconds for the `dns` monitoring module. |
| `monitoring` | `sockets-enabled` | Selection | `yes`, `no` | `yes` | Enable the `sockets` module verifying required, loopback-only, and forbidden TCP/UDP listeners from `/proc/net`. |
| `monitoring` | `sockets-interval-sec` | Integer | `1`..`3600` | `30` | Polling interval in seconds for the `sockets` monitoring module. |
| `monitoring` | `network-enabled` | Selection | `yes`, `no` | `yes` | Enable the `network` module verifying interface states, IP addresses, and IPv4 egress routes from `/proc/net/route`. |
| `monitoring` | `network-interval-sec` | Integer | `1`..`3600` | `30` | Polling interval in seconds for the `network` monitoring module. |
| `monitoring` | `sysctl-enabled` | Selection | `yes`, `no` | `yes` | Enable the `sysctl` module checking runtime Linux kernel parameters under `/proc/sys`. |
| `monitoring` | `sysctl-interval-sec` | Integer | `1`..`3600` | `60` | Polling interval in seconds for the `sysctl` monitoring module. |
| `monitoring` | `disk-enabled` | Selection | `yes`, `no` | `yes` | Enable the `disk` module checking filesystem mount-point utilization thresholds via `statfs`. |
| `monitoring` | `disk-interval-sec` | Integer | `1`..`3600` | `60` | Polling interval in seconds for the `disk` monitoring module. |
| `monitoring` | `ntp-enabled` | Selection | `yes`, `no` | `yes` | Enable the `ntp` module verifying Linux kernel clock synchronization via read-only `adjtimex`. |
| `monitoring` | `ntp-interval-sec` | Integer | `1`..`3600` | `60` | Polling interval in seconds for the `ntp` monitoring module. |
| `monitoring` | `files-enabled` | Selection | `yes`, `no` | `yes` | Enable the `files` module checking file existence, freshness, and exported JSON status assertions. |
| `monitoring` | `files-interval-sec` | Integer | `1`..`3600` | `60` | Polling interval in seconds for the `files` monitoring module. |
| `monitoring` | `certificates-enabled` | Selection | `yes`, `no` | `yes` | Enable the `certificates` module checking TLS endpoints and PEM files for X.509 certificate expiration. |
| `monitoring` | `certificates-interval-sec` | Integer | `1`..`3600` | `300` | Polling interval in seconds for the `certificates` monitoring module. |
| `monitoring` | `certificates-warn-days` | Integer | `1`..`3650` | `7` | Default days before X.509 certificate expiration to trigger `expiring` alerts. |
| `alerting` | `enabled` | Selection | `yes`, `no` | `yes` | Enable alert state evaluation and notification dispatch in the alerting worker. |
| `alerting` | `fail-threshold` | Integer | `1`..`100` | `3` | Consecutive unhealthy samples required before transitioning an alert to firing. |
| `alerting` | `recovery-threshold` | Integer | `1`..`100` | `2` | Consecutive healthy samples required before resolving a firing alert. |
| `alerting` | `cooldown-sec` | Integer | `0`..`86400` | `300` | Minimum seconds between repeated firing notifications for the same alert key. |
| `alerting` | `repeat-interval-sec` | Integer | `0`..`86400` | `3600` | Interval in seconds for ongoing firing reminders; `0` disables repeat notifications. |
| `alerting` | `max-notifications-per-hour` | Integer | `1`..`1000` | `20` | Global sliding-window cap on notifications sent per hour across all alert keys. |
| `alerting` | `pushover-token` | String | Any string (empty disables delivery) | `""` | Pushover application API token; empty disables outbound Pushover delivery (never exposed in REST, Web UI, or logs). |
| `alerting` | `pushover-user` | String | Any string (empty disables delivery) | `""` | Pushover user or group key; empty disables outbound Pushover delivery (never exposed in REST, Web UI, or logs). |
| `alerting` | `pushover-priority` | Integer | `-2`..`2` | `0` | Pushover message priority (`-2` lowest to `2` emergency, which automatically adds `retry=60` and `expire=1800`). |
| `alerting` | `web-push-enabled` | Selection | `yes`, `no` | `yes` | Enable background Web Push notifications delivered in parallel with Pushover. |
| `alerting` | `web-push-subject` | String | `mailto:` or `https://` URI | `"mailto:systemmonitor@localhost"` | VAPID contact URI (`mailto:` or `https://`) included in RFC 8292 Web Push JWT claims. |
| `alerting` | `web-push-state-file` | String | Any path (empty for auto) | `""` | Web Push VAPID key and subscription state file; empty uses `$HOME/.local/state/systemmonitor/webpush.json`. |
| `database` | `path` | String | Any path (empty for auto) | `""` | Monitoring database file path; empty uses `$HOME/.local/state/systemmonitor/monitoring.db.gz`. |
| `database` | `save-interval-sec` | Integer | `1`..`86400` | `60` | Periodic interval in seconds for flushing dirty in-memory database changes to disk. |
| `database` | `retention-days` | Integer | `1`..`3650` | `30` | Maximum age in days before monitoring database records are automatically purged. |
| `auto_update` | `enabled` | Selection | `yes`, `no` | `yes` | Enable automatic periodic self-updates in service mode (`--serve`). |
| `auto_update` | `check-interval-sec` | Integer | `60`..`86400` | `300` | Interval in seconds between automatic update checks in service mode. |

### Configuration commands

Configuration paths are case-sensitive, colon-separated canonical tokens (`Section`, `Section:Parameter`) across eight sections: `version_check`, `service`, `http_server`, `rest_server`, `monitoring`, `alerting`, `database`, and `auto_update`.

| Command | Behavior |
| --- | --- |
| `--get <Path>` | Prints the resolved value as one valid JSON document on stdout. |
| `--set <Path> <Value>` | Parses `Value` into the schema type, validates, and persists atomically. |
| `--unset <Path>` | Restores the targeted parameter or section to its schema default. |
| `--print [Path]` | Renders current values as a box-drawing tree with `[Path: <canonical path>]` section headings. |
| `--info [Path]` | Renders per-parameter type, constraints, description, default, and shell-valid `--set` / `--unset` examples. |
| `--print-raw` | Writes the exact bytes of the configuration JSON file to stdout. |

Examples:

```bash
systemmonitor --print
systemmonitor --info
systemmonitor --print-raw

# Read, change, and restore the automatic version-check switch.
systemmonitor --get version_check:disable-version-check
systemmonitor --set version_check:disable-version-check yes
systemmonitor --unset version_check:disable-version-check

# Customize the shared listening port, monitoring, Pushover, Web Push, and auto-update settings, then reload live via SIGHUP.
systemmonitor --set http_server:port 8090
systemmonitor --set service:syslog-facility local0
systemmonitor --set monitoring:poll-interval-sec 10
systemmonitor --set monitoring:certificates-enabled yes
systemmonitor --set monitoring:certificates-interval-sec 300
systemmonitor --set monitoring:certificates-warn-days 14
systemmonitor --set alerting:pushover-token "<your-app-token>"
systemmonitor --set alerting:pushover-user "<your-user-key>"
systemmonitor --set alerting:pushover-priority 1
systemmonitor --set alerting:web-push-enabled yes
systemmonitor --set alerting:web-push-subject "mailto:ops@example.com"
systemmonitor --set auto_update:check-interval-sec 600
systemmonitor --set auto_update:enabled yes
systemctl --user reload systemmonitor.service
```

On any configuration failure the tool exits with code `1`, prints a diagnostic on stderr, and emits nothing on stdout.

### Notification colors (hardcoded)

Notification colors are not configurable. All colors live in one embedded internal JSON document in `src/cli/colors.json`:

- `notifications` assigns the new-version color `bright_green` (ANSI SGR 92) and the error color `bright_red` (ANSI SGR 91).
- `palette` maps every color token to its ANSI SGR prefix: `bright_green` (92), `bright_red` (91), `bright_yellow` (93), `bright_blue` (94), `bright_magenta` (95), `bright_cyan` (96), `bright_white` (97).

Both colors drive the version-check notifications; no CLI option, configuration parameter, or environment variable can alter them. Likewise the version-check endpoint, timeout, and idle-delays are hardcoded and are not part of the configuration schema.

# Documentation
TODO: Complete this section with all information that cannot be placed in the other sections due to requirement incompatibilities (e.g., architectural notes, design, etc.). Information must be well-organized into logical sub-sections (H2, H3), in the most appropriate order and following documentation best practices.

## Supervised four-thread service architecture

When started with `--serve`, the main process binds a single shared TCP/IP entry point (`http_server:host:port`) that accepts incoming traffic and dispatches non-`/api` routes to the separate `http-server` worker thread and `/api` / `/api/*` routes to the separate `rest-server` worker thread over internal channels (with isolated panic recovery and HTTP `503 Service Unavailable` responses when a target worker is unavailable). Four canonical worker goroutines are supervised in deterministic order and exposed through `GET /api/v1/threads` and `GET /api/v1/status`:

| Worker ID | Status | Role |
| --- | --- | --- |
| `http-server` | Implemented (`running`) | Consumes non-`/api` requests dispatched over an internal channel from the shared `http_server:host:port` listener and serves the embedded responsive PWA (`/`, `/index.html`, `/style.css`, `/app.js`, `/manifest.webmanifest`, `/sw.js`, `/favicon.ico`, `/apple-touch-icon*.png`, `/icons/*`) and runtime configuration (`/config.json`). |
| `rest-server` | Implemented (`running`) | Consumes `/api` and `/api/*` requests dispatched over an internal channel from the shared `http_server:host:port` listener and serves `/api/v1/health`, `/api/v1/status`, `/api/v1/threads`, `/api/v1/system`, `/api/v1/monitoring`, `/api/v1/monitoring/history`, `/api/v1/alerts`, and `/api/v1/push/{config,subscribe,unsubscribe,test}` with CORS and live Linux procfs, monitoring, and alerting snapshots, including the per-target `checks` arrays of every declarative module (`systemd_units`, `http_tls`, `dns`, `sockets`, `network`, `sysctl`, `disk`, `ntp`, `files`, `certificates`) in `/api/v1/monitoring` and `/api/v1/status`. |
| `monitoring` | Implemented (`running`) | Runs the modular periodic monitoring registry (`systemctl`, `resources`, `certificates`, and the declarative `checks.json` modules `systemd_units`, `http_tls`, `dns`, `sockets`, `network`, `sysctl`, `disk`, `ntp`, and `files`), stores CPU/memory history in the monitoring database, maintains mutex-protected probe snapshots, and publishes samples non-blockingly over a bounded internal channel to `alerting`. |
| `alerting` | Implemented (`running`) | Consumes monitoring samples and service lifecycle requests (`startup`, `reload`, `shutdown`, `update`), evaluates per-key hysteresis and anti-flood rules, records recent events, and delivers Pushover and RFC 8291/8292 Web Push notifications in parallel without exposing secrets. |

Each worker tracks its lifecycle state (`stopped`, `starting`, `running`, `standby`, `restarting`, `stopping`, `error`), restart count, timestamps, and last error, and participates uniformly in `SIGHUP` live reloads, `SIGUSR1` soft restarts, `SIGTERM`/`SIGINT`/`SIGUSR2` shutdowns, and post-update restarts (exit status `75`). Alongside these four canonical workers, the supervisor also manages internal background loops for periodic monitoring database persistence and automatic service self-update checks (`auto_update:*`) without altering the four-worker roster exposed by `GET /api/v1/threads`.

## Automatic version check

On every CLI invocation except `--serve`, the tool runs an online new-version check **before** argument parsing. The check is throttled by an idle-time cache:

- Cache file: `$HOME/.cache/systemmonitor/check_version_idle-time.json`.
- The HTTPS request to `https://proxy.golang.org/<escaped-module>/@latest` runs only when the cache file is absent or the cached idle-time has elapsed (2-second timeout).
- A successful check refreshes the cache with a 3600-second idle-delay; a failed check (HTTP 429, 503, timeout, network error) reports a bright red error note and backs off with an 86400-second idle-delay.
- Setting `version_check:disable-version-check` to `yes` skips the automatic check entirely (no request, no cache write); an absent or malformed configuration file keeps the check enabled.
- `--ver` and `--version` bypass the gate and always query both sources (the Go module proxy and `https://api.github.com/repos/Ogekuri/Linux-System-Monitor/releases/latest`), regardless of the switch.

## Repository tooling scripts

- `scripts/systemctl_install.sh` installs, enables, and starts the `systemmonitor.service` `systemd --user` unit (with optional `--binary <path>`).
- `scripts/systemctl_uninstall.sh` idempotently stops, disables, and removes `systemmonitor.service` while preserving user configuration and Go binaries.
- `scripts/clean.sh` removes generated target directories and coverage files while preserving the tracked release files in `dist/`.
- `scripts/build.sh` cleans first, then produces a host binary bundle, a source archive and `SHA256SUMS` under `dist/`.
- `scripts/pre-release-check.sh` verifies source, shell scripts, tests and a temporary build, then compares the repository status with its initial state.

## Release automation

Create canonical tags such as `v0.1.3` **only on master** and match the `Version` constant in `src/cli/core.go`. Public Go proxies can discover tags independently of GitHub Actions, so a stable tag on another branch could also be selected by `@latest`. Keep development builds on the untagged `develop` branch.

The [release workflow](.github/workflows/release-golang.yml) checks the version, runs `scripts/build.sh` on the tagged commit and attaches all three assets to the GitHub release. When the commit belongs to master, it requests indexing through `GOPROXY=https://proxy.golang.org go list -m "$module@$GITHUB_REF_NAME"`. A new module must be publicly accessible before installation through the proxy.

## Development and testing

```bash
go vet ./...
go test ./...
./scripts/pre-release-check.sh
```

Tests use isolated configuration directories, simulated version responses and temporary copies of the repository.

For a package-aware static analysis pass, run `staticcheck ./...` at the module root. The default Go checker in `cli-usereq` 0.82.0 analyzes one file at a time and may report undefined symbols from sibling files when Staticcheck is on PATH.

# License
TODO: Review all information regarding the application's usage license.

This project is licensed under the **GNU General Public License v3.0 only** (SPDX identifier `GPL-3.0-only`). The full license text is available in the [`LICENSE`](LICENSE) file.

Copyright (c) Francesco Rolando.

# Acknowledgments
TODO: Complete with acknowledgments to the authors of the projects/programs from which the application was derived and/or drew inspiration.

- [Go](https://go.dev/) and [uniseg](https://github.com/rivo/uniseg) provide the toolchain and Unicode display-width calculations.

- **[PI-useReq](https://github.com/Ogekuri/PI-useReq)** — the requirement-driven agentic workflow used to specify, implement, and document this repository.
- **[Shields.io](https://shields.io)** — for the README badges.
