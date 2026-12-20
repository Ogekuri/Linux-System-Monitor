// Package service provides the supervised four-thread service runtime, signal handling, PID locking, and syslog logging.
package service

import (
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/alerting"
	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
	"github.com/Ogekuri/Linux-System-Monitor/src/storage"
	"github.com/Ogekuri/Linux-System-Monitor/src/updater"
)

// Config holds the resolved runtime configuration for the supervised service.
// @brief Carry validated service, shared TCP entry-point, REST CORS, monitoring, alerting, database, and auto-update runtime settings.
// @details Constructed by the CLI configuration loader and reloaded on SIGHUP and SIGUSR1.
// @satisfies DES-105 DES-119 DES-124 DES-133 DES-145 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 REQ-074 REQ-075 REQ-076 REQ-077 REQ-099 REQ-100 REQ-107 REQ-123
type Config struct {
	PIDFile         string
	SyslogEnabled   bool
	SyslogTag       string
	SyslogFacility  string
	ShutdownTimeout time.Duration
	HTTPHost        string
	HTTPPort        int
	CORSOrigin      string
	Monitoring      monitoring.Config
	Alerting        alerting.Config
	Database        storage.Config
	AutoUpdate      updater.Config
}

// DefaultConfig returns a Config populated with safe local-only defaults.
// @brief Construct default service settings.
// @details Binds the single shared TCP/IP entry-point listener to 127.0.0.1:8080 with 15s shutdown timeout and canonical monitoring/alerting/database defaults.
// @param home User home directory for fallback PID, Web Push state, and database path resolution.
// @param xdgRuntimeDir Optional XDG_RUNTIME_DIR environment value.
// @return Default Config instance.
// @satisfies CTN-017 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059 REQ-074 REQ-075 REQ-076 REQ-077 REQ-089 REQ-090 REQ-099 REQ-100 REQ-123
func DefaultConfig(home, xdgRuntimeDir string) Config {
	alertCfg := alerting.DefaultConfig()
	alertCfg.WebPushStateFile = ResolveWebPushStateFile("", home)
	dbCfg := storage.DefaultConfig()
	dbCfg.Path = ResolveDatabaseFile("", home)
	monCfg := monitoring.DefaultConfig()
	monCfg.ChecksFile = ResolveChecksFile("", home)
	return Config{
		PIDFile:         ResolvePIDFile("", home, xdgRuntimeDir),
		SyslogEnabled:   true,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 15 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        8080,
		CORSOrigin:      "",
		Monitoring:      monCfg,
		Alerting:        alertCfg,
		Database:        dbCfg,
		AutoUpdate:      updater.DefaultConfig(),
	}
}

// ResolveChecksFile resolves an empty configured checks path to $HOME/.config/systemmonitor/checks.json.
// @brief Resolve the effective declarative monitoring checks file path.
// @details Complexity: O(1). Side effects: none.
// @param configured Explicit monitoring:checks-file value from configuration (may be empty).
// @param home User home directory path.
// @return Resolved declarative checks file path.
// @satisfies REQ-134
func ResolveChecksFile(configured, home string) string {
	if strings.TrimSpace(configured) != "" {
		return strings.TrimSpace(configured)
	}
	return filepath.Join(home, ".config", "systemmonitor", "checks.json")
}

// ResolveDatabaseFile resolves an empty configured database path to $HOME/.local/state/systemmonitor/monitoring.db.gz.
// @brief Resolve the effective monitoring database file path.
// @details Complexity: O(1). Side effects: none.
// @param configured Explicit database:path value from configuration (may be empty).
// @param home User home directory path.
// @return Resolved monitoring database file path.
// @satisfies REQ-100
func ResolveDatabaseFile(configured, home string) string {
	if strings.TrimSpace(configured) != "" {
		return strings.TrimSpace(configured)
	}
	return filepath.Join(home, ".local", "state", "systemmonitor", "monitoring.db.gz")
}

