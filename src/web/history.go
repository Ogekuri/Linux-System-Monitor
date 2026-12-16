package web

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/monitoring"
)

// Default and bounded parameters for historical CPU, memory, and swap histogram queries.
// @brief Define canonical window presets and bucket bounds for /api/v1/monitoring/history.
// @details Shared across query validation, time-bucket aggregation, and REST responses.
// @satisfies PRJ-018 DES-140 REQ-112 REQ-113
const (
	DefaultHistoryWindow  = "1h"
	DefaultHistoryBuckets = 72
	MinHistoryBuckets     = 1
	MaxHistoryBuckets     = 360
)

var historyWindowDurations = map[string]time.Duration{
	"1h":  time.Hour,
	"2h":  2 * time.Hour,
	"6h":  6 * time.Hour,
	"24h": 24 * time.Hour,
	"3d":  72 * time.Hour,
	"7d":  168 * time.Hour,
}

// HistoryMetricStats captures aggregated statistics for one metric series within a single time bucket.
// @brief Represent per-bucket average, minimum, maximum, and sample count.
// @details Serialized as a JSON object when count > 0 and omitted/null on HistoryBucket when empty.
// @satisfies DES-140 REQ-113
type HistoryMetricStats struct {
	Avg   float64 `json:"avg"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Count int     `json:"count"`
}

// HistorySeriesSummary captures window-wide summary statistics for one metric series.
// @brief Represent overall average, minimum, maximum, latest value, and sample count across [from, to].
// @details Pointer statistics serialize as JSON null when samples == 0 to distinguish missing data from 0%.
// @satisfies DES-140 REQ-113
type HistorySeriesSummary struct {
	Avg     *float64 `json:"avg"`
	Min     *float64 `json:"min"`
	Max     *float64 `json:"max"`
	Latest  *float64 `json:"latest"`
	Samples int      `json:"samples"`
}

// HistoryBucket holds uniform chronological bucket bounds and aggregated CPU, memory, and swap statistics.
// @brief Represent one uniform time bucket in the historical histogram response.
// @details Nil CPU, Memory, or Swap fields serialize as JSON null when no samples fall within the bucket.
// @satisfies DES-140 REQ-113
type HistoryBucket struct {
	Start     string              `json:"start"`
	End       string              `json:"end"`
	StartUnix int64               `json:"start_unix"`
	EndUnix   int64               `json:"end_unix"`
	CPU       *HistoryMetricStats `json:"cpu"`
	Memory    *HistoryMetricStats `json:"memory"`
	Swap      *HistoryMetricStats `json:"swap"`
}

// HistorySummary groups CPU, memory, and swap summary statistics over the requested history range.
// @brief Group window-level summary statistics for CPU, memory, and swap utilization series.
// @details Embedded in HistoryResponse for dashboard KPI cards.
// @satisfies DES-140 REQ-113
type HistorySummary struct {
	CPU    HistorySeriesSummary `json:"cpu"`
	Memory HistorySeriesSummary `json:"memory"`
	Swap   HistorySeriesSummary `json:"swap"`
}

// HistoryRawCounts reports total raw valid samples included in the queried range per series.
// @brief Report raw sample totals for cpu.usage_percent, memory.used_percent, and swap.used_percent in [from, to].
// @details Embedded in HistoryResponse to detect empty data states cleanly.
// @satisfies DES-140 REQ-113
type HistoryRawCounts struct {
	CPU    int `json:"cpu"`
	Memory int `json:"memory"`
	Swap   int `json:"swap"`
}

// HistoryResponse is the canonical JSON payload returned by GET /api/v1/monitoring/history.
// @brief Carry aggregated CPU, memory, and swap histogram buckets, window bounds, and summary KPIs.
// @details Contains strictly non-secret monitoring telemetry with UTC timestamps and Unix epoch bounds.
// @satisfies PRJ-018 CTN-014 CTN-020 DES-140 REQ-112 REQ-113
type HistoryResponse struct {
	Timestamp      string           `json:"timestamp"`
	Window         string           `json:"window"`
	From           string           `json:"from"`
	To             string           `json:"to"`
	FromUnix       int64            `json:"from_unix"`
	ToUnix         int64            `json:"to_unix"`
	BucketWidthSec int64            `json:"bucket_width_sec"`
	Buckets        []HistoryBucket  `json:"buckets"`
	Summary        HistorySummary   `json:"summary"`
	RawCounts      HistoryRawCounts `json:"raw_counts"`
}

type historyQuery struct {
	window  string
	from    time.Time
	to      time.Time
	buckets int
}

type metricAccumulator struct {
	sum   float64
	min   float64
	max   float64
	count int
}

func (a *metricAccumulator) add(v float64) {
	if a.count == 0 {
		a.min = v
		a.max = v
	} else {
		if v < a.min {
			a.min = v
		}
		if v > a.max {
			a.max = v
		}
	}
	a.sum += v
	a.count++
}

func (a *metricAccumulator) stats() *HistoryMetricStats {
	if a.count == 0 {
		return nil
	}
	return &HistoryMetricStats{
		Avg:   roundHistory2(a.sum / float64(a.count)),
		Min:   roundHistory2(a.min),
		Max:   roundHistory2(a.max),
		Count: a.count,
	}
}

type seriesSummaryAccumulator struct {
	acc       metricAccumulator
	hasLatest bool
	latestTS  int64
	latestVal float64
}

func (s *seriesSummaryAccumulator) add(ts int64, v float64) {
	s.acc.add(v)
	if !s.hasLatest || ts >= s.latestTS {
		s.hasLatest = true
		s.latestTS = ts
		s.latestVal = v
	}
}

func (s *seriesSummaryAccumulator) finish() HistorySeriesSummary {
	if s.acc.count == 0 {
		return HistorySeriesSummary{Samples: 0}
	}
	avg := roundHistory2(s.acc.sum / float64(s.acc.count))
	minVal := roundHistory2(s.acc.min)
	maxVal := roundHistory2(s.acc.max)
	latest := roundHistory2(s.latestVal)
	return HistorySeriesSummary{
		Avg:     &avg,
		Min:     &minVal,
		Max:     &maxVal,
		Latest:  &latest,
		Samples: s.acc.count,
	}
}

// @brief Handle GET /api/v1/monitoring/history with query validation and uniform time-bucket aggregation.
// @satisfies PRJ-018 CTN-014 CTN-020 DES-140 REQ-112 REQ-113
func handleMonitoringHistory(provider StatusProvider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		now := provider.Now().UTC()
		query, err := parseHistoryQuery(r, now)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error":     err.Error(),
				"timestamp": now.Format(time.RFC3339),
			})
			return
		}

		cpuPoints := provider.MonitoringHistory(monitoring.SeriesCPUUsagePercent, query.from, query.to)
		memPoints := provider.MonitoringHistory(monitoring.SeriesMemoryUsedPercent, query.from, query.to)
		swapPoints := provider.MonitoringHistory(monitoring.SeriesSwapUsedPercent, query.from, query.to)
		resp := BuildHistoryResponse(now, query.from, query.to, query.window, query.buckets, cpuPoints, memPoints, swapPoints)
		writeJSON(w, http.StatusOK, resp)
	}
}

// @brief Validate and resolve window, from, to, and buckets query parameters for /api/v1/monitoring/history.
// @satisfies DES-140 REQ-112
func parseHistoryQuery(r *http.Request, now time.Time) (historyQuery, error) {
	q := r.URL.Query()
	rawWindow := strings.TrimSpace(q.Get("window"))
	rawFrom := strings.TrimSpace(q.Get("from"))
	rawTo := strings.TrimSpace(q.Get("to"))
	rawBuckets := strings.TrimSpace(q.Get("buckets"))

	buckets := DefaultHistoryBuckets
	if rawBuckets != "" {
		parsed, err := strconv.Atoi(rawBuckets)
		if err != nil {
			return historyQuery{}, fmt.Errorf("invalid buckets parameter %q: must be an integer between %d and %d", rawBuckets, MinHistoryBuckets, MaxHistoryBuckets)
		}
		if parsed < MinHistoryBuckets || parsed > MaxHistoryBuckets {
			return historyQuery{}, fmt.Errorf("invalid buckets parameter %d: must be between %d and %d", parsed, MinHistoryBuckets, MaxHistoryBuckets)
		}
		buckets = parsed
	}

	windowName := DefaultHistoryWindow
	if rawWindow != "" {
		if _, ok := historyWindowDurations[rawWindow]; !ok {
			return historyQuery{}, fmt.Errorf("unsupported window %q: allowed values are 1h, 2h, 6h, 24h, 3d, 7d", rawWindow)
		}
		windowName = rawWindow
	}
	windowDur := historyWindowDurations[windowName]

	nowSec := now.UTC().Truncate(time.Second)

	if rawFrom == "" && rawTo == "" {
		return historyQuery{
			window:  windowName,
			from:    nowSec.Add(-windowDur),
			to:      nowSec,
			buckets: buckets,
		}, nil
	}

	var toTime time.Time
	if rawTo != "" {
		parsedTo, err := parseHistoryTimestamp(rawTo)
		if err != nil {
			return historyQuery{}, fmt.Errorf("invalid to parameter: %w", err)
		}
		toTime = parsedTo
	} else {
		toTime = nowSec
	}

	var fromTime time.Time
	if rawFrom != "" {
		parsedFrom, err := parseHistoryTimestamp(rawFrom)
		if err != nil {
			return historyQuery{}, fmt.Errorf("invalid from parameter: %w", err)
		}
		fromTime = parsedFrom
	} else {
		fromTime = toTime.Add(-windowDur)
	}

	if !fromTime.Before(toTime) {
		return historyQuery{}, fmt.Errorf("invalid time range: from (%s) must be strictly before to (%s)", fromTime.Format(time.RFC3339), toTime.Format(time.RFC3339))
	}

	return historyQuery{
		window:  "custom",
		from:    fromTime,
		to:      toTime,
		buckets: buckets,
	}, nil
}

// @brief Parse a query timestamp expressed as Unix epoch seconds or RFC3339 into UTC whole seconds.
// @satisfies DES-140 REQ-112
func parseHistoryTimestamp(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, fmt.Errorf("timestamp must not be empty")
	}
	if sec, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		if sec < 0 {
			return time.Time{}, fmt.Errorf("unix timestamp %d must be non-negative", sec)
		}
		return time.Unix(sec, 0).UTC(), nil
	}
	if t, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return t.UTC().Truncate(time.Second), nil
	}
	if t, err := time.Parse(time.RFC3339Nano, trimmed); err == nil {
		return t.UTC().Truncate(time.Second), nil
	}
	return time.Time{}, fmt.Errorf("expected unix epoch seconds or RFC3339 timestamp, got %q", raw)
}

// BuildHistoryResponse aggregates raw CPU, memory, and swap metric points into uniform chronological time buckets.
// @brief Aggregate historical CPU, memory, and swap samples over [from, to] into uniform buckets and summary KPIs.
// @details Computes bucketWidthSec = max(1, ceil((to-from)/requestedBuckets)), ignores out-of-range or non-finite samples, leaves empty bucket metrics nil (JSON null), and rounds statistics to two decimal places. Complexity: O(N + B). Side effects: none.
// @param now Current response timestamp in UTC.
// @param from Inclusive lower time bound.
// @param to Inclusive upper time bound (must be after from).
// @param windowLabel Resolved preset window name or "custom".
// @param requestedBuckets Requested bucket count clamped to [MinHistoryBuckets, MaxHistoryBuckets].
// @param cpuPoints Raw cpu.usage_percent points from MonitoringHistory.
// @param memPoints Raw memory.used_percent points from MonitoringHistory.
// @param swapPoints Raw swap.used_percent points from MonitoringHistory.
// @return Structured HistoryResponse ready for JSON serialization.
// @satisfies PRJ-018 CTN-014 DES-140 REQ-113
func BuildHistoryResponse(
	now, from, to time.Time,
	windowLabel string,
	requestedBuckets int,
	cpuPoints, memPoints, swapPoints []monitoring.MetricPoint,
) HistoryResponse {
	if requestedBuckets < MinHistoryBuckets {
		requestedBuckets = MinHistoryBuckets
	} else if requestedBuckets > MaxHistoryBuckets {
		requestedBuckets = MaxHistoryBuckets
	}

	fromUTC := from.UTC().Truncate(time.Second)
	toUTC := to.UTC().Truncate(time.Second)
	fromUnix := fromUTC.Unix()
	toUnix := toUTC.Unix()
	spanSec := toUnix - fromUnix
	if spanSec < 1 {
		spanSec = 1
		toUnix = fromUnix + 1
		toUTC = time.Unix(toUnix, 0).UTC()
	}

	bucketWidthSec := (spanSec + int64(requestedBuckets) - 1) / int64(requestedBuckets)
	if bucketWidthSec < 1 {
		bucketWidthSec = 1
	}
	bucketCount := int((spanSec + bucketWidthSec - 1) / bucketWidthSec)
	if bucketCount < 1 {
		bucketCount = 1
	}

	cpuAccs := make([]metricAccumulator, bucketCount)
	memAccs := make([]metricAccumulator, bucketCount)
	swapAccs := make([]metricAccumulator, bucketCount)
	var cpuSummary seriesSummaryAccumulator
	var memSummary seriesSummaryAccumulator
	var swapSummary seriesSummaryAccumulator

	for _, pt := range cpuPoints {
		if pt.Timestamp < fromUnix || pt.Timestamp > toUnix || math.IsNaN(pt.Value) || math.IsInf(pt.Value, 0) {
			continue
		}
		idx := int((pt.Timestamp - fromUnix) / bucketWidthSec)
		if idx >= bucketCount {
			idx = bucketCount - 1
		}
		cpuAccs[idx].add(pt.Value)
		cpuSummary.add(pt.Timestamp, pt.Value)
	}

	for _, pt := range memPoints {
		if pt.Timestamp < fromUnix || pt.Timestamp > toUnix || math.IsNaN(pt.Value) || math.IsInf(pt.Value, 0) {
			continue
		}
		idx := int((pt.Timestamp - fromUnix) / bucketWidthSec)
		if idx >= bucketCount {
			idx = bucketCount - 1
		}
		memAccs[idx].add(pt.Value)
		memSummary.add(pt.Timestamp, pt.Value)
	}

	for _, pt := range swapPoints {
		if pt.Timestamp < fromUnix || pt.Timestamp > toUnix || math.IsNaN(pt.Value) || math.IsInf(pt.Value, 0) {
			continue
		}
		idx := int((pt.Timestamp - fromUnix) / bucketWidthSec)
		if idx >= bucketCount {
			idx = bucketCount - 1
		}
		swapAccs[idx].add(pt.Value)
		swapSummary.add(pt.Timestamp, pt.Value)
	}

	buckets := make([]HistoryBucket, bucketCount)
	for i := 0; i < bucketCount; i++ {
		startUnix := fromUnix + int64(i)*bucketWidthSec
		endUnix := startUnix + bucketWidthSec
		if endUnix > toUnix {
			endUnix = toUnix
		}
		buckets[i] = HistoryBucket{
			Start:     time.Unix(startUnix, 0).UTC().Format(time.RFC3339),
			End:       time.Unix(endUnix, 0).UTC().Format(time.RFC3339),
			StartUnix: startUnix,
			EndUnix:   endUnix,
			CPU:       cpuAccs[i].stats(),
			Memory:    memAccs[i].stats(),
			Swap:      swapAccs[i].stats(),
		}
	}

	return HistoryResponse{
		Timestamp:      now.UTC().Format(time.RFC3339),
		Window:         windowLabel,
		From:           fromUTC.Format(time.RFC3339),
		To:             toUTC.Format(time.RFC3339),
		FromUnix:       fromUnix,
		ToUnix:         toUnix,
		BucketWidthSec: bucketWidthSec,
		Buckets:        buckets,
		Summary: HistorySummary{
			CPU:    cpuSummary.finish(),
			Memory: memSummary.finish(),
			Swap:   swapSummary.finish(),
		},
		RawCounts: HistoryRawCounts{
			CPU:    cpuSummary.acc.count,
			Memory: memSummary.acc.count,
			Swap:   swapSummary.acc.count,
		},
	}
}

// @brief Round a finite float64 metric value to two decimal places.
// @satisfies REQ-113
func roundHistory2(v float64) float64 {
	return math.Round(v*100) / 100
}
