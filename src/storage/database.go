// Package storage provides a thread-safe in-memory monitoring time-series database with atomic gzip-JSON disk persistence and automatic retention purging.
package storage

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Canonical default and boundary constants for the monitoring time-series database.
// @brief Define default and bounded persistence intervals, retention periods, and file permissions.
// @details Used by storage.Config normalization, CLI schema defaults, and service config validation.
// @satisfies PRJ-016 DES-133 DES-135 REQ-099 REQ-100
const (
	DefaultSaveInterval  = 60 * time.Second
	DefaultRetentionDays = 30
	MinSaveInterval      = 1 * time.Second
	MaxSaveInterval      = 86400 * time.Second
	MinRetentionDays     = 1
	MaxRetentionDays     = 3650

	storageFormatVersion = 1
	storageDirPerm       = 0o700
	storageFilePerm      = 0o600
	maxDecodedBytes      = 128 << 20
)

// LogSink receives structured diagnostic log messages from the storage subsystem.
// @brief Decouple storage logging from the concrete supervisor syslog logger.
// @details Implementations must be safe for concurrent invocation.
// @satisfies DES-133 REQ-104
type LogSink interface {
	Info(format string, args ...any)
	Warning(format string, args ...any)
	Error(format string, args ...any)
}

// Config holds runtime persistence and retention settings for the monitoring database.
// @brief Carry validated database path, periodic save interval, and retention window.
// @details SaveInterval and RetentionDays can be updated live on SIGHUP via Store.UpdateConfig.
// @satisfies PRJ-016 DES-133 REQ-099 REQ-100 REQ-105
type Config struct {
	Path          string
	SaveInterval  time.Duration
	RetentionDays int
}

// DefaultConfig returns a Config initialized with canonical schema defaults.
// @brief Construct default database persistence and retention settings.
// @details Defaults to empty path (resolved by service config), 60-second save interval, and 30-day retention.
// @return Default Config instance.
// @satisfies PRJ-016 REQ-099
func DefaultConfig() Config {
	return Config{
		Path:          "",
		SaveInterval:  DefaultSaveInterval,
		RetentionDays: DefaultRetentionDays,
	}
}

// @brief Normalize unset or out-of-range timing and retention values to safe bounds.
// @satisfies DES-133 REQ-099 REQ-103 REQ-104
func (c Config) normalized() Config {
	c.Path = strings.TrimSpace(c.Path)
	if c.SaveInterval <= 0 {
		c.SaveInterval = DefaultSaveInterval
	} else if c.SaveInterval > MaxSaveInterval {
		c.SaveInterval = MaxSaveInterval
	}
	if c.RetentionDays <= 0 {
		c.RetentionDays = DefaultRetentionDays
	} else if c.RetentionDays > MaxRetentionDays {
		c.RetentionDays = MaxRetentionDays
	}
	return c
}

// Point represents one timestamped numeric monitoring sample.
// @brief Store a single Unix-second timestamp and finite floating-point metric value.
// @details Stored in ascending Timestamp order per named time series.
// @satisfies DES-134 REQ-101
type Point struct {
	Timestamp int64   `json:"ts"`
	Value     float64 `json:"v"`
}

// Stats captures a credential-free telemetry snapshot of the in-memory database.
// @brief Expose current series count, point totals, persistence counters, and retention settings.
// @details Safe for diagnostics and unit test verification without exposing secrets.
// @satisfies DES-133 DES-135 REQ-103 REQ-104
type Stats struct {
	Path            string `json:"path,omitempty"`
	SaveIntervalSec int    `json:"save_interval_sec"`
	RetentionDays   int    `json:"retention_days"`
	SeriesCount     int    `json:"series_count"`
	TotalPoints     int    `json:"total_points"`
	Dirty           bool   `json:"dirty"`
	SaveCount       int64  `json:"save_count"`
	TotalPurged     int64  `json:"total_purged"`
	LastSaveAt      string `json:"last_save_at,omitempty"`
	LastPurgeAt     string `json:"last_purge_at,omitempty"`
	LastSaveError   string `json:"last_save_error,omitempty"`
}

type persistedEnvelope struct {
	Version int                `json:"version"`
	SavedAt string             `json:"saved_at"`
	Series  map[string][]Point `json:"series"`
}

// StoreOptions configures a Store instance.
// @brief Configure database persistence settings, injectable clock, and optional log sink.
// @details Optional Now and Logger callbacks enable deterministic unit testing without global state.
// @satisfies DES-133 DES-134
type StoreOptions struct {
	Config Config
	Now    func() time.Time
	Logger LogSink
}

