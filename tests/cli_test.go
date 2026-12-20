package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/cli"
)

const (
	program   = "systemmonitor"
	shortName = "sysmon"
	repo      = "Ogekuri/Linux-System-Monitor"
	module    = "github.com/" + repo
	setting   = "version_check:disable-version-check"
)

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func write(t *testing.T, path, value string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(value), 0644); err != nil {
		t.Fatal(err)
	}
}

func equal(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func contains(t *testing.T, text string, fragments ...string) {
	t.Helper()
	for _, s := range fragments {
		if !strings.Contains(text, s) {
			t.Fatalf("missing %q in %q", s, text)
		}
	}
}

func invoke(t *testing.T, status int, args ...string) string {
	t.Helper()
	var out, diagnostic bytes.Buffer
	got := cli.Run(args, &out, &diagnostic)
	if got != status {
		t.Fatalf("%v returned %d, want %d: %s %s", args, got, status, out.String(), diagnostic.String())
	}
	if status != 0 {
		equal(t, out.String(), "")
		contains(t, diagnostic.String(), "Error: ")
		return diagnostic.String()
	}
	equal(t, diagnostic.String(), "")
	return out.String()
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func isolate(t *testing.T) (config, cache string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("home", home)
	orig := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = orig })
	http.DefaultTransport = transport(func(req *http.Request) (*http.Response, error) {
		t.Fatalf("unexpected request %s", req.URL)
		return nil, nil
	})
	return filepath.Join(home, ".config", program, "config.json"), filepath.Join(home, ".cache", program, "check_version_idle-time.json")
}

func gated(t *testing.T) string {
	config, cache := isolate(t)
	write(t, cache, `{"idle_time_epoch":9999999999}`)
	return config
}

func help(t *testing.T) string {
	return strings.ReplaceAll(read(t, "testdata/help.txt"), "x.y.z", cli.Version)
}

// @satisfies TST-001 TST-014 TST-036 REQ-001 REQ-034 REQ-038 REQ-039
func TestHelpAndStandaloneModifiers(t *testing.T) {
	gated(t)
	for _, args := range [][]string{nil, {"--help"}, {"--force"}, {"--dev"}, {"--develop"}, {"unknown"}, {"--help", "--upgrade"}} {
		equal(t, invoke(t, 0, args...), help(t))
	}
}

// @satisfies TST-008 TST-009 TST-024 TST-074 TST-082 TST-086 TST-091 TST-095 REQ-019 REQ-020 REQ-107 REQ-123 REQ-133 REQ-142 REQ-148 DES-012 DES-013 DES-053 DES-054 DES-055 DES-056 DES-109
func TestConfigurationTrees(t *testing.T) {
	config := gated(t)
	for _, data := range []string{"{}", `{"obsolete":{"color":"red"}}`, `{"version_check":{"stale":true}}`} {
		write(t, config, data)
		for _, cmd := range []string{"print", "info"} {
			tree := invoke(t, 0, "--"+cmd)
			equal(t, tree, read(t, "testdata/"+cmd+".txt"))
			contains(t, tree,
				"├── version_check - [Path: version_check]",
				"├── service - [Path: service]",
				"├── http_server - [Path: http_server]",
				"├── rest_server - [Path: rest_server]",
				"├── monitoring - [Path: monitoring]",
				"├── alerting - [Path: alerting]",
				"├── database - [Path: database]",
				"└── auto_update - [Path: auto_update]",
				"\n│   └── disable-version-check",
				"\n│   └── cors-origin",
				"\n│   ├── systemctl-enabled",
				"\n│   ├── resources-interval-sec",
				"\n│   ├── dns-interval-sec",
				"\n│   ├── disk-interval-sec",
				"\n│   ├── files-interval-sec",
				"\n│   └── certificates-warn-days",
				"\n│   └── web-push-state-file",
				"\n│   └── retention-days",
				"\n    └── check-interval-sec",
				"\n        ╭",
				"\n        ╞",
				"\n        ├",
				"\n        ╰",
			)
			if strings.Contains(tree, "8081") || strings.Contains(tree, "rest_server:host") || strings.Contains(tree, "rest_server:port") {
				t.Fatalf("unexpected removed rest_server host/port in --%s output", cmd)
			}
			section := invoke(t, 0, "--"+cmd, "version_check")
			param := invoke(t, 0, "--"+cmd, setting)
			if !strings.HasPrefix(section, "version_check - ") || !strings.HasPrefix(param, "disable-version-check ") {
				t.Fatal(section, param)
			}
		}
	}
}

// @satisfies TST-010 TST-042 REQ-016 REQ-017 REQ-018 REQ-021 REQ-042 REQ-049 REQ-050 REQ-051 REQ-052 REQ-053 DES-101
func TestConfigurationRoundTrip(t *testing.T) {
	config := gated(t)
	equal(t, invoke(t, 0, "--get", setting), "\"no\"\n")
	equal(t, read(t, config), "{}\n")
	for _, reset := range [][]string{{"--set", setting, "no"}, {"--unset", setting}, {"--unset", "version_check"}, {"--set", "version_check", "{}"}} {
		equal(t, invoke(t, 0, "--set", setting, "yes"), "")
		equal(t, read(t, config), "{\n  \"version_check\": {\n    \"disable-version-check\": \"yes\"\n  }\n}\n")
		equal(t, invoke(t, 0, "--get", setting), "\"yes\"\n")
		equal(t, invoke(t, 0, "--get", "version_check"), "{\"disable-version-check\": \"yes\"}\n")
		contains(t, invoke(t, 0, "--print"), `"yes" (custom | default: "no")`)
		equal(t, invoke(t, 0, reset...), "")
		equal(t, invoke(t, 0, "--print-raw"), "{}\n")
	}
	write(t, config, " { \"version_check\": {} } ")
	equal(t, invoke(t, 0, "--print-raw"), " { \"version_check\": {} } ")
	equal(t, invoke(t, 0, "--get", setting), "\"no\"\n")
	invoke(t, 0, "--set", "version_check", `{"disable-version-check":"yes"}`)
	equal(t, invoke(t, 0, "--get", setting), "\"yes\"\n")
}

// @satisfies TST-010 TST-042 DES-014 REQ-021 REQ-022 REQ-023 REQ-053
func TestInvalidInputPreservesConfiguration(t *testing.T) {
	config := gated(t)
	write(t, config, "{}")
	for _, args := range [][]string{{"--get"}, {"--set", setting}, {"--unset", ""}, {"--get", "version_check:"}, {"--get", "Version_check"}, {"--get", "disable-version-check"}, {"--info", "version_check:made-up"}, {"--print", setting + ":0"}, {"--set", setting, "maybe"}, {"--set", "version_check", "false"}, {"--set", "version_check", `{"extra":1}`}, {"--set", "version_check", "{"}, {"--print-raw", "extra"}} {
		invoke(t, 1, args...)
		equal(t, read(t, config), "{}")
	}
	for _, bad := range []string{"{", "false", "null", "[]", "\xff", `{"extra":1}`, `{"version_check":null}`, `{"version_check":{"disable-version-check":false}}`, `{"version_check":{"disable-version-check":"\ud800"}}`} {
		write(t, config, bad)
		invoke(t, 1, "--get", setting)
		invoke(t, 1, "--unset", setting)
		equal(t, invoke(t, 0, "--print-raw"), bad)
	}
	write(t, config, `{"x":"\ud800"}`)
	invoke(t, 1, "--print")
	write(t, config, `{"x":"\ud800\udc00\\ud800"}`)
	invoke(t, 0, "--print")
}

