package monitoring

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	maxChecksFileBytes    = 1 << 20
	defaultHTTPTimeoutSec = 5
	maxHTTPTimeoutSec     = 60
	defaultDNSTimeoutSec  = 3
	maxDNSTimeoutSec      = 30
	maxTLSExpiryDaysLimit = 3650
)

// SystemdUnitCheck declares one unprivileged systemd unit or timer active-state check.
// @brief Configure a single systemd unit probe for SystemdUnitsModule.
// @details Unit must be a non-empty unit or timer name not starting with '-'. ExpectedState defaults to "active".
// @satisfies PRJ-021 DES-150 DES-151 REQ-134 REQ-136
type SystemdUnitCheck struct {
	Name          string `json:"name,omitempty"`
	Unit          string `json:"unit"`
	ExpectedState string `json:"expected_state,omitempty"`
	SkipAlerting  bool   `json:"skip_alerting,omitempty"`
}

// HTTPTLSCheck declares one HTTP/HTTPS endpoint and optional TLS certificate expiry check.
// @brief Configure a single HTTP/HTTPS and TLS server-certificate probe for HTTPTLSModule.
// @details Supports optional ResolveAddr (host:port) to override TCP dialing while preserving URL Host and TLS SNI without client private keys.
// @satisfies PRJ-021 CTN-024 DES-150 DES-152 REQ-134 REQ-137 REQ-138
type HTTPTLSCheck struct {
	Name               string `json:"name"`
	URL                string `json:"url"`
	Method             string `json:"method,omitempty"`
	ResolveAddr        string `json:"resolve_addr,omitempty"`
	ExpectedStatus     []int  `json:"expected_status,omitempty"`
	BodyContains       string `json:"body_contains,omitempty"`
	MinTLSExpiryDays   int    `json:"min_tls_expiry_days,omitempty"`
	TimeoutSec         int    `json:"timeout_sec,omitempty"`
	InsecureSkipVerify bool   `json:"insecure_skip_verify,omitempty"`
	SkipAlerting       bool   `json:"skip_alerting,omitempty"`
}

// DNSCheck declares one live DNS resolution check via system stub or direct UDP/TCP server.
// @brief Configure a single DNS resolution probe for DNSModule.
// @details Mode must be "system" (default), "udp", or "tcp"; Server is required for "udp" and "tcp".
// @satisfies PRJ-021 CTN-024 DES-150 DES-153 REQ-134 REQ-139
type DNSCheck struct {
	Name         string   `json:"name"`
	Query        string   `json:"query"`
	Mode         string   `json:"mode,omitempty"`
	Server       string   `json:"server,omitempty"`
	ExpectedIPs  []string `json:"expected_ips,omitempty"`
	TimeoutSec   int      `json:"timeout_sec,omitempty"`
	SkipAlerting bool     `json:"skip_alerting,omitempty"`
}

// ChecksSpec holds validated declarative target definitions for multi-target monitoring modules.
// @brief Aggregate declarative monitoring check specifications loaded from checks.json.
// @details All sections are optional; an empty ChecksSpec leaves target-driven modules idle with zero errors.
// @satisfies PRJ-021 CTN-024 DES-150 REQ-134 REQ-140
type ChecksSpec struct {
	SystemdUnits []SystemdUnitCheck `json:"systemd_units,omitempty"`
	HTTPTLS      []HTTPTLSCheck     `json:"http_tls,omitempty"`
	DNS          []DNSCheck         `json:"dns,omitempty"`
	Sockets      []SocketCheck      `json:"sockets,omitempty"`
	Network      []NetworkCheck     `json:"network,omitempty"`
	Sysctl       []SysctlCheck      `json:"sysctl,omitempty"`
	Disk         []DiskCheck        `json:"disk,omitempty"`
	NTP          *NTPCheck          `json:"ntp,omitempty"`
	Files        []FileCheck        `json:"files,omitempty"`
	Certificates []CertificateCheck `json:"certificates,omitempty"`
}