// Store is a thread-safe in-memory monitoring time-series database with atomic gzip-JSON disk persistence.
// @brief Manage named timestamp-ordered numeric series with periodic flushing and retention purging.
// @details Protected by sync.RWMutex for concurrent readers/writers and a dedicated saveMu so disk I/O runs outside the in-memory lock.
// @satisfies PRJ-016 CTN-022 DES-133 DES-134 DES-135 DES-136 REQ-100 REQ-101 REQ-102 REQ-103 REQ-104 REQ-105 REQ-106
type Store struct {
	now      func() time.Time
	reloadCh chan struct{}
	saveMu   sync.Mutex

	mu              sync.RWMutex
	cfg             Config
	logger          LogSink
	series          map[string][]Point
	generation      uint64
	savedGeneration uint64
	saveCount       int64
	totalPurged     int64
	lastSaveAt      time.Time
	lastPurgeAt     time.Time
	lastSaveError   string
}

// NewStore creates an initialized in-memory monitoring database Store.
// @brief Construct a new Store with normalized configuration and optional clock/logger.
// @details Complexity: O(1). Side effects: none (does not touch disk until Load or Save is called).
// @param opts StoreOptions carrying Config, optional Now clock, and optional Logger.
// @return Initialized Store pointer.
// @satisfies PRJ-016 DES-133 DES-134
func NewStore(opts StoreOptions) *Store {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	return &Store{
		now:      nowFn,
		reloadCh: make(chan struct{}, 1),
		cfg:      opts.Config.normalized(),
		logger:   opts.Logger,
		series:   make(map[string][]Point),
	}
}

// SetLogger updates the log sink used for persistence diagnostics.
// @brief Replace the active LogSink under write lock.
// @details Complexity: O(1). Side effects: updates internal logger pointer.
// @param l LogSink implementation (may be nil to disable logging).
// @satisfies DES-133 REQ-104
func (s *Store) SetLogger(l LogSink) {
	s.mu.Lock()
	s.logger = l
	s.mu.Unlock()
}

// @brief Read the active LogSink under read lock.
// @satisfies DES-133
func (s *Store) getLogger() LogSink {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.logger
}

// Path returns the configured persistence file path for this store.
// @brief Return the active database file path.
// @details Complexity: O(1). Side effects: none.
// @return Configured file path (empty when running in-memory only).
// @satisfies DES-133 REQ-100 REQ-105
func (s *Store) Path() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.Path
}

// @brief Read the active save interval duration under read lock.
// @satisfies DES-133 REQ-104
func (s *Store) saveInterval() time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.SaveInterval
}

// Record inserts or upserts a single numeric sample into the named time series.
// @brief Record one timestamped metric value in memory.
// @details Ignores empty series names and NaN/Inf values; maintains ascending timestamp order in O(1) amortized for chronological appends and O(log N + N) for out-of-order inserts. Side effects: mutates in-memory series and increments dirty generation.
// @param series Metric series identifier.
// @param ts Sample timestamp (zero time falls back to store clock).
// @param value Finite floating-point measurement.
// @satisfies DES-134 REQ-101
func (s *Store) Record(series string, ts time.Time, value float64) {
	if series == "" || math.IsNaN(value) || math.IsInf(value, 0) {
		return
	}
	if ts.IsZero() {
		ts = s.now()
	}
	tsUnix := ts.UTC().Unix()

	s.mu.Lock()
	s.recordLocked(series, tsUnix, value)
	s.generation++
	s.mu.Unlock()
}

// RecordBatch inserts or upserts multiple named metric samples sharing one timestamp under a single write lock.
// @brief Record a batch of named metrics at a common timestamp.
// @details Ignores empty series names and non-finite values; bumps dirty generation once if at least one valid sample is recorded. Complexity: O(M) for chronological appends over M metrics.
// @param ts Common sample timestamp (zero time falls back to store clock).
// @param metrics Map of series name to numeric value.
// @satisfies DES-134 REQ-101
func (s *Store) RecordBatch(ts time.Time, metrics map[string]float64) {
	if len(metrics) == 0 {
		return
	}
	if ts.IsZero() {
		ts = s.now()
	}
	tsUnix := ts.UTC().Unix()

	s.mu.Lock()
	recorded := false
	for name, value := range metrics {
		if name == "" || math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}
		s.recordLocked(name, tsUnix, value)
		recorded = true
	}
	if recorded {
		s.generation++
	}
	s.mu.Unlock()
}