type reply struct {
	status int
	body   string
}

func mockSources(t *testing.T, responses ...reply) {
	t.Helper()
	count := 0
	http.DefaultTransport = transport(func(req *http.Request) (*http.Response, error) {
		if count >= len(responses) {
			t.Fatalf("extra request: %s", req.URL)
		}
		equal(t, req.Header.Get("User-Agent"), program+"/"+cli.Version)
		deadline, ok := req.Context().Deadline()
		if !ok || time.Until(deadline) > 2*time.Second {
			t.Fatal("missing HTTP timeout")
		}
		switch req.URL.Host {
		case "proxy.golang.org":
			var path strings.Builder
			for _, c := range module {
				if c >= 'A' && c <= 'Z' {
					path.WriteByte('!')
				}
				path.WriteRune(c)
			}
			equal(t, req.URL.String(), "https://proxy.golang.org/"+strings.ToLower(path.String())+"/@latest")
		case "api.github.com":
			equal(t, req.URL.String(), "https://api.github.com/repos/"+repo+"/releases/latest")
		default:
			t.Fatalf("unexpected URL: %s", req.URL)
		}
		r := responses[count]
		count++
		return &http.Response{StatusCode: r.status, Body: io.NopCloser(strings.NewReader(r.body)), Header: make(http.Header)}, nil
	})
	t.Cleanup(func() {
		if count != len(responses) {
			t.Errorf("got %d requests, expected %d", count, len(responses))
		}
	})
}

func proxyReply(v string) reply { return reply{200, fmt.Sprintf(`{"Version":"v%s"}`, v)} }

func checkDelay(t *testing.T, path string, want int64) {
	t.Helper()
	var cache map[string]any
	if err := json.Unmarshal([]byte(read(t, path)), &cache); err != nil || len(cache) != 4 {
		t.Fatalf("cache: %v %v", cache, err)
	}
	for _, field := range []string{"last_check", "idle_time"} {
		stamp := int64(cache[field+"_epoch"].(float64))
		equal(t, cache[field+"_human"].(string), time.Unix(stamp, 0).UTC().Format(time.RFC3339))
	}
	if got := int64(cache["idle_time_epoch"].(float64) - cache["last_check_epoch"].(float64)); got != want {
		t.Fatalf("delay %d, want %d", got, want)
	}
}

// @satisfies TST-005 TST-006 TST-007 TST-011 TST-025 TST-028 TST-037 REQ-007 REQ-008 REQ-009 REQ-010 REQ-011 REQ-012 REQ-013 REQ-014 REQ-015 REQ-026 REQ-040 REQ-041 REQ-044 REQ-047
func TestVersionGate(t *testing.T) {
	config, cache := isolate(t)
	newer := cli.Version + ".1rc1"
	mockSources(t, proxyReply(newer), proxyReply(cli.Version), proxyReply("0.0"), reply{503, ""})
	equal(t, invoke(t, 0, "--help"), "\x1b[92mNew version available: "+newer+" (installed version: "+cli.Version+")\x1b[0m\n"+help(t))
	checkDelay(t, cache, 3600)
	equal(t, invoke(t, 0), help(t))
	for _, cfg := range []string{"{", `{"version_check":{"disable-version-check":"no"}}`} {
		write(t, config, cfg)
		write(t, cache, `{"idle_time_epoch":1}`)
		equal(t, invoke(t, 0), help(t))
		checkDelay(t, cache, 3600)
	}
	write(t, config, "[]")
	write(t, cache, "invalid")
	equal(t, invoke(t, 0), "\x1b[91mVersion check failed: HTTP 503 Service Unavailable\x1b[0m\n"+help(t))
	checkDelay(t, cache, 86400)
}

// @satisfies TST-002 TST-013 TST-025 TST-026 REQ-002 REQ-027 REQ-028 REQ-029 REQ-030 REQ-031 REQ-043 REQ-045
func TestReportBypassesDisableAndCache(t *testing.T) {
	config, cache := isolate(t)
	write(t, config, `{"version_check":{"disable-version-check":"yes"}}`)
	equal(t, invoke(t, 0), help(t))
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Fatal("disabled check wrote cache")
	}
	write(t, cache, `{"idle_time_epoch":9999999999}`)
	gh := reply{200, `{"tag_name":"v3.2.1"}`}
	mockSources(t, proxyReply("2.0.0"), gh, reply{429, ""}, gh, proxyReply("2.0.0"), reply{503, ""}, reply{200, "{}"}, reply{200, "{"})
	first := "Current Installed  : " + cli.Version + "\n"
	equal(t, invoke(t, 0, "--ver", "--help"), first+"Latest @ Go proxy  : 2.0.0\nLatest @ GitHub    : 3.2.1\n")
	checkDelay(t, cache, 3600)
	contains(t, invoke(t, 0, "--version"), "\x1b[91mVersion check failed @ Go proxy: HTTP 429 Too Many Requests\x1b[0m", first, "Latest @ Go proxy  : unknown (HTTP 429 Too Many Requests)", "Latest @ GitHub    : 3.2.1")
	checkDelay(t, cache, 86400)
	contains(t, invoke(t, 0, "--ver"), "\x1b[91mVersion check failed @ GitHub:", "Latest @ GitHub    : unknown (HTTP 503 Service Unavailable)")
	checkDelay(t, cache, 3600)
	contains(t, invoke(t, 0, "--ver"), "response misses Version", "GitHub response is not valid JSON")
	checkDelay(t, cache, 86400)
}

// @satisfies TST-027 REQ-046
func TestCacheWriteFailure(t *testing.T) {
	_, cache := isolate(t)
	write(t, filepath.Dir(cache), "occupied")
	mockSources(t, proxyReply(cli.Version))
	equal(t, invoke(t, 0), help(t))
}

