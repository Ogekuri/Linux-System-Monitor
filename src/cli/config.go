package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Ogekuri/Linux-System-Monitor/src/alerting"
	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
	"github.com/Ogekuri/Linux-System-Monitor/src/service"
	"github.com/Ogekuri/Linux-System-Monitor/src/storage"
	"github.com/Ogekuri/Linux-System-Monitor/src/updater"
)

type paramKind int

const (
	kindSelection paramKind = iota
	kindString
	kindInteger
)

type parameter struct {
	name, description string
	kind              paramKind
	def               any
	choices           []string
	min, max          int
}

type section struct {
	name, description string
	params            []parameter
}

const (
	checkSection = "version_check"
	disableCheck = "disable-version-check"
)

// @satisfies DES-010 DES-108 DES-166 REQ-042 REQ-054 REQ-055 REQ-056 REQ-057 REQ-074 REQ-075 REQ-076 REQ-077 REQ-089 REQ-090 REQ-099 REQ-100 REQ-107 REQ-123 REQ-133 REQ-142 REQ-148 REQ-152 CTN-017 CTN-021
var schema = []section{
	{
		name:        checkSection,
		description: "Online version check executed before argument parsing.",
		params: []parameter{
			{
				name:        disableCheck,
				description: "Disable the automatic online version check executed before argument parsing; --ver and --version stay active.",
				kind:        kindSelection,
				def:         "no",
				choices:     []string{"no", "yes"},
			},
		},
	},
	{
		name:        "service",
		description: "Background service supervision, PID file, syslog, and shutdown settings.",
		params: []parameter{
			{
				name:        "pid-file",
				description: "PID file path; empty uses $XDG_RUNTIME_DIR/systemmonitor.pid or $HOME/.local/state/systemmonitor/systemmonitor.pid.",
				kind:        kindString,
				def:         "",
			},
			{
				name:        "syslog-enabled",
				description: "Send service lifecycle and error logs to Linux syslog (falls back to stderr when unavailable).",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "syslog-tag",
				description: "Syslog identifier tag emitted with service log messages.",
				kind:        kindString,
				def:         "systemmonitor",
			},
			{
				name:        "syslog-facility",
				description: "Syslog facility used when syslog logging is enabled.",
				kind:        kindSelection,
				def:         "daemon",
				choices:     []string{"daemon", "user", "local0", "local1", "local2", "local3", "local4", "local5", "local6", "local7"},
			},
			{
				name:        "shutdown-timeout-sec",
				description: "Graceful shutdown timeout in seconds for stopping supervised workers.",
				kind:        kindInteger,
				def:         15,
				min:         1,
				max:         300,
			},
		},
	},
	{
		name:        "http_server",
		description: "Shared TCP/IP entry point for the embedded HTTP web interface and REST API.",
		params: []parameter{
			{
				name:        "host",
				description: "Bind address for the shared HTTP and REST TCP/IP entry point.",
				kind:        kindString,
				def:         "127.0.0.1",
			},
			{
				name:        "port",
				description: "TCP port for the shared HTTP and REST TCP/IP entry point.",
				kind:        kindInteger,
				def:         8080,
				min:         1024,
				max:         65535,
			},
		},
	},
	{
		name:        "rest_server",
		description: "REST API worker settings exposing service status, threads, and Linux metrics through the shared entry point.",
		params: []parameter{
			{
				name:        "cors-origin",
				description: "Allowed CORS origin for REST API responses; empty resolves to http://<bound-addr>.",
				kind:        kindString,
				def:         "",
			},
		},
	},
	{
		name:        "monitoring",
		description: "Modular monitoring worker polling schedule and pluggable probe toggles.",
		params: []parameter{
			{
				name:        "poll-interval-sec",
				description: "Polling interval in seconds between monitoring probe cycles.",
				kind:        kindInteger,
				def:         15,
				min:         1,
				max:         3600,
			},
			{
				name:        "systemctl-enabled",
				description: "Enable the systemctl is-system-running system-state monitoring module.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "resources-enabled",
				description: "Enable the CPU and memory load monitoring module storing historical metrics in the monitoring database.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "resources-interval-sec",
				description: "Sampling interval in seconds for the CPU and memory load monitoring module.",
				kind:        kindInteger,
				def:         10,
				min:         1,
				max:         3600,
			},
			{
				name:        "checks-file",
				description: "Declarative monitoring checks JSON file path; empty uses $HOME/.config/systemmonitor/checks.json.",
				kind:        kindString,
				def:         "",
			},
			{
				name:        "systemd-units-enabled",
				description: "Enable the systemd_units module checking configured systemd units and timers via systemctl is-active.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "systemd-units-interval-sec",
				description: "Polling interval in seconds for the systemd_units monitoring module.",
				kind:        kindInteger,
				def:         15,
				min:         1,
				max:         3600,
			},
			{
				name:        "http-tls-enabled",
				description: "Enable the http_tls module probing configured HTTP/HTTPS endpoints and TLS certificate expiration.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "http-tls-interval-sec",
				description: "Polling interval in seconds for the http_tls monitoring module.",
				kind:        kindInteger,
				def:         30,
				min:         1,
				max:         3600,
			},
			{
				name:        "dns-enabled",
				description: "Enable the dns module executing live system-stub and direct UDP/TCP DNS resolution probes.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "dns-interval-sec",
				description: "Polling interval in seconds for the dns monitoring module.",
				kind:        kindInteger,
				def:         30,
				min:         1,
				max:         3600,
			},
			{
				name:        "sockets-enabled",
				description: "Enable the sockets module verifying required, loopback-only, and forbidden TCP/UDP listeners from /proc/net.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "sockets-interval-sec",
				description: "Polling interval in seconds for the sockets monitoring module.",
				kind:        kindInteger,
				def:         30,
				min:         1,
				max:         3600,
			},
			{
				name:        "network-enabled",
				description: "Enable the network module verifying interface states, IP addresses, and IPv4 egress routes from /proc/net/route.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "network-interval-sec",
				description: "Polling interval in seconds for the network monitoring module.",
				kind:        kindInteger,
				def:         30,
				min:         1,
				max:         3600,
			},
			{
				name:        "sysctl-enabled",
				description: "Enable the sysctl module checking runtime Linux kernel parameters under /proc/sys.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "sysctl-interval-sec",
				description: "Polling interval in seconds for the sysctl monitoring module.",
				kind:        kindInteger,
				def:         60,
				min:         1,
				max:         3600,
			},
			{
				name:        "disk-enabled",
				description: "Enable the disk module checking filesystem mount-point utilization thresholds via statfs.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "disk-interval-sec",
				description: "Polling interval in seconds for the disk monitoring module.",
				kind:        kindInteger,
				def:         60,
				min:         1,
				max:         3600,
			},
			{
				name:        "ntp-enabled",
				description: "Enable the ntp module verifying Linux kernel clock synchronization via read-only adjtimex.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "ntp-interval-sec",
				description: "Polling interval in seconds for the ntp monitoring module.",
				kind:        kindInteger,
				def:         60,
				min:         1,
				max:         3600,
			},
			{
				name:        "files-enabled",
				description: "Enable the files module checking file existence, freshness, and exported JSON status assertions.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "files-interval-sec",
				description: "Polling interval in seconds for the files monitoring module.",
				kind:        kindInteger,
				def:         60,
				min:         1,
				max:         3600,
			},
			{
				name:        "certificates-enabled",
				description: "Enable the certificates module checking TLS endpoints and PEM files for X.509 certificate expiration.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "certificates-interval-sec",
				description: "Polling interval in seconds for the certificates monitoring module.",
				kind:        kindInteger,
				def:         300,
				min:         1,
				max:         3600,
			},
			{
				name:        "certificates-warn-days",
				description: "Default days before X.509 certificate expiration to trigger expiring alerts.",
				kind:        kindInteger,
				def:         7,
				min:         1,
				max:         3650,
			},
		},
	},
	{
		name:        "alerting",
		description: "Alert evaluation hysteresis, anti-flood controls, Pushover, and Web Push notification settings.",
		params: []parameter{
			{
				name:        "enabled",
				description: "Enable alert state evaluation and notification dispatch in the alerting worker.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "fail-threshold",
				description: "Consecutive unhealthy samples required before transitioning an alert to firing.",
				kind:        kindInteger,
				def:         3,
				min:         1,
				max:         100,
			},
			{
				name:        "recovery-threshold",
				description: "Consecutive healthy samples required before resolving a firing alert.",
				kind:        kindInteger,
				def:         2,
				min:         1,
				max:         100,
			},
			{
				name:        "cooldown-sec",
				description: "Minimum seconds between repeated firing notifications for the same alert key.",
				kind:        kindInteger,
				def:         300,
				min:         0,
				max:         86400,
			},
			{
				name:        "repeat-interval-sec",
				description: "Interval in seconds for ongoing firing reminders; 0 disables repeat notifications.",
				kind:        kindInteger,
				def:         3600,
				min:         0,
				max:         86400,
			},
			{
				name:        "max-notifications-per-hour",
				description: "Global sliding-window cap on notifications sent per hour across all alert keys.",
				kind:        kindInteger,
				def:         20,
				min:         1,
				max:         1000,
			},
			{
				name:        "pushover-token",
				description: "Pushover application API token; empty disables outbound Pushover delivery.",
				kind:        kindString,
				def:         "",
			},
			{
				name:        "pushover-user",
				description: "Pushover user or group key; empty disables outbound Pushover delivery.",
				kind:        kindString,
				def:         "",
			},
			{
				name:        "pushover-priority",
				description: "Pushover message priority (-2 lowest to 2 emergency with retry=60 and expire=1800).",
				kind:        kindInteger,
				def:         0,
				min:         -2,
				max:         2,
			},
			{
				name:        "web-push-enabled",
				description: "Enable background Web Push notifications delivered in parallel with Pushover.",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "web-push-subject",
				description: "VAPID contact URI (mailto: or https://) included in RFC 8292 Web Push JWT claims.",
				kind:        kindString,
				def:         alerting.DefaultWebPushSubject,
			},
			{
				name:        "web-push-state-file",
				description: "Web Push VAPID key and subscription state file; empty uses $HOME/.local/state/systemmonitor/webpush.json.",
				kind:        kindString,
				def:         "",
			},
		},
	},
	{
		name:        "database",
		description: "In-memory monitoring time-series database persistence and retention settings.",
		params: []parameter{
			{
				name:        "path",
				description: "Monitoring database file path; empty uses $HOME/.local/state/systemmonitor/monitoring.db.gz.",
				kind:        kindString,
				def:         "",
			},
			{
				name:        "save-interval-sec",
				description: "Periodic interval in seconds for flushing dirty in-memory database changes to disk.",
				kind:        kindInteger,
				def:         60,
				min:         1,
				max:         86400,
			},
			{
				name:        "retention-days",
				description: "Maximum age in days before monitoring database records are automatically purged.",
				kind:        kindInteger,
				def:         30,
				min:         1,
				max:         3650,
			},
		},
	},
	{
		name:        "auto_update",
		description: "Automatic periodic service self-update from the Go module proxy on Linux.",
		params: []parameter{
			{
				name:        "enabled",
				description: "Enable automatic periodic self-updates in service mode (--serve).",
				kind:        kindSelection,
				def:         "yes",
				choices:     []string{"yes", "no"},
			},
			{
				name:        "check-interval-sec",
				description: "Interval in seconds between automatic update checks in service mode.",
				kind:        kindInteger,
				def:         300,
				min:         60,
				max:         86400,
			},
		},
	},
}