// @brief Insert or upsert one point into a sorted series slice while holding s.mu.
// @satisfies DES-134 REQ-101
func (s *Store) recordLocked(series string, tsUnix int64, value float64) {
	pts := s.series[series]
	n := len(pts)
	pt := Point{Timestamp: tsUnix, Value: value}
	if n == 0 || tsUnix > pts[n-1].Timestamp {
		s.series[series] = append(pts, pt)
		return
	}
	if tsUnix == pts[n-1].Timestamp {
		pts[n-1].Value = value
		return
	}
	idx := sort.Search(n, func(i int) bool { return pts[i].Timestamp >= tsUnix })
	if idx < n && pts[idx].Timestamp == tsUnix {
		pts[idx].Value = value
		return
	}
	pts = append(pts, Point{})
	copy(pts[idx+1:], pts[idx:])
	pts[idx] = pt
	s.series[series] = pts
}

// Query returns a cloned slice of points for series within the inclusive [from, to] time range.
// @brief Query timestamp-ordered samples for one series within optional bounds.
// @details Uses O(log N) binary search over the sorted series slice and clones the matching window. Zero from or to leaves that bound open. Side effects: none.
// @param series Metric series identifier.
// @param from Inclusive lower timestamp bound (zero for unbounded start).
// @param to Inclusive upper timestamp bound (zero for unbounded end).
// @return Cloned slice of matching Point values (empty non-nil slice when no match).
// @satisfies DES-134 REQ-101
func (s *Store) Query(series string, from, to time.Time) []Point {
	s.mu.RLock()
	defer s.mu.RUnlock()

	pts := s.series[series]
	if len(pts) == 0 {
		return []Point{}
	}

	start := 0
	if !from.IsZero() {
		fromTS := from.UTC().Unix()
		start = sort.Search(len(pts), func(i int) bool { return pts[i].Timestamp >= fromTS })
	}

	end := len(pts)
	if !to.IsZero() {
		toTS := to.UTC().Unix()
		end = sort.Search(len(pts), func(i int) bool { return pts[i].Timestamp > toTS })
	}

	if start >= end {
		return []Point{}
	}
	out := make([]Point, end-start)
	copy(out, pts[start:end])
	return out
}

// SeriesNames returns all active series identifiers in deterministic sorted order.
// @brief List every non-empty series currently stored in memory.
// @details Complexity: O(S log S) over S series. Side effects: none.
// @return Lexically sorted slice of series names.
// @satisfies DES-134
func (s *Store) SeriesNames() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	names := make([]string, 0, len(s.series))
	for name := range s.series {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// Purge removes all samples strictly older than now minus the configured retention period.
// @brief Enforce retention window by removing expired samples and reclaiming memory.
// @details Uses O(log N) binary search per series, drops empty series, reallocates retained slices to release backing arrays, and marks the store dirty when any point is removed.
// @param now Reference timestamp (zero falls back to store clock).
// @return Number of purged points across all series.
// @satisfies DES-134 REQ-103
func (s *Store) Purge(now time.Time) int {
	if now.IsZero() {
		now = s.now()
	}
	s.mu.Lock()
	removed := s.purgeLocked(now.UTC())
	s.mu.Unlock()
	return removed
}

// @brief Execute retention purge while holding s.mu.
// @satisfies DES-134 REQ-103
func (s *Store) purgeLocked(now time.Time) int {
	cutoff := now.UTC().Add(-time.Duration(s.cfg.RetentionDays) * 24 * time.Hour).Unix()
	removed := 0
	for name, pts := range s.series {
		keepIdx := sort.Search(len(pts), func(i int) bool { return pts[i].Timestamp >= cutoff })
		if keepIdx == 0 {
			continue
		}
		if keepIdx >= len(pts) {
			removed += len(pts)
			delete(s.series, name)
			continue
		}
		removed += keepIdx
		kept := make([]Point, len(pts)-keepIdx)
		copy(kept, pts[keepIdx:])
		s.series[name] = kept
	}
	if removed > 0 {
		s.generation++
		s.totalPurged += int64(removed)
		s.lastPurgeAt = now.UTC()
	}
	return removed
}

// @brief Normalize loaded series by sorting ascending and deduplicating identical timestamps.
// @satisfies DES-134 REQ-102
func normalizePoints(pts []Point) []Point {
	if len(pts) == 0 {
		return nil
	}
	valid := make([]Point, 0, len(pts))
	for _, pt := range pts {
		if math.IsNaN(pt.Value) || math.IsInf(pt.Value, 0) {
			continue
		}
		valid = append(valid, pt)
	}
	if len(valid) == 0 {
		return nil
	}
	sort.SliceStable(valid, func(i, j int) bool {
		return valid[i].Timestamp < valid[j].Timestamp
	})
	dedup := make([]Point, 0, len(valid))
	for _, pt := range valid {
		if n := len(dedup); n > 0 && dedup[n-1].Timestamp == pt.Timestamp {
			dedup[n-1].Value = pt.Value
			continue
		}
		dedup = append(dedup, pt)
	}
	return dedup
}

// Load reads and validates the persisted gzip-JSON database file into memory and applies boot retention purging.
// @brief Reload persisted time-series data from disk on startup.
// @details Initializes cleanly when Path is empty or the file does not exist; returns an error without modifying or overwriting a corrupted or unreadable file. Complexity: O(P log P) over P loaded points.
// @return Nil on success or absent file, or a descriptive read/decode/version error.
// @satisfies PRJ-016 CTN-022 DES-135 REQ-102 REQ-103
func (s *Store) Load() error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()

	path := s.Path()
	if path == "" {
		return nil
	}

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			s.mu.Lock()
			s.series = make(map[string][]Point)
			s.savedGeneration = s.generation
			s.mu.Unlock()
			return nil
		}
		return fmt.Errorf("cannot open database file %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("corrupt gzip database file %s: %w", path, err)
	}
	defer func() { _ = gz.Close() }()

	raw, err := io.ReadAll(io.LimitReader(gz, maxDecodedBytes+1))
	if err != nil {
		return fmt.Errorf("cannot decompress database file %s: %w", path, err)
	}
	if len(raw) > maxDecodedBytes {
		return fmt.Errorf("database file %s exceeds maximum decoded size (%d bytes)", path, maxDecodedBytes)
	}
	if err := gz.Close(); err != nil {
		return fmt.Errorf("corrupt gzip trailer in database file %s: %w", path, err)
	}

	var env persistedEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("corrupt JSON in database file %s: %w", path, err)
	}
	if env.Version != storageFormatVersion {
		return fmt.Errorf("unsupported database format version %d in %s (expected %d)", env.Version, path, storageFormatVersion)
	}

	normalized := make(map[string][]Point, len(env.Series))
	for name, pts := range env.Series {
		if name == "" {
			continue
		}
		if clean := normalizePoints(pts); len(clean) > 0 {
			normalized[name] = clean
		}
	}

	now := s.now().UTC()
	s.mu.Lock()
	s.series = normalized
	baseGen := s.generation
	s.purgeLocked(now)
	// When purgeLocked removes expired points it increments s.generation, leaving the store dirty for the next sync without writing disk during Load.
	s.savedGeneration = baseGen
	s.mu.Unlock()
	return nil
}

