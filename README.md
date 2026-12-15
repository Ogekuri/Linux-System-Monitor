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

# githubtemplatego / templatego (0.2.0)
TODO: Once you have renamed the template using scripts/rename-me.sh, update and complete this README.md following the TODO instructions.

TODO: Update the badges and descriptions in this section to reflect the final application's purpose and functionality, without changing the formatting or structure. Keep the menu sections as they are.

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.22+">
  <img src="https://img.shields.io/github/v/release/Ogekuri/GitHub-Template-Go?style=flat-square" alt="GitHub release">

  <img src="https://img.shields.io/badge/license-GPL--3.0-491?style=flat-square" alt="License: GPL-3.0">
  <img src="https://img.shields.io/badge/platform-Linux-6A7EC2?style=flat-square&logo=terminal&logoColor=white" alt="Platforms">
</p>
<p align="center">
<strong>GitHub template for Go app</strong><br>One command-line interface, two executable names, and a shared JSON configuration. Install a tagged release through the Go module proxy or test the latest development branch directly from GitHub.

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

- Run the same commands as `githubtemplatego` or `templatego`.
- Compare the installed version with the Go module proxy and GitHub Releases.
- Upgrade from a stable tag or from the `develop` branch on Linux.
- Inspect configuration values, see examples and change settings atomically.
- Build checksummed binaries and source archives with one script.

