package monitoring

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	// CertificatesModuleName is the canonical identifier of the certificates monitoring module.
	CertificatesModuleName      = "certificates"
	defaultCertificatesInterval = 300 * time.Second
	defaultCertificatesWarnDays = 7
	defaultCertTimeoutSec       = 5
	maxCertTimeoutSec           = 60
	maxCertPEMFileBytes         = 256 << 10
)

// Certificate lifecycle status constants emitted by CertificatesModule.
// @brief Define canonical X.509 certificate lifecycle statuses.
// @details Used in CertificateInfo.Status, Sample.State (for non-valid states), alerting escalation, and dashboard badges.
// @satisfies PRJ-024 DES-165 REQ-154 REQ-155
const (
	CertStatusValid    = "valid"
	CertStatusExpiring = "expiring"
	CertStatusExpired  = "expired"
	CertStatusError    = "error"
)

// CertDialFunc abstracts TCP dialing for deterministic TLS certificate probe testing.
// @brief Open a TCP connection to a TLS endpoint bounded by ctx.
// @satisfies DES-164 REQ-154
type CertDialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// CertificateCheck declares one TLS endpoint or local PEM file X.509 expiration check.
// @brief Configure a single TLS or PEM file certificate probe for CertificatesModule.
// @details Source must be "tls" or "pem_file"; TLS-only and file-only attributes are mutually exclusive.
// @satisfies PRJ-024 CTN-027 DES-164 DES-166 REQ-153 REQ-154 REQ-155
type CertificateCheck struct {
	Name               string `json:"name"`
	Source             string `json:"source"`
	Target             string `json:"target,omitempty"`
	ServerName         string `json:"server_name,omitempty"`
	TimeoutSec         int    `json:"timeout_sec,omitempty"`
	InsecureSkipVerify bool   `json:"insecure_skip_verify,omitempty"`
	Path               string `json:"path,omitempty"`
	WarnDays           int    `json:"warn_days,omitempty"`
	SkipAlerting       bool   `json:"skip_alerting,omitempty"`
}

// CertificatesModuleOptions configures a CertificatesModule instance.
// @brief Configure initial certificate checks, default warning threshold, optional root CA pool, custom dialer, and clock hook.
// @satisfies DES-164 REQ-152 REQ-154 REQ-155
type CertificatesModuleOptions struct {
	Checks      []CertificateCheck
	WarnDays    int
	RootCAs     *x509.CertPool
	DialContext CertDialFunc
	Now         func() time.Time
}

// CertificatesModule probes configured TLS endpoints and local PEM files for X.509 certificate expiration without root privileges or private-key access.
// @brief Implement the pluggable multi-target certificates monitoring module using Go standard library crypto/tls, crypto/x509, and encoding/pem.
// @details Implements Module, ScheduledModule, MultiProbeModule, ConfigurableModule, and ConfigAwareModule; extracts leaf X.509 metadata even when expired and classifies valid, expiring, expired, and error states.
// @satisfies PRJ-024 CTN-027 CTN-019 DES-149 DES-164 DES-165 REQ-152 REQ-154 REQ-155
type CertificatesModule struct {
	rootCAs     *x509.CertPool
	dialContext CertDialFunc
	now         func() time.Time

	mu       sync.RWMutex
	checks   []CertificateCheck
	warnDays int
}