// ResolveWebPushStateFile resolves an empty configured path to $HOME/.local/state/systemmonitor/webpush.json.
// @brief Resolve the effective Web Push VAPID and subscription state file path.
// @details Complexity: O(1). Side effects: none.
// @param configured Explicit web-push-state-file value from configuration (may be empty).
// @param home User home directory path.
// @return Resolved Web Push state file path.
// @satisfies REQ-090
func ResolveWebPushStateFile(configured, home string) string {
	if strings.TrimSpace(configured) != "" {
		return strings.TrimSpace(configured)
	}
	return filepath.Join(home, ".local", "state", "systemmonitor", "webpush.json")
}

// ResolvePIDFile resolves an empty configured path using XDG_RUNTIME_DIR or $HOME fallback.
// @brief Resolve the effective PID file path.
// @details Complexity: O(1). Side effects: none.
// @param configured Explicit pid-file value from configuration (may be empty).
// @param home User home directory path.
// @param xdgRuntimeDir Value of XDG_RUNTIME_DIR (may be empty).
// @return Resolved absolute or configured PID file path.
// @satisfies REQ-058
func ResolvePIDFile(configured, home, xdgRuntimeDir string) string {
	if strings.TrimSpace(configured) != "" {
		return configured
	}
	if strings.TrimSpace(xdgRuntimeDir) != "" {
		return filepath.Join(xdgRuntimeDir, "systemmonitor.pid")
	}
	return filepath.Join(home, ".local", "state", "systemmonitor", "systemmonitor.pid")
}

// ResolveCORSOrigin resolves an empty configured CORS origin to http://<listenHost>:<listenPort>.
// @brief Resolve the effective CORS Access-Control-Allow-Origin value.
// @details Complexity: O(1). Side effects: none.
// @param configured Explicit cors-origin value from configuration (may be empty).
// @param listenHost Shared TCP/IP entry-point listen host.
// @param listenPort Shared TCP/IP entry-point listen port.
// @return Resolved CORS origin string.
// @satisfies REQ-059
func ResolveCORSOrigin(configured, listenHost string, listenPort int) string {
	if strings.TrimSpace(configured) != "" {
		return configured
	}
	return "http://" + net.JoinHostPort(listenHost, strconv.Itoa(listenPort))
}

// ListenAddr returns the formatted host:port bind address for the single shared TCP/IP entry point.
// @brief Format the shared TCP/IP entry-point bind address.
// @details Uses net.JoinHostPort to support IPv4 and IPv6 literals.
// @return Formatted host:port address string.
// @satisfies DES-119 REQ-056
func (c Config) ListenAddr() string {
	return net.JoinHostPort(c.HTTPHost, strconv.Itoa(c.HTTPPort))
}

