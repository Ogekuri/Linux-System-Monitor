package monitoring

import (
	"context"
	"fmt"
	"math"
	"time"
)

// Canonical module, sample, and time-series identifiers for the CPU, memory, and swap monitoring module.
// @brief Define canonical identifiers for the pluggable resources monitoring module and stored time series.
// @details Used by ResourcesModule, monitoring snapshots, and historical range queries.
// @satisfies PRJ-017 DES-137 REQ-108 REQ-109
const (
	ResourcesModuleName     = "resources"
	ResourcesSampleKey      = "resources:system"
	SeriesCPUUsagePercent   = "cpu.usage_percent"
	SeriesMemoryUsedPercent = "memory.used_percent"
	SeriesSwapUsedPercent   = "swap.used_percent"
)

// MetricPoint represents one timestamped numeric monitoring sample.
// @brief Carry a Unix-second UTC timestamp and finite metric measurement.
// @details Pure-stdlib representation returned by HistoryStore and Runner.History without importing src/storage.
// @satisfies DES-137 REQ-109 REQ-110
type MetricPoint struct {
	Timestamp int64   `json:"ts"`
	Value     float64 `json:"v"`
}

// HistoryStore abstracts thread-safe time-series persistence and range queries for monitoring modules.
// @brief Decouple src/monitoring from concrete database packages via a pure-stdlib interface.
// @details Implementations must be safe for concurrent writes from THR:main#monitoring and reads from service/REST consumers.
// @satisfies DES-137 DES-139 REQ-109 REQ-110
type HistoryStore interface {
	RecordBatch(ts time.Time, metrics map[string]float64)
	Query(series string, from, to time.Time) []MetricPoint
}

// ResourceReading holds one point-in-time aggregate CPU, RAM, and swap utilization reading.
// @brief Carry sampled host CPU, memory, and swap percentages and byte totals.
// @details Produced by an injected ResourceSampler backed by a dedicated sysinfo.Collector in production.
// @satisfies DES-137 REQ-108
type ResourceReading struct {
	CPUUsagePercent   float64
	CPUUserPercent    float64
	CPUSystemPercent  float64
	CPUIdlePercent    float64
	MemoryUsedPercent float64
	MemoryUsedBytes   uint64
	MemoryTotalBytes  uint64
	SwapUsedPercent   float64
	SwapUsedBytes     uint64
	SwapTotalBytes    uint64
}

// ResourceSampler abstracts host CPU, memory, and swap sampling for deterministic tests and architecture isolation.
// @brief Sample current CPU, memory, and swap utilization bounded by ctx.
// @details Production supervisor wiring injects a dedicated sysinfo.Collector isolated from REST polling.
// @satisfies DES-137 DES-139 REQ-108
type ResourceSampler func(ctx context.Context) (ResourceReading, error)

// ResourcesModuleOptions configures a ResourcesModule instance.
// @brief Configure the resource sampler, history store sink, and optional clock hook.
// @details Optional Now callback enables deterministic timestamp verification in unit tests.
// @satisfies DES-137 REQ-108 REQ-109
type ResourcesModuleOptions struct {
	Sampler ResourceSampler
	History HistoryStore
	Now     func() time.Time
}

// ResourcesModule probes host CPU, memory, and swap utilization on an independent cadence and records historical time series.
// @brief Implement the pluggable CPU, memory, and swap monitoring module.
// @details Implements Module and ScheduledModule using Go stdlib only; clamps percentages to [0, 100] with two-decimal precision, stores all three series atomically under one UTC timestamp, and suppresses alerting dispatch.
// @satisfies PRJ-017 CTN-018 CTN-019 DES-137 DES-138 REQ-107 REQ-108 REQ-109 REQ-110 REQ-111
type ResourcesModule struct {
	sampler ResourceSampler
	history HistoryStore
	now     func() time.Time
}

// NewResourcesModule constructs a ResourcesModule from the provided options.
// @brief Create a pluggable CPU, memory, and swap monitoring module instance.
// @details Defaults Now to time.Now().UTC() when unset. Complexity: O(1). Side effects: none.
// @param opts ResourcesModuleOptions carrying Sampler, History store, and optional Now clock.
// @return Initialized ResourcesModule pointer.
// @satisfies PRJ-017 DES-137 REQ-108 REQ-109
func NewResourcesModule(opts ResourcesModuleOptions) *ResourcesModule {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	return &ResourcesModule{
		sampler: opts.Sampler,
		history: opts.History,
		now:     nowFn,
	}
}

// Name returns the canonical monitoring module name ("resources").
// @brief Return the canonical resources module identifier.
// @details Complexity: O(1). Side effects: none.
// @return Canonical module name string.
// @satisfies DES-137
func (m *ResourcesModule) Name() string {
	return ResourcesModuleName
}

// Enabled reports whether the resources monitoring module is active under cfg.
// @brief Evaluate resources module enablement from monitoring configuration.
// @details Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return True when monitoring:resources-enabled is yes.
// @satisfies DES-137 REQ-107 REQ-111
func (m *ResourcesModule) Enabled(cfg Config) bool {
	return cfg.ResourcesEnabled
}

