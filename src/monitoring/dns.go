package monitoring

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	// DNSModuleName is the canonical identifier of the dns monitoring module.
	DNSModuleName      = "dns"
	defaultDNSInterval = 30 * time.Second
)

// DNSLookupFunc abstracts system-stub DNS resolution for deterministic unit testing.
// @brief Resolve a hostname to IP addresses bounded by ctx.
// @satisfies DES-153 REQ-139
type DNSLookupFunc func(ctx context.Context, host string) ([]net.IPAddr, error)

// DNSDialFunc abstracts UDP/TCP connection dialing for direct DNS server queries.
// @brief Open a UDP or TCP connection to a target DNS server bounded by ctx.
// @satisfies DES-153 REQ-139
type DNSDialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// DNSModuleOptions configures a DNSModule instance.
// @brief Configure initial DNS checks, optional system resolver, dialer, and clock hook.
// @satisfies DES-153 REQ-139
type DNSModuleOptions struct {
	Checks       []DNSCheck
	SystemLookup DNSLookupFunc
	DialContext  DNSDialFunc
	Now          func() time.Time
}

// DNSModule probes live DNS resolution using system stub or direct UDP/TCP queries via Go stdlib net.Resolver.
// @brief Implement the pluggable multi-target dns monitoring module.
// @details Validates resolved IP addresses against expected_ips (or non-empty answers) and records latency_ms and answer_count metrics.
// @satisfies PRJ-021 CTN-024 CTN-019 DES-149 DES-153 REQ-133 REQ-139 REQ-140
type DNSModule struct {
	systemLookup DNSLookupFunc
	dialContext  DNSDialFunc
	now          func() time.Time

	mu     sync.RWMutex
	checks []DNSCheck
}

