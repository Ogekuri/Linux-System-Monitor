# systemmonitor Requirements

## 1. Introduction

### 1.1 Document Rules
This document MUST follow these authoring rules (LLM-first, normative SRS):
- This document MUST be written and maintained in English.
- Use RFC 2119 keywords exclusively (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY). Do not use "shall".
- In requirements sections, every bullet MUST be a requirement and MUST start with a unique, stable Requirement ID (e.g., **REQ-001**).
- Requirement IDs MUST be stable: never renumber, reuse, or repurpose an ID. Only the dedicated reorganization workflow may renumber and it MUST emit an old→new ID mapping.
- Requirement ID prefixes MUST be consistent; the prefixes PRJ (project functions), CTN (project constraints), DES (design/implementation mandates), REQ (functional behaviors), and TST (verification requirements) are defined here before first use.
- Each requirement MUST be atomic, single-sentence, and testable; target <= 35 words per requirement; split any compound behavior into separate IDs.
- Write for other LLM Agents and automated parsers (high semantic density; no filler).
- On every change to this document:
  - Keep the first line as a level-1 title beginning with `# `.
  - Do NOT add YAML front matter or in-document revision history; use git history / CHANGELOG.md for change tracking.

### 1.2 Project Scope
The Go module `github.com/Ogekuri/Linux-System-Monitor` provides two commands with the same English interface. Stable installation uses the public Go module proxy and release tags on `master`. Development installation resolves `develop` directly from GitHub.

The CLI checks for updates before dispatch, except when disabled or throttled. Explicit version reports query both the proxy and GitHub. The configuration commands use `$HOME/.config/systemmonitor/config.json`. Both commands share the implementation in `src/cli`.

Keyword substitution mapping (skeleton initialization):

| Keyword | Resolved value |
| --- | --- |
| `%AUTHOR%` | Francesco Rolando |
| `%DESCRIPTION%` | System Monitor for Linux |
| `%PROGRAM%` | systemmonitor |
| `%SHORTNAME%` | sysmon |
| `%SRCDIR%` | src/cli |
| `%OWNER%` | Ogekuri |
| `%REPOSITORY%` | Ogekuri/Linux-System-Monitor |

Assumptions (non-normative; reversible interpretations of unspecified details):
- A-01: The literal `(x.y.z)` in the help usage line is a runtime placeholder for the current installed version; all remaining help text is printed verbatim.
- A-02: The six configuration commands are documented in the help screen under a `Configuration Commands:` section; the former `Commands:` section ending with the literal `...` line is removed.
- A-03: Cache JSON key names are unspecified; the implementation MUST choose stable descriptive keys (e.g., `last_check_epoch`, `last_check_human`, `idle_time_epoch`, `idle_time_human`) and use them consistently.
- A-04: A successful check with no newer release prints no notification and refreshes the cache with the standard 3600-second idle-delay.
- A-05: On a failed check, the cache last-check timestamp records the failed attempt time and idle-time equals attempt time plus 86400 seconds.
- A-06: After the automatic version check, execution always continues with normal argument parsing, regardless of the check outcome.
- A-07: Version-check messages use English wording, preserving the user-request semantics "version available" versus "installed version".
- A-08: The CLI uses the standard Go HTTP client synchronously.
- A-09: Linux detection uses `runtime.GOOS`.
- A-10: Go tests use isolated homes, injected HTTP responses and temporary repositories.
- A-11: The binary target names equal `%PROGRAM%` (`systemmonitor`, long name) and `%SHORTNAME%` (`sysmon`, short name); both deploy the identical CLI dispatch, and the help usage line keeps the `%PROGRAM%` name verbatim.
- A-12: Both command packages call the shared dispatcher.
- A-13: The release workflow pins Ubuntu 24.04.
- A-16: Forced installation uses a fresh temporary module cache and rebuilds all packages.
- A-17: Local execution uses `go run`.
- A-18: HTTPS requests identify the program and version.
- A-19: Version report labels retain the 18-character column width.
- A-20: Each release contains a host bundle, a source archive and SHA256SUMS.
- A-21: The host platform is the pair GOOS-GOARCH.
- A-22: The GitHub Actions artifact exchanging `dist/` between workflow jobs is named `dist`; `actions/upload-artifact@v5` and `actions/download-artifact@v6` declare a Node24 runtime.
- A-23: The `--ver` and `--version` report is a plain aligned text listing without borders or header row; the table style mandates (DES-053 to DES-056) do not apply to it.

## 2. Project Requirements

### 2.1 Project Functions
- **PRJ-001**: MUST provide a Go CLI installable through the public module proxy from tagged master releases and directly from GitHub at develop.
- **PRJ-002**: MUST support local execution of the CLI through the launcher script `scripts/systemmonitor.sh`.
- **PRJ-003**: MUST provide text-based management commands `--help`, `--ver`, `--version`, `--upgrade`, and `--uninstall`, implemented independently from the core application logic.
- **PRJ-004**: MUST provide an automatic online new-version check that runs before CLI argument parsing and is throttled by an idle-time cache.
- **PRJ-005**: MUST provide a text-only English CLI interface while exposing an embedded HTTP web interface and REST API exclusively in service mode (`--serve`).
- **PRJ-006**: MUST provide configuration CLI commands `--get`, `--set`, `--unset`, `--print`, `--info`, and `--print-raw`, implemented additively without altering existing commands.
- **PRJ-007**: MUST provide `scripts/build.sh`, an executable Bash script generating the complete pre-built distribution package with the project's native build tooling into `dist/`.
- **PRJ-008**: MUST provide `scripts/pre-release-check.sh`, an executable Bash script performing the full release-readiness verification and leaving no generated artifacts in the repository.
- **PRJ-009**: MUST provide `scripts/clean.sh`, an executable Bash script removing every repository-internal execution-generated temporary artifact while preserving tracked content and untracked user files.
- **PRJ-010**: MUST provide a systemd user service mode (`--serve`) orchestrating four supervised threads for HTTP UI, REST API, monitoring, and alerting.
- **PRJ-011**: MUST provide executable Bash scripts `scripts/systemctl_install.sh` and `scripts/systemctl_uninstall.sh` to install, enable, start, disable, and remove the `systemmonitor.service` user unit.
- **PRJ-012**: MUST expose a local REST API reporting service status, managed thread states, current time, and Linux CPU, memory, and swap metrics.
- **PRJ-013**: MUST expose a responsive embedded JavaScript PWA over HTTP with light and dark themes, iOS Home Screen icons, and Web Push notification controls.
- **PRJ-014**: MUST provide a modular monitoring framework inside the supervised `monitoring` worker with a pluggable `systemctl` system-state monitoring module.
- **PRJ-015**: MUST provide an alerting engine inside the supervised `alerting` worker with hysteresis, anti-flood controls, and parallel Pushover and Web Push notification delivery.
- **PRJ-016**: MUST provide an in-memory monitoring time-series database with periodic configurable disk persistence, boot reload, and automatic retention purging.
- **PRJ-017**: MUST provide a pluggable CPU, memory, and swap monitoring module inside `THR:main#monitoring` capturing periodic samples with configurable cadence and storing historical time-series values.
- **PRJ-018**: MUST expose historical CPU, memory, and swap utilization over REST with time-bucket aggregation and render an interactive, hover-inspectable, zoomable histogram with selectable time windows in the embedded Web UI.
- **PRJ-019**: MUST send service lifecycle notifications on startup, configuration reload, and graceful shutdown through the configured Pushover and Web Push alerting channels.
- **PRJ-020**: MUST provide automatic periodic self-update in Linux service mode (`--serve`), replacing `systemmonitor` and `sysmon` atomically, emitting an update notification, and triggering a systemd restart.
- **PRJ-021**: MUST provide a multi-target declarative monitoring framework with pluggable unprivileged `systemd_units`, `http_tls`, and `dns` modules driven by an optional checks file and surfaced in REST and Web UI.
- **PRJ-022**: MUST provide unprivileged real-time `sockets`, `network`, `sysctl`, and `disk` monitoring modules built on the declarative multi-target framework for Linux host and network health verification.
- **PRJ-023**: MUST provide unprivileged `ntp` kernel clock synchronization and declarative `files` status/JSON monitoring modules for operational readiness and decoupled job-status observability.
- **PRJ-024**: MUST provide an unprivileged `certificates` monitoring module inspecting `tls` and `pem_file` X.509 certificates with configurable warning thresholds, distinct expiring/expired alerting, and a conditional dashboard card when configured.

### 2.2 Project Constraints
- **CTN-001**: MUST ship a complete Go module template with sources, tests, documentation and tooling.
- **CTN-002**: MUST use the resolved template identities in module metadata, Go sources, scripts, tests and documentation.
- **CTN-003**: MUST name the launcher `scripts/systemmonitor.sh`.
- **CTN-004**: MUST place the short command under `cmd/sysmon`.
- **CTN-005**: MUST keep shared CLI code under `src/cli` and modular service, system-metrics, and web packages under `src/`.
- **CTN-006**: MUST hardcode the version-check HTTPS timeout to 2 seconds.
- **CTN-007**: MUST hardcode the standard idle-delay to 3600 seconds and the failure backoff idle-delay to 86400 seconds.
- **CTN-008**: MUST NOT expose configuration surfaces (CLI options or files) altering endpoint, timeout, or idle-delay values; the cache directory MUST derive from `$HOME`.
- **CTN-009**: MUST execute upgrade and uninstall side effects only on Linux using Go installation conventions.
- **CTN-010**: MUST NOT set `FORCE_JAVASCRIPT_ACTIONS_TO_NODE24` or `ACTIONS_ALLOW_USE_UNSECURE_NODE_VERSION` in `.github/workflows/release-golang.yml`.
- **CTN-011**: MUST NOT execute destructive git commands (`git clean -fdx`, `git reset --hard`) inside `scripts/build.sh`, `scripts/clean.sh`, or `scripts/pre-release-check.sh`.
- **CTN-012**: MUST diagnose missing `go` and exit nonzero before launcher delegation.
- **CTN-013**: MUST delegate through `go run -mod=readonly ./cmd/systemmonitor` with the original arguments.
- **CTN-014**: MUST implement service supervision, signal handling, PID locking, syslog integration, Linux `/proc` metrics, HTTP server, and REST API using only Go standard library packages without adding third-party dependencies.
- **CTN-015**: MUST NOT execute destructive git commands (`git clean -fdx`, `git reset --hard`) inside `scripts/systemctl_install.sh` or `scripts/systemctl_uninstall.sh`.
- **CTN-016**: MUST NOT require external network or CDN resources to load or operate the embedded HTTP web application.
- **CTN-017**: MUST bind the single shared TCP/IP entry-point listener to `127.0.0.1` by default for safe local-only operation.
- **CTN-018**: MUST implement the monitoring framework, `systemctl` module, alerting engine, Pushover client, and Web Push stack using only Go standard library packages without third-party dependencies.
- **CTN-019**: MUST enforce strict separation forbidding `src/monitoring/` from importing `src/alerting/` or sending Pushover notifications directly.
- **CTN-020**: MUST NOT expose `pushover-token`, `pushover-user`, VAPID private keys, or Web Push subscription `auth` and `p256dh` secrets in REST responses, `/config.json`, assets, or logs.
- **CTN-021**: MUST hardcode the production Pushover API URL to `https://api.pushover.net/1/messages.json` without exposing a user configuration parameter, while allowing test-only Go option injection.
- **CTN-022**: MUST implement the in-memory monitoring database and its compressed disk persistence using only Go standard library packages without third-party dependencies.
- **CTN-023**: MUST implement the automatic service self-updater using only Go standard library packages without adding third-party dependencies or altering `version_check` constraints (`CTN-006`..`CTN-008`).
- **CTN-024**: MUST implement the multi-target monitoring framework, declarative checks loader, and `systemd_units`, `http_tls`, and `dns` modules using only Go standard library packages without root privileges or client private keys.
- **CTN-025**: MUST implement `sockets`, `network`, `sysctl`, and `disk` modules using only Go standard library packages reading Linux procfs, net interfaces, and statfs without root privileges or `net/http` imports.
- **CTN-026**: MUST implement `ntp` and `files` modules using only Go standard library packages via read-only `syscall.Adjtimex` and unprivileged file reads without violating `NoNewPrivileges=true` (`DES-117`) or `CTN-019`.
- **CTN-027**: MUST implement `certificates` using only Go stdlib packages without external dependencies, `net/http` or `src/alerting/` imports in `src/monitoring/`, private-key exposure, or root privileges (`NoNewPrivileges=true`).