// Interval returns the independent sampling cadence configured for the resources module.
// @brief Implement ScheduledModule to supply the resources sampling interval.
// @details Falls back to 10s when cfg.ResourcesInterval is non-positive. Complexity: O(1). Side effects: none.
// @param cfg Active monitoring Config.
// @return Positive sampling interval duration.
// @satisfies DES-138 REQ-107 REQ-111
func (m *ResourcesModule) Interval(cfg Config) time.Duration {
	if cfg.ResourcesInterval > 0 {
		return cfg.ResourcesInterval
	}
	return defaultResourcesInterval
}

// Probe samples host CPU, memory, and swap percentages, persists all three series atomically, and returns a telemetry-only Sample.
// @brief Execute one CPU, memory, and swap probe cycle and persist valid measurements.
// @details Honors ctx cancellation, rejects NaN/Inf values, clamps percentages to [0, 100] rounded to two decimals, writes cpu.usage_percent, memory.used_percent, and swap.used_percent via HistoryStore.RecordBatch under one UTC timestamp, and sets SkipAlerting=true. On failure, records an error Sample without writing invalid metrics.
// @param ctx Bounded probe context.
// @return Telemetry Sample carrying latest CPU/memory/swap metrics or a sanitized probe error.
// @satisfies PRJ-017 DES-137 DES-139 REQ-108 REQ-109 REQ-110 REQ-111
func (m *ResourcesModule) Probe(ctx context.Context) Sample {
	start := m.now().UTC()
	if err := ctx.Err(); err != nil {
		return Sample{
			Module:       ResourcesModuleName,
			Key:          ResourcesSampleKey,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       "resources probe canceled",
			Error:        fmt.Sprintf("resources probe canceled: %v", err),
			SkipAlerting: true,
			CheckedAt:    start.Format(time.RFC3339),
			DurationMs:   0,
		}
	}
	if m.sampler == nil {
		return Sample{
			Module:       ResourcesModuleName,
			Key:          ResourcesSampleKey,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       "resources probe error",
			Error:        "resources sampler not configured",
			SkipAlerting: true,
			CheckedAt:    start.Format(time.RFC3339),
			DurationMs:   0,
		}
	}

	reading, err := m.sampler(ctx)
	ts := m.now().UTC()
	elapsed := maxInt64(0, ts.Sub(start).Milliseconds())

	if ctx.Err() != nil || err != nil {
		reason := err
		if reason == nil {
			reason = ctx.Err()
		}
		return Sample{
			Module:       ResourcesModuleName,
			Key:          ResourcesSampleKey,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       "resources probe failed",
			Error:        fmt.Sprintf("resources sampling failed: %v", reason),
			SkipAlerting: true,
			CheckedAt:    ts.Format(time.RFC3339),
			DurationMs:   elapsed,
		}
	}

	if math.IsNaN(reading.CPUUsagePercent) || math.IsInf(reading.CPUUsagePercent, 0) ||
		math.IsNaN(reading.MemoryUsedPercent) || math.IsInf(reading.MemoryUsedPercent, 0) ||
		math.IsNaN(reading.SwapUsedPercent) || math.IsInf(reading.SwapUsedPercent, 0) {
		return Sample{
			Module:       ResourcesModuleName,
			Key:          ResourcesSampleKey,
			Healthy:      false,
			State:        StateUnknown,
			Detail:       "resources probe failed",
			Error:        "resources reading contains non-finite percentage",
			SkipAlerting: true,
			CheckedAt:    ts.Format(time.RFC3339),
			DurationMs:   elapsed,
		}
	}

	cpuPct := clampPercent2(reading.CPUUsagePercent)
	memPct := clampPercent2(reading.MemoryUsedPercent)
	swapPct := clampPercent2(reading.SwapUsedPercent)
	metrics := map[string]float64{
		SeriesCPUUsagePercent:   cpuPct,
		SeriesMemoryUsedPercent: memPct,
		SeriesSwapUsedPercent:   swapPct,
	}
	if m.history != nil {
		m.history.RecordBatch(ts, metrics)
	}

	return Sample{
		Module:       ResourcesModuleName,
		Key:          ResourcesSampleKey,
		Healthy:      true,
		State:        StateRunning,
		Detail:       fmt.Sprintf("cpu: %.2f%%, memory: %.2f%%, swap: %.2f%%", cpuPct, memPct, swapPct),
		Metrics:      metrics,
		SkipAlerting: true,
		CheckedAt:    ts.Format(time.RFC3339),
		DurationMs:   elapsed,
	}
}

// @brief Clamp a finite percentage to [0, 100] and round to two decimal places.
// @satisfies REQ-108
func clampPercent2(v float64) float64 {
	if v < 0 {
		v = 0
	} else if v > 100 {
		v = 100
	}
	return math.Round(v*100) / 100
}
