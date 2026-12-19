package monitoring

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// HTTPTLSModuleName is the canonical identifier of the http_tls monitoring module.
	HTTPTLSModuleName      = "http_tls"
	defaultHTTPTLSInterval = 30 * time.Second
	maxProbeBodyReadBytes  = 64 << 10
	maxHeaderLines         = 256
)

// HTTPDialFunc abstracts TCP dialing for deterministic HTTP/HTTPS probe testing.
// @brief Open a TCP connection to the target address bounded by ctx.
// @satisfies DES-152 REQ-137 REQ-138
type HTTPDialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// HTTPTLSModuleOptions configures an HTTPTLSModule instance.
// @brief Configure initial HTTP/TLS checks, optional root CA pool, custom dialer, and clock hook.
// @satisfies DES-152 REQ-137 REQ-138
type HTTPTLSModuleOptions struct {
	Checks      []HTTPTLSCheck
	RootCAs     *x509.CertPool
	DialContext HTTPDialFunc
	Now         func() time.Time
}

// HTTPTLSModule probes configured HTTP/HTTPS endpoints and server TLS certificates without importing net/http or loading client private keys.
// @brief Implement the pluggable multi-target http_tls monitoring module using pure net and crypto/tls.
// @details Supports resolve_addr dialing override with SNI preservation, expected status code matching (e.g., 400 for unauthenticated mTLS checks), body substring checks, and TLS certificate expiration validation.
// @satisfies PRJ-021 CTN-024 CTN-018 CTN-019 DES-149 DES-152 REQ-133 REQ-137 REQ-138 REQ-140
type HTTPTLSModule struct {
	rootCAs     *x509.CertPool
	dialContext HTTPDialFunc
	now         func() time.Time

	mu     sync.RWMutex
	checks []HTTPTLSCheck
}