## 3. Requirements

### 3.1 Design and Implementation
- **DES-001**: MUST define a buildable and installable Go module in `go.mod` with dependency checksums in `go.sum`.
- **DES-002**: MUST include both command packages, shared code and embedded data in the published Go module.
- **DES-003**: MUST expose exactly two binary targets, named `systemmonitor` and `sysmon`, both invoking the CLI dispatch defined in the `src/cli/` library modules.
- **DES-004**: MUST locate the primary entrypoint in `cmd/systemmonitor/main.go` and dispatch in `src/cli/core.go`.
- **DES-005**: MUST isolate management commands (`--help`, `--ver`, `--version`, `--upgrade`, `--uninstall`) from core logic in the dedicated module `management.go` or clearly separated functions.
- **DES-006**: MUST isolate the online version check (HTTPS query, cache persistence, notification rendering) in the dedicated module `version_check.go` invoked before argument parsing.
- **DES-007**: MUST store the cache file at `$HOME/.cache/systemmonitor/check_version_idle-time.json`, creating missing parent directories.
- **DES-008**: SHOULD render notifications with ANSI SGR colors: bright green for availability, bright red for errors.
- **DES-009**: SHOULD follow the proposed repository layout below (depth-limited; generated and virtual directories omitted).

```
.
├── .github/workflows/release-golang.yml
├── eslint.config.mjs
├── go.mod
├── go.sum
├── cmd/
│   ├── systemmonitor/main.go
│   └── sysmon/main.go
├── scripts/
│   ├── build.sh
│   ├── clean.sh
│   ├── pre-release-check.sh
│   ├── systemctl_install.sh
│   ├── systemctl_uninstall.sh
│   └── systemmonitor.sh
├── src/
│   ├── cli/
│   │   ├── colors.json
│   │   ├── config.go
│   │   ├── core.go
│   │   ├── management.go
│   │   ├── render.go
│   │   └── version_check.go
│   ├── service/
│   │   ├── config.go
│   │   ├── pidfile.go
│   │   ├── supervisor.go
│   │   └── syslog.go
│   ├── sysinfo/
│   │   └── metrics.go
│   └── web/
│       ├── assets/
│       │   ├── app.js
│       │   ├── index.html
│       │   └── style.css
│       ├── http_server.go
│       └── rest_server.go
├── tests/
│   └── testdata/
└── usereq/
    └── docs/
        └── REQUIREMENTS.md
```