type object = map[string]any

// @brief Convert an integer or integral float64 JSON value to int.
// @satisfies DES-108
func asInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n {
			return 0, false
		}
		if n < math.MinInt32 || n > math.MaxInt32 {
			return 0, false
		}
		return int(n), true
	default:
		return 0, false
	}
}

// @brief Check whether a raw value equals the parameter schema default.
// @satisfies DES-101 DES-108 REQ-049 REQ-050
func (p parameter) isDefault(value any) bool {
	switch p.kind {
	case kindInteger:
		n, ok := asInt(value)
		return ok && n == p.def.(int)
	default:
		s, ok := value.(string)
		return ok && s == p.def.(string)
	}
}

// @brief Validate one JSON-decoded parameter value against schema constraints.
// @satisfies DES-108 REQ-053 REQ-054 REQ-055 REQ-056 REQ-057
func (p parameter) validateValue(sectionName string, value any) error {
	switch p.kind {
	case kindSelection:
		str, ok := value.(string)
		if !ok || !slices.Contains(p.choices, str) {
			return fmt.Errorf("invalid value for %s:%s: %s; allowed values: %s", sectionName, p.name, compact(value), strings.Join(p.choices, ", "))
		}
		return nil
	case kindString:
		if _, ok := value.(string); !ok {
			return fmt.Errorf("invalid value for %s:%s: %s; expected string, got %s", sectionName, p.name, compact(value), jsonType(value))
		}
		return nil
	case kindInteger:
		n, ok := asInt(value)
		if !ok || n < p.min || n > p.max {
			return fmt.Errorf("invalid value for %s:%s: %s; must be an integer between %d and %d", sectionName, p.name, compact(value), p.min, p.max)
		}
		return nil
	default:
		return fmt.Errorf("unsupported schema type for %s:%s", sectionName, p.name)
	}
}