// @satisfies TST-044 DES-108 DES-109 DES-119 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 CTN-017
func TestServiceConfigurationSchemaAndBounds(t *testing.T) {
	config := gated(t)

	// Default reads across all canonical sections (single shared port under http_server; rest_server holds cors-origin only).
	equal(t, invoke(t, 0, "--get", "service:pid-file"), "\"\"\n")
	equal(t, invoke(t, 0, "--get", "service:syslog-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "service:syslog-tag"), "\"systemmonitor\"\n")
	equal(t, invoke(t, 0, "--get", "service:syslog-facility"), "\"daemon\"\n")
	equal(t, invoke(t, 0, "--get", "service:shutdown-timeout-sec"), "15\n")
	equal(t, invoke(t, 0, "--get", "http_server:host"), "\"127.0.0.1\"\n")
	equal(t, invoke(t, 0, "--get", "http_server:port"), "8080\n")
	equal(t, invoke(t, 0, "--get", "rest_server:cors-origin"), "\"\"\n")
	equal(t, invoke(t, 0, "--get", "rest_server"), "{\"cors-origin\": \"\"}\n")

	// Set non-default Selection, String, and Integer values and verify persistence.
	equal(t, invoke(t, 0, "--set", "service:syslog-enabled", "no"), "")
	equal(t, invoke(t, 0, "--set", "service:syslog-facility", "local3"), "")
	equal(t, invoke(t, 0, "--set", "service:syslog-tag", "sysmon-custom"), "")
	equal(t, invoke(t, 0, "--set", "service:shutdown-timeout-sec", "30"), "")
	equal(t, invoke(t, 0, "--set", "http_server:host", "127.0.0.2"), "")
	equal(t, invoke(t, 0, "--set", "http_server:port", "9080"), "")
	equal(t, invoke(t, 0, "--set", "rest_server:cors-origin", "http://localhost:9080"), "")

	equal(t, invoke(t, 0, "--get", "service:shutdown-timeout-sec"), "30\n")
	equal(t, invoke(t, 0, "--get", "http_server:host"), "\"127.0.0.2\"\n")
	equal(t, invoke(t, 0, "--get", "http_server:port"), "9080\n")
	contains(t, invoke(t, 0, "--print", "http_server:port"), "port = 9080 (custom | default: 8080)")
	contains(t, invoke(t, 0, "--info", "http_server:port"), "[Integer: 1024..65535]", "Set cmd : --set http_server:port 8080")
	contains(t, invoke(t, 0, "--info", "service:pid-file"), "[String]", `Set cmd : --set service:pid-file ""`)

	// Boundary rejections and removed rest_server:host / rest_server:port rejections preserve configuration.
	before := read(t, config)
	for _, bad := range [][]string{
		{"--set", "service:shutdown-timeout-sec", "0"},
		{"--set", "service:shutdown-timeout-sec", "301"},
		{"--set", "service:shutdown-timeout-sec", "abc"},
		{"--set", "service:syslog-facility", "kern"},
		{"--set", "http_server:port", "80"},
		{"--set", "http_server:port", "70000"},
		{"--get", "rest_server:host"},
		{"--get", "rest_server:port"},
		{"--set", "rest_server:host", "127.0.0.1"},
		{"--set", "rest_server:port", "8081"},
		{"--set", "rest_server", `{"host":"127.0.0.1"}`},
		{"--set", "rest_server", `{"port":8081}`},
		{"--set", "http_server", `{"port":8080.5}`},
		{"--set", "http_server", `{"host":123}`},
	} {
		invoke(t, 1, bad...)
		equal(t, read(t, config), before)
	}

	// Default pruning back to {}.
	for _, reset := range [][]string{
		{"--set", "service:syslog-enabled", "yes"},
		{"--set", "service:syslog-facility", "daemon"},
		{"--set", "service:syslog-tag", "systemmonitor"},
		{"--set", "service:shutdown-timeout-sec", "15"},
		{"--set", "http_server:host", "127.0.0.1"},
		{"--set", "http_server:port", "8080"},
		{"--set", "rest_server:cors-origin", ""},
	} {
		equal(t, invoke(t, 0, reset...), "")
	}
	equal(t, invoke(t, 0, "--print-raw"), "{}\n")

	// Resolve defaults via LoadServiceConfig (XDG_RUNTIME_DIR vs fallback, single shared endpoint, auto CORS, unknown key rejection).
	home := filepath.Dir(filepath.Dir(filepath.Dir(config)))
	cfg1, err := cli.LoadServiceConfig(config, home, "/run/user/1000")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, cfg1.PIDFile, "/run/user/1000/systemmonitor.pid")
	equal(t, cfg1.ListenAddr(), "127.0.0.1:8080")
	equal(t, cfg1.CORSOrigin, "http://127.0.0.1:8080")

	cfg2, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, cfg2.PIDFile, filepath.Join(home, ".local", "state", "systemmonitor", "systemmonitor.pid"))

	write(t, config, `{"rest_server":{"port":8081}}`)
	if _, err := cli.LoadServiceConfig(config, home, ""); err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("expected unknown rest_server:port error, got %v", err)
	}
}

// @satisfies TST-053 REQ-007 REQ-060
func TestServeSkipsAutomaticVersionCheck(t *testing.T) {
	config, cache := isolate(t)
	// isolate() fails the test if any HTTP request is made via http.DefaultTransport.
	// Configure an empty listen host so --serve exits 1 immediately during config validation.
	write(t, config, `{"http_server":{"host":""}}`)
	errOut := invoke(t, 1, "--serve")
	contains(t, errOut, "http_server:host must not be empty")
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Fatalf("expected --serve to skip version check and not create cache %s", cache)
	}
}

