# Files Structure
```
.
└── src
    ├── alerting
    │   ├── engine.go
    │   └── pushover.go
    ├── cli
    │   ├── config.go
    │   ├── core.go
    │   ├── management.go
    │   ├── management_test.go
    │   ├── render.go
    │   └── version_check.go
    ├── monitoring
    │   ├── monitoring.go
    │   └── systemctl.go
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

# engine.go | Go | 707L | 33 symbols | 1 imports | 97 comments
> Path: `src/alerting/engine.go`

## Imports
```
import (
```

## Definitions

### mod `package alerting` `priv` (L1-62)

### iface `type LogSink interface` (L58-62)
- @brief Decouple alerting logging from the concrete supervisor syslog logger.
- @details Implementations must be safe for concurrent invocation.
- @satisfies CTN-020 DES-122

### struct `type Config struct` (L68-78)
- @brief Carry hysteresis thresholds, anti-flood intervals, rate caps, and Pushover settings.
- @details PushoverToken and PushoverUser are strictly internal and never serialized into snapshots or logs.
- @satisfies PRJ-015 CTN-020 DES-122 REQ-075 REQ-076 REQ-077 REQ-087

### fn `func DefaultConfig() Config` (L85-97)
- @brief Construct default alerting runtime settings.
- @details Sets fail=3, recovery=2, cooldown=300s, repeat=3600s, rate=20/h, priority=0, empty credentials.
- @return Default Config value.
- @satisfies REQ-075 REQ-076 REQ-077

### method `func (c Config) PushoverConfigured() bool` (L104-106)
- @brief Indicate Pushover credential readiness without exposing secret values.
- @details Complexity: O(1). Side effects: none.
- @return True when both PushoverToken and PushoverUser are non-empty after trimming.
- @satisfies CTN-020 REQ-086 REQ-088

### method `func (c Config) normalized() Config` `priv` (L110-133)
- @brief Normalize unset positive-only numeric fields to safe schema defaults.
- @satisfies REQ-075 REQ-076 REQ-077

### struct `type AlertKeySnapshot struct` (L139-150)
- @brief Expose per-key hysteresis counters and state without credentials.
- @details Serialized into GET /api/v1/alerts and GET /api/v1/status.
- @satisfies CTN-020 DES-122 REQ-088

### struct `type Event struct` (L156-165)
- @brief Capture one recent alert evaluation/delivery outcome for observability.
- @details Contains zero credentials; error details are pre-redacted.
- @satisfies CTN-020 DES-122 REQ-086 REQ-088

### struct `type Snapshot struct` (L171-187)
- @brief Represent point-in-time alerting configuration summary, active alerts, and recent events.
- @details Exposes pushover_configured boolean only and never contains token or user strings.
- @satisfies CTN-020 DES-122 DES-126 REQ-088

### struct `type EngineOptions struct` (L193-200)
- @brief Configure alerting rules, Pushover client, event buffer capacity, and test hooks.
- @details Optional Now callback, Hostname, and Client support fully deterministic tests.
- @satisfies DES-122 DES-123

### struct `type keyState struct` `priv` (L202-214)

### struct `type Engine struct` (L220-236)
- @brief Execute alert state evaluation and exclusive Pushover delivery inside THR:main#alerting.
- @details Thread-safe; supports live SIGHUP configuration updates and exposes credential-free snapshots.
- @satisfies PRJ-015 CTN-018 CTN-020 CTN-021 DES-122 DES-123 REQ-081 REQ-082 REQ-083 REQ-084 REQ-085 REQ-086 REQ-087

### fn `func NewEngine(opts EngineOptions) *Engine` (L244-275)
- @brief Create a new alerting Engine.
- @details Defaults to DefaultPushoverEndpoint client, OS hostname, UTC clock, and 50-event ring buffer.
- @param opts EngineOptions specifying configuration, Pushover client, and optional test hooks.
- @return Initialized Engine pointer.
- @satisfies DES-122 DES-123

### method `func (e *Engine) SetLogger(logger LogSink)` (L282-286)
- @brief Replace the alerting engine log sink under mutex.
- @details Complexity: O(1).
- @param logger New LogSink implementation (may be nil).
- @satisfies DES-122 REQ-087

### method `func (e *Engine) UpdateConfig(cfg Config)` (L293-298)
- @brief Update alerting configuration without restarting the process.
- @details Thread-safe; preserves active per-key alert states and sliding hourly window.
- @param cfg Updated alerting Config.
- @satisfies DES-122 REQ-075 REQ-076 REQ-077 REQ-087

### method `func (e *Engine) Run(ctx context.Context, samples <-chan monitoring.Sample)` (L306-318)
- @brief Run the supervised alerting consumer loop inside THR:main#alerting.
- @details Processes each sample sequentially with hysteresis, anti-flood controls, and Pushover delivery.
- @param ctx Cancellation context owned by the supervisor.
- @param samples Read-only channel carrying monitoring.Sample values from THR:main#monitoring.
- @satisfies PRJ-015 DES-122 DES-125 REQ-081 REQ-085 REQ-087

### struct `type pendingNotification struct` `priv` (L320-328)

### method `func (e *Engine) ProcessSample(ctx context.Context, sample monitoring.Sample)` (L336-418)
- @brief Evaluate one monitoring sample and perform exclusive Pushover delivery when triggered.
- @details Releases internal mutex before network I/O so REST snapshot queries never block on Pushover latency.
- @param ctx Context bounding any outbound Pushover HTTP call.
- @param sample Observed monitoring.Sample.
- @satisfies PRJ-015 CTN-020 DES-122 REQ-081 REQ-082 REQ-083 REQ-084 REQ-085 REQ-086

- const `var toSend *pendingNotification` `priv` (L350)
- const `var logLevel, logFmt string` `priv` (L351)
- const `var logArgs []any` `priv` (L352)
### method `func (e *Engine) planNotificationLocked(cfg Config, st *keyState, sample monitoring.Sample, eventType string, ts time.Time, checkCooldown bool,) (*pendingNotification, string, string, []any)` `priv` (L422-492)
- @brief Decide whether a notification should be sent, skipped, or suppressed under cooldown and hourly rate cap.
- @satisfies CTN-020 REQ-083 REQ-084 REQ-086

### method `func (e *Engine) deliverNotification(ctx context.Context, p *pendingNotification)` `priv` (L496-548)
- @brief Perform outbound Pushover HTTP delivery outside the mutex and record sanitized outcome.
- @satisfies CTN-020 DES-123 REQ-084 REQ-085 REQ-086

### method `func (e *Engine) Snapshot() Snapshot` (L555-618)
- @brief Return point-in-time alerting status for REST API and Web UI consumers.
- @details Exposes pushover_configured boolean only and returns recent events newest-first.
- @return Credential-free Snapshot copy.
- @satisfies CTN-020 DES-122 DES-126 REQ-088

- const `var transAt, notifAt string` `priv` (L569)
- const `var lastDeliveryAt string` `priv` (L595)
### method `func (e *Engine) formatMessage(key, eventType string, sample monitoring.Sample, priority int, ts time.Time) PushoverMessage` `priv` (L622-645)
- @brief Build a structured Pushover title and message body without credentials.
- @satisfies CTN-020 REQ-085

- const `var b strings.Builder` `priv` (L631)
### method `func (e *Engine) ensureKeyLocked(key, module string) *keyState` `priv` (L648-660)
- @brief Ensure a keyState entry exists in deterministic order while holding write lock.

### method `func (e *Engine) recordEventLocked(ev Event)` `priv` (L664-671)
- @brief Append an Event to the bounded recent-events ring buffer while holding write lock.
- @satisfies DES-122

### method `func (e *Engine) pruneSentLocked(now time.Time)` `priv` (L675-684)
- @brief Remove delivery timestamps older than one hour from the sliding rate-limit window.
- @satisfies REQ-084

### fn `func sampleDetail(sample monitoring.Sample) string` `priv` (L687-692)
- @brief Return the best non-empty diagnostic description from a Sample.

### fn `func emitLog(logger LogSink, level, format string, args ...any)` `priv` (L695-707)
- @brief Emit a log line safely when a LogSink is configured.

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`alerting`|mod|priv|1-62||
|`LogSink`|iface|pub|58-62|type LogSink interface|
|`Config`|struct|pub|68-78|type Config struct|
|`DefaultConfig`|fn|pub|85-97|func DefaultConfig() Config|
|`PushoverConfigured`|method|pub|104-106|func (c Config) PushoverConfigured() bool|
|`normalized`|method|priv|110-133|func (c Config) normalized() Config|
|`AlertKeySnapshot`|struct|pub|139-150|type AlertKeySnapshot struct|
|`Event`|struct|pub|156-165|type Event struct|
|`Snapshot`|struct|pub|171-187|type Snapshot struct|
|`EngineOptions`|struct|pub|193-200|type EngineOptions struct|
|`keyState`|struct|priv|202-214|type keyState struct|
|`Engine`|struct|pub|220-236|type Engine struct|
|`NewEngine`|fn|pub|244-275|func NewEngine(opts EngineOptions) *Engine|
|`SetLogger`|method|pub|282-286|func (e *Engine) SetLogger(logger LogSink)|
|`UpdateConfig`|method|pub|293-298|func (e *Engine) UpdateConfig(cfg Config)|
|`Run`|method|pub|306-318|func (e *Engine) Run(ctx context.Context, samples <-chan ...|
|`pendingNotification`|struct|priv|320-328|type pendingNotification struct|
|`ProcessSample`|method|pub|336-418|func (e *Engine) ProcessSample(ctx context.Context, sampl...|
|`toSend`|const|priv|350||
|`logLevel`|const|priv|351||
|`logArgs`|const|priv|352||
|`planNotificationLocked`|method|priv|422-492|func (e *Engine) planNotificationLocked(cfg Config, st *k...|
|`deliverNotification`|method|priv|496-548|func (e *Engine) deliverNotification(ctx context.Context,...|
|`Snapshot`|method|pub|555-618|func (e *Engine) Snapshot() Snapshot|
|`transAt`|const|priv|569||
|`lastDeliveryAt`|const|priv|595||
|`formatMessage`|method|priv|622-645|func (e *Engine) formatMessage(key, eventType string, sam...|
|`b`|const|priv|631||
|`ensureKeyLocked`|method|priv|648-660|func (e *Engine) ensureKeyLocked(key, module string) *key...|
|`recordEventLocked`|method|priv|664-671|func (e *Engine) recordEventLocked(ev Event)|
|`pruneSentLocked`|method|priv|675-684|func (e *Engine) pruneSentLocked(now time.Time)|
|`sampleDetail`|fn|priv|687-692|func sampleDetail(sample monitoring.Sample) string|
|`emitLog`|fn|priv|695-707|func emitLog(logger LogSink, level, format string, args ....|


---

# pushover.go | Go | 180L | 9 symbols | 1 imports | 42 comments
> Path: `src/alerting/pushover.go`

## Imports
```
import (
```

## Definitions

### mod `package alerting` `priv` (L2-38)

### struct `type PushoverMessage struct` (L33-38)
- @brief Carry Pushover notification title, message body, priority, and timestamp.
- @details Credentials are passed separately to PushoverClient.Send and never stored in message logs or snapshots.
- @satisfies CTN-020 DES-123 REQ-085

### struct `type PushoverClient struct` (L44-47)
- @brief Encapsulate Pushover v1 HTTPS notification delivery with secret redaction.
- @details Uses only Go standard library net/http and supports injectable endpoint and HTTP client for tests.
- @satisfies PRJ-015 CTN-018 CTN-020 CTN-021 DES-122 DES-123 REQ-085 REQ-086

### fn `func NewPushoverClient(endpoint string, httpClient *http.Client) *PushoverClient` (L56-69)
- @brief Create a Pushover v1 HTTP client with bounded timeout.
- @details Defaults endpoint to DefaultPushoverEndpoint and httpClient to a 10-second timeout client.
- @param endpoint Optional test override URL; empty selects DefaultPushoverEndpoint.
- @param httpClient Optional test HTTP client; nil uses a standard library client with 10s timeout.
- @return Initialized PushoverClient pointer.
- @satisfies CTN-018 CTN-021 DES-123 REQ-085

### method `func (c *PushoverClient) Endpoint() string` (L76-78)
- @brief Return the active Pushover endpoint URL used by this client.
- @details Complexity: O(1).
- @return Endpoint URL string.
- @satisfies CTN-021 DES-123

### fn `func RedactSecrets(text, token, user string) string` (L88-101)
- @brief Scrub pushover-token and pushover-user values from error or log strings.
- @details Complexity: O(N) over input length. Side effects: none.
- @param text Input diagnostic or error message.
- @param token Pushover API token to redact.
- @param user Pushover user key to redact.
- @return Sanitized text guaranteed not to contain token or user values.
- @satisfies CTN-020 DES-123 REQ-086

### struct `type pushoverAPIResponse struct` `priv` (L103-107)

### method `func (c *PushoverClient) Send(ctx context.Context, token, user string, msg PushoverMessage) error` (L118-180)
- @brief Deliver one alert notification over HTTPS POST application/x-www-form-urlencoded.
- @details Sends token, user, title, message, priority, and timestamp; adds retry=60 and expire=1800 when priority == 2. Redacts credentials from any returned error.
- @param ctx Context bounding the outbound HTTP request.
- @param token Pushover application API token.
- @param user Pushover destination user or group key.
- @param msg Notification content and metadata.
- @return Nil on Pushover status=1 HTTP 2xx delivery, or a credential-redacted error.
- @satisfies PRJ-015 CTN-018 CTN-020 CTN-021 DES-123 REQ-085 REQ-086

- const `var apiResp pushoverAPIResponse` `priv` (L156)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`alerting`|mod|priv|2-38||
|`PushoverMessage`|struct|pub|33-38|type PushoverMessage struct|
|`PushoverClient`|struct|pub|44-47|type PushoverClient struct|
|`NewPushoverClient`|fn|pub|56-69|func NewPushoverClient(endpoint string, httpClient *http....|
|`Endpoint`|method|pub|76-78|func (c *PushoverClient) Endpoint() string|
|`RedactSecrets`|fn|pub|88-101|func RedactSecrets(text, token, user string) string|
|`pushoverAPIResponse`|struct|priv|103-107|type pushoverAPIResponse struct|
|`Send`|method|pub|118-180|func (c *PushoverClient) Send(ctx context.Context, token,...|
|`apiResp`|const|priv|156||


---

# config.go | Go | 790L | 36 symbols | 1 imports | 54 comments
> Path: `src/cli/config.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L1-36)
- type `type paramKind int` `priv` (L22)

### struct `type parameter struct` `priv` (L30-36)

### struct `type section struct` `priv` (L38-41)

- const `var schema = []section{` `priv` (L49)
- @satisfies DES-010 DES-108 REQ-042 REQ-054 REQ-055 REQ-056 REQ-057 REQ-074 REQ-075 REQ-076 REQ-077 CTN-017 CTN-021
### fn `func asInt(v any) (int, bool)` `priv` (L235-250)
- @brief Convert an integer or integral float64 JSON value to int.
- @satisfies DES-108

### method `func (p parameter) isDefault(value any) bool` `priv` (L254-263)
- @brief Check whether a raw value equals the parameter schema default.
- @satisfies DES-101 DES-108 REQ-049 REQ-050

### method `func (p parameter) validateValue(sectionName string, value any) error` `priv` (L267-289)
- @brief Validate one JSON-decoded parameter value against schema constraints.
- @satisfies DES-108 REQ-053 REQ-054 REQ-055 REQ-056 REQ-057

### method `func (p parameter) parseCLIValue(raw string) (any, error)` `priv` (L293-311)
- @brief Parse one CLI string value into the parameter schema type.
- @satisfies DES-108 REQ-017 REQ-054 REQ-055 REQ-056 REQ-057

### fn `func compact(v any) string` `priv` (L315-322)
- @brief Encode one JSON value without HTML escaping.
- @satisfies REQ-016

- const `var buf bytes.Buffer` `priv` (L316)
### fn `func jsonType(v any) string` `priv` (L326-341)
- @brief Name the JSON type in a validation error.
- @satisfies REQ-023

### fn `func sectionNames() []string` `priv` (L345-351)
- @brief List valid configuration sections in schema order.
- @satisfies DES-010

- const `var names []string` `priv` (L346)
### method `func (s section) names() []string` `priv` (L355-361)
- @brief List valid parameter names for a section.
- @satisfies DES-010

- const `var names []string` `priv` (L356)
### fn `func unknown(obj object, valid []string) string` `priv` (L365-377)
- @brief List unexpected JSON keys in lexical order.
- @satisfies REQ-053

- const `var extra []string` `priv` (L366)
### fn `func validate(root object) error` `priv` (L381-406)
- @brief Reject unknown members and invalid typed values.
- @satisfies DES-108 REQ-053

### fn `func prune(root object)` `priv` (L410-433)
- @brief Remove default-valued parameters, normalize integers, and omit empty sections.
- @satisfies REQ-049 REQ-050 REQ-051 DES-101 DES-108

### method `func (s section) effective(root object) object` `priv` (L437-470)
- @brief Resolve stored overrides against schema defaults.
- @satisfies DES-108 REQ-016 REQ-053

### fn `func resolve(path string) (*section, *parameter, error)` `priv` (L474-500)
- @brief Resolve a colon-separated section or parameter path.
- @satisfies REQ-022 DES-058

### fn `func validSurrogates(data []byte) bool` `priv` (L506-526)
- @brief Check paired UTF-16 escapes in syntactically valid JSON.
- @satisfies REQ-023

### fn `func load(path string, data []byte) (object, error)` `priv` (L530-546)
- @brief Decode a UTF-8 configuration document with an object root.
- @satisfies REQ-023

- const `var payload any` `priv` (L534)
### fn `func checkDisabled(path string) bool` `priv` (L550-561)
- @brief Read the check switch without initializing storage.
- @satisfies REQ-043 REQ-044

### fn `func LoadServiceConfig(path, home, xdgRuntimeDir string) (service.Config, error)` (L571-633)
- @brief Load and validate service runtime settings from the canonical JSON file.
- @details Treats a missing configuration file as an empty object with schema defaults; rejects invalid JSON, unknown keys, or invalid runtime settings.
- @param path Path to $HOME/.config/systemmonitor/config.json.
- @param home Resolved user home directory for fallback PID file resolution.
- @param xdgRuntimeDir Optional XDG_RUNTIME_DIR environment variable value.
- @return Validated service.Config or a descriptive error.
- @satisfies DES-058 DES-108 DES-119 DES-124 REQ-053 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 REQ-064 REQ-074 REQ-075 REQ-076 REQ-077

### fn `func persist(path string, root object) error` `priv` (L637-667)
- @brief Sync a temporary file before replacing the configuration.
- @satisfies DES-014 REQ-017 REQ-018

### fn `func bootstrap(path string) error` `priv` (L671-679)
- @brief Create absent configuration storage as an empty object.
- @satisfies REQ-052

### fn `func usage(flag string) string` `priv` (L683-697)
- @brief Generate command examples from the configuration schema.
- @satisfies REQ-023

### fn `func update(root object, s *section, p *parameter, values []string) error` `priv` (L701-728)
- @brief Apply a set or reset operation and validate the sparse result.
- @satisfies DES-101 DES-108

- const `var replacement any` `priv` (L710)
### fn `func configure(path, flag string, args []string, out io.Writer) error` `priv` (L732-790)
- @brief Validate command arity and execute one configuration handler.
- @satisfies REQ-016 REQ-017 REQ-018 REQ-019 REQ-020 REQ-021 REQ-023

- const `var s *section` `priv` (L762)
- const `var p *parameter` `priv` (L763)
- const `var fields []string` `priv` (L778)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|1-36||
|`cli.paramKind`|type|priv|22||
|`parameter`|struct|priv|30-36|type parameter struct|
|`section`|struct|priv|38-41|type section struct|
|`schema`|const|priv|49||
|`asInt`|fn|priv|235-250|func asInt(v any) (int, bool)|
|`isDefault`|method|priv|254-263|func (p parameter) isDefault(value any) bool|
|`validateValue`|method|priv|267-289|func (p parameter) validateValue(sectionName string, valu...|
|`parseCLIValue`|method|priv|293-311|func (p parameter) parseCLIValue(raw string) (any, error)|
|`compact`|fn|priv|315-322|func compact(v any) string|
|`buf`|const|priv|316||
|`jsonType`|fn|priv|326-341|func jsonType(v any) string|
|`sectionNames`|fn|priv|345-351|func sectionNames() []string|
|`names`|const|priv|346||
|`names`|method|priv|355-361|func (s section) names() []string|
|`names`|const|priv|356||
|`unknown`|fn|priv|365-377|func unknown(obj object, valid []string) string|
|`extra`|const|priv|366||
|`validate`|fn|priv|381-406|func validate(root object) error|
|`prune`|fn|priv|410-433|func prune(root object)|
|`effective`|method|priv|437-470|func (s section) effective(root object) object|
|`resolve`|fn|priv|474-500|func resolve(path string) (*section, *parameter, error)|
|`validSurrogates`|fn|priv|506-526|func validSurrogates(data []byte) bool|
|`load`|fn|priv|530-546|func load(path string, data []byte) (object, error)|
|`payload`|const|priv|534||
|`checkDisabled`|fn|priv|550-561|func checkDisabled(path string) bool|
|`LoadServiceConfig`|fn|pub|571-633|func LoadServiceConfig(path, home, xdgRuntimeDir string) ...|
|`persist`|fn|priv|637-667|func persist(path string, root object) error|
|`bootstrap`|fn|priv|671-679|func bootstrap(path string) error|
|`usage`|fn|priv|683-697|func usage(flag string) string|
|`update`|fn|priv|701-728|func update(root object, s *section, p *parameter, values...|
|`replacement`|const|priv|710||
|`configure`|fn|priv|732-790|func configure(path, flag string, args []string, out io.W...|
|`s`|const|priv|762||
|`p`|const|priv|763||
|`fields`|const|priv|778||


---

# core.go | Go | 135L | 7 symbols | 1 imports | 19 comments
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

### method `func (a application) serve(configPath string) int` `priv` (L108-128)
- @brief Load configuration and run the supervised service runtime.
- @satisfies PRJ-010 REQ-007 REQ-060 REQ-064

### method `func (a application) fail(err error) int` `priv` (L132-135)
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
|`serve`|method|priv|108-128|func (a application) serve(configPath string) int|
|`fail`|method|priv|132-135|func (a application) fail(err error) int|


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

# monitoring.go | Go | 517L | 26 symbols | 1 imports | 100 comments
> Path: `src/monitoring/monitoring.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L2-40)

### iface `type LogSink interface` (L36-40)
- @brief Decouple monitoring logging from the concrete supervisor syslog logger.
- @details Implementations must be safe for concurrent invocation.
- @satisfies DES-120 CTN-019

### struct `type Config struct` (L46-50)
- @brief Carry validated monitoring polling interval and per-module enable flags.
- @details Updated live on SIGHUP reloads via Runner.UpdateConfig.
- @satisfies PRJ-014 DES-120 REQ-074 REQ-087

### fn `func DefaultConfig() Config` (L57-63)
- @brief Construct default monitoring runtime settings.
- @details Defaults to 15s polling interval, systemctl module enabled, and 5s bounded probe timeout.
- @return Default Config value.
- @satisfies REQ-074 DES-121

### method `func (c Config) normalized() Config` `priv` (L67-78)
- @brief Normalize unset timing durations to safe bounded defaults.
- @satisfies DES-121 REQ-074

### struct `type Sample struct` (L84-94)
- @brief Capture a single point-in-time probe result for observability and alerting handoff.
- @details Produced inside THR:main#monitoring and forwarded over a bounded channel to THR:main#alerting.
- @satisfies PRJ-014 DES-120 DES-121 DES-125 REQ-078 REQ-079 REQ-080

### fn `func cloneSample(s Sample) Sample` `priv` (L98-105)
- @brief Create an isolated copy of a Sample slice-backed fields.
- @satisfies DES-121

### struct `type ModuleStatus struct` (L111-118)
- @brief Represent per-module monitoring status in REST and Web UI snapshots.
- @details Stored under mutex inside Runner and cloned when Snapshot is queried.
- @satisfies DES-121 REQ-088

### struct `type Snapshot struct` (L124-130)
- @brief Represent point-in-time monitoring status exposed via REST API and Web UI.
- @details Contains zero credentials and deep-copied module records.
- @satisfies DES-121 DES-126 REQ-088

### iface `type Module interface` (L136-140)
- @brief Abstract a single modular monitoring check executed by Runner.
- @details Implementations must honor context cancellation and must not import or invoke alerting directly.
- @satisfies PRJ-014 CTN-019 DES-120

### struct `type Registry struct` (L146-150)
- @brief Store and enumerate registered monitoring modules deterministically.
- @details Thread-safe for concurrent registration and enumeration.
- @satisfies PRJ-014 DES-120

### fn `func NewRegistry() *Registry` (L157-161)
- @brief Construct a new Registry instance.
- @details Complexity: O(1). Side effects: none.
- @return Initialized Registry pointer.
- @satisfies DES-120

### method `func (r *Registry) Register(m Module)` (L168-179)
- @brief Register a pluggable monitoring module by its canonical name.
- @details Ignores nil modules or modules with empty names. Complexity: O(1).
- @param m Module implementation to register.
- @satisfies DES-120

### method `func (r *Registry) Modules() []Module` (L186-194)
- @brief Return a snapshot slice of registered monitoring modules.
- @details Complexity: O(N) where N is the number of registered modules.
- @return Ordered slice of Module instances.
- @satisfies DES-120

### struct `type RunnerOptions struct` (L200-206)
- @brief Configure monitoring runner registry, initial settings, output channel, and optional test hooks.
- @details Optional Now callback and Logger enable deterministic testing without global state.
- @satisfies DES-120 DES-121 DES-125

### struct `type Runner struct` (L212-224)
- @brief Orchestrate periodic monitoring probes inside THR:main#monitoring.
- @details Maintains mutex-protected snapshots, supports live SIGHUP config updates, and emits samples non-blockingly over a bounded channel.
- @satisfies PRJ-014 CTN-018 CTN-019 DES-120 DES-121 DES-125 REQ-074 REQ-087

### fn `func NewRunner(opts RunnerOptions) *Runner` (L232-258)
- @brief Construct a new monitoring Runner.
- @details Initializes status entries for all currently registered modules.
- @param opts RunnerOptions specifying registry, config, channel, and optional clock/logger.
- @return Initialized Runner pointer.
- @satisfies DES-120 DES-121

### method `func (r *Runner) SetLogger(logger LogSink)` (L265-269)
- @brief Replace the monitoring runner log sink under mutex.
- @details Complexity: O(1). Side effects: updates logger reference.
- @param logger New LogSink implementation (may be nil).
- @satisfies DES-120 REQ-087

### method `func (r *Runner) UpdateConfig(cfg Config)` (L276-294)
- @brief Update polling interval and module enablement live without restarting the process.
- @details Thread-safe; sends a non-blocking notification on reloadCh so Run resets its ticker immediately.
- @param cfg Updated monitoring Config.
- @satisfies DES-121 REQ-074 REQ-087

### method `func (r *Runner) Run(ctx context.Context)` (L301-328)
- @brief Run the supervised monitoring polling loop until context cancellation.
- @details Responds dynamically to live UpdateConfig notifications by resetting the polling ticker.
- @param ctx Cancellation context owned by the supervisor.
- @satisfies PRJ-014 DES-121 DES-125 REQ-074 REQ-087

### method `func (r *Runner) RunOnce(ctx context.Context)` (L335-392)
- @brief Probe every enabled module once with bounded timeout, panic isolation, and non-blocking delivery.
- @details Updates mutex-protected snapshots even when alerting channel is full or nil.
- @param ctx Parent context bounded further by each module's ProbeTimeout.
- @satisfies DES-120 DES-121 DES-125 REQ-078 REQ-079 REQ-080

### method `func (r *Runner) probeModuleIsolated(ctx context.Context, mod Module, timeout time.Duration) (sample Sample)` `priv` (L396-438)
- @brief Execute one module Probe with bounded timeout and panic recovery.
- @satisfies DES-121 REQ-079

### method `func (r *Runner) Snapshot() Snapshot` (L445-499)
- @brief Return point-in-time monitoring status for REST API and Web UI consumers.
- @details Complexity: O(M) over M registered modules. Side effects: none.
- @return Copy of Snapshot with cloned module status entries.
- @satisfies DES-121 DES-126 REQ-088

- const `var updated string` `priv` (L483)
### method `func (r *Runner) ensureStatusLocked(name string) *ModuleStatus` `priv` (L502-509)
- @brief Ensure a ModuleStatus entry exists in statuses map while holding write lock.

### fn `func maxInt64(a, b int64) int64` `priv` (L512-517)
- @brief Clamp int64 values to a non-negative lower bound.

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|2-40||
|`LogSink`|iface|pub|36-40|type LogSink interface|
|`Config`|struct|pub|46-50|type Config struct|
|`DefaultConfig`|fn|pub|57-63|func DefaultConfig() Config|
|`normalized`|method|priv|67-78|func (c Config) normalized() Config|
|`Sample`|struct|pub|84-94|type Sample struct|
|`cloneSample`|fn|priv|98-105|func cloneSample(s Sample) Sample|
|`ModuleStatus`|struct|pub|111-118|type ModuleStatus struct|
|`Snapshot`|struct|pub|124-130|type Snapshot struct|
|`Module`|iface|pub|136-140|type Module interface|
|`Registry`|struct|pub|146-150|type Registry struct|
|`NewRegistry`|fn|pub|157-161|func NewRegistry() *Registry|
|`Register`|method|pub|168-179|func (r *Registry) Register(m Module)|
|`Modules`|method|pub|186-194|func (r *Registry) Modules() []Module|
|`RunnerOptions`|struct|pub|200-206|type RunnerOptions struct|
|`Runner`|struct|pub|212-224|type Runner struct|
|`NewRunner`|fn|pub|232-258|func NewRunner(opts RunnerOptions) *Runner|
|`SetLogger`|method|pub|265-269|func (r *Runner) SetLogger(logger LogSink)|
|`UpdateConfig`|method|pub|276-294|func (r *Runner) UpdateConfig(cfg Config)|
|`Run`|method|pub|301-328|func (r *Runner) Run(ctx context.Context)|
|`RunOnce`|method|pub|335-392|func (r *Runner) RunOnce(ctx context.Context)|
|`probeModuleIsolated`|method|priv|396-438|func (r *Runner) probeModuleIsolated(ctx context.Context,...|
|`Snapshot`|method|pub|445-499|func (r *Runner) Snapshot() Snapshot|
|`updated`|const|priv|483||
|`ensureStatusLocked`|method|priv|502-509|func (r *Runner) ensureStatusLocked(name string) *ModuleS...|
|`maxInt64`|fn|priv|512-517|func maxInt64(a, b int64) int64|


---

# systemctl.go | Go | 230L | 15 symbols | 1 imports | 47 comments
> Path: `src/monitoring/systemctl.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-50)
- type `type CommandRunner func(ctx context.Context, name string, args ...string) (stdout []byte, stderr []byte, exitCode int, err error)` (L26)
  - @brief Execute an external command bounded by context and return stdout, stderr, exit code, and start/context error.
  - @details Injected into SystemctlModule so tests never invoke host systemctl binaries.
  - @satisfies DES-120 REQ-078 REQ-079 REQ-080
- fn `func DefaultCommandRunner(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error)` (L36-50)
  - @brief Run an OS command with context cancellation and capture stdout, stderr, and exit status.
  - @details Distinguishes non-zero exit codes (returned via exitCode and *exec.ExitError) from command start or timeout errors.
  - @param ctx Context controlling execution timeout and cancellation.
  - @param name Executable name or path.
  - @param args Command-line arguments.
  - @return Captured stdout bytes, stderr bytes, numeric exit code, and execution error if any.
  - @satisfies CTN-018 DES-120 REQ-078 REQ-079
- const `var outBuf, errBuf bytes.Buffer` `priv` (L38)
- const `var exitErr *exec.ExitError` `priv` (L45)

### struct `type SystemctlModule struct` (L56-58)
- @brief Implement the pluggable systemctl system-state monitoring module.
- @details Parses trimmed lowercase stdout even on non-zero exit codes, records probe errors on empty output/timeout/start failure, and collects failed units best-effort when degraded.
- @satisfies PRJ-014 CTN-018 CTN-019 DES-120 DES-121 REQ-078 REQ-079 REQ-080

### fn `func NewSystemctlModule(runner CommandRunner) *SystemctlModule` (L66-71)
- @brief Create a systemctl monitoring module instance.
- @details Uses DefaultCommandRunner when runner is nil.
- @param runner Optional CommandRunner override for deterministic tests.
- @return Initialized SystemctlModule pointer.
- @satisfies DES-120 REQ-078

### method `func (m *SystemctlModule) Name() string` (L78-80)
- @brief Return the module identifier.
- @details Complexity: O(1).
- @return Canonical module name string.
- @satisfies DES-120

### method `func (m *SystemctlModule) Enabled(cfg Config) bool` (L88-90)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1).
- @param cfg Active monitoring Config.
- @return True when monitoring:systemctl-enabled is yes.
- @satisfies DES-120 REQ-074

### method `func (m *SystemctlModule) Probe(ctx context.Context) Sample` (L98-163)
- @brief Probe systemd system state and optionally collect failed unit names when degraded.
- @details Honors ctx deadlines, parses canonical states even on non-zero exit codes, and records probe errors when stdout is empty or execution fails/times out.
- @param ctx Bounded probe context.
- @return Normalized Sample ready for snapshot storage and alerting evaluation.
- @satisfies DES-120 DES-121 REQ-078 REQ-079 REQ-080

- const `var failedUnits []string` `priv` (L145)
### method `func (m *SystemctlModule) collectFailedUnits(parent context.Context) []string` `priv` (L167-196)
- @brief Collect failed systemd unit names best-effort within a bounded sub-timeout.
- @satisfies DES-121 REQ-080

### fn `func normalizeSystemctlState(raw string) (string, bool)` `priv` (L200-211)
- @brief Map trimmed lowercase systemctl output onto canonical state names.
- @satisfies REQ-078

### fn `func formatProbeError(stderr []byte, exitCode int, err error) string` `priv` (L215-230)
- @brief Build a clear probe error string when systemctl produced empty stdout.
- @satisfies REQ-079

- const `var exitErr *exec.ExitError` `priv` (L218)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-50||
|`monitoring.CommandRunner`|type|pub|26||
|`monitoring.DefaultCommandRunner`|fn|pub|36-50|func DefaultCommandRunner(ctx context.Context, name strin...|
|`monitoring.outBuf`|const|priv|38||
|`monitoring.exitErr`|const|priv|45||
|`SystemctlModule`|struct|pub|56-58|type SystemctlModule struct|
|`NewSystemctlModule`|fn|pub|66-71|func NewSystemctlModule(runner CommandRunner) *SystemctlM...|
|`Name`|method|pub|78-80|func (m *SystemctlModule) Name() string|
|`Enabled`|method|pub|88-90|func (m *SystemctlModule) Enabled(cfg Config) bool|
|`Probe`|method|pub|98-163|func (m *SystemctlModule) Probe(ctx context.Context) Sample|
|`failedUnits`|const|priv|145||
|`collectFailedUnits`|method|priv|167-196|func (m *SystemctlModule) collectFailedUnits(parent conte...|
|`normalizeSystemctlState`|fn|priv|200-211|func normalizeSystemctlState(raw string) (string, bool)|
|`formatProbeError`|fn|priv|215-230|func formatProbeError(stderr []byte, exitCode int, err er...|
|`exitErr`|const|priv|218||


---

# config.go | Go | 140L | 7 symbols | 1 imports | 38 comments
> Path: `src/service/config.go`

## Imports
```
import (
```

## Definitions

### mod `package service` `priv` (L2-31)

### struct `type Config struct` (L20-31)
- @brief Carry validated service, shared TCP entry-point, REST CORS, monitoring, and alerting runtime settings.
- @details Constructed by the CLI configuration loader and reloaded on SIGHUP and SIGUSR1.
- @satisfies DES-105 DES-119 DES-124 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 REQ-074 REQ-075 REQ-076 REQ-077

### fn `func DefaultConfig(home, xdgRuntimeDir string) Config` (L40-53)
- @brief Construct default service settings.
- @details Binds the single shared TCP/IP entry-point listener to 127.0.0.1:8080 with 15s shutdown timeout and canonical monitoring/alerting defaults.
- @param home User home directory for fallback PID path resolution.
- @param xdgRuntimeDir Optional XDG_RUNTIME_DIR environment value.
- @return Default Config instance.
- @satisfies CTN-017 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 REQ-074 REQ-075 REQ-076 REQ-077

### fn `func ResolvePIDFile(configured, home, xdgRuntimeDir string) string` (L63-71)
- @brief Resolve the effective PID file path.
- @details Complexity: O(1). Side effects: none.
- @param configured Explicit pid-file value from configuration (may be empty).
- @param home User home directory path.
- @param xdgRuntimeDir Value of XDG_RUNTIME_DIR (may be empty).
- @return Resolved absolute or configured PID file path.
- @satisfies REQ-058

### fn `func ResolveCORSOrigin(configured, listenHost string, listenPort int) string` (L81-86)
- @brief Resolve the effective CORS Access-Control-Allow-Origin value.
- @details Complexity: O(1). Side effects: none.
- @param configured Explicit cors-origin value from configuration (may be empty).
- @param listenHost Shared TCP/IP entry-point listen host.
- @param listenPort Shared TCP/IP entry-point listen port.
- @return Resolved CORS origin string.
- @satisfies REQ-059

### method `func (c Config) ListenAddr() string` (L93-95)
- @brief Format the shared TCP/IP entry-point bind address.
- @details Uses net.JoinHostPort to support IPv4 and IPv6 literals.
- @return Formatted host:port address string.
- @satisfies DES-119 REQ-056

### method `func (c Config) Validate() error` (L102-140)
- @brief Validate runtime service, monitoring, and alerting configuration invariants.
- @details Checks PID file, listen host presence, port range (0..65535), shutdown timeout bounds, syslog facility, and monitoring/alerting bounds.
- @return Nil if valid, or a descriptive validation error.
- @satisfies DES-119 DES-124 REQ-054 REQ-055 REQ-056 REQ-057 REQ-074 REQ-075 REQ-076 REQ-077

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`service`|mod|priv|2-31||
|`Config`|struct|pub|20-31|type Config struct|
|`DefaultConfig`|fn|pub|40-53|func DefaultConfig(home, xdgRuntimeDir string) Config|
|`ResolvePIDFile`|fn|pub|63-71|func ResolvePIDFile(configured, home, xdgRuntimeDir strin...|
|`ResolveCORSOrigin`|fn|pub|81-86|func ResolveCORSOrigin(configured, listenHost string, lis...|
|`ListenAddr`|method|pub|93-95|func (c Config) ListenAddr() string|
|`Validate`|method|pub|102-140|func (c Config) Validate() error|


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

# supervisor.go | Go | 1240L | 26 symbols | 1 imports | 92 comments
> Path: `src/service/supervisor.go`

## Imports
```
import (
```

## Definitions

### mod `package service` `priv` (L1-91)
- type `type ConfigLoader func() (Config, error)` (L68)
  - @brief Supply live configuration reloading to the supervisor.
  - @details Injected by the CLI package to avoid circular imports.
  - @satisfies REQ-064 REQ-065

### struct `type Options struct` (L74-91)
- @brief Configure supervisor version, initial config, hooks, monitoring/alerting test injectors, and signal injection.
- @details Optional Signals, OnReady, WorkerHooks, CommandRunner, PushoverEndpoint, PushoverHTTPClient, Now, ProbeTimeout, and MonitoringModules enable deterministic testing without global state.
- @satisfies DES-105 DES-112 DES-124 CTN-021 REQ-060

### struct `type responseTracker struct` `priv` (L93-96)

### method `func (rt *responseTracker) WriteHeader(code int)` (L99-102)
- @brief Record that HTTP response headers have been committed.

### method `func (rt *responseTracker) Write(p []byte) (int, error)` (L105-108)
- @brief Record implicit header commit on first body write.

### struct `type dispatchJob struct` `priv` (L110-115)

### struct `type workerSlot struct` `priv` (L117-122)

### struct `type Supervisor struct` (L128-151)
- @brief Coordinate one shared TCP/IP listener, four supervised goroutines, and signal-driven lifecycle transitions.
- @details Thread-safe implementation of web.StatusProvider with mutex-protected worker registry, channel dispatch, active monitoring and alerting workers, and WaitGroup tracking.
- @satisfies PRJ-010 PRJ-014 PRJ-015 CTN-005 CTN-014 CTN-018 DES-105 DES-112 DES-119 DES-124 DES-125 REQ-060 REQ-061 REQ-064 REQ-065 REQ-066 REQ-067 REQ-087

### fn `func NewSupervisor(opts Options) *Supervisor` (L159-240)
- @brief Construct a new service Supervisor with active HTTP, REST, monitoring, and alerting workers.
- @details Complexity: O(1). Side effects: none until Run is called.
- @param opts Supervisor configuration and optional test hooks.
- @return Initialized Supervisor pointer.
- @satisfies DES-105 DES-112 DES-124 DES-125 REQ-060 REQ-061

### method `func (s *Supervisor) Run() int` (L247-324)
- @brief Execute the supervised service lifecycle until terminated.
- @details Acquires the PID lock, binds one shared TCP listener, launches all four workers, handles SIGHUP/SIGUSR1/SIGTERM/SIGINT/SIGUSR2, and cleans up resources.
- @return ExitOK (0) on graceful shutdown, ExitHardRestart (75) on SIGUSR2, or ExitError (1) on startup failure or forced abort.
- @satisfies PRJ-010 DES-110 DES-111 DES-112 DES-119 REQ-060 REQ-061 REQ-062 REQ-063 REQ-064 REQ-065 REQ-066 REQ-067

### method `func (s *Supervisor) AppStatus() web.AppStatusSnapshot` (L331-359)
- @brief Return a thread-safe snapshot of application status.
- @details Complexity: O(1). Side effects: none. Reports the single shared TCP/IP listening address consistently across ListenAddress, HTTPAddress, and RESTAddress.
- @return web.AppStatusSnapshot reflecting live counters and bound listening endpoint.
- @satisfies PRJ-012 DES-119 REQ-069 REQ-071

- const `var lastReload string` `priv` (L340)
### method `func (s *Supervisor) Threads() []web.ThreadSnapshot` (L366-374)
- @brief Return ordered status snapshots for all four supervised workers.
- @details Complexity: O(1) over four workers. Side effects: none.
- @return Slice of four web.ThreadSnapshot entries.
- @satisfies PRJ-012 DES-112 REQ-061 REQ-069

### method `func (s *Supervisor) SystemMetrics() (sysinfo.SystemMetrics, error)` (L381-383)
- @brief Collect host CPU, load, memory, and uptime metrics.
- @details Delegates to sysinfo.Collector.
- @return sysinfo.SystemMetrics snapshot or error.
- @satisfies PRJ-012 DES-106 REQ-070

### method `func (s *Supervisor) MonitoringStatus() monitoring.Snapshot` (L390-392)
- @brief Return a thread-safe snapshot of modular monitoring state and module probe results.
- @details Delegates to monitoring.Runner.Snapshot.
- @return monitoring.Snapshot copy.
- @satisfies PRJ-014 DES-121 DES-126 REQ-088

### method `func (s *Supervisor) AlertingStatus() alerting.Snapshot` (L399-401)
- @brief Return a thread-safe snapshot of alerting hysteresis states and recent delivery events.
- @details Delegates to alerting.Engine.Snapshot; never exposes Pushover credentials.
- @return alerting.Snapshot copy.
- @satisfies PRJ-015 CTN-020 DES-122 DES-126 REQ-088

### method `func (s *Supervisor) CORSOrigin() string` (L408-418)
- @brief Resolve the active CORS origin from current config and the single bound listening address.
- @details Automatically derives http://<bound-addr> when rest_server:cors-origin is empty.
- @return Configured or auto-derived CORS origin string.
- @satisfies REQ-059 REQ-069

### method `func (s *Supervisor) Now() time.Time` (L425-430)
- @brief Return the current UTC timestamp (using injected clock when configured).
- @details Complexity: O(1).
- @return Current time.Time in UTC.
- @satisfies REQ-069 DES-124

### method `func (s *Supervisor) ListenAddress() string` (L437-441)
- @brief Return the live bound shared TCP/IP entry-point address.
- @details Useful when binding port 0 in tests or inspecting the single runtime endpoint.
- @return Bound host:port string.
- @satisfies DES-119 REQ-056 REQ-068 REQ-069

### method `func (s *Supervisor) HTTPAddress() string` (L448-450)
- @brief Return the live bound HTTP address on the shared listener.
- @details Equivalent to ListenAddress because HTTP and REST share one TCP/IP entry point.
- @return Bound host:port string.
- @satisfies DES-119 REQ-068

### method `func (s *Supervisor) RESTAddress() string` (L457-459)
- @brief Return the live bound REST address on the shared listener.
- @details Equivalent to ListenAddress because HTTP and REST share one TCP/IP entry point.
- @return Bound host:port string.
- @satisfies DES-119 REQ-069

### method `func (s *Supervisor) currentConfig() Config` `priv` (L462-466)
- @brief Return a copy of the active Config under read lock.

### method `func (s *Supervisor) getLogger() *Logger` `priv` (L469-473)
- @brief Return the active Logger under read lock.

### method `func (s *Supervisor) setLogger(l *Logger)` `priv` (L476-490)
- @brief Swap the active Logger safely under write lock and propagate to monitoring and alerting workers.

### method `func (s *Supervisor) setWorkerState(id, state, detail, errMsg string)` `priv` (L494-515)
- @brief Update a worker's observable state and log the transition.
- @satisfies DES-112 REQ-061 REQ-063

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`service`|mod|priv|1-91||
|`service.ConfigLoader`|type|pub|68||
|`Options`|struct|pub|74-91|type Options struct|
|`responseTracker`|struct|priv|93-96|type responseTracker struct|
|`WriteHeader`|method|pub|99-102|func (rt *responseTracker) WriteHeader(code int)|
|`Write`|method|pub|105-108|func (rt *responseTracker) Write(p []byte) (int, error)|
|`dispatchJob`|struct|priv|110-115|type dispatchJob struct|
|`workerSlot`|struct|priv|117-122|type workerSlot struct|
|`Supervisor`|struct|pub|128-151|type Supervisor struct|
|`NewSupervisor`|fn|pub|159-240|func NewSupervisor(opts Options) *Supervisor|
|`Run`|method|pub|247-324|func (s *Supervisor) Run() int|
|`AppStatus`|method|pub|331-359|func (s *Supervisor) AppStatus() web.AppStatusSnapshot|
|`lastReload`|const|priv|340||
|`Threads`|method|pub|366-374|func (s *Supervisor) Threads() []web.ThreadSnapshot|
|`SystemMetrics`|method|pub|381-383|func (s *Supervisor) SystemMetrics() (sysinfo.SystemMetri...|
|`MonitoringStatus`|method|pub|390-392|func (s *Supervisor) MonitoringStatus() monitoring.Snapshot|
|`AlertingStatus`|method|pub|399-401|func (s *Supervisor) AlertingStatus() alerting.Snapshot|
|`CORSOrigin`|method|pub|408-418|func (s *Supervisor) CORSOrigin() string|
|`Now`|method|pub|425-430|func (s *Supervisor) Now() time.Time|
|`ListenAddress`|method|pub|437-441|func (s *Supervisor) ListenAddress() string|
|`HTTPAddress`|method|pub|448-450|func (s *Supervisor) HTTPAddress() string|
|`RESTAddress`|method|pub|457-459|func (s *Supervisor) RESTAddress() string|
|`currentConfig`|method|priv|462-466|func (s *Supervisor) currentConfig() Config|
|`getLogger`|method|priv|469-473|func (s *Supervisor) getLogger() *Logger|
|`setLogger`|method|priv|476-490|func (s *Supervisor) setLogger(l *Logger)|
|`setWorkerState`|method|priv|494-515|func (s *Supervisor) setWorkerState(id, state, detail, er...|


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

# app.js | JavaScript | 336L | 14 symbols | 0 imports | 0 comments
> Path: `src/web/assets/app.js`

## Definitions

### fn `const byId = (id) => document.getElementById(id)` (L4-18)

### fn `function formatBytes(bytes)` (L6-18)

### fn `function formatDuration(seconds)` (L20-35)

### fn `function updateClock()` (L37-41)

### fn `function stateClass(state)` (L43-63)

### fn `function setText(id, value)` (L65-70)

### fn `function appendCell(tr, text)` (L72-76)

### fn `function appendPillCell(tr, label, state)` (L78-85)

### fn `function renderMonitoring(mon)` (L87-129)

### fn `function renderAlerting(alerting)` (L131-190)

### fn `function setBar(id, pct)` (L192-195)

### fn `function renderStatus(data)` (L197-281)

### fn `async function start()` (L283-333)

### fn `async function poll()` (L309-329)

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`byId`|fn||4-18|const byId = (id) => document.getElementById(id)|
|`formatBytes`|fn||6-18|function formatBytes(bytes)|
|`formatDuration`|fn||20-35|function formatDuration(seconds)|
|`updateClock`|fn||37-41|function updateClock()|
|`stateClass`|fn||43-63|function stateClass(state)|
|`setText`|fn||65-70|function setText(id, value)|
|`appendCell`|fn||72-76|function appendCell(tr, text)|
|`appendPillCell`|fn||78-85|function appendPillCell(tr, label, state)|
|`renderMonitoring`|fn||87-129|function renderMonitoring(mon)|
|`renderAlerting`|fn||131-190|function renderAlerting(alerting)|
|`setBar`|fn||192-195|function setBar(id, pct)|
|`renderStatus`|fn||197-281|function renderStatus(data)|
|`start`|fn||283-333|async function start()|
|`poll`|fn||309-329|async function poll()|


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

# rest_server.go | Go | 155L | 6 symbols | 1 imports | 20 comments
> Path: `src/web/rest_server.go`

## Imports
```
import (
```

## Definitions

### mod `package web` `priv` (L1-26)

### struct `type ThreadSnapshot struct` (L16-26)
- @brief Represent a point-in-time worker thread state snapshot.
- @details Returned by /api/v1/threads and embedded in /api/v1/status.
- @satisfies PRJ-012 DES-112 REQ-061 REQ-069

### struct `type AppStatusSnapshot struct` (L32-46)
- @brief Represent a point-in-time service status snapshot.
- @details Returned inside /api/v1/status alongside threads and system metrics.
- @satisfies PRJ-012 REQ-069 REQ-071

### iface `type StatusProvider interface` (L52-60)
- @brief Decouple REST handlers from the concrete supervisor implementation.
- @details All methods must be safe for concurrent HTTP handler invocation.
- @satisfies DES-107 DES-113 DES-126 REQ-069 REQ-088

### fn `func NewRESTHandler(provider StatusProvider) http.Handler` (L68-135)
- @brief Build the REST API HTTP handler.
- @details Registers GET /api/v1/health, /api/v1/status, /api/v1/threads, /api/v1/system, /api/v1/monitoring, and /api/v1/alerts with CORS and no-store headers.
- @param provider Thread-safe StatusProvider supplying application, thread, system, monitoring, and alerting snapshots.
- @return Configured http.Handler.
- @satisfies PRJ-005 PRJ-012 CTN-005 CTN-014 CTN-020 DES-107 DES-113 DES-126 REQ-069 REQ-088

### fn `func corsMiddleware(provider StatusProvider, next http.Handler) http.Handler` `priv` (L139-155)
- @brief Apply configured CORS headers and handle OPTIONS preflight requests.
- @satisfies DES-113 REQ-059 REQ-069

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`web`|mod|priv|1-26||
|`ThreadSnapshot`|struct|pub|16-26|type ThreadSnapshot struct|
|`AppStatusSnapshot`|struct|pub|32-46|type AppStatusSnapshot struct|
|`StatusProvider`|iface|pub|52-60|type StatusProvider interface|
|`NewRESTHandler`|fn|pub|68-135|func NewRESTHandler(provider StatusProvider) http.Handler|
|`corsMiddleware`|fn|priv|139-155|func corsMiddleware(provider StatusProvider, next http.Ha...|


---

## Traceability Index (SRS -> Symbols)

| Requirement ID | Symbols |
|---|---|
| **CTN-005** | `src/cli/core.go:Run (L48)`, `src/service/supervisor.go:Supervisor (L128)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/web/rest_server.go:NewRESTHandler (L68)` |
| **CTN-006** | `src/cli/core.go:Run (L48)`, `src/cli/version_check.go:fetch (L62)` |
| **CTN-007** | `src/cli/version_check.go:saveCache (L141)` |
| **CTN-008** | `src/cli/version_check.go:checkVersions (L156)` |
| **CTN-009** | `src/cli/management.go:upgrade (L56)`, `src/cli/management.go:uninstall (L99)` |
| **CTN-014** | `src/service/pidfile.go:AcquirePIDFile (L29)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/syslog.go:Logger (L17)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/web/rest_server.go:NewRESTHandler (L68)` |
| **CTN-017** | `src/cli/config.go:schema (L49)`, `src/service/config.go:DefaultConfig (L40)` |
| **CTN-018** | `src/alerting/engine.go:Engine (L220)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:NewPushoverClient (L56)`, `src/alerting/pushover.go:Send (L118)`, `src/monitoring/monitoring.go:Runner (L212)`, `src/monitoring/systemctl.go:DefaultCommandRunner (L36)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/service/supervisor.go:Supervisor (L128)` |
| **CTN-019** | `src/monitoring/monitoring.go:LogSink (L36)`, `src/monitoring/monitoring.go:Module (L136)`, `src/monitoring/monitoring.go:Runner (L212)`, `src/monitoring/systemctl.go:SystemctlModule (L56)` |
| **CTN-020** | `src/alerting/engine.go:LogSink (L58)`, `src/alerting/engine.go:Config (L68)`, `src/alerting/engine.go:PushoverConfigured (L104)`, `src/alerting/engine.go:AlertKeySnapshot (L139)`, `src/alerting/engine.go:Event (L156)`, `src/alerting/engine.go:Snapshot (L171)`, `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:ProcessSample (L336)`, `src/alerting/engine.go:planNotificationLocked (L422)`, `src/alerting/engine.go:deliverNotification (L496)`, `src/alerting/engine.go:Snapshot (L555)`, `src/alerting/engine.go:formatMessage (L622)`, `src/alerting/pushover.go:PushoverMessage (L33)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:RedactSecrets (L88)`, `src/alerting/pushover.go:Send (L118)`, `src/service/supervisor.go:AlertingStatus (L399)`, `src/web/rest_server.go:NewRESTHandler (L68)` |
| **CTN-021** | `src/alerting/engine.go:Engine (L220)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:NewPushoverClient (L56)`, `src/alerting/pushover.go:Endpoint (L76)`, `src/alerting/pushover.go:Send (L118)`, `src/cli/config.go:schema (L49)`, `src/service/supervisor.go:Options (L74)` |
| **DES-003** | `src/cli/core.go:Run (L48)` |
| **DES-004** | `src/cli/core.go:Run (L48)` |
| **DES-005** | `src/cli/management.go:upgrade (L56)`, `src/cli/management.go:uninstall (L99)` |
| **DES-006** | `src/cli/version_check.go:checkVersions (L156)` |
| **DES-007** | `src/cli/version_check.go:checkVersions (L156)` |
| **DES-008** | `src/cli/version_check.go:notify (L33)` |
| **DES-010** | `src/cli/config.go:schema (L49)`, `src/cli/config.go:sectionNames (L345)`, `src/cli/config.go:names (L355)` |
| **DES-012** | `src/cli/render.go:write (L53)`, `src/cli/render.go:render (L171)` |
| **DES-013** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)`, `src/cli/render.go:table (L13)` |
| **DES-014** | `src/cli/config.go:persist (L637)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **DES-053** | `src/cli/render.go:table (L13)` |
| **DES-054** | `src/cli/render.go:table (L13)` |
| **DES-055** | `src/cli/render.go:table (L13)` |
| **DES-056** | `src/cli/render.go:table (L13)` |
| **DES-058** | `src/cli/config.go:resolve (L474)`, `src/cli/config.go:LoadServiceConfig (L571)` |
| **DES-072** | `src/cli/core.go:Version (L23)` |
| **DES-101** | `src/cli/config.go:isDefault (L254)`, `src/cli/config.go:prune (L410)`, `src/cli/config.go:update (L701)` |
| **DES-102** | `src/cli/render.go:table (L13)` |
| **DES-105** | `src/service/config.go:Config (L20)`, `src/service/pidfile.go:PIDFile (L16)`, `src/service/supervisor.go:Options (L74)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:NewSupervisor (L159)`, `src/service/syslog.go:Logger (L17)` |
| **DES-106** | `src/service/supervisor.go:SystemMetrics (L381)`, `src/sysinfo/metrics.go:LoadAvg (L21)`, `src/sysinfo/metrics.go:CPUStats (L31)`, `src/sysinfo/metrics.go:MemoryStats (L43)`, `src/sysinfo/metrics.go:SystemMetrics (L59)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/sysinfo/metrics.go:NewCollector (L92)`, `src/sysinfo/metrics.go:Collect (L104)` |
| **DES-107** | `src/web/rest_server.go:StatusProvider (L52)`, `src/web/rest_server.go:NewRESTHandler (L68)` |
| **DES-108** | `src/cli/config.go:schema (L49)`, `src/cli/config.go:asInt (L235)`, `src/cli/config.go:isDefault (L254)`, `src/cli/config.go:validateValue (L267)`, `src/cli/config.go:parseCLIValue (L293)`, `src/cli/config.go:validate (L381)`, `src/cli/config.go:prune (L410)`, `src/cli/config.go:effective (L437)`, `src/cli/config.go:LoadServiceConfig (L571)`, `src/cli/config.go:update (L701)` |
| **DES-109** | `src/cli/render.go:printNode (L69)`, `src/cli/render.go:infoNode (L107)`, `src/cli/render.go:render (L171)` |
| **DES-110** | `src/service/pidfile.go:PIDFile (L16)`, `src/service/pidfile.go:AcquirePIDFile (L29)`, `src/service/pidfile.go:Path (L75)`, `src/service/pidfile.go:PID (L87)`, `src/service/pidfile.go:Release (L99)`, `src/service/supervisor.go:Run (L247)` |
| **DES-111** | `src/service/supervisor.go:Run (L247)`, `src/service/syslog.go:Logger (L17)`, `src/service/syslog.go:ParseFacility (L31)`, `src/service/syslog.go:NewLogger (L67)`, `src/service/syslog.go:UsingSyslog (L101)`, `src/service/syslog.go:Info (L116)`, `src/service/syslog.go:Warning (L126)`, `src/service/syslog.go:Error (L136)`, `src/service/syslog.go:Close (L145)`, `src/service/syslog.go:log (L161)`, `src/service/syslog.go:writeFallback (L187)`, `src/service/syslog.go:writeFallbackLocked (L195)` |
| **DES-112** | `src/service/supervisor.go:Options (L74)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:NewSupervisor (L159)`, `src/service/supervisor.go:Run (L247)`, `src/service/supervisor.go:Threads (L366)`, `src/service/supervisor.go:setWorkerState (L494)`, `src/web/rest_server.go:ThreadSnapshot (L16)` |
| **DES-113** | `src/web/rest_server.go:StatusProvider (L52)`, `src/web/rest_server.go:NewRESTHandler (L68)`, `src/web/rest_server.go:corsMiddleware (L139)` |
| **DES-119** | `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:ListenAddr (L93)`, `src/service/config.go:Validate (L102)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:Run (L247)`, `src/service/supervisor.go:AppStatus (L331)`, `src/service/supervisor.go:ListenAddress (L437)`, `src/service/supervisor.go:HTTPAddress (L448)`, `src/service/supervisor.go:RESTAddress (L457)` |
| **DES-120** | `src/monitoring/monitoring.go:LogSink (L36)`, `src/monitoring/monitoring.go:Config (L46)`, `src/monitoring/monitoring.go:Sample (L84)`, `src/monitoring/monitoring.go:Module (L136)`, `src/monitoring/monitoring.go:Registry (L146)`, `src/monitoring/monitoring.go:NewRegistry (L157)`, `src/monitoring/monitoring.go:Register (L168)`, `src/monitoring/monitoring.go:Modules (L186)`, `src/monitoring/monitoring.go:RunnerOptions (L200)`, `src/monitoring/monitoring.go:Runner (L212)`, `src/monitoring/monitoring.go:NewRunner (L232)`, `src/monitoring/monitoring.go:SetLogger (L265)`, `src/monitoring/monitoring.go:RunOnce (L335)`, `src/monitoring/systemctl.go:CommandRunner (L26)`, `src/monitoring/systemctl.go:DefaultCommandRunner (L36)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemctl.go:NewSystemctlModule (L66)`, `src/monitoring/systemctl.go:Name (L78)`, `src/monitoring/systemctl.go:Enabled (L88)`, `src/monitoring/systemctl.go:Probe (L98)` |
| **DES-121** | `src/monitoring/monitoring.go:DefaultConfig (L57)`, `src/monitoring/monitoring.go:normalized (L67)`, `src/monitoring/monitoring.go:Sample (L84)`, `src/monitoring/monitoring.go:cloneSample (L98)`, `src/monitoring/monitoring.go:ModuleStatus (L111)`, `src/monitoring/monitoring.go:Snapshot (L124)`, `src/monitoring/monitoring.go:RunnerOptions (L200)`, `src/monitoring/monitoring.go:Runner (L212)`, `src/monitoring/monitoring.go:NewRunner (L232)`, `src/monitoring/monitoring.go:UpdateConfig (L276)`, `src/monitoring/monitoring.go:Run (L301)`, `src/monitoring/monitoring.go:RunOnce (L335)`, `src/monitoring/monitoring.go:probeModuleIsolated (L396)`, `src/monitoring/monitoring.go:Snapshot (L445)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemctl.go:Probe (L98)`, `src/monitoring/systemctl.go:collectFailedUnits (L167)`, `src/service/supervisor.go:MonitoringStatus (L390)` |
| **DES-122** | `src/alerting/engine.go:LogSink (L58)`, `src/alerting/engine.go:Config (L68)`, `src/alerting/engine.go:AlertKeySnapshot (L139)`, `src/alerting/engine.go:Event (L156)`, `src/alerting/engine.go:Snapshot (L171)`, `src/alerting/engine.go:EngineOptions (L193)`, `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:NewEngine (L244)`, `src/alerting/engine.go:SetLogger (L282)`, `src/alerting/engine.go:UpdateConfig (L293)`, `src/alerting/engine.go:Run (L306)`, `src/alerting/engine.go:ProcessSample (L336)`, `src/alerting/engine.go:Snapshot (L555)`, `src/alerting/engine.go:recordEventLocked (L664)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/service/supervisor.go:AlertingStatus (L399)` |
| **DES-123** | `src/alerting/engine.go:EngineOptions (L193)`, `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:NewEngine (L244)`, `src/alerting/engine.go:deliverNotification (L496)`, `src/alerting/pushover.go:PushoverMessage (L33)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:NewPushoverClient (L56)`, `src/alerting/pushover.go:Endpoint (L76)`, `src/alerting/pushover.go:RedactSecrets (L88)`, `src/alerting/pushover.go:Send (L118)` |
| **DES-124** | `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:Validate (L102)`, `src/service/supervisor.go:Options (L74)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:NewSupervisor (L159)`, `src/service/supervisor.go:Now (L425)` |
| **DES-125** | `src/alerting/engine.go:Run (L306)`, `src/monitoring/monitoring.go:Sample (L84)`, `src/monitoring/monitoring.go:RunnerOptions (L200)`, `src/monitoring/monitoring.go:Runner (L212)`, `src/monitoring/monitoring.go:Run (L301)`, `src/monitoring/monitoring.go:RunOnce (L335)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:NewSupervisor (L159)` |
| **DES-126** | `src/alerting/engine.go:Snapshot (L171)`, `src/alerting/engine.go:Snapshot (L555)`, `src/monitoring/monitoring.go:Snapshot (L124)`, `src/monitoring/monitoring.go:Snapshot (L445)`, `src/service/supervisor.go:MonitoringStatus (L390)`, `src/service/supervisor.go:AlertingStatus (L399)`, `src/web/rest_server.go:StatusProvider (L52)`, `src/web/rest_server.go:NewRESTHandler (L68)` |
| **PRJ-003** | `src/cli/core.go:Run (L48)` |
| **PRJ-004** | `src/cli/core.go:Run (L48)` |
| **PRJ-005** | `src/cli/core.go:Run (L48)`, `src/web/rest_server.go:NewRESTHandler (L68)` |
| **PRJ-006** | `src/cli/core.go:Run (L48)` |
| **PRJ-010** | `src/cli/core.go:Run (L48)`, `src/cli/core.go:serve (L108)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:Run (L247)` |
| **PRJ-012** | `src/service/supervisor.go:AppStatus (L331)`, `src/service/supervisor.go:Threads (L366)`, `src/service/supervisor.go:SystemMetrics (L381)`, `src/sysinfo/metrics.go:SystemMetrics (L59)`, `src/sysinfo/metrics.go:Collect (L104)`, `src/web/rest_server.go:ThreadSnapshot (L16)`, `src/web/rest_server.go:AppStatusSnapshot (L32)`, `src/web/rest_server.go:NewRESTHandler (L68)` |
| **PRJ-014** | `src/monitoring/monitoring.go:Config (L46)`, `src/monitoring/monitoring.go:Sample (L84)`, `src/monitoring/monitoring.go:Module (L136)`, `src/monitoring/monitoring.go:Registry (L146)`, `src/monitoring/monitoring.go:Runner (L212)`, `src/monitoring/monitoring.go:Run (L301)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:MonitoringStatus (L390)` |
| **PRJ-015** | `src/alerting/engine.go:Config (L68)`, `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:Run (L306)`, `src/alerting/engine.go:ProcessSample (L336)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:Send (L118)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:AlertingStatus (L399)` |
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
| **REQ-016** | `src/cli/config.go:compact (L315)`, `src/cli/config.go:effective (L437)`, `src/cli/config.go:configure (L732)` |
| **REQ-017** | `src/cli/config.go:parseCLIValue (L293)`, `src/cli/config.go:persist (L637)`, `src/cli/config.go:configure (L732)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **REQ-018** | `src/cli/config.go:persist (L637)`, `src/cli/config.go:configure (L732)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **REQ-019** | `src/cli/config.go:configure (L732)`, `src/cli/render.go:printNode (L69)`, `src/cli/render.go:render (L171)` |
| **REQ-020** | `src/cli/config.go:configure (L732)`, `src/cli/render.go:infoNode (L107)`, `src/cli/render.go:render (L171)` |
| **REQ-021** | `src/cli/config.go:configure (L732)` |
| **REQ-022** | `src/cli/config.go:resolve (L474)` |
| **REQ-023** | `src/cli/config.go:jsonType (L326)`, `src/cli/config.go:validSurrogates (L506)`, `src/cli/config.go:load (L530)`, `src/cli/config.go:usage (L683)`, `src/cli/config.go:configure (L732)`, `src/cli/core.go:fail (L132)` |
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
| **REQ-042** | `src/cli/config.go:schema (L49)` |
| **REQ-043** | `src/cli/config.go:checkDisabled (L550)`, `src/cli/core.go:dispatch (L65)` |
| **REQ-044** | `src/cli/config.go:checkDisabled (L550)` |
| **REQ-045** | `src/cli/core.go:dispatch (L65)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-046** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-047** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)`, `src/cli/version_check.go:versionTuple (L113)` |
| **REQ-048** | `src/cli/core.go:Run (L48)` |
| **REQ-049** | `src/cli/config.go:isDefault (L254)`, `src/cli/config.go:prune (L410)` |
| **REQ-050** | `src/cli/config.go:isDefault (L254)`, `src/cli/config.go:prune (L410)` |
| **REQ-051** | `src/cli/config.go:prune (L410)` |
| **REQ-052** | `src/cli/config.go:bootstrap (L671)` |
| **REQ-053** | `src/cli/config.go:validateValue (L267)`, `src/cli/config.go:unknown (L365)`, `src/cli/config.go:validate (L381)`, `src/cli/config.go:effective (L437)`, `src/cli/config.go:LoadServiceConfig (L571)` |
| **REQ-054** | `src/cli/config.go:schema (L49)`, `src/cli/config.go:validateValue (L267)`, `src/cli/config.go:parseCLIValue (L293)`, `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:DefaultConfig (L40)`, `src/service/config.go:Validate (L102)` |
| **REQ-055** | `src/cli/config.go:schema (L49)`, `src/cli/config.go:validateValue (L267)`, `src/cli/config.go:parseCLIValue (L293)`, `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:DefaultConfig (L40)`, `src/service/config.go:Validate (L102)`, `src/service/syslog.go:ParseFacility (L31)`, `src/service/syslog.go:NewLogger (L67)` |
| **REQ-056** | `src/cli/config.go:schema (L49)`, `src/cli/config.go:validateValue (L267)`, `src/cli/config.go:parseCLIValue (L293)`, `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:DefaultConfig (L40)`, `src/service/config.go:ListenAddr (L93)`, `src/service/config.go:Validate (L102)`, `src/service/supervisor.go:ListenAddress (L437)` |
| **REQ-057** | `src/cli/config.go:schema (L49)`, `src/cli/config.go:validateValue (L267)`, `src/cli/config.go:parseCLIValue (L293)`, `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:DefaultConfig (L40)`, `src/service/config.go:Validate (L102)` |
| **REQ-058** | `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:DefaultConfig (L40)`, `src/service/config.go:ResolvePIDFile (L63)` |
| **REQ-059** | `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:DefaultConfig (L40)`, `src/service/config.go:ResolveCORSOrigin (L81)`, `src/service/supervisor.go:CORSOrigin (L408)`, `src/web/rest_server.go:corsMiddleware (L139)` |
| **REQ-060** | `src/cli/core.go:Run (L48)`, `src/cli/core.go:dispatch (L65)`, `src/cli/core.go:serve (L108)`, `src/service/supervisor.go:Options (L74)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:NewSupervisor (L159)`, `src/service/supervisor.go:Run (L247)` |
| **REQ-061** | `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:NewSupervisor (L159)`, `src/service/supervisor.go:Run (L247)`, `src/service/supervisor.go:Threads (L366)`, `src/service/supervisor.go:setWorkerState (L494)`, `src/web/rest_server.go:ThreadSnapshot (L16)` |
| **REQ-062** | `src/service/pidfile.go:PIDFile (L16)`, `src/service/pidfile.go:AcquirePIDFile (L29)`, `src/service/supervisor.go:Run (L247)` |
| **REQ-063** | `src/service/supervisor.go:Run (L247)`, `src/service/supervisor.go:setWorkerState (L494)`, `src/service/syslog.go:Logger (L17)`, `src/service/syslog.go:NewLogger (L67)`, `src/service/syslog.go:Info (L116)`, `src/service/syslog.go:Warning (L126)`, `src/service/syslog.go:Error (L136)`, `src/service/syslog.go:log (L161)` |
| **REQ-064** | `src/cli/config.go:LoadServiceConfig (L571)`, `src/cli/core.go:serve (L108)`, `src/service/supervisor.go:ConfigLoader (L68)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:Run (L247)` |
| **REQ-065** | `src/service/supervisor.go:ConfigLoader (L68)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:Run (L247)` |
| **REQ-066** | `src/service/pidfile.go:Release (L99)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:Run (L247)`, `src/service/syslog.go:Close (L145)` |
| **REQ-067** | `src/service/pidfile.go:Release (L99)`, `src/service/supervisor.go:Supervisor (L128)`, `src/service/supervisor.go:Run (L247)`, `src/service/syslog.go:Close (L145)` |
| **REQ-068** | `src/service/supervisor.go:ListenAddress (L437)`, `src/service/supervisor.go:HTTPAddress (L448)` |
| **REQ-069** | `src/service/supervisor.go:AppStatus (L331)`, `src/service/supervisor.go:Threads (L366)`, `src/service/supervisor.go:CORSOrigin (L408)`, `src/service/supervisor.go:Now (L425)`, `src/service/supervisor.go:ListenAddress (L437)`, `src/service/supervisor.go:RESTAddress (L457)`, `src/web/rest_server.go:ThreadSnapshot (L16)`, `src/web/rest_server.go:AppStatusSnapshot (L32)`, `src/web/rest_server.go:StatusProvider (L52)`, `src/web/rest_server.go:NewRESTHandler (L68)`, `src/web/rest_server.go:corsMiddleware (L139)` |
| **REQ-070** | `src/service/supervisor.go:SystemMetrics (L381)`, `src/sysinfo/metrics.go:LoadAvg (L21)`, `src/sysinfo/metrics.go:CPUStats (L31)`, `src/sysinfo/metrics.go:MemoryStats (L43)`, `src/sysinfo/metrics.go:SystemMetrics (L59)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/sysinfo/metrics.go:NewCollector (L92)`, `src/sysinfo/metrics.go:Collect (L104)`, `src/sysinfo/metrics.go:computeCPU (L139)`, `src/sysinfo/metrics.go:readLoadAvg (L180)`, `src/sysinfo/metrics.go:readCPUSample (L206)`, `src/sysinfo/metrics.go:readMemInfo (L248)`, `src/sysinfo/metrics.go:readUptime (L322)` |
| **REQ-071** | `src/service/supervisor.go:AppStatus (L331)`, `src/web/rest_server.go:AppStatusSnapshot (L32)` |
| **REQ-074** | `src/cli/config.go:schema (L49)`, `src/cli/config.go:LoadServiceConfig (L571)`, `src/monitoring/monitoring.go:Config (L46)`, `src/monitoring/monitoring.go:DefaultConfig (L57)`, `src/monitoring/monitoring.go:normalized (L67)`, `src/monitoring/monitoring.go:Runner (L212)`, `src/monitoring/monitoring.go:UpdateConfig (L276)`, `src/monitoring/monitoring.go:Run (L301)`, `src/monitoring/systemctl.go:Enabled (L88)`, `src/service/config.go:Config (L20)`, `src/service/config.go:DefaultConfig (L40)`, `src/service/config.go:Validate (L102)` |
| **REQ-075** | `src/alerting/engine.go:Config (L68)`, `src/alerting/engine.go:DefaultConfig (L85)`, `src/alerting/engine.go:normalized (L110)`, `src/alerting/engine.go:UpdateConfig (L293)`, `src/cli/config.go:schema (L49)`, `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:DefaultConfig (L40)`, `src/service/config.go:Validate (L102)` |
| **REQ-076** | `src/alerting/engine.go:Config (L68)`, `src/alerting/engine.go:DefaultConfig (L85)`, `src/alerting/engine.go:normalized (L110)`, `src/alerting/engine.go:UpdateConfig (L293)`, `src/cli/config.go:schema (L49)`, `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:DefaultConfig (L40)`, `src/service/config.go:Validate (L102)` |
| **REQ-077** | `src/alerting/engine.go:Config (L68)`, `src/alerting/engine.go:DefaultConfig (L85)`, `src/alerting/engine.go:normalized (L110)`, `src/alerting/engine.go:UpdateConfig (L293)`, `src/cli/config.go:schema (L49)`, `src/cli/config.go:LoadServiceConfig (L571)`, `src/service/config.go:Config (L20)`, `src/service/config.go:DefaultConfig (L40)`, `src/service/config.go:Validate (L102)` |
| **REQ-078** | `src/monitoring/monitoring.go:Sample (L84)`, `src/monitoring/monitoring.go:RunOnce (L335)`, `src/monitoring/systemctl.go:CommandRunner (L26)`, `src/monitoring/systemctl.go:DefaultCommandRunner (L36)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemctl.go:NewSystemctlModule (L66)`, `src/monitoring/systemctl.go:Probe (L98)`, `src/monitoring/systemctl.go:normalizeSystemctlState (L200)` |
| **REQ-079** | `src/monitoring/monitoring.go:Sample (L84)`, `src/monitoring/monitoring.go:RunOnce (L335)`, `src/monitoring/monitoring.go:probeModuleIsolated (L396)`, `src/monitoring/systemctl.go:CommandRunner (L26)`, `src/monitoring/systemctl.go:DefaultCommandRunner (L36)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemctl.go:Probe (L98)`, `src/monitoring/systemctl.go:formatProbeError (L215)` |
| **REQ-080** | `src/monitoring/monitoring.go:Sample (L84)`, `src/monitoring/monitoring.go:RunOnce (L335)`, `src/monitoring/systemctl.go:CommandRunner (L26)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemctl.go:Probe (L98)`, `src/monitoring/systemctl.go:collectFailedUnits (L167)` |
| **REQ-081** | `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:Run (L306)`, `src/alerting/engine.go:ProcessSample (L336)` |
| **REQ-082** | `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:ProcessSample (L336)` |
| **REQ-083** | `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:ProcessSample (L336)`, `src/alerting/engine.go:planNotificationLocked (L422)` |
| **REQ-084** | `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:ProcessSample (L336)`, `src/alerting/engine.go:planNotificationLocked (L422)`, `src/alerting/engine.go:deliverNotification (L496)`, `src/alerting/engine.go:pruneSentLocked (L675)` |
| **REQ-085** | `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:Run (L306)`, `src/alerting/engine.go:ProcessSample (L336)`, `src/alerting/engine.go:deliverNotification (L496)`, `src/alerting/engine.go:formatMessage (L622)`, `src/alerting/pushover.go:PushoverMessage (L33)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:NewPushoverClient (L56)`, `src/alerting/pushover.go:Send (L118)` |
| **REQ-086** | `src/alerting/engine.go:PushoverConfigured (L104)`, `src/alerting/engine.go:Event (L156)`, `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:ProcessSample (L336)`, `src/alerting/engine.go:planNotificationLocked (L422)`, `src/alerting/engine.go:deliverNotification (L496)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:RedactSecrets (L88)`, `src/alerting/pushover.go:Send (L118)` |
| **REQ-087** | `src/alerting/engine.go:Config (L68)`, `src/alerting/engine.go:Engine (L220)`, `src/alerting/engine.go:SetLogger (L282)`, `src/alerting/engine.go:UpdateConfig (L293)`, `src/alerting/engine.go:Run (L306)`, `src/monitoring/monitoring.go:Config (L46)`, `src/monitoring/monitoring.go:Runner (L212)`, `src/monitoring/monitoring.go:SetLogger (L265)`, `src/monitoring/monitoring.go:UpdateConfig (L276)`, `src/monitoring/monitoring.go:Run (L301)`, `src/service/supervisor.go:Supervisor (L128)` |
| **REQ-088** | `src/alerting/engine.go:PushoverConfigured (L104)`, `src/alerting/engine.go:AlertKeySnapshot (L139)`, `src/alerting/engine.go:Event (L156)`, `src/alerting/engine.go:Snapshot (L171)`, `src/alerting/engine.go:Snapshot (L555)`, `src/monitoring/monitoring.go:ModuleStatus (L111)`, `src/monitoring/monitoring.go:Snapshot (L124)`, `src/monitoring/monitoring.go:Snapshot (L445)`, `src/service/supervisor.go:MonitoringStatus (L390)`, `src/service/supervisor.go:AlertingStatus (L399)`, `src/web/rest_server.go:StatusProvider (L52)`, `src/web/rest_server.go:NewRESTHandler (L68)` |
| **TST-003** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-004** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-009** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
| **TST-014** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-024** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
| **TST-028** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
