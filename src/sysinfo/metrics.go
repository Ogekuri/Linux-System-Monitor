// Package sysinfo collects Linux host CPU, memory, and uptime metrics from procfs.
package sysinfo

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// LoadAvg holds the 1, 5, and 15 minute Linux load averages.
// @brief Represent Linux load average values.
// @details Parsed from the first three floating-point fields of /proc/loadavg.
// @satisfies DES-106 REQ-070
type LoadAvg struct {
	Load1  float64 `json:"load1"`
	Load5  float64 `json:"load5"`
	Load15 float64 `json:"load15"`
}

// CPUStats holds aggregate CPU utilization percentages and core count.
// @brief Represent aggregate CPU utilization percentages.
// @details Computed differentially between consecutive /proc/stat snapshots.
// @satisfies DES-106 REQ-070
type CPUStats struct {
	Cores         int     `json:"cores"`
	UsagePercent  float64 `json:"usage_percent"`
	UserPercent   float64 `json:"user_percent"`
	SystemPercent float64 `json:"system_percent"`
	IdlePercent   float64 `json:"idle_percent"`
}

// MemoryStats holds Linux RAM and swap usage statistics in bytes and percentages.
// @brief Represent host memory and swap utilization.
// @details Parsed from /proc/meminfo KiB counters converted to bytes.
// @satisfies DES-106 REQ-070
type MemoryStats struct {
	TotalBytes      uint64  `json:"total_bytes"`
	AvailableBytes  uint64  `json:"available_bytes"`
	UsedBytes       uint64  `json:"used_bytes"`
	FreeBytes       uint64  `json:"free_bytes"`
	UsedPercent     float64 `json:"used_percent"`
	SwapTotalBytes  uint64  `json:"swap_total_bytes"`
	SwapFreeBytes   uint64  `json:"swap_free_bytes"`
	SwapUsedBytes   uint64  `json:"swap_used_bytes"`
	SwapUsedPercent float64 `json:"swap_used_percent"`
}

// SystemMetrics combines host identity, load, CPU, memory, and uptime readings.
// @brief Aggregate one snapshot of Linux host metrics.
// @details Serialized directly by the REST API system and status endpoints.
// @satisfies PRJ-012 DES-106 REQ-070
type SystemMetrics struct {
	Timestamp     string      `json:"timestamp"`
	Hostname      string      `json:"hostname"`
	UptimeSeconds float64     `json:"uptime_seconds"`
	Load          LoadAvg     `json:"load"`
	CPU           CPUStats    `json:"cpu"`
	Memory        MemoryStats `json:"memory"`
}

type cpuSample struct {
	user   uint64
	system uint64
	idle   uint64
	total  uint64
}

// Collector reads Linux procfs files and tracks differential CPU counters.
// @brief Collect Linux system metrics from a configurable procfs root.
// @details Thread-safe collector storing the previous /proc/stat sample for differential CPU usage.
// @satisfies CTN-005 CTN-014 DES-106 REQ-070
type Collector struct {
	procRoot string
	mu       sync.Mutex
	hasPrev  bool
	prevCPU  cpuSample
}

// NewCollector returns a Collector rooted at procRoot (defaulting to /proc).
// @brief Create a procfs metrics collector.
// @details Complexity: O(1). Side effects: none.
// @param procRoot Filesystem path to procfs; empty string defaults to /proc.
// @return Initialized Collector pointer.
// @satisfies DES-106 REQ-070
func NewCollector(procRoot string) *Collector {
	if procRoot == "" {
		procRoot = "/proc"
	}
	return &Collector{procRoot: procRoot}
}

// Collect reads /proc/loadavg, /proc/stat, /proc/meminfo, and /proc/uptime.
// @brief Gather one complete Linux system metrics snapshot.
// @details Reads four procfs files in O(N) over file lines and updates the stored CPU sample under mutex.
// @return Populated SystemMetrics snapshot or an I/O/parse error.
// @satisfies PRJ-012 DES-106 REQ-070
func (c *Collector) Collect() (SystemMetrics, error) {
	load, err := readLoadAvg(filepath.Join(c.procRoot, "loadavg"))
	if err != nil {
		return SystemMetrics{}, err
	}
	sample, err := readCPUSample(filepath.Join(c.procRoot, "stat"))
	if err != nil {
		return SystemMetrics{}, err
	}
	mem, err := readMemInfo(filepath.Join(c.procRoot, "meminfo"))
	if err != nil {
		return SystemMetrics{}, err
	}
	uptime, err := readUptime(filepath.Join(c.procRoot, "uptime"))
	if err != nil {
		return SystemMetrics{}, err
	}
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	cpu := c.computeCPU(sample)
	return SystemMetrics{
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
		Hostname:      hostname,
		UptimeSeconds: round2(uptime),
		Load:          load,
		CPU:           cpu,
		Memory:        mem,
	}, nil
}