- **DES-010**: MUST define one canonical in-code configuration schema covering sections, parameters, types, constraints, defaults, and descriptions, driving validation, path resolution, display, and documentation output.
- **DES-011**: MUST isolate the configuration subsystem (schema, validation, atomic persistence, CLI handlers, renderer) in dedicated modules under `src/cli/`.
- **DES-012**: MUST render `--print` and `--info` through one shared data-driven renderer emitting UTF-8 box-drawing trees from typed configuration nodes.
- **DES-013**: MUST produce every table through one measured-width formatter rendering rectangular box-drawing rows anchored to the owning parameter detail prefix.
- **DES-014**: MUST persist `--set` and `--unset` updates atomically via a same-directory temporary file, fsync, atomic replace, and prior-file preservation on any failure.
- **DES-015**: MUST pin every JavaScript action referenced by `.github/workflows/release-golang.yml` to a major version whose declared runtime is Node24 or later.
- **DES-016**: MUST name the release workflow `.github/workflows/release-golang.yml`.
- **DES-017**: MUST request indexing of the tagged module through `GOPROXY=https://proxy.golang.org go list -m` only after verifying the tag commit belongs to master and matches the application version.
- **DES-018**: MUST build and attach distribution assets for canonical version tags on any branch while restricting the indexing job to master tags.
- **DES-019**: MUST document stable proxy installation first and describe direct installation and upgrades from develop separately.
- **DES-020**: MUST implement `scripts/build.sh` in Bash, resolving the repository root independently of the invocation directory and handling paths containing spaces.
- **DES-021**: MUST verify git and go availability before building and diagnose missing tools with nonzero status.
- **DES-022**: MUST build both binaries via `go build` and package the Go module sources from the repository root.
- **DES-023**: MUST use fresh staging directories for every build to exclude stale files from distribution archives.
- **DES-024**: MUST diagnose failed builds and missing or empty archives with nonzero status.
- **DES-025**: MUST print a final summary listing every produced artifact found in `dist/`.
- **DES-026**: MUST implement `scripts/pre-release-check.sh` in Bash, resolving the repository root independently of the invocation directory and handling paths containing spaces.
- **DES-027**: MUST execute checks fail-fast, terminating non-zero on the first failed mandatory check with a diagnostic naming the failed check.
- **DES-028**: MUST fail verification when git or go is unavailable.
- **DES-029**: MUST validate tracked shell scripts with `bash -n` and run ShellCheck on them when ShellCheck is installed.
- **DES-030**: MUST analyze Go packages and tests via `go vet ./...` and fail on errors.
- **DES-031**: MUST run the entire suite via `go test ./...` and fail on test errors.
- **DES-032**: MUST build in an isolated temporary copy outside the repository.
- **DES-033**: MUST verify both readable gzip archives, both executable commands and all distribution checksums.
- **DES-034**: MUST remove, on success and on failure, every artifact, cache, and temporary file generated by the execution, using trap-based exit and signal handling.
- **DES-035**: MUST terminate non-zero when final cleanup fails, even when all checks passed, and MUST NOT mask the original check outcome.
- **DES-036**: MUST restrict cleanup to paths generated by the execution and MUST NOT delete user files, tracked content, or pre-existing modifications.
- **DES-037**: MUST verify repository integrity at completion by comparing `git status --porcelain --ignored` output with the pre-execution baseline.
- **DES-038**: MUST print readable per-phase logs and a final summary reporting the overall outcome and the failed phase on any failure.
- **DES-039**: MUST execute in `scripts/pre-release-check.sh`, in the initial phases and before every build verification, a source static verification through the `cli-usereq` program resolved from `PATH`.
- **DES-040**: MUST ignore temporary `target/` directories, local binaries and Go coverage files.
- **DES-041**: MUST pin the `runs-on` label of every job in `.github/workflows/release-golang.yml` to the explicit label `ubuntu-24.04` and MUST NOT use the `ubuntu-latest` label.
- **DES-042**: MUST source every release-workflow artifact from the repository tree at the tagged release commit, obtained by checking out that commit inside the same workflow run.
- **DES-043**: MUST NOT execute `scripts/pre-release-check.sh` in the release workflow.
- **DES-044**: MUST implement `scripts/clean.sh` in Bash, resolving the repository root independently of the invocation directory and handling paths containing spaces.
- **DES-045**: MUST validate the required clean tooling (`git`) before removing and terminate non-zero naming any missing tool.
- **DES-046**: MUST remove every `target/` directory at any depth under the repository root.
- **DES-047**: MUST remove generated Go coverage data files named `coverage.out` during cleanup.
- **DES-048**: MUST remove generated coverage reports named `coverage.html`, `lcov.info` or `cobertura.xml` during cleanup.
- **DES-049**: MUST treat every absent cleanup target as a successful no-op, terminate non-zero on any removal failure, and log each handled target with a final summary.
- **DES-050**: MUST restrict `scripts/clean.sh` removals to the enumerated generated paths and MUST NOT delete tracked files, untracked user files, or `$HOME` application data.
- **DES-051**: MUST execute `scripts/clean.sh` from `scripts/build.sh` after toolchain validation and before every build action, terminating non-zero when the cleanup fails.
- **DES-052**: MUST guarantee that two consecutive `scripts/build.sh` executions perform the build from the identical generated-path startup state.
- **DES-053**: MUST draw every table the program prints using exclusively the base glyphs `─`, `│`, `╭`, `╮`, `╰`, `╯`, `├`, `┤`, `┬`, `┴`, `┼` and the separator glyphs `═`, `╤`, `╧`, `╞`, `╪`, `╡`.
- **DES-054**: MUST render table outer borders with rounded corners: `╭`/`╮` on the top border, `╰`/`╯` on the bottom border, `┬`/`┴` column junctions.
- **DES-055**: MUST separate each table header row from the content rows with the double-line border built from `╞`, `═`, `╪`, `╡`.
- **DES-056**: MUST separate consecutive table content rows with the single-line border built from `├`, `─`, `┼`, `┤`.
- **DES-057**: MUST declare a stable Go language version of at least 1.22 in `go.mod`.
- **DES-058**: MUST use shared schema lookup functions in validation and rendering.
- **DES-059**: MUST keep every README.md executed-command row byte-identical to the exact argv mandated by REQ-003, REQ-032, REQ-035, and REQ-036.
- **DES-060**: MUST keep README.md configuration and color documentation consistent with the canonical schema (REQ-042) and the hardcoded color policy (REQ-040, CTN-008).
- **DES-070**: MUST provide `.galias.conf` at the repository root as the galias configuration file driving release version-number management.
- **DES-071**: MUST define three version rules capturing versions in README.md, shell script headers and the Go version constant in group 1.
- **DES-072**: MUST anchor the Go version rule to the `Version` declaration in `src/cli/core.go`.
- **DES-073**: MUST configure `.galias.conf` with branches `master`, `develop`, `work`, `build_script` `scripts/build.sh`, and `pre_release_check` `scripts/pre-release-check.sh`.
- **DES-074**: MUST validate `tar` and `sha256sum` availability inside the `scripts/build.sh` toolchain loop and terminate non-zero naming the first missing tool.
- **DES-075**: MUST derive the bundle platform from nonempty `go env GOOS` and `go env GOARCH` results.
- **DES-076**: MUST derive both archive versions from the compiled application version constant.
- **DES-077**: MUST stage `systemmonitor-<version>-<goos>-<goarch>/` containing bin/systemmonitor, bin/sysmon, README.md and LICENSE.
- **DES-078**: MUST package the staged bundle into a correspondingly named gzip tar archive under dist/ and remove staging files.
- **DES-079**: MUST create `dist/systemmonitor-<version>-source.tar.gz` containing the Go module metadata, both commands, shared sources, tests, scripts, README.md and LICENSE.
- **DES-080**: MUST write `dist/SHA256SUMS` holding one `sha256sum`-format line per regular file directly under `dist/`, excluding itself, sorted by filename byte order.
- **DES-081**: MUST store exactly the binary bundle, source archive and SHA256SUMS directly under dist/.
- **DES-082**: MUST terminate non-zero with a diagnostic when any `dist/` artifact is absent or empty, or when the bundle archive listing lacks `bin/systemmonitor` or `bin/sysmon`.
- **DES-083**: MUST restrict release workflow builds to scripts/build.sh.
- **DES-084**: MUST execute scripts/build.sh in a dedicated build job after checking out the tagged commit and setting up Go.
- **DES-085**: MUST terminate the `build` job non-zero when `dist/` holds no regular file after `scripts/build.sh` exits successfully.
- **DES-086**: MUST upload `dist/` as one GitHub Actions artifact through `actions/upload-artifact` named `dist` at the end of the `build` job.
- **DES-087**: MUST declare `needs: build` on the `release` job and restore the `dist` artifact into `dist/` through `actions/download-artifact`.
- **DES-088**: MUST attach every file of the restored `dist/` to the GitHub release through the `files` input of `softprops/action-gh-release`.
- **DES-089**: MUST keep the `.gitignore` negation rules `!dist/` and `!dist/**/*` so the build artifacts under `dist/` remain tracked in the repository.
- **DES-090**: MUST preserve the `dist/` directory at the repository root during `scripts/clean.sh` execution because it holds tracked distribution artifacts.
- **DES-091**: MUST begin every README.md chapter, defined as each level-1 heading section, with its `TODO:` instruction line(s) placed immediately after the heading and before any other chapter content.
- **DES-092**: MUST keep the two title-chapter TODO lines: the post-`scripts/rename-me.sh` README completion instruction and the badges/description finalization instruction preserving formatting, structure, and menu sections.
- **DES-093**: MUST keep the Feature Highlights TODO instructing completion with a brief, easy-to-read paragraph whose bulleted list summarizes the application's highest-value features.
- **DES-094**: MUST keep the Quick Start TODO instructing completion with a first-use bring-up paragraph following the Installation, Configuration, Execution flow and omitting optional configuration details.
- **DES-095**: MUST keep the Requirements TODO instructing completion with the prerequisite list for installing, configuring, or running the application, including third-party applications and external services.
- **DES-096**: MUST keep the User's Guide TODO instructing completion with in-depth installation, execution, and removal (Install/Uninstall) descriptions plus the advanced configuration omitted from Quick Start.
- **DES-097**: MUST keep the Documentation TODO instructing completion with information not placeable in other sections, organized into logical H2 and H3 sub-sections following documentation best practices.
- **DES-098**: MUST keep the License TODO instructing review of all information regarding the application's usage license.
- **DES-099**: MUST keep the Acknowledgments TODO instructing completion with acknowledgments to the authors of the projects from which the application derives or drew inspiration.
- **DES-100**: MUST keep README.md free of unnecessary line-wrap breaks: every paragraph, list item, and table row occupies exactly one line, while headings, code blocks, and HTML element lines keep their required structure.
- **DES-101**: MUST implement default-value pruning as one schema-driven normalization applied before validation and atomic persistence of every `--set` and `--unset` mutation.
- **DES-102**: MUST NOT mandate any color or font attribute for table cell content; the DES-053 to DES-056 glyph mandates apply to borders and separators only.
- **DES-103**: MUST invoke the static verification with the exact syntax `cli-usereq static-check --prj-base <project base> >/dev/null`, where the operand holds the resolved repository base path.
- **DES-104**: MUST treat a `cli-usereq` program absent from `PATH` and a non-zero static-verification exit status as failed checks.
- **DES-105**: MUST isolate service supervision, signal lifecycle, PID file locking, and syslog logging under `src/service/`.
- **DES-106**: MUST isolate Linux `/proc` CPU and memory metric collection under `src/sysinfo/` with an injectable proc root defaulting to `/proc`.
- **DES-107**: MUST isolate the HTTP server, REST API server, and `//go:embed` web assets under `src/web/`.
- **DES-108**: MUST extend the canonical configuration schema in `src/cli/config.go` to support Selection, String, and bounded Integer parameters while preserving sparse default pruning and atomic persistence.
- **DES-109**: MUST render String and bounded Integer parameters in `src/cli/render.go` using the shared box-drawing tree and measured-width table formatter.
- **DES-110**: MUST acquire a non-blocking exclusive `flock` on the PID file, persist the decimal PID with `fsync`, retain the descriptor until exit, and verify file identity via `os.SameFile` before removal.
- **DES-111**: MUST connect to Linux syslog via `log/syslog` using the configured facility and tag, falling back gracefully to structured stderr logging when disabled or unreachable.
- **DES-112**: MUST manage the four service worker goroutines (`http-server`, `rest-server`, `monitoring`, `alerting`) with a mutex-protected state registry, `context.Context` cancellation, `sync.WaitGroup`, restart counters, and panic recovery.
- **DES-113**: MUST route REST API requests through Go 1.22+ `http.ServeMux` method/path patterns with CORS headers, `OPTIONS` preflight support, and `Cache-Control: no-store`.
- **DES-114**: MUST embed `index.html`, `app.js`, `style.css`, `sw.js`, `manifest.webmanifest`, `favicon.ico`, and `icons/` via `//go:embed` under `src/web/assets/` and serve `GET /config.json`.
- **DES-115**: MUST implement `scripts/systemctl_install.sh` and `scripts/systemctl_uninstall.sh` as executable Bash scripts with `set -euo pipefail`, `# VERSION:` matching `src/cli/core.go`, and `# AUTHORS: Ogekuri`, passing `bash -n` and `shellcheck`.
- **DES-116**: MUST configure the installed systemd user unit at `${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/systemmonitor.service` atomically with `Type=simple`, `ExecStart`, `ExecReload` (`SIGHUP`), `KillMode=process`, `KillSignal=SIGTERM`, `TimeoutStopSec=20`, `Restart=on-failure`, `RestartForceExitStatus=75`, `RestartSec=3`, and `WantedBy=default.target`.
- **DES-117**: MUST set `SyslogIdentifier=systemmonitor`, `StandardOutput=journal`, `StandardError=journal`, and `NoNewPrivileges=true` in the installed systemd user unit.
- **DES-118**: MUST resolve the `systemmonitor` binary in `scripts/systemctl_install.sh` from `--binary <path>`, `PATH`, Go bin directories, or a repository `go install ./cmd/systemmonitor ./cmd/sysmon` build.
- **DES-119**: MUST bind one TCP listener on `http_server:host:port` and dispatch `/api` and `/api/*` to supervised `rest-server` and other paths to `http-server` via internal channels, returning HTTP 503 if unavailable.
- **DES-120**: MUST isolate the modular monitoring framework and pluggable `systemctl` module under `src/monitoring/` behind a `Module` interface with registry, runner, and injectable command execution.
- **DES-121**: MUST isolate each monitoring module probe with a bounded per-probe timeout, panic recovery, mutex-protected snapshot storage, and bounded non-blocking delivery to alerting.
- **DES-122**: MUST isolate the alerting state machine, hysteresis and anti-flood evaluator, recent-event ring buffer, Pushover client, and Web Push store and client under `src/alerting/`.
- **DES-123**: MUST design the Pushover client in `src/alerting/` with injectable endpoint URL and `http.Client`, bounded timeout, and credential redaction in all returned errors.
- **DES-124**: MUST wire active `monitoring` and `alerting` worker loops (`Implemented: true`, `StateRunning`) in `src/service/` with injectable `CommandRunner`, Pushover endpoint, HTTP client, and clock options.
- **DES-125**: MUST connect `THR:main#monitoring` to `THR:main#alerting` through a bounded in-process Go channel so monitoring drops excess samples without blocking when alerting lags.
- **DES-126**: MUST extend `src/web/rest_server.go` and embedded `src/web/assets/` additively to expose monitoring and alerting observability without breaking existing JSON keys or DOM identifiers.
- **DES-127**: MUST implement `WebPushStore` in `src/alerting/webpush.go` to auto-generate P-256 VAPID keys, deduplicate subscriptions, and persist state atomically with `0600` file permissions.
- **DES-128**: MUST implement `WebPushClient` in `src/alerting/webpush.go` using Go standard library crypto for RFC 8292 ES256 VAPID JWT headers and RFC 8291/8188 `aes128gcm` payload encryption.
- **DES-129**: MUST dispatch Pushover and Web Push notifications concurrently inside `THR:main#alerting` via `sync.WaitGroup` with isolated per-channel error capture and credential redaction.
- **DES-130**: MUST serve `/`, `/index.html` (200 OK), `/style.css`, `/app.js`, `/manifest.webmanifest` (`application/manifest+json; charset=utf-8`), and `/sw.js` (`Service-Worker-Allowed: /`) with `Cache-Control: no-store` and `Content-Length`, plus favicons/PNG icons with `public, max-age=86400, immutable` in `src/web/http_server.go`.
- **DES-131**: MUST bundle cropped transparent PNG and multi-size ICO icons alongside opaque dark-navy iOS `apple-touch-icon` (`120x120`, `152x152`, `167x167`, `180x180`, root `apple-touch-icon.png`) and maskable PWA icons under `src/web/assets/`.
- **DES-132**: MUST style `src/web/assets/style.css` with icon-aligned custom properties (`#03142a`, `#7c9bb0`, `#c6d8e4`), modern dashboard cards, gauges, mobile bottom tab bar with safe-area insets, and 75%-scaled compact buttons/theme controls (`min-height: 33px`).
- **DES-133**: MUST isolate the in-memory monitoring time-series database, atomic gzip-JSON persistence, retention purging, and periodic sync loop under `src/storage/`.
- **DES-134**: MUST store named time-series samples in timestamp-sorted slices protected by `sync.RWMutex`, serving range queries via binary search and returning cloned slices.
- **DES-135**: MUST persist database snapshots outside the in-memory lock via a versioned gzip-JSON envelope written atomically to a same-directory temporary file with `0600` permissions, `fsync`, and rename.
- **DES-136**: MUST run the periodic database save and retention purge loop as a supervisor-managed background goroutine while keeping `Supervisor.Threads()` restricted to the four canonical supervised workers.
- **DES-137**: MUST implement the pluggable `resources` CPU, memory, and swap monitoring module under `src/monitoring/` using Go standard library only via injectable sampler and history-store interfaces.
- **DES-138**: MUST extend `monitoring.Runner` with optional per-module `ScheduledModule` cadence scheduling so modules with independent intervals tick accurately and reschedule live on `SIGHUP` without adding extra worker threads.
- **DES-139**: MUST wire `ResourcesModule` in `src/service/supervisor.go` with a dedicated `sysinfo.Collector` isolated from REST polling and a `storage.Store` history adapter, suppressing alerting channel dispatch for telemetry-only samples.
- **DES-140**: MUST extend `web.StatusProvider` in `src/web/rest_server.go` with `MonitoringHistory` and isolate bucketed time-series aggregation and query validation in `src/web/history.go` using Go standard library packages only (`CTN-014`).
- **DES-141**: MUST render the CPU, memory, and swap history histogram inside embedded `src/web/assets/` using pure vanilla JavaScript and inline SVG with zero external URLs or libraries (`CTN-016`).
- **DES-142**: MUST style the history histogram card, compact controls (`min-height: 33px`), pan/zoom toolbar, brush preview, and tooltip with theme-aware custom properties, responsive breakpoints, and zero overflow while preserving existing DOM IDs (`DES-126`).
- **DES-143**: MUST extend `src/alerting/` with lifecycle event constants, `Engine.NotifyLifecycle`, and an internal buffered lifecycle queue processed inside `THR:main#alerting` reusing parallel Pushover and Web Push dispatch, fault isolation, pruning, and secret redaction.
- **DES-144**: MUST wire supervisor lifecycle hooks in `src/service/supervisor.go` for non-blocking startup and `SIGHUP` reload notifications and a bounded, second-signal-abortable synchronous `SIGTERM`/`SIGINT` shutdown notification before `stopAll`, skipping failed paths, `SIGUSR1`, and `SIGUSR2`.
- **DES-145**: MUST isolate periodic self-update proxy checking, Go toolchain installation, `debug/buildinfo` verification, and atomic binary replacement under `src/updater/` with injectable HTTP, path, platform, and runner hooks.
- **DES-146**: MUST run periodic auto-update checks in a supervisor-managed background goroutine (`THR:main#auto-update`) while keeping `Supervisor.Threads()` restricted to the four canonical supervised workers (`PRJ-010`).
- **DES-147**: MUST stage new binaries via `go install` in an isolated temporary directory with context-cancellable execution and atomic same-directory `chmod`/`fsync`/`rename` replacement preventing `ETXTBSY`.
- **DES-148**: MUST extend `src/alerting/` with `EventUpdate = "update"` in the lifecycle event pipeline and `src/web/assets/app.js` foreground fallback additively without altering existing event types.
- **DES-149**: MUST extend `src/monitoring/monitoring.go` with an optional `MultiProbeModule` interface (`ProbeAll`), per-check `Checks` slice in `ModuleStatus`, synthesized aggregate `LastSample`, and independent per-sample alerting dispatch while keeping `Module` backward-compatible.
- **DES-150**: MUST isolate declarative checks-file loading and fail-closed JSON validation in `src/monitoring/checks_config.go`, rejecting unknown fields, invalid schemes, out-of-range ports, and oversized payloads without exposing secrets.
- **DES-151**: MUST implement `systemd_units` in `src/monitoring/systemd_units.go` using injectable `CommandRunner` execution of `systemctl is-active` without root privileges or `src/alerting/` imports.
- **DES-152**: MUST implement `http_tls` in `src/monitoring/http_tls.go` using Go stdlib `net` and `crypto/tls` without importing `net/http`, supporting SNI-preserving loopback address override, status matching, and certificate expiry inspection.
- **DES-153**: MUST implement `dns` in `src/monitoring/dns.go` using Go stdlib `net.Resolver` with injectable resolver/dialer supporting system stub and direct UDP or TCP queries against explicit name servers.
- **DES-154**: MUST register `systemd_units`, `http_tls`, and `dns` in `src/service/supervisor.go` with injectable test hooks, enlarged sample channel capacity (`256`), and live `SIGHUP` checks-file reload preserving active checks on error.
- **DES-155**: MUST extend embedded `src/web/assets/` additively to render per-check sub-results (`checks`) for multi-target monitoring modules without altering existing DOM IDs (`DES-126`) or introducing external resources (`CTN-016`).
- **DES-156**: MUST implement `sockets` in `src/monitoring/sockets.go` parsing Linux `/proc/net/{tcp,tcp6,udp,udp6}` with an injectable `procRoot` to verify required listeners, loopback-only invariants, and forbidden ports.
- **DES-157**: MUST implement `network` in `src/monitoring/network.go` inspecting interface state via injectable `net.Interfaces` and IPv4 egress routing via longest-prefix-match over `/proc/net/route` with injectable `procRoot`.
- **DES-158**: MUST implement `sysctl` in `src/monitoring/sysctl.go` reading `/proc/sys/` parameters with injectable `procRoot`, supporting exact keys and single-segment interface wildcard checks against expected values.
- **DES-159**: MUST implement `disk` in `src/monitoring/disk.go` querying mount-point utilization via an injectable `Statfs` provider against `max_used_percent` and `min_free_bytes` thresholds.
- **DES-160**: MUST register `sockets`, `network`, `sysctl`, and `disk` in `src/service/supervisor.go` with injectable hooks and extend `checks_config.go`, `src/cli/config.go`, and `src/service/config.go` for live `SIGHUP` reloads.
- **DES-161**: MUST implement `ntp` in `src/monitoring/ntp.go` querying kernel clock state via an injectable read-only `Adjtimex` provider verifying `STA_UNSYNC` clearance and bounded clock offset.
- **DES-162**: MUST implement `files` in `src/monitoring/files.go` supporting unprivileged file existence/absence, `mtime` or JSON timestamp freshness, and typed JSON field assertions with bounded read sizes.
- **DES-163**: MUST register `ntp` and `files` in `src/service/supervisor.go` with injectable hooks and extend `checks_config.go`, `src/cli/config.go`, and `src/service/config.go` for live `SIGHUP` reloads.
- **DES-164**: MUST implement `CertificatesModule` (`certificates`) in `src/monitoring/certificates.go` implementing `Module`, `ScheduledModule`, `MultiProbeModule`, and `ConfigurableModule` with `CertificatesWarnDays` propagation and injectable `DialContext`, `RootCAs`, and `Now` hooks.
- **DES-165**: MUST extend `monitoring.Sample` in `src/monitoring/monitoring.go` with additive cloned `Certificate *CertificateInfo` (`json:"certificate,omitempty"`) exposing only public X.509 metadata (`name`, `source`, `target`, `status`, `subject`, `issuer`, `serial`, `not_before`, `not_after`, `days_remaining`, `warn_days`).
- **DES-166**: MUST extend `checks_config.go`, `src/cli/config.go`, `src/service/config.go`, and `src/service/supervisor.go` with `CertificateCheck`, `certificates-*` config bounds, module registration, injectable supervisor `Options`, and live `SIGHUP` reload.
- **DES-167**: MUST extend `src/alerting/engine.go` with `keyState.notifiedExpired` (reset on `StateOK`) so `expiring` to `expired` transitions while `StateFiring` emit one distinct escalation `EventFiring` bypassing cooldown within hourly caps.
- **DES-168**: MUST extend embedded `src/web/assets/` with conditional `#certificates-card` (initially `.hidden`) inside `#tab-panel-dashboard`, `.pill-warn` light/dark styles, preserved legacy DOM IDs, zero external URLs (`CTN-016`), and zero secrets (`CTN-020`).