// NewDNSModule constructs a DNSModule from the provided options.
// @brief Create a pluggable dns monitoring module instance.
// @details Defaults SystemLookup to net.DefaultResolver.LookupIPAddr, DialContext to net.Dialer.DialContext, and Now to time.Now().UTC().
// @param opts DNSModuleOptions carrying Checks and optional hooks.
// @return Initialized DNSModule pointer.
// @satisfies PRJ-021 DES-153 REQ-139
func NewDNSModule(opts DNSModuleOptions) *DNSModule {
	sysLookup := opts.SystemLookup
	if sysLookup == nil {
		sysLookup = net.DefaultResolver.LookupIPAddr
	}
	dialFn := opts.DialContext
	if dialFn == nil {
		dialer := &net.Dialer{}
		dialFn = dialer.DialContext
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	spec := ChecksSpec{DNS: opts.Checks}.Clone()
	return &DNSModule{
		systemLookup: sysLookup,
		dialContext:  dialFn,
		now:          nowFn,
		checks:       spec.DNS,
	}
}

// Name returns the canonical monitoring module name ("dns").
// @brief Return the canonical dns module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-153
func (m *DNSModule) Name() string {
	return DNSModuleName
}

// Enabled reports whether the dns module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:dns-enabled is yes.
// @satisfies DES-153 REQ-133
func (m *DNSModule) Enabled(cfg Config) bool {
	return cfg.DNSEnabled
}

// Interval returns the independent polling cadence configured for dns.
// @brief Implement ScheduledModule to supply the dns polling interval.
// @details Falls back to 30s when cfg.DNSInterval is non-positive. Complexity: O(1).
// @param cfg Active monitoring Config.
// @return Positive polling interval duration.
// @satisfies DES-138 REQ-133
func (m *DNSModule) Interval(cfg Config) time.Duration {
	if cfg.DNSInterval > 0 {
		return cfg.DNSInterval
	}
	return defaultDNSInterval
}

// UpdateChecks replaces the active DNS check list safely for live SIGHUP reloads.
// @brief Update configured DNS targets under mutex.
// @details Complexity: O(N). Side effects: replaces check slice.
// @param spec Validated ChecksSpec containing updated DNS targets.
// @satisfies DES-153 REQ-140
func (m *DNSModule) UpdateChecks(spec ChecksSpec) {
	cp := spec.Clone().DNS
	m.mu.Lock()
	m.checks = cp
	m.mu.Unlock()
}

// Probe satisfies Module by returning the synthesized aggregate sample over ProbeAll.
// @brief Execute all configured DNS probes and return an aggregate summary Sample.
// @param ctx Bounded probe context.
// @return Synthesized aggregate Sample.
// @satisfies DES-149 DES-153 REQ-135 REQ-139
func (m *DNSModule) Probe(ctx context.Context) Sample {
	samples := m.ProbeAll(ctx)
	return aggregateSamples(DNSModuleName, samples, m.now().UTC())
}

// ProbeAll probes every configured DNS target and returns one Sample per query.
// @brief Execute all configured DNS probes sequentially under bounded timeouts.
// @details Emits key "dns:<name>" with latency_ms and answer_count metrics.
// @param ctx Bounded probe context.
// @return Slice of per-query Sample results in configuration order.
// @satisfies PRJ-021 CTN-024 DES-149 DES-153 REQ-135 REQ-139
func (m *DNSModule) ProbeAll(ctx context.Context) []Sample {
	m.mu.RLock()
	checks := ChecksSpec{DNS: m.checks}.Clone().DNS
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

// @brief Execute a single DNS lookup in system, udp, or tcp mode and validate expected IPs.
// @satisfies DES-153 REQ-139
func (m *DNSModule) probeOne(ctx context.Context, chk DNSCheck) Sample {
	start := m.now().UTC()
	key := DNSModuleName + ":" + chk.Name
	timeout := time.Duration(chk.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = defaultDNSTimeoutSec * time.Second
	}
	qCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var (
		addrs []net.IPAddr
		err   error
	)
	mode := chk.Mode
	if mode == "" {
		mode = "system"
	}
	switch mode {
	case "system":
		addrs, err = m.systemLookup(qCtx, chk.Query)
	case "udp", "tcp":
		proto := mode
		server := chk.Server
		resolver := &net.Resolver{
			PreferGo: true,
			Dial: func(dctx context.Context, _, _ string) (net.Conn, error) {
				return m.dialContext(dctx, proto, server)
			},
		}
		addrs, err = resolver.LookupIPAddr(qCtx, chk.Query)
	default:
		err = fmt.Errorf("unsupported dns mode %q", mode)
	}

	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())
	if err != nil {
		return Sample{
			Module:       DNSModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateOffline,
			Detail:       fmt.Sprintf("%s (%s %s): lookup failed", chk.Name, mode, chk.Query),
			Error:        err.Error(),
			Metrics:      map[string]float64{"latency_ms": float64(elapsed), "answer_count": 0},
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	gotIPs := make([]string, 0, len(addrs))
	for _, a := range addrs {
		if a.IP != nil {
			ipStr := a.IP.String()
			if !slices.Contains(gotIPs, ipStr) {
				gotIPs = append(gotIPs, ipStr)
			}
		}
	}
	metrics := map[string]float64{
		"latency_ms":   float64(elapsed),
		"answer_count": float64(len(gotIPs)),
	}

	if len(gotIPs) == 0 {
		return Sample{
			Module:       DNSModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s (%s %s): no IP records returned", chk.Name, mode, chk.Query),
			Metrics:      metrics,
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	if len(chk.ExpectedIPs) > 0 {
		var missing []string
		for _, want := range chk.ExpectedIPs {
			if !slices.Contains(gotIPs, want) {
				missing = append(missing, want)
			}
		}
		if len(missing) > 0 {
			return Sample{
				Module:       DNSModuleName,
				Key:          key,
				Healthy:      false,
				State:        StateDegraded,
				Detail:       fmt.Sprintf("%s (%s %s): missing expected IP(s) %s (got %s)", chk.Name, mode, chk.Query, strings.Join(missing, ","), strings.Join(gotIPs, ",")),
				Metrics:      metrics,
				CheckedAt:    now.Format(time.RFC3339),
				DurationMs:   elapsed,
				SkipAlerting: chk.SkipAlerting,
			}
		}
	}

	targetDesc := mode
	if chk.Server != "" {
		targetDesc = mode + "@" + chk.Server
	}
	return Sample{
		Module:       DNSModuleName,
		Key:          key,
		Healthy:      true,
		State:        StateRunning,
		Detail:       fmt.Sprintf("%s (%s %s -> %s, %dms)", chk.Name, targetDesc, chk.Query, strings.Join(gotIPs, ","), elapsed),
		Metrics:      metrics,
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}