// @brief Parse one CLI string value into the parameter schema type.
// @satisfies DES-108 REQ-017 REQ-054 REQ-055 REQ-056 REQ-057
func (p parameter) parseCLIValue(raw string) (any, error) {
	switch p.kind {
	case kindSelection:
		if !slices.Contains(p.choices, raw) {
			return nil, fmt.Errorf("invalid value for %s: '%s'; allowed values: %s", p.name, raw, strings.Join(p.choices, ", "))
		}
		return raw, nil
	case kindString:
		return raw, nil
	case kindInteger:
		n, err := strconv.Atoi(raw)
		if err != nil || n < p.min || n > p.max {
			return nil, fmt.Errorf("invalid value for %s: '%s'; must be an integer between %d and %d", p.name, raw, p.min, p.max)
		}
		return n, nil
	default:
		return nil, fmt.Errorf("unsupported schema type for %s", p.name)
	}
}

// @brief Encode one JSON value without HTML escaping.
// @satisfies REQ-016
func compact(v any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	// All callers pass parsed JSON or schema values.
	_ = enc.Encode(v)
	return strings.TrimSuffix(buf.String(), "\n")
}

// @brief Name the JSON type in a validation error.
// @satisfies REQ-023
func jsonType(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64, int:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	default:
		return "object"
	}
}

