# Files Structure
```
.
└── src
    ├── cli
    │   ├── config.go
    │   ├── core.go
    │   ├── management.go
    │   ├── management_test.go
    │   ├── render.go
    │   └── version_check.go
    ├── service
    │   ├── config.go
    │   ├── pidfile.go
    │   ├── supervisor.go
    │   └── syslog.go
    ├── sysinfo
    │   └── metrics.go
    └── web
        ├── assets
        │   └── app.js
        ├── http_server.go
        └── rest_server.go
```

# config.go | Go | 675L | 36 symbols | 1 imports | 54 comments
> Path: `src/cli/config.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L1-34)
- type `type paramKind int` `priv` (L20)

### struct `type parameter struct` `priv` (L28-34)

### struct `type section struct` `priv` (L36-39)

- const `var schema = []section{` `priv` (L47)
- @satisfies DES-010 DES-108 REQ-042 REQ-054 REQ-055 REQ-056 REQ-057 CTN-017
### fn `func asInt(v any) (int, bool)` `priv` (L139-154)
- @brief Convert an integer or integral float64 JSON value to int.
- @satisfies DES-108

### method `func (p parameter) isDefault(value any) bool` `priv` (L158-167)
- @brief Check whether a raw value equals the parameter schema default.
- @satisfies DES-101 DES-108 REQ-049 REQ-050

### method `func (p parameter) validateValue(sectionName string, value any) error` `priv` (L171-193)
- @brief Validate one JSON-decoded parameter value against schema constraints.
- @satisfies DES-108 REQ-053 REQ-054 REQ-055 REQ-056 REQ-057

### method `func (p parameter) parseCLIValue(raw string) (any, error)` `priv` (L197-215)
- @brief Parse one CLI string value into the parameter schema type.
- @satisfies DES-108 REQ-017 REQ-054 REQ-055 REQ-056 REQ-057

### fn `func compact(v any) string` `priv` (L219-226)
- @brief Encode one JSON value without HTML escaping.
- @satisfies REQ-016

- const `var buf bytes.Buffer` `priv` (L220)
### fn `func jsonType(v any) string` `priv` (L230-245)
- @brief Name the JSON type in a validation error.
- @satisfies REQ-023

### fn `func sectionNames() []string` `priv` (L249-255)
- @brief List valid configuration sections in schema order.
- @satisfies DES-010

- const `var names []string` `priv` (L250)
### method `func (s section) names() []string` `priv` (L259-265)
- @brief List valid parameter names for a section.
- @satisfies DES-010

- const `var names []string` `priv` (L260)
### fn `func unknown(obj object, valid []string) string` `priv` (L269-281)
- @brief List unexpected JSON keys in lexical order.
- @satisfies REQ-053

- const `var extra []string` `priv` (L270)
### fn `func validate(root object) error` `priv` (L285-310)
- @brief Reject unknown members and invalid typed values.
- @satisfies DES-108 REQ-053

### fn `func prune(root object)` `priv` (L314-337)
- @brief Remove default-valued parameters, normalize integers, and omit empty sections.
- @satisfies REQ-049 REQ-050 REQ-051 DES-101 DES-108

### method `func (s section) effective(root object) object` `priv` (L341-374)
- @brief Resolve stored overrides against schema defaults.
- @satisfies DES-108 REQ-016 REQ-053

### fn `func resolve(path string) (*section, *parameter, error)` `priv` (L378-404)
- @brief Resolve a colon-separated section or parameter path.
- @satisfies REQ-022 DES-058

### fn `func validSurrogates(data []byte) bool` `priv` (L410-430)
- @brief Check paired UTF-16 escapes in syntactically valid JSON.
- @satisfies REQ-023

### fn `func load(path string, data []byte) (object, error)` `priv` (L434-450)
- @brief Decode a UTF-8 configuration document with an object root.
- @satisfies REQ-023

- const `var payload any` `priv` (L438)
### fn `func checkDisabled(path string) bool` `priv` (L454-465)
- @brief Read the check switch without initializing storage.
- @satisfies REQ-043 REQ-044

### fn `func LoadServiceConfig(path, home, xdgRuntimeDir string) (service.Config, error)` (L475-518)
- @brief Load and validate service runtime settings from the canonical JSON file.
- @details Treats a missing configuration file as an empty object with schema defaults; rejects invalid JSON, unknown keys, or invalid runtime settings.
- @param path Path to $HOME/.config/systemmonitor/config.json.
- @param home Resolved user home directory for fallback PID file resolution.
- @param xdgRuntimeDir Optional XDG_RUNTIME_DIR environment variable value.
- @return Validated service.Config or a descriptive error.
- @satisfies DES-058 DES-108 DES-119 REQ-053 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 REQ-064

### fn `func persist(path string, root object) error` `priv` (L522-552)
- @brief Sync a temporary file before replacing the configuration.
- @satisfies DES-014 REQ-017 REQ-018

### fn `func bootstrap(path string) error` `priv` (L556-564)
- @brief Create absent configuration storage as an empty object.
- @satisfies REQ-052

### fn `func usage(flag string) string` `priv` (L568-582)
- @brief Generate command examples from the configuration schema.
- @satisfies REQ-023

### fn `func update(root object, s *section, p *parameter, values []string) error` `priv` (L586-613)
- @brief Apply a set or reset operation and validate the sparse result.
- @satisfies DES-101 DES-108

- const `var replacement any` `priv` (L595)
### fn `func configure(path, flag string, args []string, out io.Writer) error` `priv` (L617-675)
- @brief Validate command arity and execute one configuration handler.
- @satisfies REQ-016 REQ-017 REQ-018 REQ-019 REQ-020 REQ-021 REQ-023

- const `var s *section` `priv` (L647)
- const `var p *parameter` `priv` (L648)
- const `var fields []string` `priv` (L663)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|1-34||
|`cli.paramKind`|type|priv|20||
|`parameter`|struct|priv|28-34|type parameter struct|
|`section`|struct|priv|36-39|type section struct|
|`schema`|const|priv|47||
|`asInt`|fn|priv|139-154|func asInt(v any) (int, bool)|
|`isDefault`|method|priv|158-167|func (p parameter) isDefault(value any) bool|
|`validateValue`|method|priv|171-193|func (p parameter) validateValue(sectionName string, valu...|
|`parseCLIValue`|method|priv|197-215|func (p parameter) parseCLIValue(raw string) (any, error)|
|`compact`|fn|priv|219-226|func compact(v any) string|
|`buf`|const|priv|220||
|`jsonType`|fn|priv|230-245|func jsonType(v any) string|
|`sectionNames`|fn|priv|249-255|func sectionNames() []string|
|`names`|const|priv|250||
|`names`|method|priv|259-265|func (s section) names() []string|
|`names`|const|priv|260||
|`unknown`|fn|priv|269-281|func unknown(obj object, valid []string) string|
|`extra`|const|priv|270||
|`validate`|fn|priv|285-310|func validate(root object) error|
|`prune`|fn|priv|314-337|func prune(root object)|
|`effective`|method|priv|341-374|func (s section) effective(root object) object|
|`resolve`|fn|priv|378-404|func resolve(path string) (*section, *parameter, error)|
|`validSurrogates`|fn|priv|410-430|func validSurrogates(data []byte) bool|
|`load`|fn|priv|434-450|func load(path string, data []byte) (object, error)|
|`payload`|const|priv|438||
|`checkDisabled`|fn|priv|454-465|func checkDisabled(path string) bool|
|`LoadServiceConfig`|fn|pub|475-518|func LoadServiceConfig(path, home, xdgRuntimeDir string) ...|
|`persist`|fn|priv|522-552|func persist(path string, root object) error|
|`bootstrap`|fn|priv|556-564|func bootstrap(path string) error|
|`usage`|fn|priv|568-582|func usage(flag string) string|
|`update`|fn|priv|586-613|func update(root object, s *section, p *parameter, values...|
|`replacement`|const|priv|595||
|`configure`|fn|priv|617-675|func configure(path, flag string, args []string, out io.W...|
|`s`|const|priv|647||
|`p`|const|priv|648||
|`fields`|const|priv|663||


---

# core.go | Go | 134L | 7 symbols | 1 imports | 19 comments
> Path: `src/cli/core.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L2-38)
- const `const Version = "0.2.0"` (L23)
  - @brief Identify the installed release.
  - @details Updated together with script headers and README by galias.
  - @satisfies DES-072 REQ-002 REQ-012

