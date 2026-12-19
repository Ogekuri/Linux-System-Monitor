package monitoring

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"math/bits"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// NetworkModuleName is the canonical identifier of the network monitoring module.
	NetworkModuleName      = "network"
	defaultNetworkInterval = 30 * time.Second
	routeFlagUp            = 0x1
)

// NetworkCheck declares either an interface state/IP check or an IPv4 egress route check.
// @brief Configure a single interface or IPv4 routing check for NetworkModule.
// @details Type must be "interface" (Interface required, optional ExpectedIP) or "route" (Destination and ExpectedDev required).
// @satisfies PRJ-022 CTN-025 DES-157 REQ-143 REQ-145
type NetworkCheck struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Interface    string `json:"interface,omitempty"`
	ExpectedIP   string `json:"expected_ip,omitempty"`
	Destination  string `json:"destination,omitempty"`
	ExpectedDev  string `json:"expected_dev,omitempty"`
	SkipAlerting bool   `json:"skip_alerting,omitempty"`
}

// InterfaceInfo captures minimal operational state and IP addresses of one network interface.
// @brief Decouple NetworkModule from host OS interfaces for deterministic unit tests.
// @satisfies DES-157 REQ-145
type InterfaceInfo struct {
	Name  string
	Up    bool
	Addrs []string
}

// InterfaceProvider enumerates current network interfaces and their assigned IP addresses.
// @brief Abstract net.Interfaces() for deterministic unit testing.
// @satisfies DES-157 REQ-145
type InterfaceProvider func() ([]InterfaceInfo, error)

// NetworkModuleOptions configures a NetworkModule instance.
// @brief Configure injectable procfs root, interface provider, initial checks, and optional clock hook.
// @satisfies DES-157 REQ-145
type NetworkModuleOptions struct {
	ProcRoot          string
	InterfaceProvider InterfaceProvider
	Checks            []NetworkCheck
	Now               func() time.Time
}

type procRouteEntry struct {
	iface  string
	dest   uint32
	mask   uint32
	prefix int
	metric int
}

// NetworkModule probes Linux interface UP/IP status and IPv4 egress routes via /proc/net/route.
// @brief Implement the pluggable multi-target network monitoring module without root privileges or subprocesses.
// @details Uses net.Interfaces and longest-prefix-match lookup over /proc/net/route using Go stdlib only.
// @satisfies PRJ-022 CTN-025 CTN-019 DES-149 DES-157 REQ-142 REQ-145
type NetworkModule struct {
	procRoot string
	ifaces   InterfaceProvider
	now      func() time.Time

	mu     sync.RWMutex
	checks []NetworkCheck
}