// @brief List valid configuration sections in schema order.
// @satisfies DES-010
func sectionNames() []string {
	var names []string
	for _, s := range schema {
		names = append(names, s.name)
	}
	return names
}

// @brief List valid parameter names for a section.
// @satisfies DES-010
func (s section) names() []string {
	var names []string
	for _, p := range s.params {
		names = append(names, p.name)
	}
	return names
}

// @brief List unexpected JSON keys in lexical order.
// @satisfies REQ-053
func unknown(obj object, valid []string) string {
	var extra []string
	for k := range obj {
		if !slices.Contains(valid, k) {
			extra = append(extra, k)
		}
	}
	if len(extra) == 0 {
		return ""
	}
	slices.Sort(extra)
	return "['" + strings.Join(extra, "', '") + "']"
}

// @brief Reject unknown members and invalid typed values.
// @satisfies DES-108 REQ-053
func validate(root object) error {
	if extra := unknown(root, sectionNames()); extra != "" {
		return fmt.Errorf("configuration sections mismatch; unknown sections: %s", extra)
	}
	for _, s := range schema {
		val, exists := root[s.name]
		if !exists {
			continue
		}
		branch, ok := val.(object)
		if !ok {
			return fmt.Errorf("section %s must be a JSON object; got %s", s.name, jsonType(val))
		}
		if extra := unknown(branch, s.names()); extra != "" {
			return fmt.Errorf("section %s parameters mismatch; unknown: %s", s.name, extra)
		}
		for _, p := range s.params {
			if value, present := branch[p.name]; present {
				if err := p.validateValue(s.name, value); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// @brief Remove default-valued parameters, normalize integers, and omit empty sections.
// @satisfies REQ-049 REQ-050 REQ-051 DES-101 DES-108
func prune(root object) {
	for _, s := range schema {
		if branch, ok := root[s.name].(object); ok {
			for _, p := range s.params {
				val, exists := branch[p.name]
				if !exists {
					continue
				}
				if p.isDefault(val) {
					delete(branch, p.name)
					continue
				}
				if p.kind == kindInteger {
					if n, ok := asInt(val); ok {
						branch[p.name] = n
					}
				}
			}
			if len(branch) == 0 {
				delete(root, s.name)
			}
		}
	}
}

// @brief Resolve stored overrides against schema defaults.
// @satisfies DES-108 REQ-016 REQ-053
func (s section) effective(root object) object {
	branch, _ := root[s.name].(object)
	values := object{}
	for _, p := range s.params {
		raw, present := branch[p.name]
		if !present {
			values[p.name] = p.def
			continue
		}
		switch p.kind {
		case kindSelection:
			if str, ok := raw.(string); ok && slices.Contains(p.choices, str) {
				values[p.name] = str
			} else {
				values[p.name] = p.def
			}
		case kindString:
			if str, ok := raw.(string); ok {
				values[p.name] = str
			} else {
				values[p.name] = p.def
			}
		case kindInteger:
			if n, ok := asInt(raw); ok && n >= p.min && n <= p.max {
				values[p.name] = n
			} else {
				values[p.name] = p.def
			}
		default:
			values[p.name] = p.def
		}
	}
	return values
}

// @brief Resolve a colon-separated section or parameter path.
// @satisfies REQ-022 DES-058
func resolve(path string) (*section, *parameter, error) {
	if path == "" {
		return nil, nil, fmt.Errorf("configuration path must not be empty")
	}
	parts := strings.Split(path, ":")
	if slices.Contains(parts, "") {
		return nil, nil, fmt.Errorf("invalid configuration path '%s': empty path token", path)
	}
	names := sectionNames()
	i := slices.Index(names, parts[0])
	if i < 0 {
		return nil, nil, fmt.Errorf("unknown configuration section '%s' in path '%s'; valid sections: %s", parts[0], path, strings.Join(names, ", "))
	}
	s := &schema[i]
	switch len(parts) {
	case 1:
		return s, nil, nil
	case 2:
		j := slices.Index(s.names(), parts[1])
		if j < 0 {
			return nil, nil, fmt.Errorf("unknown parameter '%s' in section %s; valid parameters: %s", parts[1], s.name, strings.Join(s.names(), ", "))
		}
		return s, &s.params[j], nil
	default:
		return nil, nil, fmt.Errorf("invalid configuration path '%s': the schema defines at most Section:Parameter; array, map, and index tokens are not part of this schema", path)
	}
}

// encoding/json silently replaces isolated UTF-16 surrogates. After the
// syntax check every escape is complete, including escaped backslashes.
// @brief Check paired UTF-16 escapes in syntactically valid JSON.
// @satisfies REQ-023
func validSurrogates(data []byte) bool {
	high := false
	for i := 0; i < len(data); i++ {
		if data[i] != '\\' || data[i+1] != 'u' {
			if high {
				return false
			}
			if data[i] == '\\' {
				i++
			}
			continue
		}
		code, _ := strconv.ParseUint(string(data[i+2:i+6]), 16, 16)
		if high != (code >= 0xdc00 && code <= 0xdfff) {
			return false
		}
		high = code >= 0xd800 && code <= 0xdbff
		i += 5
	}
	return !high
}

// @brief Decode a UTF-8 configuration document with an object root.
// @satisfies REQ-023
func load(path string, data []byte) (object, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("cannot read configuration file: stream did not contain valid UTF-8")
	}
	var payload any
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("invalid JSON in %s: %w", path, err)
	}
	if !validSurrogates(data) {
		return nil, fmt.Errorf("invalid JSON in %s: unpaired UTF-16 surrogate", path)
	}
	root, ok := payload.(object)
	if !ok {
		return nil, fmt.Errorf("configuration root must be a JSON object; got %s", jsonType(payload))
	}
	return root, nil
}

// @brief Read the check switch without initializing storage.
// @satisfies REQ-043 REQ-044
func checkDisabled(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	root, err := load(path, data)
	if err != nil {
		return false
	}
	branch, _ := root[checkSection].(object)
	return branch[disableCheck] == "yes"
}

// LoadServiceConfig reads, validates, and resolves the canonical service configuration.
// @brief Load and validate service runtime settings from the canonical JSON file.
// @details Treats a missing configuration file as an empty object with schema defaults; rejects invalid JSON, unknown keys, or invalid runtime settings.
// @param path Path to $HOME/.config/systemmonitor/config.json.
// @param home Resolved user home directory for fallback PID file resolution.
// @param xdgRuntimeDir Optional XDG_RUNTIME_DIR environment variable value.
// @return Validated service.Config or a descriptive error.
// @satisfies DES-058 DES-108 DES-119 DES-124 DES-133 DES-145 DES-166 REQ-053 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 REQ-064 REQ-074 REQ-075 REQ-076 REQ-077 REQ-089 REQ-090 REQ-099 REQ-100 REQ-107 REQ-123 REQ-152
func LoadServiceConfig(path, home, xdgRuntimeDir string) (service.Config, error) {
	root := object{}
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return service.Config{}, fmt.Errorf("cannot read configuration file: %w", err)
		}
	} else {
		root, err = load(path, data)
		if err != nil {
			return service.Config{}, err
		}
		if err := validate(root); err != nil {
			return service.Config{}, err
		}
	}

	svcSec, _, _ := resolve("service")
	httpSec, _, _ := resolve("http_server")
	restSec, _, _ := resolve("rest_server")
	monSec, _, _ := resolve("monitoring")
	alertSec, _, _ := resolve("alerting")
	dbSec, _, _ := resolve("database")
	autoSec, _, _ := resolve("auto_update")

	svcVals := svcSec.effective(root)
	httpVals := httpSec.effective(root)
	restVals := restSec.effective(root)
	monVals := monSec.effective(root)
	alertVals := alertSec.effective(root)
	dbVals := dbSec.effective(root)
	autoVals := autoSec.effective(root)

	httpHost := httpVals["host"].(string)
	httpPort := httpVals["port"].(int)
	corsOrigin := service.ResolveCORSOrigin(restVals["cors-origin"].(string), httpHost, httpPort)
	checksFile := service.ResolveChecksFile(monVals["checks-file"].(string), home)
	checksSpec, err := monitoring.LoadChecksFile(checksFile)
	if err != nil {
		return service.Config{}, err
	}

	cfg := service.Config{
		PIDFile:         service.ResolvePIDFile(svcVals["pid-file"].(string), home, xdgRuntimeDir),
		SyslogEnabled:   svcVals["syslog-enabled"].(string) == "yes",
		SyslogTag:       svcVals["syslog-tag"].(string),
		SyslogFacility:  svcVals["syslog-facility"].(string),
		ShutdownTimeout: time.Duration(svcVals["shutdown-timeout-sec"].(int)) * time.Second,
		HTTPHost:        httpHost,
		HTTPPort:        httpPort,
		CORSOrigin:      corsOrigin,
		Monitoring: monitoring.Config{
			PollInterval:         time.Duration(monVals["poll-interval-sec"].(int)) * time.Second,
			SystemctlEnabled:     monVals["systemctl-enabled"].(string) == "yes",
			ResourcesEnabled:     monVals["resources-enabled"].(string) == "yes",
			ResourcesInterval:    time.Duration(monVals["resources-interval-sec"].(int)) * time.Second,
			ChecksFile:           checksFile,
			Checks:               checksSpec,
			SystemdUnitsEnabled:  monVals["systemd-units-enabled"].(string) == "yes",
			SystemdUnitsInterval: time.Duration(monVals["systemd-units-interval-sec"].(int)) * time.Second,
			HTTPTLSEnabled:       monVals["http-tls-enabled"].(string) == "yes",
			HTTPTLSInterval:      time.Duration(monVals["http-tls-interval-sec"].(int)) * time.Second,
			DNSEnabled:           monVals["dns-enabled"].(string) == "yes",
			DNSInterval:          time.Duration(monVals["dns-interval-sec"].(int)) * time.Second,
			SocketsEnabled:       monVals["sockets-enabled"].(string) == "yes",
			SocketsInterval:      time.Duration(monVals["sockets-interval-sec"].(int)) * time.Second,
			NetworkEnabled:       monVals["network-enabled"].(string) == "yes",
			NetworkInterval:      time.Duration(monVals["network-interval-sec"].(int)) * time.Second,
			SysctlEnabled:        monVals["sysctl-enabled"].(string) == "yes",
			SysctlInterval:       time.Duration(monVals["sysctl-interval-sec"].(int)) * time.Second,
			DiskEnabled:          monVals["disk-enabled"].(string) == "yes",
			DiskInterval:         time.Duration(monVals["disk-interval-sec"].(int)) * time.Second,
			NTPEnabled:           monVals["ntp-enabled"].(string) == "yes",
			NTPInterval:          time.Duration(monVals["ntp-interval-sec"].(int)) * time.Second,
			FilesEnabled:         monVals["files-enabled"].(string) == "yes",
			FilesInterval:        time.Duration(monVals["files-interval-sec"].(int)) * time.Second,
			CertificatesEnabled:  monVals["certificates-enabled"].(string) == "yes",
			CertificatesInterval: time.Duration(monVals["certificates-interval-sec"].(int)) * time.Second,
			CertificatesWarnDays: monVals["certificates-warn-days"].(int),
		},
		Alerting: alerting.Config{
			Enabled:                 alertVals["enabled"].(string) == "yes",
			FailThreshold:           alertVals["fail-threshold"].(int),
			RecoveryThreshold:       alertVals["recovery-threshold"].(int),
			Cooldown:                time.Duration(alertVals["cooldown-sec"].(int)) * time.Second,
			RepeatInterval:          time.Duration(alertVals["repeat-interval-sec"].(int)) * time.Second,
			MaxNotificationsPerHour: alertVals["max-notifications-per-hour"].(int),
			PushoverToken:           alertVals["pushover-token"].(string),
			PushoverUser:            alertVals["pushover-user"].(string),
			PushoverPriority:        alertVals["pushover-priority"].(int),
			WebPushEnabled:          alertVals["web-push-enabled"].(string) == "yes",
			WebPushSubject:          alertVals["web-push-subject"].(string),
			WebPushStateFile:        service.ResolveWebPushStateFile(alertVals["web-push-state-file"].(string), home),
		},
		Database: storage.Config{
			Path:          service.ResolveDatabaseFile(dbVals["path"].(string), home),
			SaveInterval:  time.Duration(dbVals["save-interval-sec"].(int)) * time.Second,
			RetentionDays: dbVals["retention-days"].(int),
		},
		AutoUpdate: updater.Config{
			Enabled:       autoVals["enabled"].(string) == "yes",
			CheckInterval: time.Duration(autoVals["check-interval-sec"].(int)) * time.Second,
		},
	}
	if err := cfg.Validate(); err != nil {
		return service.Config{}, err
	}
	return cfg, nil
}