// @satisfies TST-055 CTN-021 REQ-074 REQ-075 REQ-076 REQ-077 DES-108 DES-109
func TestMonitoringAndAlertingConfigurationSchema(t *testing.T) {
	config := gated(t)

	// Verify defaults across monitoring and alerting sections.
	equal(t, invoke(t, 0, "--get", "monitoring:poll-interval-sec"), "15\n")
	equal(t, invoke(t, 0, "--get", "monitoring:systemctl-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "alerting:enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "alerting:fail-threshold"), "3\n")
	equal(t, invoke(t, 0, "--get", "alerting:recovery-threshold"), "2\n")
	equal(t, invoke(t, 0, "--get", "alerting:cooldown-sec"), "300\n")
	equal(t, invoke(t, 0, "--get", "alerting:repeat-interval-sec"), "3600\n")
	equal(t, invoke(t, 0, "--get", "alerting:max-notifications-per-hour"), "20\n")
	equal(t, invoke(t, 0, "--get", "alerting:pushover-token"), "\"\"\n")
	equal(t, invoke(t, 0, "--get", "alerting:pushover-user"), "\"\"\n")
	equal(t, invoke(t, 0, "--get", "alerting:pushover-priority"), "0\n")

	// Set non-default values including negative integers (-1, -2) and emergency priority (2).
	equal(t, invoke(t, 0, "--set", "monitoring:poll-interval-sec", "30"), "")
	equal(t, invoke(t, 0, "--set", "monitoring:systemctl-enabled", "no"), "")
	equal(t, invoke(t, 0, "--set", "alerting:enabled", "no"), "")
	equal(t, invoke(t, 0, "--set", "alerting:fail-threshold", "5"), "")
	equal(t, invoke(t, 0, "--set", "alerting:recovery-threshold", "4"), "")
	equal(t, invoke(t, 0, "--set", "alerting:cooldown-sec", "0"), "")
	equal(t, invoke(t, 0, "--set", "alerting:repeat-interval-sec", "0"), "")
	equal(t, invoke(t, 0, "--set", "alerting:max-notifications-per-hour", "50"), "")
	equal(t, invoke(t, 0, "--set", "alerting:pushover-token", "tok-sample"), "")
	equal(t, invoke(t, 0, "--set", "alerting:pushover-user", "usr-sample"), "")
	equal(t, invoke(t, 0, "--set", "alerting:pushover-priority", "-2"), "")
	equal(t, invoke(t, 0, "--get", "alerting:pushover-priority"), "-2\n")
	equal(t, invoke(t, 0, "--set", "alerting:pushover-priority", "-1"), "")
	equal(t, invoke(t, 0, "--get", "alerting:pushover-priority"), "-1\n")
	equal(t, invoke(t, 0, "--set", "alerting:pushover-priority", "2"), "")
	equal(t, invoke(t, 0, "--get", "alerting:pushover-priority"), "2\n")

	contains(t, invoke(t, 0, "--print", "alerting:pushover-priority"), "pushover-priority = 2 (custom | default: 0)")
	contains(t, invoke(t, 0, "--info", "alerting:pushover-priority"), "[Integer: -2..2]", "Set cmd : --set alerting:pushover-priority 0")

	// Verify LoadServiceConfig maps all monitoring and alerting overrides accurately.
	home := filepath.Dir(filepath.Dir(filepath.Dir(config)))
	cfg, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Monitoring.PollInterval != 30*time.Second || cfg.Monitoring.SystemctlEnabled {
		t.Fatalf("unexpected monitoring config: %+v", cfg.Monitoring)
	}
	if cfg.Alerting.Enabled || cfg.Alerting.FailThreshold != 5 || cfg.Alerting.RecoveryThreshold != 4 ||
		cfg.Alerting.Cooldown != 0 || cfg.Alerting.RepeatInterval != 0 ||
		cfg.Alerting.MaxNotificationsPerHour != 50 || cfg.Alerting.PushoverToken != "tok-sample" ||
		cfg.Alerting.PushoverUser != "usr-sample" || cfg.Alerting.PushoverPriority != 2 {
		t.Fatalf("unexpected alerting config: %+v", cfg.Alerting)
	}

	// Verify boundary and unknown-parameter rejections preserve stored config.
	before := read(t, config)
	for _, bad := range [][]string{
		{"--set", "monitoring:poll-interval-sec", "0"},
		{"--set", "monitoring:poll-interval-sec", "3601"},
		{"--set", "monitoring:systemctl-enabled", "maybe"},
		{"--set", "alerting:enabled", "true"},
		{"--set", "alerting:fail-threshold", "0"},
		{"--set", "alerting:fail-threshold", "101"},
		{"--set", "alerting:recovery-threshold", "0"},
		{"--set", "alerting:recovery-threshold", "101"},
		{"--set", "alerting:cooldown-sec", "-1"},
		{"--set", "alerting:cooldown-sec", "86401"},
		{"--set", "alerting:repeat-interval-sec", "-1"},
		{"--set", "alerting:repeat-interval-sec", "86401"},
		{"--set", "alerting:max-notifications-per-hour", "0"},
		{"--set", "alerting:max-notifications-per-hour", "1001"},
		{"--set", "alerting:pushover-priority", "-3"},
		{"--set", "alerting:pushover-priority", "3"},
		{"--set", "alerting:pushover-url", "https://example.invalid"},
		{"--get", "alerting:pushover-url"},
	} {
		invoke(t, 1, bad...)
		equal(t, read(t, config), before)
	}

	// Unset both sections and verify default pruning collapses file to {}.
	equal(t, invoke(t, 0, "--unset", "monitoring"), "")
	equal(t, invoke(t, 0, "--unset", "alerting"), "")
	equal(t, invoke(t, 0, "--print-raw"), "{}\n")
}

// @satisfies TST-063 REQ-089 REQ-090 DES-108 DES-109
func TestWebPushConfigurationSchema(t *testing.T) {
	config := gated(t)
	home := filepath.Dir(filepath.Dir(filepath.Dir(config)))

	// Verify Web Push defaults via CLI and LoadServiceConfig.
	equal(t, invoke(t, 0, "--get", "alerting:web-push-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "alerting:web-push-subject"), "\"mailto:systemmonitor@localhost\"\n")
	equal(t, invoke(t, 0, "--get", "alerting:web-push-state-file"), "\"\"\n")

	defCfg, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatal(err)
	}
	if !defCfg.Alerting.WebPushEnabled {
		t.Fatal("expected WebPushEnabled=true by default")
	}
	equal(t, defCfg.Alerting.WebPushSubject, "mailto:systemmonitor@localhost")
	equal(t, defCfg.Alerting.WebPushStateFile, filepath.Join(home, ".local", "state", "systemmonitor", "webpush.json"))

	// Set custom Web Push overrides and verify --print, --info, and LoadServiceConfig mapping.
	customState := filepath.Join(home, "custom-webpush.json")
	equal(t, invoke(t, 0, "--set", "alerting:web-push-enabled", "no"), "")
	equal(t, invoke(t, 0, "--set", "alerting:web-push-subject", "mailto:ops@example.com"), "")
	equal(t, invoke(t, 0, "--set", "alerting:web-push-state-file", customState), "")

	contains(t, invoke(t, 0, "--print", "alerting:web-push-enabled"), `web-push-enabled = "no" (custom | default: "yes")`)
	contains(t, invoke(t, 0, "--info", "alerting:web-push-state-file"), "webpush.json")

	customCfg, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatal(err)
	}
	if customCfg.Alerting.WebPushEnabled {
		t.Fatal("expected WebPushEnabled=false after override")
	}
	equal(t, customCfg.Alerting.WebPushSubject, "mailto:ops@example.com")
	equal(t, customCfg.Alerting.WebPushStateFile, customState)

	// Invalid selection rejected without corrupting config; invalid subject scheme rejected by LoadServiceConfig.
	before := read(t, config)
	invoke(t, 1, "--set", "alerting:web-push-enabled", "maybe")
	equal(t, read(t, config), before)

	equal(t, invoke(t, 0, "--set", "alerting:web-push-subject", "ftp://invalid.example"), "")
	if _, err := cli.LoadServiceConfig(config, home, ""); err == nil {
		t.Fatal("expected LoadServiceConfig error for invalid web-push-subject scheme")
	}

	// Unsetting restores schema defaults and prunes config back to empty object.
	equal(t, invoke(t, 0, "--unset", "alerting"), "")
	equal(t, invoke(t, 0, "--print-raw"), "{}\n")
}