// NewHTTPTLSModule constructs an HTTPTLSModule from the provided options.
// @brief Create a pluggable http_tls monitoring module instance.
// @details Defaults DialContext to net.Dialer.DialContext and Now to time.Now().UTC(). Complexity: O(N) over initial checks.
// @param opts HTTPTLSModuleOptions carrying Checks, optional RootCAs, DialContext, and Now clock.
// @return Initialized HTTPTLSModule pointer.
// @satisfies PRJ-021 DES-152 REQ-137 REQ-138
func NewHTTPTLSModule(opts HTTPTLSModuleOptions) *HTTPTLSModule {
	dialFn := opts.DialContext
	if dialFn == nil {
		dialer := &net.Dialer{}
		dialFn = dialer.DialContext
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	spec := ChecksSpec{HTTPTLS: opts.Checks}.Clone()
	return &HTTPTLSModule{
		rootCAs:     opts.RootCAs,
		dialContext: dialFn,
		now:         nowFn,
		checks:      spec.HTTPTLS,
	}
}

// Name returns the canonical monitoring module name ("http_tls").
// @brief Return the canonical http_tls module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-152
func (m *HTTPTLSModule) Name() string {
	return HTTPTLSModuleName
}

// Enabled reports whether the http_tls module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:http-tls-enabled is yes.
// @satisfies DES-152 REQ-133
func (m *HTTPTLSModule) Enabled(cfg Config) bool {
	return cfg.HTTPTLSEnabled
}

// Interval returns the independent polling cadence configured for http_tls.
// @brief Implement ScheduledModule to supply the http_tls polling interval.
// @details Falls back to 30s when cfg.HTTPTLSInterval is non-positive. Complexity: O(1).
// @param cfg Active monitoring Config.
// @return Positive polling interval duration.
// @satisfies DES-138 REQ-133
func (m *HTTPTLSModule) Interval(cfg Config) time.Duration {
	if cfg.HTTPTLSInterval > 0 {
		return cfg.HTTPTLSInterval
	}
	return defaultHTTPTLSInterval
}

// UpdateChecks replaces the active HTTP/TLS check list safely for live SIGHUP reloads.
// @brief Update configured HTTP/TLS targets under mutex.
// @details Complexity: O(N). Side effects: replaces check slice.
// @param spec Validated ChecksSpec containing updated HTTPTLS targets.
// @satisfies DES-152 REQ-140
func (m *HTTPTLSModule) UpdateChecks(spec ChecksSpec) {
	cp := spec.Clone().HTTPTLS
	m.mu.Lock()
	m.checks = cp
	m.mu.Unlock()
}

// Probe satisfies Module by returning the synthesized aggregate sample over ProbeAll.
// @brief Execute all configured HTTP/TLS probes and return an aggregate summary Sample.
// @param ctx Bounded probe context.
// @return Synthesized aggregate Sample.
// @satisfies DES-149 DES-152 REQ-135 REQ-137
func (m *HTTPTLSModule) Probe(ctx context.Context) Sample {
	samples := m.ProbeAll(ctx)
	return aggregateSamples(HTTPTLSModuleName, samples, m.now().UTC())
}

// ProbeAll probes every configured HTTP/HTTPS endpoint and returns one Sample per target.
// @brief Execute all configured HTTP/TLS probes sequentially under bounded timeouts.
// @details Never imports net/http and never loads or transmits client private keys. Emits latency_ms, status_code, and tls_days_remaining metrics.
// @param ctx Bounded probe context.
// @return Slice of per-endpoint Sample results in configuration order.
// @satisfies PRJ-021 CTN-024 CTN-019 DES-149 DES-152 REQ-135 REQ-137 REQ-138
func (m *HTTPTLSModule) ProbeAll(ctx context.Context) []Sample {
	m.mu.RLock()
	checks := ChecksSpec{HTTPTLS: m.checks}.Clone().HTTPTLS
	m.mu.RUnlock()

	if len(checks) == 0 {
		return nil
	}
	out := make([]Sample, 0, len(checks))
	for _, chk := range checks {
		out = append(out, m.probeOne(ctx, chk))
	}
	return out
}

// @brief Probe a single HTTP/HTTPS endpoint over raw TCP/TLS preserving URL Host and SNI when resolve_addr is set.
// @satisfies DES-152 REQ-137 REQ-138
func (m *HTTPTLSModule) probeOne(ctx context.Context, chk HTTPTLSCheck) Sample {
	start := m.now().UTC()
	key := HTTPTLSModuleName + ":" + chk.Name
	parsedURL, err := url.Parse(chk.URL)
	if err != nil || parsedURL.Hostname() == "" {
		return Sample{
			Module:       HTTPTLSModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s: invalid URL", chk.Name),
			Error:        fmt.Sprintf("invalid url for %s", chk.Name),
			CheckedAt:    start.Format(time.RFC3339),
			SkipAlerting: chk.SkipAlerting,
		}
	}

	timeout := time.Duration(chk.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = defaultHTTPTimeoutSec * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	dialTarget := chk.ResolveAddr
	if dialTarget == "" {
		port := parsedURL.Port()
		if port == "" {
			if parsedURL.Scheme == "https" {
				port = "443"
			} else {
				port = "80"
			}
		}
		dialTarget = net.JoinHostPort(parsedURL.Hostname(), port)
	}

	rawConn, err := m.dialContext(reqCtx, "tcp", dialTarget)
	if err != nil {
		now := m.now().UTC()
		elapsed := maxInt64(0, now.Sub(start).Milliseconds())
		return Sample{
			Module:       HTTPTLSModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateOffline,
			Detail:       fmt.Sprintf("%s: dial failed", chk.Name),
			Error:        err.Error(),
			Metrics:      map[string]float64{"latency_ms": float64(elapsed)},
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	defer rawConn.Close()

	if deadline, ok := reqCtx.Deadline(); ok {
		_ = rawConn.SetDeadline(deadline)
	}

	var (
		conn      net.Conn = rawConn
		peerCerts []*x509.Certificate
	)
	if parsedURL.Scheme == "https" {
		tlsConn := tls.Client(rawConn, &tls.Config{
			MinVersion:         tls.VersionTLS12,
			ServerName:         parsedURL.Hostname(),
			InsecureSkipVerify: chk.InsecureSkipVerify,
			RootCAs:            m.rootCAs,
			NextProtos:         []string{"http/1.1"},
		})
		if err := tlsConn.HandshakeContext(reqCtx); err != nil {
			now := m.now().UTC()
			elapsed := maxInt64(0, now.Sub(start).Milliseconds())
			return Sample{
				Module:       HTTPTLSModuleName,
				Key:          key,
				Healthy:      false,
				State:        StateOffline,
				Detail:       fmt.Sprintf("%s: TLS handshake failed", chk.Name),
				Error:        err.Error(),
				Metrics:      map[string]float64{"latency_ms": float64(elapsed)},
				CheckedAt:    now.Format(time.RFC3339),
				DurationMs:   elapsed,
				SkipAlerting: chk.SkipAlerting,
			}
		}
		peerCerts = tlsConn.ConnectionState().PeerCertificates
		conn = tlsConn
	}

	method := chk.Method
	if method == "" {
		method = "GET"
	}
	reqURI := parsedURL.RequestURI()
	if reqURI == "" {
		reqURI = "/"
	}
	hostHeader := parsedURL.Host
	reqText := fmt.Sprintf("%s %s HTTP/1.1\r\nHost: %s\r\nUser-Agent: systemmonitor-probe\r\nAccept: */*\r\nConnection: close\r\n\r\n",
		method, reqURI, hostHeader)
	if _, err := io.WriteString(conn, reqText); err != nil {
		now := m.now().UTC()
		elapsed := maxInt64(0, now.Sub(start).Milliseconds())
		return Sample{
			Module:       HTTPTLSModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateOffline,
			Detail:       fmt.Sprintf("%s: HTTP write failed", chk.Name),
			Error:        err.Error(),
			Metrics:      map[string]float64{"latency_ms": float64(elapsed)},
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	statusCode, bodyStr, err := readHTTP1Response(conn, chk.BodyContains != "" && method != "HEAD")
	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())
	if err != nil {
		return Sample{
			Module:       HTTPTLSModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateOffline,
			Detail:       fmt.Sprintf("%s: HTTP read failed", chk.Name),
			Error:        err.Error(),
			Metrics:      map[string]float64{"latency_ms": float64(elapsed)},
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	metrics := map[string]float64{
		"latency_ms":  float64(elapsed),
		"status_code": float64(statusCode),
	}

	expected := chk.ExpectedStatus
	if len(expected) == 0 {
		expected = []int{200}
	}
	var issues []string
	if !slices.Contains(expected, statusCode) {
		issues = append(issues, fmt.Sprintf("HTTP %d (expected %v)", statusCode, expected))
	}
	if chk.BodyContains != "" && !strings.Contains(bodyStr, chk.BodyContains) {
		issues = append(issues, "expected body substring not found")
	}

	var tlsNote string
	if parsedURL.Scheme == "https" && len(peerCerts) > 0 {
		leaf := peerCerts[0]
		daysRemaining := math.Round((leaf.NotAfter.Sub(now).Hours()/24.0)*100) / 100
		metrics["tls_days_remaining"] = daysRemaining
		tlsNote = fmt.Sprintf(", TLS %.1fd", daysRemaining)
		if chk.MinTLSExpiryDays > 0 && daysRemaining < float64(chk.MinTLSExpiryDays) {
			issues = append(issues, fmt.Sprintf("TLS cert expires in %.1fd (< %dd)", daysRemaining, chk.MinTLSExpiryDays))
		}
	} else if parsedURL.Scheme == "https" && chk.MinTLSExpiryDays > 0 {
		issues = append(issues, "missing peer TLS certificate")
	}

	if len(issues) > 0 {
		return Sample{
			Module:       HTTPTLSModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: %s", chk.Name, strings.Join(issues, "; ")),
			Metrics:      metrics,
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	return Sample{
		Module:       HTTPTLSModuleName,
		Key:          key,
		Healthy:      true,
		State:        StateRunning,
		Detail:       fmt.Sprintf("%s: HTTP %d (%dms%s)", chk.Name, statusCode, elapsed, tlsNote),
		Metrics:      metrics,
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}

// @brief Parse an HTTP/1.x response status line, bounded headers, and optional bounded body without importing net/http.
// @satisfies CTN-019 DES-152 REQ-137
func readHTTP1Response(r io.Reader, readBody bool) (int, string, error) {
	br := bufio.NewReaderSize(r, 4096)
	statusLine, err := br.ReadString('\n')
	if err != nil {
		return 0, "", fmt.Errorf("failed reading HTTP status line: %w", err)
	}
	fields := strings.Fields(statusLine)
	if len(fields) < 2 || !strings.HasPrefix(strings.ToUpper(fields[0]), "HTTP/") {
		return 0, "", fmt.Errorf("malformed HTTP status line: %q", strings.TrimSpace(statusLine))
	}
	code, err := strconv.Atoi(fields[1])
	if err != nil || code < 100 || code > 599 {
		return 0, "", fmt.Errorf("invalid HTTP status code: %q", fields[1])
	}

	chunked := false
	contentLen := -1
	for i := 0; i < maxHeaderLines; i++ {
		line, err := br.ReadString('\n')
		if err != nil {
			return 0, "", fmt.Errorf("failed reading HTTP headers: %w", err)
		}
		trimmed := strings.TrimRight(line, "\r\n")
		if trimmed == "" {
			break
		}
		if colon := strings.IndexByte(trimmed, ':'); colon > 0 {
			name := strings.ToLower(strings.TrimSpace(trimmed[:colon]))
			val := strings.TrimSpace(trimmed[colon+1:])
			if name == "transfer-encoding" && strings.Contains(strings.ToLower(val), "chunked") {
				chunked = true
			} else if name == "content-length" {
				if n, convErr := strconv.Atoi(val); convErr == nil && n >= 0 {
					contentLen = n
				}
			}
		}
	}

	if !readBody {
		return code, "", nil
	}

	if chunked {
		body, err := readChunkedBounded(br, maxProbeBodyReadBytes)
		return code, body, err
	}
	limit := int64(maxProbeBodyReadBytes)
	if contentLen >= 0 && int64(contentLen) < limit {
		limit = int64(contentLen)
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(br, limit))
	if err != nil {
		return code, "", fmt.Errorf("failed reading HTTP body: %w", err)
	}
	return code, string(bodyBytes), nil
}

// @brief Read a bounded HTTP/1.1 chunked response body up to maxBytes.
// @satisfies DES-152 REQ-137
func readChunkedBounded(br *bufio.Reader, maxBytes int) (string, error) {
	var out strings.Builder
	for out.Len() < maxBytes {
		sizeLine, err := br.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return out.String(), err
		}
		hexPart := strings.TrimSpace(strings.SplitN(sizeLine, ";", 2)[0])
		if hexPart == "" {
			continue
		}
		chunkSize, err := strconv.ParseInt(hexPart, 16, 64)
		if err != nil || chunkSize < 0 {
			return out.String(), fmt.Errorf("invalid chunk size %q", hexPart)
		}
		if chunkSize == 0 {
			break
		}
		remaining := int64(maxBytes - out.Len())
		toRead := chunkSize
		if toRead > remaining {
			toRead = remaining
		}
		buf := make([]byte, toRead)
		if _, err := io.ReadFull(br, buf); err != nil {
			return out.String(), err
		}
		out.Write(buf)
		if chunkSize > toRead {
			break
		}
		_, _ = br.ReadString('\n')
	}
	return out.String(), nil
}
