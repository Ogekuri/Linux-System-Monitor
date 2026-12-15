# Files Structure
```
.
└── src
    └── cli
        ├── config.go
        ├── core.go
        ├── management.go
        ├── management_test.go
        ├── render.go
        └── version_check.go
```

# config.go | Go | 413L | 32 symbols | 1 imports | 38 comments
> Path: `src/cli/config.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L1-19)

### struct `type parameter struct` `priv` (L16-19)

### struct `type section struct` `priv` (L21-24)

- const `const checkSection = "version_check"` `priv` (L26)
- const `const disableCheck = "disable-version-check"` `priv` (L27)
- const `var schema = []section{{` `priv` (L30)
- @satisfies DES-010 REQ-042
### fn `func compact(v any) string` `priv` (L42-49)
- @brief Encode one JSON value without HTML escaping.
- @satisfies REQ-016

- const `var buf bytes.Buffer` `priv` (L43)
### fn `func jsonType(v any) string` `priv` (L53-68)
- @brief Name the JSON type in a validation error.
- @satisfies REQ-023

### fn `func sectionNames() []string` `priv` (L72-78)
- @brief List valid configuration sections in schema order.
- @satisfies DES-010

- const `var names []string` `priv` (L73)
### method `func (s section) names() []string` `priv` (L82-88)
- @brief List valid parameter names for a section.
- @satisfies DES-010

- const `var names []string` `priv` (L83)
### fn `func unknown(obj object, valid []string) string` `priv` (L92-104)
- @brief List unexpected JSON keys in lexical order.
- @satisfies REQ-053

- const `var extra []string` `priv` (L93)
### fn `func validate(root object) error` `priv` (L108-134)
- @brief Reject unknown members and invalid selection values.
- @satisfies REQ-053

### fn `func prune(root object)` `priv` (L138-151)
- @brief Remove default-valued parameters and empty sections.
- @satisfies REQ-049 REQ-050 REQ-051 DES-101

### method `func (s section) effective(root object) object` `priv` (L155-166)
- @brief Resolve stored overrides against schema defaults.
- @satisfies REQ-016 REQ-053

### fn `func resolve(path string) (*section, *parameter, error)` `priv` (L170-196)
- @brief Resolve a colon-separated section or parameter path.
- @satisfies REQ-022 DES-058

### fn `func validSurrogates(data []byte) bool` `priv` (L202-222)
- @brief Check paired UTF-16 escapes in syntactically valid JSON.
- @satisfies REQ-023

### fn `func load(path string, data []byte) (object, error)` `priv` (L226-242)
- @brief Decode a UTF-8 configuration document with an object root.
- @satisfies REQ-023

- const `var payload any` `priv` (L230)
### fn `func checkDisabled(path string) bool` `priv` (L246-257)
- @brief Read the check switch without initializing storage.
- @satisfies REQ-043 REQ-044

### fn `func persist(path string, root object) error` `priv` (L261-291)
- @brief Sync a temporary file before replacing the configuration.
- @satisfies DES-014 REQ-017 REQ-018

### fn `func bootstrap(path string) error` `priv` (L295-303)
- @brief Create absent configuration storage as an empty object.
- @satisfies REQ-052

### fn `func usage(flag string) string` `priv` (L307-321)
- @brief Generate command examples from the configuration schema.
- @satisfies REQ-023

### fn `func update(root object, s *section, p *parameter, values []string) error` `priv` (L325-351)
- @brief Apply a set or reset operation and validate the sparse result.
- @satisfies DES-101

- const `var replacement any` `priv` (L334)
### fn `func configure(path, flag string, args []string, out io.Writer) error` `priv` (L355-413)
- @brief Validate command arity and execute one configuration handler.
- @satisfies REQ-016 REQ-017 REQ-018 REQ-019 REQ-020 REQ-021 REQ-023

- const `var s *section` `priv` (L385)
- const `var p *parameter` `priv` (L386)
- const `var fields []string` `priv` (L401)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|1-19||
|`parameter`|struct|priv|16-19|type parameter struct|
|`section`|struct|priv|21-24|type section struct|
|`checkSection`|const|priv|26||
|`disableCheck`|const|priv|27||
|`schema`|const|priv|30||
|`compact`|fn|priv|42-49|func compact(v any) string|
|`buf`|const|priv|43||
|`jsonType`|fn|priv|53-68|func jsonType(v any) string|
|`sectionNames`|fn|priv|72-78|func sectionNames() []string|
|`names`|const|priv|73||
|`names`|method|priv|82-88|func (s section) names() []string|
|`names`|const|priv|83||
|`unknown`|fn|priv|92-104|func unknown(obj object, valid []string) string|
|`extra`|const|priv|93||
|`validate`|fn|priv|108-134|func validate(root object) error|
|`prune`|fn|priv|138-151|func prune(root object)|
|`effective`|method|priv|155-166|func (s section) effective(root object) object|
|`resolve`|fn|priv|170-196|func resolve(path string) (*section, *parameter, error)|
|`validSurrogates`|fn|priv|202-222|func validSurrogates(data []byte) bool|
|`load`|fn|priv|226-242|func load(path string, data []byte) (object, error)|
|`payload`|const|priv|230||
|`checkDisabled`|fn|priv|246-257|func checkDisabled(path string) bool|
|`persist`|fn|priv|261-291|func persist(path string, root object) error|
|`bootstrap`|fn|priv|295-303|func bootstrap(path string) error|
|`usage`|fn|priv|307-321|func usage(flag string) string|
|`update`|fn|priv|325-351|func update(root object, s *section, p *parameter, values...|
|`replacement`|const|priv|334||
|`configure`|fn|priv|355-413|func configure(path, flag string, args []string, out io.W...|
|`s`|const|priv|385||
|`p`|const|priv|386||
|`fields`|const|priv|401||


---

# core.go | Go | 105L | 6 symbols | 1 imports | 17 comments
> Path: `src/cli/core.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L2-36)
- const `const Version = "0.1.3"` (L21)
  - @brief Identify the installed release.
  - @details Updated together with script headers and README by galias.
  - @satisfies DES-072 REQ-002 REQ-012

### struct `type application struct` `priv` (L30-36)

### fn `func Run(args []string, out, stderr io.Writer) int` (L46-59)
- @brief Process a single CLI invocation.
- @details Scans arguments in linear time and accesses the user's configuration and version cache.
- @param args Command arguments excluding the executable.
- @param out Destination for responses and notifications.
- @param stderr Destination for diagnostics.
- @return Zero for success, one for CLI failures, or the installer exit status.
- @satisfies PRJ-003 PRJ-004 PRJ-005 PRJ-006 DES-003 DES-004 CTN-006 REQ-048

### method `func (a application) dispatch(args []string) int` `priv` (L63-98)
- @brief Apply version gating and command precedence.
- @satisfies REQ-001 REQ-002 REQ-007 REQ-034 REQ-038 REQ-043 REQ-045

### method `func (a application) fail(err error) int` `priv` (L102-105)
- @brief Write a diagnostic and return failure.
- @satisfies REQ-023

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|2-36||
|`cli.Version`|const|pub|21||
|`application`|struct|priv|30-36|type application struct|
|`Run`|fn|pub|46-59|func Run(args []string, out, stderr io.Writer) int|
|`dispatch`|method|priv|63-98|func (a application) dispatch(args []string) int|
|`fail`|method|priv|102-105|func (a application) fail(err error) int|


---

# management.go | Go | 133L | 9 symbols | 1 imports | 11 comments
> Path: `src/cli/management.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L1-46)
- const `const help = `Usage: githubtemplatego [command] [options] (` + Version + `)` `priv` (L15)
  - @satisfies REQ-001 REQ-039
- method `func (a application) manual(flag, command string) int` `priv` (L40-46)
  - @brief Print non-Linux installation or removal instructions.
  - @satisfies REQ-004 REQ-006 REQ-033

- const `const proxy = "https://proxy.golang.org"` `priv` (L48)
### method `func (a application) upgrade(develop, force bool) int` `priv` (L53-90)
- @brief Install both executable names from one revision.
- @satisfies REQ-003 REQ-004 REQ-032 REQ-033 REQ-035 REQ-036 REQ-037 CTN-009 DES-005

- const `var exit *exec.ExitError` `priv` (L83)
### method `func (a application) uninstall() int` `priv` (L96-133)
- @brief Verify both binary identities before removing installed commands.
- @satisfies REQ-005 REQ-006 CTN-009 DES-005

- const `var env struct{ GOBIN, GOPATH string }` `priv` (L104)
- const `var paths []string` `priv` (L115)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|1-46||
|`cli.help`|const|priv|15||
|`cli.manual`|method|priv|40-46|func (a application) manual(flag, command string) int|
|`proxy`|const|priv|48||
|`upgrade`|method|priv|53-90|func (a application) upgrade(develop, force bool) int|
|`exit`|const|priv|83||
|`uninstall`|method|priv|96-133|func (a application) uninstall() int|
|`env`|const|priv|104||
|`paths`|const|priv|115||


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

# render.go | Go | 151L | 11 symbols | 1 imports | 10 comments
> Path: `src/cli/render.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L1-42)
- fn `func table(headers []string, rows [][]string) []string` `priv` (L12-42)
  - @brief Measure terminal cells and draw a rectangular table.
  - @satisfies DES-013 DES-053 DES-054 DES-055 DES-056 DES-102

### struct `type node struct` `priv` (L44-48)

### method `func (n node) write(b *strings.Builder, prefix string)` `priv` (L52-64)
- @brief Emit node details and descendants with the owning prefix.
- @satisfies DES-012

### method `func (p parameter) printNode(value string) node` `priv` (L68-82)
- @brief Mark the selected value and default state.
- @satisfies REQ-019

- const `var rows [][]string` `priv` (L73)
### method `func (p parameter) infoNode(sectionName string) node` `priv` (L86-105)
- @brief Describe choices and shell examples for one parameter.
- @satisfies REQ-020

- const `var rows [][]string` `priv` (L93)
### fn `func render(payload object, selected *section, param *parameter, info bool) string` `priv` (L109-151)
- @brief Build the requested configuration subtree.
- @satisfies DES-012 REQ-019 REQ-020

- const `var child node` `priv` (L127)
- const `var b strings.Builder` `priv` (L143)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|1-42||
|`cli.table`|fn|priv|12-42|func table(headers []string, rows [][]string) []string|
|`node`|struct|priv|44-48|type node struct|
|`write`|method|priv|52-64|func (n node) write(b *strings.Builder, prefix string)|
|`printNode`|method|priv|68-82|func (p parameter) printNode(value string) node|
|`rows`|const|priv|73||
|`infoNode`|method|priv|86-105|func (p parameter) infoNode(sectionName string) node|
|`rows`|const|priv|93||
|`render`|fn|priv|109-151|func render(payload object, selected *section, param *par...|
|`child`|const|priv|127||
|`b`|const|priv|143||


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

## Traceability Index (SRS -> Symbols)

| Requirement ID | Symbols |
|---|---|
| **CTN-006** | `src/cli/core.go:Run (L46)`, `src/cli/version_check.go:fetch (L62)` |
| **CTN-007** | `src/cli/version_check.go:saveCache (L141)` |
| **CTN-008** | `src/cli/version_check.go:checkVersions (L156)` |
| **CTN-009** | `src/cli/management.go:upgrade (L53)`, `src/cli/management.go:uninstall (L96)` |
| **DES-003** | `src/cli/core.go:Run (L46)` |
| **DES-004** | `src/cli/core.go:Run (L46)` |
| **DES-005** | `src/cli/management.go:upgrade (L53)`, `src/cli/management.go:uninstall (L96)` |
| **DES-006** | `src/cli/version_check.go:checkVersions (L156)` |
| **DES-007** | `src/cli/version_check.go:checkVersions (L156)` |
| **DES-008** | `src/cli/version_check.go:notify (L33)` |
| **DES-010** | `src/cli/config.go:schema (L30)`, `src/cli/config.go:sectionNames (L72)`, `src/cli/config.go:names (L82)` |
| **DES-012** | `src/cli/render.go:write (L52)`, `src/cli/render.go:render (L109)` |
| **DES-013** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)`, `src/cli/render.go:table (L12)` |
| **DES-014** | `src/cli/config.go:persist (L261)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **DES-053** | `src/cli/render.go:table (L12)` |
| **DES-054** | `src/cli/render.go:table (L12)` |
| **DES-055** | `src/cli/render.go:table (L12)` |
| **DES-056** | `src/cli/render.go:table (L12)` |
| **DES-058** | `src/cli/config.go:resolve (L170)` |
| **DES-072** | `src/cli/core.go:Version (L21)` |
| **DES-101** | `src/cli/config.go:prune (L138)`, `src/cli/config.go:update (L325)` |
| **DES-102** | `src/cli/render.go:table (L12)` |
| **PRJ-003** | `src/cli/core.go:Run (L46)` |
| **PRJ-004** | `src/cli/core.go:Run (L46)` |
| **PRJ-005** | `src/cli/core.go:Run (L46)` |
| **PRJ-006** | `src/cli/core.go:Run (L46)` |
| **REQ-001** | `src/cli/core.go:dispatch (L63)`, `src/cli/management.go:help (L15)` |
| **REQ-002** | `src/cli/core.go:Version (L21)`, `src/cli/core.go:dispatch (L63)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-003** | `src/cli/management.go:upgrade (L53)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-004** | `src/cli/management.go:manual (L40)`, `src/cli/management.go:upgrade (L53)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-005** | `src/cli/management.go:uninstall (L96)` |
| **REQ-006** | `src/cli/management.go:manual (L40)`, `src/cli/management.go:uninstall (L96)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-007** | `src/cli/core.go:dispatch (L63)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-008** | `src/cli/version_check.go:idle (L129)` |
| **REQ-009** | `src/cli/version_check.go:proxyURL (L41)`, `src/cli/version_check.go:fetch (L62)` |
| **REQ-010** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-011** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-012** | `src/cli/core.go:Version (L21)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-013** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-014** | `src/cli/version_check.go:networkError (L94)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-015** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-016** | `src/cli/config.go:compact (L42)`, `src/cli/config.go:effective (L155)`, `src/cli/config.go:configure (L355)` |
| **REQ-017** | `src/cli/config.go:persist (L261)`, `src/cli/config.go:configure (L355)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **REQ-018** | `src/cli/config.go:persist (L261)`, `src/cli/config.go:configure (L355)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **REQ-019** | `src/cli/config.go:configure (L355)`, `src/cli/render.go:printNode (L68)`, `src/cli/render.go:render (L109)` |
| **REQ-020** | `src/cli/config.go:configure (L355)`, `src/cli/render.go:infoNode (L86)`, `src/cli/render.go:render (L109)` |
| **REQ-021** | `src/cli/config.go:configure (L355)` |
| **REQ-022** | `src/cli/config.go:resolve (L170)` |
| **REQ-023** | `src/cli/config.go:jsonType (L53)`, `src/cli/config.go:validSurrogates (L202)`, `src/cli/config.go:load (L226)`, `src/cli/config.go:usage (L307)`, `src/cli/config.go:configure (L355)`, `src/cli/core.go:fail (L102)` |
| **REQ-026** | `src/cli/version_check.go:colors (L23)`, `src/cli/version_check.go:notify (L33)` |
| **REQ-027** | `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-028** | `src/cli/version_check.go:fetch (L62)` |
| **REQ-029** | `src/cli/version_check.go:fetch (L62)`, `src/cli/version_check.go:trimVersion (L104)` |
| **REQ-030** | `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-031** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-032** | `src/cli/management.go:upgrade (L53)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-033** | `src/cli/management.go:manual (L40)`, `src/cli/management.go:upgrade (L53)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-034** | `src/cli/core.go:dispatch (L63)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-035** | `src/cli/management.go:upgrade (L53)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-036** | `src/cli/management.go:upgrade (L53)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-037** | `src/cli/management.go:upgrade (L53)`, `src/cli/management_test.go:TestManagementCommands (L17)` |
| **REQ-038** | `src/cli/core.go:dispatch (L63)` |
| **REQ-039** | `src/cli/management.go:help (L15)` |
| **REQ-040** | `src/cli/version_check.go:colors (L23)` |
| **REQ-041** | `src/cli/version_check.go:colors (L23)` |
| **REQ-042** | `src/cli/config.go:schema (L30)` |
| **REQ-043** | `src/cli/config.go:checkDisabled (L246)`, `src/cli/core.go:dispatch (L63)` |
| **REQ-044** | `src/cli/config.go:checkDisabled (L246)` |
| **REQ-045** | `src/cli/core.go:dispatch (L63)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-046** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-047** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)`, `src/cli/version_check.go:versionTuple (L113)` |
| **REQ-048** | `src/cli/core.go:Run (L46)` |
| **REQ-049** | `src/cli/config.go:prune (L138)` |
| **REQ-050** | `src/cli/config.go:prune (L138)` |
| **REQ-051** | `src/cli/config.go:prune (L138)` |
| **REQ-052** | `src/cli/config.go:bootstrap (L295)` |
| **REQ-053** | `src/cli/config.go:unknown (L92)`, `src/cli/config.go:validate (L108)`, `src/cli/config.go:effective (L155)` |
| **TST-003** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-004** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-009** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
| **TST-014** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-024** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
| **TST-028** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
