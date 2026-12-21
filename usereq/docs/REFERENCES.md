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
    │   ├── management_test.go
    │   ├── management.go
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

## `src/alerting/engine.go` (Go, 1402L, 61 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`alerting`|mod|priv|1-81|||
|`alerting.testNotificationTitle`|const|priv|60|Title the Send Test Notification payload on both Pushover and Web Push.|REQ-158|
|`LogSink`|iface|pub|77-81|Decouple alerting logging from the concrete supervisor syslog logger.|CTN-020, DES-122|
|`Config`|struct|pub|87-100|Carry hysteresis thresholds, anti-flood intervals, rate caps, Pushover, and Web Push settings.|PRJ-015, CTN-020, DES-122, REQ-075, REQ-076, REQ-077, REQ-087, REQ-089, REQ-090, REQ-091|
|`DefaultConfig`|fn|pub|107-122|Construct default alerting runtime settings.|REQ-075, REQ-076, REQ-077, REQ-089|
|`PushoverConfigured`|method|pub|129-131|Indicate Pushover credential readiness without exposing secret values.|CTN-020, REQ-086, REQ-088|
|`normalized`|method|priv|135-164|Normalize unset positive-only numeric fields and default Web Push subject to safe schema defaults.|REQ-075, REQ-076, REQ-077, REQ-089|
|`AlertKeySnapshot`|struct|pub|170-181|Expose per-key hysteresis counters and state without credentials.|CTN-020, DES-122, REQ-088|
|`Event`|struct|pub|187-197|Capture one recent alert evaluation/delivery outcome for observability.|CTN-020, DES-122, REQ-086, REQ-088|
|`Snapshot`|struct|pub|203-221|Represent point-in-time alerting configuration summary, active alerts, and recent events.|CTN-020, DES-122, DES-126, REQ-088|
|`EngineOptions`|struct|pub|227-236|Configure alerting rules, Pushover client, Web Push client/store, event buffer capacity, and test hooks.|DES-122, DES-123, DES-127, DES-128|
|`keyState`|struct|priv|238-251|||
|`lifecycleRequest`|struct|priv|253-258|||
|`Engine`|struct|pub|264-283|Execute alert state evaluation, lifecycle notification dispatch, and parallel Pushover + Web Push delivery inside THR:main#alerting.|PRJ-015, PRJ-019, CTN-018, CTN-020, CTN-021, DES-122, DES-123, DES-127, DES-128, DES-129, DES-143, REQ-081, REQ-082, REQ-083, REQ-084, REQ-085, REQ-086, REQ-087, REQ-091, REQ-092, REQ-093, REQ-094, REQ-118, REQ-119, REQ-120, REQ-121|
|`NewEngine`|fn|pub|291-344|Create a new alerting Engine with Pushover and Web Push support.|DES-122, DES-123, DES-127, DES-128, REQ-091|
|`SetLogger`|method|pub|351-355|Replace the alerting engine log sink under mutex.|DES-122, REQ-087|
|`UpdateConfig`|method|pub|362-389|Update alerting configuration without restarting the process.|DES-122, DES-127, REQ-075, REQ-076, REQ-077, REQ-087, REQ-089, REQ-090, REQ-091|
|`newStore`|const|priv|370|||
|`loadErr`|const|priv|371|||
|`WebPushConfig`|method|pub|396-422|Return active Web Push enabled state, VAPID public key, subject, and subscriber count.|CTN-020, REQ-092|
|`SubscribeWebPush`|method|pub|430-455|Register or update a Web Push subscription in the engine's store.|CTN-020, DES-127, REQ-093|
|`UnsubscribeWebPush`|method|pub|463-476|Unregister a Web Push subscription by endpoint URL.|DES-127, REQ-093|
|`TestNotificationResult`|struct|pub|482-488|Carry Pushover and Web Push delivery counts plus sanitized failure summaries for the test response.|CTN-020, REQ-159|
|`Complete`|method|pub|495-497|Indicate full acceptance across all attempted Pushover and Web Push channels.|REQ-159|
|`Channels`|method|pub|504-513|Name the accepting channels ("pushover", "webpush") for the dashboard feedback.|REQ-159|
|`SendTestNotification`|method|pub|523-626|Fan out a dashboard test notification through the production Pushover and Web Push clients without recording an alert.|CTN-020, DES-129, DES-169, REQ-085, REQ-158, REQ-159, REQ-161|
|`result`|const|priv|524|||
|`Run`|method|pub|634-648|Run the supervised alerting consumer loop inside THR:main#alerting.|PRJ-015, PRJ-019, DES-122, DES-125, DES-143, REQ-081, REQ-085, REQ-087, REQ-118, REQ-119, REQ-120, REQ-121|
|`EnqueueLifecycle`|method|pub|657-675|Enqueue an asynchronous startup, reload, or shutdown lifecycle notification.|PRJ-019, DES-143, REQ-118, REQ-119|
|`EnqueueLifecycleWait`|method|pub|685-710|Enqueue a bounded synchronous lifecycle notification processed inside THR:main#alerting.|PRJ-019, DES-143, DES-148, REQ-120, REQ-130|
|`handleLifecycleRequest`|method|priv|714-732|Execute one queued lifecycle notification inside THR:main#alerting while honoring both worker and caller cancellation.|DES-143, REQ-118, REQ-119, REQ-120|
|`cancel`|const|priv|723|||
|`NotifyLifecycle`|method|pub|741-808|Dispatch one service lifecycle notification bypassing hysteresis, cooldown, hourly rate caps, and AlertKeySnapshot state.|PRJ-019, PRJ-020, CTN-020, DES-143, DES-148, REQ-118, REQ-119, REQ-120, REQ-121, REQ-130|
|`wpSubs`|const|priv|759|||
|`pendingNotification`|struct|priv|810-826|||
|`ProcessSample`|method|pub|834-922|Evaluate one monitoring sample and perform exclusive Pushover delivery when triggered.|PRJ-015, PRJ-024, CTN-020, DES-122, DES-167, REQ-081, REQ-082, REQ-083, REQ-084, REQ-085, REQ-086, REQ-156|
|`toSend`|const|priv|848|||
|`logLevel`|const|priv|849|||
|`logArgs`|const|priv|850|||
|`planNotificationLocked`|method|priv|926-1016|Decide whether a notification should be sent, skipped, or suppressed under cooldown and hourly rate cap.|CTN-020, REQ-083, REQ-084, REQ-086|
|`wpSubs`|const|priv|952|||
|`deliverNotification`|method|priv|1020-1173|Perform parallel outbound Pushover and Web Push delivery outside the mutex with fault isolation and secret redaction.|CTN-020, DES-123, DES-128, DES-129, DES-143, REQ-084, REQ-085, REQ-086, REQ-094, REQ-121|
|`errParts`|const|priv|1085|||
|`succeededChannels`|const|priv|1094|||
|`attemptedChannels`|const|priv|1101|||
|`Snapshot`|method|pub|1180-1249|Return point-in-time alerting status for REST API and Web UI consumers.|CTN-020, DES-122, DES-126, REQ-088|
|`transAt`|const|priv|1194|||
|`lastDeliveryAt`|const|priv|1220|||
|`formatMessage`|method|priv|1253-1276|Build a structured Pushover title and message body without credentials.|CTN-020, REQ-085|
|`b`|const|priv|1262|||
|`formatLifecycleMessage`|method|priv|1280-1294|Build a structured lifecycle notification title and message body without credentials.|CTN-020, DES-143, REQ-118, REQ-119, REQ-120, REQ-121|
|`b`|const|priv|1283|||
|`isLifecycleEvent`|fn|priv|1298-1300|Report whether eventType is a recognized service lifecycle notification type.|DES-143, DES-148, REQ-121, REQ-130|
|`clampLifecyclePriority`|fn|priv|1304-1312|Clamp Pushover priority for lifecycle notifications to <= 0 so emergency/high levels are never sent.|REQ-121|
|`collectAlertingSecrets`|fn|priv|1316-1325|Collect all active Pushover and Web Push secret strings for redaction.|CTN-020, DES-143, REQ-121|
|`ensureKeyLocked`|method|priv|1328-1340|Ensure a keyState entry exists in deterministic order while holding write lock.||
|`recordEventLocked`|method|priv|1344-1351|Append an Event to the bounded recent-events ring buffer while holding write lock.|DES-122|
|`pruneSentLocked`|method|priv|1355-1364|Remove delivery timestamps older than one hour from the sliding rate-limit window.|REQ-084|
|`isExpiredCertificateSample`|fn|priv|1368-1379|Report whether sample represents an expired X.509 certificate requiring distinct escalation.|DES-167, REQ-156|
|`sampleDetail`|fn|priv|1382-1387|Return the best non-empty diagnostic description from a Sample.||
|`emitLog`|fn|priv|1390-1402|Emit a log line safely when a LogSink is configured.||

## `src/alerting/pushover.go` (Go, 205L, 12 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`alerting`|mod|priv|2-38|||
|`PushoverMessage`|struct|pub|33-38|Carry Pushover notification title, message body, priority, and timestamp.|CTN-020, DES-123, REQ-085|
|`PushoverClient`|struct|pub|44-47|Encapsulate Pushover v1 HTTPS notification delivery with secret redaction.|PRJ-015, CTN-018, CTN-020, CTN-021, DES-122, DES-123, REQ-085, REQ-086|
|`NewPushoverClient`|fn|pub|56-69|Create a Pushover v1 HTTP client with bounded timeout.|CTN-018, CTN-021, DES-123, REQ-085|
|`Endpoint`|method|pub|76-78|Return the active Pushover endpoint URL used by this client.|CTN-021, DES-123|
|`RedactSecrets`|fn|pub|88-90|Scrub pushover-token and pushover-user values from error or log strings.|CTN-020, DES-123, REQ-086|
|`RedactSecretList`|fn|pub|99-112|Scrub Pushover tokens, VAPID private keys, and Web Push subscription secrets from text.|CTN-020, DES-123, DES-129, REQ-086|
|`PushoverTestFailure`|fn|pub|120-126|Reduce a PushoverClient.Send error to a credential-free status summary for test responses.|CTN-020, REQ-159|
|`status`|const|priv|121|||
|`pushoverAPIResponse`|struct|priv|128-132|||
|`Send`|method|pub|143-205|Deliver one alert notification over HTTPS POST application/x-www-form-urlencoded.|PRJ-015, CTN-018, CTN-020, CTN-021, DES-123, REQ-085, REQ-086|
|`apiResp`|const|priv|181|||

## `src/alerting/webpush.go` (Go, 849L, 42 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`alerting`|mod|priv|1-78|||
|`alerting.ErrSubscriptionGone`|const|pub|59|Sentinel error identifying an expired or unregistered Web Push subscription.|DES-128, REQ-094|
|`alerting.ErrWebPushDisabled`|const|pub|64|Sentinel error returned when attempting Web Push subscription management while disabled.|REQ-089, REQ-093|
|`alerting.ErrWebPushSubscriptionMissing`|const|pub|69|Identify a test notification that could not select a stored subscription.|REQ-158, REQ-159|
|`WebPushKeys`|struct|pub|75-78|Store browser PushSubscription key material (p256dh and auth).|CTN-020, DES-127, REQ-093|
|`WebPushSubscription`|struct|pub|84-89|Store one validated Web Push endpoint and its encryption keys.|CTN-020, DES-127, REQ-093|
|`WebPushPayload`|struct|pub|95-104|Carry structured alert title, body, tag, and metadata for Web Push delivery.|DES-128, REQ-094, REQ-098|
|`WebPushConfigSnapshot`|struct|pub|110-115|Expose enabled flag, VAPID public key, subject, and subscriber count without secrets.|CTN-020, REQ-092|
|`webPushStateDocument`|struct|priv|117-121|||
|`WebPushStore`|struct|pub|127-133|Persist and manage VAPID P-256 keys and deduplicated Web Push subscriptions.|CTN-018, CTN-020, DES-122, DES-127, REQ-090, REQ-091, REQ-093|
|`NewWebPushStore`|fn|pub|141-186|Create or load a WebPushStore backed by statePath (or in-memory when statePath is empty).|CTN-018, DES-127, REQ-090, REQ-091|
|`doc`|const|priv|151|||
|`StatePath`|method|pub|193-197|Return the store's persistence path.|DES-127, REQ-090|
|`PublicKey`|method|pub|204-208|Return the public VAPID applicationServerKey for browser PushManager.subscribe.|DES-127, REQ-092|
|`SubscriberCount`|method|pub|215-219|Return the count of stored Web Push subscriptions.|DES-127, REQ-088, REQ-092|
|`Subscriptions`|method|pub|226-232|Copy stored Web Push subscriptions safely under read lock.|DES-127, REQ-094|
|`subscription`|method|priv|236-245|Look up a stored subscription without exposing the other subscriptions.|REQ-158|
|`Secrets`|method|pub|252-268|Collect VAPID private key and subscription key secrets for log/error redaction.|CTN-020, DES-127|
|`keyPair`|method|priv|273-300|Construct the ECDSA P-256 private key from stored bytes for ES256 JWT signing.|CTN-018, DES-128|
|`ValidateWebPushSubscription`|fn|pub|308-329|Validate a browser Web Push subscription payload before persistence or delivery.|CTN-020, DES-127, REQ-093|
|`normalizeSubscription`|fn|priv|332-348|Normalize whitespace and canonical base64url encoding on a validated subscription.||
|`Subscribe`|method|pub|356-387|Register or update a Web Push subscription in the store.|DES-127, REQ-090, REQ-093|
|`Unsubscribe`|method|pub|395-401|Remove one Web Push subscription by endpoint URL.|DES-127, REQ-093|
|`unsubscribe`|method|priv|405-429|Remove one endpoint only if it still matches the expected subscription, when provided.|REQ-093, REQ-094, REQ-159|
|`RemoveEndpoints`|method|pub|437-475|Batch-remove expired Web Push subscriptions (e.g. HTTP 404/410 responses).|DES-127, REQ-094|
|`persistLocked`|method|priv|479-527|Persist VAPID keys and subscriptions atomically via temp file + chmod 0600 + fsync + rename.|DES-127, REQ-090|
|`BuildVAPIDAuthHeader`|fn|pub|539-581|Generate an RFC 8292 "vapid t=<jwt>, k=<pub>" Authorization header.|CTN-018, DES-128, REQ-094|
|`sig`|const|priv|575|||
|`EncryptWebPushPayload`|fn|pub|591-650|Encrypt a Web Push payload into an RFC 8188 aes128gcm HTTP body using Go stdlib crypto.|CTN-018, DES-128, REQ-094|
|`deriveAES128GCMKeys`|fn|priv|654-666|Derive the 16-byte AES-128 CEK and 12-byte GCM nonce per RFC 8291 Section 3.3-3.4.|CTN-018, DES-128|
|`hkdfExtractSHA256`|fn|priv|670-677|Compute RFC 5869 HKDF-Extract using HMAC-SHA-256.|CTN-018, DES-128|
|`hkdfExpandSHA256`|fn|priv|681-693|Compute RFC 5869 HKDF-Expand using HMAC-SHA-256.|CTN-018, DES-128|
|`prev`|const|priv|683|||
|`decodeBase64URL`|fn|priv|696-706|Decode base64url (with or without '=' padding) and standard base64 fallback.||
|`WebPushClient`|struct|pub|712-715|Encapsulate RFC 8292 VAPID signing and RFC 8291 aes128gcm HTTP delivery.|PRJ-015, CTN-018, CTN-020, DES-122, DES-128, REQ-085, REQ-094|
|`NewWebPushClient`|fn|pub|723-732|Create a pure-stdlib WebPushClient.|CTN-018, DES-128, REQ-094|
|`webPushHTTPError`|struct|priv|736-739|Preserve the provider status separately from its redacted response body.|REQ-094, REQ-159|
|`Error`|method|pub|743-748|Format the provider response for the existing alert delivery diagnostics.|REQ-094|
|`WebPushTestFailure`|fn|pub|755-771|Expose only the provider status and recognized reason codes for test requests.|CTN-020, REQ-159|
|`rejection`|const|priv|756|||
|`response`|const|priv|761|||
|`Send`|method|pub|783-849|Deliver one encrypted Web Push notification to a single browser subscription.|PRJ-015, PRJ-019, PRJ-020, CTN-018, CTN-020, DES-128, DES-143, DES-148, DES-169, REQ-085, REQ-094, REQ-121, REQ-130|

## `src/cli/config.go` (Go, 1085L, 36 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|1-38|||
|`cli.paramKind`|type|priv|24|||
|`parameter`|struct|priv|32-38|||
|`section`|struct|priv|40-43|||
|`schema`|const|priv|51||DES-010, DES-108, DES-166, REQ-042, REQ-054, REQ-055, REQ-056, REQ-057, REQ-074, REQ-075, REQ-076, REQ-077, REQ-089, REQ-090, REQ-099, REQ-100, REQ-107, REQ-123, REQ-133, REQ-142, REQ-148, REQ-152, CTN-017, CTN-021|
|`asInt`|fn|priv|484-499|Convert an integer or integral float64 JSON value to int.|DES-108|
|`isDefault`|method|priv|503-512|Check whether a raw value equals the parameter schema default.|DES-101, DES-108, REQ-049, REQ-050|
|`validateValue`|method|priv|516-538|Validate one JSON-decoded parameter value against schema constraints.|DES-108, REQ-053, REQ-054, REQ-055, REQ-056, REQ-057|
|`parseCLIValue`|method|priv|542-560|Parse one CLI string value into the parameter schema type.|DES-108, REQ-017, REQ-054, REQ-055, REQ-056, REQ-057|
|`compact`|fn|priv|564-571|Encode one JSON value without HTML escaping.|REQ-016|
|`buf`|const|priv|565|||
|`jsonType`|fn|priv|575-590|Name the JSON type in a validation error.|REQ-023|
|`sectionNames`|fn|priv|594-600|List valid configuration sections in schema order.|DES-010|
|`names`|const|priv|595|||
|`names`|method|priv|604-610|List valid parameter names for a section.|DES-010|
|`names`|const|priv|605|||
|`unknown`|fn|priv|614-626|List unexpected JSON keys in lexical order.|REQ-053|
|`extra`|const|priv|615|||
|`validate`|fn|priv|630-655|Reject unknown members and invalid typed values.|DES-108, REQ-053|
|`prune`|fn|priv|659-682|Remove default-valued parameters, normalize integers, and omit empty sections.|REQ-049, REQ-050, REQ-051, DES-101, DES-108|
|`effective`|method|priv|686-719|Resolve stored overrides against schema defaults.|DES-108, REQ-016, REQ-053|
|`resolve`|fn|priv|723-749|Resolve a colon-separated section or parameter path.|REQ-022, DES-058|
|`validSurrogates`|fn|priv|755-775|Check paired UTF-16 escapes in syntactically valid JSON.|REQ-023|
|`load`|fn|priv|779-795|Decode a UTF-8 configuration document with an object root.|REQ-023|
|`payload`|const|priv|783|||
|`checkDisabled`|fn|priv|799-810|Read the check switch without initializing storage.|REQ-043, REQ-044|
|`LoadServiceConfig`|fn|pub|820-928|Load and validate service runtime settings from the canonical JSON file.|DES-058, DES-108, DES-119, DES-124, DES-133, DES-145, DES-166, REQ-053, REQ-054, REQ-055, REQ-056, REQ-057, REQ-058, REQ-059, REQ-064, REQ-074, REQ-075, REQ-076, REQ-077, REQ-089, REQ-090, REQ-099, REQ-100, REQ-107, REQ-123, REQ-152|
|`persist`|fn|priv|932-962|Sync a temporary file before replacing the configuration.|DES-014, REQ-017, REQ-018|
|`bootstrap`|fn|priv|966-974|Create absent configuration storage as an empty object.|REQ-052|
|`usage`|fn|priv|978-992|Generate command examples from the configuration schema.|REQ-023|
|`update`|fn|priv|996-1023|Apply a set or reset operation and validate the sparse result.|DES-101, DES-108|
|`replacement`|const|priv|1005|||
|`configure`|fn|priv|1027-1085|Validate command arity and execute one configuration handler.|REQ-016, REQ-017, REQ-018, REQ-019, REQ-020, REQ-021, REQ-023|
|`s`|const|priv|1057|||
|`p`|const|priv|1058|||
|`fields`|const|priv|1073|||

## `src/cli/core.go` (Go, 135L, 7 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|2-38|||
|`cli.Version`|const|pub|23|Identify the installed release.|DES-072, REQ-002, REQ-012|
|`application`|struct|priv|32-38|||
|`Run`|fn|pub|48-61|Process a single CLI invocation.|PRJ-003, PRJ-004, PRJ-005, PRJ-006, PRJ-010, DES-003, DES-004, CTN-005, CTN-006, REQ-048, REQ-060|
|`dispatch`|method|priv|65-104|Apply version gating and command precedence.|REQ-001, REQ-002, REQ-007, REQ-034, REQ-038, REQ-043, REQ-045, REQ-060|
|`serve`|method|priv|108-128|Load configuration and run the supervised service runtime.|PRJ-010, REQ-007, REQ-060, REQ-064|
|`fail`|method|priv|132-135|Write a diagnostic and return failure.|REQ-023|

## `src/cli/management.go` (Go, 136L, 9 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|1-49|||
|`cli.help`|const|priv|15||REQ-001, REQ-039|
|`cli.manual`|method|priv|43-49|Print non-Linux installation or removal instructions.|REQ-004, REQ-006, REQ-033|
|`proxy`|const|priv|51|||
|`upgrade`|method|priv|56-93|Install both executable names from one revision.|REQ-003, REQ-004, REQ-032, REQ-033, REQ-035, REQ-036, REQ-037, CTN-009, DES-005|
|`exit`|const|priv|86|||
|`uninstall`|method|priv|99-136|Verify both binary identities before removing installed commands.|REQ-005, REQ-006, CTN-009, DES-005|
|`env`|const|priv|107|||
|`paths`|const|priv|118|||

## `src/cli/management_test.go` (Go, 126L, 5 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|1-94|||
|`cli.TestManagementCommands`|fn|pub|17-94||TST-003, TST-004, TST-014, REQ-003, REQ-004, REQ-006, REQ-032, REQ-033, REQ-034, REQ-035, REQ-036, REQ-037|
|`cli.out`|const|priv|30|||
|`TestDisplayWidthAndVersionTuples`|fn|pub|97-107||TST-009, TST-024, TST-028, REQ-047, DES-013|
|`TestAtomicFailure`|fn|pub|110-126||DES-014, REQ-017, REQ-018|

## `src/cli/render.go` (Go, 213L, 11 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|1-43|||
|`cli.table`|fn|priv|13-43|Measure terminal cells and draw a rectangular table.|DES-013, DES-053, DES-054, DES-055, DES-056, DES-102|
|`node`|struct|priv|45-49|||
|`write`|method|priv|53-65|Emit node details and descendants with the owning prefix.|DES-012|
|`printNode`|method|priv|69-103|Mark the current value and default state for any schema parameter kind.|DES-109, REQ-019|
|`rows`|const|priv|78|||
|`infoNode`|method|priv|107-167|Describe constraints and shell examples for one parameter.|DES-109, REQ-020|
|`rows`|const|priv|117|||
|`render`|fn|priv|171-213|Build the requested configuration subtree.|DES-012, DES-109, REQ-019, REQ-020|
|`child`|const|priv|189|||
|`b`|const|priv|205|||

## `src/cli/version_check.go` (Go, 190L, 18 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|1-29|||
|`cli.colorJSON`|const|priv|20|||
|`cli.colors`|const|priv|23||REQ-026, REQ-040, REQ-041|
|`cli.c`|const|priv|24|||
|`notify`|method|priv|33-36|Write one colored notification followed by a reset.|DES-008, REQ-026|
|`proxyURL`|fn|priv|41-51|Escape the module path for the Go proxy protocol.|REQ-009|
|`path`|const|priv|42|||
|`source`|struct|priv|53|||
|`fetch`|method|priv|62-90|Query one version source and extract its JSON field.|CTN-006, REQ-009, REQ-028, REQ-029|
|`payload`|const|priv|81|||
|`networkError`|fn|priv|94-100|Distinguish timeouts from other transport errors.|REQ-014|
|`e`|const|priv|95|||
|`trimVersion`|fn|priv|104-109|Remove one optional tag prefix.|REQ-029|
|`versionTuple`|fn|priv|113-125|Parse leading digits of each version component.|REQ-047|
|`idle`|fn|priv|129-137|Skip checks before the cached deadline.|REQ-008|
|`cache`|const|priv|131|||
|`saveCache`|method|priv|141-152|Store the UTC check time and next eligible check.|REQ-010, REQ-011, REQ-013, REQ-015, REQ-031, REQ-046, CTN-007|
|`checkVersions`|method|priv|156-190|Check the module proxy and optionally report both sources.|REQ-002, REQ-007, REQ-012, REQ-014, REQ-027, REQ-030, REQ-045, DES-006, DES-007, CTN-008|

## `src/monitoring/certificates.go` (Go, 522L, 22 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-58|||
|`monitoring.CertDialFunc`|type|pub|42|Open a TCP connection to a TLS endpoint bounded by ctx.|DES-164, REQ-154|
|`CertificateCheck`|struct|pub|48-58|Configure a single TLS or PEM file certificate probe for CertificatesModule.|PRJ-024, CTN-027, DES-164, DES-166, REQ-153, REQ-154, REQ-155|
|`CertificatesModuleOptions`|struct|pub|63-69|Configure initial certificate checks, default warning threshold, optional root CA pool, custom dialer, and clock hook.|DES-164, REQ-152, REQ-154, REQ-155|
|`CertificatesModule`|struct|pub|75-83|Implement the pluggable multi-target certificates monitoring module using Go standard library crypto/tls, crypto/x509, and encoding/pem.|PRJ-024, CTN-027, CTN-019, DES-149, DES-164, DES-165, REQ-152, REQ-154, REQ-155|
|`NewCertificatesModule`|fn|pub|91-113|Create a pluggable certificates monitoring module instance.|PRJ-024, DES-164, REQ-152, REQ-154, REQ-155|
|`Name`|method|pub|120-122|Return the canonical certificates module identifier.|DES-164|
|`Enabled`|method|pub|130-132|Evaluate module enablement from monitoring configuration.|DES-164, REQ-152|
|`Interval`|method|pub|140-145|Implement ScheduledModule to supply the certificates polling interval.|DES-138, DES-164, REQ-152|
|`UpdateChecks`|method|pub|152-157|Update configured certificate targets under mutex.|DES-164, DES-166, REQ-140|
|`UpdateConfig`|method|pub|164-172|Propagate monitoring:certificates-warn-days on Runner initialization and live SIGHUP reloads.|DES-164, DES-166, REQ-152|
|`Probe`|method|pub|179-182|Execute all configured certificate probes and return an aggregate summary Sample.|DES-149, DES-164, REQ-135, REQ-154, REQ-155|
|`ProbeAll`|method|pub|190-207|Execute all configured X.509 certificate probes sequentially under bounded timeouts.|PRJ-024, CTN-027, CTN-019, DES-149, DES-164, DES-165, REQ-135, REQ-154, REQ-155|
|`probeOne`|method|priv|211-225|Dispatch one certificate check to the TLS or PEM file probe path.|DES-164, REQ-154, REQ-155|
|`probeTLS`|method|priv|229-305|Probe a remote TLS endpoint, extracting the leaf X.509 certificate even when expired before verifying the chain.|CTN-027, DES-164, DES-165, REQ-154|
|`probePEMFile`|method|priv|309-379|Probe a local PEM file with a 256 KiB read cap, parsing only the first CERTIFICATE block without inspecting private keys.|CTN-027, DES-164, DES-165, REQ-155|
|`certDER`|const|priv|352|||
|`block`|const|priv|355|||
|`classifyCertificate`|fn|priv|383-453|Classify a parsed X.509 certificate into valid, expiring, or expired and build its Sample and metrics.|DES-165, REQ-154, REQ-155|
|`certErrorSample`|fn|priv|457-500|Construct an error Sample with public CertificateInfo metadata when a probe or validation fails.|CTN-027, DES-165, REQ-154, REQ-155|
|`info`|const|priv|473|||
|`buildCertInfo`|fn|priv|504-522|Extract public X.509 metadata fields into CertificateInfo without private-key material.|CTN-027, DES-165, REQ-154, REQ-155|