// Save purges expired records and writes the complete database snapshot atomically to disk.
// @brief Unconditionally persist the current database state to disk when Path is configured.
// @details Copies a snapshot under lock, releases the lock before compression and disk I/O, and writes via a same-directory 0600 temp file, fsync, and atomic rename.
// @return Nil on success or when Path is empty, or an I/O error leaving any existing file intact.
// @satisfies PRJ-016 CTN-022 DES-135 REQ-100 REQ-103 REQ-104 REQ-106
func (s *Store) Save() error {
	_, err := s.save(false)
	return err
}

// SaveIfDirty purges expired records and persists to disk only when in-memory state changed since the last save.
// @brief Conditionally flush dirty database state to disk.
// @details Skips disk I/O when no new samples were recorded and no expired points were purged since the last successful save.
// @return Saved boolean indicating whether a disk write occurred, plus any persistence error.
// @satisfies PRJ-016 DES-135 REQ-103 REQ-104
func (s *Store) SaveIfDirty() (bool, error) {
	return s.save(true)
}

// @brief Serialize snapshot copying and atomic gzip-JSON persistence outside the in-memory lock.
// @satisfies CTN-022 DES-135 REQ-100 REQ-103 REQ-104
func (s *Store) save(onlyIfDirty bool) (bool, error) {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()

	now := s.now().UTC()

	s.mu.Lock()
	s.purgeLocked(now)
	path := s.cfg.Path
	if path == "" {
		s.mu.Unlock()
		return false, nil
	}
	if onlyIfDirty && s.generation == s.savedGeneration {
		s.mu.Unlock()
		return false, nil
	}
	snapGen := s.generation
	snapSeries := make(map[string][]Point, len(s.series))
	for name, pts := range s.series {
		cloned := make([]Point, len(pts))
		copy(cloned, pts)
		snapSeries[name] = cloned
	}
	s.mu.Unlock()

	env := persistedEnvelope{
		Version: storageFormatVersion,
		SavedAt: now.Format(time.RFC3339),
		Series:  snapSeries,
	}

	if err := writeEnvelopeAtomic(path, env); err != nil {
		s.mu.Lock()
		s.lastSaveError = err.Error()
		s.mu.Unlock()
		return false, err
	}

	s.mu.Lock()
	if snapGen > s.savedGeneration {
		s.savedGeneration = snapGen
	}
	s.saveCount++
	s.lastSaveAt = now
	s.lastSaveError = ""
	s.mu.Unlock()
	return true, nil
}