// @brief Sync a temporary file before replacing the configuration.
// @satisfies DES-014 REQ-017 REQ-018
func persist(path string, root object) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, "config.json.*.tmp")
	if err != nil {
		return fmt.Errorf("cannot prepare configuration write: %w", err)
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	err = enc.Encode(root)
	if old, e := os.Stat(path); e == nil && err == nil {
		err = f.Chmod(old.Mode().Perm())
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return fmt.Errorf("cannot persist configuration: %w", err)
	}
	if d, e := os.Open(dir); e == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// @brief Create absent configuration storage as an empty object.
// @satisfies REQ-052
func bootstrap(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return persist(path, object{})
	}
	return nil
}

// @brief Generate command examples from the configuration schema.
// @satisfies REQ-023
func usage(flag string) string {
	s := schema[0]
	p := s.params[0]
	path := s.name + ":" + p.name
	switch flag {
	case "--get":
		return fmt.Sprintf("'--get %s' or '--get %s'", s.name, path)
	case "--set":
		return fmt.Sprintf("'--set %s %v' or '--set %s %s'", path, p.def, s.name, compact(s.effective(nil)))
	case "--unset":
		return fmt.Sprintf("'--unset %s' or '--unset %s'", path, s.name)
	default:
		return fmt.Sprintf("'%s' or '%s %s'", flag, flag, s.name)
	}
}