// Clone returns an isolated deep copy of ChecksSpec safe for concurrent module updates.
// @brief Deep-copy all check slices inside ChecksSpec.
// @details Complexity: O(N) over configured checks. Side effects: none.
// @return Isolated ChecksSpec copy.
// @satisfies DES-150 REQ-140
func (s ChecksSpec) Clone() ChecksSpec {
	out := ChecksSpec{}
	if len(s.SystemdUnits) > 0 {
		out.SystemdUnits = make([]SystemdUnitCheck, len(s.SystemdUnits))
		copy(out.SystemdUnits, s.SystemdUnits)
	}
	if len(s.HTTPTLS) > 0 {
		out.HTTPTLS = make([]HTTPTLSCheck, len(s.HTTPTLS))
		for i, c := range s.HTTPTLS {
			cp := c
			if len(c.ExpectedStatus) > 0 {
				cp.ExpectedStatus = make([]int, len(c.ExpectedStatus))
				copy(cp.ExpectedStatus, c.ExpectedStatus)
			}
			out.HTTPTLS[i] = cp
		}
	}
	if len(s.DNS) > 0 {
		out.DNS = make([]DNSCheck, len(s.DNS))
		for i, c := range s.DNS {
			cp := c
			if len(c.ExpectedIPs) > 0 {
				cp.ExpectedIPs = make([]string, len(c.ExpectedIPs))
				copy(cp.ExpectedIPs, c.ExpectedIPs)
			}
			out.DNS[i] = cp
		}
	}
	if len(s.Sockets) > 0 {
		out.Sockets = make([]SocketCheck, len(s.Sockets))
		copy(out.Sockets, s.Sockets)
	}
	if len(s.Network) > 0 {
		out.Network = make([]NetworkCheck, len(s.Network))
		copy(out.Network, s.Network)
	}
	if len(s.Sysctl) > 0 {
		out.Sysctl = make([]SysctlCheck, len(s.Sysctl))
		copy(out.Sysctl, s.Sysctl)
	}
	if len(s.Disk) > 0 {
		out.Disk = make([]DiskCheck, len(s.Disk))
		copy(out.Disk, s.Disk)
	}
	if s.NTP != nil {
		v := *s.NTP
		out.NTP = &v
	}
	if len(s.Files) > 0 {
		out.Files = make([]FileCheck, len(s.Files))
		for i, c := range s.Files {
			cp := c
			if len(c.JSONAssertions) > 0 {
				cp.JSONAssertions = make([]JSONFieldAssertion, len(c.JSONAssertions))
				for j, a := range c.JSONAssertions {
					acp := a
					if a.Min != nil {
						v := *a.Min
						acp.Min = &v
					}
					if a.Max != nil {
						v := *a.Max
						acp.Max = &v
					}
					cp.JSONAssertions[j] = acp
				}
			}
			out.Files[i] = cp
		}
	}
	if len(s.Certificates) > 0 {
		out.Certificates = make([]CertificateCheck, len(s.Certificates))
		copy(out.Certificates, s.Certificates)
	}
	return out
}

// LoadChecksFile reads and strictly validates a declarative JSON checks file.
// @brief Load and validate ChecksSpec from path, treating an absent file as an empty specification.
// @details Enforces a 1 MiB size cap, rejects unknown JSON fields and trailing tokens, and normalizes defaults. Complexity: O(N) over file size.
// @param path Filesystem path to checks.json (empty returns empty spec).
// @return Validated ChecksSpec and any I/O, JSON syntax, or validation error.
// @satisfies PRJ-021 CTN-024 DES-150 REQ-134 REQ-140
func LoadChecksFile(path string) (ChecksSpec, error) {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return ChecksSpec{}, nil
	}
	info, err := os.Stat(trimmed)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ChecksSpec{}, nil
		}
		return ChecksSpec{}, fmt.Errorf("cannot stat checks file %s: %w", trimmed, err)
	}
	if info.IsDir() {
		return ChecksSpec{}, fmt.Errorf("checks file %s is a directory", trimmed)
	}
	if info.Size() > maxChecksFileBytes {
		return ChecksSpec{}, fmt.Errorf("checks file %s exceeds maximum size of %d bytes", trimmed, maxChecksFileBytes)
	}
	data, err := os.ReadFile(trimmed)
	if err != nil {
		return ChecksSpec{}, fmt.Errorf("cannot read checks file %s: %w", trimmed, err)
	}
	if len(data) > maxChecksFileBytes {
		return ChecksSpec{}, fmt.Errorf("checks file %s exceeds maximum size of %d bytes", trimmed, maxChecksFileBytes)
	}
	return ParseChecksJSON(data)
}