- **DES-169**: MUST route dashboard test notifications through the existing Pushover and Web Push clients in parallel, pruning expired subscriptions, without updating alert history, counters, or monitoring state.

### 3.2 Functions
- **REQ-001**: MUST print the verbatim English help screen (template below) when invoked with `--help` or with no arguments.

```
Usage: systemmonitor [command] [options] (x.y.z)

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

- **REQ-002**: MUST print for `--ver` and `--version` the three-row version report with aligned version columns, bypassing the idle-time gate and cache file.
- **REQ-003**: MUST install both command packages at `@latest` with `GOPROXY=https://proxy.golang.org go install` for standard Linux upgrades.
- **REQ-004**: MUST NOT execute any upgrade command on non-Linux operating systems; MUST print a warning and the manual command of REQ-003 or REQ-035 matching the requested variant instead.
- **REQ-005**: MUST uninstall both commands on Linux from GOBIN or the first GOPATH bin directory after verifying their module package paths.
- **REQ-006**: MUST NOT execute any uninstall command on non-Linux operating systems; MUST print a warning and the manual command of REQ-005 instead.
- **REQ-007**: MUST run the automatic version check before argument parsing on non-service invocations, subject to REQ-008 gating and REQ-043 suppression; `--ver` and `--version` bypass the gate, and `--serve` skips it.
- **REQ-008**: MUST perform the HTTPS request only when the cache file is absent or the current epoch is greater than or equal to the cached idle-time; otherwise skip the check.
- **REQ-009**: MUST query `https://proxy.golang.org/<escaped-module>/@latest` with a 2-second timeout whenever the check executes.
- **REQ-010**: MUST persist, after every executed check, a cache JSON containing four fields: last-check epoch, last-check human-readable, idle-time epoch, idle-time human-readable.
- **REQ-011**: MUST compute the idle-time epoch as the last-check epoch plus the applicable idle-delay: 3600 seconds on success, 86400 seconds on failure.
- **REQ-012**: MUST print a bright green message comparing the available Go proxy version with the installed version when a newer Go proxy version is found.
- **REQ-013**: MUST refresh the cache with the standard 3600-second idle-delay after every successful HTTPS check, regardless of comparison outcome (A-04).
- **REQ-014**: MUST print a bright red message reporting the encountered error for any failed HTTPS check (HTTP 429, 503, timeout, or network error).
- **REQ-015**: MUST write the cache with an idle-delay of 86400 seconds after any failed HTTPS check (A-05).
- **REQ-016**: MUST provide `--get Path` printing the resolved value (stored override, or schema default when the file omits it) as one valid JSON document on stdout without decoration, labels, or confirmations.
- **REQ-017**: MUST provide `--set Path Value` parsing Value into the schema type and persisting the validated configuration pruned of default-valued members atomically (REQ-049).
- **REQ-018**: MUST provide `--unset Path` restoring the targeted parameter or section to its schema default and persisting atomically.
- **REQ-019**: MUST provide `--print [Path]` rendering current values as a box-drawing tree whose section headings carry `[Path: <canonical path>]`.
- **REQ-020**: MUST provide `--info [Path]` rendering per-parameter type, constraints, description, default, and complete shell-valid `--set` and `--unset` command examples.
- **REQ-021**: MUST provide `--print-raw` writing the exact bytes of the global configuration JSON file to stdout without reformatting or added text.
- **REQ-022**: MUST resolve configuration paths as case-sensitive, colon-separated canonical tokens and reject unknown or misplaced tokens with a stderr diagnostic.
- **REQ-023**: MUST exit 1 with a clear stderr diagnostic on any configuration CLI failure, emit valid output on stdout only, and print nothing on failure.
- **REQ-026**: MUST color version-check notifications with the ANSI prefixes from the embedded internal color JSON of the dedicated file `src/cli/colors.json`.
- **REQ-027**: MUST format each `--ver` report row as `<label padded to 18 characters> : <version>`, rendering the labels `Current Installed`, `Latest @ Go proxy`, and `Latest @ GitHub` with aligned version numbers.
- **REQ-028**: MUST fill the `Latest @ Go proxy` report row with the latest version from `https://proxy.golang.org/<escaped-module>/@latest`.
- **REQ-029**: MUST fill the `Latest @ GitHub` report row with the latest release tag from `https://api.github.com/repos/Ogekuri/Linux-System-Monitor/releases/latest`, stripped of its `v` prefix.
- **REQ-030**: MUST print `unknown (<reason>)` in place of the version for a failed report source, `<reason>` naming the encountered error, plus a bright red note naming that source.
- **REQ-031**: MUST update the version-check cache from the report Go proxy outcome only: 3600-second idle-delay on success, 86400-second idle-delay on failure.
- **REQ-032**: MUST install both command packages at `@develop` with `GOPROXY=direct go install` on Linux for either development flag.
- **REQ-033**: MUST NOT execute any develop-upgrade command on non-Linux operating systems; MUST print a warning and the manual command of REQ-032 or REQ-036 matching the requested variant instead.
- **REQ-034**: MUST interpret `--dev` and `--develop` as equivalent source modifiers of `--upgrade`, leaving every other argument combination to the existing dispatch behavior.
- **REQ-035**: MUST perform REQ-003 with a fresh temporary GOMODCACHE and `-a -modcacherw` for forced stable upgrades.
- **REQ-036**: MUST perform REQ-032 with a fresh temporary GOMODCACHE and `-a -modcacherw` for forced development upgrades.
- **REQ-037**: MUST apply the full forcing behavior only to the `--force` variants of `--upgrade`; non-forced variants MUST execute their upgrading argv without additional forcing flags.
- **REQ-038**: MUST interpret `--force` exclusively as an auxiliary modifier of `--upgrade`, leaving every other argument combination to the existing dispatch behavior.
- **REQ-039**: MUST list every implemented command flag in the `--help` screen under Service Commands, Management Commands, or Configuration Commands, each with a one-line English description.
- **REQ-040**: MUST hold every notification color name and its ANSI SGR prefix in one embedded JSON document inside the dedicated file `src/cli/colors.json`.
- **REQ-041**: MUST assign the embedded JSON new-version color `bright_green` and error color `bright_red`, exposing both ANSI prefixes via the embedded notification palette.
- **REQ-042**: MUST define the canonical schema parameter `version_check:disable-version-check` as a Selection parameter with allowed values `no` and `yes` and schema default `no`.
- **REQ-043**: MUST skip the automatic version check entirely, executing no HTTPS request and no cache write, when `disable-version-check` is set to `yes`.
- **REQ-044**: MUST treat an absent, unreadable, malformed, or non-object configuration file as `disable-version-check` unset, keeping the REQ-007 check enabled.
- **REQ-045**: MUST keep the `--ver` and `--version` report active with its REQ-002 fetches and REQ-031 cache update regardless of the `disable-version-check` value.
- **REQ-046**: MUST treat version-check cache persistence as best effort: a failing cache write MUST NOT raise, print, or alter exit status and argument dispatch (refines REQ-010, A-06).
- **REQ-047**: MUST compare versions by tolerant tuple parsing: every dot-separated component contributes its leading integer digits; missing or non-numeric prefixes evaluate as zero.
- **REQ-048**: MUST execute the identical CLI dispatch of the `systemmonitor` binary when invoked through the deployed `sysmon` short-name binary.
- **REQ-049**: MUST persist in the configuration file only parameters whose values differ from their schema defaults; default-valued members MUST NOT appear in the file.
- **REQ-050**: MUST remove from the configuration file every parameter whose configured value equals its schema default, including through `--set` of the default value.
- **REQ-051**: MUST omit every section left without persisted members after default-value pruning, reducing an all-default configuration to an empty JSON object.
- **REQ-052**: MUST create an absent configuration file during storage bootstrap as an empty JSON object containing no configuration member.
- **REQ-053**: MUST treat a persisted configuration with absent schema members as valid, applying schema defaults, while rejecting unknown members.
- **REQ-054**: MUST define canonical section `service` with `pid-file` (String, default `""`), `syslog-enabled` (Selection `yes`/`no`, default `yes`), and `shutdown-timeout-sec` (Integer `1..300`, default `15`).
- **REQ-055**: MUST define in section `service` parameters `syslog-tag` (String, default `systemmonitor`) and `syslog-facility` (Selection `daemon`, `user`, `local0` through `local7`, default `daemon`).
- **REQ-056**: MUST define canonical section `http_server` with `host` (String, default `127.0.0.1`) and `port` (Integer `1024..65535`, default `8080`) as the single shared TCP/IP entry point for `http-server` and `rest-server`.
- **REQ-057**: MUST define canonical section `rest_server` with `cors-origin` (String, default `""`), omitting separate `host` and `port` parameters because REST traffic enters through the shared `http_server` listener.
- **REQ-058**: MUST resolve an empty `service:pid-file` to `$XDG_RUNTIME_DIR/systemmonitor.pid` when `XDG_RUNTIME_DIR` is set, or `$HOME/.local/state/systemmonitor/systemmonitor.pid` otherwise.
- **REQ-059**: MUST resolve an empty `rest_server:cors-origin` automatically to `http://<bound-addr>` derived from the single shared `http_server` listening endpoint.
- **REQ-060**: MUST start the supervised service with `--serve`, print the bound application URL (`http://<ip>:<port>`) to stdout once ready or rebound, returning `0` on graceful stop, `75` on hard restart, and `1` on startup/fatal error.
- **REQ-061**: MUST launch and track four named service workers (`http-server`, `rest-server`, `monitoring`, `alerting`) with observable lifecycle state transitions until canceled.
- **REQ-062**: MUST prevent concurrent duplicate service instances on the same PID file by rejecting startup with a non-zero exit when the exclusive lock is already held.
- **REQ-063**: MUST log service startup, worker state transitions, configuration reloads, soft and hard restarts, shutdowns, and errors to syslog when enabled.
- **REQ-064**: MUST reload and validate `$HOME/.config/systemmonitor/config.json` on `SIGHUP`, keeping active settings unchanged on error and rebinding the single shared listener with rollback on bind failure when `http_server` endpoint changes.
- **REQ-065**: MUST perform an in-process soft restart on `SIGUSR1` by gracefully stopping all four workers within `shutdown-timeout-sec`, reloading valid configuration, and restarting all workers under the same PID.
- **REQ-066**: MUST perform a graceful shutdown of all four workers within `shutdown-timeout-sec` on `SIGTERM` or `SIGINT`, removing the PID file and exiting `0`; a second `SIGTERM` aborts immediately.
- **REQ-067**: MUST perform a hard restart on `SIGUSR2` by logging to syslog, immediately closing listeners without draining, removing the PID file, and exiting with code `75`.
- **REQ-068**: MUST serve `/`, direct `/index.html` (200), app-shell, `/manifest.webmanifest`, `/sw.js`, and `/config.json` (`no-store`), plus `/favicon.ico`, `/icons/favicon.ico`, `/icons/*`, and root `/apple-touch-icon*.png` aliases (`public, max-age=86400, immutable`) via `http-server` through the shared listener.
- **REQ-069**: MUST expose REST endpoints `/api/v1/{health,status,threads,system,monitoring,alerts}` and `/api/v1/push/{config,subscribe,unsubscribe}` via `rest-server` through the shared listener with `GET, POST, DELETE, OPTIONS` CORS headers.
- **REQ-070**: MUST collect Linux CPU load averages, differential CPU usage percentages, memory and swap statistics, uptime, hostname, and CPU count from `/proc/loadavg`, `/proc/stat`, `/proc/meminfo`, and `/proc/uptime`.
- **REQ-071**: MUST render a modern live dashboard overview with CPU, memory, and swap hero cards, system metrics, monitoring modules, application status, all four worker thread states, date/time, compact theme controls, and notification controls.
- **REQ-072**: MUST install, reload, enable, and start `systemmonitor.service` via `systemctl --user` when `scripts/systemctl_install.sh` executes.
- **REQ-073**: MUST idempotently stop, disable, and remove `systemmonitor.service` and reload `systemctl --user` when `scripts/systemctl_uninstall.sh` executes while preserving user configuration and Go binaries.
- **REQ-074**: MUST define canonical section `monitoring` with `poll-interval-sec` (Integer `1..3600`, default `15`) and `systemctl-enabled` (Selection `yes`/`no`, default `yes`).
- **REQ-075**: MUST define canonical section `alerting` with `enabled` (Selection `yes`/`no`, default `yes`), `fail-threshold` (Integer `1..100`, default `3`), and `recovery-threshold` (Integer `1..100`, default `2`).
- **REQ-076**: MUST define in section `alerting` parameters `cooldown-sec` (Integer `0..86400`, default `300`), `repeat-interval-sec` (Integer `0..86400`, default `3600`), and `max-notifications-per-hour` (Integer `1..1000`, default `20`).
- **REQ-077**: MUST define in section `alerting` parameters `pushover-token` (String, default `""`), `pushover-user` (String, default `""`), and `pushover-priority` (Integer `-2..2`, default `0`).
- **REQ-078**: MUST probe systemd via `systemctl is-system-running` in the `systemctl` module, parsing trimmed lowercase stdout even on non-zero exit for canonical states (`running`, `degraded`, `starting`, `stopping`, `maintenance`, `initializing`, `offline`, `unknown`).
- **REQ-079**: MUST record a probe error in the `systemctl` module when stdout is empty or command execution fails to start or exceeds the per-probe timeout.
- **REQ-080**: MUST execute bounded best-effort `systemctl --failed --no-legend --plain --no-pager` when `systemctl` state is `degraded` to attach failed unit names to the sample.
- **REQ-081**: MUST evaluate monitoring samples exclusively inside `THR:main#alerting`, transitioning an alert key to `firing` only after `fail-threshold` consecutive non-`running` samples.
- **REQ-082**: MUST transition a `firing` alert key to `resolved` only after `recovery-threshold` consecutive `running` samples, resetting the recovery counter on any unhealthy sample without duplicate firing alerts.
- **REQ-083**: MUST suppress duplicate steady-state notifications, enforce per-key `cooldown-sec` flap suppression, and emit optional ongoing reminders every `repeat-interval-sec` (`0` disables repeats).
- **REQ-084**: MUST enforce a global sliding-window notification rate cap of `max-notifications-per-hour` and emit recovery notifications only when a corresponding firing notification was previously sent.
- **REQ-085**: MUST deliver Pushover v1 HTTPS POST notifications and Web Push notifications to every stored subscription in parallel from `THR:main#alerting` with per-channel fault isolation, adding `retry=60` and `expire=1800` for Pushover priority `2`.
- **REQ-086**: MUST record `skipped` with a warning log when neither Pushover nor Web Push is ready, and record sanitized delivery errors without crashing when any channel fails.
- **REQ-087**: MUST propagate live `SIGHUP` configuration reloads to `monitoring` and `alerting` workers without changing process PID, and support clean `SIGUSR1` restart and `SIGTERM`/`SIGINT`/`SIGUSR2` shutdown.
- **REQ-088**: MUST expose `GET /api/v1/monitoring`, `GET /api/v1/alerts`, additive `monitoring` and `alerting` fields in `GET /api/v1/status` (with `pushover_configured`, `web_push_enabled`, `web_push_subscribers` only), and additive Web UI cards.
- **REQ-089**: MUST define in section `alerting` parameters `web-push-enabled` (Selection `yes`/`no`, default `yes`), `web-push-subject` (String, default `mailto:systemmonitor@localhost`), and `web-push-state-file` (String, default `""`).
- **REQ-090**: MUST resolve an empty `alerting:web-push-state-file` to `$HOME/.local/state/systemmonitor/webpush.json`, creating missing parent directories with `0700` permissions and persisting state with `0600` permissions.
- **REQ-091**: MUST auto-generate and persist a P-256 VAPID keypair on first startup when Web Push is enabled and reload `alerting:web-push-*` settings live on `SIGHUP`.
- **REQ-092**: MUST expose `GET /api/v1/push/config` returning `enabled`, `publicKey` (base64url P-256 uncompressed key), `subject`, and `subscriberCount` without exposing private key or subscription secret material.
- **REQ-093**: MUST expose `POST /api/v1/push/subscribe` and `POST /api/v1/push/unsubscribe` validating subscription `endpoint`, `keys.p256dh`, and `keys.auth` fields, persisting deduplicated subscriptions atomically, and returning JSON status responses.
- **REQ-094**: MUST sign every Web Push request with RFC 8292 `vapid t=..., k=...` Authorization headers, encrypt JSON notification payloads with RFC 8291/8188 `aes128gcm`, and prune HTTP `404`/`410` subscriptions automatically.
- **REQ-095**: MUST persist `auto`/`light`/`dark` theme mode via `localStorage` with first-party cookie fallback, apply pre-paint initialization without flash, react live to `prefers-color-scheme`, sync across tabs, and update `<meta name="theme-color">`.
- **REQ-096**: MUST provide responsive desktop/tablet multi-column layout and mobile (`<= 768px`) bottom navigation tabs (`Dashboard`, `History`, `Alert`, `Setting/System`) with `viewport-fit=cover`, safe-area padding, zero horizontal overflow, and preserved legacy DOM IDs.
- **REQ-097**: MUST support root/subpath reverse-proxy iOS Home Screen installation with clean relative `./` URLs, default/precomposed/sized (`180x180`/`167x167`/`152x152`/`120x120`) opaque `apple-touch-icon` links, no `192x192` `<link rel="icon">`, and `manifest.webmanifest` (`id`/`start_url`/`scope: "./"`, `180x180`, `standalone`).
- **REQ-098**: MUST register `./sw.js` (`scope: "./"`, `updateViaCache: "none"`), precache app-shell and `apple-touch-icon` assets (`no-cache`), handle `fetch`/`push`/`notificationclick`, use relative `./` `same-origin` URLs in `app.js`/`sw.js`, and provide Web Push UI with deduplicated fallback alerts.
- **REQ-099**: MUST define canonical section `database` with `path` (String, default `""`), `save-interval-sec` (Integer `1..86400`, default `60`), and `retention-days` (Integer `1..3650`, default `30`).
- **REQ-100**: MUST resolve an empty `database:path` to `$HOME/.local/state/systemmonitor/monitoring.db.gz`, creating missing parent directories with `0700` permissions and persisting database files with `0600` permissions.
- **REQ-101**: MUST record single and batch numeric monitoring samples in memory ordered by timestamp, upserting identical timestamps and ignoring empty series names or non-finite values.
- **REQ-102**: MUST reload the persisted database file automatically during service startup before starting workers, initializing empty when absent and returning a startup error without overwriting a corrupted file.
- **REQ-103**: MUST automatically purge records strictly older than `retention-days` days on boot reload, on every periodic sync cycle, before saving, and immediately upon tightening retention configuration.
- **REQ-104**: MUST periodically save dirty database changes to disk every `save-interval-sec` seconds, skipping disk writes when unmodified and logging errors without crashing the service.
- **REQ-105**: MUST update `database:save-interval-sec` and `database:retention-days` live on `SIGHUP`, keeping the active `database:path` with a warning log until restart when the path changes.
- **REQ-106**: MUST stop workers before halting the database sync loop and flush a final purged snapshot to disk on graceful shutdown (`SIGTERM`/`SIGINT`) and soft restart (`SIGUSR1`).
- **REQ-107**: MUST define in section `monitoring` parameters `resources-enabled` (Selection `yes`/`no`, default `yes`) and `resources-interval-sec` (Integer `1..3600`, default `10`).
- **REQ-108**: MUST sample aggregate CPU, RAM, and swap utilization percentages (`0..100`, two decimals; `0` when swap total is zero) on each `resources` probe cycle using dedicated differential `/proc/stat` and `/proc/meminfo` readings.
- **REQ-109**: MUST store each successful `resources` sample atomically in the monitoring database under canonical series `cpu.usage_percent`, `memory.used_percent`, and `swap.used_percent` sharing one UTC timestamp.
- **REQ-110**: MUST expose latest `resources` probe status and metric values in `monitoring.Runner.Snapshot()` and provide thread-safe historical range-query access through `monitoring.Runner.History(...)` and `Supervisor.MonitoringHistory(...)`.
- **REQ-111**: MUST record a probe error without storing invalid metrics or crashing when resource sampling fails, and propagate `monitoring:resources-enabled` and `monitoring:resources-interval-sec` live on `SIGHUP`.
- **REQ-112**: MUST expose `GET /api/v1/monitoring/history` accepting preset `window` (`1h`,`2h`,`6h`,`24h`,`3d`,`7d`, default `1h`), optional `from`/`to` (Unix seconds or RFC3339), and `buckets` (`1..360`, default `72`), returning HTTP 400 JSON errors on invalid input.
- **REQ-113**: MUST aggregate `cpu.usage_percent`, `memory.used_percent`, and `swap.used_percent` over `[from, to]` into uniform buckets with `avg`, `min`, `max`, `count`, null empty buckets, summaries, `raw_counts`, `Cache-Control: no-store`, CORS headers, and zero secrets.
- **REQ-114**: MUST render a clear CPU, Memory and Swap History card with three-series rounded grouped SVG histogram bars over a 0%–100% grid, time axis labels, summary KPIs, pan/zoom controls, and an empty-data state.
- **REQ-115**: MUST provide selectable time-window controls (`1h`, `2h`, `6h`, `24h`, `3d`, `7d`) that reset active zoom, update `aria-pressed`, fetch `/api/v1/monitoring/history?window=<selected>` immediately, and throttle background refreshes when unzoomed.
- **REQ-116**: MUST support mouse-hover and tap inspection over the histogram highlighting the active bucket and crosshair while showing a bounded tooltip with timestamp range, CPU/memory/swap `avg`, `min–max`, and sample count.
- **REQ-117**: MUST support zooming via drag-brush with live time preview, 2-finger touch pinch, horizontal touch/button pan (`‹`/`›`), bucket-anchored `+`/`−`, wheel zoom, and reset/double-click reset while pausing auto-overwrites when zoomed.
- **REQ-118**: MUST emit a `startup` lifecycle notification after `Supervisor.Run` binds the shared listener and starts all four workers, containing only non-secret runtime metadata (program, version, PID, and listen address).
- **REQ-119**: MUST emit a `reload` lifecycle notification on `SIGHUP` only after configuration validation, optional listener rebind, and `applyRuntimeSubconfigs` succeed, dispatching with the newly reloaded alerting settings.
- **REQ-120**: MUST emit a `shutdown` lifecycle notification on `SIGTERM` or `SIGINT` before stopping workers, bounded by `min(5s, max(500ms, shutdownTimeout/2))` and canceled immediately on a second termination signal without blocking graceful exit.
- **REQ-121**: MUST honor `alerting:enabled`, bypass hysteresis, cooldown, hourly caps, and `Alerts` entries, clamp Pushover priority `<=0`, use `normal` Web Push urgency with distinct tags, record `recent_events`, and redact secrets (`CTN-020`).
- **REQ-122**: MUST extend embedded Web UI foreground fallback notifications in `src/web/assets/app.js` additively to emit deduplicated browser notifications for `startup`, `reload`, and `shutdown` events alongside `firing`, `resolved`, and `repeat`.
- **REQ-123**: MUST define canonical section `auto_update` with `enabled` (Selection `yes`/`no`, default `yes`) and `check-interval-sec` (Integer `60..86400`, default `300`) preserving sparse default pruning.
- **REQ-124**: MUST query `https://proxy.golang.org/<escaped-module>/@latest` with a bounded HTTP timeout and `User-Agent: systemmonitor/<version>`, comparing versions via tolerant tuple parsing (`REQ-047`) after waiting one interval.
- **REQ-125**: MUST skip installation with a warning log on non-Linux hosts (`CTN-009`) and verify Linux target directory writability compatible with `NoNewPrivileges=true` (`DES-117`) before building.
- **REQ-126**: MUST resolve the `go` binary from `PATH` with standard Linux fallbacks (`/usr/local/go/bin/go`, `/usr/bin/go`, `/snap/bin/go`) and build `cmd/systemmonitor` and `cmd/sysmon` at `@v<latest>` via `proxy.golang.org`.
- **REQ-127**: MUST verify staged `systemmonitor` and `sysmon` binaries are non-empty and match expected module package paths via `debug/buildinfo.ReadFile` before atomically replacing binaries in the executable directory.
- **REQ-128**: MUST guard against concurrent updates, preserve existing binaries on any failure, clean staging directories unconditionally, and keep the service running on error until the next tick.
- **REQ-129**: MUST update `auto_update:enabled` and `auto_update:check-interval-sec` live on `SIGHUP` without changing PID and cancel any in-flight update immediately on service shutdown (`TimeoutStopSec=20`).
- **REQ-130**: MUST emit a bounded, second-signal-abortable synchronous `update` lifecycle notification (`EventUpdate`) via Pushover and Web Push with non-secret version and PID details, clamped priority `<=0`, and tag `systemmonitor:service:lifecycle:update`.
- **REQ-131**: MUST after atomic binary replacement log the update, send the `update` lifecycle notification, stop all workers, flush the purged database, release the PID file, and exit `75`.
- **REQ-132**: MUST emit deduplicated foreground browser fallback notifications for `update` events in `src/web/assets/app.js` alongside `startup`, `reload`, and `shutdown`.
- **REQ-133**: MUST define in section `monitoring` scalar parameters `checks-file` (String, default `""`), `systemd-units-enabled`, `http-tls-enabled`, `dns-enabled` (Selection `yes`/`no`, default `yes`), and `*-interval-sec` (Integer `1..3600`, defaults `15`/`30`/`30`).
- **REQ-134**: MUST resolve an empty `monitoring:checks-file` to `$HOME/.config/systemmonitor/checks.json`, treating an absent file as a valid empty checks specification and rejecting malformed JSON or invalid targets.
- **REQ-135**: MUST execute `MultiProbeModule.ProbeAll` under bounded per-module timeout and panic recovery, recording per-check `Checks`, synthesizing aggregate `LastSample` (`running` iff all checks healthy), and forwarding each non-`SkipAlerting` sample independently to alerting.
- **REQ-136**: MUST probe every configured systemd unit or timer via `systemctl is-active` in `systemd_units`, emitting one sample per unit (`key: systemd_units:<unit>`) healthy iff stdout equals `active`.
- **REQ-137**: MUST probe every configured HTTP/HTTPS endpoint in `http_tls`, checking expected HTTP status codes, optional body substring, and TLS certificate validity and `min_tls_expiry_days`, emitting `latency_ms`, `status_code`, and `tls_days_remaining` metrics.
- **REQ-138**: MUST support optional `resolve_addr` in `http_tls` to dial a specified `host:port` while preserving URL host and TLS SNI without requiring client private keys, enabling live mTLS enforcement checks.
- **REQ-139**: MUST probe every configured DNS check in `dns` (`system`, `udp`, or `tcp`), verifying expected IPv4/IPv6 addresses or non-empty answers and emitting per-check `latency_ms` (`key: dns:<name>`).
- **REQ-140**: MUST reload `monitoring:checks-file`, checks content, and per-module toggles and intervals live on `SIGHUP`, keeping prior active checks intact on parse or validation error without changing PID.
- **REQ-141**: MUST expose additive per-check `checks` arrays in `GET /api/v1/monitoring` and `GET /api/v1/status` and render per-check status badges and details in the embedded Web UI without secrets.
- **REQ-142**: MUST define in section `monitoring` parameters `sockets-enabled`, `network-enabled`, `sysctl-enabled`, `disk-enabled` (Selection `yes`/`no`, default `yes`) and `*-interval-sec` (Integer `1..3600`, defaults `30`/`30`/`60`/`60`).
- **REQ-143**: MUST validate `sockets`, `network`, `sysctl`, and `disk` check sections in `checks.json`, rejecting invalid protocols, ports, IP/CIDR values, path traversal in sysctl keys, invalid mount paths, or out-of-range thresholds.
- **REQ-144**: MUST probe required TCP/UDP listeners (exact bind address or `loopback_only` rejecting non-loopback binds on the same port) and forbidden listening ports in `sockets`, emitting one sample per rule (`key: sockets:<name>`).
- **REQ-145**: MUST probe configured interface UP state and IPv4 addresses plus longest-prefix-match IPv4 egress route devices from `/proc/net/route` in `network`, emitting one sample per rule (`key: network:<name>`).
- **REQ-146**: MUST probe configured kernel `/proc/sys/` keys (supporting single-segment `*` wildcards such as `net.ipv4.conf.*.rp_filter`) in `sysctl`, emitting one sample per rule (`key: sysctl:<name>`).
- **REQ-147**: MUST probe configured mount points in `disk`, reporting `used_percent`, `free_bytes`, and `total_bytes` metrics (`key: disk:<name>`) and marking unhealthy when `used_percent > max_used_percent` or `free_bytes < min_free_bytes`.
- **REQ-148**: MUST define in section `monitoring` parameters `ntp-enabled`, `files-enabled` (Selection `yes`/`no`, default `yes`) and `ntp-interval-sec`, `files-interval-sec` (Integer `1..3600`, defaults `60`/`60`).
- **REQ-149**: MUST validate `ntp` and `files` sections in `checks.json`, rejecting invalid offset bounds, relative file paths, unsupported modes, negative `max_age_sec`, or empty JSON assertion field paths.
- **REQ-150**: MUST probe Linux kernel NTP synchronization via read-only `Adjtimex` in `ntp`, emitting `offset_ms`, `max_error_ms`, and `synced` metrics (`key: ntp:kernel`) and flagging unsynchronized or over-threshold offsets.
- **REQ-151**: MUST probe configured file rules (`must_exist`, `must_not_exist`, `json_status`) in `files`, verifying freshness (`max_age_sec` on `mtime` or JSON RFC3339/Unix timestamp) and dot-path JSON equality or numeric bounds (`key: files:<name>`).
- **REQ-152**: MUST define in section `monitoring` parameters `certificates-enabled` (Selection `yes`/`no`, default `yes`), `certificates-interval-sec` (Integer `1..3600`, default `300`), and `certificates-warn-days` (Integer `1..3650`, default `7`).
- **REQ-153**: MUST fail-closed validate `certificates` in `checks.json`: unique `name`, `source` (`tls`/`pem_file`), exclusive `tls` (`target`, `server_name`, `timeout_sec` `1..60`, `insecure_skip_verify`) or clean absolute `pem_file` `path`, `warn_days` (`0..3650`), and `skip_alerting`.
- **REQ-154**: MUST probe `tls` targets via `tls.Client` (TLS 1.2+, SNI), extracting leaf X.509 even when expired before chain verification, emitting `certificates:<name>`, `CertificateInfo`, metrics (`days_remaining`, `not_after_unix`, `warn_days`, `expiring`, `expired`), and status.
- **REQ-155**: MUST probe `pem_file` paths reading at most 256 KiB for the first `CERTIFICATE` PEM block without reading private keys, classifying `valid`, `expiring` (`0 < days <= warn_days`), `expired`, or `error`.
- **REQ-156**: MUST alert `expiring` certificates with hysteresis (`REQ-081`), guarantee distinct `expired` escalation even while `StateFiring` with `repeat-interval-sec == 0`, deduplicate steady `expired` samples, and emit `resolved` upon renewal.
- **REQ-157**: MUST expose additive `certificates` check metadata on `/api/v1/monitoring` and `/api/v1/status` and display `#certificates-card` (status, UTC expiry, remaining days) on the dashboard only when enabled with configured checks.