// NewNetworkModule constructs a NetworkModule from the provided options.
// @brief Create a pluggable network monitoring module instance.
// @details Defaults ProcRoot to "/proc", InterfaceProvider to DefaultInterfaceProvider, and Now to time.Now().UTC().
// @param opts NetworkModuleOptions carrying ProcRoot, InterfaceProvider, Checks, and optional Now clock.
// @return Initialized NetworkModule pointer.
// @satisfies PRJ-022 DES-157 REQ-145
func NewNetworkModule(opts NetworkModuleOptions) *NetworkModule {
	procRoot := strings.TrimSpace(opts.ProcRoot)
	if procRoot == "" {
		procRoot = "/proc"
	}
	ifProvider := opts.InterfaceProvider
	if ifProvider == nil {
		ifProvider = DefaultInterfaceProvider
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	spec := ChecksSpec{Network: opts.Checks}.Clone()
	return &NetworkModule{
		procRoot: procRoot,
		ifaces:   ifProvider,
		now:      nowFn,
		checks:   spec.Network,
	}
}

// DefaultInterfaceProvider reads host interfaces and assigned IP addresses via Go stdlib net.Interfaces.
// @brief Collect current network interface operational states and IP strings from the OS.
// @details Complexity: O(I + A) over interfaces and addresses. Side effects: none.
// @return Slice of InterfaceInfo or OS enumeration error.
// @satisfies CTN-025 DES-157 REQ-145
func DefaultInterfaceProvider() ([]InterfaceInfo, error) {
	rawIfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	out := make([]InterfaceInfo, 0, len(rawIfaces))
	for _, iface := range rawIfaces {
		info := InterfaceInfo{
			Name: iface.Name,
			Up:   iface.Flags&net.FlagUp != 0,
		}
		addrs, aErr := iface.Addrs()
		if aErr == nil {
			for _, a := range addrs {
				switch v := a.(type) {
				case *net.IPNet:
					if v.IP != nil {
						info.Addrs = append(info.Addrs, v.IP.String())
					}
				case *net.IPAddr:
					if v.IP != nil {
						info.Addrs = append(info.Addrs, v.IP.String())
					}
				}
			}
		}
		out = append(out, info)
	}
	return out, nil
}

// Name returns the canonical monitoring module name ("network").
// @brief Return the canonical network module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-157
func (m *NetworkModule) Name() string {
	return NetworkModuleName
}

// Enabled reports whether the network module is active under cfg.
// @brief Evaluate module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:network-enabled is yes.
// @satisfies DES-157 REQ-142
func (m *NetworkModule) Enabled(cfg Config) bool {
	return cfg.NetworkEnabled
}

// Interval returns the independent polling cadence configured for network.
// @brief Implement ScheduledModule to supply the network polling interval.
// @details Falls back to 30s when cfg.NetworkInterval is non-positive. Complexity: O(1).
// @param cfg Active monitoring Config.
// @return Positive polling interval duration.
// @satisfies DES-138 REQ-142
func (m *NetworkModule) Interval(cfg Config) time.Duration {
	if cfg.NetworkInterval > 0 {
		return cfg.NetworkInterval
	}
	return defaultNetworkInterval
}

// UpdateChecks replaces the active network check list safely for live SIGHUP reloads.
// @brief Update configured network checks under mutex.
// @details Complexity: O(N). Side effects: replaces check slice.
// @param spec Validated ChecksSpec containing updated Network targets.
// @satisfies DES-157 DES-160 REQ-140
func (m *NetworkModule) UpdateChecks(spec ChecksSpec) {
	cp := spec.Clone().Network
	m.mu.Lock()
	m.checks = cp
	m.mu.Unlock()
}

// Probe satisfies Module by returning the synthesized aggregate sample over ProbeAll.
// @brief Execute all configured network checks and return an aggregate summary Sample.
// @param ctx Bounded probe context.
// @return Synthesized aggregate Sample.
// @satisfies DES-149 DES-157 REQ-135 REQ-145
func (m *NetworkModule) Probe(ctx context.Context) Sample {
	samples := m.ProbeAll(ctx)
	return aggregateSamples(NetworkModuleName, samples, m.now().UTC())
}

// ProbeAll evaluates all configured interface and IPv4 route checks and returns one Sample per rule.
// @brief Probe configured network interfaces and longest-prefix-match IPv4 egress routes.
// @details Emits key "network:<name>" per rule without invoking external ip binaries.
// @param ctx Bounded probe context.
// @return Slice of per-rule Sample results in configuration order.
// @satisfies PRJ-022 CTN-025 DES-149 DES-157 REQ-135 REQ-145
func (m *NetworkModule) ProbeAll(ctx context.Context) []Sample {
	m.mu.RLock()
	checks := ChecksSpec{Network: m.checks}.Clone().Network
	m.mu.RUnlock()

	if len(checks) == 0 {
		return nil
	}

	start := m.now().UTC()
	if err := ctx.Err(); err != nil {
		out := make([]Sample, 0, len(checks))
		for _, chk := range checks {
			out = append(out, Sample{
				Module:       NetworkModuleName,
				Key:          NetworkModuleName + ":" + chk.Name,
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

	var (
		needIfaces bool
		needRoutes bool
	)
	for _, chk := range checks {
		if chk.Type == "interface" {
			needIfaces = true
		} else if chk.Type == "route" {
			needRoutes = true
		}
	}

	var (
		ifaceMap map[string]InterfaceInfo
		ifaceErr error
		routes   []procRouteEntry
		routeErr error
	)
	if needIfaces {
		list, err := m.ifaces()
		if err != nil {
			ifaceErr = err
		} else {
			ifaceMap = make(map[string]InterfaceInfo, len(list))
			for _, it := range list {
				ifaceMap[it.Name] = it
			}
		}
	}
	if needRoutes {
		routes, routeErr = readProcRoutes(m.procRoot)
	}

	now := m.now().UTC()
	elapsed := maxInt64(0, now.Sub(start).Milliseconds())

	out := make([]Sample, 0, len(checks))
	for _, chk := range checks {
		key := NetworkModuleName + ":" + chk.Name
		switch chk.Type {
		case "interface":
			if ifaceErr != nil {
				out = append(out, Sample{
					Module:       NetworkModuleName,
					Key:          key,
					Healthy:      false,
					State:        StateUnknown,
					Detail:       fmt.Sprintf("%s: interface lookup failed", chk.Name),
					Error:        ifaceErr.Error(),
					CheckedAt:    now.Format(time.RFC3339),
					DurationMs:   elapsed,
					SkipAlerting: chk.SkipAlerting,
				})
				continue
			}
			out = append(out, evaluateInterfaceCheck(chk, ifaceMap, now, elapsed))
		case "route":
			if routeErr != nil {
				out = append(out, Sample{
					Module:       NetworkModuleName,
					Key:          key,
					Healthy:      false,
					State:        StateUnknown,
					Detail:       fmt.Sprintf("%s: /proc/net/route read failed", chk.Name),
					Error:        routeErr.Error(),
					CheckedAt:    now.Format(time.RFC3339),
					DurationMs:   elapsed,
					SkipAlerting: chk.SkipAlerting,
				})
				continue
			}
			out = append(out, evaluateRouteCheck(chk, routes, now, elapsed))
		}
	}
	return out
}

// @brief Evaluate one interface operational state and optional IP address check.
// @satisfies DES-157 REQ-145
func evaluateInterfaceCheck(chk NetworkCheck, ifaceMap map[string]InterfaceInfo, now time.Time, elapsed int64) Sample {
	key := NetworkModuleName + ":" + chk.Name
	info, ok := ifaceMap[chk.Interface]
	if !ok {
		return Sample{
			Module:       NetworkModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateOffline,
			Detail:       fmt.Sprintf("%s: interface %s not found", chk.Name, chk.Interface),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	if !info.Up {
		return Sample{
			Module:       NetworkModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: interface %s is DOWN", chk.Name, chk.Interface),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	if chk.ExpectedIP != "" && !slices.Contains(info.Addrs, chk.ExpectedIP) {
		return Sample{
			Module:       NetworkModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: interface %s missing IP %s (got %s)", chk.Name, chk.Interface, chk.ExpectedIP, strings.Join(info.Addrs, ",")),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	detail := fmt.Sprintf("%s: interface %s UP", chk.Name, chk.Interface)
	if chk.ExpectedIP != "" {
		detail += " (" + chk.ExpectedIP + ")"
	}
	return Sample{
		Module:       NetworkModuleName,
		Key:          key,
		Healthy:      true,
		State:        StateRunning,
		Detail:       detail,
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}

// @brief Evaluate one IPv4 longest-prefix-match egress route check against /proc/net/route entries.
// @satisfies DES-157 REQ-145
func evaluateRouteCheck(chk NetworkCheck, routes []procRouteEntry, now time.Time, elapsed int64) Sample {
	key := NetworkModuleName + ":" + chk.Name
	ip := net.ParseIP(chk.Destination).To4()
	if ip == nil {
		return Sample{
			Module:       NetworkModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       fmt.Sprintf("%s: invalid IPv4 destination %q", chk.Name, chk.Destination),
			Error:        "destination must be IPv4",
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	target := ipv4ToUint32(ip)

	var (
		best    procRouteEntry
		matched bool
	)
	for _, r := range routes {
		if (target & r.mask) != (r.dest & r.mask) {
			continue
		}
		if !matched || r.prefix > best.prefix || (r.prefix == best.prefix && r.metric < best.metric) {
			best = r
			matched = true
		}
	}

	if !matched {
		return Sample{
			Module:       NetworkModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateOffline,
			Detail:       fmt.Sprintf("%s: no route to %s", chk.Name, chk.Destination),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	if best.iface != chk.ExpectedDev {
		return Sample{
			Module:       NetworkModuleName,
			Key:          key,
			Healthy:      false,
			State:        StateDegraded,
			Detail:       fmt.Sprintf("%s: route to %s via %s (expected %s)", chk.Name, chk.Destination, best.iface, chk.ExpectedDev),
			CheckedAt:    now.Format(time.RFC3339),
			DurationMs:   elapsed,
			SkipAlerting: chk.SkipAlerting,
		}
	}
	return Sample{
		Module:       NetworkModuleName,
		Key:          key,
		Healthy:      true,
		State:        StateRunning,
		Detail:       fmt.Sprintf("%s: route to %s via %s (/%d)", chk.Name, chk.Destination, best.iface, best.prefix),
		CheckedAt:    now.Format(time.RFC3339),
		DurationMs:   elapsed,
		SkipAlerting: chk.SkipAlerting,
	}
}

// @brief Read active IPv4 routes from Linux /proc/net/route.
// @satisfies DES-157 REQ-145
func readProcRoutes(procRoot string) ([]procRouteEntry, error) {
	f, err := os.Open(filepath.Join(procRoot, "net", "route"))
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var routes []procRouteEntry
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		if lineNo == 1 {
			continue
		}
		fields := strings.Fields(sc.Text())
		if len(fields) < 8 {
			continue
		}
		flags, err := strconv.ParseUint(fields[3], 16, 32)
		if err != nil || flags&routeFlagUp == 0 {
			continue
		}
		dest, ok1 := parseProcRouteIPv4(fields[1])
		mask, ok2 := parseProcRouteIPv4(fields[7])
		if !ok1 || !ok2 {
			continue
		}
		metric, _ := strconv.Atoi(fields[6])
		routes = append(routes, procRouteEntry{
			iface:  fields[0],
			dest:   dest,
			mask:   mask,
			prefix: bits.OnesCount32(mask),
			metric: metric,
		})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return routes, nil
}

// @brief Decode little-endian hex IPv4 word from /proc/net/route into canonical big-endian uint32.
// @satisfies DES-157
func parseProcRouteIPv4(rawHex string) (uint32, bool) {
	if len(rawHex) != 8 {
		return 0, false
	}
	b, err := hex.DecodeString(rawHex)
	if err != nil || len(b) != 4 {
		return 0, false
	}
	return uint32(b[3])<<24 | uint32(b[2])<<16 | uint32(b[1])<<8 | uint32(b[0]), true
}

// @brief Convert a 4-byte IPv4 address into a big-endian uint32 for CIDR mask comparison.
func ipv4ToUint32(ip net.IP) uint32 {
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}