// @satisfies TST-070 REQ-099 REQ-100 DES-108 DES-109
func TestDatabaseConfigurationSchema(t *testing.T) {
	config := gated(t)
	home := filepath.Dir(filepath.Dir(filepath.Dir(config)))

	// Verify database schema defaults via CLI and LoadServiceConfig.
	equal(t, invoke(t, 0, "--get", "database:path"), "\"\"\n")
	equal(t, invoke(t, 0, "--get", "database:save-interval-sec"), "60\n")
	equal(t, invoke(t, 0, "--get", "database:retention-days"), "30\n")

	defCfg, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, defCfg.Database.Path, filepath.Join(home, ".local", "state", "systemmonitor", "monitoring.db.gz"))
	if defCfg.Database.SaveInterval != 60*time.Second {
		t.Fatalf("expected default SaveInterval 60s, got %v", defCfg.Database.SaveInterval)
	}
	if defCfg.Database.RetentionDays != 30 {
		t.Fatalf("expected default RetentionDays 30, got %d", defCfg.Database.RetentionDays)
	}

	// Set custom database overrides and verify --print, --info, and LoadServiceConfig mapping.
	customDB := filepath.Join(home, "custom-monitoring.db.gz")
	equal(t, invoke(t, 0, "--set", "database:path", customDB), "")
	equal(t, invoke(t, 0, "--set", "database:save-interval-sec", "120"), "")
	equal(t, invoke(t, 0, "--set", "database:retention-days", "90"), "")

	contains(t, invoke(t, 0, "--print", "database:save-interval-sec"), "save-interval-sec = 120 (custom | default: 60)")
	contains(t, invoke(t, 0, "--print", "database:retention-days"), "retention-days = 90 (custom | default: 30)")
	contains(t, invoke(t, 0, "--info", "database:path"), "monitoring.db.gz")
	contains(t, invoke(t, 0, "--info", "database:save-interval-sec"), "[Integer: 1..86400]", "Set cmd : --set database:save-interval-sec 60")
	contains(t, invoke(t, 0, "--info", "database:retention-days"), "[Integer: 1..3650]", "Set cmd : --set database:retention-days 30")

	customCfg, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, customCfg.Database.Path, customDB)
	if customCfg.Database.SaveInterval != 120*time.Second || customCfg.Database.RetentionDays != 90 {
		t.Fatalf("unexpected custom database config: %+v", customCfg.Database)
	}

	// Verify out-of-range integer values and unknown parameters are rejected without mutating config.
	before := read(t, config)
	for _, bad := range [][]string{
		{"--set", "database:save-interval-sec", "0"},
		{"--set", "database:save-interval-sec", "86401"},
		{"--set", "database:save-interval-sec", "fast"},
		{"--set", "database:retention-days", "0"},
		{"--set", "database:retention-days", "3651"},
		{"--set", "database:retention-days", "-5"},
		{"--get", "database:unknown-key"},
	} {
		invoke(t, 1, bad...)
		equal(t, read(t, config), before)
	}

	// Unsetting restores schema defaults and prunes config back to empty object.
	equal(t, invoke(t, 0, "--unset", "database"), "")
	equal(t, invoke(t, 0, "--print-raw"), "{}\n")
}

// @satisfies TST-074 REQ-107 DES-108 DES-109
func TestResourcesMonitoringConfigurationSchema(t *testing.T) {
	config := gated(t)
	home := filepath.Dir(filepath.Dir(filepath.Dir(config)))

	// Verify resources monitoring schema defaults via CLI and LoadServiceConfig.
	equal(t, invoke(t, 0, "--get", "monitoring:resources-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:resources-interval-sec"), "10\n")

	defCfg, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatal(err)
	}
	if !defCfg.Monitoring.ResourcesEnabled {
		t.Fatal("expected ResourcesEnabled=true by default")
	}
	if defCfg.Monitoring.ResourcesInterval != 10*time.Second {
		t.Fatalf("expected default ResourcesInterval 10s, got %v", defCfg.Monitoring.ResourcesInterval)
	}

	// Set custom overrides and verify --print, --info, and LoadServiceConfig mapping.
	equal(t, invoke(t, 0, "--set", "monitoring:resources-enabled", "no"), "")
	equal(t, invoke(t, 0, "--set", "monitoring:resources-interval-sec", "30"), "")

	contains(t, invoke(t, 0, "--print", "monitoring:resources-enabled"), `resources-enabled = "no" (custom | default: "yes")`)
	contains(t, invoke(t, 0, "--print", "monitoring:resources-interval-sec"), "resources-interval-sec = 30 (custom | default: 10)")
	contains(t, invoke(t, 0, "--info", "monitoring:resources-enabled"), "[Selection: 2 allowed values]", "Set cmd : --set monitoring:resources-enabled yes")
	contains(t, invoke(t, 0, "--info", "monitoring:resources-interval-sec"), "[Integer: 1..3600]", "Set cmd : --set monitoring:resources-interval-sec 10")

	customCfg, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatal(err)
	}
	if customCfg.Monitoring.ResourcesEnabled {
		t.Fatal("expected ResourcesEnabled=false after override")
	}
	if customCfg.Monitoring.ResourcesInterval != 30*time.Second {
		t.Fatalf("expected custom ResourcesInterval 30s, got %v", customCfg.Monitoring.ResourcesInterval)
	}

	// Verify boundary values (1 and 3600) succeed.
	equal(t, invoke(t, 0, "--set", "monitoring:resources-interval-sec", "1"), "")
	equal(t, invoke(t, 0, "--get", "monitoring:resources-interval-sec"), "1\n")
	equal(t, invoke(t, 0, "--set", "monitoring:resources-interval-sec", "3600"), "")
	equal(t, invoke(t, 0, "--get", "monitoring:resources-interval-sec"), "3600\n")

	// Verify out-of-range and invalid selection values are rejected without mutating config.
	before := read(t, config)
	for _, bad := range [][]string{
		{"--set", "monitoring:resources-enabled", "maybe"},
		{"--set", "monitoring:resources-enabled", "true"},
		{"--set", "monitoring:resources-interval-sec", "0"},
		{"--set", "monitoring:resources-interval-sec", "-5"},
		{"--set", "monitoring:resources-interval-sec", "3601"},
		{"--set", "monitoring:resources-interval-sec", "fast"},
	} {
		invoke(t, 1, bad...)
		equal(t, read(t, config), before)
	}

	// Verify service.Config.Validate() rejects negative and >3600s resources intervals.
	badNeg := customCfg
	badNeg.Monitoring.ResourcesInterval = -1 * time.Second
	if err := badNeg.Validate(); err == nil {
		t.Fatal("expected Validate error for negative ResourcesInterval")
	}
	badHigh := customCfg
	badHigh.Monitoring.ResourcesInterval = 3601 * time.Second
	if err := badHigh.Validate(); err == nil {
		t.Fatal("expected Validate error for ResourcesInterval > 3600s")
	}

	// Unsetting restores schema defaults and prunes config back to empty object.
	equal(t, invoke(t, 0, "--unset", "monitoring"), "")
	equal(t, invoke(t, 0, "--print-raw"), "{}\n")
}

