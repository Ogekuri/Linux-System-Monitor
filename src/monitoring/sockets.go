package monitoring

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// SocketsModuleName is the canonical identifier of the sockets monitoring module.
	SocketsModuleName      = "sockets"
	defaultSocketsInterval = 30 * time.Second
)

// SocketCheck declares one listening-socket presence, loopback-only, or forbidden-port rule.
// @brief Configure a single TCP/UDP listening socket rule for SocketsModule.
// @details When Forbidden is true, any listener on Port for Proto fails the check; otherwise a matching listener is required and LoopbackOnly rejects non-loopback binds on the same port.
// @satisfies PRJ-022 CTN-025 DES-156 REQ-143 REQ-144
type SocketCheck struct {
	Name         string `json:"name"`
	Proto        string `json:"proto"`
	Port         int    `json:"port"`
	BindAddr     string `json:"bind_addr,omitempty"`
	LoopbackOnly bool   `json:"loopback_only,omitempty"`
	Forbidden    bool   `json:"forbidden,omitempty"`
	SkipAlerting bool   `json:"skip_alerting,omitempty"`
}

// SocketsModuleOptions configures a SocketsModule instance.
// @brief Configure injectable procfs root, initial socket checks, and optional clock hook.
// @satisfies DES-156 REQ-144
type SocketsModuleOptions struct {
	ProcRoot string
	Checks   []SocketCheck
	Now      func() time.Time
}

type procListener struct {
	proto string
	ip    net.IP
	port  int
}

// SocketsModule verifies required and forbidden TCP/UDP listening sockets via Linux /proc/net/{tcp,tcp6,udp,udp6}.
// @brief Implement the pluggable multi-target sockets monitoring module without root privileges or subprocesses.
// @details Reads world-readable procfs tables using Go stdlib only and supports loopback-only invariants and forbidden port rules.
// @satisfies PRJ-022 CTN-025 CTN-019 DES-149 DES-156 REQ-142 REQ-144
type SocketsModule struct {
	procRoot string
	now      func() time.Time

	mu     sync.RWMutex
	checks []SocketCheck
}

// NewSocketsModule constructs a SocketsModule from the provided options.
// @brief Create a pluggable sockets monitoring module instance.
// @details Defaults ProcRoot to "/proc" and Now to time.Now().UTC(). Complexity: O(N) over initial checks.
// @param opts SocketsModuleOptions carrying ProcRoot, Checks, and optional Now clock.
// @return Initialized SocketsModule pointer.
// @satisfies PRJ-022 DES-156 REQ-144
func NewSocketsModule(opts SocketsModuleOptions) *SocketsModule {
	procRoot := strings.TrimSpace(opts.ProcRoot)
	if procRoot == "" {
		procRoot = "/proc"
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	spec := ChecksSpec{Sockets: opts.Checks}.Clone()
	return &SocketsModule{
		procRoot: procRoot,
		now:      nowFn,
		checks:   spec.Sockets,
	}
}

// Name returns the canonical monitoring module name ("sockets").
// @brief Return the canonical sockets module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-156
func (m *SocketsModule) Name() string {
	return SocketsModuleName
}

// Enabled reports whether the sockets module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:sockets-enabled is yes.
// @satisfies DES-156 REQ-142
func (m *SocketsModule) Enabled(cfg Config) bool {
	return cfg.SocketsEnabled
}

// Interval returns the independent polling cadence configured for sockets.
// @brief Implement ScheduledModule to supply the sockets polling interval.
// @details Falls back to 30s when cfg.SocketsInterval is non-positive. Complexity: O(1).
// @param cfg Active monitoring Config.
// @return Positive polling interval duration.
// @satisfies DES-138 REQ-142
func (m *SocketsModule) Interval(cfg Config) time.Duration {
	if cfg.SocketsInterval > 0 {
		return cfg.SocketsInterval
	}
	return defaultSocketsInterval
}

// UpdateChecks replaces the active socket check list safely for live SIGHUP reloads.
// @brief Update configured socket checks under mutex.
// @details Complexity: O(N). Side effects: replaces check slice.
// @param spec Validated ChecksSpec containing updated Sockets targets.
// @satisfies DES-156 DES-160 REQ-140
func (m *SocketsModule) UpdateChecks(spec ChecksSpec) {
	cp := spec.Clone().Sockets
	m.mu.Lock()
	m.checks = cp
	m.mu.Unlock()
}

// Probe satisfies Module by returning the synthesized aggregate sample over ProbeAll.
// @brief Execute all configured socket checks and return an aggregate summary Sample.
// @param ctx Bounded probe context.
// @return Synthesized aggregate Sample.
// @satisfies DES-149 DES-156 REQ-135 REQ-144
func (m *SocketsModule) Probe(ctx context.Context) Sample {
	samples := m.ProbeAll(ctx)
	return aggregateSamples(SocketsModuleName, samples, m.now().UTC())
}

// ProbeAll reads Linux /proc/net/{tcp,tcp6,udp,udp6} once and evaluates all configured socket rules.
// @brief Evaluate every configured required/loopback-only/forbidden socket rule against procfs tables.
// @details Emits one Sample per rule (key "sockets:<name>"). Complexity: O(L + R) over L listeners and R rules.
// @param ctx Bounded probe context.
// @return Slice of per-rule Sample results in configuration order.
// @satisfies PRJ-022 CTN-025 DES-149 DES-156 REQ-135 REQ-144
func (m *SocketsModule) ProbeAll(ctx context.Context) []Sample {
	m.mu.RLock()
	checks := ChecksSpec{Sockets: m.checks}.Clone().Sockets
	m.mu.RUnlock()

	if len(checks) == 0 {
		return nil
	}

	start := m.now().UTC()
	if err := ctx.Err(); err != nil {
		out := make([]Sample, 0, len(checks))
		for _, chk := range checks {
			out = append(out, Sample{
				Module:       SocketsModuleName,
				Key:          SocketsModuleName + ":" + chk.Name,
				Healthy:      false,
				State:        StateUnknown,
				Detail:       fmt.Sprintf("%s: probe canceled", chk.Name),
				Error:        err.Error(),
				CheckedAt:    start.Format(time.RFC3339),
				SkipAlerting: chk.SkipAlerting,
			})
		}
		return out
	}

	listeners, readErr := readProcListeners(m.procRoot)
	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())

	out := make([]Sample, 0, len(checks))
	for _, chk := range checks {
		key := SocketsModuleName + ":" + chk.Name
		if readErr != nil {
			out = append(out, Sample{
				Module:       SocketsModuleName,
				Key:          key,
				Healthy:      false,
				State:        StateUnknown,
				Detail:       fmt.Sprintf("%s: procfs read error", chk.Name),
				Error:        readErr.Error(),
				CheckedAt:    now.Format(time.RFC3339),
				DurationMs:   elapsed,
				SkipAlerting: chk.SkipAlerting,
			})
			continue
		}
		out = append(out, evaluateSocketCheck(chk, listeners, now, elapsed))
	}
	return out
}

