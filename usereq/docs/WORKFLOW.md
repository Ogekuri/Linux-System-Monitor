# githubtemplatego Runtime Workflow

## Execution Units Index

| ID | Type | Parent process | Role | Entrypoint(s) | Defining file(s) |
| --- | --- | --- | --- | --- | --- |
| `PROC:main` | Process | Shell or launcher | Check versions and dispatch commands | `main`, `cli.Run` | `cmd/githubtemplatego/main.go`, `cmd/templatego/main.go`, `src/cli/core.go` |
| `PROC:go-manage` | Process | `PROC:main` | Install both programs or locate installed executables on Linux | External Go toolchain | `src/cli/management.go` |

No explicit threads detected. The Go runtime manages its own threads.

## Execution Units

### PROC:main

**Entrypoints** — Both command packages pass arguments and standard streams to `cli.Run` and exit with its status. The command packages are outside the shared source tree.

**Lifecycle** — One invocation checks the version gate before parsing commands. A version report bypasses the gate and takes precedence over help. Help takes precedence over upgrades, removal and configuration commands. Unrecognized commands display help.

**Internal Call-Trace Tree**

- `Run(...)`: `Resolve home and initialize the HTTP client, clock, streams and process runner` [`src/cli/core.go`]
  - `dispatch(...)`: `Choose one command and return its exit status` [`src/cli/core.go`]
    - `checkDisabled(...)`: `Read the switch without creating configuration files` [`src/cli/config.go`]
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
      - `validate(...)`: `Check stored sections, parameters and selection values` [`src/cli/config.go`]
        - `unknown(...)`: `List unknown keys` [`src/cli/config.go`]
        - `sectionNames(...)`: `Read schema section names` [`src/cli/config.go`]
        - `names(...)`: `Read parameter names` [`src/cli/config.go`]
        - `jsonType(...)`: `Describe a type mismatch` [`src/cli/config.go`]
        - `compact(...)`: `Encode invalid values for diagnostics` [`src/cli/config.go`]
      - `resolve(...)`: `Resolve section and parameter tokens` [`src/cli/config.go`]
        - `sectionNames(...)`: `List sections` [`src/cli/config.go`]
        - `names(...)`: `List parameters` [`src/cli/config.go`]
      - `effective(...)`: `Read resolved values for get` [`src/cli/config.go`]
      - `compact(...)`: `Encode JSON output` [`src/cli/config.go`]
      - `render(...)`: `Build a full or selected configuration tree` [`src/cli/render.go`]
        - `effective(...)`: `Resolve values or documentation defaults` [`src/cli/config.go`]
        - `printNode(...)`: `Describe the current selection` [`src/cli/render.go`]
          - `compact(...)`: `Quote selection values` [`src/cli/config.go`]
          - `table(...)`: `Measure and format selection rows` [`src/cli/render.go`]
        - `infoNode(...)`: `Describe valid values and example commands` [`src/cli/render.go`]
          - `compact(...)`: `Encode the default` [`src/cli/config.go`]
          - `table(...)`: `Measure and format documentation rows` [`src/cli/render.go`]
        - `write(...)`: `Recursively write node and detail lines` [`src/cli/render.go`]
      - `update(...)`: `Set or reset a section or parameter` [`src/cli/config.go`]
        - `prune(...)`: `Remove defaults and empty sections` [`src/cli/config.go`]
        - `validate(...)`: `Recheck the sparse object using the validation subtree above` [`src/cli/config.go`]
      - `persist(...)`: `Commit a validated mutation atomically` [`src/cli/config.go`]
    - `fail(...)`: `Write a diagnostic and return one` [`src/cli/core.go`]

Package initialization calls `proxyURL(...)` to escape uppercase letters in the module path and loads the embedded notification palette from `src/cli/colors.json`. Both declarations are in `src/cli/version_check.go`.

**External boundaries** — Go runtime, operating system, standard streams, filesystem, HTTP transport, Unicode display-width library and the Go executable.

### PROC:go-manage

**Entrypoint** — The external `go` executable selected from PATH.

**Lifecycle** — On Linux, upgrades run one `go install` for both commands. Removal uses `go env -json GOBIN GOPATH` to find the installation directory. The parent waits for completion and checks the result.

**Internal Call-Trace Tree** — No internal functions. The external process starts in `upgrade(...)` or `uninstall(...)` in `src/cli/management.go`.

**External boundaries** — Go module proxy, checksum database, GitHub repository and local toolchain directories.

## Communication Edges

| Direction | Mechanism | Endpoint or channel | Payload | Declaration files |
| --- | --- | --- | --- | --- |
| Shell -> PROC:main | Process arguments | Both executables | Flags, paths and values | `cmd/githubtemplatego/main.go`, `cmd/templatego/main.go`, `src/cli/core.go` |
| PROC:main -> Shell | Standard streams and exit | stdout, stderr, status | Help, notifications, reports, JSON, trees or diagnostics | `src/cli/core.go`, `src/cli/management.go`, `src/cli/config.go`, `src/cli/render.go`, `src/cli/version_check.go` |
| PROC:main -> Go proxy | HTTPS GET | `https://proxy.golang.org/<escaped-module>/@latest` | JSON response with `Version` | `src/cli/version_check.go` |
| PROC:main -> GitHub | HTTPS GET | `https://api.github.com/repos/Ogekuri/GitHub-Template-Go/releases/latest` | JSON response with `tag_name` | `src/cli/version_check.go` |
| PROC:main -> filesystem | Read and write | `$HOME/.cache/githubtemplatego/check_version_idle-time.json` | Epoch and UTC strings for the last check and next eligible check | `src/cli/version_check.go` |
| PROC:main -> filesystem | Read and atomic replacement | `$HOME/.config/githubtemplatego/config.json` | Sparse configuration JSON | `src/cli/config.go` |
| PROC:main -> PROC:go-manage | Child process | `go install` | Both packages at `@latest` through the Go proxy or `@develop` directly, optional fresh cache | `src/cli/management.go` |
| PROC:go-manage -> PROC:main | Captured stdout and exit status | `go env` | JSON with GOBIN and GOPATH | `src/cli/management.go` |
| PROC:main -> filesystem | Build metadata read and removal | GOBIN or first GOPATH bin directory | Verified installed binaries | `src/cli/management.go` |