// @satisfies TST-082 TST-008 CTN-023 REQ-123 DES-108 DES-109
func TestAutoUpdateConfigurationSchema(t *testing.T) {
	config := gated(t)
	home := filepath.Dir(filepath.Dir(filepath.Dir(config)))

	// Verify auto_update schema defaults via CLI and LoadServiceConfig without altering version_check.
	equal(t, invoke(t, 0, "--get", "auto_update:enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "auto_update:check-interval-sec"), "300\n")
	equal(t, invoke(t, 0, "--get", "version_check:disable-version-check"), "\"no\"\n")

	defCfg, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatal(err)
	}
	if !defCfg.AutoUpdate.Enabled {
		t.Fatal("expected AutoUpdate.Enabled=true by default")
	}
	if defCfg.AutoUpdate.CheckInterval != 300*time.Second {
		t.Fatalf("expected default AutoUpdate.CheckInterval 300s, got %v", defCfg.AutoUpdate.CheckInterval)
	}

	// Set custom overrides and verify --print, --info, sparse persistence, and LoadServiceConfig mapping.
	equal(t, invoke(t, 0, "--set", "auto_update:enabled", "no"), "")
	equal(t, invoke(t, 0, "--set", "auto_update:check-interval-sec", "900"), "")

	contains(t, invoke(t, 0, "--print", "auto_update:enabled"), `enabled = "no" (custom | default: "yes")`)
	contains(t, invoke(t, 0, "--print", "auto_update:check-interval-sec"), "check-interval-sec = 900 (custom | default: 300)")
	contains(t, invoke(t, 0, "--info", "auto_update:enabled"), "[Selection: 2 allowed values]", "Set cmd : --set auto_update:enabled yes")
	contains(t, invoke(t, 0, "--info", "auto_update:check-interval-sec"), "[Integer: 60..86400]", "Set cmd : --set auto_update:check-interval-sec 300")

	customCfg, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatal(err)
	}
	if customCfg.AutoUpdate.Enabled {
		t.Fatal("expected AutoUpdate.Enabled=false after override")
	}
	if customCfg.AutoUpdate.CheckInterval != 900*time.Second {
		t.Fatalf("expected custom AutoUpdate.CheckInterval 900s, got %v", customCfg.AutoUpdate.CheckInterval)
	}

	// Verify boundary values (60 and 86400) succeed.
	equal(t, invoke(t, 0, "--set", "auto_update:check-interval-sec", "60"), "")
	equal(t, invoke(t, 0, "--get", "auto_update:check-interval-sec"), "60\n")
	equal(t, invoke(t, 0, "--set", "auto_update:check-interval-sec", "86400"), "")
	equal(t, invoke(t, 0, "--get", "auto_update:check-interval-sec"), "86400\n")

	// Verify out-of-range and invalid values are rejected without mutating config.
	before := read(t, config)
	for _, bad := range [][]string{
		{"--set", "auto_update:enabled", "maybe"},
		{"--set", "auto_update:enabled", "true"},
		{"--set", "auto_update:check-interval-sec", "59"},
		{"--set", "auto_update:check-interval-sec", "0"},
		{"--set", "auto_update:check-interval-sec", "-60"},
		{"--set", "auto_update:check-interval-sec", "86401"},
		{"--set", "auto_update:check-interval-sec", "fast"},
		{"--get", "auto_update:unknown-key"},
	} {
		invoke(t, 1, bad...)
		equal(t, read(t, config), before)
	}

	// Verify service.Config.Validate() rejects negative, <60s, and >86400s intervals.
	badNeg := customCfg
	badNeg.AutoUpdate.CheckInterval = -1 * time.Second
	if err := badNeg.Validate(); err == nil {
		t.Fatal("expected Validate error for negative AutoUpdate.CheckInterval")
	}
	badLow := customCfg
	badLow.AutoUpdate.CheckInterval = 59 * time.Second
	if err := badLow.Validate(); err == nil {
		t.Fatal("expected Validate error for AutoUpdate.CheckInterval < 60s")
	}
	badHigh := customCfg
	badHigh.AutoUpdate.CheckInterval = 86401 * time.Second
	if err := badHigh.Validate(); err == nil {
		t.Fatal("expected Validate error for AutoUpdate.CheckInterval > 86400s")
	}

	// Unsetting restores schema defaults and prunes config back to empty object.
	equal(t, invoke(t, 0, "--unset", "auto_update"), "")
	equal(t, invoke(t, 0, "--print-raw"), "{}\n")
}

// @satisfies TST-086 REQ-133 REQ-134 DES-150
func TestMonitoringChecksConfigurationCLI(t *testing.T) {
	config := gated(t)
	home := filepath.Dir(filepath.Dir(filepath.Dir(config)))

	// Verify defaults for new monitoring parameters.
	equal(t, invoke(t, 0, "--get", "monitoring:checks-file"), "\"\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:systemd-units-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:systemd-units-interval-sec"), "15\n")
	equal(t, invoke(t, 0, "--get", "monitoring:http-tls-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:http-tls-interval-sec"), "30\n")
	equal(t, invoke(t, 0, "--get", "monitoring:dns-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:dns-interval-sec"), "30\n")

	// Missing checks file loads cleanly as an empty ChecksSpec with canonical default path.
	cfg, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatalf("LoadServiceConfig with absent checks file failed: %v", err)
	}
	equal(t, cfg.Monitoring.ChecksFile, filepath.Join(home, ".config", "systemmonitor", "checks.json"))
	if len(cfg.Monitoring.Checks.SystemdUnits) != 0 || len(cfg.Monitoring.Checks.HTTPTLS) != 0 || len(cfg.Monitoring.Checks.DNS) != 0 {
		t.Fatalf("expected empty checks spec when checks.json absent, got %+v", cfg.Monitoring.Checks)
	}

	// Custom checks file path and per-module overrides load via LoadServiceConfig.
	customChecks := filepath.Join(t.TempDir(), "custom-checks.json")
	write(t, customChecks, `{
		"systemd_units": [{"unit": "nginx.service"}],
		"http_tls": [{"name": "local", "url": "http://127.0.0.1:18081/healthz"}],
		"dns": [{"name": "stub", "query": "example.com"}]
	}`)
	equal(t, invoke(t, 0, "--set", "monitoring:checks-file", customChecks), "")
	equal(t, invoke(t, 0, "--set", "monitoring:systemd-units-enabled", "no"), "")
	equal(t, invoke(t, 0, "--set", "monitoring:systemd-units-interval-sec", "45"), "")
	equal(t, invoke(t, 0, "--set", "monitoring:http-tls-interval-sec", "60"), "")
	equal(t, invoke(t, 0, "--set", "monitoring:dns-interval-sec", "20"), "")

	loaded, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatalf("LoadServiceConfig with valid custom checks failed: %v", err)
	}
	equal(t, loaded.Monitoring.ChecksFile, customChecks)
	if loaded.Monitoring.SystemdUnitsEnabled {
		t.Fatal("expected SystemdUnitsEnabled=false")
	}
	if loaded.Monitoring.SystemdUnitsInterval != 45*time.Second {
		t.Fatalf("expected SystemdUnitsInterval=45s, got %v", loaded.Monitoring.SystemdUnitsInterval)
	}
	if loaded.Monitoring.HTTPTLSInterval != 60*time.Second {
		t.Fatalf("expected HTTPTLSInterval=60s, got %v", loaded.Monitoring.HTTPTLSInterval)
	}
	if loaded.Monitoring.DNSInterval != 20*time.Second {
		t.Fatalf("expected DNSInterval=20s, got %v", loaded.Monitoring.DNSInterval)
	}
	if len(loaded.Monitoring.Checks.SystemdUnits) != 1 || len(loaded.Monitoring.Checks.HTTPTLS) != 1 || len(loaded.Monitoring.Checks.DNS) != 1 {
		t.Fatalf("expected 1 check per section, got %+v", loaded.Monitoring.Checks)
	}

	// Invalid checks JSON (unknown field) causes LoadServiceConfig to fail closed.
	write(t, customChecks, `{"unknown_section": []}`)
	if _, err := cli.LoadServiceConfig(config, home, ""); err == nil {
		t.Fatal("expected LoadServiceConfig to reject unknown field in checks.json")
	}

	// Invalid CLI bounds rejected without mutating config.
	before := read(t, config)
	for _, bad := range [][]string{
		{"--set", "monitoring:systemd-units-enabled", "maybe"},
		{"--set", "monitoring:systemd-units-interval-sec", "0"},
		{"--set", "monitoring:http-tls-interval-sec", "3601"},
		{"--set", "monitoring:dns-interval-sec", "-5"},
	} {
		invoke(t, 1, bad...)
		equal(t, read(t, config), before)
	}

	equal(t, invoke(t, 0, "--unset", "monitoring"), "")
	equal(t, invoke(t, 0, "--print-raw"), "{}\n")
}