## `src/monitoring/checks_config.go` (Go, 749L, 23 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-36|||
|`SystemdUnitCheck`|struct|pub|31-36|Configure a single systemd unit probe for SystemdUnitsModule.|PRJ-021, DES-150, DES-151, REQ-134, REQ-136|
|`HTTPTLSCheck`|struct|pub|42-53|Configure a single HTTP/HTTPS and TLS server-certificate probe for HTTPTLSModule.|PRJ-021, CTN-024, DES-150, DES-152, REQ-134, REQ-137, REQ-138|
|`DNSCheck`|struct|pub|59-67|Configure a single DNS resolution probe for DNSModule.|PRJ-021, CTN-024, DES-150, DES-153, REQ-134, REQ-139|
|`ChecksSpec`|struct|pub|73-84|Aggregate declarative monitoring check specifications loaded from checks.json.|PRJ-021, CTN-024, DES-150, REQ-134, REQ-140|
|`Clone`|method|pub|91-166|Deep-copy all check slices inside ChecksSpec.|DES-150, REQ-140|
|`LoadChecksFile`|fn|pub|174-200|Load and validate ChecksSpec from path, treating an absent file as an empty specification.|PRJ-021, CTN-024, DES-150, REQ-134, REQ-140|
|`ParseChecksJSON`|fn|pub|208-749|Parse raw JSON bytes into a normalized, validated ChecksSpec.|DES-150, REQ-134|
|`spec`|const|priv|217|||
|`extra`|const|priv|223|||
|`ValidateAndNormalize`|method|pub|238-270|Validate check targets fail-closed and fill canonical default fields.|DES-150, REQ-134, REQ-136, REQ-137, REQ-138, REQ-139|
|`validateSystemdUnits`|method|priv|274-300|Validate and normalize systemd_units check entries.|DES-150, REQ-136|
|`validateHTTPTLS`|method|priv|304-374|Validate and normalize http_tls check entries.|DES-150, REQ-137, REQ-138|
|`validateDNS`|method|priv|378-428|Validate and normalize dns check entries.|DES-150, REQ-139|
|`validateSockets`|method|priv|432-468|Validate and normalize sockets check entries.|DES-150, DES-156, REQ-143, REQ-144|
|`validateNetwork`|method|priv|472-516|Validate and normalize network check entries.|DES-150, DES-157, REQ-143, REQ-145|
|`validateSysctl`|method|priv|520-562|Validate and normalize sysctl check entries, forbidding path traversal.|DES-150, DES-158, REQ-143, REQ-146|
|`validateDisk`|method|priv|566-592|Validate and normalize disk check entries.|DES-150, DES-159, REQ-143, REQ-147|
|`validateNTP`|method|priv|596-607|Validate and normalize optional ntp check configuration.|DES-150, DES-161, REQ-149, REQ-150|
|`validateFiles`|method|priv|611-653|Validate and normalize files check entries.|DES-150, DES-162, REQ-149, REQ-151|
|`validateCertificates`|method|priv|657-714|Validate and normalize certificates check entries fail-closed.|DES-150, DES-166, REQ-153|
|`validatePortString`|fn|priv|718-724|Validate a decimal TCP/UDP port token in 1..65535.|DES-150|
|`normalizeHostPort`|fn|priv|728-749|Normalize a host or host:port server specification using defaultPort when omitted.|DES-150, REQ-139|

## `src/monitoring/disk.go` (Go, 282L, 19 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-29|||
|`DiskCheck`|struct|pub|23-29|Configure a single filesystem capacity probe for DiskModule.|PRJ-022, CTN-025, DES-159, REQ-143, REQ-147|
|`DiskUsage`|struct|pub|34-37|Carry filesystem capacity measurements abstracted from syscall.Statfs.|DES-159, REQ-147|
|`DiskStatFunc`|type|pub|42|Abstract syscall.Statfs for deterministic disk monitoring unit tests.|DES-159, REQ-147|
|`DiskModuleOptions`|struct|pub|47-51|Configure injectable statfs provider, initial mount checks, and optional clock hook.|DES-159, REQ-147|
|`DiskModule`|struct|pub|57-63|Implement the pluggable multi-target disk monitoring module using Go stdlib syscall.Statfs.|PRJ-022, CTN-025, CTN-019, DES-149, DES-159, REQ-142, REQ-147|
|`NewDiskModule`|fn|pub|71-86|Create a pluggable disk monitoring module instance.|PRJ-022, DES-159, REQ-147|
|`DefaultDiskStat`|fn|pub|94-104|Query total and available bytes for a Linux mount path.|CTN-025, DES-159, REQ-147|
|`st`|const|priv|95|||
|`Name`|method|pub|111-113|Return the canonical disk module identifier.|DES-159|
|`Enabled`|method|pub|121-123|Evaluate module enablement from monitoring configuration.|DES-159, REQ-142|
|`Interval`|method|pub|131-136|Implement ScheduledModule to supply the disk polling interval.|DES-138, REQ-142|
|`UpdateChecks`|method|pub|143-148|Update configured disk checks under mutex.|DES-159, DES-160, REQ-140|
|`Probe`|method|pub|155-158|Execute all configured disk checks and return an aggregate summary Sample.|DES-149, DES-159, REQ-135, REQ-147|
|`ProbeAll`|method|pub|166-179|Probe every configured mount point and compare capacity against configured thresholds.|PRJ-022, CTN-025, DES-149, DES-159, REQ-135, REQ-147|
|`probeOne`|method|priv|183-267|Probe a single mount point against MaxUsedPercent and MinFreeBytes thresholds.|DES-159, REQ-147|
|`usedPct`|const|priv|220|||
|`issues`|const|priv|234|||
|`formatDiskBytes`|fn|priv|270-282|Format byte counts cleanly in human-readable binary units.||

## `src/monitoring/dns.go` (Go, 275L, 14 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-37|||
|`monitoring.DNSLookupFunc`|type|pub|22|Resolve a hostname to IP addresses bounded by ctx.|DES-153, REQ-139|
|`monitoring.DNSDialFunc`|type|pub|27|Open a UDP or TCP connection to a target DNS server bounded by ctx.|DES-153, REQ-139|
|`DNSModuleOptions`|struct|pub|32-37|Configure initial DNS checks, optional system resolver, dialer, and clock hook.|DES-153, REQ-139|
|`DNSModule`|struct|pub|43-50|Implement the pluggable multi-target dns monitoring module.|PRJ-021, CTN-024, CTN-019, DES-149, DES-153, REQ-133, REQ-139, REQ-140|
|`NewDNSModule`|fn|pub|58-79|Create a pluggable dns monitoring module instance.|PRJ-021, DES-153, REQ-139|
|`Name`|method|pub|86-88|Return the canonical dns module identifier.|DES-153|
|`Enabled`|method|pub|96-98|Evaluate module enablement from monitoring configuration.|DES-153, REQ-133|
|`Interval`|method|pub|106-111|Implement ScheduledModule to supply the dns polling interval.|DES-138, REQ-133|
|`UpdateChecks`|method|pub|118-123|Update configured DNS targets under mutex.|DES-153, REQ-140|
|`Probe`|method|pub|130-133|Execute all configured DNS probes and return an aggregate summary Sample.|DES-149, DES-153, REQ-135, REQ-139|
|`ProbeAll`|method|pub|141-154|Execute all configured DNS probes sequentially under bounded timeouts.|PRJ-021, CTN-024, DES-149, DES-153, REQ-135, REQ-139|
|`probeOne`|method|priv|158-275|Execute a single DNS lookup in system, udp, or tcp mode and validate expected IPs.|DES-153, REQ-139|
|`missing`|const|priv|239|||

## `src/monitoring/files.go` (Go, 490L, 21 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-31|||
|`JSONFieldAssertion`|struct|pub|26-31|Assert a scalar equality or numeric min/max bound inside a JSON status file.|PRJ-023, DES-162, REQ-149, REQ-151|
|`FileCheck`|struct|pub|37-45|Configure a single file-state or decoupled JSON-status check for FilesModule.|PRJ-023, CTN-026, DES-162, REQ-149, REQ-151|
|`FilesModuleOptions`|struct|pub|50-53|Configure initial file checks and optional clock hook.|DES-162, REQ-151|
|`FilesModule`|struct|pub|59-64|Implement the pluggable multi-target files monitoring module without violating NoNewPrivileges=true.|PRJ-023, CTN-026, CTN-019, DES-149, DES-162, REQ-148, REQ-151|
|`NewFilesModule`|fn|pub|72-82|Create a pluggable files monitoring module instance.|PRJ-023, DES-162, REQ-151|
|`Name`|method|pub|89-91|Return the canonical files module identifier.|DES-162|
|`Enabled`|method|pub|99-101|Evaluate module enablement from monitoring configuration.|DES-162, REQ-148|
|`Interval`|method|pub|109-114|Implement ScheduledModule to supply the files polling interval.|DES-138, REQ-148|
|`UpdateChecks`|method|pub|121-126|Update configured file checks under mutex.|DES-162, DES-163, REQ-140|
|`Probe`|method|pub|133-136|Execute all configured file checks and return an aggregate summary Sample.|DES-149, DES-162, REQ-135, REQ-151|
|`ProbeAll`|method|pub|144-157|Execute must_exist, must_not_exist, and json_status probes sequentially.|PRJ-023, CTN-026, DES-149, DES-162, REQ-135, REQ-151|
|`probeOne`|method|priv|161-296|Evaluate one must_exist, must_not_exist, or json_status file rule.|DES-162, REQ-151|
|`probeJSONStatus`|method|priv|300-423|Read and validate a bounded JSON status document with timestamp freshness and field assertions.|DES-162, REQ-151|
|`doc`|const|priv|342|||
|`issues`|const|priv|357|||
|`lookupDotField`|fn|priv|427-442|Resolve a dot-separated field path inside a decoded JSON object map.|DES-162, REQ-151|
|`cur`|const|priv|429|||
|`parseJSONTimestamp`|fn|priv|446-465|Parse an RFC3339 string or Unix epoch numeric timestamp from JSON.|DES-162, REQ-151|
|`jsonScalarEqual`|fn|priv|469-476|Compare two decoded JSON scalar values (bool, string, float64/int) safely.|DES-162, REQ-151|
|`toFloat64`|fn|priv|479-490|Convert numeric Go values to float64 for JSON comparison.||

## `src/monitoring/http_tls.go` (Go, 452L, 17 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-41|||
|`monitoring.HTTPDialFunc`|type|pub|31|Open a TCP connection to the target address bounded by ctx.|DES-152, REQ-137, REQ-138|
|`HTTPTLSModuleOptions`|struct|pub|36-41|Configure initial HTTP/TLS checks, optional root CA pool, custom dialer, and clock hook.|DES-152, REQ-137, REQ-138|
|`HTTPTLSModule`|struct|pub|47-54|Implement the pluggable multi-target http_tls monitoring module using pure net and crypto/tls.|PRJ-021, CTN-024, CTN-018, CTN-019, DES-149, DES-152, REQ-133, REQ-137, REQ-138, REQ-140|
|`NewHTTPTLSModule`|fn|pub|62-79|Create a pluggable http_tls monitoring module instance.|PRJ-021, DES-152, REQ-137, REQ-138|
|`Name`|method|pub|86-88|Return the canonical http_tls module identifier.|DES-152|
|`Enabled`|method|pub|96-98|Evaluate module enablement from monitoring configuration.|DES-152, REQ-133|
|`Interval`|method|pub|106-111|Implement ScheduledModule to supply the http_tls polling interval.|DES-138, REQ-133|
|`UpdateChecks`|method|pub|118-123|Update configured HTTP/TLS targets under mutex.|DES-152, REQ-140|
|`Probe`|method|pub|130-133|Execute all configured HTTP/TLS probes and return an aggregate summary Sample.|DES-149, DES-152, REQ-135, REQ-137|
|`ProbeAll`|method|pub|141-154|Execute all configured HTTP/TLS probes sequentially under bounded timeouts.|PRJ-021, CTN-024, CTN-019, DES-149, DES-152, REQ-135, REQ-137, REQ-138|
|`probeOne`|method|priv|158-351|Probe a single HTTP/HTTPS endpoint over raw TCP/TLS preserving URL Host and SNI when resolve_addr is set.|DES-152, REQ-137, REQ-138|
|`issues`|const|priv|305|||
|`tlsNote`|const|priv|313|||
|`readHTTP1Response`|fn|priv|355-411|Parse an HTTP/1.x response status line, bounded headers, and optional bounded body without importing net/http.|CTN-019, DES-152, REQ-137|
|`readChunkedBounded`|fn|priv|415-452|Read a bounded HTTP/1.1 chunked response body up to maxBytes.|DES-152, REQ-137|
|`out`|const|priv|416|||

## `src/monitoring/monitoring.go` (Go, 998L, 44 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|2-42|||
|`LogSink`|iface|pub|38-42|Decouple monitoring logging from the concrete supervisor syslog logger.|DES-120, CTN-019|
|`Config`|struct|pub|48-77|Carry validated monitoring polling intervals, per-module enable flags, certificate warning threshold, and declarative checks specification.|PRJ-014, PRJ-017, PRJ-021, PRJ-024, DES-120, DES-138, DES-149, DES-150, DES-164, DES-166, REQ-074, REQ-087, REQ-107, REQ-111, REQ-133, REQ-134, REQ-140, REQ-152|
|`DefaultConfig`|fn|pub|84-113|Construct default monitoring runtime settings.|REQ-074, REQ-107, REQ-133, REQ-142, REQ-148, REQ-152, DES-121, DES-138, DES-149, DES-166|
|`normalized`|method|priv|117-165|Normalize unset timing durations and thresholds to safe bounded defaults.|DES-121, DES-138, DES-149, DES-166, REQ-074, REQ-107, REQ-133, REQ-142, REQ-148, REQ-152|
|`CertificateInfo`|struct|pub|171-183|Represent public X.509 metadata emitted by the certificates monitoring module without private-key exposure.|PRJ-024, CTN-027, DES-165, REQ-154, REQ-155, REQ-157|
|`Sample`|struct|pub|189-202|Capture a single point-in-time probe result for observability, telemetry, and alerting handoff.|PRJ-014, PRJ-017, PRJ-024, DES-120, DES-121, DES-125, DES-139, DES-165, REQ-078, REQ-079, REQ-080, REQ-110, REQ-154, REQ-155|
|`cloneSample`|fn|priv|206-224|Create an isolated copy of Sample slice-, map-, and pointer-backed fields.|DES-121, DES-165, REQ-110|
|`ModuleStatus`|struct|pub|230-239|Represent per-module monitoring status and optional multi-target sub-checks in REST and Web UI snapshots.|DES-121, DES-138, DES-149, REQ-088, REQ-110, REQ-135, REQ-141|
|`Snapshot`|struct|pub|245-252|Represent point-in-time monitoring status exposed via REST API and Web UI.|DES-121, DES-126, DES-138, REQ-088, REQ-110|
|`Module`|iface|pub|258-262|Abstract a single modular monitoring check executed by Runner.|PRJ-014, CTN-019, DES-120|
|`ScheduledModule`|iface|pub|268-270|Supply a per-module sampling interval to Runner.|DES-138, REQ-107|
|`MultiProbeModule`|iface|pub|276-278|Execute multiple target probes in one cycle and return one Sample per target for independent alerting.|PRJ-021, DES-149, REQ-135|
|`ConfigurableModule`|iface|pub|283-285|Receive updated ChecksSpec definitions live when Runner.UpdateConfig runs.|DES-150, REQ-140|
|`ConfigAwareModule`|iface|pub|290-292|Receive updated monitoring.Config values on Runner initialization and live SIGHUP reload.|DES-164, DES-166, REQ-152|
|`Registry`|struct|pub|298-302|Store and enumerate registered monitoring modules deterministically.|PRJ-014, DES-120|
|`NewRegistry`|fn|pub|309-313|Construct a new Registry instance.|DES-120|
|`Register`|method|pub|320-331|Register a pluggable monitoring module by its canonical name.|DES-120|
|`Modules`|method|pub|338-346|Return a snapshot slice of registered monitoring modules.|DES-120|
|`RunnerOptions`|struct|pub|352-359|Configure monitoring runner registry, initial settings, output channel, history store, and optional test hooks.|DES-120, DES-121, DES-125, DES-137, REQ-110|
|`Runner`|struct|pub|365-378|Orchestrate periodic monitoring probes inside THR:main#monitoring.|PRJ-014, PRJ-017, CTN-018, CTN-019, DES-120, DES-121, DES-125, DES-138, REQ-074, REQ-087, REQ-107, REQ-110, REQ-111|
|`NewRunner`|fn|pub|386-420|Construct a new monitoring Runner.|DES-120, DES-121, DES-138|
|`History`|method|pub|430-439|Provide thread-safe historical range-query access through the monitoring runner.|PRJ-017, DES-137, REQ-110|
|`SetLogger`|method|pub|446-450|Replace the monitoring runner log sink under mutex.|DES-120, REQ-087|
|`UpdateConfig`|method|pub|457-485|Update polling intervals, module enablement, and declarative checks live without restarting the process.|DES-121, DES-138, DES-149, REQ-074, REQ-087, REQ-107, REQ-111, REQ-140|
|`Run`|method|pub|492-596|Run the supervised per-module monitoring polling loop inside THR:main#monitoring until context cancellation.|PRJ-014, PRJ-017, DES-121, DES-125, DES-138, REQ-074, REQ-087, REQ-107, REQ-111|
|`timerCh`|const|priv|529|||
|`RunOnce`|method|pub|603-618|Probe every enabled module once with bounded timeout, panic isolation, and non-blocking delivery.|DES-120, DES-121, DES-125, DES-139, REQ-078, REQ-079, REQ-080, REQ-110|
|`runModule`|method|priv|622-662|Execute one module probe, update its mutex-protected status snapshot, and publish alertable samples non-blockingly.|DES-120, DES-121, DES-125, DES-138, DES-139, DES-149, REQ-110, REQ-135|
|`runMultiModule`|method|priv|666-713|Execute one MultiProbeModule under bounded timeout/panic isolation, store per-check samples, and forward each alertable sample independen...|DES-149, REQ-135|
|`publishSample`|method|priv|717-731|Forward one non-SkipAlerting sample onto the bounded alerting channel without blocking.|DES-121, DES-125, DES-149, REQ-135|
|`probeMultiIsolated`|method|priv|735-779|Execute MultiProbeModule.ProbeAll with bounded timeout, panic recovery, and sample normalization.|DES-149, REQ-135|
|`aggregateSamples`|fn|priv|783-835|Synthesize a module-level aggregate Sample from per-target check samples.|DES-149, REQ-135|
|`failedKeys`|const|priv|796|||
|`firstErr`|const|priv|797|||
|`totalMs`|const|priv|798|||
|`probeModuleIsolated`|method|priv|839-881|Execute one module Probe with bounded timeout and panic recovery.|DES-121, REQ-079|
|`Snapshot`|method|pub|888-948|Return point-in-time monitoring status for REST API and Web UI consumers.|DES-121, DES-126, DES-138, REQ-088, REQ-110|
|`updated`|const|priv|935|||
|`moduleInterval`|fn|priv|952-959|Resolve the active polling interval for mod using ScheduledModule when implemented.|DES-138, REQ-107|
|`probeTimeoutForModule`|fn|priv|963-970|Compute the bounded per-probe timeout for one module without exceeding its schedule interval.|DES-121, DES-138|
|`durationToSeconds`|fn|priv|974-980|Convert a positive duration to whole seconds with a minimum of 1 for sub-second test intervals.|DES-138, REQ-110|
|`ensureStatusLocked`|method|priv|983-990|Ensure a ModuleStatus entry exists in statuses map while holding write lock.||
|`maxInt64`|fn|priv|993-998|Clamp int64 values to a non-negative lower bound.||

## `src/monitoring/network.go` (Go, 501L, 21 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-38|||
|`NetworkCheck`|struct|pub|30-38|Configure a single interface or IPv4 routing check for NetworkModule.|PRJ-022, CTN-025, DES-157, REQ-143, REQ-145|
|`InterfaceInfo`|struct|pub|43-47|Decouple NetworkModule from host OS interfaces for deterministic unit tests.|DES-157, REQ-145|
|`InterfaceProvider`|type|pub|52|Abstract net.Interfaces() for deterministic unit testing.|DES-157, REQ-145|
|`NetworkModuleOptions`|struct|pub|57-62|Configure injectable procfs root, interface provider, initial checks, and optional clock hook.|DES-157, REQ-145|
|`procRouteEntry`|struct|priv|64-70|||
|`NetworkModule`|struct|pub|76-83|Implement the pluggable multi-target network monitoring module without root privileges or subprocesses.|PRJ-022, CTN-025, CTN-019, DES-149, DES-157, REQ-142, REQ-145|
|`NewNetworkModule`|fn|pub|91-111|Create a pluggable network monitoring module instance.|PRJ-022, DES-157, REQ-145|
|`DefaultInterfaceProvider`|fn|pub|118-147|Collect current network interface operational states and IP strings from the OS.|CTN-025, DES-157, REQ-145|
|`Name`|method|pub|154-156|Return the canonical network module identifier.|DES-157|
|`Enabled`|method|pub|164-166|Evaluate module enablement from monitoring configuration.|DES-157, REQ-142|
|`Interval`|method|pub|174-179|Implement ScheduledModule to supply the network polling interval.|DES-138, REQ-142|
|`UpdateChecks`|method|pub|186-191|Update configured network checks under mutex.|DES-157, DES-160, REQ-140|
|`Probe`|method|pub|198-201|Execute all configured network checks and return an aggregate summary Sample.|DES-149, DES-157, REQ-135, REQ-145|
|`ProbeAll`|method|pub|209-311|Probe configured network interfaces and longest-prefix-match IPv4 egress routes.|PRJ-022, CTN-025, DES-149, DES-157, REQ-135, REQ-145|
|`evaluateInterfaceCheck`|fn|priv|315-368|Evaluate one interface operational state and optional IP address check.|DES-157, REQ-145|
|`evaluateRouteCheck`|fn|priv|372-438|Evaluate one IPv4 longest-prefix-match egress route check against /proc/net/route entries.|DES-157, REQ-145|
|`readProcRoutes`|fn|priv|442-483|Read active IPv4 routes from Linux /proc/net/route.|DES-157, REQ-145|
|`routes`|const|priv|449|||
|`parseProcRouteIPv4`|fn|priv|487-496|Decode little-endian hex IPv4 word from /proc/net/route into canonical big-endian uint32.|DES-157|
|`ipv4ToUint32`|fn|priv|499-501|Convert a 4-byte IPv4 address into a big-endian uint32 for CIDR mask comparison.||

## `src/monitoring/ntp.go` (Go, 282L, 20 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-30|||
|`NTPCheck`|struct|pub|27-30|Configure kernel clock synchronization bounds for NTPModule.|PRJ-023, CTN-026, DES-161, REQ-149, REQ-150|
|`NTPClockStatus`|struct|pub|35-39|Decouple NTPModule from syscall.Adjtimex for deterministic unit tests.|DES-161, REQ-150|
|`NTPStatusFunc`|type|pub|44|Abstract read-only syscall.Adjtimex for deterministic NTP monitoring tests.|DES-161, REQ-150|
|`NTPModuleOptions`|struct|pub|49-53|Configure injectable adjtimex provider, optional initial NTPCheck, and clock hook.|DES-161, REQ-150|
|`NTPModule`|struct|pub|59-65|Implement the pluggable ntp clock-synchronization monitoring module.|PRJ-023, CTN-026, CTN-019, DES-149, DES-161, REQ-148, REQ-150|
|`NewNTPModule`|fn|pub|73-92|Create a pluggable ntp monitoring module instance.|PRJ-023, DES-161, REQ-150|
|`cp`|const|priv|82|||
|`DefaultNTPStatus`|fn|pub|99-119|Read kernel NTP sync status, offset, and maximum error without elevated privileges.|CTN-026, DES-161, REQ-150|
|`tx`|const|priv|100|||
|`offsetMs`|const|priv|107|||
|`Name`|method|pub|126-128|Return the canonical ntp module identifier.|DES-161|
|`Enabled`|method|pub|136-138|Evaluate module enablement from monitoring configuration.|DES-161, REQ-148|
|`Interval`|method|pub|146-151|Implement ScheduledModule to supply the ntp polling interval.|DES-138, REQ-148|
|`UpdateChecks`|method|pub|158-167|Update configured NTP check under mutex.|DES-161, DES-163, REQ-140|
|`cp`|const|priv|159|||
|`Probe`|method|pub|174-177|Execute the configured NTP probe and return an aggregate summary Sample.|DES-149, DES-161, REQ-135, REQ-150|
|`ProbeAll`|method|pub|185-282|Evaluate kernel clock sync status and offset bounds emitting key "ntp:kernel".|PRJ-023, CTN-026, DES-149, DES-161, REQ-135, REQ-150|
|`chk`|const|priv|187|||
|`key`|const|priv|199|||

