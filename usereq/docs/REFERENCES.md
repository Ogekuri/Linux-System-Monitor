# Files Structure
```
.
└── src
    ├── alerting
    │   ├── engine.go
    │   ├── pushover.go
    │   └── webpush.go
    ├── cli
    │   ├── config.go
    │   ├── core.go
    │   ├── management.go
    │   ├── management_test.go
    │   ├── render.go
    │   └── version_check.go
    ├── monitoring
    │   ├── certificates.go
    │   ├── checks_config.go
    │   ├── disk.go
    │   ├── dns.go
    │   ├── files.go
    │   ├── http_tls.go
    │   ├── monitoring.go
    │   ├── network.go
    │   ├── ntp.go
    │   ├── resources.go
    │   ├── sockets.go
    │   ├── sysctl.go
    │   ├── systemctl.go
    │   └── systemd_units.go
    ├── service
    │   ├── config.go
    │   ├── pidfile.go
    │   ├── supervisor.go
    │   └── syslog.go
    ├── storage
    │   └── database.go
    ├── sysinfo
    │   └── metrics.go
    ├── updater
    │   └── updater.go
    └── web
        ├── assets
        │   ├── app.js
        │   └── sw.js
        ├── history.go
        ├── http_server.go
        └── rest_server.go
```

# engine.go | Go | 1402L | 61 symbols | 1 imports | 179 comments
> Path: `src/alerting/engine.go`

## Imports
```
import (
```

## Definitions

### mod `package alerting` `priv` (L1-81)
- const `const testNotificationTitle = "System Monitor test notification"` `priv` (L60)
  - @brief Title the Send Test Notification payload on both Pushover and Web Push.
  - @satisfies REQ-158

### iface `type LogSink interface` (L77-81)
- @brief Decouple alerting logging from the concrete supervisor syslog logger.
- @details Implementations must be safe for concurrent invocation.
- @satisfies CTN-020 DES-122

### struct `type Config struct` (L87-100)
- @brief Carry hysteresis thresholds, anti-flood intervals, rate caps, Pushover, and Web Push settings.
- @details PushoverToken and PushoverUser are strictly internal and never serialized into snapshots or logs.
- @satisfies PRJ-015 CTN-020 DES-122 REQ-075 REQ-076 REQ-077 REQ-087 REQ-089 REQ-090 REQ-091

### fn `func DefaultConfig() Config` (L107-122)
- @brief Construct default alerting runtime settings.
- @details Sets fail=3, recovery=2, cooldown=300s, repeat=3600s, rate=20/h, priority=0, empty credentials, and Web Push enabled with default subject.
- @return Default Config value.
- @satisfies REQ-075 REQ-076 REQ-077 REQ-089

### method `func (c Config) PushoverConfigured() bool` (L129-131)
- @brief Indicate Pushover credential readiness without exposing secret values.
- @details Complexity: O(1). Side effects: none.
- @return True when both PushoverToken and PushoverUser are non-empty after trimming.
- @satisfies CTN-020 REQ-086 REQ-088

### method `func (c Config) normalized() Config` `priv` (L135-164)
- @brief Normalize unset positive-only numeric fields and default Web Push subject to safe schema defaults.
- @satisfies REQ-075 REQ-076 REQ-077 REQ-089

### struct `type AlertKeySnapshot struct` (L170-181)
- @brief Expose per-key hysteresis counters and state without credentials.
- @details Serialized into GET /api/v1/alerts and GET /api/v1/status.
- @satisfies CTN-020 DES-122 REQ-088

### struct `type Event struct` (L187-197)
- @brief Capture one recent alert evaluation/delivery outcome for observability.
- @details Contains zero credentials; error details are pre-redacted.
- @satisfies CTN-020 DES-122 REQ-086 REQ-088

### struct `type Snapshot struct` (L203-221)
- @brief Represent point-in-time alerting configuration summary, active alerts, and recent events.
- @details Exposes pushover_configured, web_push_enabled, and web_push_subscribers only and never contains secret strings.
- @satisfies CTN-020 DES-122 DES-126 REQ-088

### struct `type EngineOptions struct` (L227-236)
- @brief Configure alerting rules, Pushover client, Web Push client/store, event buffer capacity, and test hooks.
- @details Optional Now callback, Hostname, Client, WebPushClient, and WebPushStore support fully deterministic tests.
- @satisfies DES-122 DES-123 DES-127 DES-128

### struct `type keyState struct` `priv` (L238-251)

### struct `type lifecycleRequest struct` `priv` (L253-258)

### struct `type Engine struct` (L264-283)
- @brief Execute alert state evaluation, lifecycle notification dispatch, and parallel Pushover + Web Push delivery inside THR:main#alerting.
- @details Thread-safe; supports live SIGHUP configuration updates and exposes credential-free snapshots and Web Push subscription management.
- @satisfies PRJ-015 PRJ-019 CTN-018 CTN-020 CTN-021 DES-122 DES-123 DES-127 DES-128 DES-129 DES-143 REQ-081 REQ-082 REQ-083 REQ-084 REQ-085 REQ-086 REQ-087 REQ-091 REQ-092 REQ-093 REQ-094 REQ-118 REQ-119 REQ-120 REQ-121

### fn `func NewEngine(opts EngineOptions) *Engine` (L291-344)
- @brief Create a new alerting Engine with Pushover and Web Push support.
- @details Defaults to DefaultPushoverEndpoint client, pure-stdlib WebPushClient, auto-generated WebPushStore when enabled, OS hostname, UTC clock, and 50-event ring buffer.
- @param opts EngineOptions specifying configuration, Pushover/Web Push clients, store, and optional test hooks.
- @return Initialized Engine pointer.
- @satisfies DES-122 DES-123 DES-127 DES-128 REQ-091

### method `func (e *Engine) SetLogger(logger LogSink)` (L351-355)
- @brief Replace the alerting engine log sink under mutex.
- @details Complexity: O(1).
- @param logger New LogSink implementation (may be nil).
- @satisfies DES-122 REQ-087

### method `func (e *Engine) UpdateConfig(cfg Config)` (L362-389)
- @brief Update alerting configuration without restarting the process.
- @details Thread-safe; preserves active per-key alert states and sliding hourly window, and initializes or reloads WebPushStore when Web Push is enabled or its state file changes.
- @param cfg Updated alerting Config.
- @satisfies DES-122 DES-127 REQ-075 REQ-076 REQ-077 REQ-087 REQ-089 REQ-090 REQ-091

- const `var newStore *WebPushStore` `priv` (L370)
- const `var loadErr error` `priv` (L371)
### method `func (e *Engine) WebPushConfig() WebPushConfigSnapshot` (L396-422)
- @brief Return active Web Push enabled state, VAPID public key, subject, and subscriber count.
- @details Never exposes VAPID private key or subscriber secret material.
- @return WebPushConfigSnapshot copy.
- @satisfies CTN-020 REQ-092

### method `func (e *Engine) SubscribeWebPush(sub WebPushSubscription) (WebPushConfigSnapshot, error)` (L430-455)
- @brief Register or update a Web Push subscription in the engine's store.
- @details Rejects subscriptions with ErrWebPushDisabled when Web Push is disabled in configuration.
- @param sub Candidate browser WebPushSubscription.
- @return Updated WebPushConfigSnapshot and any validation/persistence error.
- @satisfies CTN-020 DES-127 REQ-093

### method `func (e *Engine) UnsubscribeWebPush(endpoint string) (bool, WebPushConfigSnapshot, error)` (L463-476)
- @brief Unregister a Web Push subscription by endpoint URL.
- @details Safe and idempotent when endpoint is absent.
- @param endpoint Exact subscription endpoint URL to remove.
- @return Removed flag, updated WebPushConfigSnapshot, and any error.
- @satisfies DES-127 REQ-093

### struct `type TestNotificationResult struct` (L482-488)
- @brief Carry Pushover and Web Push delivery counts plus sanitized failure summaries for the test response.
- @details Contains zero credentials, subscription data, or raw provider detail; serialized by the REST test handler.
- @satisfies CTN-020 REQ-159

### method `func (r TestNotificationResult) Complete() bool` (L495-497)
- @brief Indicate full acceptance across all attempted Pushover and Web Push channels.
- @details Complexity: O(1). Side effects: none.
- @return True when no attempted channel failed.
- @satisfies REQ-159

### method `func (r TestNotificationResult) Channels() []string` (L504-513)
- @brief Name the accepting channels ("pushover", "webpush") for the dashboard feedback.
- @details Complexity: O(1). Side effects: none.
- @return Non-nil channel name slice, possibly empty.
- @satisfies REQ-159

### method `func (e *Engine) SendTestNotification(ctx context.Context, endpoint string) (TestNotificationResult, error)` (L523-626)
- @brief Fan out a dashboard test notification through the production Pushover and Web Push clients without recording an alert.
- @details Requires endpoint to name a stored subscription so only a registered browser can trigger the fan-out. Prunes every subscription rejected with HTTP 404/410, clamps Pushover priority to <= 0, and ignores alerting:enabled, hysteresis, hourly caps, recent_events, and monitoring state.
- @param ctx Request context bounding all outbound sends.
- @param endpoint The registered endpoint of the requesting browser.
- @return Per-channel delivery counts and sanitized failure summaries.
- @return ErrWebPushDisabled, ErrWebPushSubscriptionMissing, ErrSubscriptionGone (requesting subscription pruned), or a sanitized joined error when no channel accepted.
- @satisfies CTN-020 DES-129 DES-169 REQ-085 REQ-158 REQ-159 REQ-161

- const `var result TestNotificationResult` `priv` (L524)
### method `func (e *Engine) Run(ctx context.Context, samples <-chan monitoring.Sample)` (L634-648)
- @brief Run the supervised alerting consumer loop inside THR:main#alerting.
- @details Processes monitoring samples with hysteresis/anti-flood controls and service lifecycle notifications sequentially via parallel Pushover and Web Push delivery.
- @param ctx Cancellation context owned by the supervisor.
- @param samples Read-only channel carrying monitoring.Sample values from THR:main#monitoring.
- @satisfies PRJ-015 PRJ-019 DES-122 DES-125 DES-143 REQ-081 REQ-085 REQ-087 REQ-118 REQ-119 REQ-120 REQ-121

### method `func (e *Engine) EnqueueLifecycle(eventType, detail string) bool` (L657-675)
- @brief Enqueue an asynchronous startup, reload, or shutdown lifecycle notification.
- @details Non-blocking send onto the internal buffered lifecycle queue; drops with a warning log if the queue is full.
- @param eventType Lifecycle event type (EventStartup, EventReload, or EventShutdown).
- @param detail Non-secret human-readable runtime metadata describing the lifecycle transition.
- @return True when the request was enqueued; false when dropped or eventType is invalid.
- @satisfies PRJ-019 DES-143 REQ-118 REQ-119

### method `func (e *Engine) EnqueueLifecycleWait(ctx context.Context, eventType, detail string) bool` (L685-710)
- @brief Enqueue a bounded synchronous lifecycle notification processed inside THR:main#alerting.
- @details Respects ctx cancellation both while enqueueing and while awaiting outbound Pushover and Web Push delivery.
- @param ctx Context bounding queue wait and outbound notification delivery.
- @param eventType Lifecycle event type (EventStartup, EventReload, or EventShutdown).
- @param detail Non-secret human-readable runtime metadata describing the lifecycle transition.
- @return True when delivery completed before ctx expired; false on cancellation, timeout, or invalid eventType.
- @satisfies PRJ-019 DES-143 DES-148 REQ-120 REQ-130

### method `func (e *Engine) handleLifecycleRequest(workerCtx context.Context, req lifecycleRequest)` `priv` (L714-732)
- @brief Execute one queued lifecycle notification inside THR:main#alerting while honoring both worker and caller cancellation.
- @satisfies DES-143 REQ-118 REQ-119 REQ-120

- const `var cancel context.CancelFunc` `priv` (L723)
### method `func (e *Engine) NotifyLifecycle(ctx context.Context, eventType, detail string)` (L741-808)
- @brief Dispatch one service lifecycle notification bypassing hysteresis, cooldown, hourly rate caps, and AlertKeySnapshot state.
- @details Honors alerting:enabled, clamps Pushover priority to <= 0, uses Web Push normal urgency with distinct per-event tags, records recent_events, and redacts all secrets.
- @param ctx Context bounding outbound Pushover and Web Push HTTP calls.
- @param eventType Lifecycle event type (EventStartup, EventReload, EventShutdown, or EventUpdate).
- @param detail Non-secret human-readable runtime metadata describing the lifecycle transition.
- @satisfies PRJ-019 PRJ-020 CTN-020 DES-143 DES-148 REQ-118 REQ-119 REQ-120 REQ-121 REQ-130

- const `var wpSubs []WebPushSubscription` `priv` (L759)
### struct `type pendingNotification struct` `priv` (L810-826)

### method `func (e *Engine) ProcessSample(ctx context.Context, sample monitoring.Sample)` (L834-922)
- @brief Evaluate one monitoring sample and perform exclusive Pushover delivery when triggered.
- @details Releases internal mutex before network I/O so REST snapshot queries never block on Pushover latency. Escalates expiring-to-expired certificate transitions distinctly while already firing.
- @param ctx Context bounding any outbound Pushover HTTP call.
- @param sample Observed monitoring.Sample.
- @satisfies PRJ-015 PRJ-024 CTN-020 DES-122 DES-167 REQ-081 REQ-082 REQ-083 REQ-084 REQ-085 REQ-086 REQ-156

- const `var toSend *pendingNotification` `priv` (L848)
- const `var logLevel, logFmt string` `priv` (L849)
- const `var logArgs []any` `priv` (L850)
### method `func (e *Engine) planNotificationLocked(cfg Config, st *keyState, sample monitoring.Sample, eventType string, ts time.Time, checkCooldown bool,) (*pendingNotification, string, string, []any)` `priv` (L926-1016)
- @brief Decide whether a notification should be sent, skipped, or suppressed under cooldown and hourly rate cap.
- @satisfies CTN-020 REQ-083 REQ-084 REQ-086

- const `var wpSubs []WebPushSubscription` `priv` (L952)
### method `func (e *Engine) deliverNotification(ctx context.Context, p *pendingNotification)` `priv` (L1020-1173)
- @brief Perform parallel outbound Pushover and Web Push delivery outside the mutex with fault isolation and secret redaction.
- @satisfies CTN-020 DES-123 DES-128 DES-129 DES-143 REQ-084 REQ-085 REQ-086 REQ-094 REQ-121

- const `var errParts []string` `priv` (L1085)
- const `var succeededChannels []string` `priv` (L1094)
- const `var attemptedChannels []string` `priv` (L1101)
### method `func (e *Engine) Snapshot() Snapshot` (L1180-1249)
- @brief Return point-in-time alerting status for REST API and Web UI consumers.
- @details Exposes pushover_configured boolean only and returns recent events newest-first.
- @return Credential-free Snapshot copy.
- @satisfies CTN-020 DES-122 DES-126 REQ-088

- const `var transAt, notifAt string` `priv` (L1194)
- const `var lastDeliveryAt string` `priv` (L1220)
### method `func (e *Engine) formatMessage(key, eventType string, sample monitoring.Sample, priority int, ts time.Time) PushoverMessage` `priv` (L1253-1276)
- @brief Build a structured Pushover title and message body without credentials.
- @satisfies CTN-020 REQ-085

- const `var b strings.Builder` `priv` (L1262)
### method `func (e *Engine) formatLifecycleMessage(eventType, detail string, priority int, ts time.Time) PushoverMessage` `priv` (L1280-1294)
- @brief Build a structured lifecycle notification title and message body without credentials.
- @satisfies CTN-020 DES-143 REQ-118 REQ-119 REQ-120 REQ-121

- const `var b strings.Builder` `priv` (L1283)
### fn `func isLifecycleEvent(eventType string) bool` `priv` (L1298-1300)
- @brief Report whether eventType is a recognized service lifecycle notification type.
- @satisfies DES-143 DES-148 REQ-121 REQ-130

### fn `func clampLifecyclePriority(priority int) int` `priv` (L1304-1312)
- @brief Clamp Pushover priority for lifecycle notifications to <= 0 so emergency/high levels are never sent.
- @satisfies REQ-121

### fn `func collectAlertingSecrets(cfg Config, store *WebPushStore, subs []WebPushSubscription) []string` `priv` (L1316-1325)
- @brief Collect all active Pushover and Web Push secret strings for redaction.
- @satisfies CTN-020 DES-143 REQ-121

### method `func (e *Engine) ensureKeyLocked(key, module string) *keyState` `priv` (L1328-1340)
- @brief Ensure a keyState entry exists in deterministic order while holding write lock.

### method `func (e *Engine) recordEventLocked(ev Event)` `priv` (L1344-1351)
- @brief Append an Event to the bounded recent-events ring buffer while holding write lock.
- @satisfies DES-122

### method `func (e *Engine) pruneSentLocked(now time.Time)` `priv` (L1355-1364)
- @brief Remove delivery timestamps older than one hour from the sliding rate-limit window.
- @satisfies REQ-084

### fn `func isExpiredCertificateSample(sample monitoring.Sample) bool` `priv` (L1368-1379)
- @brief Report whether sample represents an expired X.509 certificate requiring distinct escalation.
- @satisfies DES-167 REQ-156

### fn `func sampleDetail(sample monitoring.Sample) string` `priv` (L1382-1387)
- @brief Return the best non-empty diagnostic description from a Sample.

### fn `func emitLog(logger LogSink, level, format string, args ...any)` `priv` (L1390-1402)
- @brief Emit a log line safely when a LogSink is configured.

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`alerting`|mod|priv|1-81||
|`alerting.testNotificationTitle`|const|priv|60||
|`LogSink`|iface|pub|77-81|type LogSink interface|
|`Config`|struct|pub|87-100|type Config struct|
|`DefaultConfig`|fn|pub|107-122|func DefaultConfig() Config|
|`PushoverConfigured`|method|pub|129-131|func (c Config) PushoverConfigured() bool|
|`normalized`|method|priv|135-164|func (c Config) normalized() Config|
|`AlertKeySnapshot`|struct|pub|170-181|type AlertKeySnapshot struct|
|`Event`|struct|pub|187-197|type Event struct|
|`Snapshot`|struct|pub|203-221|type Snapshot struct|
|`EngineOptions`|struct|pub|227-236|type EngineOptions struct|
|`keyState`|struct|priv|238-251|type keyState struct|
|`lifecycleRequest`|struct|priv|253-258|type lifecycleRequest struct|
|`Engine`|struct|pub|264-283|type Engine struct|
|`NewEngine`|fn|pub|291-344|func NewEngine(opts EngineOptions) *Engine|
|`SetLogger`|method|pub|351-355|func (e *Engine) SetLogger(logger LogSink)|
|`UpdateConfig`|method|pub|362-389|func (e *Engine) UpdateConfig(cfg Config)|
|`newStore`|const|priv|370||
|`loadErr`|const|priv|371||
|`WebPushConfig`|method|pub|396-422|func (e *Engine) WebPushConfig() WebPushConfigSnapshot|
|`SubscribeWebPush`|method|pub|430-455|func (e *Engine) SubscribeWebPush(sub WebPushSubscription...|
|`UnsubscribeWebPush`|method|pub|463-476|func (e *Engine) UnsubscribeWebPush(endpoint string) (boo...|
|`TestNotificationResult`|struct|pub|482-488|type TestNotificationResult struct|
|`Complete`|method|pub|495-497|func (r TestNotificationResult) Complete() bool|
|`Channels`|method|pub|504-513|func (r TestNotificationResult) Channels() []string|
|`SendTestNotification`|method|pub|523-626|func (e *Engine) SendTestNotification(ctx context.Context...|
|`result`|const|priv|524||
|`Run`|method|pub|634-648|func (e *Engine) Run(ctx context.Context, samples <-chan ...|
|`EnqueueLifecycle`|method|pub|657-675|func (e *Engine) EnqueueLifecycle(eventType, detail strin...|
|`EnqueueLifecycleWait`|method|pub|685-710|func (e *Engine) EnqueueLifecycleWait(ctx context.Context...|
|`handleLifecycleRequest`|method|priv|714-732|func (e *Engine) handleLifecycleRequest(workerCtx context...|
|`cancel`|const|priv|723||
|`NotifyLifecycle`|method|pub|741-808|func (e *Engine) NotifyLifecycle(ctx context.Context, eve...|
|`wpSubs`|const|priv|759||
|`pendingNotification`|struct|priv|810-826|type pendingNotification struct|
|`ProcessSample`|method|pub|834-922|func (e *Engine) ProcessSample(ctx context.Context, sampl...|
|`toSend`|const|priv|848||
|`logLevel`|const|priv|849||
|`logArgs`|const|priv|850||
|`planNotificationLocked`|method|priv|926-1016|func (e *Engine) planNotificationLocked(cfg Config, st *k...|
|`wpSubs`|const|priv|952||
|`deliverNotification`|method|priv|1020-1173|func (e *Engine) deliverNotification(ctx context.Context,...|
|`errParts`|const|priv|1085||
|`succeededChannels`|const|priv|1094||
|`attemptedChannels`|const|priv|1101||
|`Snapshot`|method|pub|1180-1249|func (e *Engine) Snapshot() Snapshot|
|`transAt`|const|priv|1194||
|`lastDeliveryAt`|const|priv|1220||
|`formatMessage`|method|priv|1253-1276|func (e *Engine) formatMessage(key, eventType string, sam...|
|`b`|const|priv|1262||
|`formatLifecycleMessage`|method|priv|1280-1294|func (e *Engine) formatLifecycleMessage(eventType, detail...|
|`b`|const|priv|1283||
|`isLifecycleEvent`|fn|priv|1298-1300|func isLifecycleEvent(eventType string) bool|
|`clampLifecyclePriority`|fn|priv|1304-1312|func clampLifecyclePriority(priority int) int|
|`collectAlertingSecrets`|fn|priv|1316-1325|func collectAlertingSecrets(cfg Config, store *WebPushSto...|
|`ensureKeyLocked`|method|priv|1328-1340|func (e *Engine) ensureKeyLocked(key, module string) *key...|
|`recordEventLocked`|method|priv|1344-1351|func (e *Engine) recordEventLocked(ev Event)|
|`pruneSentLocked`|method|priv|1355-1364|func (e *Engine) pruneSentLocked(now time.Time)|
|`isExpiredCertificateSample`|fn|priv|1368-1379|func isExpiredCertificateSample(sample monitoring.Sample)...|
|`sampleDetail`|fn|priv|1382-1387|func sampleDetail(sample monitoring.Sample) string|
|`emitLog`|fn|priv|1390-1402|func emitLog(logger LogSink, level, format string, args ....|


---

# pushover.go | Go | 205L | 12 symbols | 1 imports | 55 comments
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

### fn `func RedactSecrets(text, token, user string) string` (L88-90)
- @brief Scrub pushover-token and pushover-user values from error or log strings.
- @details Complexity: O(N) over input length. Side effects: none.
- @param text Input diagnostic or error message.
- @param token Pushover API token to redact.
- @param user Pushover user key to redact.
- @return Sanitized text guaranteed not to contain token or user values.
- @satisfies CTN-020 DES-123 REQ-086

### fn `func RedactSecretList(text string, secrets ...string) string` (L99-112)
- @brief Scrub Pushover tokens, VAPID private keys, and Web Push subscription secrets from text.
- @details Complexity: O(N*S) over text length N and secret count S. Side effects: none.
- @param text Input diagnostic or error message.
- @param secrets Variadic list of secret strings to redact.
- @return Sanitized text guaranteed not to contain any non-empty secret value.
- @satisfies CTN-020 DES-123 DES-129 REQ-086

### fn `func PushoverTestFailure(err error) string` (L120-126)
- @brief Reduce a PushoverClient.Send error to a credential-free status summary for test responses.
- @details Complexity: O(N) over the error text. Side effects: none.
- @param err Delivery error returned by PushoverClient.Send.
- @return "Pushover provider returned HTTP <status>" for HTTP rejections, or "Pushover delivery failed" otherwise.
- @satisfies CTN-020 REQ-159

- const `var status int` `priv` (L121)
### struct `type pushoverAPIResponse struct` `priv` (L128-132)

### method `func (c *PushoverClient) Send(ctx context.Context, token, user string, msg PushoverMessage) error` (L143-205)
- @brief Deliver one alert notification over HTTPS POST application/x-www-form-urlencoded.
- @details Sends token, user, title, message, priority, and timestamp; adds retry=60 and expire=1800 when priority == 2. Redacts credentials from any returned error.
- @param ctx Context bounding the outbound HTTP request.
- @param token Pushover application API token.
- @param user Pushover destination user or group key.
- @param msg Notification content and metadata.
- @return Nil on Pushover status=1 HTTP 2xx delivery, or a credential-redacted error.
- @satisfies PRJ-015 CTN-018 CTN-020 CTN-021 DES-123 REQ-085 REQ-086

- const `var apiResp pushoverAPIResponse` `priv` (L181)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`alerting`|mod|priv|2-38||
|`PushoverMessage`|struct|pub|33-38|type PushoverMessage struct|
|`PushoverClient`|struct|pub|44-47|type PushoverClient struct|
|`NewPushoverClient`|fn|pub|56-69|func NewPushoverClient(endpoint string, httpClient *http....|
|`Endpoint`|method|pub|76-78|func (c *PushoverClient) Endpoint() string|
|`RedactSecrets`|fn|pub|88-90|func RedactSecrets(text, token, user string) string|
|`RedactSecretList`|fn|pub|99-112|func RedactSecretList(text string, secrets ...string) string|
|`PushoverTestFailure`|fn|pub|120-126|func PushoverTestFailure(err error) string|
|`status`|const|priv|121||
|`pushoverAPIResponse`|struct|priv|128-132|type pushoverAPIResponse struct|
|`Send`|method|pub|143-205|func (c *PushoverClient) Send(ctx context.Context, token,...|
|`apiResp`|const|priv|181||


---

# webpush.go | Go | 849L | 42 symbols | 1 imports | 153 comments
> Path: `src/alerting/webpush.go`

## Imports
```
import (
```

## Definitions

### mod `package alerting` `priv` (L1-78)
- const `var ErrSubscriptionGone = errors.New("web push subscription expired")` (L59)
  - @brief Sentinel error identifying an expired or unregistered Web Push subscription.
  - @details Returned by WebPushClient.Send on HTTP 404 or 410 responses to trigger automatic pruning.
  - @satisfies DES-128 REQ-094
- const `var ErrWebPushDisabled = errors.New("web push notifications are disabled")` (L64)
  - @brief Sentinel error returned when attempting Web Push subscription management while disabled.
  - @satisfies REQ-089 REQ-093
- const `var ErrWebPushSubscriptionMissing = errors.New("web push subscription is not registered")` (L69)
  - @brief Identify a test notification that could not select a stored subscription.
  - @satisfies REQ-158 REQ-159

### struct `type WebPushKeys struct` (L75-78)
- @brief Store browser PushSubscription key material (p256dh and auth).
- @details Never serialized into REST responses, status snapshots, or logs.
- @satisfies CTN-020 DES-127 REQ-093

### struct `type WebPushSubscription struct` (L84-89)
- @brief Store one validated Web Push endpoint and its encryption keys.
- @details Persisted atomically in webpush.json with 0600 permissions and deduplicated by Endpoint.
- @satisfies CTN-020 DES-127 REQ-093

### struct `type WebPushPayload struct` (L95-104)
- @brief Carry structured alert title, body, tag, and metadata for Web Push delivery.
- @details Encrypted with RFC 8291/8188 aes128gcm and rendered by sw.js.
- @satisfies DES-128 REQ-094 REQ-098

### struct `type WebPushConfigSnapshot struct` (L110-115)
- @brief Expose enabled flag, VAPID public key, subject, and subscriber count without secrets.
- @details Returned by GET /api/v1/push/config; omits VAPID private key and subscription key material.
- @satisfies CTN-020 REQ-092

### struct `type webPushStateDocument struct` `priv` (L117-121)

### struct `type WebPushStore struct` (L127-133)
- @brief Persist and manage VAPID P-256 keys and deduplicated Web Push subscriptions.
- @details Thread-safe; auto-generates P-256 keys when absent and writes JSON atomically with 0600 mode.
- @satisfies CTN-018 CTN-020 DES-122 DES-127 REQ-090 REQ-091 REQ-093

### fn `func NewWebPushStore(statePath string) (*WebPushStore, error)` (L141-186)
- @brief Create or load a WebPushStore backed by statePath (or in-memory when statePath is empty).
- @details Creates parent directories with 0700 permissions and persists state files atomically with 0600 permissions.
- @param statePath Filesystem path to webpush.json; empty string runs in-memory without disk I/O.
- @return Initialized WebPushStore pointer or an error.
- @satisfies CTN-018 DES-127 REQ-090 REQ-091

- const `var doc webPushStateDocument` `priv` (L151)
### method `func (s *WebPushStore) StatePath() string` (L193-197)
- @brief Return the store's persistence path.
- @details Complexity: O(1).
- @return Configured state file path (empty for in-memory stores).
- @satisfies DES-127 REQ-090

### method `func (s *WebPushStore) PublicKey() string` (L204-208)
- @brief Return the public VAPID applicationServerKey for browser PushManager.subscribe.
- @details Complexity: O(1). Safe to expose in GET /api/v1/push/config.
- @return Raw base64url-encoded P-256 public key string.
- @satisfies DES-127 REQ-092

### method `func (s *WebPushStore) SubscriberCount() int` (L215-219)
- @brief Return the count of stored Web Push subscriptions.
- @details Complexity: O(1).
- @return Active subscriber count.
- @satisfies DES-127 REQ-088 REQ-092

### method `func (s *WebPushStore) Subscriptions() []WebPushSubscription` (L226-232)
- @brief Copy stored Web Push subscriptions safely under read lock.
- @details Complexity: O(N) over subscriber count.
- @return Defensive slice copy of stored WebPushSubscription entries.
- @satisfies DES-127 REQ-094

### method `func (s *WebPushStore) subscription(endpoint string) (WebPushSubscription, bool)` `priv` (L236-245)
- @brief Look up a stored subscription without exposing the other subscriptions.
- @satisfies REQ-158

### method `func (s *WebPushStore) Secrets() []string` (L252-268)
- @brief Collect VAPID private key and subscription key secrets for log/error redaction.
- @details Complexity: O(N) over subscriber count. Never logged directly.
- @return Slice of secret strings to scrub via RedactSecretList.
- @satisfies CTN-020 DES-127

### method `func (s *WebPushStore) keyPair() (*ecdsa.PrivateKey, string, string, error)` `priv` (L273-300)
- @brief Construct the ECDSA P-256 private key from stored bytes for ES256 JWT signing.
- @satisfies CTN-018 DES-128

### fn `func ValidateWebPushSubscription(sub WebPushSubscription) error` (L308-329)
- @brief Validate a browser Web Push subscription payload before persistence or delivery.
- @details Requires an http/https endpoint with host, a valid 65-byte uncompressed P-256 p256dh key, and a 16-byte auth secret.
- @param sub Candidate WebPushSubscription to validate.
- @return Nil if valid, or a descriptive validation error without echoing secret values.
- @satisfies CTN-020 DES-127 REQ-093

### fn `func normalizeSubscription(sub WebPushSubscription) WebPushSubscription` `priv` (L332-348)
- @brief Normalize whitespace and canonical base64url encoding on a validated subscription.

### method `func (s *WebPushStore) Subscribe(sub WebPushSubscription) (bool, error)` (L356-387)
- @brief Register or update a Web Push subscription in the store.
- @details Deduplicates by endpoint URL, replacing existing keys if already present, and persists atomically with 0600 permissions.
- @param sub Candidate WebPushSubscription.
- @return True if newly created (false if updated), plus any validation or persistence error.
- @satisfies DES-127 REQ-090 REQ-093

### method `func (s *WebPushStore) Unsubscribe(endpoint string) (bool, error)` (L395-401)
- @brief Remove one Web Push subscription by endpoint URL.
- @details Complexity: O(N) over stored subscriptions. Persists atomically only when an entry was removed.
- @param endpoint Exact subscription endpoint URL to remove.
- @return True if removed, false if not found, plus any persistence error.
- @satisfies DES-127 REQ-093

### method `func (s *WebPushStore) unsubscribe(endpoint string, expected *WebPushSubscription) (bool, error)` `priv` (L405-429)
- @brief Remove one endpoint only if it still matches the expected subscription, when provided.
- @satisfies REQ-093 REQ-094 REQ-159

### method `func (s *WebPushStore) RemoveEndpoints(endpoints []string) (int, error)` (L437-475)
- @brief Batch-remove expired Web Push subscriptions (e.g. HTTP 404/410 responses).
- @details Complexity: O(N*M) over stored and target endpoints. Persists atomically only if any entry was removed.
- @param endpoints Slice of expired endpoint URLs to prune.
- @return Number of removed subscriptions and any persistence error.
- @satisfies DES-127 REQ-094

### method `func (s *WebPushStore) persistLocked() error` `priv` (L479-527)
- @brief Persist VAPID keys and subscriptions atomically via temp file + chmod 0600 + fsync + rename.
- @satisfies DES-127 REQ-090

### fn `func BuildVAPIDAuthHeader(endpoint, subject string, privKey *ecdsa.PrivateKey, pubKeyB64 string, now time.Time) (string, error)` (L539-581)
- @brief Generate an RFC 8292 "vapid t=<jwt>, k=<pub>" Authorization header.
- @details Computes audience from endpoint scheme and host, sets 12h exp and sub claims, signs SHA-256 digest with P-256 ECDSA in 64-byte IEEE P1363 format.
- @param endpoint Destination push service URL.
- @param subject VAPID contact URI (mailto: or https:).
- @param privKey VAPID ECDSA P-256 private key.
- @param pubKeyB64 Raw base64url-encoded 65-byte uncompressed VAPID public key.
- @param now Current UTC timestamp used to compute exp.
- @return Formatted Authorization header value or an error.
- @satisfies CTN-018 DES-128 REQ-094

- const `var sig [64]byte` `priv` (L575)
### fn `func EncryptWebPushPayload(p256dhB64, authB64 string, plaintext []byte) ([]byte, error)` (L591-650)
- @brief Encrypt a Web Push payload into an RFC 8188 aes128gcm HTTP body using Go stdlib crypto.
- @details Performs ephemeral P-256 ECDH, HKDF-SHA-256 key derivation with auth secret and 16-byte salt, and AES-128-GCM encryption of a single final record (0x02 delimiter).
- @param p256dhB64 Base64url-encoded 65-byte uncompressed subscriber P-256 public key.
- @param authB64 Base64url-encoded 16-byte subscriber authentication secret.
- @param plaintext UTF-8 payload bytes to encrypt (<= 3993 bytes).
- @return RFC 8188 aes128gcm binary body (86-byte header + GCM ciphertext) or an error.
- @satisfies CTN-018 DES-128 REQ-094

### fn `func deriveAES128GCMKeys(ecdhSecret, authSecret, salt, uaPubBytes, asPubBytes []byte) ([]byte, []byte)` `priv` (L654-666)
- @brief Derive the 16-byte AES-128 CEK and 12-byte GCM nonce per RFC 8291 Section 3.3-3.4.
- @satisfies CTN-018 DES-128

### fn `func hkdfExtractSHA256(salt, ikm []byte) []byte` `priv` (L670-677)
- @brief Compute RFC 5869 HKDF-Extract using HMAC-SHA-256.
- @satisfies CTN-018 DES-128

### fn `func hkdfExpandSHA256(prk, info []byte, length int) []byte` `priv` (L681-693)
- @brief Compute RFC 5869 HKDF-Expand using HMAC-SHA-256.
- @satisfies CTN-018 DES-128

- const `var prev []byte` `priv` (L683)
### fn `func decodeBase64URL(raw string) ([]byte, error)` `priv` (L696-706)
- @brief Decode base64url (with or without '=' padding) and standard base64 fallback.

### struct `type WebPushClient struct` (L712-715)
- @brief Encapsulate RFC 8292 VAPID signing and RFC 8291 aes128gcm HTTP delivery.
- @details Supports injectable http.Client and clock for deterministic testing and redacts all secrets from errors.
- @satisfies PRJ-015 CTN-018 CTN-020 DES-122 DES-128 REQ-085 REQ-094

### fn `func NewWebPushClient(httpClient *http.Client) *WebPushClient` (L723-732)
- @brief Create a pure-stdlib WebPushClient.
- @details Defaults to a 10-second timeout http.Client when httpClient is nil.
- @param httpClient Optional HTTP client override for tests.
- @return Initialized WebPushClient pointer.
- @satisfies CTN-018 DES-128 REQ-094

### struct `type webPushHTTPError struct` `priv` (L736-739)
- @brief Preserve the provider status separately from its redacted response body.
- @satisfies REQ-094 REQ-159

### method `func (e *webPushHTTPError) Error() string` (L743-748)
- @brief Format the provider response for the existing alert delivery diagnostics.
- @satisfies REQ-094

### fn `func WebPushTestFailure(err error) string` (L755-771)
- @brief Expose only the provider status and recognized reason codes for test requests.
- @param err Delivery error returned by Send.
- @return A credential-free description suitable for a dashboard response.
- @satisfies CTN-020 REQ-159

- const `var rejection *webPushHTTPError` `priv` (L756)
- const `var response struct {` `priv` (L761)
### method `func (c *WebPushClient) Send(ctx context.Context, store *WebPushStore, subject string, sub WebPushSubscription, payload WebPushPayload,) error` (L783-849)
- @brief Deliver one encrypted Web Push notification to a single browser subscription.
- @details Returns ErrSubscriptionGone (wrapped) on HTTP 404 or 410; redacts VAPID private key and subscription secrets from all returned errors.
- @param ctx Context bounding the outbound HTTP request.
- @param store Backing WebPushStore providing the VAPID keypair.
- @param subject VAPID subject URI (mailto: or https:).
- @param sub Destination browser WebPushSubscription.
- @param payload Structured notification payload serialized as JSON before encryption.
- @return Nil on HTTP 2xx, wrapped ErrSubscriptionGone on 404/410, or a secret-redacted error.
- @satisfies PRJ-015 PRJ-019 PRJ-020 CTN-018 CTN-020 DES-128 DES-143 DES-148 DES-169 REQ-085 REQ-094 REQ-121 REQ-130

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`alerting`|mod|priv|1-78||
|`alerting.ErrSubscriptionGone`|const|pub|59||
|`alerting.ErrWebPushDisabled`|const|pub|64||
|`alerting.ErrWebPushSubscriptionMissing`|const|pub|69||
|`WebPushKeys`|struct|pub|75-78|type WebPushKeys struct|
|`WebPushSubscription`|struct|pub|84-89|type WebPushSubscription struct|
|`WebPushPayload`|struct|pub|95-104|type WebPushPayload struct|
|`WebPushConfigSnapshot`|struct|pub|110-115|type WebPushConfigSnapshot struct|
|`webPushStateDocument`|struct|priv|117-121|type webPushStateDocument struct|
|`WebPushStore`|struct|pub|127-133|type WebPushStore struct|
|`NewWebPushStore`|fn|pub|141-186|func NewWebPushStore(statePath string) (*WebPushStore, er...|
|`doc`|const|priv|151||
|`StatePath`|method|pub|193-197|func (s *WebPushStore) StatePath() string|
|`PublicKey`|method|pub|204-208|func (s *WebPushStore) PublicKey() string|
|`SubscriberCount`|method|pub|215-219|func (s *WebPushStore) SubscriberCount() int|
|`Subscriptions`|method|pub|226-232|func (s *WebPushStore) Subscriptions() []WebPushSubscription|
|`subscription`|method|priv|236-245|func (s *WebPushStore) subscription(endpoint string) (Web...|
|`Secrets`|method|pub|252-268|func (s *WebPushStore) Secrets() []string|
|`keyPair`|method|priv|273-300|func (s *WebPushStore) keyPair() (*ecdsa.PrivateKey, stri...|
|`ValidateWebPushSubscription`|fn|pub|308-329|func ValidateWebPushSubscription(sub WebPushSubscription)...|
|`normalizeSubscription`|fn|priv|332-348|func normalizeSubscription(sub WebPushSubscription) WebPu...|
|`Subscribe`|method|pub|356-387|func (s *WebPushStore) Subscribe(sub WebPushSubscription)...|
|`Unsubscribe`|method|pub|395-401|func (s *WebPushStore) Unsubscribe(endpoint string) (bool...|
|`unsubscribe`|method|priv|405-429|func (s *WebPushStore) unsubscribe(endpoint string, expec...|
|`RemoveEndpoints`|method|pub|437-475|func (s *WebPushStore) RemoveEndpoints(endpoints []string...|
|`persistLocked`|method|priv|479-527|func (s *WebPushStore) persistLocked() error|
|`BuildVAPIDAuthHeader`|fn|pub|539-581|func BuildVAPIDAuthHeader(endpoint, subject string, privK...|
|`sig`|const|priv|575||
|`EncryptWebPushPayload`|fn|pub|591-650|func EncryptWebPushPayload(p256dhB64, authB64 string, pla...|
|`deriveAES128GCMKeys`|fn|priv|654-666|func deriveAES128GCMKeys(ecdhSecret, authSecret, salt, ua...|
|`hkdfExtractSHA256`|fn|priv|670-677|func hkdfExtractSHA256(salt, ikm []byte) []byte|
|`hkdfExpandSHA256`|fn|priv|681-693|func hkdfExpandSHA256(prk, info []byte, length int) []byte|
|`prev`|const|priv|683||
|`decodeBase64URL`|fn|priv|696-706|func decodeBase64URL(raw string) ([]byte, error)|
|`WebPushClient`|struct|pub|712-715|type WebPushClient struct|
|`NewWebPushClient`|fn|pub|723-732|func NewWebPushClient(httpClient *http.Client) *WebPushCl...|
|`webPushHTTPError`|struct|priv|736-739|type webPushHTTPError struct|
|`Error`|method|pub|743-748|func (e *webPushHTTPError) Error() string|
|`WebPushTestFailure`|fn|pub|755-771|func WebPushTestFailure(err error) string|
|`rejection`|const|priv|756||
|`response`|const|priv|761||
|`Send`|method|pub|783-849|func (c *WebPushClient) Send(ctx context.Context, store *...|


---

# config.go | Go | 1085L | 36 symbols | 1 imports | 54 comments
> Path: `src/cli/config.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L1-38)
- type `type paramKind int` `priv` (L24)

### struct `type parameter struct` `priv` (L32-38)

### struct `type section struct` `priv` (L40-43)

- const `var schema = []section{` `priv` (L51)
- @satisfies DES-010 DES-108 DES-166 REQ-042 REQ-054 REQ-055 REQ-056 REQ-057 REQ-074 REQ-075 REQ-076 REQ-077 REQ-089 REQ-090 REQ-099 REQ-100 REQ-107 REQ-123 REQ-133 REQ-142 REQ-148 REQ-152 CTN-017 CTN-021
### fn `func asInt(v any) (int, bool)` `priv` (L484-499)
- @brief Convert an integer or integral float64 JSON value to int.
- @satisfies DES-108

### method `func (p parameter) isDefault(value any) bool` `priv` (L503-512)
- @brief Check whether a raw value equals the parameter schema default.
- @satisfies DES-101 DES-108 REQ-049 REQ-050

### method `func (p parameter) validateValue(sectionName string, value any) error` `priv` (L516-538)
- @brief Validate one JSON-decoded parameter value against schema constraints.
- @satisfies DES-108 REQ-053 REQ-054 REQ-055 REQ-056 REQ-057

### method `func (p parameter) parseCLIValue(raw string) (any, error)` `priv` (L542-560)
- @brief Parse one CLI string value into the parameter schema type.
- @satisfies DES-108 REQ-017 REQ-054 REQ-055 REQ-056 REQ-057

### fn `func compact(v any) string` `priv` (L564-571)
- @brief Encode one JSON value without HTML escaping.
- @satisfies REQ-016

- const `var buf bytes.Buffer` `priv` (L565)
### fn `func jsonType(v any) string` `priv` (L575-590)
- @brief Name the JSON type in a validation error.
- @satisfies REQ-023

### fn `func sectionNames() []string` `priv` (L594-600)
- @brief List valid configuration sections in schema order.
- @satisfies DES-010

- const `var names []string` `priv` (L595)
### method `func (s section) names() []string` `priv` (L604-610)
- @brief List valid parameter names for a section.
- @satisfies DES-010

- const `var names []string` `priv` (L605)
### fn `func unknown(obj object, valid []string) string` `priv` (L614-626)
- @brief List unexpected JSON keys in lexical order.
- @satisfies REQ-053

- const `var extra []string` `priv` (L615)
### fn `func validate(root object) error` `priv` (L630-655)
- @brief Reject unknown members and invalid typed values.
- @satisfies DES-108 REQ-053

### fn `func prune(root object)` `priv` (L659-682)
- @brief Remove default-valued parameters, normalize integers, and omit empty sections.
- @satisfies REQ-049 REQ-050 REQ-051 DES-101 DES-108

### method `func (s section) effective(root object) object` `priv` (L686-719)
- @brief Resolve stored overrides against schema defaults.
- @satisfies DES-108 REQ-016 REQ-053

### fn `func resolve(path string) (*section, *parameter, error)` `priv` (L723-749)
- @brief Resolve a colon-separated section or parameter path.
- @satisfies REQ-022 DES-058

### fn `func validSurrogates(data []byte) bool` `priv` (L755-775)
- @brief Check paired UTF-16 escapes in syntactically valid JSON.
- @satisfies REQ-023

### fn `func load(path string, data []byte) (object, error)` `priv` (L779-795)
- @brief Decode a UTF-8 configuration document with an object root.
- @satisfies REQ-023

- const `var payload any` `priv` (L783)
### fn `func checkDisabled(path string) bool` `priv` (L799-810)
- @brief Read the check switch without initializing storage.
- @satisfies REQ-043 REQ-044

### fn `func LoadServiceConfig(path, home, xdgRuntimeDir string) (service.Config, error)` (L820-928)
- @brief Load and validate service runtime settings from the canonical JSON file.
- @details Treats a missing configuration file as an empty object with schema defaults; rejects invalid JSON, unknown keys, or invalid runtime settings.
- @param path Path to $HOME/.config/systemmonitor/config.json.
- @param home Resolved user home directory for fallback PID file resolution.
- @param xdgRuntimeDir Optional XDG_RUNTIME_DIR environment variable value.
- @return Validated service.Config or a descriptive error.
- @satisfies DES-058 DES-108 DES-119 DES-124 DES-133 DES-145 DES-166 REQ-053 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 REQ-064 REQ-074 REQ-075 REQ-076 REQ-077 REQ-089 REQ-090 REQ-099 REQ-100 REQ-107 REQ-123 REQ-152

### fn `func persist(path string, root object) error` `priv` (L932-962)
- @brief Sync a temporary file before replacing the configuration.
- @satisfies DES-014 REQ-017 REQ-018

### fn `func bootstrap(path string) error` `priv` (L966-974)
- @brief Create absent configuration storage as an empty object.
- @satisfies REQ-052

### fn `func usage(flag string) string` `priv` (L978-992)
- @brief Generate command examples from the configuration schema.
- @satisfies REQ-023

### fn `func update(root object, s *section, p *parameter, values []string) error` `priv` (L996-1023)
- @brief Apply a set or reset operation and validate the sparse result.
- @satisfies DES-101 DES-108

- const `var replacement any` `priv` (L1005)
### fn `func configure(path, flag string, args []string, out io.Writer) error` `priv` (L1027-1085)
- @brief Validate command arity and execute one configuration handler.
- @satisfies REQ-016 REQ-017 REQ-018 REQ-019 REQ-020 REQ-021 REQ-023

- const `var s *section` `priv` (L1057)
- const `var p *parameter` `priv` (L1058)
- const `var fields []string` `priv` (L1073)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`cli`|mod|priv|1-38||
|`cli.paramKind`|type|priv|24||
|`parameter`|struct|priv|32-38|type parameter struct|
|`section`|struct|priv|40-43|type section struct|
|`schema`|const|priv|51||
|`asInt`|fn|priv|484-499|func asInt(v any) (int, bool)|
|`isDefault`|method|priv|503-512|func (p parameter) isDefault(value any) bool|
|`validateValue`|method|priv|516-538|func (p parameter) validateValue(sectionName string, valu...|
|`parseCLIValue`|method|priv|542-560|func (p parameter) parseCLIValue(raw string) (any, error)|
|`compact`|fn|priv|564-571|func compact(v any) string|
|`buf`|const|priv|565||
|`jsonType`|fn|priv|575-590|func jsonType(v any) string|
|`sectionNames`|fn|priv|594-600|func sectionNames() []string|
|`names`|const|priv|595||
|`names`|method|priv|604-610|func (s section) names() []string|
|`names`|const|priv|605||
|`unknown`|fn|priv|614-626|func unknown(obj object, valid []string) string|
|`extra`|const|priv|615||
|`validate`|fn|priv|630-655|func validate(root object) error|
|`prune`|fn|priv|659-682|func prune(root object)|
|`effective`|method|priv|686-719|func (s section) effective(root object) object|
|`resolve`|fn|priv|723-749|func resolve(path string) (*section, *parameter, error)|
|`validSurrogates`|fn|priv|755-775|func validSurrogates(data []byte) bool|
|`load`|fn|priv|779-795|func load(path string, data []byte) (object, error)|
|`payload`|const|priv|783||
|`checkDisabled`|fn|priv|799-810|func checkDisabled(path string) bool|
|`LoadServiceConfig`|fn|pub|820-928|func LoadServiceConfig(path, home, xdgRuntimeDir string) ...|
|`persist`|fn|priv|932-962|func persist(path string, root object) error|
|`bootstrap`|fn|priv|966-974|func bootstrap(path string) error|
|`usage`|fn|priv|978-992|func usage(flag string) string|
|`update`|fn|priv|996-1023|func update(root object, s *section, p *parameter, values...|
|`replacement`|const|priv|1005||
|`configure`|fn|priv|1027-1085|func configure(path, flag string, args []string, out io.W...|
|`s`|const|priv|1057||
|`p`|const|priv|1058||
|`fields`|const|priv|1073||


---

# core.go | Go | 135L | 7 symbols | 1 imports | 19 comments
> Path: `src/cli/core.go`

## Imports
```
import (
```

## Definitions

### mod `package cli` `priv` (L2-38)
- const `const Version = "0.6.2"` (L23)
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

# certificates.go | Go | 522L | 22 symbols | 1 imports | 76 comments
> Path: `src/monitoring/certificates.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-58)
- type `type CertDialFunc func(ctx context.Context, network, address string) (net.Conn, error)` (L42)
  - @brief Open a TCP connection to a TLS endpoint bounded by ctx.
  - @satisfies DES-164 REQ-154

### struct `type CertificateCheck struct` (L48-58)
- @brief Configure a single TLS or PEM file certificate probe for CertificatesModule.
- @details Source must be "tls" or "pem_file"; TLS-only and file-only attributes are mutually exclusive.
- @satisfies PRJ-024 CTN-027 DES-164 DES-166 REQ-153 REQ-154 REQ-155

### struct `type CertificatesModuleOptions struct` (L63-69)
- @brief Configure initial certificate checks, default warning threshold, optional root CA pool, custom dialer, and clock hook.
- @satisfies DES-164 REQ-152 REQ-154 REQ-155

### struct `type CertificatesModule struct` (L75-83)
- @brief Implement the pluggable multi-target certificates monitoring module using Go standard library crypto/tls, crypto/x509, and encoding/pem.
- @details Implements Module, ScheduledModule, MultiProbeModule, ConfigurableModule, and ConfigAwareModule; extracts leaf X.509 metadata even when expired and classifies valid, expiring, expired, and error states.
- @satisfies PRJ-024 CTN-027 CTN-019 DES-149 DES-164 DES-165 REQ-152 REQ-154 REQ-155

### fn `func NewCertificatesModule(opts CertificatesModuleOptions) *CertificatesModule` (L91-113)
- @brief Create a pluggable certificates monitoring module instance.
- @details Defaults DialContext to net.Dialer.DialContext, Now to time.Now().UTC(), and WarnDays to 7. Complexity: O(N) over initial checks.
- @param opts CertificatesModuleOptions carrying Checks, WarnDays, optional RootCAs, DialContext, and Now clock.
- @return Initialized CertificatesModule pointer.
- @satisfies PRJ-024 DES-164 REQ-152 REQ-154 REQ-155

### method `func (m *CertificatesModule) Name() string` (L120-122)
- @brief Return the canonical certificates module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-164

### method `func (m *CertificatesModule) Enabled(cfg Config) bool` (L130-132)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:certificates-enabled is yes.
- @satisfies DES-164 REQ-152

### method `func (m *CertificatesModule) Interval(cfg Config) time.Duration` (L140-145)
- @brief Implement ScheduledModule to supply the certificates polling interval.
- @details Falls back to 300s when cfg.CertificatesInterval is non-positive. Complexity: O(1).
- @param cfg Active monitoring Config.
- @return Positive polling interval duration.
- @satisfies DES-138 DES-164 REQ-152

### method `func (m *CertificatesModule) UpdateChecks(spec ChecksSpec)` (L152-157)
- @brief Update configured certificate targets under mutex.
- @details Complexity: O(N). Side effects: replaces check slice.
- @param spec Validated ChecksSpec containing updated Certificates targets.
- @satisfies DES-164 DES-166 REQ-140

### method `func (m *CertificatesModule) UpdateConfig(cfg Config)` (L164-172)
- @brief Propagate monitoring:certificates-warn-days on Runner initialization and live SIGHUP reloads.
- @details Ignores non-positive WarnDays values and preserves the 7-day default. Complexity: O(1).
- @param cfg Active monitoring Config.
- @satisfies DES-164 DES-166 REQ-152

### method `func (m *CertificatesModule) Probe(ctx context.Context) Sample` (L179-182)
- @brief Execute all configured certificate probes and return an aggregate summary Sample.
- @param ctx Bounded probe context.
- @return Synthesized aggregate Sample.
- @satisfies DES-149 DES-164 REQ-135 REQ-154 REQ-155

### method `func (m *CertificatesModule) ProbeAll(ctx context.Context) []Sample` (L190-207)
- @brief Execute all configured X.509 certificate probes sequentially under bounded timeouts.
- @details Never imports net/http or src/alerting and never reads or exposes private keys. Emits key "certificates:<name>", CertificateInfo, and days_remaining/not_after_unix/warn_days/expiring/expired metrics.
- @param ctx Bounded probe context.
- @return Slice of per-certificate Sample results in configuration order.
- @satisfies PRJ-024 CTN-027 CTN-019 DES-149 DES-164 DES-165 REQ-135 REQ-154 REQ-155

### method `func (m *CertificatesModule) probeOne(ctx context.Context, chk CertificateCheck, defaultWarnDays int) Sample` `priv` (L211-225)
- @brief Dispatch one certificate check to the TLS or PEM file probe path.
- @satisfies DES-164 REQ-154 REQ-155

### method `func (m *CertificatesModule) probeTLS(ctx context.Context, chk CertificateCheck, warnDays int) Sample` `priv` (L229-305)
- @brief Probe a remote TLS endpoint, extracting the leaf X.509 certificate even when expired before verifying the chain.
- @satisfies CTN-027 DES-164 DES-165 REQ-154

### method `func (m *CertificatesModule) probePEMFile(ctx context.Context, chk CertificateCheck, warnDays int) Sample` `priv` (L309-379)
- @brief Probe a local PEM file with a 256 KiB read cap, parsing only the first CERTIFICATE block without inspecting private keys.
- @satisfies CTN-027 DES-164 DES-165 REQ-155

- const `var certDER []byte` `priv` (L352)
- const `var block *pem.Block` `priv` (L355)
### fn `func classifyCertificate(chk CertificateCheck, source string, target string, leaf *x509.Certificate, now time.Time, elapsed int64, warnDays int,) Sample` `priv` (L383-453)
- @brief Classify a parsed X.509 certificate into valid, expiring, or expired and build its Sample and metrics.
- @satisfies DES-165 REQ-154 REQ-155

### fn `func certErrorSample(chk CertificateCheck, source string, target string, warnDays int, leaf *x509.Certificate, now time.Time, elapsed int64, errMsg string,) Sample` `priv` (L457-500)
- @brief Construct an error Sample with public CertificateInfo metadata when a probe or validation fails.
- @satisfies CTN-027 DES-165 REQ-154 REQ-155

- const `var info CertificateInfo` `priv` (L473)
### fn `func buildCertInfo(name, source, target string, leaf *x509.Certificate, now time.Time, warnDays int) CertificateInfo` `priv` (L504-522)
- @brief Extract public X.509 metadata fields into CertificateInfo without private-key material.
- @satisfies CTN-027 DES-165 REQ-154 REQ-155

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-58||
|`monitoring.CertDialFunc`|type|pub|42||
|`CertificateCheck`|struct|pub|48-58|type CertificateCheck struct|
|`CertificatesModuleOptions`|struct|pub|63-69|type CertificatesModuleOptions struct|
|`CertificatesModule`|struct|pub|75-83|type CertificatesModule struct|
|`NewCertificatesModule`|fn|pub|91-113|func NewCertificatesModule(opts CertificatesModuleOptions...|
|`Name`|method|pub|120-122|func (m *CertificatesModule) Name() string|
|`Enabled`|method|pub|130-132|func (m *CertificatesModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|140-145|func (m *CertificatesModule) Interval(cfg Config) time.Du...|
|`UpdateChecks`|method|pub|152-157|func (m *CertificatesModule) UpdateChecks(spec ChecksSpec)|
|`UpdateConfig`|method|pub|164-172|func (m *CertificatesModule) UpdateConfig(cfg Config)|
|`Probe`|method|pub|179-182|func (m *CertificatesModule) Probe(ctx context.Context) S...|
|`ProbeAll`|method|pub|190-207|func (m *CertificatesModule) ProbeAll(ctx context.Context...|
|`probeOne`|method|priv|211-225|func (m *CertificatesModule) probeOne(ctx context.Context...|
|`probeTLS`|method|priv|229-305|func (m *CertificatesModule) probeTLS(ctx context.Context...|
|`probePEMFile`|method|priv|309-379|func (m *CertificatesModule) probePEMFile(ctx context.Con...|
|`certDER`|const|priv|352||
|`block`|const|priv|355||
|`classifyCertificate`|fn|priv|383-453|func classifyCertificate(chk CertificateCheck, source str...|
|`certErrorSample`|fn|priv|457-500|func certErrorSample(chk CertificateCheck, source string,...|
|`info`|const|priv|473||
|`buildCertInfo`|fn|priv|504-522|func buildCertInfo(name, source, target string, leaf *x50...|


---

# checks_config.go | Go | 749L | 23 symbols | 1 imports | 62 comments
> Path: `src/monitoring/checks_config.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-36)

### struct `type SystemdUnitCheck struct` (L31-36)
- @brief Configure a single systemd unit probe for SystemdUnitsModule.
- @details Unit must be a non-empty unit or timer name not starting with '-'. ExpectedState defaults to "active".
- @satisfies PRJ-021 DES-150 DES-151 REQ-134 REQ-136

### struct `type HTTPTLSCheck struct` (L42-53)
- @brief Configure a single HTTP/HTTPS and TLS server-certificate probe for HTTPTLSModule.
- @details Supports optional ResolveAddr (host:port) to override TCP dialing while preserving URL Host and TLS SNI without client private keys.
- @satisfies PRJ-021 CTN-024 DES-150 DES-152 REQ-134 REQ-137 REQ-138

### struct `type DNSCheck struct` (L59-67)
- @brief Configure a single DNS resolution probe for DNSModule.
- @details Mode must be "system" (default), "udp", or "tcp"; Server is required for "udp" and "tcp".
- @satisfies PRJ-021 CTN-024 DES-150 DES-153 REQ-134 REQ-139

### struct `type ChecksSpec struct` (L73-84)
- @brief Aggregate declarative monitoring check specifications loaded from checks.json.
- @details All sections are optional; an empty ChecksSpec leaves target-driven modules idle with zero errors.
- @satisfies PRJ-021 CTN-024 DES-150 REQ-134 REQ-140

### method `func (s ChecksSpec) Clone() ChecksSpec` (L91-166)
- @brief Deep-copy all check slices inside ChecksSpec.
- @details Complexity: O(N) over configured checks. Side effects: none.
- @return Isolated ChecksSpec copy.
- @satisfies DES-150 REQ-140

### fn `func LoadChecksFile(path string) (ChecksSpec, error)` (L174-200)
- @brief Load and validate ChecksSpec from path, treating an absent file as an empty specification.
- @details Enforces a 1 MiB size cap, rejects unknown JSON fields and trailing tokens, and normalizes defaults. Complexity: O(N) over file size.
- @param path Filesystem path to checks.json (empty returns empty spec).
- @return Validated ChecksSpec and any I/O, JSON syntax, or validation error.
- @satisfies PRJ-021 CTN-024 DES-150 REQ-134 REQ-140

### fn `func ParseChecksJSON(data []byte) (ChecksSpec, error)` (L208-231)
- @brief Parse raw JSON bytes into a normalized, validated ChecksSpec.
- @details Rejects unknown fields, non-object roots, trailing JSON tokens, and invalid target attributes. Complexity: O(N).
- @param data Raw UTF-8 JSON bytes.
- @return Validated ChecksSpec or descriptive error.
- @satisfies DES-150 REQ-134

- const `var spec ChecksSpec` `priv` (L217)
- const `var extra any` `priv` (L223)
### method `func (s *ChecksSpec) ValidateAndNormalize() error` (L238-270)
- @brief Validate check targets fail-closed and fill canonical default fields.
- @details Verifies unique check identifiers per module, safe systemd unit names, HTTP/HTTPS URL schemes, ports, IP addresses, and timeout bounds.
- @return Nil if valid, or a descriptive validation error.
- @satisfies DES-150 REQ-134 REQ-136 REQ-137 REQ-138 REQ-139

### method `func (s *ChecksSpec) validateSystemdUnits() error` `priv` (L274-300)
- @brief Validate and normalize systemd_units check entries.
- @satisfies DES-150 REQ-136

### method `func (s *ChecksSpec) validateHTTPTLS() error` `priv` (L304-374)
- @brief Validate and normalize http_tls check entries.
- @satisfies DES-150 REQ-137 REQ-138

### method `func (s *ChecksSpec) validateDNS() error` `priv` (L378-428)
- @brief Validate and normalize dns check entries.
- @satisfies DES-150 REQ-139

### method `func (s *ChecksSpec) validateSockets() error` `priv` (L432-468)
- @brief Validate and normalize sockets check entries.
- @satisfies DES-150 DES-156 REQ-143 REQ-144

### method `func (s *ChecksSpec) validateNetwork() error` `priv` (L472-516)
- @brief Validate and normalize network check entries.
- @satisfies DES-150 DES-157 REQ-143 REQ-145

### method `func (s *ChecksSpec) validateSysctl() error` `priv` (L520-562)
- @brief Validate and normalize sysctl check entries, forbidding path traversal.
- @satisfies DES-150 DES-158 REQ-143 REQ-146

### method `func (s *ChecksSpec) validateDisk() error` `priv` (L566-592)
- @brief Validate and normalize disk check entries.
- @satisfies DES-150 DES-159 REQ-143 REQ-147

### method `func (s *ChecksSpec) validateNTP() error` `priv` (L596-607)
- @brief Validate and normalize optional ntp check configuration.
- @satisfies DES-150 DES-161 REQ-149 REQ-150

### method `func (s *ChecksSpec) validateFiles() error` `priv` (L611-653)
- @brief Validate and normalize files check entries.
- @satisfies DES-150 DES-162 REQ-149 REQ-151

### method `func (s *ChecksSpec) validateCertificates() error` `priv` (L657-714)
- @brief Validate and normalize certificates check entries fail-closed.
- @satisfies DES-150 DES-166 REQ-153

### fn `func validatePortString(portStr string) error` `priv` (L718-724)
- @brief Validate a decimal TCP/UDP port token in 1..65535.
- @satisfies DES-150

### fn `func normalizeHostPort(raw, defaultPort string) (string, error)` `priv` (L728-749)
- @brief Normalize a host or host:port server specification using defaultPort when omitted.
- @satisfies DES-150 REQ-139

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-36||
|`SystemdUnitCheck`|struct|pub|31-36|type SystemdUnitCheck struct|
|`HTTPTLSCheck`|struct|pub|42-53|type HTTPTLSCheck struct|
|`DNSCheck`|struct|pub|59-67|type DNSCheck struct|
|`ChecksSpec`|struct|pub|73-84|type ChecksSpec struct|
|`Clone`|method|pub|91-166|func (s ChecksSpec) Clone() ChecksSpec|
|`LoadChecksFile`|fn|pub|174-200|func LoadChecksFile(path string) (ChecksSpec, error)|
|`ParseChecksJSON`|fn|pub|208-231|func ParseChecksJSON(data []byte) (ChecksSpec, error)|
|`spec`|const|priv|217||
|`extra`|const|priv|223||
|`ValidateAndNormalize`|method|pub|238-270|func (s *ChecksSpec) ValidateAndNormalize() error|
|`validateSystemdUnits`|method|priv|274-300|func (s *ChecksSpec) validateSystemdUnits() error|
|`validateHTTPTLS`|method|priv|304-374|func (s *ChecksSpec) validateHTTPTLS() error|
|`validateDNS`|method|priv|378-428|func (s *ChecksSpec) validateDNS() error|
|`validateSockets`|method|priv|432-468|func (s *ChecksSpec) validateSockets() error|
|`validateNetwork`|method|priv|472-516|func (s *ChecksSpec) validateNetwork() error|
|`validateSysctl`|method|priv|520-562|func (s *ChecksSpec) validateSysctl() error|
|`validateDisk`|method|priv|566-592|func (s *ChecksSpec) validateDisk() error|
|`validateNTP`|method|priv|596-607|func (s *ChecksSpec) validateNTP() error|
|`validateFiles`|method|priv|611-653|func (s *ChecksSpec) validateFiles() error|
|`validateCertificates`|method|priv|657-714|func (s *ChecksSpec) validateCertificates() error|
|`validatePortString`|fn|priv|718-724|func validatePortString(portStr string) error|
|`normalizeHostPort`|fn|priv|728-749|func normalizeHostPort(raw, defaultPort string) (string, ...|


---

# disk.go | Go | 282L | 19 symbols | 1 imports | 66 comments
> Path: `src/monitoring/disk.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-29)

### struct `type DiskCheck struct` (L23-29)
- @brief Configure a single filesystem capacity probe for DiskModule.
- @details Path must be an absolute path; MaxUsedPercent defaults to 85 when neither MaxUsedPercent nor MinFreeBytes is set.
- @satisfies PRJ-022 CTN-025 DES-159 REQ-143 REQ-147

### struct `type DiskUsage struct` (L34-37)
- @brief Carry filesystem capacity measurements abstracted from syscall.Statfs.
- @satisfies DES-159 REQ-147

- type `type DiskStatFunc func(path string) (DiskUsage, error)` (L42)
- @brief Abstract syscall.Statfs for deterministic disk monitoring unit tests.
- @satisfies DES-159 REQ-147
### struct `type DiskModuleOptions struct` (L47-51)
- @brief Configure injectable statfs provider, initial mount checks, and optional clock hook.
- @satisfies DES-159 REQ-147

### struct `type DiskModule struct` (L57-63)
- @brief Implement the pluggable multi-target disk monitoring module using Go stdlib syscall.Statfs.
- @details Reports used_percent, free_bytes, and total_bytes metrics per mount point without root privileges.
- @satisfies PRJ-022 CTN-025 CTN-019 DES-149 DES-159 REQ-142 REQ-147

### fn `func NewDiskModule(opts DiskModuleOptions) *DiskModule` (L71-86)
- @brief Create a pluggable disk monitoring module instance.
- @details Defaults Stat to DefaultDiskStat and Now to time.Now().UTC(). Complexity: O(N) over initial checks.
- @param opts DiskModuleOptions carrying Stat, Checks, and optional Now clock.
- @return Initialized DiskModule pointer.
- @satisfies PRJ-022 DES-159 REQ-147

### fn `func DefaultDiskStat(path string) (DiskUsage, error)` (L94-104)
- @brief Query total and available bytes for a Linux mount path.
- @details Uses Bavail (available to unprivileged users) for accurate capacity alerts. Complexity: O(1).
- @param path Absolute filesystem path to inspect.
- @return DiskUsage totals or OS syscall error.
- @satisfies CTN-025 DES-159 REQ-147

- const `var st syscall.Statfs_t` `priv` (L95)
### method `func (m *DiskModule) Name() string` (L111-113)
- @brief Return the canonical disk module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-159

### method `func (m *DiskModule) Enabled(cfg Config) bool` (L121-123)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:disk-enabled is yes.
- @satisfies DES-159 REQ-142

### method `func (m *DiskModule) Interval(cfg Config) time.Duration` (L131-136)
- @brief Implement ScheduledModule to supply the disk polling interval.
- @details Falls back to 60s when cfg.DiskInterval is non-positive. Complexity: O(1).
- @param cfg Active monitoring Config.
- @return Positive polling interval duration.
- @satisfies DES-138 REQ-142

### method `func (m *DiskModule) UpdateChecks(spec ChecksSpec)` (L143-148)
- @brief Update configured disk checks under mutex.
- @details Complexity: O(N). Side effects: replaces check slice.
- @param spec Validated ChecksSpec containing updated Disk targets.
- @satisfies DES-159 DES-160 REQ-140

### method `func (m *DiskModule) Probe(ctx context.Context) Sample` (L155-158)
- @brief Execute all configured disk checks and return an aggregate summary Sample.
- @param ctx Bounded probe context.
- @return Synthesized aggregate Sample.
- @satisfies DES-149 DES-159 REQ-135 REQ-147

### method `func (m *DiskModule) ProbeAll(ctx context.Context) []Sample` (L166-179)
- @brief Probe every configured mount point and compare capacity against configured thresholds.
- @details Emits key "disk:<name>" with used_percent, free_bytes, and total_bytes metrics.
- @param ctx Bounded probe context.
- @return Slice of per-mount Sample results in configuration order.
- @satisfies PRJ-022 CTN-025 DES-149 DES-159 REQ-135 REQ-147

### method `func (m *DiskModule) probeOne(ctx context.Context, chk DiskCheck) Sample` `priv` (L183-267)
- @brief Probe a single mount point against MaxUsedPercent and MinFreeBytes thresholds.
- @satisfies DES-159 REQ-147

- const `var usedPct float64` `priv` (L220)
- const `var issues []string` `priv` (L234)
### fn `func formatDiskBytes(b uint64) string` `priv` (L270-282)
- @brief Format byte counts cleanly in human-readable binary units.

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-29||
|`DiskCheck`|struct|pub|23-29|type DiskCheck struct|
|`DiskUsage`|struct|pub|34-37|type DiskUsage struct|
|`DiskStatFunc`|type|pub|42||
|`DiskModuleOptions`|struct|pub|47-51|type DiskModuleOptions struct|
|`DiskModule`|struct|pub|57-63|type DiskModule struct|
|`NewDiskModule`|fn|pub|71-86|func NewDiskModule(opts DiskModuleOptions) *DiskModule|
|`DefaultDiskStat`|fn|pub|94-104|func DefaultDiskStat(path string) (DiskUsage, error)|
|`st`|const|priv|95||
|`Name`|method|pub|111-113|func (m *DiskModule) Name() string|
|`Enabled`|method|pub|121-123|func (m *DiskModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|131-136|func (m *DiskModule) Interval(cfg Config) time.Duration|
|`UpdateChecks`|method|pub|143-148|func (m *DiskModule) UpdateChecks(spec ChecksSpec)|
|`Probe`|method|pub|155-158|func (m *DiskModule) Probe(ctx context.Context) Sample|
|`ProbeAll`|method|pub|166-179|func (m *DiskModule) ProbeAll(ctx context.Context) []Sample|
|`probeOne`|method|priv|183-267|func (m *DiskModule) probeOne(ctx context.Context, chk Di...|
|`usedPct`|const|priv|220||
|`issues`|const|priv|234||
|`formatDiskBytes`|fn|priv|270-282|func formatDiskBytes(b uint64) string|


---

# dns.go | Go | 275L | 14 symbols | 1 imports | 55 comments
> Path: `src/monitoring/dns.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-37)
- type `type DNSLookupFunc func(ctx context.Context, host string) ([]net.IPAddr, error)` (L22)
  - @brief Resolve a hostname to IP addresses bounded by ctx.
  - @satisfies DES-153 REQ-139
- type `type DNSDialFunc func(ctx context.Context, network, address string) (net.Conn, error)` (L27)
  - @brief Open a UDP or TCP connection to a target DNS server bounded by ctx.
  - @satisfies DES-153 REQ-139

### struct `type DNSModuleOptions struct` (L32-37)
- @brief Configure initial DNS checks, optional system resolver, dialer, and clock hook.
- @satisfies DES-153 REQ-139

### struct `type DNSModule struct` (L43-50)
- @brief Implement the pluggable multi-target dns monitoring module.
- @details Validates resolved IP addresses against expected_ips (or non-empty answers) and records latency_ms and answer_count metrics.
- @satisfies PRJ-021 CTN-024 CTN-019 DES-149 DES-153 REQ-133 REQ-139 REQ-140

### fn `func NewDNSModule(opts DNSModuleOptions) *DNSModule` (L58-79)
- @brief Create a pluggable dns monitoring module instance.
- @details Defaults SystemLookup to net.DefaultResolver.LookupIPAddr, DialContext to net.Dialer.DialContext, and Now to time.Now().UTC().
- @param opts DNSModuleOptions carrying Checks and optional hooks.
- @return Initialized DNSModule pointer.
- @satisfies PRJ-021 DES-153 REQ-139

### method `func (m *DNSModule) Name() string` (L86-88)
- @brief Return the canonical dns module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-153

### method `func (m *DNSModule) Enabled(cfg Config) bool` (L96-98)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:dns-enabled is yes.
- @satisfies DES-153 REQ-133

### method `func (m *DNSModule) Interval(cfg Config) time.Duration` (L106-111)
- @brief Implement ScheduledModule to supply the dns polling interval.
- @details Falls back to 30s when cfg.DNSInterval is non-positive. Complexity: O(1).
- @param cfg Active monitoring Config.
- @return Positive polling interval duration.
- @satisfies DES-138 REQ-133

### method `func (m *DNSModule) UpdateChecks(spec ChecksSpec)` (L118-123)
- @brief Update configured DNS targets under mutex.
- @details Complexity: O(N). Side effects: replaces check slice.
- @param spec Validated ChecksSpec containing updated DNS targets.
- @satisfies DES-153 REQ-140

### method `func (m *DNSModule) Probe(ctx context.Context) Sample` (L130-133)
- @brief Execute all configured DNS probes and return an aggregate summary Sample.
- @param ctx Bounded probe context.
- @return Synthesized aggregate Sample.
- @satisfies DES-149 DES-153 REQ-135 REQ-139

### method `func (m *DNSModule) ProbeAll(ctx context.Context) []Sample` (L141-154)
- @brief Execute all configured DNS probes sequentially under bounded timeouts.
- @details Emits key "dns:<name>" with latency_ms and answer_count metrics.
- @param ctx Bounded probe context.
- @return Slice of per-query Sample results in configuration order.
- @satisfies PRJ-021 CTN-024 DES-149 DES-153 REQ-135 REQ-139

### method `func (m *DNSModule) probeOne(ctx context.Context, chk DNSCheck) Sample` `priv` (L158-275)
- @brief Execute a single DNS lookup in system, udp, or tcp mode and validate expected IPs.
- @satisfies DES-153 REQ-139

- const `var missing []string` `priv` (L239)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-37||
|`monitoring.DNSLookupFunc`|type|pub|22||
|`monitoring.DNSDialFunc`|type|pub|27||
|`DNSModuleOptions`|struct|pub|32-37|type DNSModuleOptions struct|
|`DNSModule`|struct|pub|43-50|type DNSModule struct|
|`NewDNSModule`|fn|pub|58-79|func NewDNSModule(opts DNSModuleOptions) *DNSModule|
|`Name`|method|pub|86-88|func (m *DNSModule) Name() string|
|`Enabled`|method|pub|96-98|func (m *DNSModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|106-111|func (m *DNSModule) Interval(cfg Config) time.Duration|
|`UpdateChecks`|method|pub|118-123|func (m *DNSModule) UpdateChecks(spec ChecksSpec)|
|`Probe`|method|pub|130-133|func (m *DNSModule) Probe(ctx context.Context) Sample|
|`ProbeAll`|method|pub|141-154|func (m *DNSModule) ProbeAll(ctx context.Context) []Sample|
|`probeOne`|method|priv|158-275|func (m *DNSModule) probeOne(ctx context.Context, chk DNS...|
|`missing`|const|priv|239||


---

# files.go | Go | 490L | 21 symbols | 1 imports | 65 comments
> Path: `src/monitoring/files.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-31)

### struct `type JSONFieldAssertion struct` (L26-31)
- @brief Assert a scalar equality or numeric min/max bound inside a JSON status file.
- @satisfies PRJ-023 DES-162 REQ-149 REQ-151

### struct `type FileCheck struct` (L37-45)
- @brief Configure a single file-state or decoupled JSON-status check for FilesModule.
- @details Mode must be "must_exist", "must_not_exist", or "json_status". Supports SkipAlerting for informational flags like /var/run/reboot-required.
- @satisfies PRJ-023 CTN-026 DES-162 REQ-149 REQ-151

### struct `type FilesModuleOptions struct` (L50-53)
- @brief Configure initial file checks and optional clock hook.
- @satisfies DES-162 REQ-151

### struct `type FilesModule struct` (L59-64)
- @brief Implement the pluggable multi-target files monitoring module without violating NoNewPrivileges=true.
- @details Enables monitoring /var/run/reboot-required, log freshness, and read-only exported status files from isolated background jobs.
- @satisfies PRJ-023 CTN-026 CTN-019 DES-149 DES-162 REQ-148 REQ-151

### fn `func NewFilesModule(opts FilesModuleOptions) *FilesModule` (L72-82)
- @brief Create a pluggable files monitoring module instance.
- @details Defaults Now to time.Now().UTC(). Complexity: O(N) over initial checks.
- @param opts FilesModuleOptions carrying Checks and optional Now clock.
- @return Initialized FilesModule pointer.
- @satisfies PRJ-023 DES-162 REQ-151

### method `func (m *FilesModule) Name() string` (L89-91)
- @brief Return the canonical files module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-162

### method `func (m *FilesModule) Enabled(cfg Config) bool` (L99-101)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:files-enabled is yes.
- @satisfies DES-162 REQ-148

### method `func (m *FilesModule) Interval(cfg Config) time.Duration` (L109-114)
- @brief Implement ScheduledModule to supply the files polling interval.
- @details Falls back to 60s when cfg.FilesInterval is non-positive. Complexity: O(1).
- @param cfg Active monitoring Config.
- @return Positive polling interval duration.
- @satisfies DES-138 REQ-148

### method `func (m *FilesModule) UpdateChecks(spec ChecksSpec)` (L121-126)
- @brief Update configured file checks under mutex.
- @details Complexity: O(N). Side effects: replaces check slice.
- @param spec Validated ChecksSpec containing updated Files targets.
- @satisfies DES-162 DES-163 REQ-140

### method `func (m *FilesModule) Probe(ctx context.Context) Sample` (L133-136)
- @brief Execute all configured file checks and return an aggregate summary Sample.
- @param ctx Bounded probe context.
- @return Synthesized aggregate Sample.
- @satisfies DES-149 DES-162 REQ-135 REQ-151

### method `func (m *FilesModule) ProbeAll(ctx context.Context) []Sample` (L144-157)
- @brief Execute must_exist, must_not_exist, and json_status probes sequentially.
- @details Emits key "files:<name>" per rule with bounded file reads (256 KiB cap).
- @param ctx Bounded probe context.
- @return Slice of per-rule Sample results in configuration order.
- @satisfies PRJ-023 CTN-026 DES-149 DES-162 REQ-135 REQ-151

### method `func (m *FilesModule) probeOne(ctx context.Context, chk FileCheck) Sample` `priv` (L161-296)
- @brief Evaluate one must_exist, must_not_exist, or json_status file rule.
- @satisfies DES-162 REQ-151

### method `func (m *FilesModule) probeJSONStatus(chk FileCheck, info os.FileInfo, statErr error, now time.Time, elapsed int64) Sample` `priv` (L300-423)
- @brief Read and validate a bounded JSON status document with timestamp freshness and field assertions.
- @satisfies DES-162 REQ-151

- const `var doc map[string]any` `priv` (L342)
- const `var issues []string` `priv` (L357)
### fn `func lookupDotField(doc map[string]any, path string) (any, bool)` `priv` (L427-442)
- @brief Resolve a dot-separated field path inside a decoded JSON object map.
- @satisfies DES-162 REQ-151

- const `var cur any = doc` `priv` (L429)
### fn `func parseJSONTimestamp(raw any) (time.Time, bool)` `priv` (L446-465)
- @brief Parse an RFC3339 string or Unix epoch numeric timestamp from JSON.
- @satisfies DES-162 REQ-151

### fn `func jsonScalarEqual(actual, expected any) bool` `priv` (L469-476)
- @brief Compare two decoded JSON scalar values (bool, string, float64/int) safely.
- @satisfies DES-162 REQ-151

### fn `func toFloat64(v any) (float64, bool)` `priv` (L479-490)
- @brief Convert numeric Go values to float64 for JSON comparison.

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-31||
|`JSONFieldAssertion`|struct|pub|26-31|type JSONFieldAssertion struct|
|`FileCheck`|struct|pub|37-45|type FileCheck struct|
|`FilesModuleOptions`|struct|pub|50-53|type FilesModuleOptions struct|
|`FilesModule`|struct|pub|59-64|type FilesModule struct|
|`NewFilesModule`|fn|pub|72-82|func NewFilesModule(opts FilesModuleOptions) *FilesModule|
|`Name`|method|pub|89-91|func (m *FilesModule) Name() string|
|`Enabled`|method|pub|99-101|func (m *FilesModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|109-114|func (m *FilesModule) Interval(cfg Config) time.Duration|
|`UpdateChecks`|method|pub|121-126|func (m *FilesModule) UpdateChecks(spec ChecksSpec)|
|`Probe`|method|pub|133-136|func (m *FilesModule) Probe(ctx context.Context) Sample|
|`ProbeAll`|method|pub|144-157|func (m *FilesModule) ProbeAll(ctx context.Context) []Sample|
|`probeOne`|method|priv|161-296|func (m *FilesModule) probeOne(ctx context.Context, chk F...|
|`probeJSONStatus`|method|priv|300-423|func (m *FilesModule) probeJSONStatus(chk FileCheck, info...|
|`doc`|const|priv|342||
|`issues`|const|priv|357||
|`lookupDotField`|fn|priv|427-442|func lookupDotField(doc map[string]any, path string) (any...|
|`cur`|const|priv|429||
|`parseJSONTimestamp`|fn|priv|446-465|func parseJSONTimestamp(raw any) (time.Time, bool)|
|`jsonScalarEqual`|fn|priv|469-476|func jsonScalarEqual(actual, expected any) bool|
|`toFloat64`|fn|priv|479-490|func toFloat64(v any) (float64, bool)|


---

# http_tls.go | Go | 452L | 17 symbols | 1 imports | 56 comments
> Path: `src/monitoring/http_tls.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-41)
- type `type HTTPDialFunc func(ctx context.Context, network, address string) (net.Conn, error)` (L31)
  - @brief Open a TCP connection to the target address bounded by ctx.
  - @satisfies DES-152 REQ-137 REQ-138

### struct `type HTTPTLSModuleOptions struct` (L36-41)
- @brief Configure initial HTTP/TLS checks, optional root CA pool, custom dialer, and clock hook.
- @satisfies DES-152 REQ-137 REQ-138

### struct `type HTTPTLSModule struct` (L47-54)
- @brief Implement the pluggable multi-target http_tls monitoring module using pure net and crypto/tls.
- @details Supports resolve_addr dialing override with SNI preservation, expected status code matching (e.g., 400 for unauthenticated mTLS checks), body substring checks, and TLS certificate expiration validation.
- @satisfies PRJ-021 CTN-024 CTN-018 CTN-019 DES-149 DES-152 REQ-133 REQ-137 REQ-138 REQ-140

### fn `func NewHTTPTLSModule(opts HTTPTLSModuleOptions) *HTTPTLSModule` (L62-79)
- @brief Create a pluggable http_tls monitoring module instance.
- @details Defaults DialContext to net.Dialer.DialContext and Now to time.Now().UTC(). Complexity: O(N) over initial checks.
- @param opts HTTPTLSModuleOptions carrying Checks, optional RootCAs, DialContext, and Now clock.
- @return Initialized HTTPTLSModule pointer.
- @satisfies PRJ-021 DES-152 REQ-137 REQ-138

### method `func (m *HTTPTLSModule) Name() string` (L86-88)
- @brief Return the canonical http_tls module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-152

### method `func (m *HTTPTLSModule) Enabled(cfg Config) bool` (L96-98)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:http-tls-enabled is yes.
- @satisfies DES-152 REQ-133

### method `func (m *HTTPTLSModule) Interval(cfg Config) time.Duration` (L106-111)
- @brief Implement ScheduledModule to supply the http_tls polling interval.
- @details Falls back to 30s when cfg.HTTPTLSInterval is non-positive. Complexity: O(1).
- @param cfg Active monitoring Config.
- @return Positive polling interval duration.
- @satisfies DES-138 REQ-133

### method `func (m *HTTPTLSModule) UpdateChecks(spec ChecksSpec)` (L118-123)
- @brief Update configured HTTP/TLS targets under mutex.
- @details Complexity: O(N). Side effects: replaces check slice.
- @param spec Validated ChecksSpec containing updated HTTPTLS targets.
- @satisfies DES-152 REQ-140

### method `func (m *HTTPTLSModule) Probe(ctx context.Context) Sample` (L130-133)
- @brief Execute all configured HTTP/TLS probes and return an aggregate summary Sample.
- @param ctx Bounded probe context.
- @return Synthesized aggregate Sample.
- @satisfies DES-149 DES-152 REQ-135 REQ-137

### method `func (m *HTTPTLSModule) ProbeAll(ctx context.Context) []Sample` (L141-154)
- @brief Execute all configured HTTP/TLS probes sequentially under bounded timeouts.
- @details Never imports net/http and never loads or transmits client private keys. Emits latency_ms, status_code, and tls_days_remaining metrics.
- @param ctx Bounded probe context.
- @return Slice of per-endpoint Sample results in configuration order.
- @satisfies PRJ-021 CTN-024 CTN-019 DES-149 DES-152 REQ-135 REQ-137 REQ-138

### method `func (m *HTTPTLSModule) probeOne(ctx context.Context, chk HTTPTLSCheck) Sample` `priv` (L158-351)
- @brief Probe a single HTTP/HTTPS endpoint over raw TCP/TLS preserving URL Host and SNI when resolve_addr is set.
- @satisfies DES-152 REQ-137 REQ-138

- const `var issues []string` `priv` (L305)
- const `var tlsNote string` `priv` (L313)
### fn `func readHTTP1Response(r io.Reader, readBody bool) (int, string, error)` `priv` (L355-411)
- @brief Parse an HTTP/1.x response status line, bounded headers, and optional bounded body without importing net/http.
- @satisfies CTN-019 DES-152 REQ-137

### fn `func readChunkedBounded(br *bufio.Reader, maxBytes int) (string, error)` `priv` (L415-452)
- @brief Read a bounded HTTP/1.1 chunked response body up to maxBytes.
- @satisfies DES-152 REQ-137

- const `var out strings.Builder` `priv` (L416)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-41||
|`monitoring.HTTPDialFunc`|type|pub|31||
|`HTTPTLSModuleOptions`|struct|pub|36-41|type HTTPTLSModuleOptions struct|
|`HTTPTLSModule`|struct|pub|47-54|type HTTPTLSModule struct|
|`NewHTTPTLSModule`|fn|pub|62-79|func NewHTTPTLSModule(opts HTTPTLSModuleOptions) *HTTPTLS...|
|`Name`|method|pub|86-88|func (m *HTTPTLSModule) Name() string|
|`Enabled`|method|pub|96-98|func (m *HTTPTLSModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|106-111|func (m *HTTPTLSModule) Interval(cfg Config) time.Duration|
|`UpdateChecks`|method|pub|118-123|func (m *HTTPTLSModule) UpdateChecks(spec ChecksSpec)|
|`Probe`|method|pub|130-133|func (m *HTTPTLSModule) Probe(ctx context.Context) Sample|
|`ProbeAll`|method|pub|141-154|func (m *HTTPTLSModule) ProbeAll(ctx context.Context) []S...|
|`probeOne`|method|priv|158-351|func (m *HTTPTLSModule) probeOne(ctx context.Context, chk...|
|`issues`|const|priv|305||
|`tlsNote`|const|priv|313||
|`readHTTP1Response`|fn|priv|355-411|func readHTTP1Response(r io.Reader, readBody bool) (int, ...|
|`readChunkedBounded`|fn|priv|415-452|func readChunkedBounded(br *bufio.Reader, maxBytes int) (...|
|`out`|const|priv|416||


---

# monitoring.go | Go | 998L | 44 symbols | 1 imports | 143 comments
> Path: `src/monitoring/monitoring.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L2-42)

### iface `type LogSink interface` (L38-42)
- @brief Decouple monitoring logging from the concrete supervisor syslog logger.
- @details Implementations must be safe for concurrent invocation.
- @satisfies DES-120 CTN-019

### struct `type Config struct` (L48-77)
- @brief Carry validated monitoring polling intervals, per-module enable flags, certificate warning threshold, and declarative checks specification.
- @details Updated live on SIGHUP reloads via Runner.UpdateConfig.
- @satisfies PRJ-014 PRJ-017 PRJ-021 PRJ-024 DES-120 DES-138 DES-149 DES-150 DES-164 DES-166 REQ-074 REQ-087 REQ-107 REQ-111 REQ-133 REQ-134 REQ-140 REQ-152

### fn `func DefaultConfig() Config` (L84-113)
- @brief Construct default monitoring runtime settings.
- @details Defaults to 15s polling interval, all pluggable monitoring modules enabled, canonical per-module cadences, 7-day certificate warning threshold, and 5s bounded probe timeout.
- @return Default Config value.
- @satisfies REQ-074 REQ-107 REQ-133 REQ-142 REQ-148 REQ-152 DES-121 DES-138 DES-149 DES-166

### method `func (c Config) normalized() Config` `priv` (L117-165)
- @brief Normalize unset timing durations and thresholds to safe bounded defaults.
- @satisfies DES-121 DES-138 DES-149 DES-166 REQ-074 REQ-107 REQ-133 REQ-142 REQ-148 REQ-152

### struct `type CertificateInfo struct` (L171-183)
- @brief Represent public X.509 metadata emitted by the certificates monitoring module without private-key exposure.
- @details Cloned by value in cloneSample and serialized additively in REST snapshots.
- @satisfies PRJ-024 CTN-027 DES-165 REQ-154 REQ-155 REQ-157

### struct `type Sample struct` (L189-202)
- @brief Capture a single point-in-time probe result for observability, telemetry, and alerting handoff.
- @details Produced inside THR:main#monitoring and forwarded over a bounded channel to THR:main#alerting unless SkipAlerting is true.
- @satisfies PRJ-014 PRJ-017 PRJ-024 DES-120 DES-121 DES-125 DES-139 DES-165 REQ-078 REQ-079 REQ-080 REQ-110 REQ-154 REQ-155

### fn `func cloneSample(s Sample) Sample` `priv` (L206-224)
- @brief Create an isolated copy of Sample slice-, map-, and pointer-backed fields.
- @satisfies DES-121 DES-165 REQ-110

### struct `type ModuleStatus struct` (L230-239)
- @brief Represent per-module monitoring status and optional multi-target sub-checks in REST and Web UI snapshots.
- @details Stored under mutex inside Runner and cloned when Snapshot is queried.
- @satisfies DES-121 DES-138 DES-149 REQ-088 REQ-110 REQ-135 REQ-141

### struct `type Snapshot struct` (L245-252)
- @brief Represent point-in-time monitoring status exposed via REST API and Web UI.
- @details Contains zero credentials and deep-copied module records.
- @satisfies DES-121 DES-126 DES-138 REQ-088 REQ-110

### iface `type Module interface` (L258-262)
- @brief Abstract a single modular monitoring check executed by Runner.
- @details Implementations must honor context cancellation and must not import or invoke alerting directly.
- @satisfies PRJ-014 CTN-019 DES-120

### iface `type ScheduledModule interface` (L268-270)
- @brief Supply a per-module sampling interval to Runner.
- @details Modules not implementing ScheduledModule inherit Config.PollInterval.
- @satisfies DES-138 REQ-107

### iface `type MultiProbeModule interface` (L276-278)
- @brief Execute multiple target probes in one cycle and return one Sample per target for independent alerting.
- @details Runner synthesizes an aggregate ModuleStatus.LastSample while storing per-target results in ModuleStatus.Checks.
- @satisfies PRJ-021 DES-149 REQ-135

### iface `type ConfigurableModule interface` (L283-285)
- @brief Receive updated ChecksSpec definitions live when Runner.UpdateConfig runs.
- @satisfies DES-150 REQ-140

### iface `type ConfigAwareModule interface` (L290-292)
- @brief Receive updated monitoring.Config values on Runner initialization and live SIGHUP reload.
- @satisfies DES-164 DES-166 REQ-152

### struct `type Registry struct` (L298-302)
- @brief Store and enumerate registered monitoring modules deterministically.
- @details Thread-safe for concurrent registration and enumeration.
- @satisfies PRJ-014 DES-120

### fn `func NewRegistry() *Registry` (L309-313)
- @brief Construct a new Registry instance.
- @details Complexity: O(1). Side effects: none.
- @return Initialized Registry pointer.
- @satisfies DES-120

### method `func (r *Registry) Register(m Module)` (L320-331)
- @brief Register a pluggable monitoring module by its canonical name.
- @details Ignores nil modules or modules with empty names. Complexity: O(1).
- @param m Module implementation to register.
- @satisfies DES-120

### method `func (r *Registry) Modules() []Module` (L338-346)
- @brief Return a snapshot slice of registered monitoring modules.
- @details Complexity: O(N) where N is the number of registered modules.
- @return Ordered slice of Module instances.
- @satisfies DES-120

### struct `type RunnerOptions struct` (L352-359)
- @brief Configure monitoring runner registry, initial settings, output channel, history store, and optional test hooks.
- @details Optional Now callback and Logger enable deterministic testing without global state.
- @satisfies DES-120 DES-121 DES-125 DES-137 REQ-110

### struct `type Runner struct` (L365-378)
- @brief Orchestrate periodic monitoring probes inside THR:main#monitoring.
- @details Maintains mutex-protected snapshots, schedules modules independently via one timer without extra threads, supports live SIGHUP config updates, and emits non-telemetry samples non-blockingly over a bounded channel.
- @satisfies PRJ-014 PRJ-017 CTN-018 CTN-019 DES-120 DES-121 DES-125 DES-138 REQ-074 REQ-087 REQ-107 REQ-110 REQ-111

### fn `func NewRunner(opts RunnerOptions) *Runner` (L386-420)
- @brief Construct a new monitoring Runner.
- @details Initializes status entries for all currently registered modules.
- @param opts RunnerOptions specifying registry, config, channel, history store, and optional clock/logger.
- @return Initialized Runner pointer.
- @satisfies DES-120 DES-121 DES-138

### method `func (r *Runner) History(series string, from, to time.Time) []MetricPoint` (L430-439)
- @brief Provide thread-safe historical range-query access through the monitoring runner.
- @details Returns an empty non-nil slice when no HistoryStore is configured. Complexity: O(log N + K) delegated to HistoryStore.Query.
- @param series Canonical metric series name (e.g., cpu.usage_percent, memory.used_percent, swap.used_percent).
- @param from Inclusive lower time bound (zero leaves lower bound open).
- @param to Inclusive upper time bound (zero leaves upper bound open).
- @return Cloned slice of matching MetricPoint entries.
- @satisfies PRJ-017 DES-137 REQ-110

### method `func (r *Runner) SetLogger(logger LogSink)` (L446-450)
- @brief Replace the monitoring runner log sink under mutex.
- @details Complexity: O(1). Side effects: updates logger reference.
- @param logger New LogSink implementation (may be nil).
- @satisfies DES-120 REQ-087

### method `func (r *Runner) UpdateConfig(cfg Config)` (L457-485)
- @brief Update polling intervals, module enablement, and declarative checks live without restarting the process.
- @details Thread-safe; propagates ChecksSpec to ConfigurableModule instances and wakes Run to reschedule per-module timers immediately.
- @param cfg Updated monitoring Config.
- @satisfies DES-121 DES-138 DES-149 REQ-074 REQ-087 REQ-107 REQ-111 REQ-140

### method `func (r *Runner) Run(ctx context.Context)` (L492-596)
- @brief Run the supervised per-module monitoring polling loop inside THR:main#monitoring until context cancellation.
- @details Uses a single monotonic time.Timer across all enabled modules so independent ScheduledModule intervals tick accurately without spawning extra worker threads, and reschedules live on reloadCh notifications.
- @param ctx Cancellation context owned by the supervisor.
- @satisfies PRJ-014 PRJ-017 DES-121 DES-125 DES-138 REQ-074 REQ-087 REQ-107 REQ-111

- const `var timerCh <-chan time.Time` `priv` (L529)
### method `func (r *Runner) RunOnce(ctx context.Context)` (L603-618)
- @brief Probe every enabled module once with bounded timeout, panic isolation, and non-blocking delivery.
- @details Updates mutex-protected snapshots even when alerting channel is full or nil, and suppresses alerting handoff for telemetry-only samples.
- @param ctx Parent context bounded further by each module's probe timeout.
- @satisfies DES-120 DES-121 DES-125 DES-139 REQ-078 REQ-079 REQ-080 REQ-110

### method `func (r *Runner) runModule(ctx context.Context, mod Module, cfg Config, logger LogSink)` `priv` (L622-662)
- @brief Execute one module probe, update its mutex-protected status snapshot, and publish alertable samples non-blockingly.
- @satisfies DES-120 DES-121 DES-125 DES-138 DES-139 DES-149 REQ-110 REQ-135

### method `func (r *Runner) runMultiModule(ctx context.Context, mod Module, multi MultiProbeModule, cfg Config, intervalSec int, logger LogSink)` `priv` (L666-713)
- @brief Execute one MultiProbeModule under bounded timeout/panic isolation, store per-check samples, and forward each alertable sample independently.
- @satisfies DES-149 REQ-135

### method `func (r *Runner) publishSample(sampleCopy Sample, logger LogSink)` `priv` (L717-731)
- @brief Forward one non-SkipAlerting sample onto the bounded alerting channel without blocking.
- @satisfies DES-121 DES-125 DES-149 REQ-135

### method `func (r *Runner) probeMultiIsolated(ctx context.Context, modName string, multi MultiProbeModule, timeout time.Duration) (samples []Sample, panicked bool)` `priv` (L735-779)
- @brief Execute MultiProbeModule.ProbeAll with bounded timeout, panic recovery, and sample normalization.
- @satisfies DES-149 REQ-135

### fn `func aggregateSamples(modName string, samples []Sample, now time.Time) Sample` `priv` (L783-835)
- @brief Synthesize a module-level aggregate Sample from per-target check samples.
- @satisfies DES-149 REQ-135

- const `var failedKeys []string` `priv` (L796)
- const `var firstErr string` `priv` (L797)
- const `var totalMs int64` `priv` (L798)
### method `func (r *Runner) probeModuleIsolated(ctx context.Context, mod Module, timeout time.Duration) (sample Sample)` `priv` (L839-881)
- @brief Execute one module Probe with bounded timeout and panic recovery.
- @satisfies DES-121 REQ-079

### method `func (r *Runner) Snapshot() Snapshot` (L888-948)
- @brief Return point-in-time monitoring status for REST API and Web UI consumers.
- @details Complexity: O(M) over M registered modules. Side effects: none.
- @return Copy of Snapshot with cloned module status entries.
- @satisfies DES-121 DES-126 DES-138 REQ-088 REQ-110

- const `var updated string` `priv` (L935)
### fn `func moduleInterval(mod Module, cfg Config) time.Duration` `priv` (L952-959)
- @brief Resolve the active polling interval for mod using ScheduledModule when implemented.
- @satisfies DES-138 REQ-107

### fn `func probeTimeoutForModule(mod Module, cfg Config) time.Duration` `priv` (L963-970)
- @brief Compute the bounded per-probe timeout for one module without exceeding its schedule interval.
- @satisfies DES-121 DES-138

### fn `func durationToSeconds(d time.Duration) int` `priv` (L974-980)
- @brief Convert a positive duration to whole seconds with a minimum of 1 for sub-second test intervals.
- @satisfies DES-138 REQ-110

### method `func (r *Runner) ensureStatusLocked(name string) *ModuleStatus` `priv` (L983-990)
- @brief Ensure a ModuleStatus entry exists in statuses map while holding write lock.

### fn `func maxInt64(a, b int64) int64` `priv` (L993-998)
- @brief Clamp int64 values to a non-negative lower bound.

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|2-42||
|`LogSink`|iface|pub|38-42|type LogSink interface|
|`Config`|struct|pub|48-77|type Config struct|
|`DefaultConfig`|fn|pub|84-113|func DefaultConfig() Config|
|`normalized`|method|priv|117-165|func (c Config) normalized() Config|
|`CertificateInfo`|struct|pub|171-183|type CertificateInfo struct|
|`Sample`|struct|pub|189-202|type Sample struct|
|`cloneSample`|fn|priv|206-224|func cloneSample(s Sample) Sample|
|`ModuleStatus`|struct|pub|230-239|type ModuleStatus struct|
|`Snapshot`|struct|pub|245-252|type Snapshot struct|
|`Module`|iface|pub|258-262|type Module interface|
|`ScheduledModule`|iface|pub|268-270|type ScheduledModule interface|
|`MultiProbeModule`|iface|pub|276-278|type MultiProbeModule interface|
|`ConfigurableModule`|iface|pub|283-285|type ConfigurableModule interface|
|`ConfigAwareModule`|iface|pub|290-292|type ConfigAwareModule interface|
|`Registry`|struct|pub|298-302|type Registry struct|
|`NewRegistry`|fn|pub|309-313|func NewRegistry() *Registry|
|`Register`|method|pub|320-331|func (r *Registry) Register(m Module)|
|`Modules`|method|pub|338-346|func (r *Registry) Modules() []Module|
|`RunnerOptions`|struct|pub|352-359|type RunnerOptions struct|
|`Runner`|struct|pub|365-378|type Runner struct|
|`NewRunner`|fn|pub|386-420|func NewRunner(opts RunnerOptions) *Runner|
|`History`|method|pub|430-439|func (r *Runner) History(series string, from, to time.Tim...|
|`SetLogger`|method|pub|446-450|func (r *Runner) SetLogger(logger LogSink)|
|`UpdateConfig`|method|pub|457-485|func (r *Runner) UpdateConfig(cfg Config)|
|`Run`|method|pub|492-596|func (r *Runner) Run(ctx context.Context)|
|`timerCh`|const|priv|529||
|`RunOnce`|method|pub|603-618|func (r *Runner) RunOnce(ctx context.Context)|
|`runModule`|method|priv|622-662|func (r *Runner) runModule(ctx context.Context, mod Modul...|
|`runMultiModule`|method|priv|666-713|func (r *Runner) runMultiModule(ctx context.Context, mod ...|
|`publishSample`|method|priv|717-731|func (r *Runner) publishSample(sampleCopy Sample, logger ...|
|`probeMultiIsolated`|method|priv|735-779|func (r *Runner) probeMultiIsolated(ctx context.Context, ...|
|`aggregateSamples`|fn|priv|783-835|func aggregateSamples(modName string, samples []Sample, n...|
|`failedKeys`|const|priv|796||
|`firstErr`|const|priv|797||
|`totalMs`|const|priv|798||
|`probeModuleIsolated`|method|priv|839-881|func (r *Runner) probeModuleIsolated(ctx context.Context,...|
|`Snapshot`|method|pub|888-948|func (r *Runner) Snapshot() Snapshot|
|`updated`|const|priv|935||
|`moduleInterval`|fn|priv|952-959|func moduleInterval(mod Module, cfg Config) time.Duration|
|`probeTimeoutForModule`|fn|priv|963-970|func probeTimeoutForModule(mod Module, cfg Config) time.D...|
|`durationToSeconds`|fn|priv|974-980|func durationToSeconds(d time.Duration) int|
|`ensureStatusLocked`|method|priv|983-990|func (r *Runner) ensureStatusLocked(name string) *ModuleS...|
|`maxInt64`|fn|priv|993-998|func maxInt64(a, b int64) int64|


---

# network.go | Go | 501L | 21 symbols | 1 imports | 71 comments
> Path: `src/monitoring/network.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-38)

### struct `type NetworkCheck struct` (L30-38)
- @brief Configure a single interface or IPv4 routing check for NetworkModule.
- @details Type must be "interface" (Interface required, optional ExpectedIP) or "route" (Destination and ExpectedDev required).
- @satisfies PRJ-022 CTN-025 DES-157 REQ-143 REQ-145

### struct `type InterfaceInfo struct` (L43-47)
- @brief Decouple NetworkModule from host OS interfaces for deterministic unit tests.
- @satisfies DES-157 REQ-145

- type `type InterfaceProvider func() ([]InterfaceInfo, error)` (L52)
- @brief Abstract net.Interfaces() for deterministic unit testing.
- @satisfies DES-157 REQ-145
### struct `type NetworkModuleOptions struct` (L57-62)
- @brief Configure injectable procfs root, interface provider, initial checks, and optional clock hook.
- @satisfies DES-157 REQ-145

### struct `type procRouteEntry struct` `priv` (L64-70)

### struct `type NetworkModule struct` (L76-83)
- @brief Implement the pluggable multi-target network monitoring module without root privileges or subprocesses.
- @details Uses net.Interfaces and longest-prefix-match lookup over /proc/net/route using Go stdlib only.
- @satisfies PRJ-022 CTN-025 CTN-019 DES-149 DES-157 REQ-142 REQ-145

### fn `func NewNetworkModule(opts NetworkModuleOptions) *NetworkModule` (L91-111)
- @brief Create a pluggable network monitoring module instance.
- @details Defaults ProcRoot to "/proc", InterfaceProvider to DefaultInterfaceProvider, and Now to time.Now().UTC().
- @param opts NetworkModuleOptions carrying ProcRoot, InterfaceProvider, Checks, and optional Now clock.
- @return Initialized NetworkModule pointer.
- @satisfies PRJ-022 DES-157 REQ-145

### fn `func DefaultInterfaceProvider() ([]InterfaceInfo, error)` (L118-147)
- @brief Collect current network interface operational states and IP strings from the OS.
- @details Complexity: O(I + A) over interfaces and addresses. Side effects: none.
- @return Slice of InterfaceInfo or OS enumeration error.
- @satisfies CTN-025 DES-157 REQ-145

### method `func (m *NetworkModule) Name() string` (L154-156)
- @brief Return the canonical network module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-157

### method `func (m *NetworkModule) Enabled(cfg Config) bool` (L164-166)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:network-enabled is yes.
- @satisfies DES-157 REQ-142

### method `func (m *NetworkModule) Interval(cfg Config) time.Duration` (L174-179)
- @brief Implement ScheduledModule to supply the network polling interval.
- @details Falls back to 30s when cfg.NetworkInterval is non-positive. Complexity: O(1).
- @param cfg Active monitoring Config.
- @return Positive polling interval duration.
- @satisfies DES-138 REQ-142

### method `func (m *NetworkModule) UpdateChecks(spec ChecksSpec)` (L186-191)
- @brief Update configured network checks under mutex.
- @details Complexity: O(N). Side effects: replaces check slice.
- @param spec Validated ChecksSpec containing updated Network targets.
- @satisfies DES-157 DES-160 REQ-140

### method `func (m *NetworkModule) Probe(ctx context.Context) Sample` (L198-201)
- @brief Execute all configured network checks and return an aggregate summary Sample.
- @param ctx Bounded probe context.
- @return Synthesized aggregate Sample.
- @satisfies DES-149 DES-157 REQ-135 REQ-145

### method `func (m *NetworkModule) ProbeAll(ctx context.Context) []Sample` (L209-311)
- @brief Probe configured network interfaces and longest-prefix-match IPv4 egress routes.
- @details Emits key "network:<name>" per rule without invoking external ip binaries.
- @param ctx Bounded probe context.
- @return Slice of per-rule Sample results in configuration order.
- @satisfies PRJ-022 CTN-025 DES-149 DES-157 REQ-135 REQ-145

### fn `func evaluateInterfaceCheck(chk NetworkCheck, ifaceMap map[string]InterfaceInfo, now time.Time, elapsed int64) Sample` `priv` (L315-368)
- @brief Evaluate one interface operational state and optional IP address check.
- @satisfies DES-157 REQ-145

### fn `func evaluateRouteCheck(chk NetworkCheck, routes []procRouteEntry, now time.Time, elapsed int64) Sample` `priv` (L372-438)
- @brief Evaluate one IPv4 longest-prefix-match egress route check against /proc/net/route entries.
- @satisfies DES-157 REQ-145

### fn `func readProcRoutes(procRoot string) ([]procRouteEntry, error)` `priv` (L442-483)
- @brief Read active IPv4 routes from Linux /proc/net/route.
- @satisfies DES-157 REQ-145

- const `var routes []procRouteEntry` `priv` (L449)
### fn `func parseProcRouteIPv4(rawHex string) (uint32, bool)` `priv` (L487-496)
- @brief Decode little-endian hex IPv4 word from /proc/net/route into canonical big-endian uint32.
- @satisfies DES-157

### fn `func ipv4ToUint32(ip net.IP) uint32` `priv` (L499-501)
- @brief Convert a 4-byte IPv4 address into a big-endian uint32 for CIDR mask comparison.

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-38||
|`NetworkCheck`|struct|pub|30-38|type NetworkCheck struct|
|`InterfaceInfo`|struct|pub|43-47|type InterfaceInfo struct|
|`InterfaceProvider`|type|pub|52||
|`NetworkModuleOptions`|struct|pub|57-62|type NetworkModuleOptions struct|
|`procRouteEntry`|struct|priv|64-70|type procRouteEntry struct|
|`NetworkModule`|struct|pub|76-83|type NetworkModule struct|
|`NewNetworkModule`|fn|pub|91-111|func NewNetworkModule(opts NetworkModuleOptions) *Network...|
|`DefaultInterfaceProvider`|fn|pub|118-147|func DefaultInterfaceProvider() ([]InterfaceInfo, error)|
|`Name`|method|pub|154-156|func (m *NetworkModule) Name() string|
|`Enabled`|method|pub|164-166|func (m *NetworkModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|174-179|func (m *NetworkModule) Interval(cfg Config) time.Duration|
|`UpdateChecks`|method|pub|186-191|func (m *NetworkModule) UpdateChecks(spec ChecksSpec)|
|`Probe`|method|pub|198-201|func (m *NetworkModule) Probe(ctx context.Context) Sample|
|`ProbeAll`|method|pub|209-311|func (m *NetworkModule) ProbeAll(ctx context.Context) []S...|
|`evaluateInterfaceCheck`|fn|priv|315-368|func evaluateInterfaceCheck(chk NetworkCheck, ifaceMap ma...|
|`evaluateRouteCheck`|fn|priv|372-438|func evaluateRouteCheck(chk NetworkCheck, routes []procRo...|
|`readProcRoutes`|fn|priv|442-483|func readProcRoutes(procRoot string) ([]procRouteEntry, e...|
|`routes`|const|priv|449||
|`parseProcRouteIPv4`|fn|priv|487-496|func parseProcRouteIPv4(rawHex string) (uint32, bool)|
|`ipv4ToUint32`|fn|priv|499-501|func ipv4ToUint32(ip net.IP) uint32|


---

# ntp.go | Go | 282L | 20 symbols | 1 imports | 62 comments
> Path: `src/monitoring/ntp.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-30)

### struct `type NTPCheck struct` (L27-30)
- @brief Configure kernel clock synchronization bounds for NTPModule.
- @details MaxOffsetMs defaults to 500 ms when omitted or zero.
- @satisfies PRJ-023 CTN-026 DES-161 REQ-149 REQ-150

### struct `type NTPClockStatus struct` (L35-39)
- @brief Decouple NTPModule from syscall.Adjtimex for deterministic unit tests.
- @satisfies DES-161 REQ-150

- type `type NTPStatusFunc func() (NTPClockStatus, error)` (L44)
- @brief Abstract read-only syscall.Adjtimex for deterministic NTP monitoring tests.
- @satisfies DES-161 REQ-150
### struct `type NTPModuleOptions struct` (L49-53)
- @brief Configure injectable adjtimex provider, optional initial NTPCheck, and clock hook.
- @satisfies DES-161 REQ-150

### struct `type NTPModule struct` (L59-65)
- @brief Implement the pluggable ntp clock-synchronization monitoring module.
- @details Verifies STA_UNSYNC is clear and estimated offset stays within MaxOffsetMs using Go stdlib only.
- @satisfies PRJ-023 CTN-026 CTN-019 DES-149 DES-161 REQ-148 REQ-150

### fn `func NewNTPModule(opts NTPModuleOptions) *NTPModule` (L73-92)
- @brief Create a pluggable ntp monitoring module instance.
- @details Defaults Status to DefaultNTPStatus and Now to time.Now().UTC(). Complexity: O(1).
- @param opts NTPModuleOptions carrying Status, optional Check, and Now clock.
- @return Initialized NTPModule pointer.
- @satisfies PRJ-023 DES-161 REQ-150

- const `var cp *NTPCheck` `priv` (L82)
### fn `func DefaultNTPStatus() (NTPClockStatus, error)` (L99-119)
- @brief Read kernel NTP sync status, offset, and maximum error without elevated privileges.
- @details Complexity: O(1). Side effects: none (read-only adjtimex call).
- @return NTPClockStatus metrics or OS syscall error.
- @satisfies CTN-026 DES-161 REQ-150

- const `var tx syscall.Timex` `priv` (L100)
- const `var offsetMs float64` `priv` (L107)
### method `func (m *NTPModule) Name() string` (L126-128)
- @brief Return the canonical ntp module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-161

### method `func (m *NTPModule) Enabled(cfg Config) bool` (L136-138)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:ntp-enabled is yes.
- @satisfies DES-161 REQ-148

### method `func (m *NTPModule) Interval(cfg Config) time.Duration` (L146-151)
- @brief Implement ScheduledModule to supply the ntp polling interval.
- @details Falls back to 60s when cfg.NTPInterval is non-positive. Complexity: O(1).
- @param cfg Active monitoring Config.
- @return Positive polling interval duration.
- @satisfies DES-138 REQ-148

### method `func (m *NTPModule) UpdateChecks(spec ChecksSpec)` (L158-167)
- @brief Update configured NTP check under mutex.
- @details Complexity: O(1). Side effects: replaces check pointer.
- @param spec Validated ChecksSpec containing optional NTP target.
- @satisfies DES-161 DES-163 REQ-140

- const `var cp *NTPCheck` `priv` (L159)
### method `func (m *NTPModule) Probe(ctx context.Context) Sample` (L174-177)
- @brief Execute the configured NTP probe and return an aggregate summary Sample.
- @param ctx Bounded probe context.
- @return Synthesized aggregate Sample.
- @satisfies DES-149 DES-161 REQ-135 REQ-150

### method `func (m *NTPModule) ProbeAll(ctx context.Context) []Sample` (L185-282)
- @brief Evaluate kernel clock sync status and offset bounds emitting key "ntp:kernel".
- @details Returns nil when no ntp section is configured in checks.json so unconfigured hosts remain idle.
- @param ctx Bounded probe context.
- @return Single-element slice containing the ntp:kernel Sample, or nil if unconfigured.
- @satisfies PRJ-023 CTN-026 DES-149 DES-161 REQ-135 REQ-150

- const `var chk *NTPCheck` `priv` (L187)
- const `const key = "ntp:kernel"` `priv` (L199)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-30||
|`NTPCheck`|struct|pub|27-30|type NTPCheck struct|
|`NTPClockStatus`|struct|pub|35-39|type NTPClockStatus struct|
|`NTPStatusFunc`|type|pub|44||
|`NTPModuleOptions`|struct|pub|49-53|type NTPModuleOptions struct|
|`NTPModule`|struct|pub|59-65|type NTPModule struct|
|`NewNTPModule`|fn|pub|73-92|func NewNTPModule(opts NTPModuleOptions) *NTPModule|
|`cp`|const|priv|82||
|`DefaultNTPStatus`|fn|pub|99-119|func DefaultNTPStatus() (NTPClockStatus, error)|
|`tx`|const|priv|100||
|`offsetMs`|const|priv|107||
|`Name`|method|pub|126-128|func (m *NTPModule) Name() string|
|`Enabled`|method|pub|136-138|func (m *NTPModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|146-151|func (m *NTPModule) Interval(cfg Config) time.Duration|
|`UpdateChecks`|method|pub|158-167|func (m *NTPModule) UpdateChecks(spec ChecksSpec)|
|`cp`|const|priv|159||
|`Probe`|method|pub|174-177|func (m *NTPModule) Probe(ctx context.Context) Sample|
|`ProbeAll`|method|pub|185-282|func (m *NTPModule) ProbeAll(ctx context.Context) []Sample|
|`chk`|const|priv|187||
|`key`|const|priv|199||


---

# resources.go | Go | 240L | 13 symbols | 1 imports | 59 comments
> Path: `src/monitoring/resources.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-29)

### struct `type MetricPoint struct` (L26-29)
- @brief Carry a Unix-second UTC timestamp and finite metric measurement.
- @details Pure-stdlib representation returned by HistoryStore and Runner.History without importing src/storage.
- @satisfies DES-137 REQ-109 REQ-110

### iface `type HistoryStore interface` (L35-38)
- @brief Decouple src/monitoring from concrete database packages via a pure-stdlib interface.
- @details Implementations must be safe for concurrent writes from THR:main#monitoring and reads from service/REST consumers.
- @satisfies DES-137 DES-139 REQ-109 REQ-110

### struct `type ResourceReading struct` (L44-55)
- @brief Carry sampled host CPU, memory, and swap percentages and byte totals.
- @details Produced by an injected ResourceSampler backed by a dedicated sysinfo.Collector in production.
- @satisfies DES-137 REQ-108

- type `type ResourceSampler func(ctx context.Context) (ResourceReading, error)` (L61)
- @brief Sample current CPU, memory, and swap utilization bounded by ctx.
- @details Production supervisor wiring injects a dedicated sysinfo.Collector isolated from REST polling.
- @satisfies DES-137 DES-139 REQ-108
### struct `type ResourcesModuleOptions struct` (L67-71)
- @brief Configure the resource sampler, history store sink, and optional clock hook.
- @details Optional Now callback enables deterministic timestamp verification in unit tests.
- @satisfies DES-137 REQ-108 REQ-109

### struct `type ResourcesModule struct` (L77-81)
- @brief Implement the pluggable CPU, memory, and swap monitoring module.
- @details Implements Module and ScheduledModule using Go stdlib only; clamps percentages to [0, 100] with two-decimal precision, stores all three series atomically under one UTC timestamp, and suppresses alerting dispatch.
- @satisfies PRJ-017 CTN-018 CTN-019 DES-137 DES-138 REQ-107 REQ-108 REQ-109 REQ-110 REQ-111

### fn `func NewResourcesModule(opts ResourcesModuleOptions) *ResourcesModule` (L89-99)
- @brief Create a pluggable CPU, memory, and swap monitoring module instance.
- @details Defaults Now to time.Now().UTC() when unset. Complexity: O(1). Side effects: none.
- @param opts ResourcesModuleOptions carrying Sampler, History store, and optional Now clock.
- @return Initialized ResourcesModule pointer.
- @satisfies PRJ-017 DES-137 REQ-108 REQ-109

### method `func (m *ResourcesModule) Name() string` (L106-108)
- @brief Return the canonical resources module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-137

### method `func (m *ResourcesModule) Enabled(cfg Config) bool` (L116-118)
- @brief Evaluate resources module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:resources-enabled is yes.
- @satisfies DES-137 REQ-107 REQ-111

### method `func (m *ResourcesModule) Interval(cfg Config) time.Duration` (L126-131)
- @brief Implement ScheduledModule to supply the resources sampling interval.
- @details Falls back to 10s when cfg.ResourcesInterval is non-positive. Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return Positive sampling interval duration.
- @satisfies DES-138 REQ-107 REQ-111

### method `func (m *ResourcesModule) Probe(ctx context.Context) Sample` (L139-229)
- @brief Execute one CPU, memory, and swap probe cycle and persist valid measurements.
- @details Honors ctx cancellation, rejects NaN/Inf values, clamps percentages to [0, 100] rounded to two decimals, writes cpu.usage_percent, memory.used_percent, and swap.used_percent via HistoryStore.RecordBatch under one UTC timestamp, and sets SkipAlerting=true. On failure, records an error Sample without writing invalid metrics.
- @param ctx Bounded probe context.
- @return Telemetry Sample carrying latest CPU/memory/swap metrics or a sanitized probe error.
- @satisfies PRJ-017 DES-137 DES-139 REQ-108 REQ-109 REQ-110 REQ-111

### fn `func clampPercent2(v float64) float64` `priv` (L233-240)
- @brief Clamp a finite percentage to [0, 100] and round to two decimal places.
- @satisfies REQ-108

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-29||
|`MetricPoint`|struct|pub|26-29|type MetricPoint struct|
|`HistoryStore`|iface|pub|35-38|type HistoryStore interface|
|`ResourceReading`|struct|pub|44-55|type ResourceReading struct|
|`ResourceSampler`|type|pub|61||
|`ResourcesModuleOptions`|struct|pub|67-71|type ResourcesModuleOptions struct|
|`ResourcesModule`|struct|pub|77-81|type ResourcesModule struct|
|`NewResourcesModule`|fn|pub|89-99|func NewResourcesModule(opts ResourcesModuleOptions) *Res...|
|`Name`|method|pub|106-108|func (m *ResourcesModule) Name() string|
|`Enabled`|method|pub|116-118|func (m *ResourcesModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|126-131|func (m *ResourcesModule) Interval(cfg Config) time.Duration|
|`Probe`|method|pub|139-229|func (m *ResourcesModule) Probe(ctx context.Context) Sample|
|`clampPercent2`|fn|priv|233-240|func clampPercent2(v float64) float64|


---

# sockets.go | Go | 447L | 20 symbols | 1 imports | 61 comments
> Path: `src/monitoring/sockets.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-35)

### struct `type SocketCheck struct` (L27-35)
- @brief Configure a single TCP/UDP listening socket rule for SocketsModule.
- @details When Forbidden is true, any listener on Port for Proto fails the check; otherwise a matching listener is required and LoopbackOnly rejects non-loopback binds on the same port.
- @satisfies PRJ-022 CTN-025 DES-156 REQ-143 REQ-144

### struct `type SocketsModuleOptions struct` (L40-44)
- @brief Configure injectable procfs root, initial socket checks, and optional clock hook.
- @satisfies DES-156 REQ-144

### struct `type procListener struct` `priv` (L46-50)

### struct `type SocketsModule struct` (L56-62)
- @brief Implement the pluggable multi-target sockets monitoring module without root privileges or subprocesses.
- @details Reads world-readable procfs tables using Go stdlib only and supports loopback-only invariants and forbidden port rules.
- @satisfies PRJ-022 CTN-025 CTN-019 DES-149 DES-156 REQ-142 REQ-144

### fn `func NewSocketsModule(opts SocketsModuleOptions) *SocketsModule` (L70-85)
- @brief Create a pluggable sockets monitoring module instance.
- @details Defaults ProcRoot to "/proc" and Now to time.Now().UTC(). Complexity: O(N) over initial checks.
- @param opts SocketsModuleOptions carrying ProcRoot, Checks, and optional Now clock.
- @return Initialized SocketsModule pointer.
- @satisfies PRJ-022 DES-156 REQ-144

### method `func (m *SocketsModule) Name() string` (L92-94)
- @brief Return the canonical sockets module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-156

### method `func (m *SocketsModule) Enabled(cfg Config) bool` (L102-104)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:sockets-enabled is yes.
- @satisfies DES-156 REQ-142

### method `func (m *SocketsModule) Interval(cfg Config) time.Duration` (L112-117)
- @brief Implement ScheduledModule to supply the sockets polling interval.
- @details Falls back to 30s when cfg.SocketsInterval is non-positive. Complexity: O(1).
- @param cfg Active monitoring Config.
- @return Positive polling interval duration.
- @satisfies DES-138 REQ-142

### method `func (m *SocketsModule) UpdateChecks(spec ChecksSpec)` (L124-129)
- @brief Update configured socket checks under mutex.
- @details Complexity: O(N). Side effects: replaces check slice.
- @param spec Validated ChecksSpec containing updated Sockets targets.
- @satisfies DES-156 DES-160 REQ-140

### method `func (m *SocketsModule) Probe(ctx context.Context) Sample` (L136-139)
- @brief Execute all configured socket checks and return an aggregate summary Sample.
- @param ctx Bounded probe context.
- @return Synthesized aggregate Sample.
- @satisfies DES-149 DES-156 REQ-135 REQ-144

### method `func (m *SocketsModule) ProbeAll(ctx context.Context) []Sample` (L147-198)
- @brief Evaluate every configured required/loopback-only/forbidden socket rule against procfs tables.
- @details Emits one Sample per rule (key "sockets:<name>"). Complexity: O(L + R) over L listeners and R rules.
- @param ctx Bounded probe context.
- @return Slice of per-rule Sample results in configuration order.
- @satisfies PRJ-022 CTN-025 DES-149 DES-156 REQ-135 REQ-144

### fn `func evaluateSocketCheck(chk SocketCheck, listeners []procListener, now time.Time, elapsed int64) Sample` `priv` (L202-317)
- @brief Evaluate one socket check rule against parsed procfs listeners.
- @satisfies DES-156 REQ-144

- const `var matched []procListener` `priv` (L204)
- const `var nonLoopback []procListener` `priv` (L258)
### fn `func readProcListeners(procRoot string) ([]procListener, error)` `priv` (L321-361)
- @brief Read listening TCP and bound UDP sockets from procfs tables.
- @satisfies DES-156 REQ-144

### fn `func parseProcNetTable(path, proto, wantState string, ipv6 bool) ([]procListener, error)` `priv` (L365-397)
- @brief Parse one Linux /proc/net/{tcp,tcp6,udp,udp6} table returning entries matching wantState.
- @satisfies DES-156 REQ-144

- const `var out []procListener` `priv` (L372)
### fn `func parseProcHexAddr(token string, ipv6 bool) (net.IP, int, bool)` `priv` (L401-438)
- @brief Decode Linux procfs hex local_address:port token into net.IP and port.
- @satisfies DES-156

### fn `func formatListenerAddrs(listeners []procListener) string` `priv` (L441-447)
- @brief Format listener IP:port summaries cleanly.

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-35||
|`SocketCheck`|struct|pub|27-35|type SocketCheck struct|
|`SocketsModuleOptions`|struct|pub|40-44|type SocketsModuleOptions struct|
|`procListener`|struct|priv|46-50|type procListener struct|
|`SocketsModule`|struct|pub|56-62|type SocketsModule struct|
|`NewSocketsModule`|fn|pub|70-85|func NewSocketsModule(opts SocketsModuleOptions) *Sockets...|
|`Name`|method|pub|92-94|func (m *SocketsModule) Name() string|
|`Enabled`|method|pub|102-104|func (m *SocketsModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|112-117|func (m *SocketsModule) Interval(cfg Config) time.Duration|
|`UpdateChecks`|method|pub|124-129|func (m *SocketsModule) UpdateChecks(spec ChecksSpec)|
|`Probe`|method|pub|136-139|func (m *SocketsModule) Probe(ctx context.Context) Sample|
|`ProbeAll`|method|pub|147-198|func (m *SocketsModule) ProbeAll(ctx context.Context) []S...|
|`evaluateSocketCheck`|fn|priv|202-317|func evaluateSocketCheck(chk SocketCheck, listeners []pro...|
|`matched`|const|priv|204||
|`nonLoopback`|const|priv|258||
|`readProcListeners`|fn|priv|321-361|func readProcListeners(procRoot string) ([]procListener, ...|
|`parseProcNetTable`|fn|priv|365-397|func parseProcNetTable(path, proto, wantState string, ipv...|
|`out`|const|priv|372||
|`parseProcHexAddr`|fn|priv|401-438|func parseProcHexAddr(token string, ipv6 bool) (net.IP, i...|
|`formatListenerAddrs`|fn|priv|441-447|func formatListenerAddrs(listeners []procListener) string|


---

# sysctl.go | Go | 302L | 17 symbols | 1 imports | 55 comments
> Path: `src/monitoring/sysctl.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-29)

### struct `type SysctlCheck struct` (L24-29)
- @brief Configure a single exact or single-segment wildcard sysctl check for SysctlModule.
- @details Key uses dot notation (e.g., "net.ipv4.ip_forward" or "net.ipv4.conf.*.rp_filter"); path traversal is forbidden.
- @satisfies PRJ-022 CTN-025 DES-158 REQ-143 REQ-146

### struct `type SysctlModuleOptions struct` (L34-38)
- @brief Configure injectable procfs root, initial sysctl checks, and optional clock hook.
- @satisfies DES-158 REQ-146

### struct `type SysctlModule struct` (L44-50)
- @brief Implement the pluggable multi-target sysctl monitoring module without root privileges or subprocesses.
- @details Supports exact keys and single-segment '*' wildcards (such as net.ipv4.conf.*.accept_redirects) using Go stdlib only.
- @satisfies PRJ-022 CTN-025 CTN-019 DES-149 DES-158 REQ-142 REQ-146

### fn `func NewSysctlModule(opts SysctlModuleOptions) *SysctlModule` (L58-73)
- @brief Create a pluggable sysctl monitoring module instance.
- @details Defaults ProcRoot to "/proc" and Now to time.Now().UTC(). Complexity: O(N) over initial checks.
- @param opts SysctlModuleOptions carrying ProcRoot, Checks, and optional Now clock.
- @return Initialized SysctlModule pointer.
- @satisfies PRJ-022 DES-158 REQ-146

### method `func (m *SysctlModule) Name() string` (L80-82)
- @brief Return the canonical sysctl module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-158

### method `func (m *SysctlModule) Enabled(cfg Config) bool` (L90-92)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:sysctl-enabled is yes.
- @satisfies DES-158 REQ-142

### method `func (m *SysctlModule) Interval(cfg Config) time.Duration` (L100-105)
- @brief Implement ScheduledModule to supply the sysctl polling interval.
- @details Falls back to 60s when cfg.SysctlInterval is non-positive. Complexity: O(1).
- @param cfg Active monitoring Config.
- @return Positive polling interval duration.
- @satisfies DES-138 REQ-142

### method `func (m *SysctlModule) UpdateChecks(spec ChecksSpec)` (L112-117)
- @brief Update configured sysctl checks under mutex.
- @details Complexity: O(N). Side effects: replaces check slice.
- @param spec Validated ChecksSpec containing updated Sysctl targets.
- @satisfies DES-158 DES-160 REQ-140

### method `func (m *SysctlModule) Probe(ctx context.Context) Sample` (L124-127)
- @brief Execute all configured sysctl checks and return an aggregate summary Sample.
- @param ctx Bounded probe context.
- @return Synthesized aggregate Sample.
- @satisfies DES-149 DES-158 REQ-135 REQ-146

### method `func (m *SysctlModule) ProbeAll(ctx context.Context) []Sample` (L135-149)
- @brief Evaluate exact and single-segment wildcard sysctl assertions under procRoot/sys.
- @details Emits key "sysctl:<name>" per rule. Complexity: O(R * M) over rules and matched wildcard entries.
- @param ctx Bounded probe context.
- @return Slice of per-rule Sample results in configuration order.
- @satisfies PRJ-022 CTN-025 DES-149 DES-158 REQ-135 REQ-146

### method `func (m *SysctlModule) probeOne(ctx context.Context, chk SysctlCheck) Sample` `priv` (L153-256)
- @brief Evaluate one exact or single-segment wildcard sysctl rule.
- @satisfies DES-158 REQ-146

- const `var mismatches []string` `priv` (L203)
- const `var readErrors []string` `priv` (L204)
### struct `type sysctlEntry struct` `priv` (L258-261)

### fn `func resolveSysctlPaths(procRoot, key string) ([]sysctlEntry, error)` `priv` (L265-302)
- @brief Resolve a validated dot-separated sysctl key (with at most one '*' segment) to /proc/sys paths.
- @satisfies DES-158 REQ-146

- const `var matched []sysctlEntry` `priv` (L289)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-29||
|`SysctlCheck`|struct|pub|24-29|type SysctlCheck struct|
|`SysctlModuleOptions`|struct|pub|34-38|type SysctlModuleOptions struct|
|`SysctlModule`|struct|pub|44-50|type SysctlModule struct|
|`NewSysctlModule`|fn|pub|58-73|func NewSysctlModule(opts SysctlModuleOptions) *SysctlModule|
|`Name`|method|pub|80-82|func (m *SysctlModule) Name() string|
|`Enabled`|method|pub|90-92|func (m *SysctlModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|100-105|func (m *SysctlModule) Interval(cfg Config) time.Duration|
|`UpdateChecks`|method|pub|112-117|func (m *SysctlModule) UpdateChecks(spec ChecksSpec)|
|`Probe`|method|pub|124-127|func (m *SysctlModule) Probe(ctx context.Context) Sample|
|`ProbeAll`|method|pub|135-149|func (m *SysctlModule) ProbeAll(ctx context.Context) []Sa...|
|`probeOne`|method|priv|153-256|func (m *SysctlModule) probeOne(ctx context.Context, chk ...|
|`mismatches`|const|priv|203||
|`readErrors`|const|priv|204||
|`sysctlEntry`|struct|priv|258-261|type sysctlEntry struct|
|`resolveSysctlPaths`|fn|priv|265-302|func resolveSysctlPaths(procRoot, key string) ([]sysctlEn...|
|`matched`|const|priv|289||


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

# systemd_units.go | Go | 234L | 11 symbols | 1 imports | 50 comments
> Path: `src/monitoring/systemd_units.go`

## Imports
```
import (
```

## Definitions

### mod `package monitoring` `priv` (L1-29)

### struct `type SystemdUnitsModule struct` (L23-29)
- @brief Implement the pluggable multi-target systemd_units monitoring module.
- @details Implements Module, ScheduledModule, MultiProbeModule, and ConfigurableModule using Go stdlib only and an injectable CommandRunner.
- @satisfies PRJ-021 CTN-024 CTN-019 DES-149 DES-151 REQ-133 REQ-136 REQ-140

### struct `type SystemdUnitsModuleOptions struct` (L34-38)
- @brief Configure injectable command runner, initial unit checks, and optional clock hook.
- @satisfies DES-151 REQ-136

### fn `func NewSystemdUnitsModule(opts SystemdUnitsModuleOptions) *SystemdUnitsModule` (L46-62)
- @brief Create a pluggable systemd_units monitoring module instance.
- @details Defaults Runner to DefaultCommandRunner and Now to time.Now().UTC(). Complexity: O(N) over initial checks.
- @param opts SystemdUnitsModuleOptions carrying Runner, Checks, and optional Now clock.
- @return Initialized SystemdUnitsModule pointer.
- @satisfies PRJ-021 DES-151 REQ-136

### method `func (m *SystemdUnitsModule) Name() string` (L69-71)
- @brief Return the canonical systemd_units module identifier.
- @details Complexity: O(1). Side effects: none.
- @return Canonical module name string.
- @satisfies DES-151

### method `func (m *SystemdUnitsModule) Enabled(cfg Config) bool` (L79-81)
- @brief Evaluate module enablement from monitoring configuration.
- @details Complexity: O(1). Side effects: none.
- @param cfg Active monitoring Config.
- @return True when monitoring:systemd-units-enabled is yes.
- @satisfies DES-151 REQ-133

### method `func (m *SystemdUnitsModule) Interval(cfg Config) time.Duration` (L89-94)
- @brief Implement ScheduledModule to supply the systemd_units polling interval.
- @details Falls back to 15s when cfg.SystemdUnitsInterval is non-positive. Complexity: O(1).
- @param cfg Active monitoring Config.
- @return Positive polling interval duration.
- @satisfies DES-138 REQ-133

### method `func (m *SystemdUnitsModule) UpdateChecks(spec ChecksSpec)` (L101-107)
- @brief Update configured systemd unit targets under mutex.
- @details Complexity: O(N). Side effects: replaces unit check slice.
- @param spec Validated ChecksSpec containing updated SystemdUnits targets.
- @satisfies DES-151 REQ-140

### method `func (m *SystemdUnitsModule) Probe(ctx context.Context) Sample` (L115-118)
- @brief Execute all configured unit probes and return an aggregate summary Sample.
- @details Prefer Runner executing MultiProbeModule.ProbeAll for per-unit samples.
- @param ctx Bounded probe context.
- @return Synthesized aggregate Sample.
- @satisfies DES-149 DES-151 REQ-135 REQ-136

### method `func (m *SystemdUnitsModule) ProbeAll(ctx context.Context) []Sample` (L126-141)
- @brief Execute `systemctl is-active <unit>` for each configured target without elevated privileges.
- @details Emits key "systemd_units:<unit>", healthy iff trimmed lowercase stdout equals expected_state (default "active").
- @param ctx Bounded probe context.
- @return Slice of per-unit Sample results in configuration order.
- @satisfies PRJ-021 CTN-024 DES-149 DES-151 REQ-135 REQ-136

### method `func (m *SystemdUnitsModule) probeOne(ctx context.Context, chk SystemdUnitCheck) Sample` `priv` (L145-234)
- @brief Probe a single systemd unit with bounded sub-timeout.
- @satisfies DES-151 REQ-136

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`monitoring`|mod|priv|1-29||
|`SystemdUnitsModule`|struct|pub|23-29|type SystemdUnitsModule struct|
|`SystemdUnitsModuleOptions`|struct|pub|34-38|type SystemdUnitsModuleOptions struct|
|`NewSystemdUnitsModule`|fn|pub|46-62|func NewSystemdUnitsModule(opts SystemdUnitsModuleOptions...|
|`Name`|method|pub|69-71|func (m *SystemdUnitsModule) Name() string|
|`Enabled`|method|pub|79-81|func (m *SystemdUnitsModule) Enabled(cfg Config) bool|
|`Interval`|method|pub|89-94|func (m *SystemdUnitsModule) Interval(cfg Config) time.Du...|
|`UpdateChecks`|method|pub|101-107|func (m *SystemdUnitsModule) UpdateChecks(spec ChecksSpec)|
|`Probe`|method|pub|115-118|func (m *SystemdUnitsModule) Probe(ctx context.Context) S...|
|`ProbeAll`|method|pub|126-141|func (m *SystemdUnitsModule) ProbeAll(ctx context.Context...|
|`probeOne`|method|priv|145-234|func (m *SystemdUnitsModule) probeOne(ctx context.Context...|


---

# config.go | Go | 244L | 10 symbols | 1 imports | 59 comments
> Path: `src/service/config.go`

## Imports
```
import (
```

## Definitions

### mod `package service` `priv` (L2-35)

### struct `type Config struct` (L22-35)
- @brief Carry validated service, shared TCP entry-point, REST CORS, monitoring, alerting, database, and auto-update runtime settings.
- @details Constructed by the CLI configuration loader and reloaded on SIGHUP and SIGUSR1.
- @satisfies DES-105 DES-119 DES-124 DES-133 DES-145 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 REQ-074 REQ-075 REQ-076 REQ-077 REQ-099 REQ-100 REQ-107 REQ-123

### fn `func DefaultConfig(home, xdgRuntimeDir string) Config` (L44-65)
- @brief Construct default service settings.
- @details Binds the single shared TCP/IP entry-point listener to 127.0.0.1:8080 with 15s shutdown timeout and canonical monitoring/alerting/database defaults.
- @param home User home directory for fallback PID, Web Push state, and database path resolution.
- @param xdgRuntimeDir Optional XDG_RUNTIME_DIR environment value.
- @return Default Config instance.
- @satisfies CTN-017 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 REQ-074 REQ-075 REQ-076 REQ-077 REQ-089 REQ-090 REQ-099 REQ-100 REQ-123

### fn `func ResolveChecksFile(configured, home string) string` (L74-79)
- @brief Resolve the effective declarative monitoring checks file path.
- @details Complexity: O(1). Side effects: none.
- @param configured Explicit monitoring:checks-file value from configuration (may be empty).
- @param home User home directory path.
- @return Resolved declarative checks file path.
- @satisfies REQ-134

### fn `func ResolveDatabaseFile(configured, home string) string` (L88-93)
- @brief Resolve the effective monitoring database file path.
- @details Complexity: O(1). Side effects: none.
- @param configured Explicit database:path value from configuration (may be empty).
- @param home User home directory path.
- @return Resolved monitoring database file path.
- @satisfies REQ-100

### fn `func ResolveWebPushStateFile(configured, home string) string` (L102-107)
- @brief Resolve the effective Web Push VAPID and subscription state file path.
- @details Complexity: O(1). Side effects: none.
- @param configured Explicit web-push-state-file value from configuration (may be empty).
- @param home User home directory path.
- @return Resolved Web Push state file path.
- @satisfies REQ-090

### fn `func ResolvePIDFile(configured, home, xdgRuntimeDir string) string` (L117-125)
- @brief Resolve the effective PID file path.
- @details Complexity: O(1). Side effects: none.
- @param configured Explicit pid-file value from configuration (may be empty).
- @param home User home directory path.
- @param xdgRuntimeDir Value of XDG_RUNTIME_DIR (may be empty).
- @return Resolved absolute or configured PID file path.
- @satisfies REQ-058

### fn `func ResolveCORSOrigin(configured, listenHost string, listenPort int) string` (L135-140)
- @brief Resolve the effective CORS Access-Control-Allow-Origin value.
- @details Complexity: O(1). Side effects: none.
- @param configured Explicit cors-origin value from configuration (may be empty).
- @param listenHost Shared TCP/IP entry-point listen host.
- @param listenPort Shared TCP/IP entry-point listen port.
- @return Resolved CORS origin string.
- @satisfies REQ-059

### method `func (c Config) ListenAddr() string` (L147-149)
- @brief Format the shared TCP/IP entry-point bind address.
- @details Uses net.JoinHostPort to support IPv4 and IPv6 literals.
- @return Formatted host:port address string.
- @satisfies DES-119 REQ-056

### method `func (c Config) Validate() error` (L156-244)
- @brief Validate runtime service, monitoring, alerting, and database configuration invariants.
- @details Checks PID file, listen host presence, port range (0..65535), shutdown timeout bounds, syslog facility, and monitoring/alerting/database bounds.
- @return Nil if valid, or a descriptive validation error.
- @satisfies DES-119 DES-124 DES-133 DES-145 DES-166 REQ-054 REQ-055 REQ-056 REQ-057 REQ-074 REQ-075 REQ-076 REQ-077 REQ-099 REQ-107 REQ-123 REQ-152

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`service`|mod|priv|2-35||
|`Config`|struct|pub|22-35|type Config struct|
|`DefaultConfig`|fn|pub|44-65|func DefaultConfig(home, xdgRuntimeDir string) Config|
|`ResolveChecksFile`|fn|pub|74-79|func ResolveChecksFile(configured, home string) string|
|`ResolveDatabaseFile`|fn|pub|88-93|func ResolveDatabaseFile(configured, home string) string|
|`ResolveWebPushStateFile`|fn|pub|102-107|func ResolveWebPushStateFile(configured, home string) string|
|`ResolvePIDFile`|fn|pub|117-125|func ResolvePIDFile(configured, home, xdgRuntimeDir strin...|
|`ResolveCORSOrigin`|fn|pub|135-140|func ResolveCORSOrigin(configured, listenHost string, lis...|
|`ListenAddr`|method|pub|147-149|func (c Config) ListenAddr() string|
|`Validate`|method|pub|156-244|func (c Config) Validate() error|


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

# supervisor.go | Go | 1852L | 37 symbols | 1 imports | 139 comments
> Path: `src/service/supervisor.go`

## Imports
```
import (
```

## Definitions

### mod `package service` `priv` (L1-111)
- type `type ConfigLoader func() (Config, error)` (L71)
  - @brief Supply live configuration reloading to the supervisor.
  - @details Injected by the CLI package to avoid circular imports.
  - @satisfies REQ-064 REQ-065

### struct `type Options struct` (L77-111)
- @brief Configure supervisor version, initial config, hooks, monitoring/alerting/auto-update test injectors, and signal injection.
- @details Optional Signals, OnReady, WorkerHooks, CommandRunner, ResourceSampler, PushoverEndpoint, PushoverHTTPClient, Now, ProbeTimeout, MonitoringModules, and AutoUpdate* hooks enable deterministic testing without external network access.
- @satisfies DES-105 DES-112 DES-124 DES-139 DES-145 DES-146 DES-166 CTN-021 REQ-060

### struct `type storageHistoryAdapter struct` `priv` (L113-115)

### method `func (a storageHistoryAdapter) RecordBatch(ts time.Time, metrics map[string]float64)` (L119-124)
- @brief Record a batch of timestamped monitoring metrics into storage.Store.
- @satisfies DES-139 REQ-109

### method `func (a storageHistoryAdapter) Query(series string, from, to time.Time) []monitoring.MetricPoint` (L128-141)
- @brief Query historical points from storage.Store and map them to monitoring.MetricPoint values.
- @satisfies DES-139 REQ-110

### fn `func newProcResourceSampler(procRoot string) monitoring.ResourceSampler` `priv` (L145-168)
- @brief Build a default ResourceSampler backed by a dedicated sysinfo.Collector isolated from REST polling.
- @satisfies DES-139 REQ-108

### struct `type responseTracker struct` `priv` (L170-173)

### method `func (rt *responseTracker) WriteHeader(code int)` (L176-179)
- @brief Record that HTTP response headers have been committed.

### method `func (rt *responseTracker) Write(p []byte) (int, error)` (L182-185)
- @brief Record implicit header commit on first body write.

### struct `type dispatchJob struct` `priv` (L187-192)

### struct `type workerSlot struct` `priv` (L194-199)

### struct `type Supervisor struct` (L205-235)
- @brief Coordinate one shared TCP/IP listener, four supervised goroutines, background database persistence, periodic auto-update, and signal-driven lifecycle transitions.
- @details Thread-safe implementation of web.StatusProvider with mutex-protected worker registry, channel dispatch, active monitoring and alerting workers, background storage sync, background auto-updater, and WaitGroup tracking.
- @satisfies PRJ-010 PRJ-014 PRJ-015 PRJ-016 PRJ-020 CTN-005 CTN-014 CTN-018 CTN-022 CTN-023 DES-105 DES-112 DES-119 DES-124 DES-125 DES-136 DES-146 REQ-060 REQ-061 REQ-064 REQ-065 REQ-066 REQ-067 REQ-087 REQ-102 REQ-104 REQ-105 REQ-106 REQ-129 REQ-131

### fn `func NewSupervisor(opts Options) *Supervisor` (L243-410)
- @brief Construct a new service Supervisor with active HTTP, REST, monitoring, and alerting workers.
- @details Wires SystemctlModule and ResourcesModule (backed by a dedicated sysinfo.Collector and storage.Store history adapter) into monitoring.Runner. Complexity: O(1). Side effects: none until Run is called.
- @param opts Supervisor configuration and optional test hooks.
- @return Initialized Supervisor pointer.
- @satisfies PRJ-017 PRJ-021 PRJ-022 PRJ-023 PRJ-024 DES-105 DES-112 DES-124 DES-125 DES-139 DES-154 DES-160 DES-163 DES-166 REQ-060 REQ-061 REQ-108 REQ-109 REQ-140 REQ-142 REQ-148 REQ-152

### method `func (s *Supervisor) Run() int` (L417-514)
- @brief Execute the supervised service lifecycle until terminated.
- @details Acquires the PID lock, reloads the persisted database, binds one shared TCP listener, launches all four workers plus background database sync, emits lifecycle notifications, handles SIGHUP/SIGUSR1/SIGTERM/SIGINT/SIGUSR2, and cleans up resources.
- @return ExitOK (0) on graceful shutdown, ExitHardRestart (75) on SIGUSR2, or ExitError (1) on startup failure or forced abort.
- @satisfies PRJ-010 PRJ-016 PRJ-019 PRJ-020 DES-110 DES-111 DES-112 DES-119 DES-136 DES-144 DES-146 REQ-060 REQ-061 REQ-062 REQ-063 REQ-064 REQ-065 REQ-066 REQ-067 REQ-102 REQ-104 REQ-105 REQ-106 REQ-118 REQ-129 REQ-130 REQ-131

### method `func (s *Supervisor) AppStatus() web.AppStatusSnapshot` (L521-549)
- @brief Return a thread-safe snapshot of application status.
- @details Complexity: O(1). Side effects: none. Reports the single shared TCP/IP listening address consistently across ListenAddress, HTTPAddress, and RESTAddress.
- @return web.AppStatusSnapshot reflecting live counters and bound listening endpoint.
- @satisfies PRJ-012 DES-119 REQ-069 REQ-071

- const `var lastReload string` `priv` (L530)
### method `func (s *Supervisor) Threads() []web.ThreadSnapshot` (L556-564)
- @brief Return ordered status snapshots for all four supervised workers.
- @details Complexity: O(1) over four workers. Side effects: none.
- @return Slice of four web.ThreadSnapshot entries.
- @satisfies PRJ-012 DES-112 REQ-061 REQ-069

### method `func (s *Supervisor) SystemMetrics() (sysinfo.SystemMetrics, error)` (L571-573)
- @brief Collect host CPU, load, memory, and uptime metrics.
- @details Delegates to sysinfo.Collector.
- @return sysinfo.SystemMetrics snapshot or error.
- @satisfies PRJ-012 DES-106 REQ-070

### method `func (s *Supervisor) MonitoringStatus() monitoring.Snapshot` (L580-582)
- @brief Return a thread-safe snapshot of modular monitoring state and module probe results.
- @details Delegates to monitoring.Runner.Snapshot.
- @return monitoring.Snapshot copy.
- @satisfies PRJ-014 DES-121 DES-126 REQ-088

### method `func (s *Supervisor) AlertingStatus() alerting.Snapshot` (L589-591)
- @brief Return a thread-safe snapshot of alerting hysteresis states and recent delivery events.
- @details Delegates to alerting.Engine.Snapshot; never exposes Pushover or Web Push secrets.
- @return alerting.Snapshot copy.
- @satisfies PRJ-015 CTN-020 DES-122 DES-126 REQ-088

### method `func (s *Supervisor) WebPushConfig() alerting.WebPushConfigSnapshot` (L598-600)
- @brief Return secret-free Web Push configuration and subscriber count.
- @details Delegates to alerting.Engine.WebPushConfig.
- @return alerting.WebPushConfigSnapshot copy.
- @satisfies CTN-020 REQ-092

### method `func (s *Supervisor) SubscribeWebPush(sub alerting.WebPushSubscription) (alerting.WebPushConfigSnapshot, error)` (L608-610)
- @brief Register or update a browser Web Push subscription via the alerting engine.
- @details Delegates to alerting.Engine.SubscribeWebPush.
- @param sub Candidate browser WebPushSubscription.
- @return Updated alerting.WebPushConfigSnapshot and any error.
- @satisfies CTN-020 DES-127 REQ-093

### method `func (s *Supervisor) UnsubscribeWebPush(endpoint string) (bool, alerting.WebPushConfigSnapshot, error)` (L618-620)
- @brief Remove a browser Web Push subscription via the alerting engine.
- @details Delegates to alerting.Engine.UnsubscribeWebPush.
- @param endpoint Exact subscription endpoint URL to remove.
- @return Removed flag, updated alerting.WebPushConfigSnapshot, and any error.
- @satisfies DES-127 REQ-093

### method `func (s *Supervisor) SendTestNotification(ctx context.Context, endpoint string) (alerting.TestNotificationResult, error)` (L628-630)
- @brief Expose the engine's Pushover and Web Push test fan-out to the REST handler.
- @param ctx REST request context.
- @param endpoint Registered browser endpoint of the requesting device.
- @return Per-channel delivery summary or a request-level rejection error.
- @satisfies DES-169 REQ-158 REQ-159

### method `func (s *Supervisor) CORSOrigin() string` (L637-647)
- @brief Resolve the active CORS origin from current config and the single bound listening address.
- @details Automatically derives http://<bound-addr> when rest_server:cors-origin is empty.
- @return Configured or auto-derived CORS origin string.
- @satisfies REQ-059 REQ-069

### method `func (s *Supervisor) Now() time.Time` (L654-659)
- @brief Return the current UTC timestamp (using injected clock when configured).
- @details Complexity: O(1).
- @return Current time.Time in UTC.
- @satisfies REQ-069 DES-124

### method `func (s *Supervisor) ListenAddress() string` (L666-670)
- @brief Return the live bound shared TCP/IP entry-point address.
- @details Useful when binding port 0 in tests or inspecting the single runtime endpoint.
- @return Bound host:port string.
- @satisfies DES-119 REQ-056 REQ-068 REQ-069

### method `func (s *Supervisor) HTTPAddress() string` (L677-679)
- @brief Return the live bound HTTP address on the shared listener.
- @details Equivalent to ListenAddress because HTTP and REST share one TCP/IP entry point.
- @return Bound host:port string.
- @satisfies DES-119 REQ-068

### method `func (s *Supervisor) Storage() *storage.Store` (L686-688)
- @brief Expose the supervised in-memory monitoring database Store.
- @details Complexity: O(1). Side effects: none.
- @return Pointer to the active storage.Store instance.
- @satisfies PRJ-016 DES-133 DES-136

### method `func (s *Supervisor) AutoUpdater() *updater.Updater` (L695-697)
- @brief Expose the supervised background Updater for diagnostics and testing.
- @details Complexity: O(1). Side effects: none.
- @return Pointer to the active updater.Updater instance.
- @satisfies PRJ-020 DES-145 DES-146 REQ-129

### method `func (s *Supervisor) MonitoringHistory(series string, from, to time.Time) []monitoring.MetricPoint` (L707-712)
- @brief Provide thread-safe range-query access to historical monitoring metrics.
- @details Delegates to monitoring.Runner.History backed by storage.Store; returns an empty non-nil slice when unavailable.
- @param series Canonical metric series name (e.g., cpu.usage_percent, memory.used_percent, swap.used_percent).
- @param from Inclusive lower time bound (zero leaves lower bound open).
- @param to Inclusive upper time bound (zero leaves upper bound open).
- @return Cloned slice of monitoring.MetricPoint values.
- @satisfies PRJ-017 PRJ-018 DES-139 DES-140 REQ-110 REQ-112 REQ-113

### method `func (s *Supervisor) RESTAddress() string` (L719-721)
- @brief Return the live bound REST address on the shared listener.
- @details Equivalent to ListenAddress because HTTP and REST share one TCP/IP entry point.
- @return Bound host:port string.
- @satisfies DES-119 REQ-069

### method `func (s *Supervisor) currentConfig() Config` `priv` (L724-728)
- @brief Return a copy of the active Config under read lock.

### method `func (s *Supervisor) getLogger() *Logger` `priv` (L731-735)
- @brief Return the active Logger under read lock.

### method `func (s *Supervisor) setLogger(l *Logger)` `priv` (L738-758)
- @brief Swap the active Logger safely under write lock and propagate to monitoring, alerting, and storage subsystems.

### method `func (s *Supervisor) setWorkerState(id, state, detail, errMsg string)` `priv` (L762-783)
- @brief Update a worker's observable state and log the transition.
- @satisfies DES-112 REQ-061 REQ-063

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`service`|mod|priv|1-111||
|`service.ConfigLoader`|type|pub|71||
|`Options`|struct|pub|77-111|type Options struct|
|`storageHistoryAdapter`|struct|priv|113-115|type storageHistoryAdapter struct|
|`RecordBatch`|method|pub|119-124|func (a storageHistoryAdapter) RecordBatch(ts time.Time, ...|
|`Query`|method|pub|128-141|func (a storageHistoryAdapter) Query(series string, from,...|
|`newProcResourceSampler`|fn|priv|145-168|func newProcResourceSampler(procRoot string) monitoring.R...|
|`responseTracker`|struct|priv|170-173|type responseTracker struct|
|`WriteHeader`|method|pub|176-179|func (rt *responseTracker) WriteHeader(code int)|
|`Write`|method|pub|182-185|func (rt *responseTracker) Write(p []byte) (int, error)|
|`dispatchJob`|struct|priv|187-192|type dispatchJob struct|
|`workerSlot`|struct|priv|194-199|type workerSlot struct|
|`Supervisor`|struct|pub|205-235|type Supervisor struct|
|`NewSupervisor`|fn|pub|243-410|func NewSupervisor(opts Options) *Supervisor|
|`Run`|method|pub|417-514|func (s *Supervisor) Run() int|
|`AppStatus`|method|pub|521-549|func (s *Supervisor) AppStatus() web.AppStatusSnapshot|
|`lastReload`|const|priv|530||
|`Threads`|method|pub|556-564|func (s *Supervisor) Threads() []web.ThreadSnapshot|
|`SystemMetrics`|method|pub|571-573|func (s *Supervisor) SystemMetrics() (sysinfo.SystemMetri...|
|`MonitoringStatus`|method|pub|580-582|func (s *Supervisor) MonitoringStatus() monitoring.Snapshot|
|`AlertingStatus`|method|pub|589-591|func (s *Supervisor) AlertingStatus() alerting.Snapshot|
|`WebPushConfig`|method|pub|598-600|func (s *Supervisor) WebPushConfig() alerting.WebPushConf...|
|`SubscribeWebPush`|method|pub|608-610|func (s *Supervisor) SubscribeWebPush(sub alerting.WebPus...|
|`UnsubscribeWebPush`|method|pub|618-620|func (s *Supervisor) UnsubscribeWebPush(endpoint string) ...|
|`SendTestNotification`|method|pub|628-630|func (s *Supervisor) SendTestNotification(ctx context.Con...|
|`CORSOrigin`|method|pub|637-647|func (s *Supervisor) CORSOrigin() string|
|`Now`|method|pub|654-659|func (s *Supervisor) Now() time.Time|
|`ListenAddress`|method|pub|666-670|func (s *Supervisor) ListenAddress() string|
|`HTTPAddress`|method|pub|677-679|func (s *Supervisor) HTTPAddress() string|
|`Storage`|method|pub|686-688|func (s *Supervisor) Storage() *storage.Store|
|`AutoUpdater`|method|pub|695-697|func (s *Supervisor) AutoUpdater() *updater.Updater|
|`MonitoringHistory`|method|pub|707-712|func (s *Supervisor) MonitoringHistory(series string, fro...|
|`RESTAddress`|method|pub|719-721|func (s *Supervisor) RESTAddress() string|
|`currentConfig`|method|priv|724-728|func (s *Supervisor) currentConfig() Config|
|`getLogger`|method|priv|731-735|func (s *Supervisor) getLogger() *Logger|
|`setLogger`|method|priv|738-758|func (s *Supervisor) setLogger(l *Logger)|
|`setWorkerState`|method|priv|762-783|func (s *Supervisor) setWorkerState(id, state, detail, er...|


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

# database.go | Go | 702L | 33 symbols | 1 imports | 129 comments
> Path: `src/storage/database.go`

## Imports
```
import (
```

## Definitions

### mod `package storage` `priv` (L2-46)

### iface `type LogSink interface` (L42-46)
- @brief Decouple storage logging from the concrete supervisor syslog logger.
- @details Implementations must be safe for concurrent invocation.
- @satisfies DES-133 REQ-104

### struct `type Config struct` (L52-56)
- @brief Carry validated database path, periodic save interval, and retention window.
- @details SaveInterval and RetentionDays can be updated live on SIGHUP via Store.UpdateConfig.
- @satisfies PRJ-016 DES-133 REQ-099 REQ-100 REQ-105

### fn `func DefaultConfig() Config` (L63-69)
- @brief Construct default database persistence and retention settings.
- @details Defaults to empty path (resolved by service config), 60-second save interval, and 30-day retention.
- @return Default Config instance.
- @satisfies PRJ-016 REQ-099

### method `func (c Config) normalized() Config` `priv` (L73-86)
- @brief Normalize unset or out-of-range timing and retention values to safe bounds.
- @satisfies DES-133 REQ-099 REQ-103 REQ-104

### struct `type Point struct` (L92-95)
- @brief Store a single Unix-second timestamp and finite floating-point metric value.
- @details Stored in ascending Timestamp order per named time series.
- @satisfies DES-134 REQ-101

### struct `type Stats struct` (L101-113)
- @brief Expose current series count, point totals, persistence counters, and retention settings.
- @details Safe for diagnostics and unit test verification without exposing secrets.
- @satisfies DES-133 DES-135 REQ-103 REQ-104

### struct `type persistedEnvelope struct` `priv` (L115-119)

### struct `type StoreOptions struct` (L125-129)
- @brief Configure database persistence settings, injectable clock, and optional log sink.
- @details Optional Now and Logger callbacks enable deterministic unit testing without global state.
- @satisfies DES-133 DES-134

### struct `type Store struct` (L135-151)
- @brief Manage named timestamp-ordered numeric series with periodic flushing and retention purging.
- @details Protected by sync.RWMutex for concurrent readers/writers and a dedicated saveMu so disk I/O runs outside the in-memory lock.
- @satisfies PRJ-016 CTN-022 DES-133 DES-134 DES-135 DES-136 REQ-100 REQ-101 REQ-102 REQ-103 REQ-104 REQ-105 REQ-106

### fn `func NewStore(opts StoreOptions) *Store` (L159-171)
- @brief Construct a new Store with normalized configuration and optional clock/logger.
- @details Complexity: O(1). Side effects: none (does not touch disk until Load or Save is called).
- @param opts StoreOptions carrying Config, optional Now clock, and optional Logger.
- @return Initialized Store pointer.
- @satisfies PRJ-016 DES-133 DES-134

### method `func (s *Store) SetLogger(l LogSink)` (L178-182)
- @brief Replace the active LogSink under write lock.
- @details Complexity: O(1). Side effects: updates internal logger pointer.
- @param l LogSink implementation (may be nil to disable logging).
- @satisfies DES-133 REQ-104

### method `func (s *Store) getLogger() LogSink` `priv` (L186-190)
- @brief Read the active LogSink under read lock.
- @satisfies DES-133

### method `func (s *Store) Path() string` (L197-201)
- @brief Return the active database file path.
- @details Complexity: O(1). Side effects: none.
- @return Configured file path (empty when running in-memory only).
- @satisfies DES-133 REQ-100 REQ-105

### method `func (s *Store) saveInterval() time.Duration` `priv` (L205-209)
- @brief Read the active save interval duration under read lock.
- @satisfies DES-133 REQ-104

### method `func (s *Store) Record(series string, ts time.Time, value float64)` (L218-231)
- @brief Record one timestamped metric value in memory.
- @details Ignores empty series names and NaN/Inf values; maintains ascending timestamp order in O(1) amortized for chronological appends and O(log N + N) for out-of-order inserts. Side effects: mutates in-memory series and increments dirty generation.
- @param series Metric series identifier.
- @param ts Sample timestamp (zero time falls back to store clock).
- @param value Finite floating-point measurement.
- @satisfies DES-134 REQ-101

### method `func (s *Store) RecordBatch(ts time.Time, metrics map[string]float64)` (L239-261)
- @brief Record a batch of named metrics at a common timestamp.
- @details Ignores empty series names and non-finite values; bumps dirty generation once if at least one valid sample is recorded. Complexity: O(M) for chronological appends over M metrics.
- @param ts Common sample timestamp (zero time falls back to store clock).
- @param metrics Map of series name to numeric value.
- @satisfies DES-134 REQ-101

### method `func (s *Store) recordLocked(series string, tsUnix int64, value float64)` `priv` (L265-286)
- @brief Insert or upsert one point into a sorted series slice while holding s.mu.
- @satisfies DES-134 REQ-101

### method `func (s *Store) Query(series string, from, to time.Time) []Point` (L296-323)
- @brief Query timestamp-ordered samples for one series within optional bounds.
- @details Uses O(log N) binary search over the sorted series slice and clones the matching window. Zero from or to leaves that bound open. Side effects: none.
- @param series Metric series identifier.
- @param from Inclusive lower timestamp bound (zero for unbounded start).
- @param to Inclusive upper timestamp bound (zero for unbounded end).
- @return Cloned slice of matching Point values (empty non-nil slice when no match).
- @satisfies DES-134 REQ-101

### method `func (s *Store) SeriesNames() []string` (L330-340)
- @brief List every non-empty series currently stored in memory.
- @details Complexity: O(S log S) over S series. Side effects: none.
- @return Lexically sorted slice of series names.
- @satisfies DES-134

### method `func (s *Store) Purge(now time.Time) int` (L348-356)
- @brief Enforce retention window by removing expired samples and reclaiming memory.
- @details Uses O(log N) binary search per series, drops empty series, reallocates retained slices to release backing arrays, and marks the store dirty when any point is removed.
- @param now Reference timestamp (zero falls back to store clock).
- @return Number of purged points across all series.
- @satisfies DES-134 REQ-103

### method `func (s *Store) purgeLocked(now time.Time) int` `priv` (L360-384)
- @brief Execute retention purge while holding s.mu.
- @satisfies DES-134 REQ-103

### fn `func normalizePoints(pts []Point) []Point` `priv` (L388-414)
- @brief Normalize loaded series by sorting ascending and deduplicating identical timestamps.
- @satisfies DES-134 REQ-102

### method `func (s *Store) Load() error` (L421-487)
- @brief Reload persisted time-series data from disk on startup.
- @details Initializes cleanly when Path is empty or the file does not exist; returns an error without modifying or overwriting a corrupted or unreadable file. Complexity: O(P log P) over P loaded points.
- @return Nil on success or absent file, or a descriptive read/decode/version error.
- @satisfies PRJ-016 CTN-022 DES-135 REQ-102 REQ-103

- const `var env persistedEnvelope` `priv` (L460)
### method `func (s *Store) Save() error` (L494-497)
- @brief Unconditionally persist the current database state to disk when Path is configured.
- @details Copies a snapshot under lock, releases the lock before compression and disk I/O, and writes via a same-directory 0600 temp file, fsync, and atomic rename.
- @return Nil on success or when Path is empty, or an I/O error leaving any existing file intact.
- @satisfies PRJ-016 CTN-022 DES-135 REQ-100 REQ-103 REQ-104 REQ-106

### method `func (s *Store) SaveIfDirty() (bool, error)` (L504-506)
- @brief Conditionally flush dirty database state to disk.
- @details Skips disk I/O when no new samples were recorded and no expired points were purged since the last successful save.
- @return Saved boolean indicating whether a disk write occurred, plus any persistence error.
- @satisfies PRJ-016 DES-135 REQ-103 REQ-104

### method `func (s *Store) save(onlyIfDirty bool) (bool, error)` `priv` (L510-558)
- @brief Serialize snapshot copying and atomic gzip-JSON persistence outside the in-memory lock.
- @satisfies CTN-022 DES-135 REQ-100 REQ-103 REQ-104

### fn `func writeEnvelopeAtomic(path string, env persistedEnvelope) error` `priv` (L562-607)
- @brief Write versioned gzip-JSON envelope atomically with 0700 parent dir, 0600 file mode, fsync, and rename.
- @satisfies CTN-022 DES-135 REQ-100

### method `func (s *Store) UpdateConfig(cfg Config)` (L614-628)
- @brief Apply reloaded database interval and retention settings at runtime.
- @details Normalizes settings, immediately runs retention purging against the new RetentionDays, and signals Run to reset its ticker.
- @param cfg Updated storage.Config (Path is ignored to preserve the active file until restart).
- @satisfies DES-133 REQ-103 REQ-105

### method `func (s *Store) Run(ctx context.Context)` (L635-663)
- @brief Run the background periodic persistence and purge ticker loop (THR:main#storage-sync).
- @details Dynamically resets the ticker when UpdateConfig signals a new interval and logs save failures without terminating.
- @param ctx Cancellation context governing the sync loop lifetime.
- @satisfies PRJ-016 DES-133 DES-136 REQ-103 REQ-104 REQ-105

### method `func (s *Store) Stats() Stats` (L670-702)
- @brief Snapshot current series/point counts, dirty flag, and persistence telemetry.
- @details Complexity: O(S) over S series. Side effects: none.
- @return Stats value copy.
- @satisfies DES-133 REQ-103 REQ-104

- const `var lastSave, lastPurge string` `priv` (L682)
## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`storage`|mod|priv|2-46||
|`LogSink`|iface|pub|42-46|type LogSink interface|
|`Config`|struct|pub|52-56|type Config struct|
|`DefaultConfig`|fn|pub|63-69|func DefaultConfig() Config|
|`normalized`|method|priv|73-86|func (c Config) normalized() Config|
|`Point`|struct|pub|92-95|type Point struct|
|`Stats`|struct|pub|101-113|type Stats struct|
|`persistedEnvelope`|struct|priv|115-119|type persistedEnvelope struct|
|`StoreOptions`|struct|pub|125-129|type StoreOptions struct|
|`Store`|struct|pub|135-151|type Store struct|
|`NewStore`|fn|pub|159-171|func NewStore(opts StoreOptions) *Store|
|`SetLogger`|method|pub|178-182|func (s *Store) SetLogger(l LogSink)|
|`getLogger`|method|priv|186-190|func (s *Store) getLogger() LogSink|
|`Path`|method|pub|197-201|func (s *Store) Path() string|
|`saveInterval`|method|priv|205-209|func (s *Store) saveInterval() time.Duration|
|`Record`|method|pub|218-231|func (s *Store) Record(series string, ts time.Time, value...|
|`RecordBatch`|method|pub|239-261|func (s *Store) RecordBatch(ts time.Time, metrics map[str...|
|`recordLocked`|method|priv|265-286|func (s *Store) recordLocked(series string, tsUnix int64,...|
|`Query`|method|pub|296-323|func (s *Store) Query(series string, from, to time.Time) ...|
|`SeriesNames`|method|pub|330-340|func (s *Store) SeriesNames() []string|
|`Purge`|method|pub|348-356|func (s *Store) Purge(now time.Time) int|
|`purgeLocked`|method|priv|360-384|func (s *Store) purgeLocked(now time.Time) int|
|`normalizePoints`|fn|priv|388-414|func normalizePoints(pts []Point) []Point|
|`Load`|method|pub|421-487|func (s *Store) Load() error|
|`env`|const|priv|460||
|`Save`|method|pub|494-497|func (s *Store) Save() error|
|`SaveIfDirty`|method|pub|504-506|func (s *Store) SaveIfDirty() (bool, error)|
|`save`|method|priv|510-558|func (s *Store) save(onlyIfDirty bool) (bool, error)|
|`writeEnvelopeAtomic`|fn|priv|562-607|func writeEnvelopeAtomic(path string, env persistedEnvelo...|
|`UpdateConfig`|method|pub|614-628|func (s *Store) UpdateConfig(cfg Config)|
|`Run`|method|pub|635-663|func (s *Store) Run(ctx context.Context)|
|`Stats`|method|pub|670-702|func (s *Store) Stats() Stats|
|`lastSave`|const|priv|682||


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

# updater.go | Go | 811L | 40 symbols | 1 imports | 129 comments
> Path: `src/updater/updater.go`

## Imports
```
import (
```

## Definitions

### mod `package updater` `priv` (L2-48)
- const `var defaultGoFallbacks = []string` `priv` (L44)
  - @brief Define default module metadata, Go proxy endpoint, timeouts, and check interval bounds.
  - @details Used by updater.Config normalization, CLI schema defaults, and service config validation.
  - @satisfies PRJ-020 CTN-023 DES-145 REQ-123 REQ-124 REQ-126

### iface `type LogSink interface` (L54-58)
- @brief Decouple updater logging from the concrete supervisor syslog logger.
- @details Implementations must be safe for concurrent invocation.
- @satisfies DES-145 REQ-125 REQ-128

- type `type CommandRunner func(ctx context.Context, goBinary string, args []string, env []string) ([]byte, error)` (L69)
- @brief Abstract external go install execution for deterministic testing.
- @details Implementations must honor ctx cancellation and return combined diagnostic output on failure.
- @param ctx Cancellation context bounding command execution.
- @param goBinary Resolved path to the go executable.
- @param args Command arguments passed to go.
- @param env Full environment variable slice including GOPROXY and GOBIN.
- @return Combined stdout/stderr output bytes and any execution error.
- @satisfies DES-145 DES-147 REQ-126 REQ-129
### struct `type Config struct` (L75-78)
- @brief Carry auto-update enablement flag and periodic check interval.
- @details Both fields can be updated live on SIGHUP via Updater.UpdateConfig.
- @satisfies PRJ-020 DES-145 REQ-123 REQ-129

### fn `func DefaultConfig() Config` (L85-90)
- @brief Construct default auto-update settings (enabled=yes, check-interval-sec=300).
- @details Complexity: O(1). Side effects: none.
- @return Default Config instance.
- @satisfies PRJ-020 REQ-123

### method `func (c Config) normalized() Config` `priv` (L94-103)
- @brief Normalize unset or out-of-range check intervals to canonical bounds.
- @satisfies DES-145 REQ-123

### struct `type Options struct` (L109-126)
- @brief Configure module coordinates, runtime settings, and injectable platform/HTTP/command/path hooks.
- @details Production callers pass Program, Version, and Config; tests inject ProxyBaseURL, HTTPClient, CommandRunner, ExecutablePath, Platform, LookPath, GoFallbacks, and CheckIntervalOverride.
- @satisfies CTN-023 DES-145 DES-147 REQ-124 REQ-125 REQ-126 REQ-127

### struct `type Result struct` (L132-141)
- @brief Report version check, skip, and atomic replacement results.
- @details Contains strictly non-secret version and target directory metadata.
- @satisfies DES-145 REQ-124 REQ-125 REQ-127 REQ-128 REQ-131

### struct `type Updater struct` (L147-168)
- @brief Orchestrate periodic Linux service self-updates with concurrency guarding and live SIGHUP reload.
- @details Pure Go standard library implementation compatible with systemd user units (NoNewPrivileges=true, TimeoutStopSec=20, RestartForceExitStatus=75).
- @satisfies PRJ-020 CTN-023 DES-145 DES-146 DES-147 REQ-124 REQ-125 REQ-126 REQ-127 REQ-128 REQ-129

### fn `func New(opts Options) *Updater` (L176-245)
- @brief Create a new Updater instance.
- @details Applies canonical defaults for module, proxy URL, HTTP/install timeouts, platform, executable path resolver, Go binary lookup, and command runner.
- @param opts Updater configuration and optional dependency injectors.
- @return Initialized Updater pointer.
- @satisfies CTN-023 DES-145 REQ-123 REQ-124 REQ-126

### fn `func EscapeModulePath(modPath string) string` (L253-264)
- @brief Encode a Go module path for proxy.golang.org URLs.
- @details Replaces every uppercase ASCII letter 'A'..'Z' with '!' followed by its lowercase equivalent. Complexity: O(N).
- @param modPath Canonical Go module import path.
- @return Escaped module path safe for proxy URL construction.
- @satisfies CTN-023 DES-145 REQ-124

- const `var b strings.Builder` `priv` (L254)
### fn `func VersionTuple(v string) []uint64` (L272-283)
- @brief Parse version string components into unsigned integer tuples.
- @details Strips one optional leading 'v'/'V' prefix; non-numeric or missing prefixes evaluate as zero. Complexity: O(N).
- @param v Raw version string (e.g. "v0.3.1", "0.3.1rc1").
- @return Slice of parsed uint64 components.
- @satisfies DES-145 REQ-047 REQ-124

### fn `func CompareVersions(a, b string) int` (L292-312)
- @brief Compare candidate and current version strings lexicographically by numeric tuple.
- @details Pads shorter tuples with trailing zeros so "1.2" equals "1.2.0". Complexity: O(max(|a|, |b|)).
- @param a First version string.
- @param b Second version string.
- @return -1 if a < b, 0 if a == b, or +1 if a > b.
- @satisfies DES-145 REQ-047 REQ-124

- const `var va, vb uint64` `priv` (L297)
### fn `func trimVersion(v string) string` `priv` (L316-321)
- @brief Strip one optional leading v or V tag prefix.
- @satisfies REQ-124

### method `func (u *Updater) SetLogger(logger LogSink)` (L328-332)
- @brief Replace the updater log sink for live syslog reconfiguration.
- @details Complexity: O(1).
- @param logger New LogSink implementation (may be nil).
- @satisfies DES-145 REQ-129

### method `func (u *Updater) getLogger() LogSink` `priv` (L335-339)
- @brief Read the active LogSink under read lock.

### method `func (u *Updater) Config() Config` (L346-350)
- @brief Return the live enabled state and check interval under read lock.
- @details Complexity: O(1). Side effects: none.
- @return Copy of current Config.
- @satisfies DES-145 REQ-129

### method `func (u *Updater) UpdateConfig(cfg Config)` (L357-367)
- @brief Update auto-update runtime settings without restarting the service.
- @details Thread-safe; signals the running periodic loop immediately so disabled/enabled toggles and interval changes take effect live on SIGHUP.
- @param cfg Updated auto-update Config.
- @satisfies DES-145 DES-146 REQ-123 REQ-129

### method `func (u *Updater) effectiveInterval() (bool, time.Duration)` `priv` (L371-380)
- @brief Compute the effective sleep interval for the periodic loop (honoring test override if configured).
- @satisfies DES-145 REQ-124

### method `func (u *Updater) LatestURL() string` (L387-389)
- @brief Build the Go module proxy @latest metadata URL.
- @details Complexity: O(N). Side effects: none.
- @return Full @latest endpoint URL string.
- @satisfies DES-145 REQ-124

### method `func (u *Updater) FetchLatestVersion(ctx context.Context) (string, error)` (L397-439)
- @brief Fetch the latest published module version from proxy.golang.org.
- @details Applies bounded HTTP timeout and User-Agent: <program>/<version>; rejects non-2xx status codes and malformed payloads.
- @param ctx Cancellation context bounding the HTTP request.
- @return Trimmed version string (without leading v) or a descriptive error.
- @satisfies CTN-023 DES-145 REQ-124

- const `var payload struct {` `priv` (L428)
### fn `func classifyNetworkError(err error) error` `priv` (L443-455)
- @brief Classify timeout vs generic transport errors from HTTP client calls.
- @satisfies REQ-124

- const `var netErr net.Error` `priv` (L447)
### method `func (u *Updater) ResolveGoBinary() (string, error)` (L462-473)
- @brief Resolve the go toolchain executable for minimal systemd --user PATH environments.
- @details Checks LookPath("go") first, then verifies fallback executable paths (/usr/local/go/bin/go, /usr/bin/go, /snap/bin/go).
- @return Resolved absolute or PATH-located go binary path or an error.
- @satisfies DES-145 REQ-126

### method `func (u *Updater) CheckAndUpdate(ctx context.Context) (Result, error)` (L481-603)
- @brief Perform one guarded update check and atomic installation cycle.
- @details Serialized via atomic in-flight guard; preserves existing binaries on any error and always cleans staging directories.
- @param ctx Cancellation context immediately aborting HTTP or go install work on shutdown.
- @return Result describing check/update outcome and any error encountered.
- @satisfies PRJ-020 CTN-009 CTN-023 DES-145 DES-147 REQ-124 REQ-125 REQ-126 REQ-127 REQ-128 REQ-129

- const `var pairs []replacePair` `priv` (L584)
### method `func (u *Updater) Run(ctx context.Context, onUpdated func(Result))` (L611-651)
- @brief Run the supervisor-managed background auto-update loop (THR:main#auto-update).
- @details Waits one configured check interval before the first check, reloads enabled/interval settings live on SIGHUP, logs errors without exiting, and invokes onUpdated once binaries are replaced atomically.
- @param ctx Cancellation context owned by the supervisor.
- @param onUpdated Callback invoked once atomic binary replacement succeeds.
- @satisfies PRJ-020 DES-146 REQ-124 REQ-128 REQ-129 REQ-131

### method `func (u *Updater) verifyStagedBinary(path, expectedPkg string) error` `priv` (L655-671)
- @brief Verify a staged binary exists, is non-empty, and matches the expected Go module package path via debug/buildinfo.
- @satisfies DES-145 REQ-127

### fn `func checkDirWritable(dir string) error` `priv` (L675-687)
- @brief Verify the target binary directory is writable under current process privileges before building.
- @satisfies DES-117 REQ-125

### fn `func buildInstallEnv(baseEnv []string, proxyBaseURL, stageDir string) []string` `priv` (L691-701)
- @brief Build a clean child environment for go install with explicit GOPROXY and GOBIN overrides.
- @satisfies DES-147 REQ-126

### fn `func defaultCommandRunner(ctx context.Context, goBinary string, args []string, env []string) ([]byte, error)` `priv` (L705-710)
- @brief Execute the external go install command with bounded context cancellation and WaitDelay.
- @satisfies DES-147 REQ-126 REQ-129

### struct `type replacePair struct` `priv` (L712-715)

### struct `type preparedTemp struct` `priv` (L717-720)

### fn `func replaceBinariesAtomic(pairs []replacePair) error` `priv` (L724-760)
- @brief Stage all replacement binaries as chmod 0755 fsynced same-directory temp files before atomically renaming them.
- @satisfies DES-147 REQ-127 REQ-128

### fn `func stageTempBinary(srcPath, dstPath string) (string, error)` `priv` (L764-801)
- @brief Copy one verified binary into a same-directory temp file with 0755 permissions and fsync.
- @satisfies DES-147 REQ-127

### fn `func stopTimer(t *time.Timer)` `priv` (L804-811)
- @brief Stop and drain a Go timer safely across Go 1.22+ runtimes.

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`updater`|mod|priv|2-48||
|`updater.defaultGoFallbacks`|const|priv|44||
|`LogSink`|iface|pub|54-58|type LogSink interface|
|`CommandRunner`|type|pub|69||
|`Config`|struct|pub|75-78|type Config struct|
|`DefaultConfig`|fn|pub|85-90|func DefaultConfig() Config|
|`normalized`|method|priv|94-103|func (c Config) normalized() Config|
|`Options`|struct|pub|109-126|type Options struct|
|`Result`|struct|pub|132-141|type Result struct|
|`Updater`|struct|pub|147-168|type Updater struct|
|`New`|fn|pub|176-245|func New(opts Options) *Updater|
|`EscapeModulePath`|fn|pub|253-264|func EscapeModulePath(modPath string) string|
|`b`|const|priv|254||
|`VersionTuple`|fn|pub|272-283|func VersionTuple(v string) []uint64|
|`CompareVersions`|fn|pub|292-312|func CompareVersions(a, b string) int|
|`va`|const|priv|297||
|`trimVersion`|fn|priv|316-321|func trimVersion(v string) string|
|`SetLogger`|method|pub|328-332|func (u *Updater) SetLogger(logger LogSink)|
|`getLogger`|method|priv|335-339|func (u *Updater) getLogger() LogSink|
|`Config`|method|pub|346-350|func (u *Updater) Config() Config|
|`UpdateConfig`|method|pub|357-367|func (u *Updater) UpdateConfig(cfg Config)|
|`effectiveInterval`|method|priv|371-380|func (u *Updater) effectiveInterval() (bool, time.Duration)|
|`LatestURL`|method|pub|387-389|func (u *Updater) LatestURL() string|
|`FetchLatestVersion`|method|pub|397-439|func (u *Updater) FetchLatestVersion(ctx context.Context)...|
|`payload`|const|priv|428||
|`classifyNetworkError`|fn|priv|443-455|func classifyNetworkError(err error) error|
|`netErr`|const|priv|447||
|`ResolveGoBinary`|method|pub|462-473|func (u *Updater) ResolveGoBinary() (string, error)|
|`CheckAndUpdate`|method|pub|481-603|func (u *Updater) CheckAndUpdate(ctx context.Context) (Re...|
|`pairs`|const|priv|584||
|`Run`|method|pub|611-651|func (u *Updater) Run(ctx context.Context, onUpdated func...|
|`verifyStagedBinary`|method|priv|655-671|func (u *Updater) verifyStagedBinary(path, expectedPkg st...|
|`checkDirWritable`|fn|priv|675-687|func checkDirWritable(dir string) error|
|`buildInstallEnv`|fn|priv|691-701|func buildInstallEnv(baseEnv []string, proxyBaseURL, stag...|
|`defaultCommandRunner`|fn|priv|705-710|func defaultCommandRunner(ctx context.Context, goBinary s...|
|`replacePair`|struct|priv|712-715|type replacePair struct|
|`preparedTemp`|struct|priv|717-720|type preparedTemp struct|
|`replaceBinariesAtomic`|fn|priv|724-760|func replaceBinariesAtomic(pairs []replacePair) error|
|`stageTempBinary`|fn|priv|764-801|func stageTempBinary(srcPath, dstPath string) (string, er...|
|`stopTimer`|fn|priv|804-811|func stopTimer(t *time.Timer)|


---

# app.js | JavaScript | 2313L | 95 symbols | 0 imports | 36 comments
> Path: `src/web/assets/app.js`

## Definitions

- const `const THEME_STORAGE_KEY = "systemmonitor-theme-mode";` (L9)
- @brief Embedded responsive web dashboard, interactive history histogram, mobile tab navigator, dual-storage theme manager, reverse-proxy auth banner, and Web Push client.
- @details Polls same-origin ./api/v1/status and ./api/v1/monitoring/history, renders live CPU, memory, and swap hero telemetry cards and a rounded three-series inline SVG CPU/memory/swap histogram with drag-brush preview, 2-finger touch pinch, horizontal pan, bucket-anchored zoom, manages prefers-color-scheme themes persisted to localStorage and first-party cookies with cross-tab sync, manages mobile bottom tab navigation, surfaces a dedicated HTTP 401/403 re-authentication and mTLS client-certificate banner with reload and automatic recovery, registers ./sw.js (scope "./", updateViaCache "none") for Web Push, and emits deduplicated foreground fallback alerts.
- @satisfies PRJ-013 PRJ-018 PRJ-021 PRJ-024 CTN-016 CTN-020 DES-114 DES-126 DES-132 DES-141 DES-142 DES-155 DES-168 REQ-068 REQ-071 REQ-088 REQ-095 REQ-096 REQ-097 REQ-098 REQ-114 REQ-115 REQ-116 REQ-117 REQ-141 REQ-157 REQ-162 REQ-163
- const `const THEME_COOKIE_NAME = "systemmonitor_theme_mode";` (L10)
- const `const TAB_STORAGE_KEY = "systemmonitor-active-tab";` (L11)
- const `const TAB_COOKIE_NAME = "systemmonitor_active_tab";` (L12)
- const `const THEME_COLORS = {` (L13)
- const `const VALID_THEME_MODES = ["auto", "light", "dark"];` (L17)
- const `const VALID_TABS = ["dashboard", "history", "alert", "system"];` (L18)
- const `const HISTORY_WINDOWS = ["1h", "2h", "6h", "24h", "3d", "7d"];` (L19)
- const `const HISTORY_DEFAULT_BUCKETS = 72;` (L20)
- const `const HISTORY_MIN_ZOOM_SPAN_SEC = 30;` (L21)
- const `const HISTORY_MAX_ZOOM_SPAN_SEC = 7 * 86400;` (L22)
- const `const HISTORY_REFRESH_MS = 10000;` (L23)
- const `const CHART_WIDTH = 800;` (L24)
- const `const CHART_HEIGHT = 280;` (L25)
- const `const CHART_PAD_LEFT = 46;` (L26)
- const `const CHART_PAD_RIGHT = 16;` (L27)
- const `const CHART_PAD_TOP = 16;` (L28)
- const `const CHART_PAD_BOTTOM = 38;` (L29)
- const `const CHART_PLOT_WIDTH = CHART_WIDTH - CHART_PAD_LEFT - CHART_PAD_RIGHT;` (L30)
- const `const CHART_PLOT_HEIGHT = CHART_HEIGHT - CHART_PAD_TOP - CHART_PAD_BOTTOM;` (L31)
### fn `const byId = (id) => document.getElementById(id)` (L33-42)

### fn `function apiPath(suffix)` (L40-42)

### fn `function isAuthStatus(status)` (L50-52)
- @brief Check whether an HTTP status code indicates reverse-proxy authentication or mTLS authorization failure.
- @param {number} status HTTP response status code.
- @return {boolean} True for HTTP 401 or 403.
- @satisfies REQ-162

### fn `function showAuthBanner(statusCode)` (L59-77)
- @brief Display the reverse-proxy re-authentication and mTLS client-certificate banner on HTTP 401/403.
- @param {number} statusCode HTTP status code (401 or 403).
- @satisfies REQ-162

### fn `function hideAuthBanner()` (L83-88)
- @brief Hide the reverse-proxy re-authentication banner once an authenticated status fetch succeeds.
- @satisfies REQ-163

### fn `function initAuthBanner()` (L94-103)
- @brief Wire the reload button inside the HTTP 401/403 authentication banner.
- @satisfies REQ-162

### fn `function safeReadStorage(key)` (L141-150)

### fn `function safeWriteStorage(key, value)` (L152-160)

### fn `function safeReadCookie(name)` (L166-183)
- @brief Read one named first-party cookie value safely.
- @satisfies REQ-095 REQ-096

### fn `function safeWriteCookie(name, value)` (L189-197)
- @brief Persist one first-party preference cookie with Lax SameSite and 1-year Max-Age.
- @satisfies REQ-095 REQ-096

### fn `function readPersistentPref(storageKey, cookieName, allowed)` (L203-213)
- @brief Read a client preference from localStorage with first-party cookie fallback.
- @satisfies REQ-095 REQ-096

### fn `function writePersistentPref(storageKey, cookieName, value)` (L219-222)
- @brief Write a client preference to both localStorage and first-party cookie storage.
- @satisfies REQ-095 REQ-096

### fn `function resolveEffectiveTheme(mode)` (L224-232)

### fn `function applyTheme(mode)` (L238-272)
- @brief Apply the requested theme mode to document root, theme-color meta, buttons, and settings status.
- @satisfies REQ-095

### fn `function initTheme()` (L278-314)
- @brief Initialize theme detection, dual-storage persistence, OS media listener, and cross-tab sync.
- @satisfies REQ-095

### fn `const onThemeChange = () =>` (L281-285)

### fn `function applyActiveTab(tabId)` (L320-347)
- @brief Activate one mobile bottom navigation tab panel and sync ARIA tab states.
- @satisfies REQ-096

### fn `function initMobileTabs()` (L353-366)
- @brief Initialize mobile bottom tab navigation with persistent active tab state.
- @satisfies REQ-096

### fn `function formatBytes(bytes)` (L368-380)

### fn `function formatDuration(seconds)` (L382-397)

### fn `function updateClock()` (L399-403)

### fn `function stateClass(state)` (L405-429)

### fn `function setText(id, value)` (L431-436)

### fn `function appendCell(tr, text)` (L438-442)

### fn `function appendPillCell(tr, label, state)` (L444-451)

### fn `function urlBase64ToUint8Array(base64String)` (L453-462)

### fn `function isIOSDevice()` (L464-473)

### fn `function isStandaloneMode()` (L475-486)

### fn `function isSecureOrigin()` (L488-496)

### fn `function showPushGuide(message)` (L498-514)

### fn `function updatePushControlsUI(statusText)` (L520-534)
- @brief Update the availability and status of the Web Push controls.
- @satisfies REQ-160

### fn `function hasPushRuntime()` (L536-546)

### fn `async function initWebPush()` (L548-628)

### fn `async function handlePushToggleClick()` (L630-698)

### fn `async function handlePushTestClick()` (L704-742)
- @brief Request one test notification for every registered device and the Pushover account and announce the per-channel result.
- @satisfies REQ-158 REQ-159 REQ-160 REQ-161

### fn `function formatTestNotificationResult(result)` (L750-765)
- @brief Describe the per-channel outcome of a test notification for the dashboard status line.
- @param result Parsed JSON body of POST /api/v1/push/test.
- @return Human-readable feedback naming the accepting channels and subscriber counts.
- @satisfies REQ-159 REQ-160

### fn `function maybeEmitForegroundFallback(events)` (L771-824)
- @brief Emit deduplicated browser foreground fallback notifications for alert and service lifecycle events.
- @satisfies REQ-098 REQ-122

### fn `function renderCertificates(modules)` (L830-923)
- @brief Render the conditional TLS/X.509 certificates dashboard card only when certificates monitoring is enabled with configured checks.
- @satisfies PRJ-024 CTN-016 CTN-020 DES-168 REQ-157

### fn `function renderMonitoring(mon)` (L925-1011)

### fn `function renderAlerting(alerting)` (L1013-1097)

### fn `function setBar(id, pct)` (L1103-1122)
- @brief Update a meter bar fill width and threshold severity class (ok/warn/err).
- @satisfies DES-132 REQ-071

### fn `function createSvgEl(svg, tag)` (L1128-1133)
- @brief Create an SVG child element using the parent SVG namespace without literal external URLs.
- @satisfies CTN-016 DES-141

### fn `function clampNumber(value, minVal, maxVal)` (L1135-1137)

### fn `function pad2(num)` (L1139-1141)

### fn `function formatUtcAxisTime(unixSec, spanSec)` (L1143-1153)

### fn `function formatUtcTimestamp(unixSec)` (L1155-1171)

### fn `function formatUtcShortTime(unixSec)` (L1173-1176)

### fn `function formatBucketTimeRange(bucket)` (L1178-1197)

### fn `function formatKpiPair(summary)` (L1199-1204)

### fn `function formatBucketMetricLine(label, stats)` (L1206-1222)

### fn `function isHistoryZoomed()` (L1224-1226)

### fn `function buildHistoryUrl()` (L1228-1243)

### fn `function updateHistoryControlsUI()` (L1249-1312)
- @brief Synchronize window buttons, pan/zoom controls, touch select toggle, and range badge.
- @satisfies REQ-115 REQ-117

### fn `function hideBucketTooltip()` (L1314-1332)

### fn `function showBucketTooltip(bucketIdx)` (L1338-1417)
- @brief Highlight an inspected bucket, position the crosshair, and populate the bounded hover tooltip.
- @satisfies REQ-116

### fn `function renderHistoryChart(data)` (L1423-1608)
- @brief Render rounded grouped CPU, memory, and swap histogram bars, 0%-100% grid, axes, KPIs, and empty state.
- @satisfies PRJ-018 DES-141 REQ-114

### fn `async function fetchHistory()` (L1614-1643)
- @brief Fetch aggregated CPU, memory, and swap history from /api/v1/monitoring/history with stale-response protection.
- @satisfies PRJ-018 REQ-115 REQ-117

### fn `function eventToSvgX(evt, svg)` (L1645-1663)

### fn `function svgXToBucketIndex(svgX)` (L1665-1672)

### fn `function updateBrushPreview(x1, x2)` (L1674-1697)

### fn `function hideBrushPreview()` (L1699-1704)

### fn `function updateBrushRect()` (L1706-1718)

### fn `function hideBrushRect()` (L1720-1725)

### fn `function getZoomAnchorRatio()` (L1731-1742)
- @brief Compute the zoom anchor ratio using the currently inspected bucket when active, else center (0.5).
- @satisfies REQ-117

### fn `async function applyZoomRange(rawFromUnix, rawToUnix)` (L1748-1775)
- @brief Apply a zoomed [fromUnix, toUnix] range and re-query the backend for finer bucket resolution.
- @satisfies REQ-117

### fn `async function zoomByFactor(factor, anchorRatio)` (L1781-1799)
- @brief Zoom in or out around an anchor ratio in [0, 1] of the active time range.
- @satisfies REQ-117

### fn `async function panHistoryByRatio(deltaRatio)` (L1805-1817)
- @brief Pan the active zoomed time range horizontally by a signed fraction of its span.
- @satisfies REQ-117

### fn `async function resetHistoryZoom()` (L1819-1827)

### fn `async function selectHistoryWindow(win)` (L1829-1838)

### fn `function touchDistance(t0, t1)` (L1840-1844)

### fn `function initHistoryControls()` (L1850-2093)
- @brief Wire time-window selectors, pan/zoom toolbar, drag-brush with preview, wheel zoom, 2-finger pinch, swipe-pan, and hover/tap inspection.
- @satisfies DES-141 DES-142 REQ-115 REQ-116 REQ-117

### fn `const finishDrag = async (evt) =>` (L1893-1918)

### fn `function renderStatus(data)` (L2095-2219)

### fn `async function start()` (L2221-2310)

### fn `async function poll()` (L2264-2305)

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`THEME_STORAGE_KEY`|const||9||
|`THEME_COOKIE_NAME`|const||10||
|`TAB_STORAGE_KEY`|const||11||
|`TAB_COOKIE_NAME`|const||12||
|`THEME_COLORS`|const||13||
|`VALID_THEME_MODES`|const||17||
|`VALID_TABS`|const||18||
|`HISTORY_WINDOWS`|const||19||
|`HISTORY_DEFAULT_BUCKETS`|const||20||
|`HISTORY_MIN_ZOOM_SPAN_SEC`|const||21||
|`HISTORY_MAX_ZOOM_SPAN_SEC`|const||22||
|`HISTORY_REFRESH_MS`|const||23||
|`CHART_WIDTH`|const||24||
|`CHART_HEIGHT`|const||25||
|`CHART_PAD_LEFT`|const||26||
|`CHART_PAD_RIGHT`|const||27||
|`CHART_PAD_TOP`|const||28||
|`CHART_PAD_BOTTOM`|const||29||
|`CHART_PLOT_WIDTH`|const||30||
|`CHART_PLOT_HEIGHT`|const||31||
|`byId`|fn||33-42|const byId = (id) => document.getElementById(id)|
|`apiPath`|fn||40-42|function apiPath(suffix)|
|`isAuthStatus`|fn||50-52|function isAuthStatus(status)|
|`showAuthBanner`|fn||59-77|function showAuthBanner(statusCode)|
|`hideAuthBanner`|fn||83-88|function hideAuthBanner()|
|`initAuthBanner`|fn||94-103|function initAuthBanner()|
|`safeReadStorage`|fn||141-150|function safeReadStorage(key)|
|`safeWriteStorage`|fn||152-160|function safeWriteStorage(key, value)|
|`safeReadCookie`|fn||166-183|function safeReadCookie(name)|
|`safeWriteCookie`|fn||189-197|function safeWriteCookie(name, value)|
|`readPersistentPref`|fn||203-213|function readPersistentPref(storageKey, cookieName, allowed)|
|`writePersistentPref`|fn||219-222|function writePersistentPref(storageKey, cookieName, value)|
|`resolveEffectiveTheme`|fn||224-232|function resolveEffectiveTheme(mode)|
|`applyTheme`|fn||238-272|function applyTheme(mode)|
|`initTheme`|fn||278-314|function initTheme()|
|`onThemeChange`|fn||281-285|const onThemeChange = () =>|
|`applyActiveTab`|fn||320-347|function applyActiveTab(tabId)|
|`initMobileTabs`|fn||353-366|function initMobileTabs()|
|`formatBytes`|fn||368-380|function formatBytes(bytes)|
|`formatDuration`|fn||382-397|function formatDuration(seconds)|
|`updateClock`|fn||399-403|function updateClock()|
|`stateClass`|fn||405-429|function stateClass(state)|
|`setText`|fn||431-436|function setText(id, value)|
|`appendCell`|fn||438-442|function appendCell(tr, text)|
|`appendPillCell`|fn||444-451|function appendPillCell(tr, label, state)|
|`urlBase64ToUint8Array`|fn||453-462|function urlBase64ToUint8Array(base64String)|
|`isIOSDevice`|fn||464-473|function isIOSDevice()|
|`isStandaloneMode`|fn||475-486|function isStandaloneMode()|
|`isSecureOrigin`|fn||488-496|function isSecureOrigin()|
|`showPushGuide`|fn||498-514|function showPushGuide(message)|
|`updatePushControlsUI`|fn||520-534|function updatePushControlsUI(statusText)|
|`hasPushRuntime`|fn||536-546|function hasPushRuntime()|
|`initWebPush`|fn||548-628|async function initWebPush()|
|`handlePushToggleClick`|fn||630-698|async function handlePushToggleClick()|
|`handlePushTestClick`|fn||704-742|async function handlePushTestClick()|
|`formatTestNotificationResult`|fn||750-765|function formatTestNotificationResult(result)|
|`maybeEmitForegroundFallback`|fn||771-824|function maybeEmitForegroundFallback(events)|
|`renderCertificates`|fn||830-923|function renderCertificates(modules)|
|`renderMonitoring`|fn||925-1011|function renderMonitoring(mon)|
|`renderAlerting`|fn||1013-1097|function renderAlerting(alerting)|
|`setBar`|fn||1103-1122|function setBar(id, pct)|
|`createSvgEl`|fn||1128-1133|function createSvgEl(svg, tag)|
|`clampNumber`|fn||1135-1137|function clampNumber(value, minVal, maxVal)|
|`pad2`|fn||1139-1141|function pad2(num)|
|`formatUtcAxisTime`|fn||1143-1153|function formatUtcAxisTime(unixSec, spanSec)|
|`formatUtcTimestamp`|fn||1155-1171|function formatUtcTimestamp(unixSec)|
|`formatUtcShortTime`|fn||1173-1176|function formatUtcShortTime(unixSec)|
|`formatBucketTimeRange`|fn||1178-1197|function formatBucketTimeRange(bucket)|
|`formatKpiPair`|fn||1199-1204|function formatKpiPair(summary)|
|`formatBucketMetricLine`|fn||1206-1222|function formatBucketMetricLine(label, stats)|
|`isHistoryZoomed`|fn||1224-1226|function isHistoryZoomed()|
|`buildHistoryUrl`|fn||1228-1243|function buildHistoryUrl()|
|`updateHistoryControlsUI`|fn||1249-1312|function updateHistoryControlsUI()|
|`hideBucketTooltip`|fn||1314-1332|function hideBucketTooltip()|
|`showBucketTooltip`|fn||1338-1417|function showBucketTooltip(bucketIdx)|
|`renderHistoryChart`|fn||1423-1608|function renderHistoryChart(data)|
|`fetchHistory`|fn||1614-1643|async function fetchHistory()|
|`eventToSvgX`|fn||1645-1663|function eventToSvgX(evt, svg)|
|`svgXToBucketIndex`|fn||1665-1672|function svgXToBucketIndex(svgX)|
|`updateBrushPreview`|fn||1674-1697|function updateBrushPreview(x1, x2)|
|`hideBrushPreview`|fn||1699-1704|function hideBrushPreview()|
|`updateBrushRect`|fn||1706-1718|function updateBrushRect()|
|`hideBrushRect`|fn||1720-1725|function hideBrushRect()|
|`getZoomAnchorRatio`|fn||1731-1742|function getZoomAnchorRatio()|
|`applyZoomRange`|fn||1748-1775|async function applyZoomRange(rawFromUnix, rawToUnix)|
|`zoomByFactor`|fn||1781-1799|async function zoomByFactor(factor, anchorRatio)|
|`panHistoryByRatio`|fn||1805-1817|async function panHistoryByRatio(deltaRatio)|
|`resetHistoryZoom`|fn||1819-1827|async function resetHistoryZoom()|
|`selectHistoryWindow`|fn||1829-1838|async function selectHistoryWindow(win)|
|`touchDistance`|fn||1840-1844|function touchDistance(t0, t1)|
|`initHistoryControls`|fn||1850-2093|function initHistoryControls()|
|`finishDrag`|fn||1893-1918|const finishDrag = async (evt) =>|
|`renderStatus`|fn||2095-2219|function renderStatus(data)|
|`start`|fn||2221-2310|async function start()|
|`poll`|fn||2264-2305|async function poll()|


---

# sw.js | JavaScript | 297L | 6 symbols | 0 imports | 5 comments
> Path: `src/web/assets/sw.js`

## Definitions

- const `const CACHE_NAME = "systemmonitor-shell-v1";` (L8)
- @brief Service Worker handling app-shell precaching, fetch caching strategies, background Web Push alerts, and notification clicks.
- @details Precaches relative app-shell and iOS touch-icon assets with no-cache same-origin credentialed fetches, prunes obsolete caches on activate, bypasses API and config.json requests, applies network-first for HTML/CSS/JS/manifest and cache-first with background refresh for immutable icons, and resolves notification click targets against self.registration.scope for subpath reverse-proxy compatibility.
- @satisfies PRJ-013 CTN-016 DES-114 DES-130 REQ-097 REQ-098 REQ-164
- const `const SHELL_ASSETS = [` (L9)
### fn `function isBypassPath(pathname)` (L27-33)
- @brief Determine whether a request pathname targets a dynamic API or runtime config endpoint that must bypass SW caching.
- @param {string} pathname Request URL pathname.
- @return {boolean} True when the request must go directly to the network.
- @satisfies DES-130 REQ-098

### fn `function isImmutableIconPath(pathname)` (L41-47)
- @brief Determine whether a request pathname targets an immutable icon or favicon asset.
- @param {string} pathname Request URL pathname.
- @return {boolean} True for /icons/*, favicon.ico, and apple-touch-icon*.png paths.
- @satisfies DES-130 REQ-097 REQ-098

### fn `function isShellAssetPath(pathname)` (L55-63)
- @brief Determine whether a request pathname targets a network-first app-shell asset.
- @param {string} pathname Request URL pathname.
- @return {boolean} True for root HTML, CSS, JS, or manifest assets.
- @satisfies DES-130 REQ-098

### fn `function resolveScopeUrl(rawPath)` (L71-87)
- @brief Resolve a notification target URL relative to the Service Worker registration scope.
- @param {string} rawPath Relative or root target path from a notification payload.
- @return {string} Scope-resolved absolute URL or normalized relative path.
- @satisfies REQ-097 REQ-098

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`CACHE_NAME`|const||8||
|`SHELL_ASSETS`|const||9||
|`isBypassPath`|fn||27-33|function isBypassPath(pathname)|
|`isImmutableIconPath`|fn||41-47|function isImmutableIconPath(pathname)|
|`isShellAssetPath`|fn||55-63|function isShellAssetPath(pathname)|
|`resolveScopeUrl`|fn||71-87|function resolveScopeUrl(rawPath)|


---

# history.go | Go | 434L | 25 symbols | 1 imports | 49 comments
> Path: `src/web/history.go`

## Imports
```
import (
```

## Definitions

### mod `package web` `priv` (L1-32)
- const `var historyWindowDurations = map[string]time.Duration` `priv` (L25)
  - @brief Define canonical window presets and bucket bounds for /api/v1/monitoring/history.
  - @details Shared across query validation, time-bucket aggregation, and REST responses.
  - @satisfies PRJ-018 DES-140 REQ-112 REQ-113

### struct `type HistoryMetricStats struct` (L38-43)
- @brief Represent per-bucket average, minimum, maximum, and sample count.
- @details Serialized as a JSON object when count > 0 and omitted/null on HistoryBucket when empty.
- @satisfies DES-140 REQ-113

### struct `type HistorySeriesSummary struct` (L49-55)
- @brief Represent overall average, minimum, maximum, latest value, and sample count across [from, to].
- @details Pointer statistics serialize as JSON null when samples == 0 to distinguish missing data from 0%.
- @satisfies DES-140 REQ-113

### struct `type HistoryBucket struct` (L61-69)
- @brief Represent one uniform time bucket in the historical histogram response.
- @details Nil CPU, Memory, or Swap fields serialize as JSON null when no samples fall within the bucket.
- @satisfies DES-140 REQ-113

### struct `type HistorySummary struct` (L75-79)
- @brief Group window-level summary statistics for CPU, memory, and swap utilization series.
- @details Embedded in HistoryResponse for dashboard KPI cards.
- @satisfies DES-140 REQ-113

### struct `type HistoryRawCounts struct` (L85-89)
- @brief Report raw sample totals for cpu.usage_percent, memory.used_percent, and swap.used_percent in [from, to].
- @details Embedded in HistoryResponse to detect empty data states cleanly.
- @satisfies DES-140 REQ-113

### struct `type HistoryResponse struct` (L95-106)
- @brief Carry aggregated CPU, memory, and swap histogram buckets, window bounds, and summary KPIs.
- @details Contains strictly non-secret monitoring telemetry with UTC timestamps and Unix epoch bounds.
- @satisfies PRJ-018 CTN-014 CTN-020 DES-140 REQ-112 REQ-113

### struct `type historyQuery struct` `priv` (L108-113)

### struct `type metricAccumulator struct` `priv` (L115-120)

### method `func (a *metricAccumulator) add(v float64)` `priv` (L122-136)

### method `func (a *metricAccumulator) stats() *HistoryMetricStats` `priv` (L138-148)

### struct `type seriesSummaryAccumulator struct` `priv` (L150-155)

### method `func (s *seriesSummaryAccumulator) add(ts int64, v float64)` `priv` (L157-164)

### method `func (s *seriesSummaryAccumulator) finish() HistorySeriesSummary` `priv` (L166-181)

### fn `func handleMonitoringHistory(provider StatusProvider) http.HandlerFunc` `priv` (L185-203)
- @brief Handle GET /api/v1/monitoring/history with query validation and uniform time-bucket aggregation.
- @satisfies PRJ-018 CTN-014 CTN-020 DES-140 REQ-112 REQ-113

### fn `func parseHistoryQuery(r *http.Request, now time.Time) (historyQuery, error)` `priv` (L207-278)
- @brief Validate and resolve window, from, to, and buckets query parameters for /api/v1/monitoring/history.
- @satisfies DES-140 REQ-112

- const `var toTime time.Time` `priv` (L246)
- const `var fromTime time.Time` `priv` (L257)
### fn `func parseHistoryTimestamp(raw string) (time.Time, error)` `priv` (L282-300)
- @brief Parse a query timestamp expressed as Unix epoch seconds or RFC3339 into UTC whole seconds.
- @satisfies DES-140 REQ-112

### fn `func BuildHistoryResponse(now, from, to time.Time, windowLabel string, requestedBuckets int, cpuPoints, memPoints, swapPoints []monitoring.MetricPoint,) HistoryResponse` (L315-428)
- @brief Aggregate historical CPU, memory, and swap samples over [from, to] into uniform buckets and summary KPIs.
- @details Computes bucketWidthSec = max(1, ceil((to-from)/requestedBuckets)), ignores out-of-range or non-finite samples, leaves empty bucket metrics nil (JSON null), and rounds statistics to two decimal places. Complexity: O(N + B). Side effects: none.
- @param now Current response timestamp in UTC.
- @param from Inclusive lower time bound.
- @param to Inclusive upper time bound (must be after from).
- @param windowLabel Resolved preset window name or "custom".
- @param requestedBuckets Requested bucket count clamped to [MinHistoryBuckets, MaxHistoryBuckets].
- @param cpuPoints Raw cpu.usage_percent points from MonitoringHistory.
- @param memPoints Raw memory.used_percent points from MonitoringHistory.
- @param swapPoints Raw swap.used_percent points from MonitoringHistory.
- @return Structured HistoryResponse ready for JSON serialization.
- @satisfies PRJ-018 CTN-014 DES-140 REQ-113

- const `var cpuSummary seriesSummaryAccumulator` `priv` (L350)
- const `var memSummary seriesSummaryAccumulator` `priv` (L351)
- const `var swapSummary seriesSummaryAccumulator` `priv` (L352)
### fn `func roundHistory2(v float64) float64` `priv` (L432-434)
- @brief Round a finite float64 metric value to two decimal places.
- @satisfies REQ-113

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`web`|mod|priv|1-32||
|`web.historyWindowDurations`|const|priv|25||
|`HistoryMetricStats`|struct|pub|38-43|type HistoryMetricStats struct|
|`HistorySeriesSummary`|struct|pub|49-55|type HistorySeriesSummary struct|
|`HistoryBucket`|struct|pub|61-69|type HistoryBucket struct|
|`HistorySummary`|struct|pub|75-79|type HistorySummary struct|
|`HistoryRawCounts`|struct|pub|85-89|type HistoryRawCounts struct|
|`HistoryResponse`|struct|pub|95-106|type HistoryResponse struct|
|`historyQuery`|struct|priv|108-113|type historyQuery struct|
|`metricAccumulator`|struct|priv|115-120|type metricAccumulator struct|
|`add`|method|priv|122-136|func (a *metricAccumulator) add(v float64)|
|`stats`|method|priv|138-148|func (a *metricAccumulator) stats() *HistoryMetricStats|
|`seriesSummaryAccumulator`|struct|priv|150-155|type seriesSummaryAccumulator struct|
|`add`|method|priv|157-164|func (s *seriesSummaryAccumulator) add(ts int64, v float64)|
|`finish`|method|priv|166-181|func (s *seriesSummaryAccumulator) finish() HistorySeries...|
|`handleMonitoringHistory`|fn|priv|185-203|func handleMonitoringHistory(provider StatusProvider) htt...|
|`parseHistoryQuery`|fn|priv|207-278|func parseHistoryQuery(r *http.Request, now time.Time) (h...|
|`toTime`|const|priv|246||
|`fromTime`|const|priv|257||
|`parseHistoryTimestamp`|fn|priv|282-300|func parseHistoryTimestamp(raw string) (time.Time, error)|
|`BuildHistoryResponse`|fn|pub|315-428|func BuildHistoryResponse(now, from, to time.Time, window...|
|`cpuSummary`|const|priv|350||
|`memSummary`|const|priv|351||
|`swapSummary`|const|priv|352||
|`roundHistory2`|fn|priv|432-434|func roundHistory2(v float64) float64|


---

# http_server.go | Go | 164L | 4 symbols | 1 imports | 8 comments
> Path: `src/web/http_server.go`

## Imports
```
import (
```

## Definitions

### mod `package web` `priv` (L2-30)
- const `var assetsFS embed.FS` `priv` (L19)
- const `const immutableAssetCacheControl = "public, max-age=86400, immutable"` `priv` (L21)

### struct `type HTTPConfig struct` (L27-30)
- @brief Carry runtime configuration for the embedded web application.
- @details Serialized as JSON so the static JavaScript UI receives the REST base URL (empty string for same-origin polling) and polling interval.
- @satisfies DES-114 REQ-068

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`web`|mod|priv|2-30||
|`web.assetsFS`|const|priv|19||
|`web.immutableAssetCacheControl`|const|priv|21||
|`HTTPConfig`|struct|pub|27-30|type HTTPConfig struct|


---

# rest_server.go | Go | 299L | 14 symbols | 1 imports | 27 comments
> Path: `src/web/rest_server.go`

## Imports
```
import (
```

## Definitions

### mod `package web` `priv` (L1-34)
- const `const maxPushRequestBodyBytes = 16384` `priv` (L18)

### struct `type ThreadSnapshot struct` (L24-34)
- @brief Represent a point-in-time worker thread state snapshot.
- @details Returned by /api/v1/threads and embedded in /api/v1/status.
- @satisfies PRJ-012 DES-112 REQ-061 REQ-069

### struct `type AppStatusSnapshot struct` (L40-54)
- @brief Represent a point-in-time service status snapshot.
- @details Returned inside /api/v1/status alongside threads and system metrics.
- @satisfies PRJ-012 REQ-069 REQ-071

### iface `type StatusProvider interface` (L60-72)
- @brief Decouple REST handlers from the concrete supervisor implementation.
- @details All methods must be safe for concurrent HTTP handler invocation.
- @satisfies DES-107 DES-113 DES-126 DES-140 REQ-069 REQ-088 REQ-092 REQ-093 REQ-112 REQ-113

### struct `type unsubscribeRequest struct` `priv` (L74-76)

### iface `type testNotificationSender interface` `priv` (L80-82)
- @brief Expose test notification fan-out for providers supporting the dashboard Send Test Notification action.
- @satisfies DES-169 REQ-158

### struct `type testNotificationResponse struct` `priv` (L87-93)
- @brief Report per-channel acceptance, subscriber counts, and sanitized failures for a test notification.
- @satisfies CTN-020 REQ-159

### fn `func NewRESTHandler(provider StatusProvider) http.Handler` (L101-243)
- @brief Build the REST API HTTP handler.
- @details Registers GET /api/v1/{health,status,threads,system,monitoring,monitoring/history,alerts,push/config} and POST /api/v1/push/{subscribe,unsubscribe,test} with CORS and no-store headers.
- @param provider Thread-safe StatusProvider supplying application, thread, system, monitoring, history, alerting, and Web Push state.
- @return Configured http.Handler.
- @satisfies PRJ-005 PRJ-012 PRJ-018 CTN-005 CTN-014 CTN-020 DES-107 DES-113 DES-126 DES-140 REQ-069 REQ-088 REQ-092 REQ-093 REQ-112 REQ-113 REQ-158

- const `var sub alerting.WebPushSubscription` `priv` (L174)
- const `var req unsubscribeRequest` `priv` (L204)
### fn `func handleTestNotification(sender testNotificationSender, w http.ResponseWriter, r *http.Request)` `priv` (L247-279)
- @brief Fan out a dashboard test notification and translate its per-channel outcome into a credential-free JSON response.
- @satisfies CTN-020 REQ-158 REQ-159 REQ-161

- const `var request struct {` `priv` (L254)
### fn `func corsMiddleware(provider StatusProvider, next http.Handler) http.Handler` `priv` (L283-299)
- @brief Apply configured CORS headers and handle OPTIONS preflight requests.
- @satisfies DES-113 REQ-059 REQ-069

## Symbol Index
|Symbol|Kind|Vis|Lines|Sig|
|---|---|---|---|---|
|`web`|mod|priv|1-34||
|`web.maxPushRequestBodyBytes`|const|priv|18||
|`ThreadSnapshot`|struct|pub|24-34|type ThreadSnapshot struct|
|`AppStatusSnapshot`|struct|pub|40-54|type AppStatusSnapshot struct|
|`StatusProvider`|iface|pub|60-72|type StatusProvider interface|
|`unsubscribeRequest`|struct|priv|74-76|type unsubscribeRequest struct|
|`testNotificationSender`|iface|priv|80-82|type testNotificationSender interface|
|`testNotificationResponse`|struct|priv|87-93|type testNotificationResponse struct|
|`NewRESTHandler`|fn|pub|101-243|func NewRESTHandler(provider StatusProvider) http.Handler|
|`sub`|const|priv|174||
|`req`|const|priv|204||
|`handleTestNotification`|fn|priv|247-279|func handleTestNotification(sender testNotificationSender...|
|`request`|const|priv|254||
|`corsMiddleware`|fn|priv|283-299|func corsMiddleware(provider StatusProvider, next http.Ha...|


---

## Traceability Index (SRS -> Symbols)

| Requirement ID | Symbols |
|---|---|
| **CTN-005** | `src/cli/core.go:Run (L48)`, `src/service/supervisor.go:Supervisor (L205)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/web/http_server.go (file)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **CTN-006** | `src/cli/core.go:Run (L48)`, `src/cli/version_check.go:fetch (L62)` |
| **CTN-007** | `src/cli/version_check.go:saveCache (L141)` |
| **CTN-008** | `src/cli/version_check.go:checkVersions (L156)` |
| **CTN-009** | `src/cli/management.go:upgrade (L56)`, `src/cli/management.go:uninstall (L99)`, `src/updater/updater.go:CheckAndUpdate (L481)` |
| **CTN-014** | `src/service/pidfile.go:AcquirePIDFile (L29)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/syslog.go:Logger (L17)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/web/history.go:HistoryResponse (L95)`, `src/web/history.go:handleMonitoringHistory (L185)`, `src/web/history.go:BuildHistoryResponse (L315)`, `src/web/http_server.go (file)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **CTN-016** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:renderCertificates (L830)`, `src/web/assets/app.js:createSvgEl (L1128)`, `src/web/assets/sw.js (file)`, `src/web/http_server.go (file)` |
| **CTN-017** | `src/cli/config.go:schema (L51)`, `src/service/config.go:DefaultConfig (L44)` |
| **CTN-018** | `src/alerting/engine.go:Engine (L264)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:NewPushoverClient (L56)`, `src/alerting/pushover.go:Send (L143)`, `src/alerting/webpush.go:WebPushStore (L127)`, `src/alerting/webpush.go:NewWebPushStore (L141)`, `src/alerting/webpush.go:keyPair (L273)`, `src/alerting/webpush.go:BuildVAPIDAuthHeader (L539)`, `src/alerting/webpush.go:EncryptWebPushPayload (L591)`, `src/alerting/webpush.go:deriveAES128GCMKeys (L654)`, `src/alerting/webpush.go:hkdfExtractSHA256 (L670)`, `src/alerting/webpush.go:hkdfExpandSHA256 (L681)`, `src/alerting/webpush.go:WebPushClient (L712)`, `src/alerting/webpush.go:NewWebPushClient (L723)`, `src/alerting/webpush.go:Send (L783)`, `src/monitoring/http_tls.go:HTTPTLSModule (L47)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/resources.go:ResourcesModule (L77)`, `src/monitoring/systemctl.go:DefaultCommandRunner (L36)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/service/supervisor.go:Supervisor (L205)` |
| **CTN-019** | `src/monitoring/certificates.go:CertificatesModule (L75)`, `src/monitoring/certificates.go:ProbeAll (L190)`, `src/monitoring/disk.go:DiskModule (L57)`, `src/monitoring/dns.go:DNSModule (L43)`, `src/monitoring/files.go:FilesModule (L59)`, `src/monitoring/http_tls.go:HTTPTLSModule (L47)`, `src/monitoring/http_tls.go:ProbeAll (L141)`, `src/monitoring/http_tls.go:readHTTP1Response (L355)`, `src/monitoring/monitoring.go:LogSink (L38)`, `src/monitoring/monitoring.go:Module (L258)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/network.go:NetworkModule (L76)`, `src/monitoring/ntp.go:NTPModule (L59)`, `src/monitoring/resources.go:ResourcesModule (L77)`, `src/monitoring/sockets.go:SocketsModule (L56)`, `src/monitoring/sysctl.go:SysctlModule (L44)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemd_units.go:SystemdUnitsModule (L23)` |
| **CTN-020** | `src/alerting/engine.go:LogSink (L77)`, `src/alerting/engine.go:Config (L87)`, `src/alerting/engine.go:PushoverConfigured (L129)`, `src/alerting/engine.go:AlertKeySnapshot (L170)`, `src/alerting/engine.go:Event (L187)`, `src/alerting/engine.go:Snapshot (L203)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:WebPushConfig (L396)`, `src/alerting/engine.go:SubscribeWebPush (L430)`, `src/alerting/engine.go:TestNotificationResult (L482)`, `src/alerting/engine.go:SendTestNotification (L523)`, `src/alerting/engine.go:NotifyLifecycle (L741)`, `src/alerting/engine.go:ProcessSample (L834)`, `src/alerting/engine.go:planNotificationLocked (L926)`, `src/alerting/engine.go:deliverNotification (L1020)`, `src/alerting/engine.go:Snapshot (L1180)`, `src/alerting/engine.go:formatMessage (L1253)`, `src/alerting/engine.go:formatLifecycleMessage (L1280)`, `src/alerting/engine.go:collectAlertingSecrets (L1316)`, `src/alerting/pushover.go:PushoverMessage (L33)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:RedactSecrets (L88)`, `src/alerting/pushover.go:RedactSecretList (L99)`, `src/alerting/pushover.go:PushoverTestFailure (L120)`, `src/alerting/pushover.go:Send (L143)`, `src/alerting/webpush.go:WebPushKeys (L75)`, `src/alerting/webpush.go:WebPushSubscription (L84)`, `src/alerting/webpush.go:WebPushConfigSnapshot (L110)`, `src/alerting/webpush.go:WebPushStore (L127)`, `src/alerting/webpush.go:Secrets (L252)`, `src/alerting/webpush.go:ValidateWebPushSubscription (L308)`, `src/alerting/webpush.go:WebPushClient (L712)`, `src/alerting/webpush.go:WebPushTestFailure (L755)`, `src/alerting/webpush.go:Send (L783)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:AlertingStatus (L589)`, `src/service/supervisor.go:WebPushConfig (L598)`, `src/service/supervisor.go:SubscribeWebPush (L608)`, `src/web/assets/app.js (file)`, `src/web/assets/app.js:renderCertificates (L830)`, `src/web/history.go:HistoryResponse (L95)`, `src/web/history.go:handleMonitoringHistory (L185)`, `src/web/rest_server.go:testNotificationResponse (L87)`, `src/web/rest_server.go:NewRESTHandler (L101)`, `src/web/rest_server.go:handleTestNotification (L247)` |
| **CTN-021** | `src/alerting/engine.go:Engine (L264)`, `src/alerting/pushover.go (file)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:NewPushoverClient (L56)`, `src/alerting/pushover.go:Endpoint (L76)`, `src/alerting/pushover.go:Send (L143)`, `src/cli/config.go:schema (L51)`, `src/service/supervisor.go:Options (L77)` |
| **CTN-022** | `src/service/supervisor.go:Supervisor (L205)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:Load (L421)`, `src/storage/database.go:Save (L494)`, `src/storage/database.go:save (L510)`, `src/storage/database.go:writeEnvelopeAtomic (L562)` |
| **CTN-023** | `src/service/supervisor.go:Supervisor (L205)`, `src/updater/updater.go (file)`, `src/updater/updater.go:Options (L109)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:New (L176)`, `src/updater/updater.go:EscapeModulePath (L253)`, `src/updater/updater.go:FetchLatestVersion (L397)`, `src/updater/updater.go:CheckAndUpdate (L481)` |
| **CTN-024** | `src/monitoring/checks_config.go:HTTPTLSCheck (L42)`, `src/monitoring/checks_config.go:DNSCheck (L59)`, `src/monitoring/checks_config.go:ChecksSpec (L73)`, `src/monitoring/checks_config.go:LoadChecksFile (L174)`, `src/monitoring/dns.go:DNSModule (L43)`, `src/monitoring/dns.go:ProbeAll (L141)`, `src/monitoring/http_tls.go:HTTPTLSModule (L47)`, `src/monitoring/http_tls.go:ProbeAll (L141)`, `src/monitoring/systemd_units.go:SystemdUnitsModule (L23)`, `src/monitoring/systemd_units.go:ProbeAll (L126)` |
| **CTN-025** | `src/monitoring/disk.go:DiskCheck (L23)`, `src/monitoring/disk.go:DiskModule (L57)`, `src/monitoring/disk.go:DefaultDiskStat (L94)`, `src/monitoring/disk.go:ProbeAll (L166)`, `src/monitoring/network.go:NetworkCheck (L30)`, `src/monitoring/network.go:NetworkModule (L76)`, `src/monitoring/network.go:DefaultInterfaceProvider (L118)`, `src/monitoring/network.go:ProbeAll (L209)`, `src/monitoring/sockets.go:SocketCheck (L27)`, `src/monitoring/sockets.go:SocketsModule (L56)`, `src/monitoring/sockets.go:ProbeAll (L147)`, `src/monitoring/sysctl.go:SysctlCheck (L24)`, `src/monitoring/sysctl.go:SysctlModule (L44)`, `src/monitoring/sysctl.go:ProbeAll (L135)` |
| **CTN-026** | `src/monitoring/files.go:FileCheck (L37)`, `src/monitoring/files.go:FilesModule (L59)`, `src/monitoring/files.go:ProbeAll (L144)`, `src/monitoring/ntp.go:NTPCheck (L27)`, `src/monitoring/ntp.go:NTPModule (L59)`, `src/monitoring/ntp.go:DefaultNTPStatus (L99)`, `src/monitoring/ntp.go:ProbeAll (L185)` |
| **CTN-027** | `src/monitoring/certificates.go:CertificateCheck (L48)`, `src/monitoring/certificates.go:CertificatesModule (L75)`, `src/monitoring/certificates.go:ProbeAll (L190)`, `src/monitoring/certificates.go:probeTLS (L229)`, `src/monitoring/certificates.go:probePEMFile (L309)`, `src/monitoring/certificates.go:certErrorSample (L457)`, `src/monitoring/certificates.go:buildCertInfo (L504)`, `src/monitoring/monitoring.go:CertificateInfo (L171)` |
| **DES-003** | `src/cli/core.go:Run (L48)` |
| **DES-004** | `src/cli/core.go:Run (L48)` |
| **DES-005** | `src/cli/management.go:upgrade (L56)`, `src/cli/management.go:uninstall (L99)` |
| **DES-006** | `src/cli/version_check.go:checkVersions (L156)` |
| **DES-007** | `src/cli/version_check.go:checkVersions (L156)` |
| **DES-008** | `src/cli/version_check.go:notify (L33)` |
| **DES-010** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:sectionNames (L594)`, `src/cli/config.go:names (L604)` |
| **DES-012** | `src/cli/render.go:write (L53)`, `src/cli/render.go:render (L171)` |
| **DES-013** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)`, `src/cli/render.go:table (L13)` |
| **DES-014** | `src/cli/config.go:persist (L932)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **DES-053** | `src/cli/render.go:table (L13)` |
| **DES-054** | `src/cli/render.go:table (L13)` |
| **DES-055** | `src/cli/render.go:table (L13)` |
| **DES-056** | `src/cli/render.go:table (L13)` |
| **DES-058** | `src/cli/config.go:resolve (L723)`, `src/cli/config.go:LoadServiceConfig (L820)` |
| **DES-072** | `src/cli/core.go:Version (L23)` |
| **DES-101** | `src/cli/config.go:isDefault (L503)`, `src/cli/config.go:prune (L659)`, `src/cli/config.go:update (L996)` |
| **DES-102** | `src/cli/render.go:table (L13)` |
| **DES-105** | `src/service/config.go:Config (L22)`, `src/service/pidfile.go:PIDFile (L16)`, `src/service/supervisor.go:Options (L77)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:NewSupervisor (L243)`, `src/service/syslog.go:Logger (L17)` |
| **DES-106** | `src/service/supervisor.go:SystemMetrics (L571)`, `src/sysinfo/metrics.go:LoadAvg (L21)`, `src/sysinfo/metrics.go:CPUStats (L31)`, `src/sysinfo/metrics.go:MemoryStats (L43)`, `src/sysinfo/metrics.go:SystemMetrics (L59)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/sysinfo/metrics.go:NewCollector (L92)`, `src/sysinfo/metrics.go:Collect (L104)` |
| **DES-107** | `src/web/http_server.go (file)`, `src/web/rest_server.go:StatusProvider (L60)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **DES-108** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:asInt (L484)`, `src/cli/config.go:isDefault (L503)`, `src/cli/config.go:validateValue (L516)`, `src/cli/config.go:parseCLIValue (L542)`, `src/cli/config.go:validate (L630)`, `src/cli/config.go:prune (L659)`, `src/cli/config.go:effective (L686)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/cli/config.go:update (L996)` |
| **DES-109** | `src/cli/render.go:printNode (L69)`, `src/cli/render.go:infoNode (L107)`, `src/cli/render.go:render (L171)` |
| **DES-110** | `src/service/pidfile.go:PIDFile (L16)`, `src/service/pidfile.go:AcquirePIDFile (L29)`, `src/service/pidfile.go:Path (L75)`, `src/service/pidfile.go:PID (L87)`, `src/service/pidfile.go:Release (L99)`, `src/service/supervisor.go:Run (L417)` |
| **DES-111** | `src/service/supervisor.go:Run (L417)`, `src/service/syslog.go:Logger (L17)`, `src/service/syslog.go:ParseFacility (L31)`, `src/service/syslog.go:NewLogger (L67)`, `src/service/syslog.go:UsingSyslog (L101)`, `src/service/syslog.go:Info (L116)`, `src/service/syslog.go:Warning (L126)`, `src/service/syslog.go:Error (L136)`, `src/service/syslog.go:Close (L145)`, `src/service/syslog.go:log (L161)`, `src/service/syslog.go:writeFallback (L187)`, `src/service/syslog.go:writeFallbackLocked (L195)` |
| **DES-112** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Options (L77)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:NewSupervisor (L243)`, `src/service/supervisor.go:Run (L417)`, `src/service/supervisor.go:Threads (L556)`, `src/service/supervisor.go:setWorkerState (L762)`, `src/web/rest_server.go:ThreadSnapshot (L24)` |
| **DES-113** | `src/web/http_server.go (file)`, `src/web/rest_server.go:StatusProvider (L60)`, `src/web/rest_server.go:NewRESTHandler (L101)`, `src/web/rest_server.go:corsMiddleware (L283)` |
| **DES-114** | `src/web/assets/app.js (file)`, `src/web/assets/sw.js (file)`, `src/web/http_server.go (file)`, `src/web/http_server.go:HTTPConfig (L27)` |
| **DES-116** | `src/service/supervisor.go (file)` |
| **DES-117** | `src/updater/updater.go:checkDirWritable (L675)` |
| **DES-119** | `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:ListenAddr (L147)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/service/supervisor.go:AppStatus (L521)`, `src/service/supervisor.go:ListenAddress (L666)`, `src/service/supervisor.go:HTTPAddress (L677)`, `src/service/supervisor.go:RESTAddress (L719)` |
| **DES-120** | `src/monitoring/monitoring.go (file)`, `src/monitoring/monitoring.go:LogSink (L38)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:Module (L258)`, `src/monitoring/monitoring.go:Registry (L298)`, `src/monitoring/monitoring.go:NewRegistry (L309)`, `src/monitoring/monitoring.go:Register (L320)`, `src/monitoring/monitoring.go:Modules (L338)`, `src/monitoring/monitoring.go:RunnerOptions (L352)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:NewRunner (L386)`, `src/monitoring/monitoring.go:SetLogger (L446)`, `src/monitoring/monitoring.go:RunOnce (L603)`, `src/monitoring/monitoring.go:runModule (L622)`, `src/monitoring/systemctl.go:CommandRunner (L26)`, `src/monitoring/systemctl.go:DefaultCommandRunner (L36)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemctl.go:NewSystemctlModule (L66)`, `src/monitoring/systemctl.go:Name (L78)`, `src/monitoring/systemctl.go:Enabled (L88)`, `src/monitoring/systemctl.go:Probe (L98)` |
| **DES-121** | `src/monitoring/monitoring.go:DefaultConfig (L84)`, `src/monitoring/monitoring.go:normalized (L117)`, `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:cloneSample (L206)`, `src/monitoring/monitoring.go:ModuleStatus (L230)`, `src/monitoring/monitoring.go:Snapshot (L245)`, `src/monitoring/monitoring.go:RunnerOptions (L352)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:NewRunner (L386)`, `src/monitoring/monitoring.go:UpdateConfig (L457)`, `src/monitoring/monitoring.go:Run (L492)`, `src/monitoring/monitoring.go:RunOnce (L603)`, `src/monitoring/monitoring.go:runModule (L622)`, `src/monitoring/monitoring.go:publishSample (L717)`, `src/monitoring/monitoring.go:probeModuleIsolated (L839)`, `src/monitoring/monitoring.go:Snapshot (L888)`, `src/monitoring/monitoring.go:probeTimeoutForModule (L963)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemctl.go:Probe (L98)`, `src/monitoring/systemctl.go:collectFailedUnits (L167)`, `src/service/supervisor.go:MonitoringStatus (L580)` |
| **DES-122** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:LogSink (L77)`, `src/alerting/engine.go:Config (L87)`, `src/alerting/engine.go:AlertKeySnapshot (L170)`, `src/alerting/engine.go:Event (L187)`, `src/alerting/engine.go:Snapshot (L203)`, `src/alerting/engine.go:EngineOptions (L227)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:NewEngine (L291)`, `src/alerting/engine.go:SetLogger (L351)`, `src/alerting/engine.go:UpdateConfig (L362)`, `src/alerting/engine.go:Run (L634)`, `src/alerting/engine.go:ProcessSample (L834)`, `src/alerting/engine.go:Snapshot (L1180)`, `src/alerting/engine.go:recordEventLocked (L1344)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/webpush.go:WebPushStore (L127)`, `src/alerting/webpush.go:WebPushClient (L712)`, `src/service/supervisor.go:AlertingStatus (L589)` |
| **DES-123** | `src/alerting/engine.go:EngineOptions (L227)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:NewEngine (L291)`, `src/alerting/engine.go:deliverNotification (L1020)`, `src/alerting/pushover.go:PushoverMessage (L33)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:NewPushoverClient (L56)`, `src/alerting/pushover.go:Endpoint (L76)`, `src/alerting/pushover.go:RedactSecrets (L88)`, `src/alerting/pushover.go:RedactSecretList (L99)`, `src/alerting/pushover.go:Send (L143)` |
| **DES-124** | `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Options (L77)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:NewSupervisor (L243)`, `src/service/supervisor.go:Now (L654)` |
| **DES-125** | `src/alerting/engine.go:Run (L634)`, `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:RunnerOptions (L352)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:Run (L492)`, `src/monitoring/monitoring.go:RunOnce (L603)`, `src/monitoring/monitoring.go:runModule (L622)`, `src/monitoring/monitoring.go:publishSample (L717)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **DES-126** | `src/alerting/engine.go:Snapshot (L203)`, `src/alerting/engine.go:Snapshot (L1180)`, `src/monitoring/monitoring.go:Snapshot (L245)`, `src/monitoring/monitoring.go:Snapshot (L888)`, `src/service/supervisor.go:MonitoringStatus (L580)`, `src/service/supervisor.go:AlertingStatus (L589)`, `src/web/assets/app.js (file)`, `src/web/rest_server.go:StatusProvider (L60)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **DES-127** | `src/alerting/engine.go:EngineOptions (L227)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:NewEngine (L291)`, `src/alerting/engine.go:UpdateConfig (L362)`, `src/alerting/engine.go:SubscribeWebPush (L430)`, `src/alerting/engine.go:UnsubscribeWebPush (L463)`, `src/alerting/webpush.go:WebPushKeys (L75)`, `src/alerting/webpush.go:WebPushSubscription (L84)`, `src/alerting/webpush.go:WebPushStore (L127)`, `src/alerting/webpush.go:NewWebPushStore (L141)`, `src/alerting/webpush.go:StatePath (L193)`, `src/alerting/webpush.go:PublicKey (L204)`, `src/alerting/webpush.go:SubscriberCount (L215)`, `src/alerting/webpush.go:Subscriptions (L226)`, `src/alerting/webpush.go:Secrets (L252)`, `src/alerting/webpush.go:ValidateWebPushSubscription (L308)`, `src/alerting/webpush.go:Subscribe (L356)`, `src/alerting/webpush.go:Unsubscribe (L395)`, `src/alerting/webpush.go:RemoveEndpoints (L437)`, `src/alerting/webpush.go:persistLocked (L479)`, `src/service/supervisor.go:SubscribeWebPush (L608)`, `src/service/supervisor.go:UnsubscribeWebPush (L618)` |
| **DES-128** | `src/alerting/engine.go:EngineOptions (L227)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:NewEngine (L291)`, `src/alerting/engine.go:deliverNotification (L1020)`, `src/alerting/webpush.go:ErrSubscriptionGone (L59)`, `src/alerting/webpush.go:WebPushPayload (L95)`, `src/alerting/webpush.go:keyPair (L273)`, `src/alerting/webpush.go:BuildVAPIDAuthHeader (L539)`, `src/alerting/webpush.go:EncryptWebPushPayload (L591)`, `src/alerting/webpush.go:deriveAES128GCMKeys (L654)`, `src/alerting/webpush.go:hkdfExtractSHA256 (L670)`, `src/alerting/webpush.go:hkdfExpandSHA256 (L681)`, `src/alerting/webpush.go:WebPushClient (L712)`, `src/alerting/webpush.go:NewWebPushClient (L723)`, `src/alerting/webpush.go:Send (L783)` |
| **DES-129** | `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:SendTestNotification (L523)`, `src/alerting/engine.go:deliverNotification (L1020)`, `src/alerting/pushover.go:RedactSecretList (L99)` |
| **DES-130** | `src/web/assets/sw.js (file)`, `src/web/assets/sw.js:isBypassPath (L27)`, `src/web/assets/sw.js:isImmutableIconPath (L41)`, `src/web/assets/sw.js:isShellAssetPath (L55)`, `src/web/http_server.go (file)` |
| **DES-131** | `src/web/http_server.go (file)` |
| **DES-132** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:setBar (L1103)`, `src/web/http_server.go (file)` |
| **DES-133** | `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go:Storage (L686)`, `src/storage/database.go (file)`, `src/storage/database.go:LogSink (L42)`, `src/storage/database.go:Config (L52)`, `src/storage/database.go:normalized (L73)`, `src/storage/database.go:Stats (L101)`, `src/storage/database.go:StoreOptions (L125)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:NewStore (L159)`, `src/storage/database.go:SetLogger (L178)`, `src/storage/database.go:getLogger (L186)`, `src/storage/database.go:Path (L197)`, `src/storage/database.go:saveInterval (L205)`, `src/storage/database.go:UpdateConfig (L614)`, `src/storage/database.go:Run (L635)`, `src/storage/database.go:Stats (L670)` |
| **DES-134** | `src/storage/database.go:Point (L92)`, `src/storage/database.go:StoreOptions (L125)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:NewStore (L159)`, `src/storage/database.go:Record (L218)`, `src/storage/database.go:RecordBatch (L239)`, `src/storage/database.go:recordLocked (L265)`, `src/storage/database.go:Query (L296)`, `src/storage/database.go:SeriesNames (L330)`, `src/storage/database.go:Purge (L348)`, `src/storage/database.go:purgeLocked (L360)`, `src/storage/database.go:normalizePoints (L388)` |
| **DES-135** | `src/storage/database.go (file)`, `src/storage/database.go:Stats (L101)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:Load (L421)`, `src/storage/database.go:Save (L494)`, `src/storage/database.go:SaveIfDirty (L504)`, `src/storage/database.go:save (L510)`, `src/storage/database.go:writeEnvelopeAtomic (L562)` |
| **DES-136** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/service/supervisor.go:Storage (L686)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:Run (L635)` |
| **DES-137** | `src/monitoring/monitoring.go:RunnerOptions (L352)`, `src/monitoring/monitoring.go:History (L430)`, `src/monitoring/resources.go (file)`, `src/monitoring/resources.go:MetricPoint (L26)`, `src/monitoring/resources.go:HistoryStore (L35)`, `src/monitoring/resources.go:ResourceReading (L44)`, `src/monitoring/resources.go:ResourceSampler (L61)`, `src/monitoring/resources.go:ResourcesModuleOptions (L67)`, `src/monitoring/resources.go:ResourcesModule (L77)`, `src/monitoring/resources.go:NewResourcesModule (L89)`, `src/monitoring/resources.go:Name (L106)`, `src/monitoring/resources.go:Enabled (L116)`, `src/monitoring/resources.go:Probe (L139)` |
| **DES-138** | `src/monitoring/certificates.go:Interval (L140)`, `src/monitoring/disk.go:Interval (L131)`, `src/monitoring/dns.go:Interval (L106)`, `src/monitoring/files.go:Interval (L109)`, `src/monitoring/http_tls.go:Interval (L106)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:DefaultConfig (L84)`, `src/monitoring/monitoring.go:normalized (L117)`, `src/monitoring/monitoring.go:ModuleStatus (L230)`, `src/monitoring/monitoring.go:Snapshot (L245)`, `src/monitoring/monitoring.go:ScheduledModule (L268)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:NewRunner (L386)`, `src/monitoring/monitoring.go:UpdateConfig (L457)`, `src/monitoring/monitoring.go:Run (L492)`, `src/monitoring/monitoring.go:runModule (L622)`, `src/monitoring/monitoring.go:Snapshot (L888)`, `src/monitoring/monitoring.go:moduleInterval (L952)`, `src/monitoring/monitoring.go:probeTimeoutForModule (L963)`, `src/monitoring/monitoring.go:durationToSeconds (L974)`, `src/monitoring/network.go:Interval (L174)`, `src/monitoring/ntp.go:Interval (L146)`, `src/monitoring/resources.go:ResourcesModule (L77)`, `src/monitoring/resources.go:Interval (L126)`, `src/monitoring/sockets.go:Interval (L112)`, `src/monitoring/sysctl.go:Interval (L100)`, `src/monitoring/systemd_units.go:Interval (L89)` |
| **DES-139** | `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:RunOnce (L603)`, `src/monitoring/monitoring.go:runModule (L622)`, `src/monitoring/resources.go:HistoryStore (L35)`, `src/monitoring/resources.go:ResourceSampler (L61)`, `src/monitoring/resources.go:Probe (L139)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Options (L77)`, `src/service/supervisor.go:RecordBatch (L119)`, `src/service/supervisor.go:Query (L128)`, `src/service/supervisor.go:newProcResourceSampler (L145)`, `src/service/supervisor.go:NewSupervisor (L243)`, `src/service/supervisor.go:MonitoringHistory (L707)` |
| **DES-140** | `src/service/supervisor.go:MonitoringHistory (L707)`, `src/web/history.go (file)`, `src/web/history.go:HistoryMetricStats (L38)`, `src/web/history.go:HistorySeriesSummary (L49)`, `src/web/history.go:HistoryBucket (L61)`, `src/web/history.go:HistorySummary (L75)`, `src/web/history.go:HistoryRawCounts (L85)`, `src/web/history.go:HistoryResponse (L95)`, `src/web/history.go:handleMonitoringHistory (L185)`, `src/web/history.go:parseHistoryQuery (L207)`, `src/web/history.go:parseHistoryTimestamp (L282)`, `src/web/history.go:BuildHistoryResponse (L315)`, `src/web/rest_server.go:StatusProvider (L60)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **DES-141** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:createSvgEl (L1128)`, `src/web/assets/app.js:renderHistoryChart (L1423)`, `src/web/assets/app.js:initHistoryControls (L1850)` |
| **DES-142** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:initHistoryControls (L1850)` |
| **DES-143** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:Run (L634)`, `src/alerting/engine.go:EnqueueLifecycle (L657)`, `src/alerting/engine.go:EnqueueLifecycleWait (L685)`, `src/alerting/engine.go:handleLifecycleRequest (L714)`, `src/alerting/engine.go:NotifyLifecycle (L741)`, `src/alerting/engine.go:deliverNotification (L1020)`, `src/alerting/engine.go:formatLifecycleMessage (L1280)`, `src/alerting/engine.go:isLifecycleEvent (L1298)`, `src/alerting/engine.go:collectAlertingSecrets (L1316)`, `src/alerting/webpush.go:Send (L783)` |
| **DES-144** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Run (L417)` |
| **DES-145** | `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go:Options (L77)`, `src/service/supervisor.go:AutoUpdater (L695)`, `src/updater/updater.go (file)`, `src/updater/updater.go:LogSink (L54)`, `src/updater/updater.go:CommandRunner (L69)`, `src/updater/updater.go:Config (L75)`, `src/updater/updater.go:normalized (L94)`, `src/updater/updater.go:Options (L109)`, `src/updater/updater.go:Result (L132)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:New (L176)`, `src/updater/updater.go:EscapeModulePath (L253)`, `src/updater/updater.go:VersionTuple (L272)`, `src/updater/updater.go:CompareVersions (L292)`, `src/updater/updater.go:SetLogger (L328)`, `src/updater/updater.go:Config (L346)`, `src/updater/updater.go:UpdateConfig (L357)`, `src/updater/updater.go:effectiveInterval (L371)`, `src/updater/updater.go:LatestURL (L387)`, `src/updater/updater.go:FetchLatestVersion (L397)`, `src/updater/updater.go:ResolveGoBinary (L462)`, `src/updater/updater.go:CheckAndUpdate (L481)`, `src/updater/updater.go:verifyStagedBinary (L655)` |
| **DES-146** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Options (L77)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/service/supervisor.go:AutoUpdater (L695)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:UpdateConfig (L357)`, `src/updater/updater.go:Run (L611)` |
| **DES-147** | `src/updater/updater.go:CommandRunner (L69)`, `src/updater/updater.go:Options (L109)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:CheckAndUpdate (L481)`, `src/updater/updater.go:buildInstallEnv (L691)`, `src/updater/updater.go:defaultCommandRunner (L705)`, `src/updater/updater.go:replaceBinariesAtomic (L724)`, `src/updater/updater.go:stageTempBinary (L764)` |
| **DES-148** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:EnqueueLifecycleWait (L685)`, `src/alerting/engine.go:NotifyLifecycle (L741)`, `src/alerting/engine.go:isLifecycleEvent (L1298)`, `src/alerting/webpush.go:Send (L783)`, `src/service/supervisor.go (file)`, `src/web/assets/app.js (file)` |
| **DES-149** | `src/monitoring/certificates.go:CertificatesModule (L75)`, `src/monitoring/certificates.go:Probe (L179)`, `src/monitoring/certificates.go:ProbeAll (L190)`, `src/monitoring/disk.go:DiskModule (L57)`, `src/monitoring/disk.go:Probe (L155)`, `src/monitoring/disk.go:ProbeAll (L166)`, `src/monitoring/dns.go:DNSModule (L43)`, `src/monitoring/dns.go:Probe (L130)`, `src/monitoring/dns.go:ProbeAll (L141)`, `src/monitoring/files.go:FilesModule (L59)`, `src/monitoring/files.go:Probe (L133)`, `src/monitoring/files.go:ProbeAll (L144)`, `src/monitoring/http_tls.go:HTTPTLSModule (L47)`, `src/monitoring/http_tls.go:Probe (L130)`, `src/monitoring/http_tls.go:ProbeAll (L141)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:DefaultConfig (L84)`, `src/monitoring/monitoring.go:normalized (L117)`, `src/monitoring/monitoring.go:ModuleStatus (L230)`, `src/monitoring/monitoring.go:MultiProbeModule (L276)`, `src/monitoring/monitoring.go:UpdateConfig (L457)`, `src/monitoring/monitoring.go:runModule (L622)`, `src/monitoring/monitoring.go:runMultiModule (L666)`, `src/monitoring/monitoring.go:publishSample (L717)`, `src/monitoring/monitoring.go:probeMultiIsolated (L735)`, `src/monitoring/monitoring.go:aggregateSamples (L783)`, `src/monitoring/network.go:NetworkModule (L76)`, `src/monitoring/network.go:Probe (L198)`, `src/monitoring/network.go:ProbeAll (L209)`, `src/monitoring/ntp.go:NTPModule (L59)`, `src/monitoring/ntp.go:Probe (L174)`, `src/monitoring/ntp.go:ProbeAll (L185)`, `src/monitoring/sockets.go:SocketsModule (L56)`, `src/monitoring/sockets.go:Probe (L136)`, `src/monitoring/sockets.go:ProbeAll (L147)`, `src/monitoring/sysctl.go:SysctlModule (L44)`, `src/monitoring/sysctl.go:Probe (L124)`, `src/monitoring/sysctl.go:ProbeAll (L135)`, `src/monitoring/systemd_units.go:SystemdUnitsModule (L23)`, `src/monitoring/systemd_units.go:Probe (L115)`, `src/monitoring/systemd_units.go:ProbeAll (L126)` |
| **DES-150** | `src/monitoring/checks_config.go:SystemdUnitCheck (L31)`, `src/monitoring/checks_config.go:HTTPTLSCheck (L42)`, `src/monitoring/checks_config.go:DNSCheck (L59)`, `src/monitoring/checks_config.go:ChecksSpec (L73)`, `src/monitoring/checks_config.go:Clone (L91)`, `src/monitoring/checks_config.go:LoadChecksFile (L174)`, `src/monitoring/checks_config.go:ParseChecksJSON (L208)`, `src/monitoring/checks_config.go:ValidateAndNormalize (L238)`, `src/monitoring/checks_config.go:validateSystemdUnits (L274)`, `src/monitoring/checks_config.go:validateHTTPTLS (L304)`, `src/monitoring/checks_config.go:validateDNS (L378)`, `src/monitoring/checks_config.go:validateSockets (L432)`, `src/monitoring/checks_config.go:validateNetwork (L472)`, `src/monitoring/checks_config.go:validateSysctl (L520)`, `src/monitoring/checks_config.go:validateDisk (L566)`, `src/monitoring/checks_config.go:validateNTP (L596)`, `src/monitoring/checks_config.go:validateFiles (L611)`, `src/monitoring/checks_config.go:validateCertificates (L657)`, `src/monitoring/checks_config.go:validatePortString (L718)`, `src/monitoring/checks_config.go:normalizeHostPort (L728)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:ConfigurableModule (L283)` |
| **DES-151** | `src/monitoring/checks_config.go:SystemdUnitCheck (L31)`, `src/monitoring/systemd_units.go:SystemdUnitsModule (L23)`, `src/monitoring/systemd_units.go:SystemdUnitsModuleOptions (L34)`, `src/monitoring/systemd_units.go:NewSystemdUnitsModule (L46)`, `src/monitoring/systemd_units.go:Name (L69)`, `src/monitoring/systemd_units.go:Enabled (L79)`, `src/monitoring/systemd_units.go:UpdateChecks (L101)`, `src/monitoring/systemd_units.go:Probe (L115)`, `src/monitoring/systemd_units.go:ProbeAll (L126)`, `src/monitoring/systemd_units.go:probeOne (L145)` |
| **DES-152** | `src/monitoring/checks_config.go:HTTPTLSCheck (L42)`, `src/monitoring/http_tls.go:HTTPDialFunc (L31)`, `src/monitoring/http_tls.go:HTTPTLSModuleOptions (L36)`, `src/monitoring/http_tls.go:HTTPTLSModule (L47)`, `src/monitoring/http_tls.go:NewHTTPTLSModule (L62)`, `src/monitoring/http_tls.go:Name (L86)`, `src/monitoring/http_tls.go:Enabled (L96)`, `src/monitoring/http_tls.go:UpdateChecks (L118)`, `src/monitoring/http_tls.go:Probe (L130)`, `src/monitoring/http_tls.go:ProbeAll (L141)`, `src/monitoring/http_tls.go:probeOne (L158)`, `src/monitoring/http_tls.go:readHTTP1Response (L355)`, `src/monitoring/http_tls.go:readChunkedBounded (L415)` |
| **DES-153** | `src/monitoring/checks_config.go:DNSCheck (L59)`, `src/monitoring/dns.go:DNSLookupFunc (L22)`, `src/monitoring/dns.go:DNSDialFunc (L27)`, `src/monitoring/dns.go:DNSModuleOptions (L32)`, `src/monitoring/dns.go:DNSModule (L43)`, `src/monitoring/dns.go:NewDNSModule (L58)`, `src/monitoring/dns.go:Name (L86)`, `src/monitoring/dns.go:Enabled (L96)`, `src/monitoring/dns.go:UpdateChecks (L118)`, `src/monitoring/dns.go:Probe (L130)`, `src/monitoring/dns.go:ProbeAll (L141)`, `src/monitoring/dns.go:probeOne (L158)` |
| **DES-154** | `src/service/supervisor.go:NewSupervisor (L243)` |
| **DES-155** | `src/web/assets/app.js (file)` |
| **DES-156** | `src/monitoring/checks_config.go:validateSockets (L432)`, `src/monitoring/sockets.go:SocketCheck (L27)`, `src/monitoring/sockets.go:SocketsModuleOptions (L40)`, `src/monitoring/sockets.go:SocketsModule (L56)`, `src/monitoring/sockets.go:NewSocketsModule (L70)`, `src/monitoring/sockets.go:Name (L92)`, `src/monitoring/sockets.go:Enabled (L102)`, `src/monitoring/sockets.go:UpdateChecks (L124)`, `src/monitoring/sockets.go:Probe (L136)`, `src/monitoring/sockets.go:ProbeAll (L147)`, `src/monitoring/sockets.go:evaluateSocketCheck (L202)`, `src/monitoring/sockets.go:readProcListeners (L321)`, `src/monitoring/sockets.go:parseProcNetTable (L365)`, `src/monitoring/sockets.go:parseProcHexAddr (L401)` |
| **DES-157** | `src/monitoring/checks_config.go:validateNetwork (L472)`, `src/monitoring/network.go:NetworkCheck (L30)`, `src/monitoring/network.go:InterfaceInfo (L43)`, `src/monitoring/network.go:InterfaceProvider (L52)`, `src/monitoring/network.go:NetworkModuleOptions (L57)`, `src/monitoring/network.go:NetworkModule (L76)`, `src/monitoring/network.go:NewNetworkModule (L91)`, `src/monitoring/network.go:DefaultInterfaceProvider (L118)`, `src/monitoring/network.go:Name (L154)`, `src/monitoring/network.go:Enabled (L164)`, `src/monitoring/network.go:UpdateChecks (L186)`, `src/monitoring/network.go:Probe (L198)`, `src/monitoring/network.go:ProbeAll (L209)`, `src/monitoring/network.go:evaluateInterfaceCheck (L315)`, `src/monitoring/network.go:evaluateRouteCheck (L372)`, `src/monitoring/network.go:readProcRoutes (L442)`, `src/monitoring/network.go:parseProcRouteIPv4 (L487)` |
| **DES-158** | `src/monitoring/checks_config.go:validateSysctl (L520)`, `src/monitoring/sysctl.go:SysctlCheck (L24)`, `src/monitoring/sysctl.go:SysctlModuleOptions (L34)`, `src/monitoring/sysctl.go:SysctlModule (L44)`, `src/monitoring/sysctl.go:NewSysctlModule (L58)`, `src/monitoring/sysctl.go:Name (L80)`, `src/monitoring/sysctl.go:Enabled (L90)`, `src/monitoring/sysctl.go:UpdateChecks (L112)`, `src/monitoring/sysctl.go:Probe (L124)`, `src/monitoring/sysctl.go:ProbeAll (L135)`, `src/monitoring/sysctl.go:probeOne (L153)`, `src/monitoring/sysctl.go:resolveSysctlPaths (L265)` |
| **DES-159** | `src/monitoring/checks_config.go:validateDisk (L566)`, `src/monitoring/disk.go:DiskCheck (L23)`, `src/monitoring/disk.go:DiskUsage (L34)`, `src/monitoring/disk.go:DiskStatFunc (L42)`, `src/monitoring/disk.go:DiskModuleOptions (L47)`, `src/monitoring/disk.go:DiskModule (L57)`, `src/monitoring/disk.go:NewDiskModule (L71)`, `src/monitoring/disk.go:DefaultDiskStat (L94)`, `src/monitoring/disk.go:Name (L111)`, `src/monitoring/disk.go:Enabled (L121)`, `src/monitoring/disk.go:UpdateChecks (L143)`, `src/monitoring/disk.go:Probe (L155)`, `src/monitoring/disk.go:ProbeAll (L166)`, `src/monitoring/disk.go:probeOne (L183)` |
| **DES-160** | `src/monitoring/disk.go:UpdateChecks (L143)`, `src/monitoring/network.go:UpdateChecks (L186)`, `src/monitoring/sockets.go:UpdateChecks (L124)`, `src/monitoring/sysctl.go:UpdateChecks (L112)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **DES-161** | `src/monitoring/checks_config.go:validateNTP (L596)`, `src/monitoring/ntp.go:NTPCheck (L27)`, `src/monitoring/ntp.go:NTPClockStatus (L35)`, `src/monitoring/ntp.go:NTPStatusFunc (L44)`, `src/monitoring/ntp.go:NTPModuleOptions (L49)`, `src/monitoring/ntp.go:NTPModule (L59)`, `src/monitoring/ntp.go:NewNTPModule (L73)`, `src/monitoring/ntp.go:DefaultNTPStatus (L99)`, `src/monitoring/ntp.go:Name (L126)`, `src/monitoring/ntp.go:Enabled (L136)`, `src/monitoring/ntp.go:UpdateChecks (L158)`, `src/monitoring/ntp.go:Probe (L174)`, `src/monitoring/ntp.go:ProbeAll (L185)` |
| **DES-162** | `src/monitoring/checks_config.go:validateFiles (L611)`, `src/monitoring/files.go:JSONFieldAssertion (L26)`, `src/monitoring/files.go:FileCheck (L37)`, `src/monitoring/files.go:FilesModuleOptions (L50)`, `src/monitoring/files.go:FilesModule (L59)`, `src/monitoring/files.go:NewFilesModule (L72)`, `src/monitoring/files.go:Name (L89)`, `src/monitoring/files.go:Enabled (L99)`, `src/monitoring/files.go:UpdateChecks (L121)`, `src/monitoring/files.go:Probe (L133)`, `src/monitoring/files.go:ProbeAll (L144)`, `src/monitoring/files.go:probeOne (L161)`, `src/monitoring/files.go:probeJSONStatus (L300)`, `src/monitoring/files.go:lookupDotField (L427)`, `src/monitoring/files.go:parseJSONTimestamp (L446)`, `src/monitoring/files.go:jsonScalarEqual (L469)` |
| **DES-163** | `src/monitoring/files.go:UpdateChecks (L121)`, `src/monitoring/ntp.go:UpdateChecks (L158)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **DES-164** | `src/monitoring/certificates.go:CertDialFunc (L42)`, `src/monitoring/certificates.go:CertificateCheck (L48)`, `src/monitoring/certificates.go:CertificatesModuleOptions (L63)`, `src/monitoring/certificates.go:CertificatesModule (L75)`, `src/monitoring/certificates.go:NewCertificatesModule (L91)`, `src/monitoring/certificates.go:Name (L120)`, `src/monitoring/certificates.go:Enabled (L130)`, `src/monitoring/certificates.go:Interval (L140)`, `src/monitoring/certificates.go:UpdateChecks (L152)`, `src/monitoring/certificates.go:UpdateConfig (L164)`, `src/monitoring/certificates.go:Probe (L179)`, `src/monitoring/certificates.go:ProbeAll (L190)`, `src/monitoring/certificates.go:probeOne (L211)`, `src/monitoring/certificates.go:probeTLS (L229)`, `src/monitoring/certificates.go:probePEMFile (L309)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:ConfigAwareModule (L290)` |
| **DES-165** | `src/monitoring/certificates.go (file)`, `src/monitoring/certificates.go:CertificatesModule (L75)`, `src/monitoring/certificates.go:ProbeAll (L190)`, `src/monitoring/certificates.go:probeTLS (L229)`, `src/monitoring/certificates.go:probePEMFile (L309)`, `src/monitoring/certificates.go:classifyCertificate (L383)`, `src/monitoring/certificates.go:certErrorSample (L457)`, `src/monitoring/certificates.go:buildCertInfo (L504)`, `src/monitoring/monitoring.go:CertificateInfo (L171)`, `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:cloneSample (L206)` |
| **DES-166** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/monitoring/certificates.go:CertificateCheck (L48)`, `src/monitoring/certificates.go:UpdateChecks (L152)`, `src/monitoring/certificates.go:UpdateConfig (L164)`, `src/monitoring/checks_config.go:validateCertificates (L657)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:DefaultConfig (L84)`, `src/monitoring/monitoring.go:normalized (L117)`, `src/monitoring/monitoring.go:ConfigAwareModule (L290)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go:Options (L77)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **DES-167** | `src/alerting/engine.go:ProcessSample (L834)`, `src/alerting/engine.go:isExpiredCertificateSample (L1368)` |
| **DES-168** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:renderCertificates (L830)` |
| **DES-169** | `src/alerting/engine.go:SendTestNotification (L523)`, `src/alerting/webpush.go:Send (L783)`, `src/service/supervisor.go:SendTestNotification (L628)`, `src/web/rest_server.go:testNotificationSender (L80)` |
| **PRJ-003** | `src/cli/core.go:Run (L48)` |
| **PRJ-004** | `src/cli/core.go:Run (L48)` |
| **PRJ-005** | `src/cli/core.go:Run (L48)`, `src/web/http_server.go (file)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **PRJ-006** | `src/cli/core.go:Run (L48)` |
| **PRJ-010** | `src/cli/core.go:Run (L48)`, `src/cli/core.go:serve (L108)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)` |
| **PRJ-012** | `src/service/supervisor.go:AppStatus (L521)`, `src/service/supervisor.go:Threads (L556)`, `src/service/supervisor.go:SystemMetrics (L571)`, `src/sysinfo/metrics.go:SystemMetrics (L59)`, `src/sysinfo/metrics.go:Collect (L104)`, `src/web/rest_server.go:ThreadSnapshot (L24)`, `src/web/rest_server.go:AppStatusSnapshot (L40)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **PRJ-013** | `src/web/assets/app.js (file)`, `src/web/assets/sw.js (file)`, `src/web/http_server.go (file)` |
| **PRJ-014** | `src/monitoring/monitoring.go (file)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:Module (L258)`, `src/monitoring/monitoring.go:Registry (L298)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:Run (L492)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:MonitoringStatus (L580)` |
| **PRJ-015** | `src/alerting/engine.go:Config (L87)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:Run (L634)`, `src/alerting/engine.go:ProcessSample (L834)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:Send (L143)`, `src/alerting/webpush.go:WebPushClient (L712)`, `src/alerting/webpush.go:Send (L783)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:AlertingStatus (L589)` |
| **PRJ-016** | `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/service/supervisor.go:Storage (L686)`, `src/storage/database.go (file)`, `src/storage/database.go:Config (L52)`, `src/storage/database.go:DefaultConfig (L63)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:NewStore (L159)`, `src/storage/database.go:Load (L421)`, `src/storage/database.go:Save (L494)`, `src/storage/database.go:SaveIfDirty (L504)`, `src/storage/database.go:Run (L635)` |
| **PRJ-017** | `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:History (L430)`, `src/monitoring/monitoring.go:Run (L492)`, `src/monitoring/resources.go (file)`, `src/monitoring/resources.go:ResourcesModule (L77)`, `src/monitoring/resources.go:NewResourcesModule (L89)`, `src/monitoring/resources.go:Probe (L139)`, `src/service/supervisor.go:NewSupervisor (L243)`, `src/service/supervisor.go:MonitoringHistory (L707)` |
| **PRJ-018** | `src/service/supervisor.go:MonitoringHistory (L707)`, `src/web/assets/app.js (file)`, `src/web/assets/app.js:renderHistoryChart (L1423)`, `src/web/assets/app.js:fetchHistory (L1614)`, `src/web/history.go (file)`, `src/web/history.go:HistoryResponse (L95)`, `src/web/history.go:handleMonitoringHistory (L185)`, `src/web/history.go:BuildHistoryResponse (L315)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **PRJ-019** | `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:Run (L634)`, `src/alerting/engine.go:EnqueueLifecycle (L657)`, `src/alerting/engine.go:EnqueueLifecycleWait (L685)`, `src/alerting/engine.go:NotifyLifecycle (L741)`, `src/alerting/webpush.go:Send (L783)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Run (L417)` |
| **PRJ-020** | `src/alerting/engine.go:NotifyLifecycle (L741)`, `src/alerting/webpush.go:Send (L783)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/service/supervisor.go:AutoUpdater (L695)`, `src/updater/updater.go (file)`, `src/updater/updater.go:Config (L75)`, `src/updater/updater.go:DefaultConfig (L85)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:CheckAndUpdate (L481)`, `src/updater/updater.go:Run (L611)` |
| **PRJ-021** | `src/monitoring/checks_config.go:SystemdUnitCheck (L31)`, `src/monitoring/checks_config.go:HTTPTLSCheck (L42)`, `src/monitoring/checks_config.go:DNSCheck (L59)`, `src/monitoring/checks_config.go:ChecksSpec (L73)`, `src/monitoring/checks_config.go:LoadChecksFile (L174)`, `src/monitoring/dns.go:DNSModule (L43)`, `src/monitoring/dns.go:NewDNSModule (L58)`, `src/monitoring/dns.go:ProbeAll (L141)`, `src/monitoring/http_tls.go:HTTPTLSModule (L47)`, `src/monitoring/http_tls.go:NewHTTPTLSModule (L62)`, `src/monitoring/http_tls.go:ProbeAll (L141)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:MultiProbeModule (L276)`, `src/monitoring/systemd_units.go:SystemdUnitsModule (L23)`, `src/monitoring/systemd_units.go:NewSystemdUnitsModule (L46)`, `src/monitoring/systemd_units.go:ProbeAll (L126)`, `src/service/supervisor.go:NewSupervisor (L243)`, `src/web/assets/app.js (file)` |
| **PRJ-022** | `src/monitoring/disk.go:DiskCheck (L23)`, `src/monitoring/disk.go:DiskModule (L57)`, `src/monitoring/disk.go:NewDiskModule (L71)`, `src/monitoring/disk.go:ProbeAll (L166)`, `src/monitoring/network.go:NetworkCheck (L30)`, `src/monitoring/network.go:NetworkModule (L76)`, `src/monitoring/network.go:NewNetworkModule (L91)`, `src/monitoring/network.go:ProbeAll (L209)`, `src/monitoring/sockets.go:SocketCheck (L27)`, `src/monitoring/sockets.go:SocketsModule (L56)`, `src/monitoring/sockets.go:NewSocketsModule (L70)`, `src/monitoring/sockets.go:ProbeAll (L147)`, `src/monitoring/sysctl.go:SysctlCheck (L24)`, `src/monitoring/sysctl.go:SysctlModule (L44)`, `src/monitoring/sysctl.go:NewSysctlModule (L58)`, `src/monitoring/sysctl.go:ProbeAll (L135)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **PRJ-023** | `src/monitoring/files.go:JSONFieldAssertion (L26)`, `src/monitoring/files.go:FileCheck (L37)`, `src/monitoring/files.go:FilesModule (L59)`, `src/monitoring/files.go:NewFilesModule (L72)`, `src/monitoring/files.go:ProbeAll (L144)`, `src/monitoring/ntp.go:NTPCheck (L27)`, `src/monitoring/ntp.go:NTPModule (L59)`, `src/monitoring/ntp.go:NewNTPModule (L73)`, `src/monitoring/ntp.go:ProbeAll (L185)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **PRJ-024** | `src/alerting/engine.go:ProcessSample (L834)`, `src/monitoring/certificates.go (file)`, `src/monitoring/certificates.go:CertificateCheck (L48)`, `src/monitoring/certificates.go:CertificatesModule (L75)`, `src/monitoring/certificates.go:NewCertificatesModule (L91)`, `src/monitoring/certificates.go:ProbeAll (L190)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:CertificateInfo (L171)`, `src/monitoring/monitoring.go:Sample (L189)`, `src/service/supervisor.go:NewSupervisor (L243)`, `src/web/assets/app.js (file)`, `src/web/assets/app.js:renderCertificates (L830)` |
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
| **REQ-016** | `src/cli/config.go:compact (L564)`, `src/cli/config.go:effective (L686)`, `src/cli/config.go:configure (L1027)` |
| **REQ-017** | `src/cli/config.go:parseCLIValue (L542)`, `src/cli/config.go:persist (L932)`, `src/cli/config.go:configure (L1027)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **REQ-018** | `src/cli/config.go:persist (L932)`, `src/cli/config.go:configure (L1027)`, `src/cli/management_test.go:TestAtomicFailure (L110)` |
| **REQ-019** | `src/cli/config.go:configure (L1027)`, `src/cli/render.go:printNode (L69)`, `src/cli/render.go:render (L171)` |
| **REQ-020** | `src/cli/config.go:configure (L1027)`, `src/cli/render.go:infoNode (L107)`, `src/cli/render.go:render (L171)` |
| **REQ-021** | `src/cli/config.go:configure (L1027)` |
| **REQ-022** | `src/cli/config.go:resolve (L723)` |
| **REQ-023** | `src/cli/config.go:jsonType (L575)`, `src/cli/config.go:validSurrogates (L755)`, `src/cli/config.go:load (L779)`, `src/cli/config.go:usage (L978)`, `src/cli/config.go:configure (L1027)`, `src/cli/core.go:fail (L132)` |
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
| **REQ-042** | `src/cli/config.go:schema (L51)` |
| **REQ-043** | `src/cli/config.go:checkDisabled (L799)`, `src/cli/core.go:dispatch (L65)` |
| **REQ-044** | `src/cli/config.go:checkDisabled (L799)` |
| **REQ-045** | `src/cli/core.go:dispatch (L65)`, `src/cli/version_check.go:checkVersions (L156)` |
| **REQ-046** | `src/cli/version_check.go:saveCache (L141)` |
| **REQ-047** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)`, `src/cli/version_check.go:versionTuple (L113)`, `src/updater/updater.go:VersionTuple (L272)`, `src/updater/updater.go:CompareVersions (L292)` |
| **REQ-048** | `src/cli/core.go:Run (L48)` |
| **REQ-049** | `src/cli/config.go:isDefault (L503)`, `src/cli/config.go:prune (L659)` |
| **REQ-050** | `src/cli/config.go:isDefault (L503)`, `src/cli/config.go:prune (L659)` |
| **REQ-051** | `src/cli/config.go:prune (L659)` |
| **REQ-052** | `src/cli/config.go:bootstrap (L966)` |
| **REQ-053** | `src/cli/config.go:validateValue (L516)`, `src/cli/config.go:unknown (L614)`, `src/cli/config.go:validate (L630)`, `src/cli/config.go:effective (L686)`, `src/cli/config.go:LoadServiceConfig (L820)` |
| **REQ-054** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:validateValue (L516)`, `src/cli/config.go:parseCLIValue (L542)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:Validate (L156)` |
| **REQ-055** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:validateValue (L516)`, `src/cli/config.go:parseCLIValue (L542)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:Validate (L156)`, `src/service/syslog.go:ParseFacility (L31)`, `src/service/syslog.go:NewLogger (L67)` |
| **REQ-056** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:validateValue (L516)`, `src/cli/config.go:parseCLIValue (L542)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:ListenAddr (L147)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:ListenAddress (L666)` |
| **REQ-057** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:validateValue (L516)`, `src/cli/config.go:parseCLIValue (L542)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:Validate (L156)` |
| **REQ-058** | `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:ResolvePIDFile (L117)` |
| **REQ-059** | `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:ResolveCORSOrigin (L135)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:CORSOrigin (L637)`, `src/web/rest_server.go:corsMiddleware (L283)` |
| **REQ-060** | `src/cli/core.go:Run (L48)`, `src/cli/core.go:dispatch (L65)`, `src/cli/core.go:serve (L108)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Options (L77)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:NewSupervisor (L243)`, `src/service/supervisor.go:Run (L417)` |
| **REQ-061** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:NewSupervisor (L243)`, `src/service/supervisor.go:Run (L417)`, `src/service/supervisor.go:Threads (L556)`, `src/service/supervisor.go:setWorkerState (L762)`, `src/web/rest_server.go:ThreadSnapshot (L24)` |
| **REQ-062** | `src/service/pidfile.go:PIDFile (L16)`, `src/service/pidfile.go:AcquirePIDFile (L29)`, `src/service/supervisor.go:Run (L417)` |
| **REQ-063** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Run (L417)`, `src/service/supervisor.go:setWorkerState (L762)`, `src/service/syslog.go:Logger (L17)`, `src/service/syslog.go:NewLogger (L67)`, `src/service/syslog.go:Info (L116)`, `src/service/syslog.go:Warning (L126)`, `src/service/syslog.go:Error (L136)`, `src/service/syslog.go:log (L161)` |
| **REQ-064** | `src/cli/config.go:LoadServiceConfig (L820)`, `src/cli/core.go:serve (L108)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:ConfigLoader (L71)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)` |
| **REQ-065** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:ConfigLoader (L71)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)` |
| **REQ-066** | `src/service/pidfile.go:Release (L99)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/service/syslog.go:Close (L145)` |
| **REQ-067** | `src/service/pidfile.go:Release (L99)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/service/syslog.go:Close (L145)` |
| **REQ-068** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:ListenAddress (L666)`, `src/service/supervisor.go:HTTPAddress (L677)`, `src/web/assets/app.js (file)`, `src/web/http_server.go (file)`, `src/web/http_server.go:HTTPConfig (L27)` |
| **REQ-069** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:AppStatus (L521)`, `src/service/supervisor.go:Threads (L556)`, `src/service/supervisor.go:CORSOrigin (L637)`, `src/service/supervisor.go:Now (L654)`, `src/service/supervisor.go:ListenAddress (L666)`, `src/service/supervisor.go:RESTAddress (L719)`, `src/web/http_server.go (file)`, `src/web/rest_server.go:ThreadSnapshot (L24)`, `src/web/rest_server.go:AppStatusSnapshot (L40)`, `src/web/rest_server.go:StatusProvider (L60)`, `src/web/rest_server.go:NewRESTHandler (L101)`, `src/web/rest_server.go:corsMiddleware (L283)` |
| **REQ-070** | `src/service/supervisor.go:SystemMetrics (L571)`, `src/sysinfo/metrics.go:LoadAvg (L21)`, `src/sysinfo/metrics.go:CPUStats (L31)`, `src/sysinfo/metrics.go:MemoryStats (L43)`, `src/sysinfo/metrics.go:SystemMetrics (L59)`, `src/sysinfo/metrics.go:Collector (L79)`, `src/sysinfo/metrics.go:NewCollector (L92)`, `src/sysinfo/metrics.go:Collect (L104)`, `src/sysinfo/metrics.go:computeCPU (L139)`, `src/sysinfo/metrics.go:readLoadAvg (L180)`, `src/sysinfo/metrics.go:readCPUSample (L206)`, `src/sysinfo/metrics.go:readMemInfo (L248)`, `src/sysinfo/metrics.go:readUptime (L322)` |
| **REQ-071** | `src/service/supervisor.go:AppStatus (L521)`, `src/web/assets/app.js (file)`, `src/web/assets/app.js:setBar (L1103)`, `src/web/http_server.go (file)`, `src/web/rest_server.go:AppStatusSnapshot (L40)` |
| **REQ-074** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:DefaultConfig (L84)`, `src/monitoring/monitoring.go:normalized (L117)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:UpdateConfig (L457)`, `src/monitoring/monitoring.go:Run (L492)`, `src/monitoring/systemctl.go:Enabled (L88)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go (file)` |
| **REQ-075** | `src/alerting/engine.go:Config (L87)`, `src/alerting/engine.go:DefaultConfig (L107)`, `src/alerting/engine.go:normalized (L135)`, `src/alerting/engine.go:UpdateConfig (L362)`, `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go (file)` |
| **REQ-076** | `src/alerting/engine.go:Config (L87)`, `src/alerting/engine.go:DefaultConfig (L107)`, `src/alerting/engine.go:normalized (L135)`, `src/alerting/engine.go:UpdateConfig (L362)`, `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:Validate (L156)` |
| **REQ-077** | `src/alerting/engine.go:Config (L87)`, `src/alerting/engine.go:DefaultConfig (L107)`, `src/alerting/engine.go:normalized (L135)`, `src/alerting/engine.go:UpdateConfig (L362)`, `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go (file)` |
| **REQ-078** | `src/monitoring/monitoring.go (file)`, `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:RunOnce (L603)`, `src/monitoring/systemctl.go:CommandRunner (L26)`, `src/monitoring/systemctl.go:DefaultCommandRunner (L36)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemctl.go:NewSystemctlModule (L66)`, `src/monitoring/systemctl.go:Probe (L98)`, `src/monitoring/systemctl.go:normalizeSystemctlState (L200)` |
| **REQ-079** | `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:RunOnce (L603)`, `src/monitoring/monitoring.go:probeModuleIsolated (L839)`, `src/monitoring/systemctl.go:CommandRunner (L26)`, `src/monitoring/systemctl.go:DefaultCommandRunner (L36)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemctl.go:Probe (L98)`, `src/monitoring/systemctl.go:formatProbeError (L215)` |
| **REQ-080** | `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:RunOnce (L603)`, `src/monitoring/systemctl.go:CommandRunner (L26)`, `src/monitoring/systemctl.go:SystemctlModule (L56)`, `src/monitoring/systemctl.go:Probe (L98)`, `src/monitoring/systemctl.go:collectFailedUnits (L167)` |
| **REQ-081** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:Run (L634)`, `src/alerting/engine.go:ProcessSample (L834)`, `src/service/supervisor.go (file)` |
| **REQ-082** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:ProcessSample (L834)` |
| **REQ-083** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:ProcessSample (L834)`, `src/alerting/engine.go:planNotificationLocked (L926)` |
| **REQ-084** | `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:ProcessSample (L834)`, `src/alerting/engine.go:planNotificationLocked (L926)`, `src/alerting/engine.go:deliverNotification (L1020)`, `src/alerting/engine.go:pruneSentLocked (L1355)` |
| **REQ-085** | `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:SendTestNotification (L523)`, `src/alerting/engine.go:Run (L634)`, `src/alerting/engine.go:ProcessSample (L834)`, `src/alerting/engine.go:deliverNotification (L1020)`, `src/alerting/engine.go:formatMessage (L1253)`, `src/alerting/pushover.go (file)`, `src/alerting/pushover.go:PushoverMessage (L33)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:NewPushoverClient (L56)`, `src/alerting/pushover.go:Send (L143)`, `src/alerting/webpush.go:WebPushClient (L712)`, `src/alerting/webpush.go:Send (L783)`, `src/service/supervisor.go (file)` |
| **REQ-086** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:PushoverConfigured (L129)`, `src/alerting/engine.go:Event (L187)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:ProcessSample (L834)`, `src/alerting/engine.go:planNotificationLocked (L926)`, `src/alerting/engine.go:deliverNotification (L1020)`, `src/alerting/pushover.go:PushoverClient (L44)`, `src/alerting/pushover.go:RedactSecrets (L88)`, `src/alerting/pushover.go:RedactSecretList (L99)`, `src/alerting/pushover.go:Send (L143)` |
| **REQ-087** | `src/alerting/engine.go:Config (L87)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:SetLogger (L351)`, `src/alerting/engine.go:UpdateConfig (L362)`, `src/alerting/engine.go:Run (L634)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:SetLogger (L446)`, `src/monitoring/monitoring.go:UpdateConfig (L457)`, `src/monitoring/monitoring.go:Run (L492)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)` |
| **REQ-088** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:PushoverConfigured (L129)`, `src/alerting/engine.go:AlertKeySnapshot (L170)`, `src/alerting/engine.go:Event (L187)`, `src/alerting/engine.go:Snapshot (L203)`, `src/alerting/engine.go:Snapshot (L1180)`, `src/alerting/webpush.go:SubscriberCount (L215)`, `src/monitoring/monitoring.go:ModuleStatus (L230)`, `src/monitoring/monitoring.go:Snapshot (L245)`, `src/monitoring/monitoring.go:Snapshot (L888)`, `src/service/supervisor.go:MonitoringStatus (L580)`, `src/service/supervisor.go:AlertingStatus (L589)`, `src/web/assets/app.js (file)`, `src/web/rest_server.go:StatusProvider (L60)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **REQ-089** | `src/alerting/engine.go:Config (L87)`, `src/alerting/engine.go:DefaultConfig (L107)`, `src/alerting/engine.go:normalized (L135)`, `src/alerting/engine.go:UpdateConfig (L362)`, `src/alerting/webpush.go (file)`, `src/alerting/webpush.go:ErrWebPushDisabled (L64)`, `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/supervisor.go (file)` |
| **REQ-090** | `src/alerting/engine.go:Config (L87)`, `src/alerting/engine.go:UpdateConfig (L362)`, `src/alerting/webpush.go:WebPushStore (L127)`, `src/alerting/webpush.go:NewWebPushStore (L141)`, `src/alerting/webpush.go:StatePath (L193)`, `src/alerting/webpush.go:Subscribe (L356)`, `src/alerting/webpush.go:persistLocked (L479)`, `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:ResolveWebPushStateFile (L102)` |
| **REQ-091** | `src/alerting/engine.go:Config (L87)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:NewEngine (L291)`, `src/alerting/engine.go:UpdateConfig (L362)`, `src/alerting/webpush.go:WebPushStore (L127)`, `src/alerting/webpush.go:NewWebPushStore (L141)` |
| **REQ-092** | `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:WebPushConfig (L396)`, `src/alerting/webpush.go:WebPushConfigSnapshot (L110)`, `src/alerting/webpush.go:PublicKey (L204)`, `src/alerting/webpush.go:SubscriberCount (L215)`, `src/service/supervisor.go:WebPushConfig (L598)`, `src/web/rest_server.go:StatusProvider (L60)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **REQ-093** | `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:SubscribeWebPush (L430)`, `src/alerting/engine.go:UnsubscribeWebPush (L463)`, `src/alerting/webpush.go:ErrWebPushDisabled (L64)`, `src/alerting/webpush.go:WebPushKeys (L75)`, `src/alerting/webpush.go:WebPushSubscription (L84)`, `src/alerting/webpush.go:WebPushStore (L127)`, `src/alerting/webpush.go:ValidateWebPushSubscription (L308)`, `src/alerting/webpush.go:Subscribe (L356)`, `src/alerting/webpush.go:Unsubscribe (L395)`, `src/alerting/webpush.go:unsubscribe (L405)`, `src/service/supervisor.go:SubscribeWebPush (L608)`, `src/service/supervisor.go:UnsubscribeWebPush (L618)`, `src/web/rest_server.go:StatusProvider (L60)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **REQ-094** | `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:deliverNotification (L1020)`, `src/alerting/webpush.go:ErrSubscriptionGone (L59)`, `src/alerting/webpush.go:WebPushPayload (L95)`, `src/alerting/webpush.go:Subscriptions (L226)`, `src/alerting/webpush.go:unsubscribe (L405)`, `src/alerting/webpush.go:RemoveEndpoints (L437)`, `src/alerting/webpush.go:BuildVAPIDAuthHeader (L539)`, `src/alerting/webpush.go:EncryptWebPushPayload (L591)`, `src/alerting/webpush.go:WebPushClient (L712)`, `src/alerting/webpush.go:NewWebPushClient (L723)`, `src/alerting/webpush.go:webPushHTTPError (L736)`, `src/alerting/webpush.go:Error (L743)`, `src/alerting/webpush.go:Send (L783)` |
| **REQ-095** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:safeReadCookie (L166)`, `src/web/assets/app.js:safeWriteCookie (L189)`, `src/web/assets/app.js:readPersistentPref (L203)`, `src/web/assets/app.js:writePersistentPref (L219)`, `src/web/assets/app.js:applyTheme (L238)`, `src/web/assets/app.js:initTheme (L278)` |
| **REQ-096** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:safeReadCookie (L166)`, `src/web/assets/app.js:safeWriteCookie (L189)`, `src/web/assets/app.js:readPersistentPref (L203)`, `src/web/assets/app.js:writePersistentPref (L219)`, `src/web/assets/app.js:applyActiveTab (L320)`, `src/web/assets/app.js:initMobileTabs (L353)` |
| **REQ-097** | `src/web/assets/app.js (file)`, `src/web/assets/sw.js (file)`, `src/web/assets/sw.js:isImmutableIconPath (L41)`, `src/web/assets/sw.js:resolveScopeUrl (L71)`, `src/web/http_server.go (file)` |
| **REQ-098** | `src/alerting/webpush.go:WebPushPayload (L95)`, `src/web/assets/app.js (file)`, `src/web/assets/app.js:maybeEmitForegroundFallback (L771)`, `src/web/assets/sw.js (file)`, `src/web/assets/sw.js:isBypassPath (L27)`, `src/web/assets/sw.js:isImmutableIconPath (L41)`, `src/web/assets/sw.js:isShellAssetPath (L55)`, `src/web/assets/sw.js:resolveScopeUrl (L71)`, `src/web/http_server.go (file)` |
| **REQ-099** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:Validate (L156)`, `src/storage/database.go (file)`, `src/storage/database.go:Config (L52)`, `src/storage/database.go:DefaultConfig (L63)`, `src/storage/database.go:normalized (L73)` |
| **REQ-100** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:ResolveDatabaseFile (L88)`, `src/storage/database.go (file)`, `src/storage/database.go:Config (L52)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:Path (L197)`, `src/storage/database.go:Save (L494)`, `src/storage/database.go:save (L510)`, `src/storage/database.go:writeEnvelopeAtomic (L562)` |
| **REQ-101** | `src/storage/database.go:Point (L92)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:Record (L218)`, `src/storage/database.go:RecordBatch (L239)`, `src/storage/database.go:recordLocked (L265)`, `src/storage/database.go:Query (L296)` |
| **REQ-102** | `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:normalizePoints (L388)`, `src/storage/database.go:Load (L421)` |
| **REQ-103** | `src/service/supervisor.go (file)`, `src/storage/database.go:normalized (L73)`, `src/storage/database.go:Stats (L101)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:Purge (L348)`, `src/storage/database.go:purgeLocked (L360)`, `src/storage/database.go:Load (L421)`, `src/storage/database.go:Save (L494)`, `src/storage/database.go:SaveIfDirty (L504)`, `src/storage/database.go:save (L510)`, `src/storage/database.go:UpdateConfig (L614)`, `src/storage/database.go:Run (L635)`, `src/storage/database.go:Stats (L670)` |
| **REQ-104** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/storage/database.go:LogSink (L42)`, `src/storage/database.go:normalized (L73)`, `src/storage/database.go:Stats (L101)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:SetLogger (L178)`, `src/storage/database.go:saveInterval (L205)`, `src/storage/database.go:Save (L494)`, `src/storage/database.go:SaveIfDirty (L504)`, `src/storage/database.go:save (L510)`, `src/storage/database.go:Run (L635)`, `src/storage/database.go:Stats (L670)` |
| **REQ-105** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/storage/database.go:Config (L52)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:Path (L197)`, `src/storage/database.go:UpdateConfig (L614)`, `src/storage/database.go:Run (L635)` |
| **REQ-106** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/storage/database.go:Store (L135)`, `src/storage/database.go:Save (L494)` |
| **REQ-107** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:DefaultConfig (L84)`, `src/monitoring/monitoring.go:normalized (L117)`, `src/monitoring/monitoring.go:ScheduledModule (L268)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:UpdateConfig (L457)`, `src/monitoring/monitoring.go:Run (L492)`, `src/monitoring/monitoring.go:moduleInterval (L952)`, `src/monitoring/resources.go:ResourcesModule (L77)`, `src/monitoring/resources.go:Enabled (L116)`, `src/monitoring/resources.go:Interval (L126)`, `src/service/config.go:Config (L22)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go (file)` |
| **REQ-108** | `src/monitoring/resources.go (file)`, `src/monitoring/resources.go:ResourceReading (L44)`, `src/monitoring/resources.go:ResourceSampler (L61)`, `src/monitoring/resources.go:ResourcesModuleOptions (L67)`, `src/monitoring/resources.go:ResourcesModule (L77)`, `src/monitoring/resources.go:NewResourcesModule (L89)`, `src/monitoring/resources.go:Probe (L139)`, `src/monitoring/resources.go:clampPercent2 (L233)`, `src/service/supervisor.go:newProcResourceSampler (L145)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **REQ-109** | `src/monitoring/resources.go (file)`, `src/monitoring/resources.go:MetricPoint (L26)`, `src/monitoring/resources.go:HistoryStore (L35)`, `src/monitoring/resources.go:ResourcesModuleOptions (L67)`, `src/monitoring/resources.go:ResourcesModule (L77)`, `src/monitoring/resources.go:NewResourcesModule (L89)`, `src/monitoring/resources.go:Probe (L139)`, `src/service/supervisor.go:RecordBatch (L119)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **REQ-110** | `src/monitoring/monitoring.go:Sample (L189)`, `src/monitoring/monitoring.go:cloneSample (L206)`, `src/monitoring/monitoring.go:ModuleStatus (L230)`, `src/monitoring/monitoring.go:Snapshot (L245)`, `src/monitoring/monitoring.go:RunnerOptions (L352)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:History (L430)`, `src/monitoring/monitoring.go:RunOnce (L603)`, `src/monitoring/monitoring.go:runModule (L622)`, `src/monitoring/monitoring.go:Snapshot (L888)`, `src/monitoring/monitoring.go:durationToSeconds (L974)`, `src/monitoring/resources.go:MetricPoint (L26)`, `src/monitoring/resources.go:HistoryStore (L35)`, `src/monitoring/resources.go:ResourcesModule (L77)`, `src/monitoring/resources.go:Probe (L139)`, `src/service/supervisor.go:Query (L128)`, `src/service/supervisor.go:MonitoringHistory (L707)` |
| **REQ-111** | `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:Runner (L365)`, `src/monitoring/monitoring.go:UpdateConfig (L457)`, `src/monitoring/monitoring.go:Run (L492)`, `src/monitoring/resources.go:ResourcesModule (L77)`, `src/monitoring/resources.go:Enabled (L116)`, `src/monitoring/resources.go:Interval (L126)`, `src/monitoring/resources.go:Probe (L139)` |
| **REQ-112** | `src/service/supervisor.go:MonitoringHistory (L707)`, `src/web/history.go (file)`, `src/web/history.go:HistoryResponse (L95)`, `src/web/history.go:handleMonitoringHistory (L185)`, `src/web/history.go:parseHistoryQuery (L207)`, `src/web/history.go:parseHistoryTimestamp (L282)`, `src/web/rest_server.go:StatusProvider (L60)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **REQ-113** | `src/service/supervisor.go:MonitoringHistory (L707)`, `src/web/history.go (file)`, `src/web/history.go:HistoryMetricStats (L38)`, `src/web/history.go:HistorySeriesSummary (L49)`, `src/web/history.go:HistoryBucket (L61)`, `src/web/history.go:HistorySummary (L75)`, `src/web/history.go:HistoryRawCounts (L85)`, `src/web/history.go:HistoryResponse (L95)`, `src/web/history.go:handleMonitoringHistory (L185)`, `src/web/history.go:BuildHistoryResponse (L315)`, `src/web/history.go:roundHistory2 (L432)`, `src/web/rest_server.go:StatusProvider (L60)`, `src/web/rest_server.go:NewRESTHandler (L101)` |
| **REQ-114** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:renderHistoryChart (L1423)` |
| **REQ-115** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:updateHistoryControlsUI (L1249)`, `src/web/assets/app.js:fetchHistory (L1614)`, `src/web/assets/app.js:initHistoryControls (L1850)` |
| **REQ-116** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:showBucketTooltip (L1338)`, `src/web/assets/app.js:initHistoryControls (L1850)` |
| **REQ-117** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:updateHistoryControlsUI (L1249)`, `src/web/assets/app.js:fetchHistory (L1614)`, `src/web/assets/app.js:getZoomAnchorRatio (L1731)`, `src/web/assets/app.js:applyZoomRange (L1748)`, `src/web/assets/app.js:zoomByFactor (L1781)`, `src/web/assets/app.js:panHistoryByRatio (L1805)`, `src/web/assets/app.js:initHistoryControls (L1850)` |
| **REQ-118** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:Run (L634)`, `src/alerting/engine.go:EnqueueLifecycle (L657)`, `src/alerting/engine.go:handleLifecycleRequest (L714)`, `src/alerting/engine.go:NotifyLifecycle (L741)`, `src/alerting/engine.go:formatLifecycleMessage (L1280)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Run (L417)` |
| **REQ-119** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:Run (L634)`, `src/alerting/engine.go:EnqueueLifecycle (L657)`, `src/alerting/engine.go:handleLifecycleRequest (L714)`, `src/alerting/engine.go:NotifyLifecycle (L741)`, `src/alerting/engine.go:formatLifecycleMessage (L1280)`, `src/service/supervisor.go (file)` |
| **REQ-120** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:Run (L634)`, `src/alerting/engine.go:EnqueueLifecycleWait (L685)`, `src/alerting/engine.go:handleLifecycleRequest (L714)`, `src/alerting/engine.go:NotifyLifecycle (L741)`, `src/alerting/engine.go:formatLifecycleMessage (L1280)`, `src/service/supervisor.go (file)` |
| **REQ-121** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:Engine (L264)`, `src/alerting/engine.go:Run (L634)`, `src/alerting/engine.go:NotifyLifecycle (L741)`, `src/alerting/engine.go:deliverNotification (L1020)`, `src/alerting/engine.go:formatLifecycleMessage (L1280)`, `src/alerting/engine.go:isLifecycleEvent (L1298)`, `src/alerting/engine.go:clampLifecyclePriority (L1304)`, `src/alerting/engine.go:collectAlertingSecrets (L1316)`, `src/alerting/webpush.go:Send (L783)` |
| **REQ-122** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:maybeEmitForegroundFallback (L771)` |
| **REQ-123** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/service/config.go:Config (L22)`, `src/service/config.go:DefaultConfig (L44)`, `src/service/config.go:Validate (L156)`, `src/updater/updater.go (file)`, `src/updater/updater.go:Config (L75)`, `src/updater/updater.go:DefaultConfig (L85)`, `src/updater/updater.go:normalized (L94)`, `src/updater/updater.go:New (L176)`, `src/updater/updater.go:UpdateConfig (L357)` |
| **REQ-124** | `src/service/supervisor.go (file)`, `src/updater/updater.go (file)`, `src/updater/updater.go:Options (L109)`, `src/updater/updater.go:Result (L132)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:New (L176)`, `src/updater/updater.go:EscapeModulePath (L253)`, `src/updater/updater.go:VersionTuple (L272)`, `src/updater/updater.go:CompareVersions (L292)`, `src/updater/updater.go:trimVersion (L316)`, `src/updater/updater.go:effectiveInterval (L371)`, `src/updater/updater.go:LatestURL (L387)`, `src/updater/updater.go:FetchLatestVersion (L397)`, `src/updater/updater.go:classifyNetworkError (L443)`, `src/updater/updater.go:CheckAndUpdate (L481)`, `src/updater/updater.go:Run (L611)` |
| **REQ-125** | `src/updater/updater.go:LogSink (L54)`, `src/updater/updater.go:Options (L109)`, `src/updater/updater.go:Result (L132)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:CheckAndUpdate (L481)`, `src/updater/updater.go:checkDirWritable (L675)` |
| **REQ-126** | `src/updater/updater.go (file)`, `src/updater/updater.go:CommandRunner (L69)`, `src/updater/updater.go:Options (L109)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:New (L176)`, `src/updater/updater.go:ResolveGoBinary (L462)`, `src/updater/updater.go:CheckAndUpdate (L481)`, `src/updater/updater.go:buildInstallEnv (L691)`, `src/updater/updater.go:defaultCommandRunner (L705)` |
| **REQ-127** | `src/updater/updater.go:Options (L109)`, `src/updater/updater.go:Result (L132)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:CheckAndUpdate (L481)`, `src/updater/updater.go:verifyStagedBinary (L655)`, `src/updater/updater.go:replaceBinariesAtomic (L724)`, `src/updater/updater.go:stageTempBinary (L764)` |
| **REQ-128** | `src/updater/updater.go:LogSink (L54)`, `src/updater/updater.go:Result (L132)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:CheckAndUpdate (L481)`, `src/updater/updater.go:Run (L611)`, `src/updater/updater.go:replaceBinariesAtomic (L724)` |
| **REQ-129** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/service/supervisor.go:AutoUpdater (L695)`, `src/updater/updater.go:CommandRunner (L69)`, `src/updater/updater.go:Config (L75)`, `src/updater/updater.go:Updater (L147)`, `src/updater/updater.go:SetLogger (L328)`, `src/updater/updater.go:Config (L346)`, `src/updater/updater.go:UpdateConfig (L357)`, `src/updater/updater.go:CheckAndUpdate (L481)`, `src/updater/updater.go:Run (L611)`, `src/updater/updater.go:defaultCommandRunner (L705)` |
| **REQ-130** | `src/alerting/engine.go (file)`, `src/alerting/engine.go:EnqueueLifecycleWait (L685)`, `src/alerting/engine.go:NotifyLifecycle (L741)`, `src/alerting/engine.go:isLifecycleEvent (L1298)`, `src/alerting/webpush.go:Send (L783)`, `src/service/supervisor.go (file)`, `src/service/supervisor.go:Run (L417)` |
| **REQ-131** | `src/service/supervisor.go (file)`, `src/service/supervisor.go:Supervisor (L205)`, `src/service/supervisor.go:Run (L417)`, `src/updater/updater.go:Result (L132)`, `src/updater/updater.go:Run (L611)` |
| **REQ-132** | `src/web/assets/app.js (file)` |
| **REQ-133** | `src/cli/config.go:schema (L51)`, `src/monitoring/dns.go:DNSModule (L43)`, `src/monitoring/dns.go:Enabled (L96)`, `src/monitoring/dns.go:Interval (L106)`, `src/monitoring/http_tls.go:HTTPTLSModule (L47)`, `src/monitoring/http_tls.go:Enabled (L96)`, `src/monitoring/http_tls.go:Interval (L106)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:DefaultConfig (L84)`, `src/monitoring/monitoring.go:normalized (L117)`, `src/monitoring/systemd_units.go:SystemdUnitsModule (L23)`, `src/monitoring/systemd_units.go:Enabled (L79)`, `src/monitoring/systemd_units.go:Interval (L89)` |
| **REQ-134** | `src/monitoring/checks_config.go:SystemdUnitCheck (L31)`, `src/monitoring/checks_config.go:HTTPTLSCheck (L42)`, `src/monitoring/checks_config.go:DNSCheck (L59)`, `src/monitoring/checks_config.go:ChecksSpec (L73)`, `src/monitoring/checks_config.go:LoadChecksFile (L174)`, `src/monitoring/checks_config.go:ParseChecksJSON (L208)`, `src/monitoring/checks_config.go:ValidateAndNormalize (L238)`, `src/monitoring/monitoring.go:Config (L48)`, `src/service/config.go:ResolveChecksFile (L74)` |
| **REQ-135** | `src/monitoring/certificates.go:Probe (L179)`, `src/monitoring/certificates.go:ProbeAll (L190)`, `src/monitoring/disk.go:Probe (L155)`, `src/monitoring/disk.go:ProbeAll (L166)`, `src/monitoring/dns.go:Probe (L130)`, `src/monitoring/dns.go:ProbeAll (L141)`, `src/monitoring/files.go:Probe (L133)`, `src/monitoring/files.go:ProbeAll (L144)`, `src/monitoring/http_tls.go:Probe (L130)`, `src/monitoring/http_tls.go:ProbeAll (L141)`, `src/monitoring/monitoring.go:ModuleStatus (L230)`, `src/monitoring/monitoring.go:MultiProbeModule (L276)`, `src/monitoring/monitoring.go:runModule (L622)`, `src/monitoring/monitoring.go:runMultiModule (L666)`, `src/monitoring/monitoring.go:publishSample (L717)`, `src/monitoring/monitoring.go:probeMultiIsolated (L735)`, `src/monitoring/monitoring.go:aggregateSamples (L783)`, `src/monitoring/network.go:Probe (L198)`, `src/monitoring/network.go:ProbeAll (L209)`, `src/monitoring/ntp.go:Probe (L174)`, `src/monitoring/ntp.go:ProbeAll (L185)`, `src/monitoring/sockets.go:Probe (L136)`, `src/monitoring/sockets.go:ProbeAll (L147)`, `src/monitoring/sysctl.go:Probe (L124)`, `src/monitoring/sysctl.go:ProbeAll (L135)`, `src/monitoring/systemd_units.go:Probe (L115)`, `src/monitoring/systemd_units.go:ProbeAll (L126)` |
| **REQ-136** | `src/monitoring/checks_config.go:SystemdUnitCheck (L31)`, `src/monitoring/checks_config.go:ValidateAndNormalize (L238)`, `src/monitoring/checks_config.go:validateSystemdUnits (L274)`, `src/monitoring/systemd_units.go:SystemdUnitsModule (L23)`, `src/monitoring/systemd_units.go:SystemdUnitsModuleOptions (L34)`, `src/monitoring/systemd_units.go:NewSystemdUnitsModule (L46)`, `src/monitoring/systemd_units.go:Probe (L115)`, `src/monitoring/systemd_units.go:ProbeAll (L126)`, `src/monitoring/systemd_units.go:probeOne (L145)` |
| **REQ-137** | `src/monitoring/checks_config.go:HTTPTLSCheck (L42)`, `src/monitoring/checks_config.go:ValidateAndNormalize (L238)`, `src/monitoring/checks_config.go:validateHTTPTLS (L304)`, `src/monitoring/http_tls.go:HTTPDialFunc (L31)`, `src/monitoring/http_tls.go:HTTPTLSModuleOptions (L36)`, `src/monitoring/http_tls.go:HTTPTLSModule (L47)`, `src/monitoring/http_tls.go:NewHTTPTLSModule (L62)`, `src/monitoring/http_tls.go:Probe (L130)`, `src/monitoring/http_tls.go:ProbeAll (L141)`, `src/monitoring/http_tls.go:probeOne (L158)`, `src/monitoring/http_tls.go:readHTTP1Response (L355)`, `src/monitoring/http_tls.go:readChunkedBounded (L415)` |
| **REQ-138** | `src/monitoring/checks_config.go:HTTPTLSCheck (L42)`, `src/monitoring/checks_config.go:ValidateAndNormalize (L238)`, `src/monitoring/checks_config.go:validateHTTPTLS (L304)`, `src/monitoring/http_tls.go:HTTPDialFunc (L31)`, `src/monitoring/http_tls.go:HTTPTLSModuleOptions (L36)`, `src/monitoring/http_tls.go:HTTPTLSModule (L47)`, `src/monitoring/http_tls.go:NewHTTPTLSModule (L62)`, `src/monitoring/http_tls.go:ProbeAll (L141)`, `src/monitoring/http_tls.go:probeOne (L158)` |
| **REQ-139** | `src/monitoring/checks_config.go:DNSCheck (L59)`, `src/monitoring/checks_config.go:ValidateAndNormalize (L238)`, `src/monitoring/checks_config.go:validateDNS (L378)`, `src/monitoring/checks_config.go:normalizeHostPort (L728)`, `src/monitoring/dns.go:DNSLookupFunc (L22)`, `src/monitoring/dns.go:DNSDialFunc (L27)`, `src/monitoring/dns.go:DNSModuleOptions (L32)`, `src/monitoring/dns.go:DNSModule (L43)`, `src/monitoring/dns.go:NewDNSModule (L58)`, `src/monitoring/dns.go:Probe (L130)`, `src/monitoring/dns.go:ProbeAll (L141)`, `src/monitoring/dns.go:probeOne (L158)` |
| **REQ-140** | `src/monitoring/certificates.go:UpdateChecks (L152)`, `src/monitoring/checks_config.go:ChecksSpec (L73)`, `src/monitoring/checks_config.go:Clone (L91)`, `src/monitoring/checks_config.go:LoadChecksFile (L174)`, `src/monitoring/disk.go:UpdateChecks (L143)`, `src/monitoring/dns.go:DNSModule (L43)`, `src/monitoring/dns.go:UpdateChecks (L118)`, `src/monitoring/files.go:UpdateChecks (L121)`, `src/monitoring/http_tls.go:HTTPTLSModule (L47)`, `src/monitoring/http_tls.go:UpdateChecks (L118)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:ConfigurableModule (L283)`, `src/monitoring/monitoring.go:UpdateConfig (L457)`, `src/monitoring/network.go:UpdateChecks (L186)`, `src/monitoring/ntp.go:UpdateChecks (L158)`, `src/monitoring/sockets.go:UpdateChecks (L124)`, `src/monitoring/sysctl.go:UpdateChecks (L112)`, `src/monitoring/systemd_units.go:SystemdUnitsModule (L23)`, `src/monitoring/systemd_units.go:UpdateChecks (L101)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **REQ-141** | `src/monitoring/monitoring.go:ModuleStatus (L230)`, `src/web/assets/app.js (file)` |
| **REQ-142** | `src/cli/config.go:schema (L51)`, `src/monitoring/disk.go:DiskModule (L57)`, `src/monitoring/disk.go:Enabled (L121)`, `src/monitoring/disk.go:Interval (L131)`, `src/monitoring/monitoring.go:DefaultConfig (L84)`, `src/monitoring/monitoring.go:normalized (L117)`, `src/monitoring/network.go:NetworkModule (L76)`, `src/monitoring/network.go:Enabled (L164)`, `src/monitoring/network.go:Interval (L174)`, `src/monitoring/sockets.go:SocketsModule (L56)`, `src/monitoring/sockets.go:Enabled (L102)`, `src/monitoring/sockets.go:Interval (L112)`, `src/monitoring/sysctl.go:SysctlModule (L44)`, `src/monitoring/sysctl.go:Enabled (L90)`, `src/monitoring/sysctl.go:Interval (L100)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **REQ-143** | `src/monitoring/checks_config.go:validateSockets (L432)`, `src/monitoring/checks_config.go:validateNetwork (L472)`, `src/monitoring/checks_config.go:validateSysctl (L520)`, `src/monitoring/checks_config.go:validateDisk (L566)`, `src/monitoring/disk.go:DiskCheck (L23)`, `src/monitoring/network.go:NetworkCheck (L30)`, `src/monitoring/sockets.go:SocketCheck (L27)`, `src/monitoring/sysctl.go:SysctlCheck (L24)` |
| **REQ-144** | `src/monitoring/checks_config.go:validateSockets (L432)`, `src/monitoring/sockets.go:SocketCheck (L27)`, `src/monitoring/sockets.go:SocketsModuleOptions (L40)`, `src/monitoring/sockets.go:SocketsModule (L56)`, `src/monitoring/sockets.go:NewSocketsModule (L70)`, `src/monitoring/sockets.go:Probe (L136)`, `src/monitoring/sockets.go:ProbeAll (L147)`, `src/monitoring/sockets.go:evaluateSocketCheck (L202)`, `src/monitoring/sockets.go:readProcListeners (L321)`, `src/monitoring/sockets.go:parseProcNetTable (L365)` |
| **REQ-145** | `src/monitoring/checks_config.go:validateNetwork (L472)`, `src/monitoring/network.go:NetworkCheck (L30)`, `src/monitoring/network.go:InterfaceInfo (L43)`, `src/monitoring/network.go:InterfaceProvider (L52)`, `src/monitoring/network.go:NetworkModuleOptions (L57)`, `src/monitoring/network.go:NetworkModule (L76)`, `src/monitoring/network.go:NewNetworkModule (L91)`, `src/monitoring/network.go:DefaultInterfaceProvider (L118)`, `src/monitoring/network.go:Probe (L198)`, `src/monitoring/network.go:ProbeAll (L209)`, `src/monitoring/network.go:evaluateInterfaceCheck (L315)`, `src/monitoring/network.go:evaluateRouteCheck (L372)`, `src/monitoring/network.go:readProcRoutes (L442)` |
| **REQ-146** | `src/monitoring/checks_config.go:validateSysctl (L520)`, `src/monitoring/sysctl.go:SysctlCheck (L24)`, `src/monitoring/sysctl.go:SysctlModuleOptions (L34)`, `src/monitoring/sysctl.go:SysctlModule (L44)`, `src/monitoring/sysctl.go:NewSysctlModule (L58)`, `src/monitoring/sysctl.go:Probe (L124)`, `src/monitoring/sysctl.go:ProbeAll (L135)`, `src/monitoring/sysctl.go:probeOne (L153)`, `src/monitoring/sysctl.go:resolveSysctlPaths (L265)` |
| **REQ-147** | `src/monitoring/checks_config.go:validateDisk (L566)`, `src/monitoring/disk.go:DiskCheck (L23)`, `src/monitoring/disk.go:DiskUsage (L34)`, `src/monitoring/disk.go:DiskStatFunc (L42)`, `src/monitoring/disk.go:DiskModuleOptions (L47)`, `src/monitoring/disk.go:DiskModule (L57)`, `src/monitoring/disk.go:NewDiskModule (L71)`, `src/monitoring/disk.go:DefaultDiskStat (L94)`, `src/monitoring/disk.go:Probe (L155)`, `src/monitoring/disk.go:ProbeAll (L166)`, `src/monitoring/disk.go:probeOne (L183)` |
| **REQ-148** | `src/cli/config.go:schema (L51)`, `src/monitoring/files.go:FilesModule (L59)`, `src/monitoring/files.go:Enabled (L99)`, `src/monitoring/files.go:Interval (L109)`, `src/monitoring/monitoring.go:DefaultConfig (L84)`, `src/monitoring/monitoring.go:normalized (L117)`, `src/monitoring/ntp.go:NTPModule (L59)`, `src/monitoring/ntp.go:Enabled (L136)`, `src/monitoring/ntp.go:Interval (L146)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **REQ-149** | `src/monitoring/checks_config.go:validateNTP (L596)`, `src/monitoring/checks_config.go:validateFiles (L611)`, `src/monitoring/files.go:JSONFieldAssertion (L26)`, `src/monitoring/files.go:FileCheck (L37)`, `src/monitoring/ntp.go:NTPCheck (L27)` |
| **REQ-150** | `src/monitoring/checks_config.go:validateNTP (L596)`, `src/monitoring/ntp.go:NTPCheck (L27)`, `src/monitoring/ntp.go:NTPClockStatus (L35)`, `src/monitoring/ntp.go:NTPStatusFunc (L44)`, `src/monitoring/ntp.go:NTPModuleOptions (L49)`, `src/monitoring/ntp.go:NTPModule (L59)`, `src/monitoring/ntp.go:NewNTPModule (L73)`, `src/monitoring/ntp.go:DefaultNTPStatus (L99)`, `src/monitoring/ntp.go:Probe (L174)`, `src/monitoring/ntp.go:ProbeAll (L185)` |
| **REQ-151** | `src/monitoring/checks_config.go:validateFiles (L611)`, `src/monitoring/files.go:JSONFieldAssertion (L26)`, `src/monitoring/files.go:FileCheck (L37)`, `src/monitoring/files.go:FilesModuleOptions (L50)`, `src/monitoring/files.go:FilesModule (L59)`, `src/monitoring/files.go:NewFilesModule (L72)`, `src/monitoring/files.go:Probe (L133)`, `src/monitoring/files.go:ProbeAll (L144)`, `src/monitoring/files.go:probeOne (L161)`, `src/monitoring/files.go:probeJSONStatus (L300)`, `src/monitoring/files.go:lookupDotField (L427)`, `src/monitoring/files.go:parseJSONTimestamp (L446)`, `src/monitoring/files.go:jsonScalarEqual (L469)` |
| **REQ-152** | `src/cli/config.go:schema (L51)`, `src/cli/config.go:LoadServiceConfig (L820)`, `src/monitoring/certificates.go:CertificatesModuleOptions (L63)`, `src/monitoring/certificates.go:CertificatesModule (L75)`, `src/monitoring/certificates.go:NewCertificatesModule (L91)`, `src/monitoring/certificates.go:Enabled (L130)`, `src/monitoring/certificates.go:Interval (L140)`, `src/monitoring/certificates.go:UpdateConfig (L164)`, `src/monitoring/monitoring.go:Config (L48)`, `src/monitoring/monitoring.go:DefaultConfig (L84)`, `src/monitoring/monitoring.go:normalized (L117)`, `src/monitoring/monitoring.go:ConfigAwareModule (L290)`, `src/service/config.go:Validate (L156)`, `src/service/supervisor.go:NewSupervisor (L243)` |
| **REQ-153** | `src/monitoring/certificates.go:CertificateCheck (L48)`, `src/monitoring/checks_config.go:validateCertificates (L657)` |
| **REQ-154** | `src/monitoring/certificates.go (file)`, `src/monitoring/certificates.go:CertDialFunc (L42)`, `src/monitoring/certificates.go:CertificateCheck (L48)`, `src/monitoring/certificates.go:CertificatesModuleOptions (L63)`, `src/monitoring/certificates.go:CertificatesModule (L75)`, `src/monitoring/certificates.go:NewCertificatesModule (L91)`, `src/monitoring/certificates.go:Probe (L179)`, `src/monitoring/certificates.go:ProbeAll (L190)`, `src/monitoring/certificates.go:probeOne (L211)`, `src/monitoring/certificates.go:probeTLS (L229)`, `src/monitoring/certificates.go:classifyCertificate (L383)`, `src/monitoring/certificates.go:certErrorSample (L457)`, `src/monitoring/certificates.go:buildCertInfo (L504)`, `src/monitoring/monitoring.go:CertificateInfo (L171)`, `src/monitoring/monitoring.go:Sample (L189)` |
| **REQ-155** | `src/monitoring/certificates.go (file)`, `src/monitoring/certificates.go:CertificateCheck (L48)`, `src/monitoring/certificates.go:CertificatesModuleOptions (L63)`, `src/monitoring/certificates.go:CertificatesModule (L75)`, `src/monitoring/certificates.go:NewCertificatesModule (L91)`, `src/monitoring/certificates.go:Probe (L179)`, `src/monitoring/certificates.go:ProbeAll (L190)`, `src/monitoring/certificates.go:probeOne (L211)`, `src/monitoring/certificates.go:probePEMFile (L309)`, `src/monitoring/certificates.go:classifyCertificate (L383)`, `src/monitoring/certificates.go:certErrorSample (L457)`, `src/monitoring/certificates.go:buildCertInfo (L504)`, `src/monitoring/monitoring.go:CertificateInfo (L171)`, `src/monitoring/monitoring.go:Sample (L189)` |
| **REQ-156** | `src/alerting/engine.go:ProcessSample (L834)`, `src/alerting/engine.go:isExpiredCertificateSample (L1368)` |
| **REQ-157** | `src/monitoring/monitoring.go:CertificateInfo (L171)`, `src/web/assets/app.js (file)`, `src/web/assets/app.js:renderCertificates (L830)` |
| **REQ-158** | `src/alerting/engine.go:testNotificationTitle (L60)`, `src/alerting/engine.go:SendTestNotification (L523)`, `src/alerting/webpush.go:ErrWebPushSubscriptionMissing (L69)`, `src/alerting/webpush.go:subscription (L236)`, `src/service/supervisor.go:SendTestNotification (L628)`, `src/web/assets/app.js:handlePushTestClick (L704)`, `src/web/rest_server.go:testNotificationSender (L80)`, `src/web/rest_server.go:NewRESTHandler (L101)`, `src/web/rest_server.go:handleTestNotification (L247)` |
| **REQ-159** | `src/alerting/engine.go:TestNotificationResult (L482)`, `src/alerting/engine.go:Complete (L495)`, `src/alerting/engine.go:Channels (L504)`, `src/alerting/engine.go:SendTestNotification (L523)`, `src/alerting/pushover.go:PushoverTestFailure (L120)`, `src/alerting/webpush.go:ErrWebPushSubscriptionMissing (L69)`, `src/alerting/webpush.go:unsubscribe (L405)`, `src/alerting/webpush.go:webPushHTTPError (L736)`, `src/alerting/webpush.go:WebPushTestFailure (L755)`, `src/service/supervisor.go:SendTestNotification (L628)`, `src/web/assets/app.js:handlePushTestClick (L704)`, `src/web/assets/app.js:formatTestNotificationResult (L750)`, `src/web/rest_server.go:testNotificationResponse (L87)`, `src/web/rest_server.go:handleTestNotification (L247)` |
| **REQ-160** | `src/web/assets/app.js:updatePushControlsUI (L520)`, `src/web/assets/app.js:handlePushTestClick (L704)`, `src/web/assets/app.js:formatTestNotificationResult (L750)` |
| **REQ-161** | `src/alerting/engine.go:SendTestNotification (L523)`, `src/web/assets/app.js:handlePushTestClick (L704)`, `src/web/rest_server.go:handleTestNotification (L247)` |
| **REQ-162** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:isAuthStatus (L50)`, `src/web/assets/app.js:showAuthBanner (L59)`, `src/web/assets/app.js:initAuthBanner (L94)` |
| **REQ-163** | `src/web/assets/app.js (file)`, `src/web/assets/app.js:hideAuthBanner (L83)` |
| **REQ-164** | `src/web/assets/sw.js (file)` |
| **TST-003** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-004** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-009** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
| **TST-014** | `src/cli/management_test.go:TestManagementCommands (L17)` |
| **TST-024** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
| **TST-028** | `src/cli/management_test.go:TestDisplayWidthAndVersionTuples (L97)` |