- **REQ-158**: MUST expose `POST /api/v1/push/test` accepting bounded JSON with a stored subscription endpoint and delivering one server-generated test notification to every registered subscription.
- **REQ-159**: MUST distinguish per-channel acceptance, partial failure, total failure, disabled Web Push, and missing or expired requesting subscription in the test response without exposing subscription data, credentials, or raw provider detail.
- **REQ-160**: MUST provide a Send Test Notification button beside the Web Push toggle, enabled only when the browser is subscribed and Web Push is available, with accessible per-channel feedback and duplicate clicks blocked during sending.
- **REQ-161**: MUST deliver the test notification through the Pushover account whenever both Pushover credentials are configured, independently of `alerting:enabled`, with priority clamped to `0` or lower.
- **REQ-162**: MUST display `#auth-banner` with re-authentication and mTLS client-certificate guidance and a `#auth-reload-btn` reload trigger whenever any dashboard fetch returns HTTP `401` or `403`, avoiding generic config or unreachable errors.
- **REQ-163**: MUST hide `#auth-banner` automatically once a subsequent `./api/v1/status` fetch succeeds with HTTP `2xx`, without throwing uncaught script errors on HTTP `401` or `403` responses.
- **REQ-164**: MUST pass `credentials: "same-origin"` alongside `cache: "no-cache"` on every Service Worker `install` precache `fetch` request in `sw.js` while preserving existing cache-first and network-first behavior.