// NewCertificatesModule constructs a CertificatesModule from the provided options.
// @brief Create a pluggable certificates monitoring module instance.
// @details Defaults DialContext to net.Dialer.DialContext, Now to time.Now().UTC(), and WarnDays to 7. Complexity: O(N) over initial checks.
// @param opts CertificatesModuleOptions carrying Checks, WarnDays, optional RootCAs, DialContext, and Now clock.
// @return Initialized CertificatesModule pointer.
// @satisfies PRJ-024 DES-164 REQ-152 REQ-154 REQ-155
func NewCertificatesModule(opts CertificatesModuleOptions) *CertificatesModule {
	dialFn := opts.DialContext
	if dialFn == nil {
		dialer := &net.Dialer{}
		dialFn = dialer.DialContext
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	warnDays := opts.WarnDays
	if warnDays <= 0 {
		warnDays = defaultCertificatesWarnDays
	}
	spec := ChecksSpec{Certificates: opts.Checks}.Clone()
	return &CertificatesModule{
		rootCAs:     opts.RootCAs,
		dialContext: dialFn,
		now:         nowFn,
		checks:      spec.Certificates,
		warnDays:    warnDays,
	}
}

// Name returns the canonical monitoring module name ("certificates").
// @brief Return the canonical certificates module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-164
func (m *CertificatesModule) Name() string {
	return CertificatesModuleName
}

// Enabled reports whether the certificates module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:certificates-enabled is yes.
// @satisfies DES-164 REQ-152
func (m *CertificatesModule) Enabled(cfg Config) bool {
	return cfg.CertificatesEnabled
}

// Interval returns the independent polling cadence configured for certificates.
// @brief Implement ScheduledModule to supply the certificates polling interval.
// @details Falls back to 300s when cfg.CertificatesInterval is non-positive. Complexity: O(1).
// @param cfg Active monitoring Config.
// @return Positive polling interval duration.
// @satisfies DES-138 DES-164 REQ-152
func (m *CertificatesModule) Interval(cfg Config) time.Duration {
	if cfg.CertificatesInterval > 0 {
		return cfg.CertificatesInterval
	}
	return defaultCertificatesInterval
}

// UpdateChecks replaces the active certificate check list safely for live SIGHUP reloads.
// @brief Update configured certificate targets under mutex.
// @details Complexity: O(N). Side effects: replaces check slice.
// @param spec Validated ChecksSpec containing updated Certificates targets.
// @satisfies DES-164 DES-166 REQ-140
func (m *CertificatesModule) UpdateChecks(spec ChecksSpec) {
	cp := spec.Clone().Certificates
	m.mu.Lock()
	m.checks = cp
	m.mu.Unlock()
}

// UpdateConfig updates the module's default warning threshold from monitoring.Config.
// @brief Propagate monitoring:certificates-warn-days on Runner initialization and live SIGHUP reloads.
// @details Ignores non-positive WarnDays values and preserves the 7-day default. Complexity: O(1).
// @param cfg Active monitoring Config.
// @satisfies DES-164 DES-166 REQ-152
func (m *CertificatesModule) UpdateConfig(cfg Config) {
	warn := cfg.CertificatesWarnDays
	if warn <= 0 {
		warn = defaultCertificatesWarnDays
	}
	m.mu.Lock()
	m.warnDays = warn
	m.mu.Unlock()
}

// Probe satisfies Module by returning the synthesized aggregate sample over ProbeAll.
// @brief Execute all configured certificate probes and return an aggregate summary Sample.
// @param ctx Bounded probe context.
// @return Synthesized aggregate Sample.
// @satisfies DES-149 DES-164 REQ-135 REQ-154 REQ-155
func (m *CertificatesModule) Probe(ctx context.Context) Sample {
	samples := m.ProbeAll(ctx)
	return aggregateSamples(CertificatesModuleName, samples, m.now().UTC())
}

// ProbeAll probes every configured TLS endpoint and PEM file and returns one Sample per target.
// @brief Execute all configured X.509 certificate probes sequentially under bounded timeouts.
// @details Never imports net/http or src/alerting and never reads or exposes private keys. Emits key "certificates:<name>", CertificateInfo, and days_remaining/not_after_unix/warn_days/expiring/expired metrics.
// @param ctx Bounded probe context.
// @return Slice of per-certificate Sample results in configuration order.
// @satisfies PRJ-024 CTN-027 CTN-019 DES-149 DES-164 DES-165 REQ-135 REQ-154 REQ-155
func (m *CertificatesModule) ProbeAll(ctx context.Context) []Sample {
	m.mu.RLock()
	checks := ChecksSpec{Certificates: m.checks}.Clone().Certificates
	warnDays := m.warnDays
	m.mu.RUnlock()

	if warnDays <= 0 {
		warnDays = defaultCertificatesWarnDays
	}
	if len(checks) == 0 {
		return nil
	}
	out := make([]Sample, 0, len(checks))
	for _, chk := range checks {
		out = append(out, m.probeOne(ctx, chk, warnDays))
	}
	return out
}

// @brief Dispatch one certificate check to the TLS or PEM file probe path.
// @satisfies DES-164 REQ-154 REQ-155
func (m *CertificatesModule) probeOne(ctx context.Context, chk CertificateCheck, defaultWarnDays int) Sample {
	warnDays := chk.WarnDays
	if warnDays <= 0 {
		warnDays = defaultWarnDays
	}
	switch chk.Source {
	case "tls":
		return m.probeTLS(ctx, chk, warnDays)
	case "pem_file":
		return m.probePEMFile(ctx, chk, warnDays)
	default:
		now := m.now().UTC()
		return certErrorSample(chk, chk.Source, chk.Target, warnDays, nil, now, 0, fmt.Sprintf("unsupported certificate source %q", chk.Source))
	}
}

// @brief Probe a remote TLS endpoint, extracting the leaf X.509 certificate even when expired before verifying the chain.
// @satisfies CTN-027 DES-164 DES-165 REQ-154
func (m *CertificatesModule) probeTLS(ctx context.Context, chk CertificateCheck, warnDays int) Sample {
	start := m.now().UTC()
	host, _, err := net.SplitHostPort(chk.Target)
	if err != nil || strings.TrimSpace(host) == "" {
		return certErrorSample(chk, "tls", chk.Target, warnDays, nil, start, 0, fmt.Sprintf("invalid tls target %q", chk.Target))
	}
	serverName := strings.TrimSpace(chk.ServerName)
	if serverName == "" {
		serverName = strings.TrimSpace(host)
	}

	timeout := time.Duration(chk.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = defaultCertTimeoutSec * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	rawConn, err := m.dialContext(reqCtx, "tcp", chk.Target)
	if err != nil {
		now := m.now().UTC()
		elapsed := maxInt64(0, now.Sub(start).Milliseconds())
		return certErrorSample(chk, "tls", chk.Target, warnDays, nil, now, elapsed, fmt.Sprintf("dial failed: %v", err))
	}
	defer rawConn.Close()

	if deadline, ok := reqCtx.Deadline(); ok {
		_ = rawConn.SetDeadline(deadline)
	}

	// Capture PeerCertificates first so expired leaf certificates still report full X.509 metadata and "expired" status.
	tlsConn := tls.Client(rawConn, &tls.Config{
		MinVersion:         tls.VersionTLS12,
		ServerName:         serverName,
		InsecureSkipVerify: true,
	})
	if err := tlsConn.HandshakeContext(reqCtx); err != nil {
		now := m.now().UTC()
		elapsed := maxInt64(0, now.Sub(start).Milliseconds())
		return certErrorSample(chk, "tls", chk.Target, warnDays, nil, now, elapsed, fmt.Sprintf("TLS handshake failed: %v", err))
	}

	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())
	peerCerts := tlsConn.ConnectionState().PeerCertificates
	if len(peerCerts) == 0 {
		return certErrorSample(chk, "tls", chk.Target, warnDays, nil, now, elapsed, "missing peer TLS certificate")
	}

	leaf := peerCerts[0]
	if now.Before(leaf.NotBefore) {
		return certErrorSample(chk, "tls", chk.Target, warnDays, leaf, now, elapsed,
			fmt.Sprintf("certificate not valid before %s", leaf.NotBefore.UTC().Format(time.RFC3339)))
	}
	if !now.Before(leaf.NotAfter) {
		return classifyCertificate(chk, "tls", chk.Target, leaf, now, elapsed, warnDays)
	}

	if !chk.InsecureSkipVerify {
		intermediates := x509.NewCertPool()
		for _, ic := range peerCerts[1:] {
			intermediates.AddCert(ic)
		}
		verifyOpts := x509.VerifyOptions{
			DNSName:       serverName,
			Roots:         m.rootCAs,
			Intermediates: intermediates,
			CurrentTime:   now,
			KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		}
		if _, err := leaf.Verify(verifyOpts); err != nil {
			return certErrorSample(chk, "tls", chk.Target, warnDays, leaf, now, elapsed, fmt.Sprintf("certificate verification failed: %v", err))
		}
	}

	return classifyCertificate(chk, "tls", chk.Target, leaf, now, elapsed, warnDays)
}

// @brief Probe a local PEM file with a 256 KiB read cap, parsing only the first CERTIFICATE block without inspecting private keys.
// @satisfies CTN-027 DES-164 DES-165 REQ-155
func (m *CertificatesModule) probePEMFile(ctx context.Context, chk CertificateCheck, warnDays int) Sample {
	start := m.now().UTC()
	if err := ctx.Err(); err != nil {
		return certErrorSample(chk, "pem_file", chk.Path, warnDays, nil, start, 0, fmt.Sprintf("probe canceled: %v", err))
	}

	statInfo, err := os.Stat(chk.Path)
	if err != nil {
		now := m.now().UTC()
		elapsed := maxInt64(0, now.Sub(start).Milliseconds())
		return certErrorSample(chk, "pem_file", chk.Path, warnDays, nil, now, elapsed, fmt.Sprintf("cannot stat PEM file: %v", err))
	}
	if statInfo.IsDir() {
		now := m.now().UTC()
		elapsed := maxInt64(0, now.Sub(start).Milliseconds())
		return certErrorSample(chk, "pem_file", chk.Path, warnDays, nil, now, elapsed, "PEM path is a directory")
	}
	if statInfo.Size() > maxCertPEMFileBytes {
		now := m.now().UTC()
		elapsed := maxInt64(0, now.Sub(start).Milliseconds())
		return certErrorSample(chk, "pem_file", chk.Path, warnDays, nil, now, elapsed,
			fmt.Sprintf("PEM file exceeds maximum size of %d bytes", maxCertPEMFileBytes))
	}

	f, err := os.Open(chk.Path)
	if err != nil {
		now := m.now().UTC()
		elapsed := maxInt64(0, now.Sub(start).Milliseconds())
		return certErrorSample(chk, "pem_file", chk.Path, warnDays, nil, now, elapsed, fmt.Sprintf("cannot open PEM file: %v", err))
	}
	data, readErr := io.ReadAll(io.LimitReader(f, maxCertPEMFileBytes+1))
	_ = f.Close()

	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())
	if readErr != nil {
		return certErrorSample(chk, "pem_file", chk.Path, warnDays, nil, now, elapsed, fmt.Sprintf("cannot read PEM file: %v", readErr))
	}
	if len(data) > maxCertPEMFileBytes {
		return certErrorSample(chk, "pem_file", chk.Path, warnDays, nil, now, elapsed,
			fmt.Sprintf("PEM file exceeds maximum size of %d bytes", maxCertPEMFileBytes))
	}

	var certDER []byte
	rest := data
	for len(rest) > 0 {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		if block.Type == "CERTIFICATE" {
			certDER = block.Bytes
			break
		}
	}
	if len(certDER) == 0 {
		return certErrorSample(chk, "pem_file", chk.Path, warnDays, nil, now, elapsed, "no CERTIFICATE PEM block found")
	}

	leaf, err := x509.ParseCertificate(certDER)
	if err != nil {
		return certErrorSample(chk, "pem_file", chk.Path, warnDays, nil, now, elapsed, fmt.Sprintf("invalid X.509 certificate: %v", err))
	}
	if now.Before(leaf.NotBefore) {
		return certErrorSample(chk, "pem_file", chk.Path, warnDays, leaf, now, elapsed,
			fmt.Sprintf("certificate not valid before %s", leaf.NotBefore.UTC().Format(time.RFC3339)))
	}

	return classifyCertificate(chk, "pem_file", chk.Path, leaf, now, elapsed, warnDays)
}