// @satisfies TST-091 REQ-142 REQ-143 DES-160
func TestMonitoringHostNetworkChecksConfigurationCLI(t *testing.T) {
	config := gated(t)
	home := filepath.Dir(filepath.Dir(filepath.Dir(config)))

	equal(t, invoke(t, 0, "--get", "monitoring:sockets-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:sockets-interval-sec"), "30\n")
	equal(t, invoke(t, 0, "--get", "monitoring:network-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:network-interval-sec"), "30\n")
	equal(t, invoke(t, 0, "--get", "monitoring:sysctl-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:sysctl-interval-sec"), "60\n")
	equal(t, invoke(t, 0, "--get", "monitoring:disk-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:disk-interval-sec"), "60\n")

	checksPath := filepath.Join(t.TempDir(), "host-checks.json")
	write(t, checksPath, `{
		"sockets": [{"name": "backend", "proto": "tcp", "port": 18081, "loopback_only": true}],
		"network": [{"name": "wan-route", "type": "route", "destination": "192.168.20.1", "expected_dev": "enp0s6"}],
		"sysctl": [{"key": "net.ipv4.ip_forward", "expected": "0"}],
		"disk": [{"name": "boot", "path": "/boot", "max_used_percent": 85}]
	}`)
	equal(t, invoke(t, 0, "--set", "monitoring:checks-file", checksPath), "")
	equal(t, invoke(t, 0, "--set", "monitoring:sockets-interval-sec", "45"), "")
	equal(t, invoke(t, 0, "--set", "monitoring:disk-enabled", "no"), "")

	loaded, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatalf("LoadServiceConfig valid host checks failed: %v", err)
	}
	if loaded.Monitoring.SocketsInterval != 45*time.Second || loaded.Monitoring.DiskEnabled {
		t.Fatalf("unexpected loaded monitoring intervals/flags: %+v", loaded.Monitoring)
	}
	if len(loaded.Monitoring.Checks.Sockets) != 1 || len(loaded.Monitoring.Checks.Network) != 1 ||
		len(loaded.Monitoring.Checks.Sysctl) != 1 || len(loaded.Monitoring.Checks.Disk) != 1 {
		t.Fatalf("expected 1 check in each P2 section, got %+v", loaded.Monitoring.Checks)
	}

	// Reject sysctl path traversal and relative disk path fail-closed.
	write(t, checksPath, `{"sysctl": [{"key": "net..ipv4.ip_forward", "expected": "0"}]}`)
	if _, err := cli.LoadServiceConfig(config, home, ""); err == nil {
		t.Fatal("expected sysctl path traversal rejection")
	}
	write(t, checksPath, `{"disk": [{"path": "relative/path"}]}`)
	if _, err := cli.LoadServiceConfig(config, home, ""); err == nil {
		t.Fatal("expected relative disk path rejection")
	}

	before := read(t, config)
	for _, bad := range [][]string{
		{"--set", "monitoring:sockets-interval-sec", "0"},
		{"--set", "monitoring:network-interval-sec", "3601"},
		{"--set", "monitoring:sysctl-enabled", "true"},
		{"--set", "monitoring:disk-interval-sec", "-10"},
	} {
		invoke(t, 1, bad...)
		equal(t, read(t, config), before)
	}

	equal(t, invoke(t, 0, "--unset", "monitoring"), "")
	equal(t, invoke(t, 0, "--print-raw"), "{}\n")
}

// @satisfies TST-095 REQ-148 REQ-149 DES-163
func TestMonitoringNTPAndFilesConfigurationCLI(t *testing.T) {
	config := gated(t)
	home := filepath.Dir(filepath.Dir(filepath.Dir(config)))

	equal(t, invoke(t, 0, "--get", "monitoring:ntp-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:ntp-interval-sec"), "60\n")
	equal(t, invoke(t, 0, "--get", "monitoring:files-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:files-interval-sec"), "60\n")

	checksPath := filepath.Join(t.TempDir(), "p3-checks.json")
	write(t, checksPath, `{
		"ntp": {"max_offset_ms": 250},
		"files": [
			{"name": "reboot", "path": "/var/run/reboot-required", "mode": "must_not_exist", "skip_alerting": true},
			{"name": "backup", "path": "/tmp/status.json", "mode": "json_status", "max_age_sec": 3600, "json_assertions": [{"field": "ok", "equals": true}]}
		]
	}`)
	equal(t, invoke(t, 0, "--set", "monitoring:checks-file", checksPath), "")
	equal(t, invoke(t, 0, "--set", "monitoring:ntp-interval-sec", "120"), "")
	equal(t, invoke(t, 0, "--set", "monitoring:files-enabled", "no"), "")

	loaded, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatalf("LoadServiceConfig valid P3 checks failed: %v", err)
	}
	if loaded.Monitoring.NTPInterval != 120*time.Second || loaded.Monitoring.FilesEnabled {
		t.Fatalf("unexpected P3 monitoring config: %+v", loaded.Monitoring)
	}
	if loaded.Monitoring.Checks.NTP == nil || loaded.Monitoring.Checks.NTP.MaxOffsetMs != 250 || len(loaded.Monitoring.Checks.Files) != 2 {
		t.Fatalf("unexpected P3 checks spec: %+v", loaded.Monitoring.Checks)
	}

	// Reject invalid P3 check configs fail-closed.
	for _, badJSON := range []string{
		`{"ntp": {"max_offset_ms": -5}}`,
		`{"files": [{"name": "rel", "path": "relative.json", "mode": "must_exist"}]}`,
		`{"files": [{"name": "badmode", "path": "/tmp/x", "mode": "exec"}]}`,
		`{"files": [{"name": "negage", "path": "/tmp/x", "mode": "must_exist", "max_age_sec": -1}]}`,
		`{"files": [{"name": "emptyfield", "path": "/tmp/x", "mode": "json_status", "json_assertions": [{"field": "", "equals": true}]}]}`,
	} {
		write(t, checksPath, badJSON)
		if _, err := cli.LoadServiceConfig(config, home, ""); err == nil {
			t.Fatalf("expected LoadServiceConfig rejection for %s", badJSON)
		}
	}

	before := read(t, config)
	for _, bad := range [][]string{
		{"--set", "monitoring:ntp-enabled", "maybe"},
		{"--set", "monitoring:ntp-interval-sec", "0"},
		{"--set", "monitoring:files-interval-sec", "3601"},
	} {
		invoke(t, 1, bad...)
		equal(t, read(t, config), before)
	}

	equal(t, invoke(t, 0, "--unset", "monitoring"), "")
	equal(t, invoke(t, 0, "--print-raw"), "{}\n")
}