// @brief Apply a set or reset operation and validate the sparse result.
// @satisfies DES-101 DES-108
func update(root object, s *section, p *parameter, values []string) error {
	branch, _ := root[s.name].(object)
	if len(values) == 0 {
		if p == nil {
			delete(root, s.name)
		} else {
			delete(branch, p.name)
		}
	} else if p == nil {
		var replacement any
		if err := json.Unmarshal([]byte(values[0]), &replacement); err != nil {
			return fmt.Errorf("value for section %s is not valid JSON: %w", s.name, err)
		}
		root[s.name] = replacement
	} else {
		parsed, err := p.parseCLIValue(values[0])
		if err != nil {
			return err
		}
		if branch == nil {
			branch = object{}
			root[s.name] = branch
		}
		branch[p.name] = parsed
	}
	prune(root)
	return validate(root)
}

// @brief Validate command arity and execute one configuration handler.
// @satisfies REQ-016 REQ-017 REQ-018 REQ-019 REQ-020 REQ-021 REQ-023
func configure(path, flag string, args []string, out io.Writer) error {
	display := flag == "--print" || flag == "--info"
	count := map[string]int{"--get": 1, "--set": 2, "--unset": 1}
	if display && len(args) > 1 || !display && len(args) != count[flag] {
		want := fmt.Sprintf("exactly %d", count[flag])
		if display {
			want = "0 or 1"
		}
		return fmt.Errorf("%s expects %s operand(s); usage examples: %s", flag, want, usage(flag))
	}
	if err := bootstrap(path); err != nil {
		return fmt.Errorf("cannot initialize configuration: %w", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot read configuration file: %w", err)
	}
	if flag == "--print-raw" {
		_, err = out.Write(data)
		return err
	}
	root, err := load(path, data)
	if err != nil {
		return err
	}
	if !display {
		if err = validate(root); err != nil {
			return err
		}
	}
	var s *section
	var p *parameter
	if len(args) > 0 {
		s, p, err = resolve(args[0])
		if err != nil {
			return err
		}
	}
	switch flag {
	case "--print", "--info":
		_, err = fmt.Fprint(out, render(root, s, p, flag == "--info"))
	case "--get":
		values := s.effective(root)
		if p != nil {
			_, err = fmt.Fprintln(out, compact(values[p.name]))
		} else {
			var fields []string
			for _, param := range s.params {
				fields = append(fields, compact(param.name)+": "+compact(values[param.name]))
			}
			_, err = fmt.Fprintf(out, "{%s}\n", strings.Join(fields, ", "))
		}
	default:
		if err = update(root, s, p, args[1:]); err == nil {
			err = persist(path, root)
		}
	}
	return err
}