// Validate verifies runtime invariants for the single shared TCP/IP entry point and service settings.
// @brief Validate runtime service, monitoring, alerting, and database configuration invariants.
// @details Checks PID file, listen host presence, port range (0..65535), shutdown timeout bounds, syslog facility, and monitoring/alerting/database bounds.
// @return Nil if valid, or a descriptive validation error.
// @satisfies DES-119 DES-124 DES-133 DES-145 DES-166 REQ-054 REQ-055 REQ-056 REQ-057 REQ-074 REQ-075 REQ-076 REQ-077 REQ-099 REQ-107 REQ-123 REQ-152
func (c Config) Validate() error {
	if strings.TrimSpace(c.PIDFile) == "" {
		return fmt.Errorf("service pid-file must not be empty")
	}
	if strings.TrimSpace(c.HTTPHost) == "" {
		return fmt.Errorf("http_server:host must not be empty")
	}
	if c.HTTPPort < 0 || c.HTTPPort > 65535 {
		return fmt.Errorf("http_server:port out of range: %d", c.HTTPPort)
	}
	if c.ShutdownTimeout < time.Second || c.ShutdownTimeout > 300*time.Second {
		return fmt.Errorf("service:shutdown-timeout-sec must be between 1 and 300 seconds")
	}
	if _, err := ParseFacility(c.SyslogFacility); err != nil {
		return err
	}
	if c.Monitoring.PollInterval < 0 || c.Monitoring.PollInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:poll-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.ResourcesInterval < 0 || c.Monitoring.ResourcesInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:resources-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.SystemdUnitsInterval < 0 || c.Monitoring.SystemdUnitsInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:systemd-units-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.HTTPTLSInterval < 0 || c.Monitoring.HTTPTLSInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:http-tls-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.DNSInterval < 0 || c.Monitoring.DNSInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:dns-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.SocketsInterval < 0 || c.Monitoring.SocketsInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:sockets-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.NetworkInterval < 0 || c.Monitoring.NetworkInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:network-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.SysctlInterval < 0 || c.Monitoring.SysctlInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:sysctl-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.DiskInterval < 0 || c.Monitoring.DiskInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:disk-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.NTPInterval < 0 || c.Monitoring.NTPInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:ntp-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.FilesInterval < 0 || c.Monitoring.FilesInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:files-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.CertificatesInterval < 0 || c.Monitoring.CertificatesInterval > 3600*time.Second {
		return fmt.Errorf("monitoring:certificates-interval-sec must be between 1 and 3600 seconds")
	}
	if c.Monitoring.CertificatesWarnDays < 0 || c.Monitoring.CertificatesWarnDays > 3650 {
		return fmt.Errorf("monitoring:certificates-warn-days must be between 1 and 3650 days")
	}
	if c.Alerting.FailThreshold < 0 || c.Alerting.FailThreshold > 100 {
		return fmt.Errorf("alerting:fail-threshold must be between 1 and 100")
	}
	if c.Alerting.RecoveryThreshold < 0 || c.Alerting.RecoveryThreshold > 100 {
		return fmt.Errorf("alerting:recovery-threshold must be between 1 and 100")
	}
	if c.Alerting.Cooldown < 0 || c.Alerting.Cooldown > 86400*time.Second {
		return fmt.Errorf("alerting:cooldown-sec must be between 0 and 86400 seconds")
	}
	if c.Alerting.RepeatInterval < 0 || c.Alerting.RepeatInterval > 86400*time.Second {
		return fmt.Errorf("alerting:repeat-interval-sec must be between 0 and 86400 seconds")
	}
	if c.Alerting.MaxNotificationsPerHour < 0 || c.Alerting.MaxNotificationsPerHour > 1000 {
		return fmt.Errorf("alerting:max-notifications-per-hour must be between 1 and 1000")
	}
	if c.Alerting.PushoverPriority < -2 || c.Alerting.PushoverPriority > 2 {
		return fmt.Errorf("alerting:pushover-priority must be between -2 and 2")
	}
	if sub := strings.TrimSpace(c.Alerting.WebPushSubject); sub != "" {
		if !strings.HasPrefix(sub, "mailto:") && !strings.HasPrefix(sub, "https://") {
			return fmt.Errorf("alerting:web-push-subject must start with mailto: or https://")
		}
	}
	if c.Database.SaveInterval < 0 || c.Database.SaveInterval > storage.MaxSaveInterval {
		return fmt.Errorf("database:save-interval-sec must be between 1 and 86400 seconds")
	}
	if c.Database.RetentionDays < 0 || c.Database.RetentionDays > storage.MaxRetentionDays {
		return fmt.Errorf("database:retention-days must be between 1 and 3650 days")
	}
	if c.AutoUpdate.CheckInterval < 0 || (c.AutoUpdate.CheckInterval > 0 && c.AutoUpdate.CheckInterval < updater.MinCheckInterval) || c.AutoUpdate.CheckInterval > updater.MaxCheckInterval {
		return fmt.Errorf("auto_update:check-interval-sec must be between 60 and 86400 seconds")
	}
	return nil
}
