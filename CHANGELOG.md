# Changelog

## [0.6.3](https://github.com/Ogekuri/Linux-System-Monitor/compare/v0.6.0..v0.6.3) - 2026-12-25
### ⛰️  Features
- add 401/403 mTLS auth banner and SW precache credentials [useReq] *(web)*
- send a test notification to the active browser [useReq] *(web)*

### 🚜  Changes
- BREAKING CHANGE: fan out test notifications to all subscribers and Pushover [useReq] *(alerting)*
  Send Test Notification now reaches every stored Web Push subscription and
  the Pushover account when configured, mirroring the alert fan-out (REQ-085).
  Requirements: reword DES-169, REQ-158..REQ-160, TST-102, TST-103; clarify
  REQ-085; add REQ-161 (Pushover leg, priority clamped <= 0, alerting:enabled-independent).
  Source: Engine.SendTestNotification replaces SendWebPushTest with parallel
  Pushover + Web Push fan-out, 404/410 pruning, and per-channel sanitized
  summaries; POST /api/v1/push/test returns accepted/partial/502; UI feedback.
  Tests: web_push_test.go fan-out/partial/total/pruning/no-secrets coverage;
  web_ui_test.js per-channel feedback.

## [0.6.0](https://github.com/Ogekuri/Linux-System-Monitor/compare/v0.5.0..v0.6.0) - 2026-12-20
### ⛰️  Features
- add TLS/X.509 certificates module and dashboard card [useReq] *(monitoring)*

### 📚  Documentation
- document TLS/X.509 certificate monitoring [useReq] *(readme)*

## [0.5.0](https://github.com/Ogekuri/Linux-System-Monitor/compare/v0.4.0..v0.5.0) - 2026-12-19
### ⛰️  Features
- add ntp clock sync and files/json_status monitoring modules [useReq] *(monitoring)*
- add sockets, network, sysctl, and disk monitoring modules [useReq] *(monitoring)*
- add multi-target checks framework and systemd/http_tls/dns modules [useReq] *(monitoring)*

## [0.4.0](https://github.com/Ogekuri/Linux-System-Monitor/compare/v0.3.0..v0.4.0) - 2026-12-16
### ⛰️  Features
- add periodic service self-update and update alerts [useReq] *(updater)*

### 🐛  Bug Fixes
- serve PWA icons via ServeContent and fix head icon ordering [useReq] *(web)*

### 🚜  Changes
- add swap usage monitoring and history [useReq] *(monitoring,web)*
- align PWA icons, relative paths, caching, and SW [useReq] *(web)*
- update PWA icons, dashboard UI, mobile tabs, chart zoom [useReq] *(web)*

### 📚  Documentation
- document nginx HTTPS proxy and iOS PWA auth_basic rules [useReq] *(readme)*
- document periodic service self-update and update alerts [useReq] *(readme)*

## [0.3.0](https://github.com/Ogekuri/Linux-System-Monitor/releases/tag/v0.3.0) - 2026-12-15
### ⛰️  Features
- send lifecycle notifications on startup, reload, and shutdown [useReq] *(service)*
- add interactive CPU and memory history histogram API and UI [useReq] *(web)*
- add pluggable CPU and memory load monitoring module [useReq] *(monitoring)*
- add in-memory monitoring database with disk sync [useReq] *(storage)*
- add systemctl monitoring, alerting, and Pushover [useReq] *(monitoring)*
- Initial Commit.

### 🚜  Changes
- add responsive PWA themes and parallel Web Push [useReq] *(web-alerting)*
- rename monitoring worker and print serve URL [useReq] *(service)*
- serve same-origin restBaseUrl in /config.json [useReq] *(web)*
- BREAKING CHANGE: unify HTTP and REST under single TCP entry point [useReq] *(service)*
- add systemd service, 4-thread supervisor & HTTP/REST [useReq] *(service)*
  Add --serve supervised runtime with flock PID locking, syslog fallback, POSIX signals, procfs metrics, embedded web dashboard, REST v1 API, systemd user scripts, ESLint config tracking, tests, and updated SRS/WORKFLOW/REFERENCES docs.
- remove rename-me.sh with its requirements and tests [useReq] *(scripts)*
  Delete scripts/rename-me.sh and drop its SRS requirements (PRJ-010, CTN-014, DES-061..069, DES-105..110, TST-033/034/044/045, assumptions A-14/A-15); update the DES-009 repository layout tree; replace TestRenameAndBuild with TestBuildScript preserving TST-016 build coverage; regenerate REFERENCES.md.

### 📚  Documentation
- document responsive PWA, theming, and Web Push alerts [useReq] *(readme)*
- document monitoring, alerting, Pushover, and serve URL [useReq] *(readme)*
- document same-origin config.json contract [useReq] *(readme)*
- align README with single TCP/IP entry-point architecture [useReq] *(readme)*
- document systemd service, --serve, web UI & REST API [useReq] *(readme)*


# History

- \[0.3.0\]: https://github.com/Ogekuri/Linux-System-Monitor/releases/tag/v0.3.0
- \[0.4.0\]: https://github.com/Ogekuri/Linux-System-Monitor/releases/tag/v0.4.0
- \[0.5.0\]: https://github.com/Ogekuri/Linux-System-Monitor/releases/tag/v0.5.0
- \[0.6.0\]: https://github.com/Ogekuri/Linux-System-Monitor/releases/tag/v0.6.0
- \[0.6.3\]: https://github.com/Ogekuri/Linux-System-Monitor/releases/tag/v0.6.3

[0.3.0]: https://github.com/Ogekuri/Linux-System-Monitor/releases/tag/v0.3.0
[0.4.0]: https://github.com/Ogekuri/Linux-System-Monitor/compare/v0.3.0..v0.4.0
[0.5.0]: https://github.com/Ogekuri/Linux-System-Monitor/compare/v0.4.0..v0.5.0
[0.6.0]: https://github.com/Ogekuri/Linux-System-Monitor/compare/v0.5.0..v0.6.0
[0.6.3]: https://github.com/Ogekuri/Linux-System-Monitor/compare/v0.6.0..v0.6.3