// @brief Write versioned gzip-JSON envelope atomically with 0700 parent dir, 0600 file mode, fsync, and rename.
// @satisfies CTN-022 DES-135 REQ-100
func writeEnvelopeAtomic(path string, env persistedEnvelope) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, storageDirPerm); err != nil {
		return fmt.Errorf("cannot create database directory %s: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".monitoring-db-*.tmp")
	if err != nil {
		return fmt.Errorf("cannot prepare temporary database file in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if err := tmp.Chmod(storageFilePerm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("cannot set database file permissions: %w", err)
	}

	gz := gzip.NewWriter(tmp)
	enc := json.NewEncoder(gz)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(env); err != nil {
		_ = gz.Close()
		_ = tmp.Close()
		return fmt.Errorf("cannot encode database snapshot: %w", err)
	}
	if err := gz.Close(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("cannot finalize gzip database stream: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("cannot fsync temporary database file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("cannot close temporary database file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("cannot atomically replace database file %s: %w", path, err)
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// UpdateConfig updates the periodic save interval and retention period live without altering the active path.
// @brief Apply reloaded database interval and retention settings at runtime.
// @details Normalizes settings, immediately runs retention purging against the new RetentionDays, and signals Run to reset its ticker.
// @param cfg Updated storage.Config (Path is ignored to preserve the active file until restart).
// @satisfies DES-133 REQ-103 REQ-105
func (s *Store) UpdateConfig(cfg Config) {
	norm := cfg.normalized()
	now := s.now().UTC()

	s.mu.Lock()
	s.cfg.SaveInterval = norm.SaveInterval
	s.cfg.RetentionDays = norm.RetentionDays
	s.purgeLocked(now)
	s.mu.Unlock()

	select {
	case s.reloadCh <- struct{}{}:
	default:
	}
}

// Run executes the periodic retention purge and dirty-save synchronization loop until ctx is canceled.
// @brief Run the background periodic persistence and purge ticker loop (THR:main#storage-sync).
// @details Dynamically resets the ticker when UpdateConfig signals a new interval and logs save failures without terminating.
// @param ctx Cancellation context governing the sync loop lifetime.
// @satisfies PRJ-016 DES-133 DES-136 REQ-103 REQ-104 REQ-105
func (s *Store) Run(ctx context.Context) {
	interval := s.saveInterval()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.reloadCh:
			next := s.saveInterval()
			if next != interval {
				interval = next
				ticker.Reset(interval)
			}
		case <-ticker.C:
			saved, err := s.SaveIfDirty()
			if err != nil {
				if l := s.getLogger(); l != nil {
					l.Error("database periodic save failed: %v", err)
				}
			} else if saved {
				if l := s.getLogger(); l != nil {
					l.Info("database periodic save completed path=%s", s.Path())
				}
			}
		}
	}
}

// Stats returns a thread-safe, credential-free snapshot of database metrics and persistence state.
// @brief Snapshot current series/point counts, dirty flag, and persistence telemetry.
// @details Complexity: O(S) over S series. Side effects: none.
// @return Stats value copy.
// @satisfies DES-133 REQ-103 REQ-104
func (s *Store) Stats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	totalPoints := 0
	for _, pts := range s.series {
		totalPoints += len(pts)
	}
	intervalSec := int(s.cfg.SaveInterval / time.Second)
	if intervalSec <= 0 && s.cfg.SaveInterval > 0 {
		intervalSec = 1
	}
	var lastSave, lastPurge string
	if !s.lastSaveAt.IsZero() {
		lastSave = s.lastSaveAt.UTC().Format(time.RFC3339)
	}
	if !s.lastPurgeAt.IsZero() {
		lastPurge = s.lastPurgeAt.UTC().Format(time.RFC3339)
	}
	return Stats{
		Path:            s.cfg.Path,
		SaveIntervalSec: intervalSec,
		RetentionDays:   s.cfg.RetentionDays,
		SeriesCount:     len(s.series),
		TotalPoints:     totalPoints,
		Dirty:           s.generation != s.savedGeneration,
		SaveCount:       s.saveCount,
		TotalPurged:     s.totalPurged,
		LastSaveAt:      lastSave,
		LastPurgeAt:     lastPurge,
		LastSaveError:   s.lastSaveError,
	}
}