// @brief Evaluate one socket check rule against parsed procfs listeners.
// @satisfies DES-156 REQ-144
func evaluateSocketCheck(chk SocketCheck, listeners []procListener, now time.Time, elapsed int64) Sample {
	key := SocketsModuleName + ":" + chk.Name
	var matched []procListener
	for _, l := range listeners {
		if l.port != chk.Port {
			continue
		}
		if chk.Proto != "any" && l.proto != chk.Proto {
			continue
		}
		matched = append(matched, l)
	}

	if chk.Forbidden {
		if len(matched) > 0 {
			addrs := formatListenerAddrs(matched)
			return Sample{
				Module:       SocketsModuleName,
				Key:          key,
				Healthy:      false,
				State:        StateDegraded,
				Detail:       fmt.Sprintf("%s: forbidden %s/%d listening on %s", chk.Name, chk.Proto, chk.Port, addrs),
				Metrics:      map[string]float64{"listener_count": float64(len(matched))},
				CheckedAt:    now.Format(time.RFC3339),
				DurationMs:   elapsed,
				SkipAlerting: chk.SkipAlerting,
			}
		}
		return Sample{
			Module:       SocketsModuleName,
			Key:          key,
			Healthy:      true,
			State:        StateRunning,
			Detail:       fmt.Sprintf("%s: forbidden %s/%d absent", chk.Name, chk.Proto, chk.Port),
			Metrics:      map[string]float64{"listener_count": 0},
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	if len(matched) == 0 {
		return Sample{
			Module:       SocketsModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: required %s/%d not listening", chk.Name, chk.Proto, chk.Port),
			Metrics:      map[string]float64{"listener_count": 0},
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}

	if chk.LoopbackOnly {
		var nonLoopback []procListener
		hasLoopback := false
		for _, l := range matched {
			if l.ip != nil && l.ip.IsLoopback() {
				hasLoopback = true
			} else {
				nonLoopback = append(nonLoopback, l)
			}
		}
		if len(nonLoopback) > 0 || !hasLoopback {
			return Sample{
				Module:       SocketsModuleName,
				Key:          key,
				Healthy:      false,
				State:        StateDegraded,
				Detail:       fmt.Sprintf("%s: %s/%d violated loopback_only (listeners: %s)", chk.Name, chk.Proto, chk.Port, formatListenerAddrs(matched)),
				Metrics:      map[string]float64{"listener_count": float64(len(matched))},
				CheckedAt:    now.Format(time.RFC3339),
				DurationMs:   elapsed,
				SkipAlerting: chk.SkipAlerting,
			}
		}
	}

	if chk.BindAddr != "" {
		wantIP := net.ParseIP(chk.BindAddr)
		foundBind := false
		for _, l := range matched {
			if l.ip != nil && wantIP != nil && l.ip.Equal(wantIP) {
				foundBind = true
				break
			}
		}
		if !foundBind {
			return Sample{
				Module:       SocketsModuleName,
				Key:          key,
				Healthy:      false,
				State:        StateDegraded,
				Detail:       fmt.Sprintf("%s: %s/%d not bound on %s (found: %s)", chk.Name, chk.Proto, chk.Port, chk.BindAddr, formatListenerAddrs(matched)),
				Metrics:      map[string]float64{"listener_count": float64(len(matched))},
				CheckedAt:    now.Format(time.RFC3339),
				DurationMs:   elapsed,
				SkipAlerting: chk.SkipAlerting,
			}
		}
	}

	return Sample{
		Module:       SocketsModuleName,
		Key:          key,
		Healthy:      true,
		State:        StateRunning,
		Detail:       fmt.Sprintf("%s: %s/%d listening (%s)", chk.Name, chk.Proto, chk.Port, formatListenerAddrs(matched)),
		Metrics:      map[string]float64{"listener_count": float64(len(matched))},
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}

// @brief Read listening TCP and bound UDP sockets from procfs tables.
// @satisfies DES-156 REQ-144
func readProcListeners(procRoot string) ([]procListener, error) {
	tables := []struct {
		file      string
		proto     string
		wantState string
		ipv6      bool
	}{
		{"tcp", "tcp", "0A", false},
		{"tcp6", "tcp", "0A", true},
		{"udp", "udp", "07", false},
		{"udp6", "udp", "07", true},
	}

	var (
		listeners []procListener
		foundAny  bool
		firstErr  error
	)
	for _, tbl := range tables {
		p := filepath.Join(procRoot, "net", tbl.file)
		rows, err := parseProcNetTable(p, tbl.proto, tbl.wantState, tbl.ipv6)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		foundAny = true
		listeners = append(listeners, rows...)
	}
	if !foundAny && firstErr != nil {
		return nil, firstErr
	}
	if !foundAny {
		return nil, fmt.Errorf("no readable /proc/net/{tcp,udp} tables under %s", procRoot)
	}
	return listeners, nil
}

// @brief Parse one Linux /proc/net/{tcp,tcp6,udp,udp6} table returning entries matching wantState.
// @satisfies DES-156 REQ-144
func parseProcNetTable(path, proto, wantState string, ipv6 bool) ([]procListener, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []procListener
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		if lineNo == 1 {
			continue
		}
		fields := strings.Fields(sc.Text())
		if len(fields) < 4 {
			continue
		}
		if !strings.EqualFold(fields[3], wantState) {
			continue
		}
		ip, port, ok := parseProcHexAddr(fields[1], ipv6)
		if !ok {
			continue
		}
		out = append(out, procListener{proto: proto, ip: ip, port: port})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// @brief Decode Linux procfs hex local_address:port token into net.IP and port.
// @satisfies DES-156
func parseProcHexAddr(token string, ipv6 bool) (net.IP, int, bool) {
	parts := strings.SplitN(token, ":", 2)
	if len(parts) != 2 {
		return nil, 0, false
	}
	port64, err := strconv.ParseUint(parts[1], 16, 16)
	if err != nil {
		return nil, 0, false
	}
	rawHex := parts[0]
	if !ipv6 {
		if len(rawHex) != 8 {
			return nil, 0, false
		}
		b, err := hex.DecodeString(rawHex)
		if err != nil || len(b) != 4 {
			return nil, 0, false
		}
		// Little-endian host-order IPv4 uint32 -> network byte order.
		return net.IPv4(b[3], b[2], b[1], b[0]), int(port64), true
	}
	if len(rawHex) != 32 {
		return nil, 0, false
	}
	b, err := hex.DecodeString(rawHex)
	if err != nil || len(b) != 16 {
		return nil, 0, false
	}
	ip := make(net.IP, 16)
	for w := 0; w < 4; w++ {
		base := w * 4
		ip[base+0] = b[base+3]
		ip[base+1] = b[base+2]
		ip[base+2] = b[base+1]
		ip[base+3] = b[base+0]
	}
	return ip, int(port64), true
}

// @brief Format listener IP:port summaries cleanly.
func formatListenerAddrs(listeners []procListener) string {
	parts := make([]string, 0, len(listeners))
	for _, l := range listeners {
		parts = append(parts, fmt.Sprintf("%s:%s", l.proto, net.JoinHostPort(l.ip.String(), strconv.Itoa(l.port))))
	}
	return strings.Join(parts, ", ")
}