## `src/monitoring/resources.go` (Go, 240L, 13 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-29|||
|`MetricPoint`|struct|pub|26-29|Carry a Unix-second UTC timestamp and finite metric measurement.|DES-137, REQ-109, REQ-110|
|`HistoryStore`|iface|pub|35-38|Decouple src/monitoring from concrete database packages via a pure-stdlib interface.|DES-137, DES-139, REQ-109, REQ-110|
|`ResourceReading`|struct|pub|44-55|Carry sampled host CPU, memory, and swap percentages and byte totals.|DES-137, REQ-108|
|`ResourceSampler`|type|pub|61|Sample current CPU, memory, and swap utilization bounded by ctx.|DES-137, DES-139, REQ-108|
|`ResourcesModuleOptions`|struct|pub|67-71|Configure the resource sampler, history store sink, and optional clock hook.|DES-137, REQ-108, REQ-109|
|`ResourcesModule`|struct|pub|77-81|Implement the pluggable CPU, memory, and swap monitoring module.|PRJ-017, CTN-018, CTN-019, DES-137, DES-138, REQ-107, REQ-108, REQ-109, REQ-110, REQ-111|
|`NewResourcesModule`|fn|pub|89-99|Create a pluggable CPU, memory, and swap monitoring module instance.|PRJ-017, DES-137, REQ-108, REQ-109|
|`Name`|method|pub|106-108|Return the canonical resources module identifier.|DES-137|
|`Enabled`|method|pub|116-118|Evaluate resources module enablement from monitoring configuration.|DES-137, REQ-107, REQ-111|
|`Interval`|method|pub|126-131|Implement ScheduledModule to supply the resources sampling interval.|DES-138, REQ-107, REQ-111|
|`Probe`|method|pub|139-229|Execute one CPU, memory, and swap probe cycle and persist valid measurements.|PRJ-017, DES-137, DES-139, REQ-108, REQ-109, REQ-110, REQ-111|
|`clampPercent2`|fn|priv|233-240|Clamp a finite percentage to [0, 100] and round to two decimal places.|REQ-108|

## `src/monitoring/sockets.go` (Go, 447L, 20 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-35|||
|`SocketCheck`|struct|pub|27-35|Configure a single TCP/UDP listening socket rule for SocketsModule.|PRJ-022, CTN-025, DES-156, REQ-143, REQ-144|
|`SocketsModuleOptions`|struct|pub|40-44|Configure injectable procfs root, initial socket checks, and optional clock hook.|DES-156, REQ-144|
|`procListener`|struct|priv|46-50|||
|`SocketsModule`|struct|pub|56-62|Implement the pluggable multi-target sockets monitoring module without root privileges or subprocesses.|PRJ-022, CTN-025, CTN-019, DES-149, DES-156, REQ-142, REQ-144|
|`NewSocketsModule`|fn|pub|70-85|Create a pluggable sockets monitoring module instance.|PRJ-022, DES-156, REQ-144|
|`Name`|method|pub|92-94|Return the canonical sockets module identifier.|DES-156|
|`Enabled`|method|pub|102-104|Evaluate module enablement from monitoring configuration.|DES-156, REQ-142|
|`Interval`|method|pub|112-117|Implement ScheduledModule to supply the sockets polling interval.|DES-138, REQ-142|
|`UpdateChecks`|method|pub|124-129|Update configured socket checks under mutex.|DES-156, DES-160, REQ-140|
|`Probe`|method|pub|136-139|Execute all configured socket checks and return an aggregate summary Sample.|DES-149, DES-156, REQ-135, REQ-144|
|`ProbeAll`|method|pub|147-198|Evaluate every configured required/loopback-only/forbidden socket rule against procfs tables.|PRJ-022, CTN-025, DES-149, DES-156, REQ-135, REQ-144|
|`evaluateSocketCheck`|fn|priv|202-317|Evaluate one socket check rule against parsed procfs listeners.|DES-156, REQ-144|
|`matched`|const|priv|204|||
|`nonLoopback`|const|priv|258|||
|`readProcListeners`|fn|priv|321-361|Read listening TCP and bound UDP sockets from procfs tables.|DES-156, REQ-144|
|`parseProcNetTable`|fn|priv|365-397|Parse one Linux /proc/net/{tcp,tcp6,udp,udp6} table returning entries matching wantState.|DES-156, REQ-144|
|`out`|const|priv|372|||
|`parseProcHexAddr`|fn|priv|401-438|Decode Linux procfs hex local_address:port token into net.IP and port.|DES-156|
|`formatListenerAddrs`|fn|priv|441-447|Format listener IP:port summaries cleanly.||

## `src/monitoring/sysctl.go` (Go, 302L, 17 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-29|||
|`SysctlCheck`|struct|pub|24-29|Configure a single exact or single-segment wildcard sysctl check for SysctlModule.|PRJ-022, CTN-025, DES-158, REQ-143, REQ-146|
|`SysctlModuleOptions`|struct|pub|34-38|Configure injectable procfs root, initial sysctl checks, and optional clock hook.|DES-158, REQ-146|
|`SysctlModule`|struct|pub|44-50|Implement the pluggable multi-target sysctl monitoring module without root privileges or subprocesses.|PRJ-022, CTN-025, CTN-019, DES-149, DES-158, REQ-142, REQ-146|
|`NewSysctlModule`|fn|pub|58-73|Create a pluggable sysctl monitoring module instance.|PRJ-022, DES-158, REQ-146|
|`Name`|method|pub|80-82|Return the canonical sysctl module identifier.|DES-158|
|`Enabled`|method|pub|90-92|Evaluate module enablement from monitoring configuration.|DES-158, REQ-142|
|`Interval`|method|pub|100-105|Implement ScheduledModule to supply the sysctl polling interval.|DES-138, REQ-142|
|`UpdateChecks`|method|pub|112-117|Update configured sysctl checks under mutex.|DES-158, DES-160, REQ-140|
|`Probe`|method|pub|124-127|Execute all configured sysctl checks and return an aggregate summary Sample.|DES-149, DES-158, REQ-135, REQ-146|
|`ProbeAll`|method|pub|135-149|Evaluate exact and single-segment wildcard sysctl assertions under procRoot/sys.|PRJ-022, CTN-025, DES-149, DES-158, REQ-135, REQ-146|
|`probeOne`|method|priv|153-256|Evaluate one exact or single-segment wildcard sysctl rule.|DES-158, REQ-146|
|`mismatches`|const|priv|203|||
|`readErrors`|const|priv|204|||
|`sysctlEntry`|struct|priv|258-261|||
|`resolveSysctlPaths`|fn|priv|265-302|Resolve a validated dot-separated sysctl key (with at most one '*' segment) to /proc/sys paths.|DES-158, REQ-146|
|`matched`|const|priv|289|||

## `src/monitoring/systemctl.go` (Go, 230L, 15 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-50|||
|`monitoring.CommandRunner`|type|pub|26|Execute an external command bounded by context and return stdout, stderr, exit code, and start/context error.|DES-120, REQ-078, REQ-079, REQ-080|
|`monitoring.DefaultCommandRunner`|fn|pub|36-50|Run an OS command with context cancellation and capture stdout, stderr, and exit status.|CTN-018, DES-120, REQ-078, REQ-079|
|`monitoring.outBuf`|const|priv|38|||
|`monitoring.exitErr`|const|priv|45|||
|`SystemctlModule`|struct|pub|56-58|Implement the pluggable systemctl system-state monitoring module.|PRJ-014, CTN-018, CTN-019, DES-120, DES-121, REQ-078, REQ-079, REQ-080|
|`NewSystemctlModule`|fn|pub|66-71|Create a systemctl monitoring module instance.|DES-120, REQ-078|
|`Name`|method|pub|78-80|Return the module identifier.|DES-120|
|`Enabled`|method|pub|88-90|Evaluate module enablement from monitoring configuration.|DES-120, REQ-074|
|`Probe`|method|pub|98-163|Probe systemd system state and optionally collect failed unit names when degraded.|DES-120, DES-121, REQ-078, REQ-079, REQ-080|
|`failedUnits`|const|priv|145|||
|`collectFailedUnits`|method|priv|167-196|Collect failed systemd unit names best-effort within a bounded sub-timeout.|DES-121, REQ-080|
|`normalizeSystemctlState`|fn|priv|200-211|Map trimmed lowercase systemctl output onto canonical state names.|REQ-078|
|`formatProbeError`|fn|priv|215-230|Build a clear probe error string when systemctl produced empty stdout.|REQ-079|
|`exitErr`|const|priv|218|||

## `src/monitoring/systemd_units.go` (Go, 234L, 11 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`monitoring`|mod|priv|1-29|||
|`SystemdUnitsModule`|struct|pub|23-29|Implement the pluggable multi-target systemd_units monitoring module.|PRJ-021, CTN-024, CTN-019, DES-149, DES-151, REQ-133, REQ-136, REQ-140|
|`SystemdUnitsModuleOptions`|struct|pub|34-38|Configure injectable command runner, initial unit checks, and optional clock hook.|DES-151, REQ-136|
|`NewSystemdUnitsModule`|fn|pub|46-62|Create a pluggable systemd_units monitoring module instance.|PRJ-021, DES-151, REQ-136|
|`Name`|method|pub|69-71|Return the canonical systemd_units module identifier.|DES-151|
|`Enabled`|method|pub|79-81|Evaluate module enablement from monitoring configuration.|DES-151, REQ-133|
|`Interval`|method|pub|89-94|Implement ScheduledModule to supply the systemd_units polling interval.|DES-138, REQ-133|
|`UpdateChecks`|method|pub|101-107|Update configured systemd unit targets under mutex.|DES-151, REQ-140|
|`Probe`|method|pub|115-118|Execute all configured unit probes and return an aggregate summary Sample.|DES-149, DES-151, REQ-135, REQ-136|
|`ProbeAll`|method|pub|126-141|Execute `systemctl is-active <unit>` for each configured target without elevated privileges.|PRJ-021, CTN-024, DES-149, DES-151, REQ-135, REQ-136|
|`probeOne`|method|priv|145-234|Probe a single systemd unit with bounded sub-timeout.|DES-151, REQ-136|

## `src/service/config.go` (Go, 244L, 10 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`service`|mod|priv|2-35|||
|`Config`|struct|pub|22-35|Carry validated service, shared TCP entry-point, REST CORS, monitoring, alerting, database, and auto-update runtime settings.|DES-105, DES-119, DES-124, DES-133, DES-145, REQ-054, REQ-055, REQ-056, REQ-057, REQ-058, REQ-059, REQ-074, REQ-075, REQ-076, REQ-077, REQ-099, REQ-100, REQ-107, REQ-123|
|`DefaultConfig`|fn|pub|44-65|Construct default service settings.|CTN-017, REQ-054, REQ-055, REQ-056, REQ-057, REQ-058, REQ-059, REQ-074, REQ-075, REQ-076, REQ-077, REQ-089, REQ-090, REQ-099, REQ-100, REQ-123|
|`ResolveChecksFile`|fn|pub|74-79|Resolve the effective declarative monitoring checks file path.|REQ-134|
|`ResolveDatabaseFile`|fn|pub|88-93|Resolve the effective monitoring database file path.|REQ-100|
|`ResolveWebPushStateFile`|fn|pub|102-107|Resolve the effective Web Push VAPID and subscription state file path.|REQ-090|
|`ResolvePIDFile`|fn|pub|117-125|Resolve the effective PID file path.|REQ-058|
|`ResolveCORSOrigin`|fn|pub|135-140|Resolve the effective CORS Access-Control-Allow-Origin value.|REQ-059|
|`ListenAddr`|method|pub|147-149|Format the shared TCP/IP entry-point bind address.|DES-119, REQ-056|
|`Validate`|method|pub|156-244|Validate runtime service, monitoring, alerting, and database configuration invariants.|DES-119, DES-124, DES-133, DES-145, DES-166, REQ-054, REQ-055, REQ-056, REQ-057, REQ-074, REQ-075, REQ-076, REQ-077, REQ-099, REQ-107, REQ-123, REQ-152|

## `src/service/pidfile.go` (Go, 117L, 7 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`service`|mod|priv|1-20|||
|`PIDFile`|struct|pub|16-20|Manage a flock-locked PID file across the service lifetime.|DES-105, DES-110, REQ-062|
|`AcquirePIDFile`|fn|pub|29-68|Acquire an exclusive PID file lock and persist the decimal PID.|CTN-014, DES-110, REQ-062|
|`Path`|method|pub|75-80|Return the PID file path.|DES-110|
|`PID`|method|pub|87-92|Return the recorded PID.|DES-110|
|`Release`|method|pub|99-117|Safely remove and unlock the PID file on service exit.|DES-110, REQ-066, REQ-067|
|`removeErr`|const|priv|106|||

## `src/service/supervisor.go` (Go, 1852L, 37 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`service`|mod|priv|1-111|||
|`service.ConfigLoader`|type|pub|71|Supply live configuration reloading to the supervisor.|REQ-064, REQ-065|
|`Options`|struct|pub|77-111|Configure supervisor version, initial config, hooks, monitoring/alerting/auto-update test injectors, and signal injection.|DES-105, DES-112, DES-124, DES-139, DES-145, DES-146, DES-166, CTN-021, REQ-060|
|`storageHistoryAdapter`|struct|priv|113-115|||
|`RecordBatch`|method|pub|119-124|Record a batch of timestamped monitoring metrics into storage.Store.|DES-139, REQ-109|
|`Query`|method|pub|128-141|Query historical points from storage.Store and map them to monitoring.MetricPoint values.|DES-139, REQ-110|
|`newProcResourceSampler`|fn|priv|145-168|Build a default ResourceSampler backed by a dedicated sysinfo.Collector isolated from REST polling.|DES-139, REQ-108|
|`responseTracker`|struct|priv|170-173|||
|`WriteHeader`|method|pub|176-179|Record that HTTP response headers have been committed.||
|`Write`|method|pub|182-185|Record implicit header commit on first body write.||
|`dispatchJob`|struct|priv|187-192|||
|`workerSlot`|struct|priv|194-199|||
|`Supervisor`|struct|pub|205-235|Coordinate one shared TCP/IP listener, four supervised goroutines, background database persistence, periodic auto-update, and signal-driv...|PRJ-010, PRJ-014, PRJ-015, PRJ-016, PRJ-020, CTN-005, CTN-014, CTN-018, CTN-022, CTN-023, DES-105, DES-112, DES-119, DES-124, DES-125, DES-136, DES-146, REQ-060, REQ-061, REQ-064, REQ-065, REQ-066, REQ-067, REQ-087, REQ-102, REQ-104, REQ-105, REQ-106, REQ-129, REQ-131|
|`NewSupervisor`|fn|pub|243-410|Construct a new service Supervisor with active HTTP, REST, monitoring, and alerting workers.|PRJ-017, PRJ-021, PRJ-022, PRJ-023, PRJ-024, DES-105, DES-112, DES-124, DES-125, DES-139, DES-154, DES-160, DES-163, DES-166, REQ-060, REQ-061, REQ-108, REQ-109, REQ-140, REQ-142, REQ-148, REQ-152|
|`Run`|method|pub|417-514|Execute the supervised service lifecycle until terminated.|PRJ-010, PRJ-016, PRJ-019, PRJ-020, DES-110, DES-111, DES-112, DES-119, DES-136, DES-144, DES-146, REQ-060, REQ-061, REQ-062, REQ-063, REQ-064, REQ-065, REQ-066, REQ-067, REQ-102, REQ-104, REQ-105, REQ-106, REQ-118, REQ-129, REQ-130, REQ-131|
|`AppStatus`|method|pub|521-549|Return a thread-safe snapshot of application status.|PRJ-012, DES-119, REQ-069, REQ-071|
|`lastReload`|const|priv|530|||
|`Threads`|method|pub|556-564|Return ordered status snapshots for all four supervised workers.|PRJ-012, DES-112, REQ-061, REQ-069|
|`SystemMetrics`|method|pub|571-573|Collect host CPU, load, memory, and uptime metrics.|PRJ-012, DES-106, REQ-070|
|`MonitoringStatus`|method|pub|580-582|Return a thread-safe snapshot of modular monitoring state and module probe results.|PRJ-014, DES-121, DES-126, REQ-088|
|`AlertingStatus`|method|pub|589-591|Return a thread-safe snapshot of alerting hysteresis states and recent delivery events.|PRJ-015, CTN-020, DES-122, DES-126, REQ-088|
|`WebPushConfig`|method|pub|598-600|Return secret-free Web Push configuration and subscriber count.|CTN-020, REQ-092|
|`SubscribeWebPush`|method|pub|608-610|Register or update a browser Web Push subscription via the alerting engine.|CTN-020, DES-127, REQ-093|
|`UnsubscribeWebPush`|method|pub|618-620|Remove a browser Web Push subscription via the alerting engine.|DES-127, REQ-093|
|`SendTestNotification`|method|pub|628-630|Expose the engine's Pushover and Web Push test fan-out to the REST handler.|DES-169, REQ-158, REQ-159|
|`CORSOrigin`|method|pub|637-647|Resolve the active CORS origin from current config and the single bound listening address.|REQ-059, REQ-069|
|`Now`|method|pub|654-659|Return the current UTC timestamp (using injected clock when configured).|REQ-069, DES-124|
|`ListenAddress`|method|pub|666-670|Return the live bound shared TCP/IP entry-point address.|DES-119, REQ-056, REQ-068, REQ-069|
|`HTTPAddress`|method|pub|677-679|Return the live bound HTTP address on the shared listener.|DES-119, REQ-068|
|`Storage`|method|pub|686-688|Expose the supervised in-memory monitoring database Store.|PRJ-016, DES-133, DES-136|
|`AutoUpdater`|method|pub|695-697|Expose the supervised background Updater for diagnostics and testing.|PRJ-020, DES-145, DES-146, REQ-129|
|`MonitoringHistory`|method|pub|707-712|Provide thread-safe range-query access to historical monitoring metrics.|PRJ-017, PRJ-018, DES-139, DES-140, REQ-110, REQ-112, REQ-113|
|`RESTAddress`|method|pub|719-721|Return the live bound REST address on the shared listener.|DES-119, REQ-069|
|`currentConfig`|method|priv|724-728|Return a copy of the active Config under read lock.||
|`getLogger`|method|priv|731-735|Return the active Logger under read lock.||
|`setLogger`|method|priv|738-758|Swap the active Logger safely under write lock and propagate to monitoring, alerting, and storage subsystems.||
|`setWorkerState`|method|priv|762-783|Update a worker's observable state and log the transition.|DES-112, REQ-061, REQ-063|

## `src/service/syslog.go` (Go, 200L, 13 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`service`|mod|priv|1-23|||
|`Logger`|struct|pub|17-23|Provide thread-safe syslog and structured fallback logging.|CTN-014, DES-105, DES-111, REQ-063|
|`ParseFacility`|fn|pub|31-56|Convert a facility name to syslog.Priority.|DES-111, REQ-055|
|`NewLogger`|fn|pub|67-94|Construct a service Logger with syslog and fallback support.|DES-111, REQ-055, REQ-063|
|`UsingSyslog`|method|pub|101-108|Check if syslog transport is active.|DES-111|
|`Info`|method|pub|116-118|Emit an INFO log record.|DES-111, REQ-063|
|`Warning`|method|pub|126-128|Emit a WARNING log record.|DES-111, REQ-063|
|`Error`|method|pub|136-138|Emit an ERROR log record.|DES-111, REQ-063|
|`Close`|method|pub|145-157|Release syslog resources cleanly.|DES-111, REQ-066, REQ-067|
|`log`|method|priv|161-183|Dispatch one formatted message to syslog or fallback writer.|DES-111, REQ-063|
|`err`|const|priv|169|||
|`writeFallback`|method|priv|187-191|Write one structured fallback record acquiring the logger mutex.|DES-111|
|`writeFallbackLocked`|method|priv|195-200|Write one structured fallback record while holding l.mu.|DES-111|