## 4. Test Requirements
- **TST-001**: MUST verify REQ-001 and REQ-039 by running the CLI with no arguments and with `--help`, including Service Commands; pass iff stdout equals the 3.2 template with `(x.y.z)` replaced by the current version.
- **TST-002**: MUST verify REQ-002 by invoking `--ver` and asserting the three-row aligned report prints and the fetches execute even with an unexpired cache file.
- **TST-003**: MUST verify exact Linux upgrade commands and environments for both channels and force modes plus removal of both installed commands.
- **TST-004**: MUST verify non-Linux warnings and manual commands without executing upgrades or removing binaries.
- **TST-005**: MUST verify REQ-007, REQ-008, and REQ-009 with a mocked Go proxy endpoint: absent cache triggers one request; unexpired cache triggers none; timeout equals 2 seconds.
- **TST-006**: MUST verify REQ-010, REQ-011, REQ-012, and REQ-013 by mocking a newer-release response; pass iff bright green output prints and the cache holds four fields with idle-time equal to check time plus 3600.
- **TST-007**: MUST verify REQ-014 and REQ-015 by mocking an HTTP 503 response; pass iff a bright red error message prints and cache idle-time equals attempt time plus 86400.
- **TST-008**: MUST verify `--print` and `--info` against complete golden outputs covering all canonical schema sections (without `rest_server:host` or `rest_server:port`) under `Application_Configuration` with stale-schema tolerance.
- **TST-009**: MUST verify tree structural invariants and table alignment: real-node edges match schema topology and every detail line carries its owner prefix.
- **TST-010**: MUST exercise all six configuration commands with isolated HOME, verifying round trips, schema output and unknown path diagnostics with status 1.
- **TST-011**: MUST verify REQ-026 and REQ-041 by asserting the version-check notifications render with the hardcoded bright green and bright red ANSI prefixes from the embedded color JSON.
- **TST-012**: MUST verify DES-015 and CTN-010 by parsing `.github/workflows/release-golang.yml` and asserting every `uses:` pin meets the Node24-or-later runtime constraint with no fallback variable present.
- **TST-013**: MUST verify REQ-027 through REQ-031 with mocked Go proxy and GitHub payloads: exact aligned rows, `unknown (<reason>)` rows plus red notes on failures, and cache deltas driven only by the Go proxy outcome.
- **TST-014**: MUST verify both develop aliases, forced variants, matching manual commands and absence of upgrades for standalone modifiers.
- **TST-015**: MUST verify master ancestry and tag checks gate proxy indexing while canonical tags trigger GitHub releases on all branches.
- **TST-016**: MUST run scripts/build.sh twice from identical cleaned states and verify exactly three distribution files with valid checksums after each run.
- **TST-017**: MUST verify DES-026 through DES-038 by executing `./scripts/pre-release-check.sh`; pass iff exit code is 0 and `git status --porcelain --ignored` equals the pre-execution baseline.
- **TST-018**: MUST verify DES-027, DES-034, and DES-035 in an isolated repository copy with an injected failing tool; pass iff exit code is non-zero, the diagnostic names the failed phase, and no generated artifacts remain.
- **TST-019**: MUST verify with git check-ignore that target/ and Go coverage output are ignored.
- **TST-020**: MUST verify DES-041 by parsing `.github/workflows/release-golang.yml` and asserting every `runs-on` value equals `ubuntu-24.04` and no `ubuntu-latest` label remains.
- **TST-021**: MUST verify that only scripts/build.sh builds the tagged source in the release workflow and pre-release checks are absent.
- **TST-022**: MUST run cleanup twice in a temporary repository, confirming generated targets disappear, the second run removes nothing and dist/, tracked content and user files survive.
- **TST-023**: MUST verify build cleanup precedes compilation and all three lifecycle scripts omit destructive Git commands.
- **TST-024**: MUST verify table glyphs, rounded corners and single and double separators against the required rendering.
- **TST-025**: MUST verify disabled checks skip requests and cache writes while default, missing and malformed configurations allow checks.
- **TST-026**: MUST verify REQ-045 by asserting `--ver` fetches Go proxy and GitHub and refreshes the cache even when `disable-version-check` is `yes`.
- **TST-027**: MUST verify REQ-046 with an unwritable cache directory in an isolated `$HOME`: the CLI still dispatches, exits 0, and prints no traceback.
- **TST-028**: MUST verify REQ-047 with a mocked Go proxy version carrying a non-integer suffix (e.g. `9.9.9rc1`): no error note prints and comparison uses leading integers.
- **TST-029**: MUST verify launcher failure without go and exact read-only delegation with all arguments.
- **TST-030**: MUST verify the go.mod language version satisfies DES-057.
- **TST-031**: MUST verify exactly the two expected commands share one dispatcher.
- **TST-032**: MUST verify DES-059 and DES-060 by parsing `README.md`: upgrade rows match the mandated argv and no schema-empty or configurable-color claims remain.
- **TST-035**: MUST verify every galias rule captures only versions matching the compiled Go Version.
- **TST-036**: MUST derive installed version expectations from the compiled Version constant.
- **TST-037**: MUST derive mock versions compared by the automatic check from Version to tolerate release bumps.
- **TST-038**: MUST verify build uploads dist, release depends on build, restores dist and attaches dist/*.
- **TST-039**: MUST verify DES-089 by parsing `.gitignore` and running `git check-ignore -v --no-index`; pass iff the negation rules `!dist/` and `!dist/**/*` are present and `dist/` artifacts are not ignored.
- **TST-040**: MUST verify DES-091 through DES-099 by parsing README.md; pass iff every level-1 heading is immediately followed by its TODO line(s) carrying the mandated instructions.
- **TST-041**: MUST verify DES-100 by scanning README.md outside fenced code blocks, headings, and HTML element lines; pass iff no sentence-continuation line break (line-wrap) remains.
- **TST-042**: MUST verify isolated empty bootstrap, default reads, sparse validation, non-default persistence, default pruning and unset operations yielding an empty object.
- **TST-043**: MUST verify DES-039, DES-103, and DES-104 by executing `scripts/pre-release-check.sh` with a `cli-usereq`-less `PATH` and with a non-zero-exiting stub: pass iff both runs abort non-zero naming the static-source-check phase.
- **TST-044**: MUST verify REQ-054 through REQ-059 and DES-108 through DES-109 by testing CLI `--get`, `--set`, `--unset`, `--print`, and `--info` for schema parameters, boundary rejections, and unknown `rest_server:host`/`port` rejection.
- **TST-045**: MUST verify DES-110 and REQ-062 by testing PID file creation, decimal PID content, concurrent lock rejection, stale PID overwrite, and `os.SameFile`-checked removal on exit.
- **TST-046**: MUST verify DES-111 and REQ-063 by testing syslog logger creation and structured fallback logging when syslog is disabled or unavailable.
- **TST-047**: MUST verify DES-106 and REQ-070 by reading synthetic `/proc` fixtures for `/proc/loadavg`, `/proc/stat`, `/proc/meminfo`, and `/proc/uptime` and asserting computed CPU and memory metrics.
- **TST-048**: MUST verify DES-112, DES-119, REQ-060, and REQ-061 on one ephemeral loopback port, validating stdout application URL (`http://<ip>:<port>`), all four worker states, thread separation, HTTP 503 unavailability, and panic recovery.
- **TST-049**: MUST verify REQ-064 by sending `SIGHUP` with invalid and valid updates, asserting error resilience, active-config preservation, single-listener rebind to a new port, and rollback on bind failure.
- **TST-050**: MUST verify REQ-065 by sending `SIGUSR1` and asserting all four workers stop and restart under the same PID with incremented restart counters.
- **TST-051**: MUST verify REQ-066 and REQ-067 by testing graceful shutdown on `SIGTERM` (exit `0`, PID removed) and hard restart on `SIGUSR2` (exit `75`, PID removed).
- **TST-052**: MUST verify DES-107, DES-113, DES-114, REQ-068, REQ-069, and REQ-071 through the single shared endpoint by querying `/`, `/app.js`, `/style.css`, `/config.json`, and `/api/v1/{health,status,threads,system}` including CORS preflight headers.
- **TST-053**: MUST verify REQ-007 for `--serve` by asserting service startup skips the interactive stdout automatic version check.
- **TST-054**: MUST verify PRJ-011, CTN-015, DES-115 through DES-118, REQ-072, and REQ-073 in an isolated sandbox with mocked `systemctl` and temporary `XDG_CONFIG_HOME`, testing unit content, install, and idempotent uninstall.
- **TST-055**: MUST verify `REQ-074` through `REQ-077` by testing CLI `--get`, `--set`, `--unset`, `--print`, `--info`, negative integer priorities (`-1`, `-2`), bounds validation, and updated configuration tree goldens.
- **TST-056**: MUST verify `CTN-018` and `CTN-019` via automated Go package/AST tests confirming zero new third-party dependencies, no `src/monitoring` import of `src/alerting`, and exclusive alerting-side Pushover dispatch.
- **TST-057**: MUST verify `DES-120`, `DES-121`, and `REQ-078` through `REQ-080` with mocked `CommandRunner` covering all canonical `systemctl` states, non-zero exit stdout parsing, degraded failed-unit listing, probe timeouts, and panic recovery.
- **TST-058**: MUST verify `DES-122` and `REQ-081` through `REQ-084` with deterministic clocks covering enter/exit hysteresis, recovery counter resets, steady-state deduplication, cooldown suppression, repeat reminders, hourly rate cap, and recovery gating.
- **TST-059**: MUST verify `CTN-020`, `CTN-021`, `DES-123`, `REQ-085`, and `REQ-086` with `httptest.Server` covering form fields, priority `2` (`retry=60`, `expire=1800`), missing-credential skips, HTTP/network failure resilience, and credential redaction in errors and logs.
- **TST-060**: MUST verify `DES-124`, `DES-125`, and `REQ-087` by running supervised `monitoring` and `alerting` workers (`StateRunning`), verifying end-to-end sample-to-Pushover flow, live `SIGHUP` reload propagation, `SIGUSR1` restart, and clean shutdown.
- **TST-061**: MUST verify `DES-126`, `CTN-020`, and `REQ-088` via REST tests on `/api/v1/monitoring`, `/api/v1/alerts`, `/api/v1/status`, and `/config.json` asserting schema fields, `pushover_configured` boolean, and zero secret leakage.
- **TST-062**: MUST verify `DES-126`, `CTN-016`, and `REQ-088` via `node tests/web_ui_test.js` asserting embedded Web UI rendering of monitoring modules, alerting state, recent events, and absence of external URLs or secrets.
- **TST-063**: MUST verify `REQ-089` and `REQ-090` by testing CLI `--get`, `--set`, `--unset`, `--print`, `--info`, state-path default resolution, and updated golden files for `alerting:web-push-*` parameters.
- **TST-064**: MUST verify `DES-127`, `REQ-090`, and `REQ-091` by testing `WebPushStore` VAPID key generation, reload persistence, `0600` permissions, subscription deduplication, and endpoint removal in ephemeral temp directories.
- **TST-065**: MUST verify `DES-128`, `CTN-018`, `CTN-020`, and `REQ-094` by verifying ES256 VAPID JWT signatures, `aes128gcm` payload decryption round-trip, `404`/`410` pruning, and secret redaction via `httptest.Server`.
- **TST-066**: MUST verify `DES-129`, `REQ-085`, `REQ-086`, and `REQ-091` by testing parallel Pushover and Web Push dispatch, channel fault isolation, combined `skipped` behavior, and live `SIGHUP` Web Push reload.
- **TST-067**: MUST verify `DES-114`, `DES-130`, `DES-131`, `REQ-068`, `REQ-069`, and `REQ-097` across `/`, direct `/index.html` (200), `/style.css`, `/app.js`, `/manifest.webmanifest`, `/sw.js`, `/favicon.ico`, `/icons/*`, root `/apple-touch-icon*.png`, `no-store`/`immutable` headers, and `OPTIONS` CORS.
- **TST-068**: MUST verify `REQ-088`, `REQ-092`, `REQ-093`, and `CTN-020` via REST tests on `/api/v1/push/{config,subscribe,unsubscribe}` and `/api/v1/status` checking validation, persistence, subscriber count, and zero secret exposure.
- **TST-069**: MUST verify `DES-132`, `REQ-071`, `REQ-095` through `REQ-098`, and `CTN-016` via `node tests/web_ui_test.js` covering theme persistence, compact buttons, mobile tabs, relative `./` iOS/precomposed icons, SW precache/fetch, and Web Push controls.
- **TST-070**: MUST verify `REQ-099` and `REQ-100` by testing CLI `--get`, `--set`, `--unset`, `--print`, `--info`, bounds validation, default database path resolution, and updated configuration tree goldens.
- **TST-071**: MUST verify `CTN-022`, `DES-133`, `DES-134`, `DES-135`, `REQ-101`, `REQ-103`, and `REQ-104` via unit tests covering recording, binary-search queries, gzip-JSON atomic round-trip, `0600` permissions, retention purging, dirty-skip, and `-race` concurrency.
- **TST-072**: MUST verify `REQ-102` via unit and supervisor tests covering clean startup on missing database file and startup error without corrupt-file modification on malformed database files.
- **TST-073**: MUST verify `DES-136`, `REQ-104`, `REQ-105`, and `REQ-106` via supervisor lifecycle tests covering boot reload, periodic flush, live `SIGHUP` database reload, `SIGTERM` final flush, `SIGUSR1` flush/restart, and four-worker `Threads()` preservation.
- **TST-074**: MUST verify `REQ-107` via CLI tests checking `--get`, `--set`, `--unset`, `--print`, `--info`, bounds validation (`1..3600`, `yes`/`no`), `LoadServiceConfig`, and updated golden configuration trees.
- **TST-075**: MUST verify `DES-137`, `DES-138`, `REQ-108`, `REQ-109`, and `REQ-111` via `tests/monitoring_test.go` covering stdlib-only isolation, CPU/memory/swap clamping, three-series batch storage, error handling, alerting suppression, and independent per-module scheduling.
- **TST-076**: MUST verify `DES-139` and `REQ-108` through `REQ-111` via supervisor end-to-end tests covering dedicated differential CPU/memory/swap capture into `storage.Store`, historical queries, live `SIGHUP` cadence/toggle reload, and disk persistence across shutdown.
- **TST-077**: MUST verify `DES-140`, `REQ-112`, `REQ-113`, and `CTN-020` in `tests/web_test.go` covering preset windows, Unix/RFC3339 bounds, CPU/memory/swap bucket aggregation, empty/legacy swap buckets, 400 errors, CORS/`no-store` headers, and zero secrets.
- **TST-078**: MUST verify end-to-end `Supervisor` through `THR:main#tcp-entrypoint` and `THR:main#rest-server` `GET /api/v1/monitoring/history` queries (preset and zoomed `from`/`to`, CPU/memory/swap series) against real `storage.Store` data in `tests/service_test.go`.
- **TST-079**: MUST verify `DES-141`, `DES-142`, `REQ-071`, `REQ-114` through `REQ-117`, `CTN-016`, and `CTN-020` via `node tests/web_ui_test.js` covering Swap hero card, three-series SVG histogram, zoom/pan, brush, tooltip, polling, and legacy IDs.
- **TST-080**: MUST verify `DES-143` and `REQ-121` in `tests/alerting_test.go` covering `startup`/`reload`/`shutdown` parallel dispatch, priority clamping, `normal` Web Push urgency and tags, cap/hysteresis bypass, disabled/unconfigured handling, fault isolation, and redaction.
- **TST-081**: MUST verify `DES-144`, `REQ-118` through `REQ-120`, and `REQ-122` in `tests/service_test.go` and `tests/web_ui_test.js` covering startup, valid/failed `SIGHUP`, bounded/aborted `SIGTERM` shutdown, `SIGUSR2` exit `75`, and UI fallback deduplication.
- **TST-082**: MUST verify `REQ-123` and `TST-008` in `tests/cli_test.go` covering `auto_update` CLI `--get`, `--set`, `--unset`, `--print`, `--info`, bounds (`60..86400`), `LoadServiceConfig`, and updated golden files.
- **TST-083**: MUST verify `CTN-023`, `DES-145`, `DES-147`, and `REQ-124` through `REQ-128` in `tests/updater_test.go` covering proxy check, version comparison, non-Linux skip, staging, `buildinfo`, atomic replacement, failures, and cancellation.
- **TST-084**: MUST verify `DES-148`, `REQ-130`, and `REQ-132` in `tests/alerting_test.go` and `tests/web_ui_test.js` covering `EventUpdate` parallel Pushover/Web Push delivery, secret redaction, priority clamping, tag, and UI fallback.
- **TST-085**: MUST verify `PRJ-020`, `DES-146`, `REQ-129`, and `REQ-131` in `tests/service_test.go` covering live `SIGHUP` reload, end-to-end update notification, DB flush, PID release, exit `75`, and four-worker `Threads()`.
- **TST-086**: MUST verify `REQ-133`, `REQ-134`, `DES-150`, and `TST-008` in `tests/cli_test.go` and `tests/monitoring_test.go` covering CLI parameters, golden trees, absent/valid/invalid `checks.json`, and unknown-field rejection.
- **TST-087**: MUST verify `CTN-024`, `DES-149`, `DES-151`, `REQ-135`, and `REQ-136` in `tests/monitoring_test.go` covering stdlib-only isolation, `MultiProbeModule` dispatch, panic recovery, aggregate `LastSample`, and mocked `systemd_units` active/inactive/timeout states.
- **TST-088**: MUST verify `DES-152`, `REQ-137`, and `REQ-138` in `tests/monitoring_test.go` using `httptest.NewTLSServer` covering HTTP status matching, body matching, `resolve_addr` SNI override, TLS expiry thresholds, and mTLS 400 status verification.
- **TST-089**: MUST verify `DES-153` and `REQ-139` in `tests/monitoring_test.go` using in-process UDP and TCP DNS servers on loopback covering expected IP matching, mismatch failure, empty answer failure, and system resolver mode.
- **TST-090**: MUST verify `DES-154`, `DES-155`, `REQ-140`, and `REQ-141` in `tests/service_test.go`, `tests/web_test.go`, and `tests/web_ui_test.js` covering multi-key alerting, live `SIGHUP` checks reload/rollback, REST `checks` exposure, and Web UI sub-check rendering.
- **TST-091**: MUST verify `REQ-142`, `REQ-143`, `DES-160`, and `TST-008` in `tests/cli_test.go` and `tests/monitoring_checks_test.go` covering CLI parameters, golden trees, valid/invalid `checks.json` sections, and path-traversal rejection.
- **TST-092**: MUST verify `CTN-025`, `DES-156`, `DES-157`, `REQ-144`, and `REQ-145` in `tests/monitoring_checks_test.go` with synthetic `/proc/net/{tcp,tcp6,udp,udp6,route}` fixtures covering required listeners, loopback-only violations, forbidden ports, interface checks, and longest-prefix-match routing.
- **TST-093**: MUST verify `DES-158`, `DES-159`, `REQ-146`, and `REQ-147` in `tests/monitoring_checks_test.go` with synthetic `/proc/sys` trees and mocked `Statfs` covering exact/wildcard sysctl checks, threshold breaches, and disk metric reporting.
- **TST-094**: MUST verify `PRJ-022`, `DES-160`, and live `SIGHUP` reload of `sockets`, `network`, `sysctl`, and `disk` checks in `tests/service_test.go` with independent per-key alerting and REST `/api/v1/monitoring` exposure.
- **TST-095**: MUST verify `REQ-148`, `REQ-149`, `DES-163`, and `TST-008` in `tests/cli_test.go` and `tests/monitoring_checks_test.go` covering CLI parameters, golden trees, and valid/invalid `ntp` and `files` `checks.json` validation.
- **TST-096**: MUST verify `CTN-026`, `DES-161`, `DES-162`, `REQ-150`, and `REQ-151` in `tests/monitoring_checks_test.go` covering mocked `Adjtimex` synced/unsynced/offset states and `files` existence, absence, mtime freshness, JSON timestamp freshness, and field assertions.
- **TST-097**: MUST verify `PRJ-023`, `DES-163`, and live `SIGHUP` reload of `ntp` and `files` checks in `tests/service_test.go` with independent alerting and `skip_alerting` suppression.
- **TST-098**: MUST verify `REQ-152`, `REQ-153`, `DES-166`, and `TST-008` in `tests/cli_test.go` and `tests/monitoring_checks_test.go` covering CLI parameters, golden trees, bounds validation, and fail-closed `certificates` `checks.json` validation.
- **TST-099**: MUST verify `CTN-027`, `DES-164`, `DES-165`, `REQ-154`, and `REQ-155` in `tests/monitoring_checks_test.go` covering `tls` and `pem_file` valid, expiring, expired, not-yet-valid, untrusted, oversized, and error probes with injected clocks.
- **TST-100**: MUST verify `DES-167`, `REQ-156`, and `PRJ-024` in `tests/alerting_test.go` and `tests/service_test.go` covering `expiring` hysteresis, `expiring` to `expired` escalation bypassing cooldown, steady-state deduplication, renewal recovery, and `SIGHUP` reload.
- **TST-101**: MUST verify `DES-168`, `REQ-157`, `CTN-016`, and `CTN-020` in `tests/web_test.go` and `tests/web_ui_test.js` covering `/api/v1/monitoring` and `/api/v1/status` metadata plus `#certificates-card` conditional visibility, status pills, and UTC rendering.
- **TST-102**: MUST verify `DES-169`, `REQ-158`, `REQ-159`, and `REQ-161` with simulated Web Push and Pushover services covering fan-out to every stored subscription, request validation, provider rejection, partial and total failure, expired subscription pruning, and secret-free responses.
- **TST-103**: MUST verify `REQ-160` with dashboard tests covering subscription gating, request deduplication, per-channel feedback rendering, and accessible sending, acceptance, and failure feedback.
- **TST-104**: MUST verify `REQ-162`, `REQ-163`, and `REQ-164` in `tests/web_ui_test.js` covering HTTP `401`/`403` across config, status, history, and push fetches, banner reload and recovery, and SW precache credentials.