// @brief Compute differential CPU percentages from consecutive /proc/stat samples.
// @satisfies REQ-070
func (c *Collector) computeCPU(cur cpuSample) CPUStats {
	c.mu.Lock()
	prev := c.prevCPU
	hadPrev := c.hasPrev
	c.prevCPU = cur
	c.hasPrev = true
	c.mu.Unlock()

	var dUser, dSystem, dIdle, dTotal uint64
	if hadPrev && cur.total > prev.total {
		dTotal = cur.total - prev.total
		if cur.user >= prev.user {
			dUser = cur.user - prev.user
		}
		if cur.system >= prev.system {
			dSystem = cur.system - prev.system
		}
		if cur.idle >= prev.idle {
			dIdle = cur.idle - prev.idle
		}
	} else {
		dTotal = cur.total
		dUser = cur.user
		dSystem = cur.system
		dIdle = cur.idle
	}

	stats := CPUStats{Cores: runtime.NumCPU()}
	if dTotal == 0 {
		return stats
	}
	totalF := float64(dTotal)
	stats.UserPercent = round2(100 * float64(dUser) / totalF)
	stats.SystemPercent = round2(100 * float64(dSystem) / totalF)
	stats.IdlePercent = round2(100 * float64(dIdle) / totalF)
	stats.UsagePercent = round2(100 * float64(dTotal-dIdle) / totalF)
	return stats
}

// @brief Parse 1m, 5m, and 15m load averages from /proc/loadavg.
// @satisfies REQ-070
func readLoadAvg(path string) (LoadAvg, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return LoadAvg{}, fmt.Errorf("read %s: %w", path, err)
	}
	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return LoadAvg{}, fmt.Errorf("invalid loadavg format in %s", path)
	}
	l1, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return LoadAvg{}, fmt.Errorf("parse load1 in %s: %w", path, err)
	}
	l5, err := strconv.ParseFloat(fields[1], 64)
	if err != nil {
		return LoadAvg{}, fmt.Errorf("parse load5 in %s: %w", path, err)
	}
	l15, err := strconv.ParseFloat(fields[2], 64)
	if err != nil {
		return LoadAvg{}, fmt.Errorf("parse load15 in %s: %w", path, err)
	}
	return LoadAvg{Load1: round2(l1), Load5: round2(l5), Load15: round2(l15)}, nil
}

// @brief Parse the aggregate cpu counter row from /proc/stat.
// @satisfies REQ-070
func readCPUSample(path string) (cpuSample, error) {
	f, err := os.Open(path)
	if err != nil {
		return cpuSample{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			return cpuSample{}, fmt.Errorf("invalid cpu line in %s", path)
		}
		var vals [10]uint64
		limit := min(len(fields)-1, len(vals))
		var total uint64
		for i := 0; i < limit; i++ {
			v, err := strconv.ParseUint(fields[i+1], 10, 64)
			if err != nil {
				return cpuSample{}, fmt.Errorf("parse cpu field %d in %s: %w", i, path, err)
			}
			vals[i] = v
			total += v
		}
		// user + nice, system + irq + softirq, idle + iowait
		user := vals[0] + vals[1]
		system := vals[2] + vals[5] + vals[6]
		idle := vals[3] + vals[4]
		return cpuSample{user: user, system: system, idle: idle, total: total}, nil
	}
	if err := scanner.Err(); err != nil {
		return cpuSample{}, fmt.Errorf("scan %s: %w", path, err)
	}
	return cpuSample{}, fmt.Errorf("missing aggregate cpu row in %s", path)
}

// @brief Parse RAM and swap counters from /proc/meminfo.
// @satisfies REQ-070
func readMemInfo(path string) (MemoryStats, error) {
	f, err := os.Open(path)
	if err != nil {
		return MemoryStats{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	values := map[string]uint64{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		key, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		v, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			continue
		}
		// /proc/meminfo reports sizes in kB (KiB).
		values[strings.TrimSpace(key)] = v * 1024
	}
	if err := scanner.Err(); err != nil {
		return MemoryStats{}, fmt.Errorf("scan %s: %w", path, err)
	}
	total, ok := values["MemTotal"]
	if !ok {
		return MemoryStats{}, fmt.Errorf("missing MemTotal in %s", path)
	}
	free := values["MemFree"]
	available, hasAvail := values["MemAvailable"]
	if !hasAvail {
		available = free + values["Buffers"] + values["Cached"]
		if available > total {
			available = total
		}
	}
	var used uint64
	if total >= available {
		used = total - available
	}
	var usedPct float64
	if total > 0 {
		usedPct = round2(100 * float64(used) / float64(total))
	}
	swapTotal := values["SwapTotal"]
	swapFree := values["SwapFree"]
	var swapUsed uint64
	if swapTotal >= swapFree {
		swapUsed = swapTotal - swapFree
	}
	var swapPct float64
	if swapTotal > 0 {
		swapPct = round2(100 * float64(swapUsed) / float64(swapTotal))
	}
	return MemoryStats{
		TotalBytes:      total,
		AvailableBytes:  available,
		UsedBytes:       used,
		FreeBytes:       free,
		UsedPercent:     usedPct,
		SwapTotalBytes:  swapTotal,
		SwapFreeBytes:   swapFree,
		SwapUsedBytes:   swapUsed,
		SwapUsedPercent: swapPct,
	}, nil
}

// @brief Parse system uptime in seconds from /proc/uptime.
// @satisfies REQ-070
func readUptime(path string) (float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", path, err)
	}
	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return 0, fmt.Errorf("invalid uptime format in %s", path)
	}
	val, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, fmt.Errorf("parse uptime in %s: %w", path, err)
	}
	return val, nil
}

// @brief Round a float to two decimal places.
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