## `src/storage/database.go` (Go, 702L, 33 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`storage`|mod|priv|2-46|||
|`LogSink`|iface|pub|42-46|Decouple storage logging from the concrete supervisor syslog logger.|DES-133, REQ-104|
|`Config`|struct|pub|52-56|Carry validated database path, periodic save interval, and retention window.|PRJ-016, DES-133, REQ-099, REQ-100, REQ-105|
|`DefaultConfig`|fn|pub|63-69|Construct default database persistence and retention settings.|PRJ-016, REQ-099|
|`normalized`|method|priv|73-86|Normalize unset or out-of-range timing and retention values to safe bounds.|DES-133, REQ-099, REQ-103, REQ-104|
|`Point`|struct|pub|92-95|Store a single Unix-second timestamp and finite floating-point metric value.|DES-134, REQ-101|
|`Stats`|struct|pub|101-113|Expose current series count, point totals, persistence counters, and retention settings.|DES-133, DES-135, REQ-103, REQ-104|
|`persistedEnvelope`|struct|priv|115-119|||
|`StoreOptions`|struct|pub|125-129|Configure database persistence settings, injectable clock, and optional log sink.|DES-133, DES-134|
|`Store`|struct|pub|135-151|Manage named timestamp-ordered numeric series with periodic flushing and retention purging.|PRJ-016, CTN-022, DES-133, DES-134, DES-135, DES-136, REQ-100, REQ-101, REQ-102, REQ-103, REQ-104, REQ-105, REQ-106|
|`NewStore`|fn|pub|159-171|Construct a new Store with normalized configuration and optional clock/logger.|PRJ-016, DES-133, DES-134|
|`SetLogger`|method|pub|178-182|Replace the active LogSink under write lock.|DES-133, REQ-104|
|`getLogger`|method|priv|186-190|Read the active LogSink under read lock.|DES-133|
|`Path`|method|pub|197-201|Return the active database file path.|DES-133, REQ-100, REQ-105|
|`saveInterval`|method|priv|205-209|Read the active save interval duration under read lock.|DES-133, REQ-104|
|`Record`|method|pub|218-231|Record one timestamped metric value in memory.|DES-134, REQ-101|
|`RecordBatch`|method|pub|239-261|Record a batch of named metrics at a common timestamp.|DES-134, REQ-101|
|`recordLocked`|method|priv|265-286|Insert or upsert one point into a sorted series slice while holding s.mu.|DES-134, REQ-101|
|`Query`|method|pub|296-323|Query timestamp-ordered samples for one series within optional bounds.|DES-134, REQ-101|
|`SeriesNames`|method|pub|330-340|List every non-empty series currently stored in memory.|DES-134|
|`Purge`|method|pub|348-356|Enforce retention window by removing expired samples and reclaiming memory.|DES-134, REQ-103|
|`purgeLocked`|method|priv|360-384|Execute retention purge while holding s.mu.|DES-134, REQ-103|
|`normalizePoints`|fn|priv|388-414|Normalize loaded series by sorting ascending and deduplicating identical timestamps.|DES-134, REQ-102|
|`Load`|method|pub|421-487|Reload persisted time-series data from disk on startup.|PRJ-016, CTN-022, DES-135, REQ-102, REQ-103|
|`env`|const|priv|460|||
|`Save`|method|pub|494-497|Unconditionally persist the current database state to disk when Path is configured.|PRJ-016, CTN-022, DES-135, REQ-100, REQ-103, REQ-104, REQ-106|
|`SaveIfDirty`|method|pub|504-506|Conditionally flush dirty database state to disk.|PRJ-016, DES-135, REQ-103, REQ-104|
|`save`|method|priv|510-558|Serialize snapshot copying and atomic gzip-JSON persistence outside the in-memory lock.|CTN-022, DES-135, REQ-100, REQ-103, REQ-104|
|`writeEnvelopeAtomic`|fn|priv|562-607|Write versioned gzip-JSON envelope atomically with 0700 parent dir, 0600 file mode, fsync, and rename.|CTN-022, DES-135, REQ-100|
|`UpdateConfig`|method|pub|614-628|Apply reloaded database interval and retention settings at runtime.|DES-133, REQ-103, REQ-105|
|`Run`|method|pub|635-663|Run the background periodic persistence and purge ticker loop (THR:main#storage-sync).|PRJ-016, DES-133, DES-136, REQ-103, REQ-104, REQ-105|
|`Stats`|method|pub|670-702|Snapshot current series/point counts, dirty flag, and persistence telemetry.|DES-133, REQ-103, REQ-104|
|`lastSave`|const|priv|682|||

## `src/sysinfo/metrics.go` (Go, 341L, 22 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`sysinfo`|mod|priv|2-25|||
|`LoadAvg`|struct|pub|21-25|Represent Linux load average values.|DES-106, REQ-070|
|`CPUStats`|struct|pub|31-37|Represent aggregate CPU utilization percentages.|DES-106, REQ-070|
|`MemoryStats`|struct|pub|43-53|Represent host memory and swap utilization.|DES-106, REQ-070|
|`SystemMetrics`|struct|pub|59-66|Aggregate one snapshot of Linux host metrics.|PRJ-012, DES-106, REQ-070|
|`cpuSample`|struct|priv|68-73|||
|`Collector`|struct|pub|79-84|Collect Linux system metrics from a configurable procfs root.|CTN-005, CTN-014, DES-106, REQ-070|
|`NewCollector`|fn|pub|92-97|Create a procfs metrics collector.|DES-106, REQ-070|
|`Collect`|method|pub|104-135|Gather one complete Linux system metrics snapshot.|PRJ-012, DES-106, REQ-070|
|`computeCPU`|method|priv|139-176|Compute differential CPU percentages from consecutive /proc/stat samples.|REQ-070|
|`dUser`|const|priv|147|||
|`readLoadAvg`|fn|priv|180-202|Parse 1m, 5m, and 15m load averages from /proc/loadavg.|REQ-070|
|`readCPUSample`|fn|priv|206-244|Parse the aggregate cpu counter row from /proc/stat.|REQ-070|
|`vals`|const|priv|223|||
|`total`|const|priv|225|||
|`readMemInfo`|fn|priv|248-318|Parse RAM and swap counters from /proc/meminfo.|REQ-070|
|`used`|const|priv|289|||
|`usedPct`|const|priv|293|||
|`swapUsed`|const|priv|299|||
|`swapPct`|const|priv|303|||
|`readUptime`|fn|priv|322-336|Parse system uptime in seconds from /proc/uptime.|REQ-070|
|`round2`|fn|priv|339-341|Round a float to two decimal places.||

## `src/updater/updater.go` (Go, 811L, 40 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`updater`|mod|priv|2-48|||
|`updater.defaultGoFallbacks`|const|priv|44|Define default module metadata, Go proxy endpoint, timeouts, and check interval bounds.|PRJ-020, CTN-023, DES-145, REQ-123, REQ-124, REQ-126|
|`LogSink`|iface|pub|54-58|Decouple updater logging from the concrete supervisor syslog logger.|DES-145, REQ-125, REQ-128|
|`CommandRunner`|type|pub|69|Abstract external go install execution for deterministic testing.|DES-145, DES-147, REQ-126, REQ-129|
|`Config`|struct|pub|75-78|Carry auto-update enablement flag and periodic check interval.|PRJ-020, DES-145, REQ-123, REQ-129|
|`DefaultConfig`|fn|pub|85-90|Construct default auto-update settings (enabled=yes, check-interval-sec=300).|PRJ-020, REQ-123|
|`normalized`|method|priv|94-103|Normalize unset or out-of-range check intervals to canonical bounds.|DES-145, REQ-123|
|`Options`|struct|pub|109-126|Configure module coordinates, runtime settings, and injectable platform/HTTP/command/path hooks.|CTN-023, DES-145, DES-147, REQ-124, REQ-125, REQ-126, REQ-127|
|`Result`|struct|pub|132-141|Report version check, skip, and atomic replacement results.|DES-145, REQ-124, REQ-125, REQ-127, REQ-128, REQ-131|
|`Updater`|struct|pub|147-168|Orchestrate periodic Linux service self-updates with concurrency guarding and live SIGHUP reload.|PRJ-020, CTN-023, DES-145, DES-146, DES-147, REQ-124, REQ-125, REQ-126, REQ-127, REQ-128, REQ-129|
|`New`|fn|pub|176-245|Create a new Updater instance.|CTN-023, DES-145, REQ-123, REQ-124, REQ-126|
|`EscapeModulePath`|fn|pub|253-264|Encode a Go module path for proxy.golang.org URLs.|CTN-023, DES-145, REQ-124|
|`b`|const|priv|254|||
|`VersionTuple`|fn|pub|272-283|Parse version string components into unsigned integer tuples.|DES-145, REQ-047, REQ-124|
|`CompareVersions`|fn|pub|292-312|Compare candidate and current version strings lexicographically by numeric tuple.|DES-145, REQ-047, REQ-124|
|`va`|const|priv|297|||
|`trimVersion`|fn|priv|316-321|Strip one optional leading v or V tag prefix.|REQ-124|
|`SetLogger`|method|pub|328-332|Replace the updater log sink for live syslog reconfiguration.|DES-145, REQ-129|
|`getLogger`|method|priv|335-339|Read the active LogSink under read lock.||
|`Config`|method|pub|346-350|Return the live enabled state and check interval under read lock.|DES-145, REQ-129|
|`UpdateConfig`|method|pub|357-367|Update auto-update runtime settings without restarting the service.|DES-145, DES-146, REQ-123, REQ-129|
|`effectiveInterval`|method|priv|371-380|Compute the effective sleep interval for the periodic loop (honoring test override if configured).|DES-145, REQ-124|
|`LatestURL`|method|pub|387-389|Build the Go module proxy @latest metadata URL.|DES-145, REQ-124|
|`FetchLatestVersion`|method|pub|397-439|Fetch the latest published module version from proxy.golang.org.|CTN-023, DES-145, REQ-124|
|`payload`|const|priv|428|||
|`classifyNetworkError`|fn|priv|443-455|Classify timeout vs generic transport errors from HTTP client calls.|REQ-124|
|`netErr`|const|priv|447|||
|`ResolveGoBinary`|method|pub|462-473|Resolve the go toolchain executable for minimal systemd --user PATH environments.|DES-145, REQ-126|
|`CheckAndUpdate`|method|pub|481-603|Perform one guarded update check and atomic installation cycle.|PRJ-020, CTN-009, CTN-023, DES-145, DES-147, REQ-124, REQ-125, REQ-126, REQ-127, REQ-128, REQ-129|
|`pairs`|const|priv|584|||
|`Run`|method|pub|611-651|Run the supervisor-managed background auto-update loop (THR:main#auto-update).|PRJ-020, DES-146, REQ-124, REQ-128, REQ-129, REQ-131|
|`verifyStagedBinary`|method|priv|655-671|Verify a staged binary exists, is non-empty, and matches the expected Go module package path via debug/buildinfo.|DES-145, REQ-127|
|`checkDirWritable`|fn|priv|675-687|Verify the target binary directory is writable under current process privileges before building.|DES-117, REQ-125|
|`buildInstallEnv`|fn|priv|691-701|Build a clean child environment for go install with explicit GOPROXY and GOBIN overrides.|DES-147, REQ-126|
|`defaultCommandRunner`|fn|priv|705-710|Execute the external go install command with bounded context cancellation and WaitDelay.|DES-147, REQ-126, REQ-129|
|`replacePair`|struct|priv|712-715|||
|`preparedTemp`|struct|priv|717-720|||
|`replaceBinariesAtomic`|fn|priv|724-760|Stage all replacement binaries as chmod 0755 fsynced same-directory temp files before atomically renaming them.|DES-147, REQ-127, REQ-128|
|`stageTempBinary`|fn|priv|764-801|Copy one verified binary into a same-directory temp file with 0755 permissions and fsync.|DES-147, REQ-127|
|`stopTimer`|fn|priv|804-811|Stop and drain a Go timer safely across Go 1.22+ runtimes.||

## `src/web/assets/app.js` (JavaScript, 2212L, 91 symbols)

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`THEME_STORAGE_KEY`|const|priv|9|Embedded responsive web dashboard, interactive history histogram, mobile tab navigator, dual-storage theme manager, and Web Push client.|PRJ-013, PRJ-018, PRJ-021, PRJ-024, CTN-016, CTN-020, DES-114, DES-126, DES-132, DES-141, DES-142, DES-155, DES-168, REQ-068, REQ-071, REQ-088, REQ-095, REQ-096, REQ-097, REQ-098, REQ-114, REQ-115, REQ-116, REQ-117, REQ-141, REQ-157|
|`THEME_COOKIE_NAME`|const|priv|10|||
|`TAB_STORAGE_KEY`|const|priv|11|||
|`TAB_COOKIE_NAME`|const|priv|12|||
|`THEME_COLORS`|const|priv|13|||
|`VALID_THEME_MODES`|const|priv|17|||
|`VALID_TABS`|const|priv|18|||
|`HISTORY_WINDOWS`|const|priv|19|||
|`HISTORY_DEFAULT_BUCKETS`|const|priv|20|||
|`HISTORY_MIN_ZOOM_SPAN_SEC`|const|priv|21|||
|`HISTORY_MAX_ZOOM_SPAN_SEC`|const|priv|22|||
|`HISTORY_REFRESH_MS`|const|priv|23|||
|`CHART_WIDTH`|const|priv|24|||
|`CHART_HEIGHT`|const|priv|25|||
|`CHART_PAD_LEFT`|const|priv|26|||
|`CHART_PAD_RIGHT`|const|priv|27|||
|`CHART_PAD_TOP`|const|priv|28|||
|`CHART_PAD_BOTTOM`|const|priv|29|||
|`CHART_PLOT_WIDTH`|const|priv|30|||
|`CHART_PLOT_HEIGHT`|const|priv|31|||
|`byId`|fn|priv|33-42|||
|`apiPath`|fn|priv|40-42|||
|`safeReadStorage`|fn|priv|80-89|||
|`safeWriteStorage`|fn|priv|91-99|||
|`safeReadCookie`|fn|priv|105-122|Read one named first-party cookie value safely.|REQ-095, REQ-096|
|`safeWriteCookie`|fn|priv|128-136|Persist one first-party preference cookie with Lax SameSite and 1-year Max-Age.|REQ-095, REQ-096|
|`readPersistentPref`|fn|priv|142-152|Read a client preference from localStorage with first-party cookie fallback.|REQ-095, REQ-096|
|`writePersistentPref`|fn|priv|158-161|Write a client preference to both localStorage and first-party cookie storage.|REQ-095, REQ-096|
|`resolveEffectiveTheme`|fn|priv|163-171|||
|`applyTheme`|fn|priv|177-211|Apply the requested theme mode to document root, theme-color meta, buttons, and settings status.|REQ-095|
|`initTheme`|fn|priv|217-253|Initialize theme detection, dual-storage persistence, OS media listener, and cross-tab sync.|REQ-095|
|`onThemeChange`|fn|priv|220-224|||
|`applyActiveTab`|fn|priv|259-286|Activate one mobile bottom navigation tab panel and sync ARIA tab states.|REQ-096|
|`initMobileTabs`|fn|priv|292-305|Initialize mobile bottom tab navigation with persistent active tab state.|REQ-096|
|`formatBytes`|fn|priv|307-319|||
|`formatDuration`|fn|priv|321-336|||
|`updateClock`|fn|priv|338-342|||
|`stateClass`|fn|priv|344-368|||
|`setText`|fn|priv|370-375|||
|`appendCell`|fn|priv|377-381|||
|`appendPillCell`|fn|priv|383-390|||
|`urlBase64ToUint8Array`|fn|priv|392-401|||
|`isIOSDevice`|fn|priv|403-412|||
|`isStandaloneMode`|fn|priv|414-425|||
|`isSecureOrigin`|fn|priv|427-435|||
|`showPushGuide`|fn|priv|437-453|||
|`updatePushControlsUI`|fn|priv|459-473|Update the availability and status of the Web Push controls.|REQ-160|
|`hasPushRuntime`|fn|priv|475-485|||
|`initWebPush`|fn|priv|487-561|||
|`handlePushToggleClick`|fn|priv|563-619|||
|`handlePushTestClick`|fn|priv|625-658|Request one test notification for every registered device and the Pushover account and announce the per-channel result.|REQ-158, REQ-159, REQ-160, REQ-161|
|`formatTestNotificationResult`|fn|priv|666-681|Describe the per-channel outcome of a test notification for the dashboard status line.|REQ-159, REQ-160|
|`maybeEmitForegroundFallback`|fn|priv|687-740|Emit deduplicated browser foreground fallback notifications for alert and service lifecycle events.|REQ-098, REQ-122|
|`renderCertificates`|fn|priv|746-839|Render the conditional TLS/X.509 certificates dashboard card only when certificates monitoring is enabled with configured checks.|PRJ-024, CTN-016, CTN-020, DES-168, REQ-157|
|`renderMonitoring`|fn|priv|841-927|||
|`renderAlerting`|fn|priv|929-1013|||
|`setBar`|fn|priv|1019-1038|Update a meter bar fill width and threshold severity class (ok/warn/err).|DES-132, REQ-071|
|`createSvgEl`|fn|priv|1044-1049|Create an SVG child element using the parent SVG namespace without literal external URLs.|CTN-016, DES-141|
|`clampNumber`|fn|priv|1051-1053|||
|`pad2`|fn|priv|1055-1057|||
|`formatUtcAxisTime`|fn|priv|1059-1069|||
|`formatUtcTimestamp`|fn|priv|1071-1087|||
|`formatUtcShortTime`|fn|priv|1089-1092|||
|`formatBucketTimeRange`|fn|priv|1094-1113|||
|`formatKpiPair`|fn|priv|1115-1120|||
|`formatBucketMetricLine`|fn|priv|1122-1138|||
|`isHistoryZoomed`|fn|priv|1140-1142|||
|`buildHistoryUrl`|fn|priv|1144-1159|||
|`updateHistoryControlsUI`|fn|priv|1165-1228|Synchronize window buttons, pan/zoom controls, touch select toggle, and range badge.|REQ-115, REQ-117|
|`hideBucketTooltip`|fn|priv|1230-1248|||
|`showBucketTooltip`|fn|priv|1254-1333|Highlight an inspected bucket, position the crosshair, and populate the bounded hover tooltip.|REQ-116|
|`renderHistoryChart`|fn|priv|1339-1524|Render rounded grouped CPU, memory, and swap histogram bars, 0%-100% grid, axes, KPIs, and empty state.|PRJ-018, DES-141, REQ-114|
|`fetchHistory`|fn|priv|1530-1552|Fetch aggregated CPU, memory, and swap history from /api/v1/monitoring/history with stale-response protection.|PRJ-018, REQ-115, REQ-117|
|`eventToSvgX`|fn|priv|1554-1572|||
|`svgXToBucketIndex`|fn|priv|1574-1581|||
|`updateBrushPreview`|fn|priv|1583-1606|||
|`hideBrushPreview`|fn|priv|1608-1613|||
|`updateBrushRect`|fn|priv|1615-1627|||
|`hideBrushRect`|fn|priv|1629-1634|||
|`getZoomAnchorRatio`|fn|priv|1640-1651|Compute the zoom anchor ratio using the currently inspected bucket when active, else center (0.5).|REQ-117|
|`applyZoomRange`|fn|priv|1657-1684|Apply a zoomed [fromUnix, toUnix] range and re-query the backend for finer bucket resolution.|REQ-117|
|`zoomByFactor`|fn|priv|1690-1708|Zoom in or out around an anchor ratio in [0, 1] of the active time range.|REQ-117|
|`panHistoryByRatio`|fn|priv|1714-1726|Pan the active zoomed time range horizontally by a signed fraction of its span.|REQ-117|
|`resetHistoryZoom`|fn|priv|1728-1736|||
|`selectHistoryWindow`|fn|priv|1738-1747|||
|`touchDistance`|fn|priv|1749-1753|||
|`initHistoryControls`|fn|priv|1759-2002|Wire time-window selectors, pan/zoom toolbar, drag-brush with preview, wheel zoom, 2-finger pinch, swipe-pan, and hover/tap inspection.|DES-141, DES-142, REQ-115, REQ-116, REQ-117|
|`finishDrag`|fn|priv|1802-1827|||
|`renderStatus`|fn|priv|2004-2128|||
|`start`|fn|priv|2130-2209|||
|`poll`|fn|priv|2168-2204|||

## `src/web/assets/sw.js` (JavaScript, 297L, 6 symbols)

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`CACHE_NAME`|const|priv|8|Service Worker handling app-shell precaching, fetch caching strategies, background Web Push alerts, and notification clicks.|PRJ-013, CTN-016, DES-114, DES-130, REQ-097, REQ-098|
|`SHELL_ASSETS`|const|priv|9|||
|`isBypassPath`|fn|priv|27-33|Determine whether a request pathname targets a dynamic API or runtime config endpoint that must bypass SW caching.|DES-130, REQ-098|
|`isImmutableIconPath`|fn|priv|41-47|Determine whether a request pathname targets an immutable icon or favicon asset.|DES-130, REQ-097, REQ-098|
|`isShellAssetPath`|fn|priv|55-63|Determine whether a request pathname targets a network-first app-shell asset.|DES-130, REQ-098|
|`resolveScopeUrl`|fn|priv|71-87|Resolve a notification target URL relative to the Service Worker registration scope.|REQ-097, REQ-098|

## `src/web/history.go` (Go, 434L, 25 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`web`|mod|priv|1-32|||
|`web.historyWindowDurations`|const|priv|25|Define canonical window presets and bucket bounds for /api/v1/monitoring/history.|PRJ-018, DES-140, REQ-112, REQ-113|
|`HistoryMetricStats`|struct|pub|38-43|Represent per-bucket average, minimum, maximum, and sample count.|DES-140, REQ-113|
|`HistorySeriesSummary`|struct|pub|49-55|Represent overall average, minimum, maximum, latest value, and sample count across [from, to].|DES-140, REQ-113|
|`HistoryBucket`|struct|pub|61-69|Represent one uniform time bucket in the historical histogram response.|DES-140, REQ-113|
|`HistorySummary`|struct|pub|75-79|Group window-level summary statistics for CPU, memory, and swap utilization series.|DES-140, REQ-113|
|`HistoryRawCounts`|struct|pub|85-89|Report raw sample totals for cpu.usage_percent, memory.used_percent, and swap.used_percent in [from, to].|DES-140, REQ-113|
|`HistoryResponse`|struct|pub|95-106|Carry aggregated CPU, memory, and swap histogram buckets, window bounds, and summary KPIs.|PRJ-018, CTN-014, CTN-020, DES-140, REQ-112, REQ-113|
|`historyQuery`|struct|priv|108-113|||
|`metricAccumulator`|struct|priv|115-120|||
|`add`|method|priv|122-136|||
|`stats`|method|priv|138-148|||
|`seriesSummaryAccumulator`|struct|priv|150-155|||
|`add`|method|priv|157-164|||
|`finish`|method|priv|166-181|||
|`handleMonitoringHistory`|fn|priv|185-203|Handle GET /api/v1/monitoring/history with query validation and uniform time-bucket aggregation.|PRJ-018, CTN-014, CTN-020, DES-140, REQ-112, REQ-113|
|`parseHistoryQuery`|fn|priv|207-278|Validate and resolve window, from, to, and buckets query parameters for /api/v1/monitoring/history.|DES-140, REQ-112|
|`toTime`|const|priv|246|||
|`fromTime`|const|priv|257|||
|`parseHistoryTimestamp`|fn|priv|282-300|Parse a query timestamp expressed as Unix epoch seconds or RFC3339 into UTC whole seconds.|DES-140, REQ-112|
|`BuildHistoryResponse`|fn|pub|315-428|Aggregate historical CPU, memory, and swap samples over [from, to] into uniform buckets and summary KPIs.|PRJ-018, CTN-014, DES-140, REQ-113|
|`cpuSummary`|const|priv|350|||
|`memSummary`|const|priv|351|||
|`swapSummary`|const|priv|352|||
|`roundHistory2`|fn|priv|432-434|Round a finite float64 metric value to two decimal places.|REQ-113|

## `src/web/http_server.go` (Go, 164L, 4 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`web`|mod|priv|2-30|||
|`web.assetsFS`|const|priv|19|||
|`web.immutableAssetCacheControl`|const|priv|21|||
|`HTTPConfig`|struct|pub|27-30|Carry runtime configuration for the embedded web application.|DES-114, REQ-068|

## `src/web/rest_server.go` (Go, 299L, 14 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`web`|mod|priv|1-34|||
|`web.maxPushRequestBodyBytes`|const|priv|18|||
|`ThreadSnapshot`|struct|pub|24-34|Represent a point-in-time worker thread state snapshot.|PRJ-012, DES-112, REQ-061, REQ-069|
|`AppStatusSnapshot`|struct|pub|40-54|Represent a point-in-time service status snapshot.|PRJ-012, REQ-069, REQ-071|
|`StatusProvider`|iface|pub|60-72|Decouple REST handlers from the concrete supervisor implementation.|DES-107, DES-113, DES-126, DES-140, REQ-069, REQ-088, REQ-092, REQ-093, REQ-112, REQ-113|
|`unsubscribeRequest`|struct|priv|74-76|||
|`testNotificationSender`|iface|priv|80-82|Expose test notification fan-out for providers supporting the dashboard Send Test Notification action.|DES-169, REQ-158|
|`testNotificationResponse`|struct|priv|87-93|Report per-channel acceptance, subscriber counts, and sanitized failures for a test notification.|CTN-020, REQ-159|
|`NewRESTHandler`|fn|pub|101-243|Build the REST API HTTP handler.|PRJ-005, PRJ-012, PRJ-018, CTN-005, CTN-014, CTN-020, DES-107, DES-113, DES-126, DES-140, REQ-069, REQ-088, REQ-092, REQ-093, REQ-112, REQ-113, REQ-158|
|`sub`|const|priv|174|||
|`req`|const|priv|204|||
|`handleTestNotification`|fn|priv|247-279|Fan out a dashboard test notification and translate its per-channel outcome into a credential-free JSON response.|CTN-020, REQ-158, REQ-159, REQ-161|
|`request`|const|priv|254|||
|`corsMiddleware`|fn|priv|283-299|Apply configured CORS headers and handle OPTIONS preflight requests.|DES-113, REQ-059, REQ-069|

---

## Requirement Traceability Index

| Requirement | Implementing Symbols |
|---|---|
| `CTN-005` | `src/cli/core.go#Run (L48-61)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/sysinfo/metrics.go#Collector (L79-84)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `CTN-006` | `src/cli/core.go#Run (L48-61)`, `src/cli/version_check.go#fetch (L62-90)` |
| `CTN-007` | `src/cli/version_check.go#saveCache (L141-152)` |
| `CTN-008` | `src/cli/version_check.go#checkVersions (L156-190)` |
| `CTN-009` | `src/cli/management.go#upgrade (L56-93)`, `src/cli/management.go#uninstall (L99-136)`, `src/updater/updater.go#CheckAndUpdate (L481-603)` |
| `CTN-014` | `src/service/pidfile.go#AcquirePIDFile (L29-68)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/syslog.go#Logger (L17-23)`, `src/sysinfo/metrics.go#Collector (L79-84)`, `src/web/history.go#HistoryResponse (L95-106)`, `src/web/history.go#handleMonitoringHistory (L185-203)`, `src/web/history.go#BuildHistoryResponse (L315-428)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `CTN-016` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#renderCertificates (L746-839)`, `src/web/assets/app.js#createSvgEl (L1044-1049)`, `src/web/assets/sw.js#CACHE_NAME (L8)` |
| `CTN-017` | `src/cli/config.go#schema (L51)`, `src/service/config.go#DefaultConfig (L44-65)` |
| `CTN-018` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/pushover.go#PushoverClient (L44-47)`, `src/alerting/pushover.go#NewPushoverClient (L56-69)`, `src/alerting/pushover.go#Send (L143-205)`, `src/alerting/webpush.go#WebPushStore (L127-133)`, `src/alerting/webpush.go#NewWebPushStore (L141-186)`, `src/alerting/webpush.go#keyPair (L273-300)`, `src/alerting/webpush.go#BuildVAPIDAuthHeader (L539-581)`, `src/alerting/webpush.go#EncryptWebPushPayload (L591-650)`, `src/alerting/webpush.go#deriveAES128GCMKeys (L654-666)`, `src/alerting/webpush.go#hkdfExtractSHA256 (L670-677)`, `src/alerting/webpush.go#hkdfExpandSHA256 (L681-693)`, `src/alerting/webpush.go#WebPushClient (L712-715)`, `src/alerting/webpush.go#NewWebPushClient (L723-732)`, `src/alerting/webpush.go#Send (L783-849)`, `src/monitoring/http_tls.go#HTTPTLSModule (L47-54)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/resources.go#ResourcesModule (L77-81)`, `src/monitoring/systemctl.go#monitoring.DefaultCommandRunner (L36-50)`, `src/monitoring/systemctl.go#SystemctlModule (L56-58)`, `src/service/supervisor.go#Supervisor (L205-235)` |
| `CTN-019` | `src/monitoring/certificates.go#CertificatesModule (L75-83)`, `src/monitoring/certificates.go#ProbeAll (L190-207)`, `src/monitoring/disk.go#DiskModule (L57-63)`, `src/monitoring/dns.go#DNSModule (L43-50)`, `src/monitoring/files.go#FilesModule (L59-64)`, `src/monitoring/http_tls.go#HTTPTLSModule (L47-54)`, `src/monitoring/http_tls.go#ProbeAll (L141-154)`, `src/monitoring/http_tls.go#readHTTP1Response (L355-411)`, `src/monitoring/monitoring.go#LogSink (L38-42)`, `src/monitoring/monitoring.go#Module (L258-262)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/network.go#NetworkModule (L76-83)`, `src/monitoring/ntp.go#NTPModule (L59-65)`, `src/monitoring/resources.go#ResourcesModule (L77-81)`, `src/monitoring/sockets.go#SocketsModule (L56-62)`, `src/monitoring/sysctl.go#SysctlModule (L44-50)`, `src/monitoring/systemctl.go#SystemctlModule (L56-58)`, `src/monitoring/systemd_units.go#SystemdUnitsModule (L23-29)` |
| `CTN-020` | `src/alerting/engine.go#LogSink (L77-81)`, `src/alerting/engine.go#Config (L87-100)`, `src/alerting/engine.go#PushoverConfigured (L129-131)`, `src/alerting/engine.go#AlertKeySnapshot (L170-181)`, `src/alerting/engine.go#Event (L187-197)`, `src/alerting/engine.go#Snapshot (L203-221)`, `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#WebPushConfig (L396-422)`, `src/alerting/engine.go#SubscribeWebPush (L430-455)`, `src/alerting/engine.go#TestNotificationResult (L482-488)`, `src/alerting/engine.go#SendTestNotification (L523-626)`, `src/alerting/engine.go#NotifyLifecycle (L741-808)`, `src/alerting/engine.go#ProcessSample (L834-922)`, `src/alerting/engine.go#planNotificationLocked (L926-1016)`, `src/alerting/engine.go#deliverNotification (L1020-1173)`, `src/alerting/engine.go#Snapshot (L1180-1249)`, `src/alerting/engine.go#formatMessage (L1253-1276)`, `src/alerting/engine.go#formatLifecycleMessage (L1280-1294)`, `src/alerting/engine.go#collectAlertingSecrets (L1316-1325)`, `src/alerting/pushover.go#PushoverMessage (L33-38)`, `src/alerting/pushover.go#PushoverClient (L44-47)`, `src/alerting/pushover.go#RedactSecrets (L88-90)`, `src/alerting/pushover.go#RedactSecretList (L99-112)`, `src/alerting/pushover.go#PushoverTestFailure (L120-126)`, `src/alerting/pushover.go#Send (L143-205)`, `src/alerting/webpush.go#WebPushKeys (L75-78)`, `src/alerting/webpush.go#WebPushSubscription (L84-89)`, `src/alerting/webpush.go#WebPushConfigSnapshot (L110-115)`, `src/alerting/webpush.go#WebPushStore (L127-133)`, `src/alerting/webpush.go#Secrets (L252-268)`, `src/alerting/webpush.go#ValidateWebPushSubscription (L308-329)`, `src/alerting/webpush.go#WebPushClient (L712-715)`, `src/alerting/webpush.go#WebPushTestFailure (L755-771)`, `src/alerting/webpush.go#Send (L783-849)`, `src/service/supervisor.go#AlertingStatus (L589-591)`, `src/service/supervisor.go#WebPushConfig (L598-600)`, `src/service/supervisor.go#SubscribeWebPush (L608-610)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#renderCertificates (L746-839)`, `src/web/history.go#HistoryResponse (L95-106)`, `src/web/history.go#handleMonitoringHistory (L185-203)`, `src/web/rest_server.go#testNotificationResponse (L87-93)`, `src/web/rest_server.go#NewRESTHandler (L101-243)`, `src/web/rest_server.go#handleTestNotification (L247-279)` |
| `CTN-021` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/pushover.go#PushoverClient (L44-47)`, `src/alerting/pushover.go#NewPushoverClient (L56-69)`, `src/alerting/pushover.go#Endpoint (L76-78)`, `src/alerting/pushover.go#Send (L143-205)`, `src/cli/config.go#schema (L51)`, `src/service/supervisor.go#Options (L77-111)` |
| `CTN-022` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#Load (L421-487)`, `src/storage/database.go#Save (L494-497)`, `src/storage/database.go#save (L510-558)`, `src/storage/database.go#writeEnvelopeAtomic (L562-607)` |
| `CTN-023` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/updater/updater.go#updater.defaultGoFallbacks (L44)`, `src/updater/updater.go#Options (L109-126)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#New (L176-245)`, `src/updater/updater.go#EscapeModulePath (L253-264)`, `src/updater/updater.go#FetchLatestVersion (L397-439)`, `src/updater/updater.go#CheckAndUpdate (L481-603)` |
| `CTN-024` | `src/monitoring/checks_config.go#HTTPTLSCheck (L42-53)`, `src/monitoring/checks_config.go#DNSCheck (L59-67)`, `src/monitoring/checks_config.go#ChecksSpec (L73-84)`, `src/monitoring/checks_config.go#LoadChecksFile (L174-200)`, `src/monitoring/dns.go#DNSModule (L43-50)`, `src/monitoring/dns.go#ProbeAll (L141-154)`, `src/monitoring/http_tls.go#HTTPTLSModule (L47-54)`, `src/monitoring/http_tls.go#ProbeAll (L141-154)`, `src/monitoring/systemd_units.go#SystemdUnitsModule (L23-29)`, `src/monitoring/systemd_units.go#ProbeAll (L126-141)` |
| `CTN-025` | `src/monitoring/disk.go#DiskCheck (L23-29)`, `src/monitoring/disk.go#DiskModule (L57-63)`, `src/monitoring/disk.go#DefaultDiskStat (L94-104)`, `src/monitoring/disk.go#ProbeAll (L166-179)`, `src/monitoring/network.go#NetworkCheck (L30-38)`, `src/monitoring/network.go#NetworkModule (L76-83)`, `src/monitoring/network.go#DefaultInterfaceProvider (L118-147)`, `src/monitoring/network.go#ProbeAll (L209-311)`, `src/monitoring/sockets.go#SocketCheck (L27-35)`, `src/monitoring/sockets.go#SocketsModule (L56-62)`, `src/monitoring/sockets.go#ProbeAll (L147-198)`, `src/monitoring/sysctl.go#SysctlCheck (L24-29)`, `src/monitoring/sysctl.go#SysctlModule (L44-50)`, `src/monitoring/sysctl.go#ProbeAll (L135-149)` |
| `CTN-026` | `src/monitoring/files.go#FileCheck (L37-45)`, `src/monitoring/files.go#FilesModule (L59-64)`, `src/monitoring/files.go#ProbeAll (L144-157)`, `src/monitoring/ntp.go#NTPCheck (L27-30)`, `src/monitoring/ntp.go#NTPModule (L59-65)`, `src/monitoring/ntp.go#DefaultNTPStatus (L99-119)`, `src/monitoring/ntp.go#ProbeAll (L185-282)` |
| `CTN-027` | `src/monitoring/certificates.go#CertificateCheck (L48-58)`, `src/monitoring/certificates.go#CertificatesModule (L75-83)`, `src/monitoring/certificates.go#ProbeAll (L190-207)`, `src/monitoring/certificates.go#probeTLS (L229-305)`, `src/monitoring/certificates.go#probePEMFile (L309-379)`, `src/monitoring/certificates.go#certErrorSample (L457-500)`, `src/monitoring/certificates.go#buildCertInfo (L504-522)`, `src/monitoring/monitoring.go#CertificateInfo (L171-183)` |
| `DES-003` | `src/cli/core.go#Run (L48-61)` |
| `DES-004` | `src/cli/core.go#Run (L48-61)` |
| `DES-005` | `src/cli/management.go#upgrade (L56-93)`, `src/cli/management.go#uninstall (L99-136)` |
| `DES-006` | `src/cli/version_check.go#checkVersions (L156-190)` |
| `DES-007` | `src/cli/version_check.go#checkVersions (L156-190)` |
| `DES-008` | `src/cli/version_check.go#notify (L33-36)` |
| `DES-010` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#sectionNames (L594-600)`, `src/cli/config.go#names (L604-610)` |
| `DES-012` | `src/cli/render.go#write (L53-65)`, `src/cli/render.go#render (L171-213)` |
| `DES-013` | `src/cli/management_test.go#TestDisplayWidthAndVersionTuples (L97-107)`, `src/cli/render.go#cli.table (L13-43)` |
| `DES-014` | `src/cli/config.go#persist (L932-962)`, `src/cli/management_test.go#TestAtomicFailure (L110-126)` |
| `DES-053` | `src/cli/render.go#cli.table (L13-43)` |
| `DES-054` | `src/cli/render.go#cli.table (L13-43)` |
| `DES-055` | `src/cli/render.go#cli.table (L13-43)` |
| `DES-056` | `src/cli/render.go#cli.table (L13-43)` |
| `DES-058` | `src/cli/config.go#resolve (L723-749)`, `src/cli/config.go#LoadServiceConfig (L820-928)` |
| `DES-072` | `src/cli/core.go#cli.Version (L23)` |
| `DES-101` | `src/cli/config.go#isDefault (L503-512)`, `src/cli/config.go#prune (L659-682)`, `src/cli/config.go#update (L996-1023)` |
| `DES-102` | `src/cli/render.go#cli.table (L13-43)` |
| `DES-105` | `src/service/config.go#Config (L22-35)`, `src/service/pidfile.go#PIDFile (L16-20)`, `src/service/supervisor.go#Options (L77-111)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#NewSupervisor (L243-410)`, `src/service/syslog.go#Logger (L17-23)` |
| `DES-106` | `src/service/supervisor.go#SystemMetrics (L571-573)`, `src/sysinfo/metrics.go#LoadAvg (L21-25)`, `src/sysinfo/metrics.go#CPUStats (L31-37)`, `src/sysinfo/metrics.go#MemoryStats (L43-53)`, `src/sysinfo/metrics.go#SystemMetrics (L59-66)`, `src/sysinfo/metrics.go#Collector (L79-84)`, `src/sysinfo/metrics.go#NewCollector (L92-97)`, `src/sysinfo/metrics.go#Collect (L104-135)` |
| `DES-107` | `src/web/rest_server.go#StatusProvider (L60-72)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `DES-108` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#asInt (L484-499)`, `src/cli/config.go#isDefault (L503-512)`, `src/cli/config.go#validateValue (L516-538)`, `src/cli/config.go#parseCLIValue (L542-560)`, `src/cli/config.go#validate (L630-655)`, `src/cli/config.go#prune (L659-682)`, `src/cli/config.go#effective (L686-719)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/cli/config.go#update (L996-1023)` |
| `DES-109` | `src/cli/render.go#printNode (L69-103)`, `src/cli/render.go#infoNode (L107-167)`, `src/cli/render.go#render (L171-213)` |
| `DES-110` | `src/service/pidfile.go#PIDFile (L16-20)`, `src/service/pidfile.go#AcquirePIDFile (L29-68)`, `src/service/pidfile.go#Path (L75-80)`, `src/service/pidfile.go#PID (L87-92)`, `src/service/pidfile.go#Release (L99-117)`, `src/service/supervisor.go#Run (L417-514)` |
| `DES-111` | `src/service/supervisor.go#Run (L417-514)`, `src/service/syslog.go#Logger (L17-23)`, `src/service/syslog.go#ParseFacility (L31-56)`, `src/service/syslog.go#NewLogger (L67-94)`, `src/service/syslog.go#UsingSyslog (L101-108)`, `src/service/syslog.go#Info (L116-118)`, `src/service/syslog.go#Warning (L126-128)`, `src/service/syslog.go#Error (L136-138)`, `src/service/syslog.go#Close (L145-157)`, `src/service/syslog.go#log (L161-183)`, `src/service/syslog.go#writeFallback (L187-191)`, `src/service/syslog.go#writeFallbackLocked (L195-200)` |
| `DES-112` | `src/service/supervisor.go#Options (L77-111)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#NewSupervisor (L243-410)`, `src/service/supervisor.go#Run (L417-514)`, `src/service/supervisor.go#Threads (L556-564)`, `src/service/supervisor.go#setWorkerState (L762-783)`, `src/web/rest_server.go#ThreadSnapshot (L24-34)` |
| `DES-113` | `src/web/rest_server.go#StatusProvider (L60-72)`, `src/web/rest_server.go#NewRESTHandler (L101-243)`, `src/web/rest_server.go#corsMiddleware (L283-299)` |
| `DES-114` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/sw.js#CACHE_NAME (L8)`, `src/web/http_server.go#HTTPConfig (L27-30)` |
| `DES-117` | `src/updater/updater.go#checkDirWritable (L675-687)` |
| `DES-119` | `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#ListenAddr (L147-149)`, `src/service/config.go#Validate (L156-244)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/service/supervisor.go#AppStatus (L521-549)`, `src/service/supervisor.go#ListenAddress (L666-670)`, `src/service/supervisor.go#HTTPAddress (L677-679)`, `src/service/supervisor.go#RESTAddress (L719-721)` |
| `DES-120` | `src/monitoring/monitoring.go#LogSink (L38-42)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#Module (L258-262)`, `src/monitoring/monitoring.go#Registry (L298-302)`, `src/monitoring/monitoring.go#NewRegistry (L309-313)`, `src/monitoring/monitoring.go#Register (L320-331)`, `src/monitoring/monitoring.go#Modules (L338-346)`, `src/monitoring/monitoring.go#RunnerOptions (L352-359)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#NewRunner (L386-420)`, `src/monitoring/monitoring.go#SetLogger (L446-450)`, `src/monitoring/monitoring.go#RunOnce (L603-618)`, `src/monitoring/monitoring.go#runModule (L622-662)`, `src/monitoring/systemctl.go#monitoring.CommandRunner (L26)`, `src/monitoring/systemctl.go#monitoring.DefaultCommandRunner (L36-50)`, `src/monitoring/systemctl.go#SystemctlModule (L56-58)`, `src/monitoring/systemctl.go#NewSystemctlModule (L66-71)`, `src/monitoring/systemctl.go#Name (L78-80)`, `src/monitoring/systemctl.go#Enabled (L88-90)`, `src/monitoring/systemctl.go#Probe (L98-163)` |
| `DES-121` | `src/monitoring/monitoring.go#DefaultConfig (L84-113)`, `src/monitoring/monitoring.go#normalized (L117-165)`, `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#cloneSample (L206-224)`, `src/monitoring/monitoring.go#ModuleStatus (L230-239)`, `src/monitoring/monitoring.go#Snapshot (L245-252)`, `src/monitoring/monitoring.go#RunnerOptions (L352-359)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#NewRunner (L386-420)`, `src/monitoring/monitoring.go#UpdateConfig (L457-485)`, `src/monitoring/monitoring.go#Run (L492-596)`, `src/monitoring/monitoring.go#RunOnce (L603-618)`, `src/monitoring/monitoring.go#runModule (L622-662)`, `src/monitoring/monitoring.go#publishSample (L717-731)`, `src/monitoring/monitoring.go#probeModuleIsolated (L839-881)`, `src/monitoring/monitoring.go#Snapshot (L888-948)`, `src/monitoring/monitoring.go#probeTimeoutForModule (L963-970)`, `src/monitoring/systemctl.go#SystemctlModule (L56-58)`, `src/monitoring/systemctl.go#Probe (L98-163)`, `src/monitoring/systemctl.go#collectFailedUnits (L167-196)`, `src/service/supervisor.go#MonitoringStatus (L580-582)` |
| `DES-122` | `src/alerting/engine.go#LogSink (L77-81)`, `src/alerting/engine.go#Config (L87-100)`, `src/alerting/engine.go#AlertKeySnapshot (L170-181)`, `src/alerting/engine.go#Event (L187-197)`, `src/alerting/engine.go#Snapshot (L203-221)`, `src/alerting/engine.go#EngineOptions (L227-236)`, `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#NewEngine (L291-344)`, `src/alerting/engine.go#SetLogger (L351-355)`, `src/alerting/engine.go#UpdateConfig (L362-389)`, `src/alerting/engine.go#Run (L634-648)`, `src/alerting/engine.go#ProcessSample (L834-922)`, `src/alerting/engine.go#Snapshot (L1180-1249)`, `src/alerting/engine.go#recordEventLocked (L1344-1351)`, `src/alerting/pushover.go#PushoverClient (L44-47)`, `src/alerting/webpush.go#WebPushStore (L127-133)`, `src/alerting/webpush.go#WebPushClient (L712-715)`, `src/service/supervisor.go#AlertingStatus (L589-591)` |
| `DES-123` | `src/alerting/engine.go#EngineOptions (L227-236)`, `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#NewEngine (L291-344)`, `src/alerting/engine.go#deliverNotification (L1020-1173)`, `src/alerting/pushover.go#PushoverMessage (L33-38)`, `src/alerting/pushover.go#PushoverClient (L44-47)`, `src/alerting/pushover.go#NewPushoverClient (L56-69)`, `src/alerting/pushover.go#Endpoint (L76-78)`, `src/alerting/pushover.go#RedactSecrets (L88-90)`, `src/alerting/pushover.go#RedactSecretList (L99-112)`, `src/alerting/pushover.go#Send (L143-205)` |
| `DES-124` | `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#Validate (L156-244)`, `src/service/supervisor.go#Options (L77-111)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#NewSupervisor (L243-410)`, `src/service/supervisor.go#Now (L654-659)` |
| `DES-125` | `src/alerting/engine.go#Run (L634-648)`, `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#RunnerOptions (L352-359)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#Run (L492-596)`, `src/monitoring/monitoring.go#RunOnce (L603-618)`, `src/monitoring/monitoring.go#runModule (L622-662)`, `src/monitoring/monitoring.go#publishSample (L717-731)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `DES-126` | `src/alerting/engine.go#Snapshot (L203-221)`, `src/alerting/engine.go#Snapshot (L1180-1249)`, `src/monitoring/monitoring.go#Snapshot (L245-252)`, `src/monitoring/monitoring.go#Snapshot (L888-948)`, `src/service/supervisor.go#MonitoringStatus (L580-582)`, `src/service/supervisor.go#AlertingStatus (L589-591)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/rest_server.go#StatusProvider (L60-72)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `DES-127` | `src/alerting/engine.go#EngineOptions (L227-236)`, `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#NewEngine (L291-344)`, `src/alerting/engine.go#UpdateConfig (L362-389)`, `src/alerting/engine.go#SubscribeWebPush (L430-455)`, `src/alerting/engine.go#UnsubscribeWebPush (L463-476)`, `src/alerting/webpush.go#WebPushKeys (L75-78)`, `src/alerting/webpush.go#WebPushSubscription (L84-89)`, `src/alerting/webpush.go#WebPushStore (L127-133)`, `src/alerting/webpush.go#NewWebPushStore (L141-186)`, `src/alerting/webpush.go#StatePath (L193-197)`, `src/alerting/webpush.go#PublicKey (L204-208)`, `src/alerting/webpush.go#SubscriberCount (L215-219)`, `src/alerting/webpush.go#Subscriptions (L226-232)`, `src/alerting/webpush.go#Secrets (L252-268)`, `src/alerting/webpush.go#ValidateWebPushSubscription (L308-329)`, `src/alerting/webpush.go#Subscribe (L356-387)`, `src/alerting/webpush.go#Unsubscribe (L395-401)`, `src/alerting/webpush.go#RemoveEndpoints (L437-475)`, `src/alerting/webpush.go#persistLocked (L479-527)`, `src/service/supervisor.go#SubscribeWebPush (L608-610)`, `src/service/supervisor.go#UnsubscribeWebPush (L618-620)` |
| `DES-128` | `src/alerting/engine.go#EngineOptions (L227-236)`, `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#NewEngine (L291-344)`, `src/alerting/engine.go#deliverNotification (L1020-1173)`, `src/alerting/webpush.go#alerting.ErrSubscriptionGone (L59)`, `src/alerting/webpush.go#WebPushPayload (L95-104)`, `src/alerting/webpush.go#keyPair (L273-300)`, `src/alerting/webpush.go#BuildVAPIDAuthHeader (L539-581)`, `src/alerting/webpush.go#EncryptWebPushPayload (L591-650)`, `src/alerting/webpush.go#deriveAES128GCMKeys (L654-666)`, `src/alerting/webpush.go#hkdfExtractSHA256 (L670-677)`, `src/alerting/webpush.go#hkdfExpandSHA256 (L681-693)`, `src/alerting/webpush.go#WebPushClient (L712-715)`, `src/alerting/webpush.go#NewWebPushClient (L723-732)`, `src/alerting/webpush.go#Send (L783-849)` |
| `DES-129` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#SendTestNotification (L523-626)`, `src/alerting/engine.go#deliverNotification (L1020-1173)`, `src/alerting/pushover.go#RedactSecretList (L99-112)` |
| `DES-130` | `src/web/assets/sw.js#CACHE_NAME (L8)`, `src/web/assets/sw.js#isBypassPath (L27-33)`, `src/web/assets/sw.js#isImmutableIconPath (L41-47)`, `src/web/assets/sw.js#isShellAssetPath (L55-63)` |
| `DES-132` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#setBar (L1019-1038)` |
| `DES-133` | `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#Validate (L156-244)`, `src/service/supervisor.go#Storage (L686-688)`, `src/storage/database.go#LogSink (L42-46)`, `src/storage/database.go#Config (L52-56)`, `src/storage/database.go#normalized (L73-86)`, `src/storage/database.go#Stats (L101-113)`, `src/storage/database.go#StoreOptions (L125-129)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#NewStore (L159-171)`, `src/storage/database.go#SetLogger (L178-182)`, `src/storage/database.go#getLogger (L186-190)`, `src/storage/database.go#Path (L197-201)`, `src/storage/database.go#saveInterval (L205-209)`, `src/storage/database.go#UpdateConfig (L614-628)`, `src/storage/database.go#Run (L635-663)`, `src/storage/database.go#Stats (L670-702)` |
| `DES-134` | `src/storage/database.go#Point (L92-95)`, `src/storage/database.go#StoreOptions (L125-129)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#NewStore (L159-171)`, `src/storage/database.go#Record (L218-231)`, `src/storage/database.go#RecordBatch (L239-261)`, `src/storage/database.go#recordLocked (L265-286)`, `src/storage/database.go#Query (L296-323)`, `src/storage/database.go#SeriesNames (L330-340)`, `src/storage/database.go#Purge (L348-356)`, `src/storage/database.go#purgeLocked (L360-384)`, `src/storage/database.go#normalizePoints (L388-414)` |
| `DES-135` | `src/storage/database.go#Stats (L101-113)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#Load (L421-487)`, `src/storage/database.go#Save (L494-497)`, `src/storage/database.go#SaveIfDirty (L504-506)`, `src/storage/database.go#save (L510-558)`, `src/storage/database.go#writeEnvelopeAtomic (L562-607)` |
| `DES-136` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/service/supervisor.go#Storage (L686-688)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#Run (L635-663)` |
| `DES-137` | `src/monitoring/monitoring.go#RunnerOptions (L352-359)`, `src/monitoring/monitoring.go#History (L430-439)`, `src/monitoring/resources.go#MetricPoint (L26-29)`, `src/monitoring/resources.go#HistoryStore (L35-38)`, `src/monitoring/resources.go#ResourceReading (L44-55)`, `src/monitoring/resources.go#ResourceSampler (L61)`, `src/monitoring/resources.go#ResourcesModuleOptions (L67-71)`, `src/monitoring/resources.go#ResourcesModule (L77-81)`, `src/monitoring/resources.go#NewResourcesModule (L89-99)`, `src/monitoring/resources.go#Name (L106-108)`, `src/monitoring/resources.go#Enabled (L116-118)`, `src/monitoring/resources.go#Probe (L139-229)` |
| `DES-138` | `src/monitoring/certificates.go#Interval (L140-145)`, `src/monitoring/disk.go#Interval (L131-136)`, `src/monitoring/dns.go#Interval (L106-111)`, `src/monitoring/files.go#Interval (L109-114)`, `src/monitoring/http_tls.go#Interval (L106-111)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#DefaultConfig (L84-113)`, `src/monitoring/monitoring.go#normalized (L117-165)`, `src/monitoring/monitoring.go#ModuleStatus (L230-239)`, `src/monitoring/monitoring.go#Snapshot (L245-252)`, `src/monitoring/monitoring.go#ScheduledModule (L268-270)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#NewRunner (L386-420)`, `src/monitoring/monitoring.go#UpdateConfig (L457-485)`, `src/monitoring/monitoring.go#Run (L492-596)`, `src/monitoring/monitoring.go#runModule (L622-662)`, `src/monitoring/monitoring.go#Snapshot (L888-948)`, `src/monitoring/monitoring.go#moduleInterval (L952-959)`, `src/monitoring/monitoring.go#probeTimeoutForModule (L963-970)`, `src/monitoring/monitoring.go#durationToSeconds (L974-980)`, `src/monitoring/network.go#Interval (L174-179)`, `src/monitoring/ntp.go#Interval (L146-151)`, `src/monitoring/resources.go#ResourcesModule (L77-81)`, `src/monitoring/resources.go#Interval (L126-131)`, `src/monitoring/sockets.go#Interval (L112-117)`, `src/monitoring/sysctl.go#Interval (L100-105)`, `src/monitoring/systemd_units.go#Interval (L89-94)` |
| `DES-139` | `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#RunOnce (L603-618)`, `src/monitoring/monitoring.go#runModule (L622-662)`, `src/monitoring/resources.go#HistoryStore (L35-38)`, `src/monitoring/resources.go#ResourceSampler (L61)`, `src/monitoring/resources.go#Probe (L139-229)`, `src/service/supervisor.go#Options (L77-111)`, `src/service/supervisor.go#RecordBatch (L119-124)`, `src/service/supervisor.go#Query (L128-141)`, `src/service/supervisor.go#newProcResourceSampler (L145-168)`, `src/service/supervisor.go#NewSupervisor (L243-410)`, `src/service/supervisor.go#MonitoringHistory (L707-712)` |
| `DES-140` | `src/service/supervisor.go#MonitoringHistory (L707-712)`, `src/web/history.go#web.historyWindowDurations (L25)`, `src/web/history.go#HistoryMetricStats (L38-43)`, `src/web/history.go#HistorySeriesSummary (L49-55)`, `src/web/history.go#HistoryBucket (L61-69)`, `src/web/history.go#HistorySummary (L75-79)`, `src/web/history.go#HistoryRawCounts (L85-89)`, `src/web/history.go#HistoryResponse (L95-106)`, `src/web/history.go#handleMonitoringHistory (L185-203)`, `src/web/history.go#parseHistoryQuery (L207-278)`, `src/web/history.go#parseHistoryTimestamp (L282-300)`, `src/web/history.go#BuildHistoryResponse (L315-428)`, `src/web/rest_server.go#StatusProvider (L60-72)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `DES-141` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#createSvgEl (L1044-1049)`, `src/web/assets/app.js#renderHistoryChart (L1339-1524)`, `src/web/assets/app.js#initHistoryControls (L1759-2002)` |
| `DES-142` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#initHistoryControls (L1759-2002)` |
| `DES-143` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#Run (L634-648)`, `src/alerting/engine.go#EnqueueLifecycle (L657-675)`, `src/alerting/engine.go#EnqueueLifecycleWait (L685-710)`, `src/alerting/engine.go#handleLifecycleRequest (L714-732)`, `src/alerting/engine.go#NotifyLifecycle (L741-808)`, `src/alerting/engine.go#deliverNotification (L1020-1173)`, `src/alerting/engine.go#formatLifecycleMessage (L1280-1294)`, `src/alerting/engine.go#isLifecycleEvent (L1298-1300)`, `src/alerting/engine.go#collectAlertingSecrets (L1316-1325)`, `src/alerting/webpush.go#Send (L783-849)` |
| `DES-144` | `src/service/supervisor.go#Run (L417-514)` |
| `DES-145` | `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#Validate (L156-244)`, `src/service/supervisor.go#Options (L77-111)`, `src/service/supervisor.go#AutoUpdater (L695-697)`, `src/updater/updater.go#updater.defaultGoFallbacks (L44)`, `src/updater/updater.go#LogSink (L54-58)`, `src/updater/updater.go#CommandRunner (L69)`, `src/updater/updater.go#Config (L75-78)`, `src/updater/updater.go#normalized (L94-103)`, `src/updater/updater.go#Options (L109-126)`, `src/updater/updater.go#Result (L132-141)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#New (L176-245)`, `src/updater/updater.go#EscapeModulePath (L253-264)`, `src/updater/updater.go#VersionTuple (L272-283)`, `src/updater/updater.go#CompareVersions (L292-312)`, `src/updater/updater.go#SetLogger (L328-332)`, `src/updater/updater.go#Config (L346-350)`, `src/updater/updater.go#UpdateConfig (L357-367)`, `src/updater/updater.go#effectiveInterval (L371-380)`, `src/updater/updater.go#LatestURL (L387-389)`, `src/updater/updater.go#FetchLatestVersion (L397-439)`, `src/updater/updater.go#ResolveGoBinary (L462-473)`, `src/updater/updater.go#CheckAndUpdate (L481-603)`, `src/updater/updater.go#verifyStagedBinary (L655-671)` |
| `DES-146` | `src/service/supervisor.go#Options (L77-111)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/service/supervisor.go#AutoUpdater (L695-697)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#UpdateConfig (L357-367)`, `src/updater/updater.go#Run (L611-651)` |
| `DES-147` | `src/updater/updater.go#CommandRunner (L69)`, `src/updater/updater.go#Options (L109-126)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#CheckAndUpdate (L481-603)`, `src/updater/updater.go#buildInstallEnv (L691-701)`, `src/updater/updater.go#defaultCommandRunner (L705-710)`, `src/updater/updater.go#replaceBinariesAtomic (L724-760)`, `src/updater/updater.go#stageTempBinary (L764-801)` |
| `DES-148` | `src/alerting/engine.go#EnqueueLifecycleWait (L685-710)`, `src/alerting/engine.go#NotifyLifecycle (L741-808)`, `src/alerting/engine.go#isLifecycleEvent (L1298-1300)`, `src/alerting/webpush.go#Send (L783-849)` |
| `DES-149` | `src/monitoring/certificates.go#CertificatesModule (L75-83)`, `src/monitoring/certificates.go#Probe (L179-182)`, `src/monitoring/certificates.go#ProbeAll (L190-207)`, `src/monitoring/disk.go#DiskModule (L57-63)`, `src/monitoring/disk.go#Probe (L155-158)`, `src/monitoring/disk.go#ProbeAll (L166-179)`, `src/monitoring/dns.go#DNSModule (L43-50)`, `src/monitoring/dns.go#Probe (L130-133)`, `src/monitoring/dns.go#ProbeAll (L141-154)`, `src/monitoring/files.go#FilesModule (L59-64)`, `src/monitoring/files.go#Probe (L133-136)`, `src/monitoring/files.go#ProbeAll (L144-157)`, `src/monitoring/http_tls.go#HTTPTLSModule (L47-54)`, `src/monitoring/http_tls.go#Probe (L130-133)`, `src/monitoring/http_tls.go#ProbeAll (L141-154)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#DefaultConfig (L84-113)`, `src/monitoring/monitoring.go#normalized (L117-165)`, `src/monitoring/monitoring.go#ModuleStatus (L230-239)`, `src/monitoring/monitoring.go#MultiProbeModule (L276-278)`, `src/monitoring/monitoring.go#UpdateConfig (L457-485)`, `src/monitoring/monitoring.go#runModule (L622-662)`, `src/monitoring/monitoring.go#runMultiModule (L666-713)`, `src/monitoring/monitoring.go#publishSample (L717-731)`, `src/monitoring/monitoring.go#probeMultiIsolated (L735-779)`, `src/monitoring/monitoring.go#aggregateSamples (L783-835)`, `src/monitoring/network.go#NetworkModule (L76-83)`, `src/monitoring/network.go#Probe (L198-201)`, `src/monitoring/network.go#ProbeAll (L209-311)`, `src/monitoring/ntp.go#NTPModule (L59-65)`, `src/monitoring/ntp.go#Probe (L174-177)`, `src/monitoring/ntp.go#ProbeAll (L185-282)`, `src/monitoring/sockets.go#SocketsModule (L56-62)`, `src/monitoring/sockets.go#Probe (L136-139)`, `src/monitoring/sockets.go#ProbeAll (L147-198)`, `src/monitoring/sysctl.go#SysctlModule (L44-50)`, `src/monitoring/sysctl.go#Probe (L124-127)`, `src/monitoring/sysctl.go#ProbeAll (L135-149)`, `src/monitoring/systemd_units.go#SystemdUnitsModule (L23-29)`, `src/monitoring/systemd_units.go#Probe (L115-118)`, `src/monitoring/systemd_units.go#ProbeAll (L126-141)` |
| `DES-150` | `src/monitoring/checks_config.go#SystemdUnitCheck (L31-36)`, `src/monitoring/checks_config.go#HTTPTLSCheck (L42-53)`, `src/monitoring/checks_config.go#DNSCheck (L59-67)`, `src/monitoring/checks_config.go#ChecksSpec (L73-84)`, `src/monitoring/checks_config.go#Clone (L91-166)`, `src/monitoring/checks_config.go#LoadChecksFile (L174-200)`, `src/monitoring/checks_config.go#ParseChecksJSON (L208-749)`, `src/monitoring/checks_config.go#ValidateAndNormalize (L238-270)`, `src/monitoring/checks_config.go#validateSystemdUnits (L274-300)`, `src/monitoring/checks_config.go#validateHTTPTLS (L304-374)`, `src/monitoring/checks_config.go#validateDNS (L378-428)`, `src/monitoring/checks_config.go#validateSockets (L432-468)`, `src/monitoring/checks_config.go#validateNetwork (L472-516)`, `src/monitoring/checks_config.go#validateSysctl (L520-562)`, `src/monitoring/checks_config.go#validateDisk (L566-592)`, `src/monitoring/checks_config.go#validateNTP (L596-607)`, `src/monitoring/checks_config.go#validateFiles (L611-653)`, `src/monitoring/checks_config.go#validateCertificates (L657-714)`, `src/monitoring/checks_config.go#validatePortString (L718-724)`, `src/monitoring/checks_config.go#normalizeHostPort (L728-749)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#ConfigurableModule (L283-285)` |
| `DES-151` | `src/monitoring/checks_config.go#SystemdUnitCheck (L31-36)`, `src/monitoring/systemd_units.go#SystemdUnitsModule (L23-29)`, `src/monitoring/systemd_units.go#SystemdUnitsModuleOptions (L34-38)`, `src/monitoring/systemd_units.go#NewSystemdUnitsModule (L46-62)`, `src/monitoring/systemd_units.go#Name (L69-71)`, `src/monitoring/systemd_units.go#Enabled (L79-81)`, `src/monitoring/systemd_units.go#UpdateChecks (L101-107)`, `src/monitoring/systemd_units.go#Probe (L115-118)`, `src/monitoring/systemd_units.go#ProbeAll (L126-141)`, `src/monitoring/systemd_units.go#probeOne (L145-234)` |
| `DES-152` | `src/monitoring/checks_config.go#HTTPTLSCheck (L42-53)`, `src/monitoring/http_tls.go#monitoring.HTTPDialFunc (L31)`, `src/monitoring/http_tls.go#HTTPTLSModuleOptions (L36-41)`, `src/monitoring/http_tls.go#HTTPTLSModule (L47-54)`, `src/monitoring/http_tls.go#NewHTTPTLSModule (L62-79)`, `src/monitoring/http_tls.go#Name (L86-88)`, `src/monitoring/http_tls.go#Enabled (L96-98)`, `src/monitoring/http_tls.go#UpdateChecks (L118-123)`, `src/monitoring/http_tls.go#Probe (L130-133)`, `src/monitoring/http_tls.go#ProbeAll (L141-154)`, `src/monitoring/http_tls.go#probeOne (L158-351)`, `src/monitoring/http_tls.go#readHTTP1Response (L355-411)`, `src/monitoring/http_tls.go#readChunkedBounded (L415-452)` |
| `DES-153` | `src/monitoring/checks_config.go#DNSCheck (L59-67)`, `src/monitoring/dns.go#monitoring.DNSLookupFunc (L22)`, `src/monitoring/dns.go#monitoring.DNSDialFunc (L27)`, `src/monitoring/dns.go#DNSModuleOptions (L32-37)`, `src/monitoring/dns.go#DNSModule (L43-50)`, `src/monitoring/dns.go#NewDNSModule (L58-79)`, `src/monitoring/dns.go#Name (L86-88)`, `src/monitoring/dns.go#Enabled (L96-98)`, `src/monitoring/dns.go#UpdateChecks (L118-123)`, `src/monitoring/dns.go#Probe (L130-133)`, `src/monitoring/dns.go#ProbeAll (L141-154)`, `src/monitoring/dns.go#probeOne (L158-275)` |
| `DES-154` | `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `DES-155` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)` |
| `DES-156` | `src/monitoring/checks_config.go#validateSockets (L432-468)`, `src/monitoring/sockets.go#SocketCheck (L27-35)`, `src/monitoring/sockets.go#SocketsModuleOptions (L40-44)`, `src/monitoring/sockets.go#SocketsModule (L56-62)`, `src/monitoring/sockets.go#NewSocketsModule (L70-85)`, `src/monitoring/sockets.go#Name (L92-94)`, `src/monitoring/sockets.go#Enabled (L102-104)`, `src/monitoring/sockets.go#UpdateChecks (L124-129)`, `src/monitoring/sockets.go#Probe (L136-139)`, `src/monitoring/sockets.go#ProbeAll (L147-198)`, `src/monitoring/sockets.go#evaluateSocketCheck (L202-317)`, `src/monitoring/sockets.go#readProcListeners (L321-361)`, `src/monitoring/sockets.go#parseProcNetTable (L365-397)`, `src/monitoring/sockets.go#parseProcHexAddr (L401-438)` |
| `DES-157` | `src/monitoring/checks_config.go#validateNetwork (L472-516)`, `src/monitoring/network.go#NetworkCheck (L30-38)`, `src/monitoring/network.go#InterfaceInfo (L43-47)`, `src/monitoring/network.go#InterfaceProvider (L52)`, `src/monitoring/network.go#NetworkModuleOptions (L57-62)`, `src/monitoring/network.go#NetworkModule (L76-83)`, `src/monitoring/network.go#NewNetworkModule (L91-111)`, `src/monitoring/network.go#DefaultInterfaceProvider (L118-147)`, `src/monitoring/network.go#Name (L154-156)`, `src/monitoring/network.go#Enabled (L164-166)`, `src/monitoring/network.go#UpdateChecks (L186-191)`, `src/monitoring/network.go#Probe (L198-201)`, `src/monitoring/network.go#ProbeAll (L209-311)`, `src/monitoring/network.go#evaluateInterfaceCheck (L315-368)`, `src/monitoring/network.go#evaluateRouteCheck (L372-438)`, `src/monitoring/network.go#readProcRoutes (L442-483)`, `src/monitoring/network.go#parseProcRouteIPv4 (L487-496)` |
| `DES-158` | `src/monitoring/checks_config.go#validateSysctl (L520-562)`, `src/monitoring/sysctl.go#SysctlCheck (L24-29)`, `src/monitoring/sysctl.go#SysctlModuleOptions (L34-38)`, `src/monitoring/sysctl.go#SysctlModule (L44-50)`, `src/monitoring/sysctl.go#NewSysctlModule (L58-73)`, `src/monitoring/sysctl.go#Name (L80-82)`, `src/monitoring/sysctl.go#Enabled (L90-92)`, `src/monitoring/sysctl.go#UpdateChecks (L112-117)`, `src/monitoring/sysctl.go#Probe (L124-127)`, `src/monitoring/sysctl.go#ProbeAll (L135-149)`, `src/monitoring/sysctl.go#probeOne (L153-256)`, `src/monitoring/sysctl.go#resolveSysctlPaths (L265-302)` |
| `DES-159` | `src/monitoring/checks_config.go#validateDisk (L566-592)`, `src/monitoring/disk.go#DiskCheck (L23-29)`, `src/monitoring/disk.go#DiskUsage (L34-37)`, `src/monitoring/disk.go#DiskStatFunc (L42)`, `src/monitoring/disk.go#DiskModuleOptions (L47-51)`, `src/monitoring/disk.go#DiskModule (L57-63)`, `src/monitoring/disk.go#NewDiskModule (L71-86)`, `src/monitoring/disk.go#DefaultDiskStat (L94-104)`, `src/monitoring/disk.go#Name (L111-113)`, `src/monitoring/disk.go#Enabled (L121-123)`, `src/monitoring/disk.go#UpdateChecks (L143-148)`, `src/monitoring/disk.go#Probe (L155-158)`, `src/monitoring/disk.go#ProbeAll (L166-179)`, `src/monitoring/disk.go#probeOne (L183-267)` |
| `DES-160` | `src/monitoring/disk.go#UpdateChecks (L143-148)`, `src/monitoring/network.go#UpdateChecks (L186-191)`, `src/monitoring/sockets.go#UpdateChecks (L124-129)`, `src/monitoring/sysctl.go#UpdateChecks (L112-117)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `DES-161` | `src/monitoring/checks_config.go#validateNTP (L596-607)`, `src/monitoring/ntp.go#NTPCheck (L27-30)`, `src/monitoring/ntp.go#NTPClockStatus (L35-39)`, `src/monitoring/ntp.go#NTPStatusFunc (L44)`, `src/monitoring/ntp.go#NTPModuleOptions (L49-53)`, `src/monitoring/ntp.go#NTPModule (L59-65)`, `src/monitoring/ntp.go#NewNTPModule (L73-92)`, `src/monitoring/ntp.go#DefaultNTPStatus (L99-119)`, `src/monitoring/ntp.go#Name (L126-128)`, `src/monitoring/ntp.go#Enabled (L136-138)`, `src/monitoring/ntp.go#UpdateChecks (L158-167)`, `src/monitoring/ntp.go#Probe (L174-177)`, `src/monitoring/ntp.go#ProbeAll (L185-282)` |
| `DES-162` | `src/monitoring/checks_config.go#validateFiles (L611-653)`, `src/monitoring/files.go#JSONFieldAssertion (L26-31)`, `src/monitoring/files.go#FileCheck (L37-45)`, `src/monitoring/files.go#FilesModuleOptions (L50-53)`, `src/monitoring/files.go#FilesModule (L59-64)`, `src/monitoring/files.go#NewFilesModule (L72-82)`, `src/monitoring/files.go#Name (L89-91)`, `src/monitoring/files.go#Enabled (L99-101)`, `src/monitoring/files.go#UpdateChecks (L121-126)`, `src/monitoring/files.go#Probe (L133-136)`, `src/monitoring/files.go#ProbeAll (L144-157)`, `src/monitoring/files.go#probeOne (L161-296)`, `src/monitoring/files.go#probeJSONStatus (L300-423)`, `src/monitoring/files.go#lookupDotField (L427-442)`, `src/monitoring/files.go#parseJSONTimestamp (L446-465)`, `src/monitoring/files.go#jsonScalarEqual (L469-476)` |
| `DES-163` | `src/monitoring/files.go#UpdateChecks (L121-126)`, `src/monitoring/ntp.go#UpdateChecks (L158-167)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `DES-164` | `src/monitoring/certificates.go#monitoring.CertDialFunc (L42)`, `src/monitoring/certificates.go#CertificateCheck (L48-58)`, `src/monitoring/certificates.go#CertificatesModuleOptions (L63-69)`, `src/monitoring/certificates.go#CertificatesModule (L75-83)`, `src/monitoring/certificates.go#NewCertificatesModule (L91-113)`, `src/monitoring/certificates.go#Name (L120-122)`, `src/monitoring/certificates.go#Enabled (L130-132)`, `src/monitoring/certificates.go#Interval (L140-145)`, `src/monitoring/certificates.go#UpdateChecks (L152-157)`, `src/monitoring/certificates.go#UpdateConfig (L164-172)`, `src/monitoring/certificates.go#Probe (L179-182)`, `src/monitoring/certificates.go#ProbeAll (L190-207)`, `src/monitoring/certificates.go#probeOne (L211-225)`, `src/monitoring/certificates.go#probeTLS (L229-305)`, `src/monitoring/certificates.go#probePEMFile (L309-379)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#ConfigAwareModule (L290-292)` |
| `DES-165` | `src/monitoring/certificates.go#CertificatesModule (L75-83)`, `src/monitoring/certificates.go#ProbeAll (L190-207)`, `src/monitoring/certificates.go#probeTLS (L229-305)`, `src/monitoring/certificates.go#probePEMFile (L309-379)`, `src/monitoring/certificates.go#classifyCertificate (L383-453)`, `src/monitoring/certificates.go#certErrorSample (L457-500)`, `src/monitoring/certificates.go#buildCertInfo (L504-522)`, `src/monitoring/monitoring.go#CertificateInfo (L171-183)`, `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#cloneSample (L206-224)` |
| `DES-166` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/monitoring/certificates.go#CertificateCheck (L48-58)`, `src/monitoring/certificates.go#UpdateChecks (L152-157)`, `src/monitoring/certificates.go#UpdateConfig (L164-172)`, `src/monitoring/checks_config.go#validateCertificates (L657-714)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#DefaultConfig (L84-113)`, `src/monitoring/monitoring.go#normalized (L117-165)`, `src/monitoring/monitoring.go#ConfigAwareModule (L290-292)`, `src/service/config.go#Validate (L156-244)`, `src/service/supervisor.go#Options (L77-111)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `DES-167` | `src/alerting/engine.go#ProcessSample (L834-922)`, `src/alerting/engine.go#isExpiredCertificateSample (L1368-1379)` |
| `DES-168` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#renderCertificates (L746-839)` |
| `DES-169` | `src/alerting/engine.go#SendTestNotification (L523-626)`, `src/alerting/webpush.go#Send (L783-849)`, `src/service/supervisor.go#SendTestNotification (L628-630)`, `src/web/rest_server.go#testNotificationSender (L80-82)` |
| `PRJ-003` | `src/cli/core.go#Run (L48-61)` |
| `PRJ-004` | `src/cli/core.go#Run (L48-61)` |
| `PRJ-005` | `src/cli/core.go#Run (L48-61)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `PRJ-006` | `src/cli/core.go#Run (L48-61)` |
| `PRJ-010` | `src/cli/core.go#Run (L48-61)`, `src/cli/core.go#serve (L108-128)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)` |
| `PRJ-012` | `src/service/supervisor.go#AppStatus (L521-549)`, `src/service/supervisor.go#Threads (L556-564)`, `src/service/supervisor.go#SystemMetrics (L571-573)`, `src/sysinfo/metrics.go#SystemMetrics (L59-66)`, `src/sysinfo/metrics.go#Collect (L104-135)`, `src/web/rest_server.go#ThreadSnapshot (L24-34)`, `src/web/rest_server.go#AppStatusSnapshot (L40-54)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `PRJ-013` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/sw.js#CACHE_NAME (L8)` |
| `PRJ-014` | `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#Module (L258-262)`, `src/monitoring/monitoring.go#Registry (L298-302)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#Run (L492-596)`, `src/monitoring/systemctl.go#SystemctlModule (L56-58)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#MonitoringStatus (L580-582)` |
| `PRJ-015` | `src/alerting/engine.go#Config (L87-100)`, `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#Run (L634-648)`, `src/alerting/engine.go#ProcessSample (L834-922)`, `src/alerting/pushover.go#PushoverClient (L44-47)`, `src/alerting/pushover.go#Send (L143-205)`, `src/alerting/webpush.go#WebPushClient (L712-715)`, `src/alerting/webpush.go#Send (L783-849)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#AlertingStatus (L589-591)` |
| `PRJ-016` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/service/supervisor.go#Storage (L686-688)`, `src/storage/database.go#Config (L52-56)`, `src/storage/database.go#DefaultConfig (L63-69)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#NewStore (L159-171)`, `src/storage/database.go#Load (L421-487)`, `src/storage/database.go#Save (L494-497)`, `src/storage/database.go#SaveIfDirty (L504-506)`, `src/storage/database.go#Run (L635-663)` |
| `PRJ-017` | `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#History (L430-439)`, `src/monitoring/monitoring.go#Run (L492-596)`, `src/monitoring/resources.go#ResourcesModule (L77-81)`, `src/monitoring/resources.go#NewResourcesModule (L89-99)`, `src/monitoring/resources.go#Probe (L139-229)`, `src/service/supervisor.go#NewSupervisor (L243-410)`, `src/service/supervisor.go#MonitoringHistory (L707-712)` |
| `PRJ-018` | `src/service/supervisor.go#MonitoringHistory (L707-712)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#renderHistoryChart (L1339-1524)`, `src/web/assets/app.js#fetchHistory (L1530-1552)`, `src/web/history.go#web.historyWindowDurations (L25)`, `src/web/history.go#HistoryResponse (L95-106)`, `src/web/history.go#handleMonitoringHistory (L185-203)`, `src/web/history.go#BuildHistoryResponse (L315-428)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `PRJ-019` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#Run (L634-648)`, `src/alerting/engine.go#EnqueueLifecycle (L657-675)`, `src/alerting/engine.go#EnqueueLifecycleWait (L685-710)`, `src/alerting/engine.go#NotifyLifecycle (L741-808)`, `src/alerting/webpush.go#Send (L783-849)`, `src/service/supervisor.go#Run (L417-514)` |
| `PRJ-020` | `src/alerting/engine.go#NotifyLifecycle (L741-808)`, `src/alerting/webpush.go#Send (L783-849)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/service/supervisor.go#AutoUpdater (L695-697)`, `src/updater/updater.go#updater.defaultGoFallbacks (L44)`, `src/updater/updater.go#Config (L75-78)`, `src/updater/updater.go#DefaultConfig (L85-90)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#CheckAndUpdate (L481-603)`, `src/updater/updater.go#Run (L611-651)` |
| `PRJ-021` | `src/monitoring/checks_config.go#SystemdUnitCheck (L31-36)`, `src/monitoring/checks_config.go#HTTPTLSCheck (L42-53)`, `src/monitoring/checks_config.go#DNSCheck (L59-67)`, `src/monitoring/checks_config.go#ChecksSpec (L73-84)`, `src/monitoring/checks_config.go#LoadChecksFile (L174-200)`, `src/monitoring/dns.go#DNSModule (L43-50)`, `src/monitoring/dns.go#NewDNSModule (L58-79)`, `src/monitoring/dns.go#ProbeAll (L141-154)`, `src/monitoring/http_tls.go#HTTPTLSModule (L47-54)`, `src/monitoring/http_tls.go#NewHTTPTLSModule (L62-79)`, `src/monitoring/http_tls.go#ProbeAll (L141-154)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#MultiProbeModule (L276-278)`, `src/monitoring/systemd_units.go#SystemdUnitsModule (L23-29)`, `src/monitoring/systemd_units.go#NewSystemdUnitsModule (L46-62)`, `src/monitoring/systemd_units.go#ProbeAll (L126-141)`, `src/service/supervisor.go#NewSupervisor (L243-410)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)` |
| `PRJ-022` | `src/monitoring/disk.go#DiskCheck (L23-29)`, `src/monitoring/disk.go#DiskModule (L57-63)`, `src/monitoring/disk.go#NewDiskModule (L71-86)`, `src/monitoring/disk.go#ProbeAll (L166-179)`, `src/monitoring/network.go#NetworkCheck (L30-38)`, `src/monitoring/network.go#NetworkModule (L76-83)`, `src/monitoring/network.go#NewNetworkModule (L91-111)`, `src/monitoring/network.go#ProbeAll (L209-311)`, `src/monitoring/sockets.go#SocketCheck (L27-35)`, `src/monitoring/sockets.go#SocketsModule (L56-62)`, `src/monitoring/sockets.go#NewSocketsModule (L70-85)`, `src/monitoring/sockets.go#ProbeAll (L147-198)`, `src/monitoring/sysctl.go#SysctlCheck (L24-29)`, `src/monitoring/sysctl.go#SysctlModule (L44-50)`, `src/monitoring/sysctl.go#NewSysctlModule (L58-73)`, `src/monitoring/sysctl.go#ProbeAll (L135-149)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `PRJ-023` | `src/monitoring/files.go#JSONFieldAssertion (L26-31)`, `src/monitoring/files.go#FileCheck (L37-45)`, `src/monitoring/files.go#FilesModule (L59-64)`, `src/monitoring/files.go#NewFilesModule (L72-82)`, `src/monitoring/files.go#ProbeAll (L144-157)`, `src/monitoring/ntp.go#NTPCheck (L27-30)`, `src/monitoring/ntp.go#NTPModule (L59-65)`, `src/monitoring/ntp.go#NewNTPModule (L73-92)`, `src/monitoring/ntp.go#ProbeAll (L185-282)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `PRJ-024` | `src/alerting/engine.go#ProcessSample (L834-922)`, `src/monitoring/certificates.go#CertificateCheck (L48-58)`, `src/monitoring/certificates.go#CertificatesModule (L75-83)`, `src/monitoring/certificates.go#NewCertificatesModule (L91-113)`, `src/monitoring/certificates.go#ProbeAll (L190-207)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#CertificateInfo (L171-183)`, `src/monitoring/monitoring.go#Sample (L189-202)`, `src/service/supervisor.go#NewSupervisor (L243-410)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#renderCertificates (L746-839)` |
| `REQ-001` | `src/cli/core.go#dispatch (L65-104)`, `src/cli/management.go#cli.help (L15)` |
| `REQ-002` | `src/cli/core.go#cli.Version (L23)`, `src/cli/core.go#dispatch (L65-104)`, `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-003` | `src/cli/management.go#upgrade (L56-93)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-004` | `src/cli/management.go#cli.manual (L43-49)`, `src/cli/management.go#upgrade (L56-93)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-005` | `src/cli/management.go#uninstall (L99-136)` |
| `REQ-006` | `src/cli/management.go#cli.manual (L43-49)`, `src/cli/management.go#uninstall (L99-136)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-007` | `src/cli/core.go#dispatch (L65-104)`, `src/cli/core.go#serve (L108-128)`, `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-008` | `src/cli/version_check.go#idle (L129-137)` |
| `REQ-009` | `src/cli/version_check.go#proxyURL (L41-51)`, `src/cli/version_check.go#fetch (L62-90)` |
| `REQ-010` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-011` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-012` | `src/cli/core.go#cli.Version (L23)`, `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-013` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-014` | `src/cli/version_check.go#networkError (L94-100)`, `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-015` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-016` | `src/cli/config.go#compact (L564-571)`, `src/cli/config.go#effective (L686-719)`, `src/cli/config.go#configure (L1027-1085)` |
| `REQ-017` | `src/cli/config.go#parseCLIValue (L542-560)`, `src/cli/config.go#persist (L932-962)`, `src/cli/config.go#configure (L1027-1085)`, `src/cli/management_test.go#TestAtomicFailure (L110-126)` |
| `REQ-018` | `src/cli/config.go#persist (L932-962)`, `src/cli/config.go#configure (L1027-1085)`, `src/cli/management_test.go#TestAtomicFailure (L110-126)` |
| `REQ-019` | `src/cli/config.go#configure (L1027-1085)`, `src/cli/render.go#printNode (L69-103)`, `src/cli/render.go#render (L171-213)` |
| `REQ-020` | `src/cli/config.go#configure (L1027-1085)`, `src/cli/render.go#infoNode (L107-167)`, `src/cli/render.go#render (L171-213)` |
| `REQ-021` | `src/cli/config.go#configure (L1027-1085)` |
| `REQ-022` | `src/cli/config.go#resolve (L723-749)` |
| `REQ-023` | `src/cli/config.go#jsonType (L575-590)`, `src/cli/config.go#validSurrogates (L755-775)`, `src/cli/config.go#load (L779-795)`, `src/cli/config.go#usage (L978-992)`, `src/cli/config.go#configure (L1027-1085)`, `src/cli/core.go#fail (L132-135)` |
| `REQ-026` | `src/cli/version_check.go#cli.colors (L23)`, `src/cli/version_check.go#notify (L33-36)` |
| `REQ-027` | `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-028` | `src/cli/version_check.go#fetch (L62-90)` |
| `REQ-029` | `src/cli/version_check.go#fetch (L62-90)`, `src/cli/version_check.go#trimVersion (L104-109)` |
| `REQ-030` | `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-031` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-032` | `src/cli/management.go#upgrade (L56-93)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-033` | `src/cli/management.go#cli.manual (L43-49)`, `src/cli/management.go#upgrade (L56-93)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-034` | `src/cli/core.go#dispatch (L65-104)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-035` | `src/cli/management.go#upgrade (L56-93)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-036` | `src/cli/management.go#upgrade (L56-93)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-037` | `src/cli/management.go#upgrade (L56-93)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-038` | `src/cli/core.go#dispatch (L65-104)` |
| `REQ-039` | `src/cli/management.go#cli.help (L15)` |
| `REQ-040` | `src/cli/version_check.go#cli.colors (L23)` |
| `REQ-041` | `src/cli/version_check.go#cli.colors (L23)` |
| `REQ-042` | `src/cli/config.go#schema (L51)` |
| `REQ-043` | `src/cli/config.go#checkDisabled (L799-810)`, `src/cli/core.go#dispatch (L65-104)` |
| `REQ-044` | `src/cli/config.go#checkDisabled (L799-810)` |
| `REQ-045` | `src/cli/core.go#dispatch (L65-104)`, `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-046` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-047` | `src/cli/management_test.go#TestDisplayWidthAndVersionTuples (L97-107)`, `src/cli/version_check.go#versionTuple (L113-125)`, `src/updater/updater.go#VersionTuple (L272-283)`, `src/updater/updater.go#CompareVersions (L292-312)` |
| `REQ-048` | `src/cli/core.go#Run (L48-61)` |
| `REQ-049` | `src/cli/config.go#isDefault (L503-512)`, `src/cli/config.go#prune (L659-682)` |
| `REQ-050` | `src/cli/config.go#isDefault (L503-512)`, `src/cli/config.go#prune (L659-682)` |
| `REQ-051` | `src/cli/config.go#prune (L659-682)` |
| `REQ-052` | `src/cli/config.go#bootstrap (L966-974)` |
| `REQ-053` | `src/cli/config.go#validateValue (L516-538)`, `src/cli/config.go#unknown (L614-626)`, `src/cli/config.go#validate (L630-655)`, `src/cli/config.go#effective (L686-719)`, `src/cli/config.go#LoadServiceConfig (L820-928)` |
| `REQ-054` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#validateValue (L516-538)`, `src/cli/config.go#parseCLIValue (L542-560)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#Validate (L156-244)` |
| `REQ-055` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#validateValue (L516-538)`, `src/cli/config.go#parseCLIValue (L542-560)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#Validate (L156-244)`, `src/service/syslog.go#ParseFacility (L31-56)`, `src/service/syslog.go#NewLogger (L67-94)` |
| `REQ-056` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#validateValue (L516-538)`, `src/cli/config.go#parseCLIValue (L542-560)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#ListenAddr (L147-149)`, `src/service/config.go#Validate (L156-244)`, `src/service/supervisor.go#ListenAddress (L666-670)` |
| `REQ-057` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#validateValue (L516-538)`, `src/cli/config.go#parseCLIValue (L542-560)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#Validate (L156-244)` |
| `REQ-058` | `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#ResolvePIDFile (L117-125)` |
| `REQ-059` | `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#ResolveCORSOrigin (L135-140)`, `src/service/supervisor.go#CORSOrigin (L637-647)`, `src/web/rest_server.go#corsMiddleware (L283-299)` |
| `REQ-060` | `src/cli/core.go#Run (L48-61)`, `src/cli/core.go#dispatch (L65-104)`, `src/cli/core.go#serve (L108-128)`, `src/service/supervisor.go#Options (L77-111)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#NewSupervisor (L243-410)`, `src/service/supervisor.go#Run (L417-514)` |
| `REQ-061` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#NewSupervisor (L243-410)`, `src/service/supervisor.go#Run (L417-514)`, `src/service/supervisor.go#Threads (L556-564)`, `src/service/supervisor.go#setWorkerState (L762-783)`, `src/web/rest_server.go#ThreadSnapshot (L24-34)` |
| `REQ-062` | `src/service/pidfile.go#PIDFile (L16-20)`, `src/service/pidfile.go#AcquirePIDFile (L29-68)`, `src/service/supervisor.go#Run (L417-514)` |
| `REQ-063` | `src/service/supervisor.go#Run (L417-514)`, `src/service/supervisor.go#setWorkerState (L762-783)`, `src/service/syslog.go#Logger (L17-23)`, `src/service/syslog.go#NewLogger (L67-94)`, `src/service/syslog.go#Info (L116-118)`, `src/service/syslog.go#Warning (L126-128)`, `src/service/syslog.go#Error (L136-138)`, `src/service/syslog.go#log (L161-183)` |
| `REQ-064` | `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/cli/core.go#serve (L108-128)`, `src/service/supervisor.go#service.ConfigLoader (L71)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)` |
| `REQ-065` | `src/service/supervisor.go#service.ConfigLoader (L71)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)` |
| `REQ-066` | `src/service/pidfile.go#Release (L99-117)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/service/syslog.go#Close (L145-157)` |
| `REQ-067` | `src/service/pidfile.go#Release (L99-117)`, `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/service/syslog.go#Close (L145-157)` |
| `REQ-068` | `src/service/supervisor.go#ListenAddress (L666-670)`, `src/service/supervisor.go#HTTPAddress (L677-679)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/http_server.go#HTTPConfig (L27-30)` |
| `REQ-069` | `src/service/supervisor.go#AppStatus (L521-549)`, `src/service/supervisor.go#Threads (L556-564)`, `src/service/supervisor.go#CORSOrigin (L637-647)`, `src/service/supervisor.go#Now (L654-659)`, `src/service/supervisor.go#ListenAddress (L666-670)`, `src/service/supervisor.go#RESTAddress (L719-721)`, `src/web/rest_server.go#ThreadSnapshot (L24-34)`, `src/web/rest_server.go#AppStatusSnapshot (L40-54)`, `src/web/rest_server.go#StatusProvider (L60-72)`, `src/web/rest_server.go#NewRESTHandler (L101-243)`, `src/web/rest_server.go#corsMiddleware (L283-299)` |
| `REQ-070` | `src/service/supervisor.go#SystemMetrics (L571-573)`, `src/sysinfo/metrics.go#LoadAvg (L21-25)`, `src/sysinfo/metrics.go#CPUStats (L31-37)`, `src/sysinfo/metrics.go#MemoryStats (L43-53)`, `src/sysinfo/metrics.go#SystemMetrics (L59-66)`, `src/sysinfo/metrics.go#Collector (L79-84)`, `src/sysinfo/metrics.go#NewCollector (L92-97)`, `src/sysinfo/metrics.go#Collect (L104-135)`, `src/sysinfo/metrics.go#computeCPU (L139-176)`, `src/sysinfo/metrics.go#readLoadAvg (L180-202)`, `src/sysinfo/metrics.go#readCPUSample (L206-244)`, `src/sysinfo/metrics.go#readMemInfo (L248-318)`, `src/sysinfo/metrics.go#readUptime (L322-336)` |
| `REQ-071` | `src/service/supervisor.go#AppStatus (L521-549)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#setBar (L1019-1038)`, `src/web/rest_server.go#AppStatusSnapshot (L40-54)` |
| `REQ-074` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#DefaultConfig (L84-113)`, `src/monitoring/monitoring.go#normalized (L117-165)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#UpdateConfig (L457-485)`, `src/monitoring/monitoring.go#Run (L492-596)`, `src/monitoring/systemctl.go#Enabled (L88-90)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#Validate (L156-244)` |
| `REQ-075` | `src/alerting/engine.go#Config (L87-100)`, `src/alerting/engine.go#DefaultConfig (L107-122)`, `src/alerting/engine.go#normalized (L135-164)`, `src/alerting/engine.go#UpdateConfig (L362-389)`, `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#Validate (L156-244)` |
| `REQ-076` | `src/alerting/engine.go#Config (L87-100)`, `src/alerting/engine.go#DefaultConfig (L107-122)`, `src/alerting/engine.go#normalized (L135-164)`, `src/alerting/engine.go#UpdateConfig (L362-389)`, `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#Validate (L156-244)` |
| `REQ-077` | `src/alerting/engine.go#Config (L87-100)`, `src/alerting/engine.go#DefaultConfig (L107-122)`, `src/alerting/engine.go#normalized (L135-164)`, `src/alerting/engine.go#UpdateConfig (L362-389)`, `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#Validate (L156-244)` |
| `REQ-078` | `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#RunOnce (L603-618)`, `src/monitoring/systemctl.go#monitoring.CommandRunner (L26)`, `src/monitoring/systemctl.go#monitoring.DefaultCommandRunner (L36-50)`, `src/monitoring/systemctl.go#SystemctlModule (L56-58)`, `src/monitoring/systemctl.go#NewSystemctlModule (L66-71)`, `src/monitoring/systemctl.go#Probe (L98-163)`, `src/monitoring/systemctl.go#normalizeSystemctlState (L200-211)` |
| `REQ-079` | `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#RunOnce (L603-618)`, `src/monitoring/monitoring.go#probeModuleIsolated (L839-881)`, `src/monitoring/systemctl.go#monitoring.CommandRunner (L26)`, `src/monitoring/systemctl.go#monitoring.DefaultCommandRunner (L36-50)`, `src/monitoring/systemctl.go#SystemctlModule (L56-58)`, `src/monitoring/systemctl.go#Probe (L98-163)`, `src/monitoring/systemctl.go#formatProbeError (L215-230)` |
| `REQ-080` | `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#RunOnce (L603-618)`, `src/monitoring/systemctl.go#monitoring.CommandRunner (L26)`, `src/monitoring/systemctl.go#SystemctlModule (L56-58)`, `src/monitoring/systemctl.go#Probe (L98-163)`, `src/monitoring/systemctl.go#collectFailedUnits (L167-196)` |
| `REQ-081` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#Run (L634-648)`, `src/alerting/engine.go#ProcessSample (L834-922)` |
| `REQ-082` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#ProcessSample (L834-922)` |
| `REQ-083` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#ProcessSample (L834-922)`, `src/alerting/engine.go#planNotificationLocked (L926-1016)` |
| `REQ-084` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#ProcessSample (L834-922)`, `src/alerting/engine.go#planNotificationLocked (L926-1016)`, `src/alerting/engine.go#deliverNotification (L1020-1173)`, `src/alerting/engine.go#pruneSentLocked (L1355-1364)` |
| `REQ-085` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#SendTestNotification (L523-626)`, `src/alerting/engine.go#Run (L634-648)`, `src/alerting/engine.go#ProcessSample (L834-922)`, `src/alerting/engine.go#deliverNotification (L1020-1173)`, `src/alerting/engine.go#formatMessage (L1253-1276)`, `src/alerting/pushover.go#PushoverMessage (L33-38)`, `src/alerting/pushover.go#PushoverClient (L44-47)`, `src/alerting/pushover.go#NewPushoverClient (L56-69)`, `src/alerting/pushover.go#Send (L143-205)`, `src/alerting/webpush.go#WebPushClient (L712-715)`, `src/alerting/webpush.go#Send (L783-849)` |
| `REQ-086` | `src/alerting/engine.go#PushoverConfigured (L129-131)`, `src/alerting/engine.go#Event (L187-197)`, `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#ProcessSample (L834-922)`, `src/alerting/engine.go#planNotificationLocked (L926-1016)`, `src/alerting/engine.go#deliverNotification (L1020-1173)`, `src/alerting/pushover.go#PushoverClient (L44-47)`, `src/alerting/pushover.go#RedactSecrets (L88-90)`, `src/alerting/pushover.go#RedactSecretList (L99-112)`, `src/alerting/pushover.go#Send (L143-205)` |
| `REQ-087` | `src/alerting/engine.go#Config (L87-100)`, `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#SetLogger (L351-355)`, `src/alerting/engine.go#UpdateConfig (L362-389)`, `src/alerting/engine.go#Run (L634-648)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#SetLogger (L446-450)`, `src/monitoring/monitoring.go#UpdateConfig (L457-485)`, `src/monitoring/monitoring.go#Run (L492-596)`, `src/service/supervisor.go#Supervisor (L205-235)` |
| `REQ-088` | `src/alerting/engine.go#PushoverConfigured (L129-131)`, `src/alerting/engine.go#AlertKeySnapshot (L170-181)`, `src/alerting/engine.go#Event (L187-197)`, `src/alerting/engine.go#Snapshot (L203-221)`, `src/alerting/engine.go#Snapshot (L1180-1249)`, `src/alerting/webpush.go#SubscriberCount (L215-219)`, `src/monitoring/monitoring.go#ModuleStatus (L230-239)`, `src/monitoring/monitoring.go#Snapshot (L245-252)`, `src/monitoring/monitoring.go#Snapshot (L888-948)`, `src/service/supervisor.go#MonitoringStatus (L580-582)`, `src/service/supervisor.go#AlertingStatus (L589-591)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/rest_server.go#StatusProvider (L60-72)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `REQ-089` | `src/alerting/engine.go#Config (L87-100)`, `src/alerting/engine.go#DefaultConfig (L107-122)`, `src/alerting/engine.go#normalized (L135-164)`, `src/alerting/engine.go#UpdateConfig (L362-389)`, `src/alerting/webpush.go#alerting.ErrWebPushDisabled (L64)`, `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#DefaultConfig (L44-65)` |
| `REQ-090` | `src/alerting/engine.go#Config (L87-100)`, `src/alerting/engine.go#UpdateConfig (L362-389)`, `src/alerting/webpush.go#WebPushStore (L127-133)`, `src/alerting/webpush.go#NewWebPushStore (L141-186)`, `src/alerting/webpush.go#StatePath (L193-197)`, `src/alerting/webpush.go#Subscribe (L356-387)`, `src/alerting/webpush.go#persistLocked (L479-527)`, `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#ResolveWebPushStateFile (L102-107)` |
| `REQ-091` | `src/alerting/engine.go#Config (L87-100)`, `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#NewEngine (L291-344)`, `src/alerting/engine.go#UpdateConfig (L362-389)`, `src/alerting/webpush.go#WebPushStore (L127-133)`, `src/alerting/webpush.go#NewWebPushStore (L141-186)` |
| `REQ-092` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#WebPushConfig (L396-422)`, `src/alerting/webpush.go#WebPushConfigSnapshot (L110-115)`, `src/alerting/webpush.go#PublicKey (L204-208)`, `src/alerting/webpush.go#SubscriberCount (L215-219)`, `src/service/supervisor.go#WebPushConfig (L598-600)`, `src/web/rest_server.go#StatusProvider (L60-72)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `REQ-093` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#SubscribeWebPush (L430-455)`, `src/alerting/engine.go#UnsubscribeWebPush (L463-476)`, `src/alerting/webpush.go#alerting.ErrWebPushDisabled (L64)`, `src/alerting/webpush.go#WebPushKeys (L75-78)`, `src/alerting/webpush.go#WebPushSubscription (L84-89)`, `src/alerting/webpush.go#WebPushStore (L127-133)`, `src/alerting/webpush.go#ValidateWebPushSubscription (L308-329)`, `src/alerting/webpush.go#Subscribe (L356-387)`, `src/alerting/webpush.go#Unsubscribe (L395-401)`, `src/alerting/webpush.go#unsubscribe (L405-429)`, `src/service/supervisor.go#SubscribeWebPush (L608-610)`, `src/service/supervisor.go#UnsubscribeWebPush (L618-620)`, `src/web/rest_server.go#StatusProvider (L60-72)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `REQ-094` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#deliverNotification (L1020-1173)`, `src/alerting/webpush.go#alerting.ErrSubscriptionGone (L59)`, `src/alerting/webpush.go#WebPushPayload (L95-104)`, `src/alerting/webpush.go#Subscriptions (L226-232)`, `src/alerting/webpush.go#unsubscribe (L405-429)`, `src/alerting/webpush.go#RemoveEndpoints (L437-475)`, `src/alerting/webpush.go#BuildVAPIDAuthHeader (L539-581)`, `src/alerting/webpush.go#EncryptWebPushPayload (L591-650)`, `src/alerting/webpush.go#WebPushClient (L712-715)`, `src/alerting/webpush.go#NewWebPushClient (L723-732)`, `src/alerting/webpush.go#webPushHTTPError (L736-739)`, `src/alerting/webpush.go#Error (L743-748)`, `src/alerting/webpush.go#Send (L783-849)` |
| `REQ-095` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#safeReadCookie (L105-122)`, `src/web/assets/app.js#safeWriteCookie (L128-136)`, `src/web/assets/app.js#readPersistentPref (L142-152)`, `src/web/assets/app.js#writePersistentPref (L158-161)`, `src/web/assets/app.js#applyTheme (L177-211)`, `src/web/assets/app.js#initTheme (L217-253)` |
| `REQ-096` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#safeReadCookie (L105-122)`, `src/web/assets/app.js#safeWriteCookie (L128-136)`, `src/web/assets/app.js#readPersistentPref (L142-152)`, `src/web/assets/app.js#writePersistentPref (L158-161)`, `src/web/assets/app.js#applyActiveTab (L259-286)`, `src/web/assets/app.js#initMobileTabs (L292-305)` |
| `REQ-097` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/sw.js#CACHE_NAME (L8)`, `src/web/assets/sw.js#isImmutableIconPath (L41-47)`, `src/web/assets/sw.js#resolveScopeUrl (L71-87)` |
| `REQ-098` | `src/alerting/webpush.go#WebPushPayload (L95-104)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#maybeEmitForegroundFallback (L687-740)`, `src/web/assets/sw.js#CACHE_NAME (L8)`, `src/web/assets/sw.js#isBypassPath (L27-33)`, `src/web/assets/sw.js#isImmutableIconPath (L41-47)`, `src/web/assets/sw.js#isShellAssetPath (L55-63)`, `src/web/assets/sw.js#resolveScopeUrl (L71-87)` |
| `REQ-099` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#Validate (L156-244)`, `src/storage/database.go#Config (L52-56)`, `src/storage/database.go#DefaultConfig (L63-69)`, `src/storage/database.go#normalized (L73-86)` |
| `REQ-100` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#ResolveDatabaseFile (L88-93)`, `src/storage/database.go#Config (L52-56)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#Path (L197-201)`, `src/storage/database.go#Save (L494-497)`, `src/storage/database.go#save (L510-558)`, `src/storage/database.go#writeEnvelopeAtomic (L562-607)` |
| `REQ-101` | `src/storage/database.go#Point (L92-95)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#Record (L218-231)`, `src/storage/database.go#RecordBatch (L239-261)`, `src/storage/database.go#recordLocked (L265-286)`, `src/storage/database.go#Query (L296-323)` |
| `REQ-102` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#normalizePoints (L388-414)`, `src/storage/database.go#Load (L421-487)` |
| `REQ-103` | `src/storage/database.go#normalized (L73-86)`, `src/storage/database.go#Stats (L101-113)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#Purge (L348-356)`, `src/storage/database.go#purgeLocked (L360-384)`, `src/storage/database.go#Load (L421-487)`, `src/storage/database.go#Save (L494-497)`, `src/storage/database.go#SaveIfDirty (L504-506)`, `src/storage/database.go#save (L510-558)`, `src/storage/database.go#UpdateConfig (L614-628)`, `src/storage/database.go#Run (L635-663)`, `src/storage/database.go#Stats (L670-702)` |
| `REQ-104` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/storage/database.go#LogSink (L42-46)`, `src/storage/database.go#normalized (L73-86)`, `src/storage/database.go#Stats (L101-113)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#SetLogger (L178-182)`, `src/storage/database.go#saveInterval (L205-209)`, `src/storage/database.go#Save (L494-497)`, `src/storage/database.go#SaveIfDirty (L504-506)`, `src/storage/database.go#save (L510-558)`, `src/storage/database.go#Run (L635-663)`, `src/storage/database.go#Stats (L670-702)` |
| `REQ-105` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/storage/database.go#Config (L52-56)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#Path (L197-201)`, `src/storage/database.go#UpdateConfig (L614-628)`, `src/storage/database.go#Run (L635-663)` |
| `REQ-106` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/storage/database.go#Store (L135-151)`, `src/storage/database.go#Save (L494-497)` |
| `REQ-107` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#DefaultConfig (L84-113)`, `src/monitoring/monitoring.go#normalized (L117-165)`, `src/monitoring/monitoring.go#ScheduledModule (L268-270)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#UpdateConfig (L457-485)`, `src/monitoring/monitoring.go#Run (L492-596)`, `src/monitoring/monitoring.go#moduleInterval (L952-959)`, `src/monitoring/resources.go#ResourcesModule (L77-81)`, `src/monitoring/resources.go#Enabled (L116-118)`, `src/monitoring/resources.go#Interval (L126-131)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#Validate (L156-244)` |
| `REQ-108` | `src/monitoring/resources.go#ResourceReading (L44-55)`, `src/monitoring/resources.go#ResourceSampler (L61)`, `src/monitoring/resources.go#ResourcesModuleOptions (L67-71)`, `src/monitoring/resources.go#ResourcesModule (L77-81)`, `src/monitoring/resources.go#NewResourcesModule (L89-99)`, `src/monitoring/resources.go#Probe (L139-229)`, `src/monitoring/resources.go#clampPercent2 (L233-240)`, `src/service/supervisor.go#newProcResourceSampler (L145-168)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `REQ-109` | `src/monitoring/resources.go#MetricPoint (L26-29)`, `src/monitoring/resources.go#HistoryStore (L35-38)`, `src/monitoring/resources.go#ResourcesModuleOptions (L67-71)`, `src/monitoring/resources.go#ResourcesModule (L77-81)`, `src/monitoring/resources.go#NewResourcesModule (L89-99)`, `src/monitoring/resources.go#Probe (L139-229)`, `src/service/supervisor.go#RecordBatch (L119-124)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `REQ-110` | `src/monitoring/monitoring.go#Sample (L189-202)`, `src/monitoring/monitoring.go#cloneSample (L206-224)`, `src/monitoring/monitoring.go#ModuleStatus (L230-239)`, `src/monitoring/monitoring.go#Snapshot (L245-252)`, `src/monitoring/monitoring.go#RunnerOptions (L352-359)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#History (L430-439)`, `src/monitoring/monitoring.go#RunOnce (L603-618)`, `src/monitoring/monitoring.go#runModule (L622-662)`, `src/monitoring/monitoring.go#Snapshot (L888-948)`, `src/monitoring/monitoring.go#durationToSeconds (L974-980)`, `src/monitoring/resources.go#MetricPoint (L26-29)`, `src/monitoring/resources.go#HistoryStore (L35-38)`, `src/monitoring/resources.go#ResourcesModule (L77-81)`, `src/monitoring/resources.go#Probe (L139-229)`, `src/service/supervisor.go#Query (L128-141)`, `src/service/supervisor.go#MonitoringHistory (L707-712)` |
| `REQ-111` | `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#Runner (L365-378)`, `src/monitoring/monitoring.go#UpdateConfig (L457-485)`, `src/monitoring/monitoring.go#Run (L492-596)`, `src/monitoring/resources.go#ResourcesModule (L77-81)`, `src/monitoring/resources.go#Enabled (L116-118)`, `src/monitoring/resources.go#Interval (L126-131)`, `src/monitoring/resources.go#Probe (L139-229)` |
| `REQ-112` | `src/service/supervisor.go#MonitoringHistory (L707-712)`, `src/web/history.go#web.historyWindowDurations (L25)`, `src/web/history.go#HistoryResponse (L95-106)`, `src/web/history.go#handleMonitoringHistory (L185-203)`, `src/web/history.go#parseHistoryQuery (L207-278)`, `src/web/history.go#parseHistoryTimestamp (L282-300)`, `src/web/rest_server.go#StatusProvider (L60-72)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `REQ-113` | `src/service/supervisor.go#MonitoringHistory (L707-712)`, `src/web/history.go#web.historyWindowDurations (L25)`, `src/web/history.go#HistoryMetricStats (L38-43)`, `src/web/history.go#HistorySeriesSummary (L49-55)`, `src/web/history.go#HistoryBucket (L61-69)`, `src/web/history.go#HistorySummary (L75-79)`, `src/web/history.go#HistoryRawCounts (L85-89)`, `src/web/history.go#HistoryResponse (L95-106)`, `src/web/history.go#handleMonitoringHistory (L185-203)`, `src/web/history.go#BuildHistoryResponse (L315-428)`, `src/web/history.go#roundHistory2 (L432-434)`, `src/web/rest_server.go#StatusProvider (L60-72)`, `src/web/rest_server.go#NewRESTHandler (L101-243)` |
| `REQ-114` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#renderHistoryChart (L1339-1524)` |
| `REQ-115` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#updateHistoryControlsUI (L1165-1228)`, `src/web/assets/app.js#fetchHistory (L1530-1552)`, `src/web/assets/app.js#initHistoryControls (L1759-2002)` |
| `REQ-116` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#showBucketTooltip (L1254-1333)`, `src/web/assets/app.js#initHistoryControls (L1759-2002)` |
| `REQ-117` | `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#updateHistoryControlsUI (L1165-1228)`, `src/web/assets/app.js#fetchHistory (L1530-1552)`, `src/web/assets/app.js#getZoomAnchorRatio (L1640-1651)`, `src/web/assets/app.js#applyZoomRange (L1657-1684)`, `src/web/assets/app.js#zoomByFactor (L1690-1708)`, `src/web/assets/app.js#panHistoryByRatio (L1714-1726)`, `src/web/assets/app.js#initHistoryControls (L1759-2002)` |
| `REQ-118` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#Run (L634-648)`, `src/alerting/engine.go#EnqueueLifecycle (L657-675)`, `src/alerting/engine.go#handleLifecycleRequest (L714-732)`, `src/alerting/engine.go#NotifyLifecycle (L741-808)`, `src/alerting/engine.go#formatLifecycleMessage (L1280-1294)`, `src/service/supervisor.go#Run (L417-514)` |
| `REQ-119` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#Run (L634-648)`, `src/alerting/engine.go#EnqueueLifecycle (L657-675)`, `src/alerting/engine.go#handleLifecycleRequest (L714-732)`, `src/alerting/engine.go#NotifyLifecycle (L741-808)`, `src/alerting/engine.go#formatLifecycleMessage (L1280-1294)` |
| `REQ-120` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#Run (L634-648)`, `src/alerting/engine.go#EnqueueLifecycleWait (L685-710)`, `src/alerting/engine.go#handleLifecycleRequest (L714-732)`, `src/alerting/engine.go#NotifyLifecycle (L741-808)`, `src/alerting/engine.go#formatLifecycleMessage (L1280-1294)` |
| `REQ-121` | `src/alerting/engine.go#Engine (L264-283)`, `src/alerting/engine.go#Run (L634-648)`, `src/alerting/engine.go#NotifyLifecycle (L741-808)`, `src/alerting/engine.go#deliverNotification (L1020-1173)`, `src/alerting/engine.go#formatLifecycleMessage (L1280-1294)`, `src/alerting/engine.go#isLifecycleEvent (L1298-1300)`, `src/alerting/engine.go#clampLifecyclePriority (L1304-1312)`, `src/alerting/engine.go#collectAlertingSecrets (L1316-1325)`, `src/alerting/webpush.go#Send (L783-849)` |
| `REQ-122` | `src/web/assets/app.js#maybeEmitForegroundFallback (L687-740)` |
| `REQ-123` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/service/config.go#Config (L22-35)`, `src/service/config.go#DefaultConfig (L44-65)`, `src/service/config.go#Validate (L156-244)`, `src/updater/updater.go#updater.defaultGoFallbacks (L44)`, `src/updater/updater.go#Config (L75-78)`, `src/updater/updater.go#DefaultConfig (L85-90)`, `src/updater/updater.go#normalized (L94-103)`, `src/updater/updater.go#New (L176-245)`, `src/updater/updater.go#UpdateConfig (L357-367)` |
| `REQ-124` | `src/updater/updater.go#updater.defaultGoFallbacks (L44)`, `src/updater/updater.go#Options (L109-126)`, `src/updater/updater.go#Result (L132-141)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#New (L176-245)`, `src/updater/updater.go#EscapeModulePath (L253-264)`, `src/updater/updater.go#VersionTuple (L272-283)`, `src/updater/updater.go#CompareVersions (L292-312)`, `src/updater/updater.go#trimVersion (L316-321)`, `src/updater/updater.go#effectiveInterval (L371-380)`, `src/updater/updater.go#LatestURL (L387-389)`, `src/updater/updater.go#FetchLatestVersion (L397-439)`, `src/updater/updater.go#classifyNetworkError (L443-455)`, `src/updater/updater.go#CheckAndUpdate (L481-603)`, `src/updater/updater.go#Run (L611-651)` |
| `REQ-125` | `src/updater/updater.go#LogSink (L54-58)`, `src/updater/updater.go#Options (L109-126)`, `src/updater/updater.go#Result (L132-141)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#CheckAndUpdate (L481-603)`, `src/updater/updater.go#checkDirWritable (L675-687)` |
| `REQ-126` | `src/updater/updater.go#updater.defaultGoFallbacks (L44)`, `src/updater/updater.go#CommandRunner (L69)`, `src/updater/updater.go#Options (L109-126)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#New (L176-245)`, `src/updater/updater.go#ResolveGoBinary (L462-473)`, `src/updater/updater.go#CheckAndUpdate (L481-603)`, `src/updater/updater.go#buildInstallEnv (L691-701)`, `src/updater/updater.go#defaultCommandRunner (L705-710)` |
| `REQ-127` | `src/updater/updater.go#Options (L109-126)`, `src/updater/updater.go#Result (L132-141)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#CheckAndUpdate (L481-603)`, `src/updater/updater.go#verifyStagedBinary (L655-671)`, `src/updater/updater.go#replaceBinariesAtomic (L724-760)`, `src/updater/updater.go#stageTempBinary (L764-801)` |
| `REQ-128` | `src/updater/updater.go#LogSink (L54-58)`, `src/updater/updater.go#Result (L132-141)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#CheckAndUpdate (L481-603)`, `src/updater/updater.go#Run (L611-651)`, `src/updater/updater.go#replaceBinariesAtomic (L724-760)` |
| `REQ-129` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/service/supervisor.go#AutoUpdater (L695-697)`, `src/updater/updater.go#CommandRunner (L69)`, `src/updater/updater.go#Config (L75-78)`, `src/updater/updater.go#Updater (L147-168)`, `src/updater/updater.go#SetLogger (L328-332)`, `src/updater/updater.go#Config (L346-350)`, `src/updater/updater.go#UpdateConfig (L357-367)`, `src/updater/updater.go#CheckAndUpdate (L481-603)`, `src/updater/updater.go#Run (L611-651)`, `src/updater/updater.go#defaultCommandRunner (L705-710)` |
| `REQ-130` | `src/alerting/engine.go#EnqueueLifecycleWait (L685-710)`, `src/alerting/engine.go#NotifyLifecycle (L741-808)`, `src/alerting/engine.go#isLifecycleEvent (L1298-1300)`, `src/alerting/webpush.go#Send (L783-849)`, `src/service/supervisor.go#Run (L417-514)` |
| `REQ-131` | `src/service/supervisor.go#Supervisor (L205-235)`, `src/service/supervisor.go#Run (L417-514)`, `src/updater/updater.go#Result (L132-141)`, `src/updater/updater.go#Run (L611-651)` |
| `REQ-133` | `src/cli/config.go#schema (L51)`, `src/monitoring/dns.go#DNSModule (L43-50)`, `src/monitoring/dns.go#Enabled (L96-98)`, `src/monitoring/dns.go#Interval (L106-111)`, `src/monitoring/http_tls.go#HTTPTLSModule (L47-54)`, `src/monitoring/http_tls.go#Enabled (L96-98)`, `src/monitoring/http_tls.go#Interval (L106-111)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#DefaultConfig (L84-113)`, `src/monitoring/monitoring.go#normalized (L117-165)`, `src/monitoring/systemd_units.go#SystemdUnitsModule (L23-29)`, `src/monitoring/systemd_units.go#Enabled (L79-81)`, `src/monitoring/systemd_units.go#Interval (L89-94)` |
| `REQ-134` | `src/monitoring/checks_config.go#SystemdUnitCheck (L31-36)`, `src/monitoring/checks_config.go#HTTPTLSCheck (L42-53)`, `src/monitoring/checks_config.go#DNSCheck (L59-67)`, `src/monitoring/checks_config.go#ChecksSpec (L73-84)`, `src/monitoring/checks_config.go#LoadChecksFile (L174-200)`, `src/monitoring/checks_config.go#ParseChecksJSON (L208-749)`, `src/monitoring/checks_config.go#ValidateAndNormalize (L238-270)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/service/config.go#ResolveChecksFile (L74-79)` |
| `REQ-135` | `src/monitoring/certificates.go#Probe (L179-182)`, `src/monitoring/certificates.go#ProbeAll (L190-207)`, `src/monitoring/disk.go#Probe (L155-158)`, `src/monitoring/disk.go#ProbeAll (L166-179)`, `src/monitoring/dns.go#Probe (L130-133)`, `src/monitoring/dns.go#ProbeAll (L141-154)`, `src/monitoring/files.go#Probe (L133-136)`, `src/monitoring/files.go#ProbeAll (L144-157)`, `src/monitoring/http_tls.go#Probe (L130-133)`, `src/monitoring/http_tls.go#ProbeAll (L141-154)`, `src/monitoring/monitoring.go#ModuleStatus (L230-239)`, `src/monitoring/monitoring.go#MultiProbeModule (L276-278)`, `src/monitoring/monitoring.go#runModule (L622-662)`, `src/monitoring/monitoring.go#runMultiModule (L666-713)`, `src/monitoring/monitoring.go#publishSample (L717-731)`, `src/monitoring/monitoring.go#probeMultiIsolated (L735-779)`, `src/monitoring/monitoring.go#aggregateSamples (L783-835)`, `src/monitoring/network.go#Probe (L198-201)`, `src/monitoring/network.go#ProbeAll (L209-311)`, `src/monitoring/ntp.go#Probe (L174-177)`, `src/monitoring/ntp.go#ProbeAll (L185-282)`, `src/monitoring/sockets.go#Probe (L136-139)`, `src/monitoring/sockets.go#ProbeAll (L147-198)`, `src/monitoring/sysctl.go#Probe (L124-127)`, `src/monitoring/sysctl.go#ProbeAll (L135-149)`, `src/monitoring/systemd_units.go#Probe (L115-118)`, `src/monitoring/systemd_units.go#ProbeAll (L126-141)` |
| `REQ-136` | `src/monitoring/checks_config.go#SystemdUnitCheck (L31-36)`, `src/monitoring/checks_config.go#ValidateAndNormalize (L238-270)`, `src/monitoring/checks_config.go#validateSystemdUnits (L274-300)`, `src/monitoring/systemd_units.go#SystemdUnitsModule (L23-29)`, `src/monitoring/systemd_units.go#SystemdUnitsModuleOptions (L34-38)`, `src/monitoring/systemd_units.go#NewSystemdUnitsModule (L46-62)`, `src/monitoring/systemd_units.go#Probe (L115-118)`, `src/monitoring/systemd_units.go#ProbeAll (L126-141)`, `src/monitoring/systemd_units.go#probeOne (L145-234)` |
| `REQ-137` | `src/monitoring/checks_config.go#HTTPTLSCheck (L42-53)`, `src/monitoring/checks_config.go#ValidateAndNormalize (L238-270)`, `src/monitoring/checks_config.go#validateHTTPTLS (L304-374)`, `src/monitoring/http_tls.go#monitoring.HTTPDialFunc (L31)`, `src/monitoring/http_tls.go#HTTPTLSModuleOptions (L36-41)`, `src/monitoring/http_tls.go#HTTPTLSModule (L47-54)`, `src/monitoring/http_tls.go#NewHTTPTLSModule (L62-79)`, `src/monitoring/http_tls.go#Probe (L130-133)`, `src/monitoring/http_tls.go#ProbeAll (L141-154)`, `src/monitoring/http_tls.go#probeOne (L158-351)`, `src/monitoring/http_tls.go#readHTTP1Response (L355-411)`, `src/monitoring/http_tls.go#readChunkedBounded (L415-452)` |
| `REQ-138` | `src/monitoring/checks_config.go#HTTPTLSCheck (L42-53)`, `src/monitoring/checks_config.go#ValidateAndNormalize (L238-270)`, `src/monitoring/checks_config.go#validateHTTPTLS (L304-374)`, `src/monitoring/http_tls.go#monitoring.HTTPDialFunc (L31)`, `src/monitoring/http_tls.go#HTTPTLSModuleOptions (L36-41)`, `src/monitoring/http_tls.go#HTTPTLSModule (L47-54)`, `src/monitoring/http_tls.go#NewHTTPTLSModule (L62-79)`, `src/monitoring/http_tls.go#ProbeAll (L141-154)`, `src/monitoring/http_tls.go#probeOne (L158-351)` |
| `REQ-139` | `src/monitoring/checks_config.go#DNSCheck (L59-67)`, `src/monitoring/checks_config.go#ValidateAndNormalize (L238-270)`, `src/monitoring/checks_config.go#validateDNS (L378-428)`, `src/monitoring/checks_config.go#normalizeHostPort (L728-749)`, `src/monitoring/dns.go#monitoring.DNSLookupFunc (L22)`, `src/monitoring/dns.go#monitoring.DNSDialFunc (L27)`, `src/monitoring/dns.go#DNSModuleOptions (L32-37)`, `src/monitoring/dns.go#DNSModule (L43-50)`, `src/monitoring/dns.go#NewDNSModule (L58-79)`, `src/monitoring/dns.go#Probe (L130-133)`, `src/monitoring/dns.go#ProbeAll (L141-154)`, `src/monitoring/dns.go#probeOne (L158-275)` |
| `REQ-140` | `src/monitoring/certificates.go#UpdateChecks (L152-157)`, `src/monitoring/checks_config.go#ChecksSpec (L73-84)`, `src/monitoring/checks_config.go#Clone (L91-166)`, `src/monitoring/checks_config.go#LoadChecksFile (L174-200)`, `src/monitoring/disk.go#UpdateChecks (L143-148)`, `src/monitoring/dns.go#DNSModule (L43-50)`, `src/monitoring/dns.go#UpdateChecks (L118-123)`, `src/monitoring/files.go#UpdateChecks (L121-126)`, `src/monitoring/http_tls.go#HTTPTLSModule (L47-54)`, `src/monitoring/http_tls.go#UpdateChecks (L118-123)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#ConfigurableModule (L283-285)`, `src/monitoring/monitoring.go#UpdateConfig (L457-485)`, `src/monitoring/network.go#UpdateChecks (L186-191)`, `src/monitoring/ntp.go#UpdateChecks (L158-167)`, `src/monitoring/sockets.go#UpdateChecks (L124-129)`, `src/monitoring/sysctl.go#UpdateChecks (L112-117)`, `src/monitoring/systemd_units.go#SystemdUnitsModule (L23-29)`, `src/monitoring/systemd_units.go#UpdateChecks (L101-107)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `REQ-141` | `src/monitoring/monitoring.go#ModuleStatus (L230-239)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)` |
| `REQ-142` | `src/cli/config.go#schema (L51)`, `src/monitoring/disk.go#DiskModule (L57-63)`, `src/monitoring/disk.go#Enabled (L121-123)`, `src/monitoring/disk.go#Interval (L131-136)`, `src/monitoring/monitoring.go#DefaultConfig (L84-113)`, `src/monitoring/monitoring.go#normalized (L117-165)`, `src/monitoring/network.go#NetworkModule (L76-83)`, `src/monitoring/network.go#Enabled (L164-166)`, `src/monitoring/network.go#Interval (L174-179)`, `src/monitoring/sockets.go#SocketsModule (L56-62)`, `src/monitoring/sockets.go#Enabled (L102-104)`, `src/monitoring/sockets.go#Interval (L112-117)`, `src/monitoring/sysctl.go#SysctlModule (L44-50)`, `src/monitoring/sysctl.go#Enabled (L90-92)`, `src/monitoring/sysctl.go#Interval (L100-105)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `REQ-143` | `src/monitoring/checks_config.go#validateSockets (L432-468)`, `src/monitoring/checks_config.go#validateNetwork (L472-516)`, `src/monitoring/checks_config.go#validateSysctl (L520-562)`, `src/monitoring/checks_config.go#validateDisk (L566-592)`, `src/monitoring/disk.go#DiskCheck (L23-29)`, `src/monitoring/network.go#NetworkCheck (L30-38)`, `src/monitoring/sockets.go#SocketCheck (L27-35)`, `src/monitoring/sysctl.go#SysctlCheck (L24-29)` |
| `REQ-144` | `src/monitoring/checks_config.go#validateSockets (L432-468)`, `src/monitoring/sockets.go#SocketCheck (L27-35)`, `src/monitoring/sockets.go#SocketsModuleOptions (L40-44)`, `src/monitoring/sockets.go#SocketsModule (L56-62)`, `src/monitoring/sockets.go#NewSocketsModule (L70-85)`, `src/monitoring/sockets.go#Probe (L136-139)`, `src/monitoring/sockets.go#ProbeAll (L147-198)`, `src/monitoring/sockets.go#evaluateSocketCheck (L202-317)`, `src/monitoring/sockets.go#readProcListeners (L321-361)`, `src/monitoring/sockets.go#parseProcNetTable (L365-397)` |
| `REQ-145` | `src/monitoring/checks_config.go#validateNetwork (L472-516)`, `src/monitoring/network.go#NetworkCheck (L30-38)`, `src/monitoring/network.go#InterfaceInfo (L43-47)`, `src/monitoring/network.go#InterfaceProvider (L52)`, `src/monitoring/network.go#NetworkModuleOptions (L57-62)`, `src/monitoring/network.go#NetworkModule (L76-83)`, `src/monitoring/network.go#NewNetworkModule (L91-111)`, `src/monitoring/network.go#DefaultInterfaceProvider (L118-147)`, `src/monitoring/network.go#Probe (L198-201)`, `src/monitoring/network.go#ProbeAll (L209-311)`, `src/monitoring/network.go#evaluateInterfaceCheck (L315-368)`, `src/monitoring/network.go#evaluateRouteCheck (L372-438)`, `src/monitoring/network.go#readProcRoutes (L442-483)` |
| `REQ-146` | `src/monitoring/checks_config.go#validateSysctl (L520-562)`, `src/monitoring/sysctl.go#SysctlCheck (L24-29)`, `src/monitoring/sysctl.go#SysctlModuleOptions (L34-38)`, `src/monitoring/sysctl.go#SysctlModule (L44-50)`, `src/monitoring/sysctl.go#NewSysctlModule (L58-73)`, `src/monitoring/sysctl.go#Probe (L124-127)`, `src/monitoring/sysctl.go#ProbeAll (L135-149)`, `src/monitoring/sysctl.go#probeOne (L153-256)`, `src/monitoring/sysctl.go#resolveSysctlPaths (L265-302)` |
| `REQ-147` | `src/monitoring/checks_config.go#validateDisk (L566-592)`, `src/monitoring/disk.go#DiskCheck (L23-29)`, `src/monitoring/disk.go#DiskUsage (L34-37)`, `src/monitoring/disk.go#DiskStatFunc (L42)`, `src/monitoring/disk.go#DiskModuleOptions (L47-51)`, `src/monitoring/disk.go#DiskModule (L57-63)`, `src/monitoring/disk.go#NewDiskModule (L71-86)`, `src/monitoring/disk.go#DefaultDiskStat (L94-104)`, `src/monitoring/disk.go#Probe (L155-158)`, `src/monitoring/disk.go#ProbeAll (L166-179)`, `src/monitoring/disk.go#probeOne (L183-267)` |
| `REQ-148` | `src/cli/config.go#schema (L51)`, `src/monitoring/files.go#FilesModule (L59-64)`, `src/monitoring/files.go#Enabled (L99-101)`, `src/monitoring/files.go#Interval (L109-114)`, `src/monitoring/monitoring.go#DefaultConfig (L84-113)`, `src/monitoring/monitoring.go#normalized (L117-165)`, `src/monitoring/ntp.go#NTPModule (L59-65)`, `src/monitoring/ntp.go#Enabled (L136-138)`, `src/monitoring/ntp.go#Interval (L146-151)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `REQ-149` | `src/monitoring/checks_config.go#validateNTP (L596-607)`, `src/monitoring/checks_config.go#validateFiles (L611-653)`, `src/monitoring/files.go#JSONFieldAssertion (L26-31)`, `src/monitoring/files.go#FileCheck (L37-45)`, `src/monitoring/ntp.go#NTPCheck (L27-30)` |
| `REQ-150` | `src/monitoring/checks_config.go#validateNTP (L596-607)`, `src/monitoring/ntp.go#NTPCheck (L27-30)`, `src/monitoring/ntp.go#NTPClockStatus (L35-39)`, `src/monitoring/ntp.go#NTPStatusFunc (L44)`, `src/monitoring/ntp.go#NTPModuleOptions (L49-53)`, `src/monitoring/ntp.go#NTPModule (L59-65)`, `src/monitoring/ntp.go#NewNTPModule (L73-92)`, `src/monitoring/ntp.go#DefaultNTPStatus (L99-119)`, `src/monitoring/ntp.go#Probe (L174-177)`, `src/monitoring/ntp.go#ProbeAll (L185-282)` |
| `REQ-151` | `src/monitoring/checks_config.go#validateFiles (L611-653)`, `src/monitoring/files.go#JSONFieldAssertion (L26-31)`, `src/monitoring/files.go#FileCheck (L37-45)`, `src/monitoring/files.go#FilesModuleOptions (L50-53)`, `src/monitoring/files.go#FilesModule (L59-64)`, `src/monitoring/files.go#NewFilesModule (L72-82)`, `src/monitoring/files.go#Probe (L133-136)`, `src/monitoring/files.go#ProbeAll (L144-157)`, `src/monitoring/files.go#probeOne (L161-296)`, `src/monitoring/files.go#probeJSONStatus (L300-423)`, `src/monitoring/files.go#lookupDotField (L427-442)`, `src/monitoring/files.go#parseJSONTimestamp (L446-465)`, `src/monitoring/files.go#jsonScalarEqual (L469-476)` |
| `REQ-152` | `src/cli/config.go#schema (L51)`, `src/cli/config.go#LoadServiceConfig (L820-928)`, `src/monitoring/certificates.go#CertificatesModuleOptions (L63-69)`, `src/monitoring/certificates.go#CertificatesModule (L75-83)`, `src/monitoring/certificates.go#NewCertificatesModule (L91-113)`, `src/monitoring/certificates.go#Enabled (L130-132)`, `src/monitoring/certificates.go#Interval (L140-145)`, `src/monitoring/certificates.go#UpdateConfig (L164-172)`, `src/monitoring/monitoring.go#Config (L48-77)`, `src/monitoring/monitoring.go#DefaultConfig (L84-113)`, `src/monitoring/monitoring.go#normalized (L117-165)`, `src/monitoring/monitoring.go#ConfigAwareModule (L290-292)`, `src/service/config.go#Validate (L156-244)`, `src/service/supervisor.go#NewSupervisor (L243-410)` |
| `REQ-153` | `src/monitoring/certificates.go#CertificateCheck (L48-58)`, `src/monitoring/checks_config.go#validateCertificates (L657-714)` |
| `REQ-154` | `src/monitoring/certificates.go#monitoring.CertDialFunc (L42)`, `src/monitoring/certificates.go#CertificateCheck (L48-58)`, `src/monitoring/certificates.go#CertificatesModuleOptions (L63-69)`, `src/monitoring/certificates.go#CertificatesModule (L75-83)`, `src/monitoring/certificates.go#NewCertificatesModule (L91-113)`, `src/monitoring/certificates.go#Probe (L179-182)`, `src/monitoring/certificates.go#ProbeAll (L190-207)`, `src/monitoring/certificates.go#probeOne (L211-225)`, `src/monitoring/certificates.go#probeTLS (L229-305)`, `src/monitoring/certificates.go#classifyCertificate (L383-453)`, `src/monitoring/certificates.go#certErrorSample (L457-500)`, `src/monitoring/certificates.go#buildCertInfo (L504-522)`, `src/monitoring/monitoring.go#CertificateInfo (L171-183)`, `src/monitoring/monitoring.go#Sample (L189-202)` |
| `REQ-155` | `src/monitoring/certificates.go#CertificateCheck (L48-58)`, `src/monitoring/certificates.go#CertificatesModuleOptions (L63-69)`, `src/monitoring/certificates.go#CertificatesModule (L75-83)`, `src/monitoring/certificates.go#NewCertificatesModule (L91-113)`, `src/monitoring/certificates.go#Probe (L179-182)`, `src/monitoring/certificates.go#ProbeAll (L190-207)`, `src/monitoring/certificates.go#probeOne (L211-225)`, `src/monitoring/certificates.go#probePEMFile (L309-379)`, `src/monitoring/certificates.go#classifyCertificate (L383-453)`, `src/monitoring/certificates.go#certErrorSample (L457-500)`, `src/monitoring/certificates.go#buildCertInfo (L504-522)`, `src/monitoring/monitoring.go#CertificateInfo (L171-183)`, `src/monitoring/monitoring.go#Sample (L189-202)` |
| `REQ-156` | `src/alerting/engine.go#ProcessSample (L834-922)`, `src/alerting/engine.go#isExpiredCertificateSample (L1368-1379)` |
| `REQ-157` | `src/monitoring/monitoring.go#CertificateInfo (L171-183)`, `src/web/assets/app.js#THEME_STORAGE_KEY (L9)`, `src/web/assets/app.js#renderCertificates (L746-839)` |
| `REQ-158` | `src/alerting/engine.go#alerting.testNotificationTitle (L60)`, `src/alerting/engine.go#SendTestNotification (L523-626)`, `src/alerting/webpush.go#alerting.ErrWebPushSubscriptionMissing (L69)`, `src/alerting/webpush.go#subscription (L236-245)`, `src/service/supervisor.go#SendTestNotification (L628-630)`, `src/web/assets/app.js#handlePushTestClick (L625-658)`, `src/web/rest_server.go#testNotificationSender (L80-82)`, `src/web/rest_server.go#NewRESTHandler (L101-243)`, `src/web/rest_server.go#handleTestNotification (L247-279)` |
| `REQ-159` | `src/alerting/engine.go#TestNotificationResult (L482-488)`, `src/alerting/engine.go#Complete (L495-497)`, `src/alerting/engine.go#Channels (L504-513)`, `src/alerting/engine.go#SendTestNotification (L523-626)`, `src/alerting/pushover.go#PushoverTestFailure (L120-126)`, `src/alerting/webpush.go#alerting.ErrWebPushSubscriptionMissing (L69)`, `src/alerting/webpush.go#unsubscribe (L405-429)`, `src/alerting/webpush.go#webPushHTTPError (L736-739)`, `src/alerting/webpush.go#WebPushTestFailure (L755-771)`, `src/service/supervisor.go#SendTestNotification (L628-630)`, `src/web/assets/app.js#handlePushTestClick (L625-658)`, `src/web/assets/app.js#formatTestNotificationResult (L666-681)`, `src/web/rest_server.go#testNotificationResponse (L87-93)`, `src/web/rest_server.go#handleTestNotification (L247-279)` |
| `REQ-160` | `src/web/assets/app.js#updatePushControlsUI (L459-473)`, `src/web/assets/app.js#handlePushTestClick (L625-658)`, `src/web/assets/app.js#formatTestNotificationResult (L666-681)` |
| `REQ-161` | `src/alerting/engine.go#SendTestNotification (L523-626)`, `src/web/assets/app.js#handlePushTestClick (L625-658)`, `src/web/rest_server.go#handleTestNotification (L247-279)` |
| `TST-003` | `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `TST-004` | `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `TST-009` | `src/cli/management_test.go#TestDisplayWidthAndVersionTuples (L97-107)` |
| `TST-014` | `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `TST-024` | `src/cli/management_test.go#TestDisplayWidthAndVersionTuples (L97-107)` |
| `TST-028` | `src/cli/management_test.go#TestDisplayWidthAndVersionTuples (L97-107)` |

### Uncovered SRS Requirements (194)
`CTN-001`, `CTN-002`, `CTN-003`, `CTN-004`, `CTN-010`, `CTN-011`, `CTN-012`, `CTN-013`, `CTN-015`, `DES-001`, `DES-002`, `DES-009`, `DES-011`, `DES-015`, `DES-016`, `DES-017`, `DES-018`, `DES-019`, `DES-020`, `DES-021`, `DES-022`, `DES-023`, `DES-024`, `DES-025`, `DES-026`, `DES-027`, `DES-028`, `DES-029`, `DES-030`, `DES-031`, `DES-032`, `DES-033`, `DES-034`, `DES-035`, `DES-036`, `DES-037`, `DES-038`, `DES-039`, `DES-040`, `DES-041`, `DES-042`, `DES-043`, `DES-044`, `DES-045`, `DES-046`, `DES-047`, `DES-048`, `DES-049`, `DES-050`, `DES-051`, `DES-052`, `DES-057`, `DES-059`, `DES-060`, `DES-070`, `DES-071`, `DES-073`, `DES-074`, `DES-075`, `DES-076`, `DES-077`, `DES-078`, `DES-079`, `DES-080`, `DES-081`, `DES-082`, `DES-083`, `DES-084`, `DES-085`, `DES-086`, `DES-087`, `DES-088`, `DES-089`, `DES-090`, `DES-091`, `DES-092`, `DES-093`, `DES-094`, `DES-095`, `DES-096`, `DES-097`, `DES-098`, `DES-099`, `DES-100`, `DES-103`, `DES-104`, `DES-115`, `DES-116`, `DES-118`, `DES-131`, `PRJ-001`, `PRJ-002`, `PRJ-007`, `PRJ-008`, `PRJ-009`, `PRJ-011`, `REQ-072`, `REQ-073`, `REQ-132`, `TST-001`, `TST-002`, `TST-005`, `TST-006`, `TST-007`, `TST-008`, `TST-010`, `TST-011`, `TST-012`, `TST-013`, `TST-015`, `TST-016`, `TST-017`, `TST-018`, `TST-019`, `TST-020`, `TST-021`, `TST-022`, `TST-023`, `TST-025`, `TST-026`, `TST-027`, `TST-029`, `TST-030`, `TST-031`, `TST-032`, `TST-035`, `TST-036`, `TST-037`, `TST-038`, `TST-039`, `TST-040`, `TST-041`, `TST-042`, `TST-043`, `TST-044`, `TST-045`, `TST-046`, `TST-047`, `TST-048`, `TST-049`, `TST-050`, `TST-051`, `TST-052`, `TST-053`, `TST-054`, `TST-055`, `TST-056`, `TST-057`, `TST-058`, `TST-059`, `TST-060`, `TST-061`, `TST-062`, `TST-063`, `TST-064`, `TST-065`, `TST-066`, `TST-067`, `TST-068`, `TST-069`, `TST-070`, `TST-071`, `TST-072`, `TST-073`, `TST-074`, `TST-075`, `TST-076`, `TST-077`, `TST-078`, `TST-079`, `TST-080`, `TST-081`, `TST-082`, `TST-083`, `TST-084`, `TST-085`, `TST-086`, `TST-087`, `TST-088`, `TST-089`, `TST-090`, `TST-091`, `TST-092`, `TST-093`, `TST-094`, `TST-095`, `TST-096`, `TST-097`, `TST-098`, `TST-099`, `TST-100`, `TST-101`, `TST-102`, `TST-103`

### Orphan `@satisfies` IDs (0)
None.
