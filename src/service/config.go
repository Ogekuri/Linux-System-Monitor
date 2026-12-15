// Package service provides the supervised four-thread service runtime, signal handling, PID locking, and syslog logging.
package service

import (
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config holds the resolved runtime configuration for the supervised service.
// @brief Carry validated service, shared TCP entry-point, and REST CORS runtime settings.
// @details Constructed by the CLI configuration loader and reloaded on SIGHUP and SIGUSR1.
// @satisfies DES-105 DES-119 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059
type Config struct {
	PIDFile         string
	SyslogEnabled   bool
	SyslogTag       string
	SyslogFacility  string
	ShutdownTimeout time.Duration
	HTTPHost        string
	HTTPPort        int
	CORSOrigin      string
}

// DefaultConfig returns a Config populated with safe local-only defaults.
// @brief Construct default service settings.
// @details Binds the single shared TCP/IP entry-point listener to 127.0.0.1:8080 with 15s shutdown timeout.
// @param home User home directory for fallback PID path resolution.
// @param xdgRuntimeDir Optional XDG_RUNTIME_DIR environment value.
// @return Default Config instance.
// @satisfies CTN-017 REQ-054 REQ-055 REQ-056 REQ-057 REQ-058 REQ-059
func DefaultConfig(home, xdgRuntimeDir string) Config {
	return Config{
		PIDFile:         ResolvePIDFile("", home, xdgRuntimeDir),
		SyslogEnabled:   true,
		SyslogTag:       "systemmonitor",
		SyslogFacility:  "daemon",
		ShutdownTimeout: 15 * time.Second,
		HTTPHost:        "127.0.0.1",
		HTTPPort:        8080,
		CORSOrigin:      "",
	}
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
// @brief Validate runtime service configuration invariants.
// @details Checks PID file, listen host presence, port range (0..65535), shutdown timeout bounds, and syslog facility.
// @return Nil if valid, or a descriptive validation error.
// @satisfies DES-119 REQ-054 REQ-055 REQ-056 REQ-057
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
	return nil
}