// ParseChecksJSON decodes and validates a declarative checks JSON document fail-closed.
// @brief Parse raw JSON bytes into a normalized, validated ChecksSpec.
// @details Rejects unknown fields, non-object roots, trailing JSON tokens, and invalid target attributes. Complexity: O(N).
// @param data Raw UTF-8 JSON bytes.
// @return Validated ChecksSpec or descriptive error.
// @satisfies DES-150 REQ-134
func ParseChecksJSON(data []byte) (ChecksSpec, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return ChecksSpec{}, fmt.Errorf("checks specification must not be empty")
	}
	if trimmed[0] != '{' {
		return ChecksSpec{}, fmt.Errorf("checks specification root must be a JSON object")
	}

	var spec ChecksSpec
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&spec); err != nil {
		return ChecksSpec{}, fmt.Errorf("invalid checks JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return ChecksSpec{}, fmt.Errorf("invalid checks JSON: unexpected trailing data")
	}
	if err := spec.ValidateAndNormalize(); err != nil {
		return ChecksSpec{}, err
	}
	return spec, nil
}

// ValidateAndNormalize verifies all check definitions and applies canonical defaults.
// @brief Validate check targets fail-closed and fill canonical default fields.
// @details Verifies unique check identifiers per module, safe systemd unit names, HTTP/HTTPS URL schemes, ports, IP addresses, and timeout bounds.
// @return Nil if valid, or a descriptive validation error.
// @satisfies DES-150 REQ-134 REQ-136 REQ-137 REQ-138 REQ-139
func (s *ChecksSpec) ValidateAndNormalize() error {
	if err := s.validateSystemdUnits(); err != nil {
		return err
	}
	if err := s.validateHTTPTLS(); err != nil {
		return err
	}
	if err := s.validateDNS(); err != nil {
		return err
	}
	if err := s.validateSockets(); err != nil {
		return err
	}
	if err := s.validateNetwork(); err != nil {
		return err
	}
	if err := s.validateSysctl(); err != nil {
		return err
	}
	if err := s.validateDisk(); err != nil {
		return err
	}
	if err := s.validateNTP(); err != nil {
		return err
	}
	if err := s.validateFiles(); err != nil {
		return err
	}
	if err := s.validateCertificates(); err != nil {
		return err
	}
	return nil
}

// @brief Validate and normalize systemd_units check entries.
// @satisfies DES-150 REQ-136
func (s *ChecksSpec) validateSystemdUnits() error {
	seen := make(map[string]struct{}, len(s.SystemdUnits))
	for i := range s.SystemdUnits {
		chk := &s.SystemdUnits[i]
		chk.Unit = strings.TrimSpace(chk.Unit)
		if chk.Unit == "" {
			return fmt.Errorf("systemd_units[%d]: unit must not be empty", i)
		}
		if strings.HasPrefix(chk.Unit, "-") || strings.ContainsAny(chk.Unit, " \t\r\n/\\") {
			return fmt.Errorf("systemd_units[%d]: invalid unit name %q", i, chk.Unit)
		}
		if _, dup := seen[chk.Unit]; dup {
			return fmt.Errorf("systemd_units[%d]: duplicate unit %q", i, chk.Unit)
		}
		seen[chk.Unit] = struct{}{}

		chk.Name = strings.TrimSpace(chk.Name)
		if chk.Name == "" {
			chk.Name = chk.Unit
		}
		chk.ExpectedState = strings.ToLower(strings.TrimSpace(chk.ExpectedState))
		if chk.ExpectedState == "" {
			chk.ExpectedState = "active"
		}
	}
	return nil
}