### struct `type application struct` `priv` (L32-38)

### fn `func Run(args []string, out, stderr io.Writer) int` (L48-61)
- @brief Process a single CLI invocation.
- @details Scans arguments in linear time and accesses the user's configuration and version cache.
- @param args Command arguments excluding the executable.
- @param out Destination for responses and notifications.
- @param stderr Destination for diagnostics.
- @return Zero for success, one for CLI failures, 75 for service hard restart, or the installer exit status.
- @satisfies PRJ-003 PRJ-004 PRJ-005 PRJ-006 PRJ-010 DES-003 DES-004 CTN-005 CTN-006 REQ-048 REQ-060

### method `func (a application) dispatch(args []string) int` `priv` (L65-104)
- @brief Apply version gating and command precedence.
- @satisfies REQ-001 REQ-002 REQ-007 REQ-034 REQ-038 REQ-043 REQ-045 REQ-060

### method `func (a application) serve(configPath string) int` `priv` (L108-127)
- @brief Load configuration and run the supervised service runtime.
- @satisfies PRJ-010 REQ-007 REQ-060 REQ-064

### method `func (a application) fail(err error) int` `priv` (L131-134)
- @brief Write a diagnostic and return failure.
- @satisfies REQ-023

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|2-38||
|`cli.Version`|const|pub|23||
|`application`|struct|priv|32-38|type application struct|
|`Run`|fn|pub|48-61|func Run(args []string, out, stderr io.Writer) int|
|`dispatch`|method|priv|65-104|func (a application) dispatch(args []string) int|
|`serve`|method|priv|108-127|func (a application) serve(configPath string) int|
|`fail`|method|priv|131-134|func (a application) fail(err error) int|


---

# management.go | Go | 136L | 9 symbols | 1 imports | 11 comments
> Path: `src/cli/management.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L1-49)
- const `const help = `Usage: systemmonitor [command] [options] (` + Version + `)` `priv` (L15)
  - @satisfies REQ-001 REQ-039
- method `func (a application) manual(flag, command string) int` `priv` (L43-49)
  - @brief Print non-Linux installation or removal instructions.
  - @satisfies REQ-004 REQ-006 REQ-033

- const `const proxy = "https://proxy.golang.org"` `priv` (L51)
### method `func (a application) upgrade(develop, force bool) int` `priv` (L56-93)
- @brief Install both executable names from one revision.
- @satisfies REQ-003 REQ-004 REQ-032 REQ-033 REQ-035 REQ-036 REQ-037 CTN-009 DES-005

- const `var exit *exec.ExitError` `priv` (L86)
### method `func (a application) uninstall() int` `priv` (L99-136)
- @brief Verify both binary identities before removing installed commands.
- @satisfies REQ-005 REQ-006 CTN-009 DES-005

- const `var env struct{ GOBIN, GOPATH string }` `priv` (L107)
- const `var paths []string` `priv` (L118)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|1-49||
|`cli.help`|const|priv|15||
|`cli.manual`|method|priv|43-49|func (a application) manual(flag, command string) int|
|`proxy`|const|priv|51||
|`upgrade`|method|priv|56-93|func (a application) upgrade(develop, force bool) int|
|`exit`|const|priv|86||
|`uninstall`|method|priv|99-136|func (a application) uninstall() int|
|`env`|const|priv|107||
|`paths`|const|priv|118||


---

# management_test.go | Go | 126L | 5 symbols | 1 imports | 3 comments
> Path: `src/cli/management_test.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L1-94)
- fn `func TestManagementCommands(t *testing.T)` (L17-94)
  - @satisfies TST-003 TST-004 TST-014 REQ-003 REQ-004 REQ-006 REQ-032 REQ-033 REQ-034 REQ-035 REQ-036 REQ-037
- const `var out, diagnostic bytes.Buffer` `priv` (L30)

### fn `func TestDisplayWidthAndVersionTuples(t *testing.T)` (L97-107)
- @satisfies TST-009 TST-024 TST-028 REQ-047 DES-013

### fn `func TestAtomicFailure(t *testing.T)` (L110-126)
- @satisfies DES-014 REQ-017 REQ-018

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|1-94||
|`cli.TestManagementCommands`|fn|pub|17-94|func TestManagementCommands(t *testing.T)|
|`cli.out`|const|priv|30||
|`TestDisplayWidthAndVersionTuples`|fn|pub|97-107|func TestDisplayWidthAndVersionTuples(t *testing.T)|
|`TestAtomicFailure`|fn|pub|110-126|func TestAtomicFailure(t *testing.T)|


---

# render.go | Go | 213L | 11 symbols | 1 imports | 10 comments
> Path: `src/cli/render.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L1-43)
- fn `func table(headers []string, rows [][]string) []string` `priv` (L13-43)
  - @brief Measure terminal cells and draw a rectangular table.
  - @satisfies DES-013 DES-053 DES-054 DES-055 DES-056 DES-102

### struct `type node struct` `priv` (L45-49)

### method `func (n node) write(b *strings.Builder, prefix string)` `priv` (L53-65)
- @brief Emit node details and descendants with the owning prefix.
- @satisfies DES-012

### method `func (p parameter) printNode(value any) node` `priv` (L69-103)
- @brief Mark the current value and default state for any schema parameter kind.
- @satisfies DES-109 REQ-019

- const `var rows [][]string` `priv` (L78)
### method `func (p parameter) infoNode(sectionName string) node` `priv` (L107-167)
- @brief Describe constraints and shell examples for one parameter.
- @satisfies DES-109 REQ-020

- const `var rows [][]string` `priv` (L117)
### fn `func render(payload object, selected *section, param *parameter, info bool) string` `priv` (L171-213)
- @brief Build the requested configuration subtree.
- @satisfies DES-012 DES-109 REQ-019 REQ-020