// @brief Classify a parsed X.509 certificate into valid, expiring, or expired and build its Sample and metrics.
// @satisfies DES-165 REQ-154 REQ-155
func classifyCertificate(
	chk CertificateCheck,
	source string,
	target string,
	leaf *x509.Certificate,
	now time.Time,
	elapsed int64,
	warnDays int,
) Sample {
	key := CertificatesModuleName + ":" + chk.Name
	info := buildCertInfo(chk.Name, source, target, leaf, now, warnDays)
	notAfterUTC := leaf.NotAfter.UTC()
	remaining := notAfterUTC.Sub(now)
	warnWindow := time.Duration(warnDays) * 24 * time.Hour

	metrics := map[string]float64{
		"days_remaining": info.DaysRemaining,
		"not_after_unix": float64(notAfterUTC.Unix()),
		"warn_days":      float64(warnDays),
		"expiring":       0,
		"expired":        0,
	}

	if !now.Before(notAfterUTC) {
		info.Status = CertStatusExpired
		metrics["expired"] = 1
		return Sample{
			Module:       CertificatesModuleName,
			Key:          key,
			Healthy:      false,
			State:        CertStatusExpired,
			Detail:       fmt.Sprintf("%s: certificate expired (%.2fd, not_after %s)", chk.Name, info.DaysRemaining, info.NotAfter),
			Metrics:      metrics,
			Certificate:  &info,
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	if remaining <= warnWindow {
		info.Status = CertStatusExpiring
		metrics["expiring"] = 1
		return Sample{
			Module:       CertificatesModuleName,
			Key:          key,
			Healthy:      false,
			State:        CertStatusExpiring,
			Detail:       fmt.Sprintf("%s: certificate expiring in %.2fd (warn <= %dd, not_after %s)", chk.Name, info.DaysRemaining, warnDays, info.NotAfter),
			Metrics:      metrics,
			Certificate:  &info,
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	info.Status = CertStatusValid
	return Sample{
		Module:       CertificatesModuleName,
		Key:          key,
		Healthy:      true,
		State:        StateRunning,
		Detail:       fmt.Sprintf("%s: certificate valid (%.2fd remaining, not_after %s)", chk.Name, info.DaysRemaining, info.NotAfter),
		Metrics:      metrics,
		Certificate:  &info,
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}

// @brief Construct an error Sample with public CertificateInfo metadata when a probe or validation fails.
// @satisfies CTN-027 DES-165 REQ-154 REQ-155
func certErrorSample(
	chk CertificateCheck,
	source string,
	target string,
	warnDays int,
	leaf *x509.Certificate,
	now time.Time,
	elapsed int64,
	errMsg string,
) Sample {
	key := CertificatesModuleName + ":" + chk.Name
	metrics := map[string]float64{
		"warn_days": float64(warnDays),
		"expiring":  0,
		"expired":   0,
	}
	var info CertificateInfo
	if leaf != nil {
		info = buildCertInfo(chk.Name, source, target, leaf, now, warnDays)
		metrics["days_remaining"] = info.DaysRemaining
		metrics["not_after_unix"] = float64(leaf.NotAfter.UTC().Unix())
	} else {
		info = CertificateInfo{
			Name:     chk.Name,
			Source:   source,
			Target:   target,
			WarnDays: warnDays,
		}
	}
	info.Status = CertStatusError
	return Sample{
		Module:       CertificatesModuleName,
		Key:          key,
		Healthy:      false,
		State:        CertStatusError,
		Detail:       fmt.Sprintf("%s: %s", chk.Name, errMsg),
		Metrics:      metrics,
		Certificate:  &info,
		Error:        errMsg,
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}

// @brief Extract public X.509 metadata fields into CertificateInfo without private-key material.
// @satisfies CTN-027 DES-165 REQ-154 REQ-155
func buildCertInfo(name, source, target string, leaf *x509.Certificate, now time.Time, warnDays int) CertificateInfo {
	serial := ""
	if leaf.SerialNumber != nil {
		serial = strings.ToUpper(leaf.SerialNumber.Text(16))
	}
	daysRemaining := math.Round((leaf.NotAfter.UTC().Sub(now).Hours()/24.0)*100) / 100
	return CertificateInfo{
		Name:          name,
		Source:        source,
		Target:        target,
		Subject:       leaf.Subject.String(),
		Issuer:        leaf.Issuer.String(),
		Serial:        serial,
		NotBefore:     leaf.NotBefore.UTC().Format(time.RFC3339),
		NotAfter:      leaf.NotAfter.UTC().Format(time.RFC3339),
		DaysRemaining: daysRemaining,
		WarnDays:      warnDays,
	}
}