// @brief Validate and normalize http_tls check entries.
// @satisfies DES-150 REQ-137 REQ-138
func (s *ChecksSpec) validateHTTPTLS() error {
	seen := make(map[string]struct{}, len(s.HTTPTLS))
	for i := range s.HTTPTLS {
		chk := &s.HTTPTLS[i]
		chk.Name = strings.TrimSpace(chk.Name)
		if chk.Name == "" {
			return fmt.Errorf("http_tls[%d]: name must not be empty", i)
		}
		if _, dup := seen[chk.Name]; dup {
			return fmt.Errorf("http_tls[%d]: duplicate check name %q", i, chk.Name)
		}
		seen[chk.Name] = struct{}{}

		chk.URL = strings.TrimSpace(chk.URL)
		parsed, err := url.Parse(chk.URL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || strings.TrimSpace(parsed.Hostname()) == "" {
			return fmt.Errorf("http_tls[%d] (%s): url must be a valid http or https URL with host", i, chk.Name)
		}
		if parsed.User != nil {
			return fmt.Errorf("http_tls[%d] (%s): url must not embed userinfo credentials", i, chk.Name)
		}
		if portStr := parsed.Port(); portStr != "" {
			if err := validatePortString(portStr); err != nil {
				return fmt.Errorf("http_tls[%d] (%s): invalid url port: %w", i, chk.Name, err)
			}
		}

		chk.Method = strings.ToUpper(strings.TrimSpace(chk.Method))
		if chk.Method == "" {
			chk.Method = "GET"
		}
		if chk.Method != "GET" && chk.Method != "HEAD" {
			return fmt.Errorf("http_tls[%d] (%s): method must be GET or HEAD", i, chk.Name)
		}

		chk.ResolveAddr = strings.TrimSpace(chk.ResolveAddr)
		if chk.ResolveAddr != "" {
			host, portStr, err := net.SplitHostPort(chk.ResolveAddr)
			if err != nil || strings.TrimSpace(host) == "" {
				return fmt.Errorf("http_tls[%d] (%s): resolve_addr must be host:port", i, chk.Name)
			}
			if err := validatePortString(portStr); err != nil {
				return fmt.Errorf("http_tls[%d] (%s): invalid resolve_addr port: %w", i, chk.Name, err)
			}
		}

		if len(chk.ExpectedStatus) == 0 {
			chk.ExpectedStatus = []int{200}
		} else {
			for _, code := range chk.ExpectedStatus {
				if code < 100 || code > 599 {
					return fmt.Errorf("http_tls[%d] (%s): expected_status %d out of range 100..599", i, chk.Name, code)
				}
			}
		}

		if chk.MinTLSExpiryDays < 0 || chk.MinTLSExpiryDays > maxTLSExpiryDaysLimit {
			return fmt.Errorf("http_tls[%d] (%s): min_tls_expiry_days must be between 0 and %d", i, chk.Name, maxTLSExpiryDaysLimit)
		}
		if chk.MinTLSExpiryDays > 0 && parsed.Scheme != "https" {
			return fmt.Errorf("http_tls[%d] (%s): min_tls_expiry_days requires https url", i, chk.Name)
		}

		if chk.TimeoutSec == 0 {
			chk.TimeoutSec = defaultHTTPTimeoutSec
		} else if chk.TimeoutSec < 1 || chk.TimeoutSec > maxHTTPTimeoutSec {
			return fmt.Errorf("http_tls[%d] (%s): timeout_sec must be between 1 and %d", i, chk.Name, maxHTTPTimeoutSec)
		}
	}
	return nil
}

// @brief Validate and normalize dns check entries.
// @satisfies DES-150 REQ-139
func (s *ChecksSpec) validateDNS() error {
	seen := make(map[string]struct{}, len(s.DNS))
	for i := range s.DNS {
		chk := &s.DNS[i]
		chk.Name = strings.TrimSpace(chk.Name)
		if chk.Name == "" {
			return fmt.Errorf("dns[%d]: name must not be empty", i)
		}
		if _, dup := seen[chk.Name]; dup {
			return fmt.Errorf("dns[%d]: duplicate check name %q", i, chk.Name)
		}
		seen[chk.Name] = struct{}{}

		chk.Query = strings.TrimSpace(chk.Query)
		if chk.Query == "" || strings.ContainsAny(chk.Query, " \t\r\n") {
			return fmt.Errorf("dns[%d] (%s): query must be a non-empty hostname", i, chk.Name)
		}

		chk.Mode = strings.ToLower(strings.TrimSpace(chk.Mode))
		if chk.Mode == "" {
			chk.Mode = "system"
		}
		switch chk.Mode {
		case "system":
			chk.Server = strings.TrimSpace(chk.Server)
		case "udp", "tcp":
			normalized, err := normalizeHostPort(chk.Server, "53")
			if err != nil {
				return fmt.Errorf("dns[%d] (%s): invalid server: %w", i, chk.Name, err)
			}
			chk.Server = normalized
		default:
			return fmt.Errorf("dns[%d] (%s): mode must be system, udp, or tcp", i, chk.Name)
		}

		for j, rawIP := range chk.ExpectedIPs {
			parsed := net.ParseIP(strings.TrimSpace(rawIP))
			if parsed == nil {
				return fmt.Errorf("dns[%d] (%s): expected_ips[%d] %q is not a valid IP address", i, chk.Name, j, rawIP)
			}
			chk.ExpectedIPs[j] = parsed.String()
		}

		if chk.TimeoutSec == 0 {
			chk.TimeoutSec = defaultDNSTimeoutSec
		} else if chk.TimeoutSec < 1 || chk.TimeoutSec > maxDNSTimeoutSec {
			return fmt.Errorf("dns[%d] (%s): timeout_sec must be between 1 and %d", i, chk.Name, maxDNSTimeoutSec)
		}
	}
	return nil
}

// @brief Validate and normalize sockets check entries.
// @satisfies DES-150 DES-156 REQ-143 REQ-144
func (s *ChecksSpec) validateSockets() error {
	seen := make(map[string]struct{}, len(s.Sockets))
	for i := range s.Sockets {
		chk := &s.Sockets[i]
		chk.Name = strings.TrimSpace(chk.Name)
		if chk.Name == "" {
			return fmt.Errorf("sockets[%d]: name must not be empty", i)
		}
		if _, dup := seen[chk.Name]; dup {
			return fmt.Errorf("sockets[%d]: duplicate check name %q", i, chk.Name)
		}
		seen[chk.Name] = struct{}{}

		chk.Proto = strings.ToLower(strings.TrimSpace(chk.Proto))
		if chk.Proto == "" {
			chk.Proto = "tcp"
		}
		if chk.Proto != "tcp" && chk.Proto != "udp" && chk.Proto != "any" {
			return fmt.Errorf("sockets[%d] (%s): proto must be tcp, udp, or any", i, chk.Name)
		}
		if chk.Port < 1 || chk.Port > 65535 {
			return fmt.Errorf("sockets[%d] (%s): port %d out of range 1..65535", i, chk.Name, chk.Port)
		}
		chk.BindAddr = strings.TrimSpace(chk.BindAddr)
		if chk.BindAddr != "" {
			parsed := net.ParseIP(chk.BindAddr)
			if parsed == nil {
				return fmt.Errorf("sockets[%d] (%s): invalid bind_addr %q", i, chk.Name, chk.BindAddr)
			}
			chk.BindAddr = parsed.String()
		}
		if chk.Forbidden && (chk.BindAddr != "" || chk.LoopbackOnly) {
			return fmt.Errorf("sockets[%d] (%s): forbidden check must not set bind_addr or loopback_only", i, chk.Name)
		}
	}
	return nil
}

// @brief Validate and normalize network check entries.
// @satisfies DES-150 DES-157 REQ-143 REQ-145
func (s *ChecksSpec) validateNetwork() error {
	seen := make(map[string]struct{}, len(s.Network))
	for i := range s.Network {
		chk := &s.Network[i]
		chk.Name = strings.TrimSpace(chk.Name)
		if chk.Name == "" {
			return fmt.Errorf("network[%d]: name must not be empty", i)
		}
		if _, dup := seen[chk.Name]; dup {
			return fmt.Errorf("network[%d]: duplicate check name %q", i, chk.Name)
		}
		seen[chk.Name] = struct{}{}

		chk.Type = strings.ToLower(strings.TrimSpace(chk.Type))
		switch chk.Type {
		case "interface":
			chk.Interface = strings.TrimSpace(chk.Interface)
			if chk.Interface == "" || strings.ContainsAny(chk.Interface, " \t\r\n/") {
				return fmt.Errorf("network[%d] (%s): invalid interface name %q", i, chk.Name, chk.Interface)
			}
			chk.ExpectedIP = strings.TrimSpace(chk.ExpectedIP)
			if chk.ExpectedIP != "" {
				parsed := net.ParseIP(chk.ExpectedIP)
				if parsed == nil {
					return fmt.Errorf("network[%d] (%s): invalid expected_ip %q", i, chk.Name, chk.ExpectedIP)
				}
				chk.ExpectedIP = parsed.String()
			}
		case "route":
			chk.Destination = strings.TrimSpace(chk.Destination)
			parsed := net.ParseIP(chk.Destination)
			if parsed == nil || parsed.To4() == nil {
				return fmt.Errorf("network[%d] (%s): destination must be a valid IPv4 address", i, chk.Name)
			}
			chk.Destination = parsed.To4().String()
			chk.ExpectedDev = strings.TrimSpace(chk.ExpectedDev)
			if chk.ExpectedDev == "" || strings.ContainsAny(chk.ExpectedDev, " \t\r\n/") {
				return fmt.Errorf("network[%d] (%s): invalid expected_dev %q", i, chk.Name, chk.ExpectedDev)
			}
		default:
			return fmt.Errorf("network[%d] (%s): type must be interface or route", i, chk.Name)
		}
	}
	return nil
}

// @brief Validate and normalize sysctl check entries, forbidding path traversal.
// @satisfies DES-150 DES-158 REQ-143 REQ-146
func (s *ChecksSpec) validateSysctl() error {
	seen := make(map[string]struct{}, len(s.Sysctl))
	for i := range s.Sysctl {
		chk := &s.Sysctl[i]
		chk.Key = strings.TrimSpace(chk.Key)
		if chk.Key == "" || strings.ContainsAny(chk.Key, "/\\ \t\r\n") {
			return fmt.Errorf("sysctl[%d]: invalid key %q", i, chk.Key)
		}
		segments := strings.Split(chk.Key, ".")
		if len(segments) < 2 {
			return fmt.Errorf("sysctl[%d]: key %q must have at least two dot-separated segments", i, chk.Key)
		}
		wildCount := 0
		for _, seg := range segments {
			if seg == "" || seg == ".." {
				return fmt.Errorf("sysctl[%d]: invalid segment in key %q", i, chk.Key)
			}
			if seg == "*" {
				wildCount++
			}
		}
		if wildCount > 1 {
			return fmt.Errorf("sysctl[%d]: key %q may contain at most one '*' wildcard segment", i, chk.Key)
		}
		if segments[0] == "*" || segments[len(segments)-1] == "*" {
			return fmt.Errorf("sysctl[%d]: wildcard '*' must not be first or last segment in %q", i, chk.Key)
		}
		chk.Name = strings.TrimSpace(chk.Name)
		if chk.Name == "" {
			chk.Name = chk.Key
		}
		if _, dup := seen[chk.Name]; dup {
			return fmt.Errorf("sysctl[%d]: duplicate check name %q", i, chk.Name)
		}
		seen[chk.Name] = struct{}{}

		chk.Expected = strings.TrimSpace(chk.Expected)
		if chk.Expected == "" {
			return fmt.Errorf("sysctl[%d] (%s): expected value must not be empty", i, chk.Name)
		}
	}
	return nil
}

// @brief Validate and normalize disk check entries.
// @satisfies DES-150 DES-159 REQ-143 REQ-147
func (s *ChecksSpec) validateDisk() error {
	seen := make(map[string]struct{}, len(s.Disk))
	for i := range s.Disk {
		chk := &s.Disk[i]
		chk.Path = strings.TrimSpace(chk.Path)
		if chk.Path == "" || !filepath.IsAbs(chk.Path) {
			return fmt.Errorf("disk[%d]: path must be an absolute filesystem path", i)
		}
		chk.Path = filepath.Clean(chk.Path)
		chk.Name = strings.TrimSpace(chk.Name)
		if chk.Name == "" {
			chk.Name = chk.Path
		}
		if _, dup := seen[chk.Name]; dup {
			return fmt.Errorf("disk[%d]: duplicate check name %q", i, chk.Name)
		}
		seen[chk.Name] = struct{}{}

		if math.IsNaN(chk.MaxUsedPercent) || math.IsInf(chk.MaxUsedPercent, 0) || chk.MaxUsedPercent < 0 || chk.MaxUsedPercent > 100 {
			return fmt.Errorf("disk[%d] (%s): max_used_percent must be between 0 and 100", i, chk.Name)
		}
		if chk.MaxUsedPercent == 0 && chk.MinFreeBytes == 0 {
			chk.MaxUsedPercent = defaultDiskMaxUsedPercent
		}
	}
	return nil
}

// @brief Validate and normalize optional ntp check configuration.
// @satisfies DES-150 DES-161 REQ-149 REQ-150
func (s *ChecksSpec) validateNTP() error {
	if s.NTP == nil {
		return nil
	}
	if math.IsNaN(s.NTP.MaxOffsetMs) || math.IsInf(s.NTP.MaxOffsetMs, 0) || s.NTP.MaxOffsetMs < 0 || s.NTP.MaxOffsetMs > maxAllowedNTPOffsetMs {
		return fmt.Errorf("ntp: max_offset_ms must be between 0 and %.0f", maxAllowedNTPOffsetMs)
	}
	if s.NTP.MaxOffsetMs == 0 {
		s.NTP.MaxOffsetMs = defaultNTPMaxOffsetMs
	}
	return nil
}

// @brief Validate and normalize files check entries.
// @satisfies DES-150 DES-162 REQ-149 REQ-151
func (s *ChecksSpec) validateFiles() error {
	seen := make(map[string]struct{}, len(s.Files))
	for i := range s.Files {
		chk := &s.Files[i]
		chk.Name = strings.TrimSpace(chk.Name)
		if chk.Name == "" {
			return fmt.Errorf("files[%d]: name must not be empty", i)
		}
		if _, dup := seen[chk.Name]; dup {
			return fmt.Errorf("files[%d]: duplicate check name %q", i, chk.Name)
		}
		seen[chk.Name] = struct{}{}

		chk.Path = strings.TrimSpace(chk.Path)
		if chk.Path == "" || !filepath.IsAbs(chk.Path) {
			return fmt.Errorf("files[%d] (%s): path must be an absolute filesystem path", i, chk.Name)
		}
		chk.Path = filepath.Clean(chk.Path)

		chk.Mode = strings.ToLower(strings.TrimSpace(chk.Mode))
		if chk.Mode != "must_exist" && chk.Mode != "must_not_exist" && chk.Mode != "json_status" {
			return fmt.Errorf("files[%d] (%s): mode must be must_exist, must_not_exist, or json_status", i, chk.Name)
		}
		if chk.MaxAgeSec < 0 {
			return fmt.Errorf("files[%d] (%s): max_age_sec must not be negative", i, chk.Name)
		}
		chk.TimestampField = strings.TrimSpace(chk.TimestampField)
		for j := range chk.JSONAssertions {
			a := &chk.JSONAssertions[j]
			a.Field = strings.TrimSpace(a.Field)
			if a.Field == "" || strings.Contains(a.Field, "..") || strings.HasPrefix(a.Field, ".") || strings.HasSuffix(a.Field, ".") {
				return fmt.Errorf("files[%d] (%s): json_assertions[%d] invalid field path %q", i, chk.Name, j, a.Field)
			}
			if a.Equals == nil && a.Min == nil && a.Max == nil {
				return fmt.Errorf("files[%d] (%s): json_assertions[%d] must set equals, min, or max", i, chk.Name, j)
			}
			if a.Min != nil && a.Max != nil && *a.Min > *a.Max {
				return fmt.Errorf("files[%d] (%s): json_assertions[%d] min must not exceed max", i, chk.Name, j)
			}
		}
	}
	return nil
}

// @brief Validate and normalize certificates check entries fail-closed.
// @satisfies DES-150 DES-166 REQ-153
func (s *ChecksSpec) validateCertificates() error {
	seen := make(map[string]struct{}, len(s.Certificates))
	for i := range s.Certificates {
		chk := &s.Certificates[i]
		chk.Name = strings.TrimSpace(chk.Name)
		if chk.Name == "" {
			return fmt.Errorf("certificates[%d]: name must not be empty", i)
		}
		if _, dup := seen[chk.Name]; dup {
			return fmt.Errorf("certificates[%d]: duplicate check name %q", i, chk.Name)
		}
		seen[chk.Name] = struct{}{}

		if chk.WarnDays < 0 || chk.WarnDays > maxTLSExpiryDaysLimit {
			return fmt.Errorf("certificates[%d] (%s): warn_days must be between 0 and %d", i, chk.Name, maxTLSExpiryDaysLimit)
		}

		chk.Source = strings.ToLower(strings.TrimSpace(chk.Source))
		switch chk.Source {
		case "tls":
			if strings.TrimSpace(chk.Path) != "" {
				return fmt.Errorf("certificates[%d] (%s): path is not allowed when source is tls", i, chk.Name)
			}
			chk.Target = strings.TrimSpace(chk.Target)
			host, portStr, err := net.SplitHostPort(chk.Target)
			if err != nil || strings.TrimSpace(host) == "" {
				return fmt.Errorf("certificates[%d] (%s): target must be host:port", i, chk.Name)
			}
			if err := validatePortString(portStr); err != nil {
				return fmt.Errorf("certificates[%d] (%s): invalid target port: %w", i, chk.Name, err)
			}
			chk.Target = net.JoinHostPort(strings.TrimSpace(host), strings.TrimSpace(portStr))

			chk.ServerName = strings.TrimSpace(chk.ServerName)
			if strings.ContainsAny(chk.ServerName, " \t\r\n") {
				return fmt.Errorf("certificates[%d] (%s): invalid server_name %q", i, chk.Name, chk.ServerName)
			}
			if chk.TimeoutSec == 0 {
				chk.TimeoutSec = defaultCertTimeoutSec
			} else if chk.TimeoutSec < 1 || chk.TimeoutSec > maxCertTimeoutSec {
				return fmt.Errorf("certificates[%d] (%s): timeout_sec must be between 1 and %d", i, chk.Name, maxCertTimeoutSec)
			}

		case "pem_file":
			if strings.TrimSpace(chk.Target) != "" || strings.TrimSpace(chk.ServerName) != "" || chk.TimeoutSec != 0 || chk.InsecureSkipVerify {
				return fmt.Errorf("certificates[%d] (%s): target, server_name, timeout_sec, and insecure_skip_verify are not allowed when source is pem_file", i, chk.Name)
			}
			chk.Path = strings.TrimSpace(chk.Path)
			if chk.Path == "" || !filepath.IsAbs(chk.Path) || filepath.Clean(chk.Path) != chk.Path {
				return fmt.Errorf("certificates[%d] (%s): path must be a clean absolute filesystem path", i, chk.Name)
			}

		default:
			return fmt.Errorf("certificates[%d] (%s): source must be tls or pem_file", i, chk.Name)
		}
	}
	return nil
}

// @brief Validate a decimal TCP/UDP port token in 1..65535.
// @satisfies DES-150
func validatePortString(portStr string) error {
	p, err := strconv.Atoi(strings.TrimSpace(portStr))
	if err != nil || p < 1 || p > 65535 {
		return fmt.Errorf("port %q out of range 1..65535", portStr)
	}
	return nil
}

// @brief Normalize a host or host:port server specification using defaultPort when omitted.
// @satisfies DES-150 REQ-139
func normalizeHostPort(raw, defaultPort string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("server address must not be empty")
	}
	if host, port, err := net.SplitHostPort(trimmed); err == nil {
		if strings.TrimSpace(host) == "" {
			return "", fmt.Errorf("server host must not be empty")
		}
		if err := validatePortString(port); err != nil {
			return "", err
		}
		return net.JoinHostPort(strings.TrimSpace(host), strings.TrimSpace(port)), nil
	}
	if ip := net.ParseIP(trimmed); ip != nil {
		return net.JoinHostPort(ip.String(), defaultPort), nil
	}
	if strings.Contains(trimmed, ":") {
		return "", fmt.Errorf("invalid host:port %q", trimmed)
	}
	return net.JoinHostPort(trimmed, defaultPort), nil
}