- const `var child node` `priv` (L189)
- const `var b strings.Builder` `priv` (L205)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|1-43||
|`cli.table`|fn|priv|13-43|func table(headers []string, rows [][]string) []string|
|`node`|struct|priv|45-49|type node struct|
|`write`|method|priv|53-65|func (n node) write(b *strings.Builder, prefix string)|
|`printNode`|method|priv|69-103|func (p parameter) printNode(value any) node|
|`rows`|const|priv|78||
|`infoNode`|method|priv|107-167|func (p parameter) infoNode(sectionName string) node|
|`rows`|const|priv|117||
|`render`|fn|priv|171-213|func render(payload object, selected *section, param *par...|
|`child`|const|priv|189||
|`b`|const|priv|205||


---

# version_check.go | Go | 190L | 18 symbols | 1 imports | 22 comments
> Path: `src/cli/version_check.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L1-29)
- const `var colorJSON []byte` `priv` (L20)
- const `var colors = func() struct{ Notifications, Palette map[string]string }` `priv` (L23)
  - @satisfies REQ-026 REQ-040 REQ-041
- const `var c struct{ Notifications, Palette map[string]string }` `priv` (L24)

### method `func (a application) notify(key, message string) error` `priv` (L33-36)
- @brief Write one colored notification followed by a reset.
- @satisfies DES-008 REQ-026

### fn `func proxyURL() string` `priv` (L41-51)
- @brief Escape the module path for the Go proxy protocol.
- @satisfies REQ-009

- const `var path strings.Builder` `priv` (L42)
- struct `type source struct{ name, url, accept, key string }` `priv` (L53)
### method `func (a application) fetch(s source) (string, error)` `priv` (L62-90)
- @brief Query one version source and extract its JSON field.
- @satisfies CTN-006 REQ-009 REQ-028 REQ-029

- const `var payload map[string]any` `priv` (L81)
### fn `func networkError(err error) error` `priv` (L94-100)
- @brief Distinguish timeouts from other transport errors.
- @satisfies REQ-014

- const `var e net.Error` `priv` (L95)
### fn `func trimVersion(v string) string` `priv` (L104-109)
- @brief Remove one optional tag prefix.
- @satisfies REQ-029

### fn `func versionTuple(v string) []uint64` `priv` (L113-125)
- @brief Parse leading digits of each version component.
- @satisfies REQ-047

### fn `func idle(path string, now int64) bool` `priv` (L129-137)
- @brief Skip checks before the cached deadline.
- @satisfies REQ-008

- const `var cache map[string]any` `priv` (L131)
### method `func (a application) saveCache(path string, success bool)` `priv` (L141-152)
- @brief Store the UTC check time and next eligible check.
- @satisfies REQ-010 REQ-011 REQ-013 REQ-015 REQ-031 REQ-046 CTN-007

### method `func (a application) checkVersions(report bool) error` `priv` (L156-190)
- @brief Check the module proxy and optionally report both sources.
- @satisfies REQ-002 REQ-007 REQ-012 REQ-014 REQ-027 REQ-030 REQ-045 DES-006 DES-007 CTN-008

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|1-29||
|`cli.colorJSON`|const|priv|20||
|`cli.colors`|const|priv|23||
|`cli.c`|const|priv|24||
|`notify`|method|priv|33-36|func (a application) notify(key, message string) error|
|`proxyURL`|fn|priv|41-51|func proxyURL() string|
|`path`|const|priv|42||
|`source`|struct|priv|53|type source struct{ name, url, accept, key string }|
|`fetch`|method|priv|62-90|func (a application) fetch(s source) (string, error)|
|`payload`|const|priv|81||
|`networkError`|fn|priv|94-100|func networkError(err error) error|
|`e`|const|priv|95||
|`trimVersion`|fn|priv|104-109|func trimVersion(v string) string|
|`versionTuple`|fn|priv|113-125|func versionTuple(v string) []uint64|
|`idle`|fn|priv|129-137|func idle(path string, now int64) bool|
|`cache`|const|priv|131||
|`saveCache`|method|priv|141-152|func (a application) saveCache(path string, success bool)|
|`checkVersions`|method|priv|156-190|func (a application) checkVersions(report bool) error|


---

# config.go | Go | 112L | 7 symbols | 1 imports | 38 comments
> Path: `src/service/config.go`

## Imports
```
import (
```

## Definitions

### mod `package service` `priv` (L2-26)

### struct `type Config struct` (L17-26)
- @brief Carry validated service, shared TCP entry-point, and REST CORS runtime settings.
- @details Constructed by the CLI configuration loader and reloaded on SIGHUP and SIGUSR1.
- @satisfies DES-105 DES-119 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059

### fn `func DefaultConfig(home, xdgRuntimeDir string) Config` (L35-46)
- @brief Construct default service settings.
- @details Binds the single shared TCP/IP entry-point listener to 127.0.0.1:8080 with 15s shutdown timeout.
- @param home User home directory for fallback PID path resolution.
- @param xdgRuntimeDir Optional XDG_RUNTIME_DIR environment value.
- @return Default Config instance.
- @satisfies CTN-017 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059

### fn `func ResolvePIDFile(configured, home, xdgRuntimeDir string) string` (L56-64)
- @brief Resolve the effective PID file path.
- @details Complexity: O(1). Side effects: none.
- @param configured Explicit pid-file value from configuration (may be empty).
- @param home User home directory path.
- @param xdgRuntimeDir Value of XDG_RUNTIME_DIR (may be empty).
- @return Resolved absolute or configured PID file path.
- @satisfies REQ-058

### fn `func ResolveCORSOrigin(configured, listenHost string, listenPort int) string` (L74-79)
- @brief Resolve the effective CORS Access-Control-Allow-Origin value.
- @details Complexity: O(1). Side effects: none.
- @param configured Explicit cors-origin value from configuration (may be empty).
- @param listenHost Shared TCP/IP entry-point listen host.
- @param listenPort Shared TCP/IP entry-point listen port.
- @return Resolved CORS origin string.
- @satisfies REQ-059

### method `func (c Config) ListenAddr() string` (L86-88)
- @brief Format the shared TCP/IP entry-point bind address.
- @details Uses net.JoinHostPort to support IPv4 and IPv6 literals.
- @return Formatted host:port address string.
- @satisfies DES-119 REQ-056

### method `func (c Config) Validate() error` (L95-112)
- @brief Validate runtime service configuration invariants.
- @details Checks PID file, listen host presence, port range (0..65535), shutdown timeout bounds, and syslog facility.
- @return Nil if valid, or a descriptive validation error.
- @satisfies DES-119 REQ-054 REQ-055 REQ-056 REQ-057

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`service`|mod|priv|2-26||
|`Config`|struct|pub|17-26|type Config struct|
|`DefaultConfig`|fn|pub|35-46|func DefaultConfig(home, xdgRuntimeDir string) Config|
|`ResolvePIDFile`|fn|pub|56-64|func ResolvePIDFile(configured, home, xdgRuntimeDir strin...|
|`ResolveCORSOrigin`|fn|pub|74-79|func ResolveCORSOrigin(configured, listenHost string, lis...|
|`ListenAddr`|method|pub|86-88|func (c Config) ListenAddr() string|
|`Validate`|method|pub|95-112|func (c Config) Validate() error|


---

# pidfile.go | Go | 117L | 7 symbols | 1 imports | 26 comments
> Path: `src/service/pidfile.go`

## Imports
```
import (
```

## Definitions

### mod `package service` `priv` (L1-20)

### struct `type PIDFile struct` (L16-20)
- @brief Manage a flock-locked PID file across the service lifetime.
- @details Keeps the locked file descriptor open until Release verifies identity via os.SameFile.
- @satisfies DES-105 DES-110 REQ-062

### fn `func AcquirePIDFile(path string, pid int) (*PIDFile, error)` (L29-68)
- @brief Acquire an exclusive PID file lock and persist the decimal PID.
- @details Rejects duplicate running instances on EWOULDBLOCK/EAGAIN; overwrites stale PID files and fsyncs.
- @param path Filesystem path of the PID file.
- @param pid Process ID to record (uses os.Getpid() when <= 0).
- @return Locked PIDFile handle or an error if another instance holds the lock.
- @satisfies CTN-014 DES-110 REQ-062

### method `func (p *PIDFile) Path() string` (L75-80)
- @brief Return the PID file path.
- @details Complexity: O(1). Side effects: none.
- @return Filesystem path string.
- @satisfies DES-110

### method `func (p *PIDFile) PID() int` (L87-92)
- @brief Return the recorded PID.
- @details Complexity: O(1). Side effects: none.
- @return Integer PID.
- @satisfies DES-110

### method `func (p *PIDFile) Release() error` (L99-117)
- @brief Safely remove and unlock the PID file on service exit.
- @details Compares os.File.Stat against os.Stat via os.SameFile before unlinking. Idempotent on repeated calls.
- @return Error if unlock or close fails.
- @satisfies DES-110 REQ-066 REQ-067

- const `var removeErr error` `priv` (L106)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`service`|mod|priv|1-20||
|`PIDFile`|struct|pub|16-20|type PIDFile struct|
|`AcquirePIDFile`|fn|pub|29-68|func AcquirePIDFile(path string, pid int) (*PIDFile, error)|
|`Path`|method|pub|75-80|func (p *PIDFile) Path() string|
|`PID`|method|pub|87-92|func (p *PIDFile) PID() int|
|`Release`|method|pub|99-117|func (p *PIDFile) Release() error|
|`removeErr`|const|priv|106||


---

# supervisor.go | Go | 1049L | 25 symbols | 1 imports | 82 comments
> Path: `src/service/supervisor.go`

## Imports
```
import (
```

## Definitions

### mod `package service` `priv` (L1-79)
- const `const dispatchQueueCapacity = 64` `priv` (L57)
  - @brief Enumerate supervised worker lifecycle states.
  - @details Reported in REST API snapshots and logged on transitions.
  - @satisfies DES-112 REQ-061
- type `type ConfigLoader func() (Config, error)` (L63)
  - @brief Supply live configuration reloading to the supervisor.
  - @details Injected by the CLI package to avoid circular imports.
  - @satisfies REQ-064 REQ-065

### struct `type Options struct` (L69-79)
- @brief Configure supervisor version, initial config, hooks, and signal injection.
- @details Optional Signals, OnReady, and WorkerHooks enable deterministic testing without global state.
- @satisfies DES-105 DES-112 REQ-060

### struct `type responseTracker struct` `priv` (L81-84)

### method `func (rt *responseTracker) WriteHeader(code int)` (L87-90)
- @brief Record that HTTP response headers have been committed.

### method `func (rt *responseTracker) Write(p []byte) (int, error)` (L93-96)
- @brief Record implicit header commit on first body write.

### struct `type dispatchJob struct` `priv` (L98-103)

### struct `type workerSlot struct` `priv` (L105-110)

### struct `type Supervisor struct` (L116-136)
- @brief Coordinate one shared TCP/IP listener, four supervised goroutines, and signal-driven lifecycle transitions.
- @details Thread-safe implementation of web.StatusProvider with mutex-protected worker registry, channel dispatch, and WaitGroup tracking.
- @satisfies PRJ-010 CTN-005 CTN-014 DES-105 DES-112 DES-119 REQ-060 REQ-061 REQ-064 REQ-065 REQ-066 REQ-067

### fn `func NewSupervisor(opts Options) *Supervisor` (L144-195)
- @brief Construct a new service Supervisor.
- @details Complexity: O(1). Side effects: none until Run is called.
- @param opts Supervisor configuration and optional test hooks.
- @return Initialized Supervisor pointer.
- @satisfies DES-105 DES-112 REQ-060 REQ-061

### method `func (s *Supervisor) Run() int` (L202-278)
- @brief Execute the supervised service lifecycle until terminated.
- @details Acquires the PID lock, binds one shared TCP listener, launches all four workers, handles SIGHUP/SIGUSR1/SIGTERM/SIGINT/SIGUSR2, and cleans up resources.
- @return ExitOK (0) on graceful shutdown, ExitHardRestart (75) on SIGUSR2, or ExitError (1) on startup failure or forced abort.
- @satisfies PRJ-010 DES-110 DES-111 DES-112 DES-119 REQ-060 REQ-061 REQ-062 REQ-063 REQ-064 REQ-065 REQ-066 REQ-067

### method `func (s *Supervisor) AppStatus() web.AppStatusSnapshot` (L285-313)
- @brief Return a thread-safe snapshot of application status.
- @details Complexity: O(1). Side effects: none. Reports the single shared TCP/IP listening address consistently across ListenAddress, HTTPAddress, and RESTAddress.
- @return web.AppStatusSnapshot reflecting live counters and bound listening endpoint.
- @satisfies PRJ-012 DES-119 REQ-069 REQ-071

- const `var lastReload string` `priv` (L294)
### method `func (s *Supervisor) Threads() []web.ThreadSnapshot` (L320-328)
- @brief Return ordered status snapshots for all four supervised workers.
- @details Complexity: O(1) over four workers. Side effects: none.
- @return Slice of four web.ThreadSnapshot entries.
- @satisfies PRJ-012 DES-112 REQ-061 REQ-069

### method `func (s *Supervisor) SystemMetrics() (sysinfo.SystemMetrics, error)` (L335-337)
- @brief Collect host CPU, load, memory, and uptime metrics.
- @details Delegates to sysinfo.Collector.
- @return sysinfo.SystemMetrics snapshot or error.
- @satisfies PRJ-012 DES-106 REQ-070

### method `func (s *Supervisor) CORSOrigin() string` (L344-354)
- @brief Resolve the active CORS origin from current config and the single bound listening address.
- @details Automatically derives http://<bound-addr> when rest_server:cors-origin is empty.
- @return Configured or auto-derived CORS origin string.
- @satisfies REQ-059 REQ-069

### method `func (s *Supervisor) Now() time.Time` (L361-363)
- @brief Return the current UTC timestamp.
- @details Complexity: O(1).
- @return Current time.Time in UTC.
- @satisfies REQ-069

### method `func (s *Supervisor) ListenAddress() string` (L370-374)
- @brief Return the live bound shared TCP/IP entry-point address.
- @details Useful when binding port 0 in tests or inspecting the single runtime endpoint.
- @return Bound host:port string.
- @satisfies DES-119 REQ-056 REQ-068 REQ-069

### method `func (s *Supervisor) HTTPAddress() string` (L381-383)
- @brief Return the live bound HTTP address on the shared listener.
- @details Equivalent to ListenAddress because HTTP and REST share one TCP/IP entry point.
- @return Bound host:port string.
- @satisfies DES-119 REQ-068

### method `func (s *Supervisor) RESTAddress() string` (L390-392)
- @brief Return the live bound REST address on the shared listener.
- @details Equivalent to ListenAddress because HTTP and REST share one TCP/IP entry point.
- @return Bound host:port string.
- @satisfies DES-119 REQ-069

### method `func (s *Supervisor) currentConfig() Config` `priv` (L395-399)
- @brief Return a copy of the active Config under read lock.

### method `func (s *Supervisor) getLogger() *Logger` `priv` (L402-406)
- @brief Return the active Logger under read lock.

### method `func (s *Supervisor) setLogger(l *Logger)` `priv` (L409-417)
- @brief Swap the active Logger safely under write lock.

### method `func (s *Supervisor) setWorkerState(id, state, detail, errMsg string)` `priv` (L421-442)
- @brief Update a worker's observable state and log the transition.
- @satisfies DES-112 REQ-061 REQ-063

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`service`|mod|priv|1-79||
|`service.dispatchQueueCapacity`|const|priv|57||
|`service.ConfigLoader`|type|pub|63||
|`Options`|struct|pub|69-79|type Options struct|
|`responseTracker`|struct|priv|81-84|type responseTracker struct|
|`WriteHeader`|method|pub|87-90|func (rt *responseTracker) WriteHeader(code int)|
|`Write`|method|pub|93-96|func (rt *responseTracker) Write(p []byte) (int, error)|
|`dispatchJob`|struct|priv|98-103|type dispatchJob struct|
|`workerSlot`|struct|priv|105-110|type workerSlot struct|
|`Supervisor`|struct|pub|116-136|type Supervisor struct|
|`NewSupervisor`|fn|pub|144-195|func NewSupervisor(opts Options) *Supervisor|
|`Run`|method|pub|202-278|func (s *Supervisor) Run() int|
|`AppStatus`|method|pub|285-313|func (s *Supervisor) AppStatus() web.AppStatusSnapshot|
|`lastReload`|const|priv|294||
|`Threads`|method|pub|320-328|func (s *Supervisor) Threads() []web.ThreadSnapshot|
|`SystemMetrics`|method|pub|335-337|func (s *Supervisor) SystemMetrics() (sysinfo.SystemMetri...|
|`CORSOrigin`|method|pub|344-354|func (s *Supervisor) CORSOrigin() string|
|`Now`|method|pub|361-363|func (s *Supervisor) Now() time.Time|
|`ListenAddress`|method|pub|370-374|func (s *Supervisor) ListenAddress() string|
|`HTTPAddress`|method|pub|381-383|func (s *Supervisor) HTTPAddress() string|
|`RESTAddress`|method|pub|390-392|func (s *Supervisor) RESTAddress() string|
|`currentConfig`|method|priv|395-399|func (s *Supervisor) currentConfig() Config|
|`getLogger`|method|priv|402-406|func (s *Supervisor) getLogger() *Logger|
|`setLogger`|method|priv|409-417|func (s *Supervisor) setLogger(l *Logger)|
|`setWorkerState`|method|priv|421-442|func (s *Supervisor) setWorkerState(id, state, detail, er...|


---

# syslog.go | Go | 200L | 13 symbols | 1 imports | 53 comments
> Path: `src/service/syslog.go`

## Imports
```
import (
```

## Definitions

### mod `package service` `priv` (L1-23)

### struct `type Logger struct` (L17-23)
- @brief Provide thread-safe syslog and structured fallback logging.
- @details Connects via log/syslog when enabled and falls back cleanly to a structured writer when disabled or unreachable.
- @satisfies CTN-014 DES-105 DES-111 REQ-063

### fn `func ParseFacility(name string) (syslog.Priority, error)` (L31-56)
- @brief Convert a facility name to syslog.Priority.
- @details Supports daemon, user, and local0 through local7. Complexity: O(1).
- @param name Canonical facility name string.
- @return Matching syslog.Priority or a validation error.
- @satisfies DES-111 REQ-055

### fn `func NewLogger(enabled bool, tag, facility string, fallback io.Writer) *Logger` (L67-94)
- @brief Construct a service Logger with syslog and fallback support.
- @details Never fails on unavailable syslog sockets; logs a structured fallback notice instead.
- @param enabled Whether syslog output is requested.
- @param tag Syslog identifier tag (defaults to "systemmonitor" if empty).
- @param facility Canonical facility name (daemon, user, local0..local7).
- @param fallback Fallback io.Writer used when syslog is disabled or unavailable (defaults to os.Stderr).
- @return Initialized Logger pointer.
- @satisfies DES-111 REQ-055 REQ-063

### method `func (l *Logger) UsingSyslog() bool` (L101-108)
- @brief Check if syslog transport is active.
- @details Thread-safe read under mutex.
- @return True when connected to syslog, false when using fallback writer.
- @satisfies DES-111

### method `func (l *Logger) Info(format string, args ...any)` (L116-118)
- @brief Emit an INFO log record.
- @details Writes to syslog when active, falling back to structured output on write failure.
- @param format Printf-style format string.
- @param args Format arguments.
- @satisfies DES-111 REQ-063

### method `func (l *Logger) Warning(format string, args ...any)` (L126-128)
- @brief Emit a WARNING log record.
- @details Writes to syslog when active, falling back to structured output on write failure.
- @param format Printf-style format string.
- @param args Format arguments.
- @satisfies DES-111 REQ-063

### method `func (l *Logger) Error(format string, args ...any)` (L136-138)
- @brief Emit an ERROR log record.
- @details Writes to syslog when active, falling back to structured output on write failure.
- @param format Printf-style format string.
- @param args Format arguments.
- @satisfies DES-111 REQ-063

### method `func (l *Logger) Close() error` (L145-157)
- @brief Release syslog resources cleanly.
- @details Thread-safe and idempotent.
- @return Error from syslog.Writer.Close, if any.
- @satisfies DES-111 REQ-066 REQ-067

### method `func (l *Logger) log(level, format string, args ...any)` `priv` (L161-183)
- @brief Dispatch one formatted message to syslog or fallback writer.
- @satisfies DES-111 REQ-063

- const `var err error` `priv` (L169)
### method `func (l *Logger) writeFallback(level, msg string)` `priv` (L187-191)
- @brief Write one structured fallback record acquiring the logger mutex.
- @satisfies DES-111

### method `func (l *Logger) writeFallbackLocked(level, msg string)` `priv` (L195-200)
- @brief Write one structured fallback record while holding l.mu.
- @satisfies DES-111

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`service`|mod|priv|1-23||
|`Logger`|struct|pub|17-23|type Logger struct|
|`ParseFacility`|fn|pub|31-56|func ParseFacility(name string) (syslog.Priority, error)|
|`NewLogger`|fn|pub|67-94|func NewLogger(enabled bool, tag, facility string, fallba...|
|`UsingSyslog`|method|pub|101-108|func (l *Logger) UsingSyslog() bool|
|`Info`|method|pub|116-118|func (l *Logger) Info(format string, args ...any)|
|`Warning`|method|pub|126-128|func (l *Logger) Warning(format string, args ...any)|
|`Error`|method|pub|136-138|func (l *Logger) Error(format string, args ...any)|
|`Close`|method|pub|145-157|func (l *Logger) Close() error|
|`log`|method|priv|161-183|func (l *Logger) log(level, format string, args ...any)|
|`err`|const|priv|169||
|`writeFallback`|method|priv|187-191|func (l *Logger) writeFallback(level, msg string)|
|`writeFallbackLocked`|method|priv|195-200|func (l *Logger) writeFallbackLocked(level, msg string)|


---

# metrics.go | Go | 341L | 22 symbols | 1 imports | 45 comments
> Path: `src/sysinfo/metrics.go`

## Imports
```
import (
```

## Definitions

### mod `package sysinfo` `priv` (L2-25)

### struct `type LoadAvg struct` (L21-25)
- @brief Represent Linux load average values.
- @details Parsed from the first three floating-point fields of /proc/loadavg.
- @satisfies DES-106 REQ-070

### struct `type CPUStats struct` (L31-37)
- @brief Represent aggregate CPU utilization percentages.
- @details Computed differentially between consecutive /proc/stat snapshots.
- @satisfies DES-106 REQ-070

### struct `type MemoryStats struct` (L43-53)
- @brief Represent host memory and swap utilization.
- @details Parsed from /proc/meminfo KiB counters converted to bytes.
- @satisfies DES-106 REQ-070

### struct `type SystemMetrics struct` (L59-66)
- @brief Aggregate one snapshot of Linux host metrics.
- @details Serialized directly by the REST API system and status endpoints.
- @satisfies PRJ-012 DES-106 REQ-070

### struct `type cpuSample struct` `priv` (L68-73)

### struct `type Collector struct` (L79-84)
- @brief Collect Linux system metrics from a configurable procfs root.
- @details Thread-safe collector storing the previous /proc/stat sample for differential CPU usage.
- @satisfies CTN-005 CTN-014 DES-106 REQ-070

### fn `func NewCollector(procRoot string) *Collector` (L92-97)
- @brief Create a procfs metrics collector.
- @details Complexity: O(1). Side effects: none.
- @param procRoot Filesystem path to procfs; empty string defaults to /proc.
- @return Initialized Collector pointer.
- @satisfies DES-106 REQ-070

### method `func (c *Collector) Collect() (SystemMetrics, error)` (L104-135)
- @brief Gather one complete Linux system metrics snapshot.
- @details Reads four procfs files in O(N) over file lines and updates the stored CPU sample under mutex.
- @return Populated SystemMetrics snapshot or an I/O/parse error.
- @satisfies PRJ-012 DES-106 REQ-070

### method `func (c *Collector) computeCPU(cur cpuSample) CPUStats` `priv` (L139-176)
- @brief Compute differential CPU percentages from consecutive /proc/stat samples.
- @satisfies REQ-070

- const `var dUser, dSystem, dIdle, dTotal uint64` `priv` (L147)
### fn `func readLoadAvg(path string) (LoadAvg, error)` `priv` (L180-202)
- @brief Parse 1m, 5m, and 15m load averages from /proc/loadavg.
- @satisfies REQ-070

### fn `func readCPUSample(path string) (cpuSample, error)` `priv` (L206-244)
- @brief Parse the aggregate cpu counter row from /proc/stat.
- @satisfies REQ-070

- const `var vals [10]uint64` `priv` (L223)
- const `var total uint64` `priv` (L225)
### fn `func readMemInfo(path string) (MemoryStats, error)` `priv` (L248-318)
- @brief Parse RAM and swap counters from /proc/meminfo.
- @satisfies REQ-070

- const `var used uint64` `priv` (L289)
- const `var usedPct float64` `priv` (L293)
- const `var swapUsed uint64` `priv` (L299)
- const `var swapPct float64` `priv` (L303)
### fn `func readUptime(path string) (float64, error)` `priv` (L322-336)
- @brief Parse system uptime in seconds from /proc/uptime.
- @satisfies REQ-070

### fn `func round2(v float64) float64` `priv` (L339-341)
- @brief Round a float to two decimal places.

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`sysinfo`|mod|priv|2-25||
|`LoadAvg`|struct|pub|21-25|type LoadAvg struct|
|`CPUStats`|struct|pub|31-37|type CPUStats struct|
|`MemoryStats`|struct|pub|43-53|type MemoryStats struct|
|`SystemMetrics`|struct|pub|59-66|type SystemMetrics struct|
|`cpuSample`|struct|priv|68-73|type cpuSample struct|
|`Collector`|struct|pub|79-84|type Collector struct|
|`NewCollector`|fn|pub|92-97|func NewCollector(procRoot string) *Collector|
|`Collect`|method|pub|104-135|func (c *Collector) Collect() (SystemMetrics, error)|
|`computeCPU`|method|priv|139-176|func (c *Collector) computeCPU(cur cpuSample) CPUStats|
|`dUser`|const|priv|147||
|`readLoadAvg`|fn|priv|180-202|func readLoadAvg(path string) (LoadAvg, error)|
|`readCPUSample`|fn|priv|206-244|func readCPUSample(path string) (cpuSample, error)|
|`vals`|const|priv|223||
|`total`|const|priv|225||
|`readMemInfo`|fn|priv|248-318|func readMemInfo(path string) (MemoryStats, error)|
|`used`|const|priv|289||
|`usedPct`|const|priv|293||
|`swapUsed`|const|priv|299||
|`swapPct`|const|priv|303||
|`readUptime`|fn|priv|322-336|func readUptime(path string) (float64, error)|
|`round2`|fn|priv|339-341|func round2(v float64) float64|


---

# app.js | JavaScript | 193L | 9 symbols | 0 imports | 0 comments
> Path: `src/web/assets/app.js`

## Definitions

### fn `const byId = (id) => document.getElementById(id)` (L4-18)

### fn `function formatBytes(bytes)` (L6-18)

### fn `function formatDuration(seconds)` (L20-35)

### fn `function updateClock()` (L37-41)

### fn `function stateClass(state)` (L43-54)

### fn `function setBar(id, pct)` (L56-59)

### fn `function renderStatus(data)` (L61-142)

### fn `async function start()` (L144-190)

### fn `async function poll()` (L167-186)

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`byId`|fn||4-18|const byId = (id) => document.getElementById(id)|
|`formatBytes`|fn||6-18|function formatBytes(bytes)|
|`formatDuration`|fn||20-35|function formatDuration(seconds)|
|`updateClock`|fn||37-41|function updateClock()|
|`stateClass`|fn||43-54|function stateClass(state)|
|`setBar`|fn||56-59|function setBar(id, pct)|
|`renderStatus`|fn||61-142|function renderStatus(data)|
|`start`|fn||144-190|async function start()|
|`poll`|fn||167-186|async function poll()|


---

# http_server.go | Go | 60L | 1 symbols | 1 imports | 1 comments
> Path: `src/web/http_server.go`

## Imports
```
import (
```

## Definitions

### mod `package web` `priv` (L2-21)

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`web`|mod|priv|2-21||


---

# rest_server.go | Go | 135L | 6 symbols | 1 imports | 20 comments
> Path: `src/web/rest_server.go`

## Imports
```
import (
```

## Definitions

### mod `package web` `priv` (L1-24)

### struct `type ThreadSnapshot struct` (L14-24)
- @brief Represent a point-in-time worker thread state snapshot.
- @details Returned by /api/v1/threads and embedded in /api/v1/status.
- @satisfies PRJ-012 DES-112 REQ-061 REQ-069

### struct `type AppStatusSnapshot struct` (L30-44)
- @brief Represent a point-in-time service status snapshot.
- @details Returned inside /api/v1/status alongside threads and system metrics.
- @satisfies PRJ-012 REQ-069 REQ-071

### iface `type StatusProvider interface` (L50-56)
- @brief Decouple REST handlers from the concrete supervisor implementation.
- @details All methods must be safe for concurrent HTTP handler invocation.
- @satisfies DES-107 DES-113 REQ-069

### fn `func NewRESTHandler(provider StatusProvider) http.Handler` (L64-115)
- @brief Build the REST API HTTP handler.
- @details Registers GET /api/v1/health, /api/v1/status, /api/v1/threads, and /api/v1/system with CORS and no-store headers.
- @param provider Thread-safe StatusProvider supplying application, thread, and system snapshots.
- @return Configured http.Handler.
- @satisfies PRJ-005 PRJ-012 CTN-005 CTN-014 DES-107 DES-113 REQ-069

### fn `func corsMiddleware(provider StatusProvider, next http.Handler) http.Handler` `priv` (L119-135)
- @brief Apply configured CORS headers and handle OPTIONS preflight requests.
- @satisfies DES-113 REQ-059 REQ-069

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`web`|mod|priv|1-24||
|`ThreadSnapshot`|struct|pub|14-24|type ThreadSnapshot struct|
|`AppStatusSnapshot`|struct|pub|30-44|type AppStatusSnapshot struct|
|`StatusProvider`|iface|pub|50-56|type StatusProvider interface|
|`NewRESTHandler`|fn|pub|64-115|func NewRESTHandler(provider StatusProvider) http.Handler|
|`corsMiddleware`|fn|priv|119-135|func corsMiddleware(provider StatusProvider, next http.Ha...|


---

## Traceability Index (SRS -> Symbols)

| Requirement ID | Symbols |
|---|---|
| **CTN-005** | `src/cli/core.go:Run (L48)`, `src/service/supervisor.go:Supervisor (L116)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/web/rest_server.go:NewRESTHandler (L64)` |
| **CTN-006** | `src/cli/core.go:Run (L48)`, `src/cli/version_check.go:fetch (L62)` |
| **CTN-007** | `src/cli/version_check.go:saveCache (L141)` |
| **CTN-008** | `src/cli/version_check.go:checkVersions (L156)` |
| **CTN-009** | `src/cli/management.go:upgrade (L56)`, `src/cli/management.go:uninstall (L99)` |
| **CTN-014** | `src/service/pidfile.go:AcquirePIDFile (L29)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/syslog.go:Logger (L17)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/web/rest_server.go:NewRESTHandler (L64)` |
| **CTN-017** | `src/cli/config.go:schema (L47)`, `src/service/config.go:DefaultConfig (L35)` |
| **DES-003** | `src/cli/core.go:Run (L48)` |
| **DES-004** | `src/cli/core.go:Run (L48)` |
| **DES-005** | `src/cli/management.go:upgrade (L56)`, `src/cli/management.go:uninstall (L99)` |
| **DES-006** | `src/cli/version_check.go:checkVersions (L156)` |
| **DES-007** | `src/cli/version_check.go:checkVersions (L156)` |
| **DES-008** | `src/cli/version_check.go:notify (L33)` |
| **DES-010** | `src/cli/config.go:schema (L47)`, `src/cli/config.go:sectionNames (L249)`, `src/cli/config.go:names (L259)` |
| **DES-012** | `src/cli/render.go:write (L53)`, `src/cli/render.go:render (L171)` |
| **DES-013** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)`, `src/cli/render.go:table (L13)` |
| **DES-014** | `src/cli/config.go:persist (L522)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **DES-053** | `src/cli/render.go:table (L13)` |
| **DES-054** | `src/cli/render.go:table (L13)` |
| **DES-055** | `src/cli/render.go:table (L13)` |
| **DES-056** | `src/cli/render.go:table (L13)` |
| **DES-058** | `src/cli/config.go:resolve (L378)`, `src/cli/config.go:LoadServiceConfig (L475)` |
| **DES-072** | `src/cli/core.go:Version (L23)` |
| **DES-101** | `src/cli/config.go:isDefault (L158)`, `src/cli/config.go:prune (L314)`, `src/cli/config.go:update (L586)` |
| **DES-102** | `src/cli/render.go:table (L13)` |
| **DES-105** | `src/service/config.go:Config (L17)`, `src/service/pidfile.go:PIDFile (L16)`, `src/service/supervisor.go:Options (L69)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/supervisor.go:NewSupervisor (L144)`, `src/service/syslog.go:Logger (L17)` |
| **DES-106** | `src/service/supervisor.go:SystemMetrics (L335)`, `src/sysinfo/metrics.go:LoadAvg (L21)`, `src/sysinfo/metrics.go:CPUStats (L31)`, `src/sysinfo/metrics.go:MemoryStats (L43)`, `src/sysinfo/metrics.go:SystemMetrics (L59)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/sysinfo/metrics.go:NewCollector (L92)`, `src/sysinfo/metrics.go:Collect (L104)` |
| **DES-107** | `src/web/rest_server.go:StatusProvider (L50)`, `src/web/rest_server.go:NewRESTHandler (L64)` |
| **DES-108** | `src/cli/config.go:schema (L47)`, `src/cli/config.go:asInt (L139)`, `src/cli/config.go:isDefault (L158)`, `src/cli/config.go:validateValue (L171)`, `src/cli/config.go:parseCLIValue (L197)`, `src/cli/config.go:validate (L285)`, `src/cli/config.go:prune (L314)`, `src/cli/config.go:effective (L341)`, `src/cli/config.go:LoadServiceConfig (L475)`, `src/cli/config.go:update (L586)` |
| **DES-109** | `src/cli/render.go:printNode (L69)`, `src/cli/render.go:infoNode (L107)`, `src/cli/render.go:render (L171)` |
| **DES-110** | `src/service/pidfile.go:PIDFile (L16)`, `src/service/pidfile.go:AcquirePIDFile (L29)`, `src/service/pidfile.go:Path (L75)`, `src/service/pidfile.go:PID (L87)`, `src/service/pidfile.go:Release (L99)`, `src/service/supervisor.go:Run (L202)` |
| **DES-111** | `src/service/supervisor.go:Run (L202)`, `src/service/syslog.go:Logger (L17)`, `src/service/syslog.go:ParseFacility (L31)`, `src/service/syslog.go:NewLogger (L67)`, `src/service/syslog.go:UsingSyslog (L101)`, `src/service/syslog.go:Info (L116)`, `src/service/syslog.go:Warning (L126)`, `src/service/syslog.go:Error (L136)`, `src/service/syslog.go:Close (L145)`, `src/service/syslog.go:log (L161)`, `src/service/syslog.go:writeFallback (L187)`, `src/service/syslog.go:writeFallbackLocked (L195)` |
| **DES-112** | `src/service/supervisor.go:dispatchQueueCapacity (L57)`, `src/service/supervisor.go:Options (L69)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/supervisor.go:NewSupervisor (L144)`, `src/service/supervisor.go:Run (L202)`, `src/service/supervisor.go:Threads (L320)`, `src/service/supervisor.go:setWorkerState (L421)`, `src/web/rest_server.go:ThreadSnapshot (L14)` |
| **DES-113** | `src/web/rest_server.go:StatusProvider (L50)`, `src/web/rest_server.go:NewRESTHandler (L64)`, `src/web/rest_server.go:corsMiddleware (L119)` |
| **DES-119** | `src/cli/config.go:LoadServiceConfig (L475)`, `src/service/config.go:Config (L17)`, `src/service/config.go:ListenAddr (L86)`, `src/service/config.go:Validate (L95)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/supervisor.go:Run (L202)`, `src/service/supervisor.go:AppStatus (L285)`, `src/service/supervisor.go:ListenAddress (L370)`, `src/service/supervisor.go:HTTPAddress (L381)`, `src/service/supervisor.go:RESTAddress (L390)` |
| **PRJ-003** | `src/cli/core.go:Run (L48)` |
| **PRJ-004** | `src/cli/core.go:Run (L48)` |
| **PRJ-005** | `src/cli/core.go:Run (L48)`, `src/web/rest_server.go:NewRESTHandler (L64)` |
| **PRJ-006** | `src/cli/core.go:Run (L48)` |
| **PRJ-010** | `src/cli/core.go:Run (L48)`, `src/cli/core.go:serve (L108)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/supervisor.go:Run (L202)` |
| **PRJ-012** | `src/service/supervisor.go:AppStatus (L285)`, `src/service/supervisor.go:Threads (L320)`, `src/service/supervisor.go:SystemMetrics (L335)`, `src/sysinfo/metrics.go:SystemMetrics (L59)`, `src/sysinfo/metrics.go:Collect (L104)`, `src/web/rest_server.go:ThreadSnapshot (L14)`, `src/web/rest_server.go:AppStatusSnapshot (L30)`, `src/web/rest_server.go:NewRESTHandler (L64)` |
| **REQ-001** | `src/cli/core.go:dispatch (L65)`, `src/cli/management.go:help (L15)` |
| **REQ-002** | `src/cli/core.go:Version (L23)`, `src/cli/core.go:dispatch (L65)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-003** | `src/cli/management.go:upgrade (L56)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-004** | `src/cli/management.go:manual (L43)`, `src/cli/management.go:upgrade (L56)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-005** | `src/cli/management.go:uninstall (L99)` |
| **REQ-006** | `src/cli/management.go:manual (L43)`, `src/cli/management.go:uninstall (L99)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-007** | `src/cli/core.go:dispatch (L65)`, `src/cli/core.go:serve (L108)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-008** | `src/cli/version_check.go:idle (L129)` |
| **REQ-009** | `src/cli/version_check.go:proxyURL (L41)`, `src/cli/version_check.go:fetch (L62)` |
| **REQ-010** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-011** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-012** | `src/cli/core.go:Version (L23)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-013** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-014** | `src/cli/version_check.go:networkError (L94)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-015** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-016** | `src/cli/config.go:compact (L219)`, `src/cli/config.go:effective (L341)`, `src/cli/config.go:configure (L617)` |
| **REQ-017** | `src/cli/config.go:parseCLIValue (L197)`, `src/cli/config.go:persist (L522)`, `src/cli/config.go:configure (L617)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **REQ-018** | `src/cli/config.go:persist (L522)`, `src/cli/config.go:configure (L617)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **REQ-019** | `src/cli/config.go:configure (L617)`, `src/cli/render.go:printNode (L69)`, `src/cli/render.go:render (L171)` |
| **REQ-020** | `src/cli/config.go:configure (L617)`, `src/cli/render.go:infoNode (L107)`, `src/cli/render.go:render (L171)` |
| **REQ-021** | `src/cli/config.go:configure (L617)` |
| **REQ-022** | `src/cli/config.go:resolve (L378)` |
| **REQ-023** | `src/cli/config.go:jsonType (L230)`, `src/cli/config.go:validSurrogates (L410)`, `src/cli/config.go:load (L434)`, `src/cli/config.go:usage (L568)`, `src/cli/config.go:configure (L617)`, `src/cli/core.go:fail (L131)` |
| **REQ-026** | `src/cli/version_check.go:colors (L23)`, `src/cli/version_check.go:notify (L33)` |
| **REQ-027** | `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-028** | `src/cli/version_check.go:fetch (L62)` |
| **REQ-029** | `src/cli/version_check.go:fetch (L62)`, `src/cli/version_check.go:trimVersion (L104)` |
| **REQ-030** | `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-031** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-032** | `src/cli/management.go:upgrade (L56)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-033** | `src/cli/management.go:manual (L43)`, `src/cli/management.go:upgrade (L56)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-034** | `src/cli/core.go:dispatch (L65)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-035** | `src/cli/management.go:upgrade (L56)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-036** | `src/cli/management.go:upgrade (L56)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-037** | `src/cli/management.go:upgrade (L56)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-038** | `src/cli/core.go:dispatch (L65)` |
| **REQ-039** | `src/cli/management.go:help (L15)` |
| **REQ-040** | `src/cli/version_check.go:colors (L23)` |
| **REQ-041** | `src/cli/version_check.go:colors (L23)` |
| **REQ-042** | `src/cli/config.go:schema (L47)` |
| **REQ-043** | `src/cli/config.go:checkDisabled (L454)`, `src/cli/core.go:dispatch (L65)` |
| **REQ-044** | `src/cli/config.go:checkDisabled (L454)` |
| **REQ-045** | `src/cli/core.go:dispatch (L65)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-046** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-047** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)`, `src/cli/version_check.go:versionTuple (L113)` |
| **REQ-048** | `src/cli/core.go:Run (L48)` |
| **REQ-049** | `src/cli/config.go:isDefault (L158)`, `src/cli/config.go:prune (L314)` |
| **REQ-050** | `src/cli/config.go:isDefault (L158)`, `src/cli/config.go:prune (L314)` |
| **REQ-051** | `src/cli/config.go:prune (L314)` |
| **REQ-052** | `src/cli/config.go:bootstrap (L556)` |
| **REQ-053** | `src/cli/config.go:validateValue (L171)`, `src/cli/config.go:unknown (L269)`, `src/cli/config.go:validate (L285)`, `src/cli/config.go:effective (L341)`, `src/cli/config.go:LoadServiceConfig (L475)` |
| **REQ-054** | `src/cli/config.go:schema (L47)`, `src/cli/config.go:validateValue (L171)`, `src/cli/config.go:parseCLIValue (L197)`, `src/cli/config.go:LoadServiceConfig (L475)`, `src/service/config.go:Config (L17)`, `src/service/config.go:DefaultConfig (L35)`, `src/service/config.go:Validate (L95)` |
| **REQ-055** | `src/cli/config.go:schema (L47)`, `src/cli/config.go:validateValue (L171)`, `src/cli/config.go:parseCLIValue (L197)`, `src/cli/config.go:LoadServiceConfig (L475)`, `src/service/config.go:Config (L17)`, `src/service/config.go:DefaultConfig (L35)`, `src/service/config.go:Validate (L95)`, `src/service/syslog.go:ParseFacility (L31)`, `src/service/syslog.go:NewLogger (L67)` |
| **REQ-056** | `src/cli/config.go:schema (L47)`, `src/cli/config.go:validateValue (L171)`, `src/cli/config.go:parseCLIValue (L197)`, `src/cli/config.go:LoadServiceConfig (L475)`, `src/service/config.go:Config (L17)`, `src/service/config.go:DefaultConfig (L35)`, `src/service/config.go:ListenAddr (L86)`, `src/service/config.go:Validate (L95)`, `src/service/supervisor.go:ListenAddress (L370)` |
| **REQ-057** | `src/cli/config.go:schema (L47)`, `src/cli/config.go:validateValue (L171)`, `src/cli/config.go:parseCLIValue (L197)`, `src/cli/config.go:LoadServiceConfig (L475)`, `src/service/config.go:Config (L17)`, `src/service/config.go:DefaultConfig (L35)`, `src/service/config.go:Validate (L95)` |
| **REQ-058** | `src/cli/config.go:LoadServiceConfig (L475)`, `src/service/config.go:Config (L17)`, `src/service/config.go:DefaultConfig (L35)`, `src/service/config.go:ResolvePIDFile (L56)` |
| **REQ-059** | `src/cli/config.go:LoadServiceConfig (L475)`, `src/service/config.go:Config (L17)`, `src/service/config.go:DefaultConfig (L35)`, `src/service/config.go:ResolveCORSOrigin (L74)`, `src/service/supervisor.go:CORSOrigin (L344)`, `src/web/rest_server.go:corsMiddleware (L119)` |
| **REQ-060** | `src/cli/core.go:Run (L48)`, `src/cli/core.go:dispatch (L65)`, `src/cli/core.go:serve (L108)`, `src/service/supervisor.go:Options (L69)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/supervisor.go:NewSupervisor (L144)`, `src/service/supervisor.go:Run (L202)` |
| **REQ-061** | `src/service/supervisor.go:dispatchQueueCapacity (L57)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/supervisor.go:NewSupervisor (L144)`, `src/service/supervisor.go:Run (L202)`, `src/service/supervisor.go:Threads (L320)`, `src/service/supervisor.go:setWorkerState (L421)`, `src/web/rest_server.go:ThreadSnapshot (L14)` |
| **REQ-062** | `src/service/pidfile.go:PIDFile (L16)`, `src/service/pidfile.go:AcquirePIDFile (L29)`, `src/service/supervisor.go:Run (L202)` |
| **REQ-063** | `src/service/supervisor.go:Run (L202)`, `src/service/supervisor.go:setWorkerState (L421)`, `src/service/syslog.go:Logger (L17)`, `src/service/syslog.go:NewLogger (L67)`, `src/service/syslog.go:Info (L116)`, `src/service/syslog.go:Warning (L126)`, `src/service/syslog.go:Error (L136)`, `src/service/syslog.go:log (L161)` |
| **REQ-064** | `src/cli/config.go:LoadServiceConfig (L475)`, `src/cli/core.go:serve (L108)`, `src/service/supervisor.go:ConfigLoader (L63)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/supervisor.go:Run (L202)` |
| **REQ-065** | `src/service/supervisor.go:ConfigLoader (L63)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/supervisor.go:Run (L202)` |
| **REQ-066** | `src/service/pidfile.go:Release (L99)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/supervisor.go:Run (L202)`, `src/service/syslog.go:Close (L145)` |
| **REQ-067** | `src/service/pidfile.go:Release (L99)`, `src/service/supervisor.go:Supervisor (L116)`, `src/service/supervisor.go:Run (L202)`, `src/service/syslog.go:Close (L145)` |
| **REQ-068** | `src/service/supervisor.go:ListenAddress (L370)`, `src/service/supervisor.go:HTTPAddress (L381)` |
| **REQ-069** | `src/service/supervisor.go:AppStatus (L285)`, `src/service/supervisor.go:Threads (L320)`, `src/service/supervisor.go:CORSOrigin (L344)`, `src/service/supervisor.go:Now (L361)`, `src/service/supervisor.go:ListenAddress (L370)`, `src/service/supervisor.go:RESTAddress (L390)`, `src/web/rest_server.go:ThreadSnapshot (L14)`, `src/web/rest_server.go:AppStatusSnapshot (L30)`, `src/web/rest_server.go:StatusProvider (L50)`, `src/web/rest_server.go:NewRESTHandler (L64)`, `src/web/rest_server.go:corsMiddleware (L119)` |
| **REQ-070** | `src/service/supervisor.go:SystemMetrics (L335)`, `src/sysinfo/metrics.go:LoadAvg (L21)`, `src/sysinfo/metrics.go:CPUStats (L31)`, `src/sysinfo/metrics.go:MemoryStats (L43)`, `src/sysinfo/metrics.go:SystemMetrics (L59)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/sysinfo/metrics.go:NewCollector (L92)`, `src/sysinfo/metrics.go:Collect (L104)`, `src/sysinfo/metrics.go:computeCPU (L139)`, `src/sysinfo/metrics.go:readLoadAvg (L180)`, `src/sysinfo/metrics.go:readCPUSample (L206)`, `src/sysinfo/metrics.go:readMemInfo (L248)`, `src/sysinfo/metrics.go:readUptime (L322)` |
| **REQ-071** | `src/service/supervisor.go:AppStatus (L285)`, `src/web/rest_server.go:AppStatusSnapshot (L30)` |
| **TST-003** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-004** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-009** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
| **TST-014** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-024** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
| **TST-028** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