# Quick Start
TODO: Complete this section with a paragraph with the information needed for the immediate bring-up of the application to simplify first-time use. The described process must follow the flow: Installation -> Configuration -> Execution. Instructions must be clear and simple: OMIT all optional configuration details (which will go in the User's Guide).

Install both commands from a tagged release. Add the Go binary directory to your PATH. The default configuration works immediately.

```bash
GOPROXY=https://proxy.golang.org go install github.com/Ogekuri/GitHub-Template-Go/cmd/githubtemplatego@latest github.com/Ogekuri/GitHub-Template-Go/cmd/templatego@latest
githubtemplatego --help
templatego --print
```

# Requirements
TODO: Complete this section with a list of prerequisites necessary for installing, configuring, or running the application, including dependencies on third-party applications or external services.

- Go 1.22 or later for installing, upgrading, uninstalling or building from source.
- Git for direct development installs and repository tooling.
- HTTPS access to the Go proxy, Go checksum database and GitHub for downloads and online checks.
- Linux for automatic upgrades and removal. Other systems display manual instructions.
- Bash and GNU tools for repository scripts. The pre-release script also requires `cli-usereq`.

# User's Guide
TODO: Complete this section with a description of detail in depth the installation, execution, and removal mechanisms of the application (Install/Uninstall). Include in this section all advanced configuration and customization aspects not described in the Quick Start.

## Install a stable release

```bash
GOPROXY=https://proxy.golang.org go install github.com/Ogekuri/GitHub-Template-Go/cmd/githubtemplatego@latest github.com/Ogekuri/GitHub-Template-Go/cmd/templatego@latest
```

The executables go in `go env GOBIN` when configured. Otherwise Go uses the first directory from `go env GOPATH` followed by `/bin`, typically `$HOME/go/bin`. For a standalone installation, verify the release checksums with `sha256sum -c SHA256SUMS`, unpack the matching binary bundle and put its `bin` directory on PATH.

## Install from GitHub for development

```bash
GOPROXY=direct go install github.com/Ogekuri/GitHub-Template-Go/cmd/githubtemplatego@develop github.com/Ogekuri/GitHub-Template-Go/cmd/templatego@develop
githubtemplatego --upgrade --develop
```

Both commands resolve the head of the GitHub `develop` branch directly. Use `--upgrade` alone to return to the stable channel.

## Run locally from the repository

```bash
./scripts/githubtemplatego.sh --help
go run ./cmd/templatego --info
go install ./cmd/...
```

The launcher runs `go run -mod=readonly ./cmd/githubtemplatego` from the repository root with your arguments. The first run may download dependencies.

## Command reference

The full help screen (printed by `--help` or by running the tool with no arguments):

```text
Usage: githubtemplatego [command] [options] (0.2.0)

Management Commands:
  --upgrade   - Reinstall githubtemplatego on Linux; print manual command elsewhere.
  --uninstall - Uninstall githubtemplatego on Linux; print manual command elsewhere.
  --ver       - Print the githubtemplatego version.
  --version   - Print the githubtemplatego version.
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
| `--upgrade` | `GOPROXY=https://proxy.golang.org go install github.com/Ogekuri/GitHub-Template-Go/cmd/githubtemplatego@latest github.com/Ogekuri/GitHub-Template-Go/cmd/templatego@latest` |
| `--upgrade --force` | `GOPROXY=https://proxy.golang.org go install -a -modcacherw github.com/Ogekuri/GitHub-Template-Go/cmd/githubtemplatego@latest github.com/Ogekuri/GitHub-Template-Go/cmd/templatego@latest` |
| `--upgrade --develop` | `GOPROXY=direct go install github.com/Ogekuri/GitHub-Template-Go/cmd/githubtemplatego@develop github.com/Ogekuri/GitHub-Template-Go/cmd/templatego@develop` |
| `--upgrade --develop --force` | `GOPROXY=direct go install -a -modcacherw github.com/Ogekuri/GitHub-Template-Go/cmd/githubtemplatego@develop github.com/Ogekuri/GitHub-Template-Go/cmd/templatego@develop` |

`--dev` is an alias of `--develop`. Forced installs use a fresh temporary `GOMODCACHE` and rebuild dependencies. The CLI removes the temporary cache after installation. On other platforms it prints the corresponding manual command.

### Uninstall

Run `githubtemplatego --uninstall` on Linux. It checks both Go binaries' package paths before deleting either file. Configuration and cache files remain in place. For a manually unpacked release, delete the two binaries from the directory where you installed them.

## Configuration

### Configuration file

The global configuration lives at `$HOME/.config/githubtemplatego/config.json`. The first configuration command creates an empty JSON object. Only overrides are stored. Setting a default or unsetting a value removes the override. Updates are validated and saved atomically. No project-local configuration layer exists.

### Configuration schema

| Section | Parameter | Type | Allowed values | Default | Description |
| --- | --- | --- | --- | --- | --- |
| `version_check` | `disable-version-check` | Selection | `no`, `yes` | `no` | Disable the automatic online version check executed before argument parsing; `--ver` and `--version` stay active. |

### Configuration commands

Configuration paths are case-sensitive, colon-separated canonical tokens (`Section`, `Section:Parameter`); the schema defines the `version_check` section holding the `disable-version-check` Selection parameter.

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
githubtemplatego --print
githubtemplatego --info
githubtemplatego --print-raw

# Read, change, and restore the automatic version-check switch.
githubtemplatego --get version_check:disable-version-check
githubtemplatego --set version_check:disable-version-check yes
githubtemplatego --unset version_check:disable-version-check
```

On any configuration failure the tool exits with code `1`, prints a diagnostic on stderr, and emits nothing on stdout.

### Notification colors (hardcoded)

Notification colors are not configurable. All colors live in one embedded internal JSON document in `src/cli/colors.json`:

- `notifications` assigns the new-version color `bright_green` (ANSI SGR 92) and the error color `bright_red` (ANSI SGR 91).
- `palette` maps every color token to its ANSI SGR prefix: `bright_green` (92), `bright_red` (91), `bright_yellow` (93), `bright_blue` (94), `bright_magenta` (95), `bright_cyan` (96), `bright_white` (97).

Both colors drive the version-check notifications; no CLI option, configuration parameter, or environment variable can alter them. Likewise the version-check endpoint, timeout, and idle-delays are hardcoded and are not part of the configuration schema.

# Documentation
TODO: Complete this section with all information that cannot be placed in the other sections due to requirement incompatibilities (e.g., architectural notes, design, etc.). Information must be well-organized into logical sub-sections (H2, H3), in the most appropriate order and following documentation best practices.

## Automatic version check

On every invocation the tool runs an online new-version check **before** argument parsing. The check is throttled by an idle-time cache:

- Cache file: `$HOME/.cache/githubtemplatego/check_version_idle-time.json`.
- The HTTPS request to `https://proxy.golang.org/<escaped-module>/@latest` runs only when the cache file is absent or the cached idle-time has elapsed (2-second timeout).
- A successful check refreshes the cache with a 3600-second idle-delay; a failed check (HTTP 429, 503, timeout, network error) reports a bright red error note and backs off with an 86400-second idle-delay.
- Setting `version_check:disable-version-check` to `yes` skips the automatic check entirely (no request, no cache write); an absent or malformed configuration file keeps the check enabled.
- `--ver` and `--version` bypass the gate and always query both sources (the Go module proxy and `https://api.github.com/repos/Ogekuri/GitHub-Template-Go/releases/latest`), regardless of the switch.

## Repository tooling scripts

- `scripts/clean.sh` removes generated target directories and coverage files while preserving the tracked release files in `dist/`.
- `scripts/build.sh` cleans first, then produces a host binary bundle, a source archive and `SHA256SUMS` under `dist/`.
- `scripts/pre-release-check.sh` verifies source, shell scripts, tests and a temporary build, then compares the repository status with its initial state.

## Release automation

Create canonical tags such as `v0.1.3` **only on master** and match the `Version` constant in `src/cli/core.go`. Public Go proxies can discover tags independently of GitHub Actions, so a stable tag on another branch could also be selected by `@latest`. Keep development builds on the untagged `develop` branch.

The [release workflow](.github/workflows/release-golang.yml) checks the version, runs `scripts/build.sh` on the tagged commit and attaches all three assets to the GitHub release. When the commit belongs to master, it requests indexing through `GOPROXY=https://proxy.golang.org go list -m "$module@$GITHUB_REF_NAME"`. A new module must be publicly accessible before installation through the proxy.

## Using this repository as a template

Run the following command in a fresh copy. Pass either `owner/repository` or a bare repository name with `--owner`. The publish name labels the release workflow independently of the executable name.

```bash
./scripts/rename-me.sh --description "Example CLI" --program examplecli --shortname excli --repository example/example-cli --publishname example-cli --author "Example Author"
```

The script updates module paths, imports, commands, tests and documentation. It leaves itself available for review. Rebuild `dist/` in the new Git repository before distributing the renamed application.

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