// @satisfies TST-098 REQ-152 REQ-153 DES-166 TST-008
func TestMonitoringCertificatesConfigurationCLI(t *testing.T) {
	config := gated(t)
	home := filepath.Dir(filepath.Dir(filepath.Dir(config)))

	equal(t, invoke(t, 0, "--get", "monitoring:certificates-enabled"), "\"yes\"\n")
	equal(t, invoke(t, 0, "--get", "monitoring:certificates-interval-sec"), "300\n")
	equal(t, invoke(t, 0, "--get", "monitoring:certificates-warn-days"), "7\n")

	checksPath := filepath.Join(t.TempDir(), "cert-checks.json")
	write(t, checksPath, `{
		"certificates": [
			{"name": "api-tls", "source": "tls", "target": "127.0.0.1:8443", "server_name": "api.example.test", "timeout_sec": 8, "warn_days": 14},
			{"name": "local-pem", "source": "pem_file", "path": "/etc/ssl/certs/server.pem", "skip_alerting": true}
		]
	}`)
	equal(t, invoke(t, 0, "--set", "monitoring:checks-file", checksPath), "")
	equal(t, invoke(t, 0, "--set", "monitoring:certificates-interval-sec", "120"), "")
	equal(t, invoke(t, 0, "--set", "monitoring:certificates-warn-days", "21"), "")
	equal(t, invoke(t, 0, "--set", "monitoring:certificates-enabled", "no"), "")

	loaded, err := cli.LoadServiceConfig(config, home, "")
	if err != nil {
		t.Fatalf("LoadServiceConfig valid certificates checks failed: %v", err)
	}
	if loaded.Monitoring.CertificatesEnabled || loaded.Monitoring.CertificatesInterval != 120*time.Second || loaded.Monitoring.CertificatesWarnDays != 21 {
		t.Fatalf("unexpected certificates monitoring config: %+v", loaded.Monitoring)
	}
	if len(loaded.Monitoring.Checks.Certificates) != 2 {
		t.Fatalf("expected 2 certificate checks, got %+v", loaded.Monitoring.Checks.Certificates)
	}
	if loaded.Monitoring.Checks.Certificates[0].TimeoutSec != 8 || loaded.Monitoring.Checks.Certificates[1].WarnDays != 0 {
		t.Fatalf("unexpected normalized certificate checks: %+v", loaded.Monitoring.Checks.Certificates)
	}

	// Reject invalid certificates check specs fail-closed.
	for _, badJSON := range []string{
		`{"certificates": [{"name": "", "source": "tls", "target": "127.0.0.1:443"}]}`,
		`{"certificates": [{"name": "dup", "source": "tls", "target": "127.0.0.1:443"}, {"name": "dup", "source": "pem_file", "path": "/tmp/a.pem"}]}`,
		`{"certificates": [{"name": "badsrc", "source": "http", "target": "127.0.0.1:443"}]}`,
		`{"certificates": [{"name": "tlspath", "source": "tls", "target": "127.0.0.1:443", "path": "/tmp/a.pem"}]}`,
		`{"certificates": [{"name": "badtarget", "source": "tls", "target": "missing-port"}]}`,
		`{"certificates": [{"name": "badport", "source": "tls", "target": "127.0.0.1:70000"}]}`,
		`{"certificates": [{"name": "badtimeout", "source": "tls", "target": "127.0.0.1:443", "timeout_sec": 61}]}`,
		`{"certificates": [{"name": "pemtarget", "source": "pem_file", "path": "/tmp/a.pem", "target": "127.0.0.1:443"}]}`,
		`{"certificates": [{"name": "pemsni", "source": "pem_file", "path": "/tmp/a.pem", "server_name": "a.test"}]}`,
		`{"certificates": [{"name": "pemtimeout", "source": "pem_file", "path": "/tmp/a.pem", "timeout_sec": 5}]}`,
		`{"certificates": [{"name": "peminsecure", "source": "pem_file", "path": "/tmp/a.pem", "insecure_skip_verify": true}]}`,
		`{"certificates": [{"name": "pemrel", "source": "pem_file", "path": "relative/cert.pem"}]}`,
		`{"certificates": [{"name": "pemdirty", "source": "pem_file", "path": "/tmp/../etc/cert.pem"}]}`,
		`{"certificates": [{"name": "negwarn", "source": "pem_file", "path": "/tmp/a.pem", "warn_days": -1}]}`,
		`{"certificates": [{"name": "bigwarn", "source": "pem_file", "path": "/tmp/a.pem", "warn_days": 3651}]}`,
	} {
		write(t, checksPath, badJSON)
		if _, err := cli.LoadServiceConfig(config, home, ""); err == nil {
			t.Fatalf("expected LoadServiceConfig rejection for %s", badJSON)
		}
	}

	before := read(t, config)
	for _, bad := range [][]string{
		{"--set", "monitoring:certificates-enabled", "maybe"},
		{"--set", "monitoring:certificates-interval-sec", "0"},
		{"--set", "monitoring:certificates-interval-sec", "3601"},
		{"--set", "monitoring:certificates-warn-days", "0"},
		{"--set", "monitoring:certificates-warn-days", "3651"},
	} {
		invoke(t, 1, bad...)
		equal(t, read(t, config), before)
	}

	equal(t, invoke(t, 0, "--unset", "monitoring"), "")
	equal(t, invoke(t, 0, "--print-raw"), "{}\n")
}
