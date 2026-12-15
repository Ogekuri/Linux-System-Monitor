package tests

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Ogekuri/Linux-System-Monitor/src/storage"
)

type storageLogEntry struct {
	level string
	msg   string
}

type testStorageLogger struct {
	mu      sync.Mutex
	entries []storageLogEntry
}

func (l *testStorageLogger) Info(format string, args ...any) {
	l.mu.Lock()
	l.entries = append(l.entries, storageLogEntry{level: "INFO", msg: fmt.Sprintf(format, args...)})
	l.mu.Unlock()
}

func (l *testStorageLogger) Warning(format string, args ...any) {
	l.mu.Lock()
	l.entries = append(l.entries, storageLogEntry{level: "WARNING", msg: fmt.Sprintf(format, args...)})
	l.mu.Unlock()
}

func (l *testStorageLogger) Error(format string, args ...any) {
	l.mu.Lock()
	l.entries = append(l.entries, storageLogEntry{level: "ERROR", msg: fmt.Sprintf(format, args...)})
	l.mu.Unlock()
}

func (l *testStorageLogger) countLevel(level string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, e := range l.entries {
		if e.level == level {
			n++
		}
	}
	return n
}

func gzipBytes(t *testing.T, payload []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// @satisfies TST-071 CTN-022 DES-133
func TestStorageStdlibOnly(t *testing.T) {
	fset := token.NewFileSet()
	storageDir := filepath.Join("..", "src", "storage")
	goFiles := 0
	err := filepath.WalkDir(storageDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return walkErr
		}
		goFiles++
		file, parseErr := parser.ParseFile(fset, path, read(t, path), parser.ImportsOnly)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", path, parseErr)
		}
		for _, imp := range file.Imports {
			impPath := strings.Trim(imp.Path.Value, `"`)
			if strings.Contains(impPath, ".") {
				t.Fatalf("%s must use Go standard library only; found import %q", path, impPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if goFiles == 0 {
		t.Fatal("expected at least one Go source file under src/storage")
	}
}

// @satisfies TST-071 DES-134 REQ-101
func TestStorageRecordBatchQuerySortAndClone(t *testing.T) {
	base := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	store := storage.NewStore(storage.StoreOptions{
		Config: storage.DefaultConfig(),
		Now:    func() time.Time { return base },
	})

	// Empty series and non-finite numbers must be ignored without marking dirty.
	store.Record("", base, 1.0)
	store.Record("cpu.total", base, math.NaN())
	store.Record("cpu.total", base, math.Inf(1))
	store.Record("cpu.total", base, math.Inf(-1))
	store.RecordBatch(base, map[string]float64{
		"":         5.0,
		"bad.nan":  math.NaN(),
		"bad.inf":  math.Inf(1),
		"bad.ninf": math.Inf(-1),
	})
	if st := store.Stats(); st.SeriesCount != 0 || st.TotalPoints != 0 || st.Dirty {
		t.Fatalf("expected empty clean store after ignored inputs, got %+v", st)
	}

	// Chronological, out-of-order, and duplicate-timestamp upserts.
	store.Record("cpu.total", base.Add(20*time.Second), 20.0)
	store.Record("cpu.total", base.Add(10*time.Second), 10.0)
	store.Record("cpu.total", base.Add(30*time.Second), 30.0)
	store.Record("cpu.total", base.Add(10*time.Second), 12.5) // upsert middle
	store.Record("cpu.total", base.Add(30*time.Second), 31.5) // upsert tail

	store.RecordBatch(base.Add(15*time.Second), map[string]float64{
		"mem.used_pct": 64.2,
		"swap.pct":     5.0,
		"":             99.0,
		"ignored.nan":  math.NaN(),
	})

	// SeriesNames must be deterministic sorted order.
	equal(t, strings.Join(store.SeriesNames(), ","), "cpu.total,mem.used_pct,swap.pct")

	// Full query returns ascending sorted points with upserted values.
	all := store.Query("cpu.total", time.Time{}, time.Time{})
	if len(all) != 3 {
		t.Fatalf("expected 3 points, got %d: %+v", len(all), all)
	}
	if all[0].Timestamp != base.Add(10*time.Second).Unix() || all[0].Value != 12.5 ||
		all[1].Timestamp != base.Add(20*time.Second).Unix() || all[1].Value != 20.0 ||
		all[2].Timestamp != base.Add(30*time.Second).Unix() || all[2].Value != 31.5 {
		t.Fatalf("unexpected sorted points: %+v", all)
	}

	// Mutating returned slice must not affect internal store state.
	all[0].Value = 999.0
	again := store.Query("cpu.total", base.Add(10*time.Second), base.Add(20*time.Second))
	if len(again) != 2 || again[0].Value != 12.5 || again[1].Value != 20.0 {
		t.Fatalf("query clone isolation or range bounds failed: %+v", again)
	}

	// Inverted range and unknown series return empty non-nil slices.
	if inv := store.Query("cpu.total", base.Add(30*time.Second), base.Add(10*time.Second)); inv == nil || len(inv) != 0 {
		t.Fatalf("expected empty non-nil slice for inverted range, got %#v", inv)
	}
	if missing := store.Query("does.not.exist", time.Time{}, time.Time{}); missing == nil || len(missing) != 0 {
		t.Fatalf("expected empty non-nil slice for missing series, got %#v", missing)
	}
}

// @satisfies TST-071 TST-072 PRJ-016 CTN-022 DES-135 REQ-100 REQ-102 REQ-104
func TestStorageAtomicSaveReloadPermissionsAndDirtySkip(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "nested", "state", "monitoring.db.gz")
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	store := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{
			Path:          dbPath,
			SaveInterval:  60 * time.Second,
			RetentionDays: 30,
		},
		Now: func() time.Time { return now },
	})

	// Missing file on boot initializes cleanly without error or file creation.
	if err := store.Load(); err != nil {
		t.Fatalf("expected clean load on missing file, got %v", err)
	}
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Fatalf("expected missing file not to be created by Load, err=%v", err)
	}

	// SaveIfDirty skips write when unmodified.
	saved, err := store.SaveIfDirty()
	if err != nil || saved {
		t.Fatalf("expected dirty-skip (false, nil), got (%v, %v)", saved, err)
	}
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Fatalf("expected dirty-skip not to write disk, err=%v", err)
	}

	// Record points and flush via SaveIfDirty.
	store.Record("cpu.total", now.Add(-2*time.Minute), 42.5)
	store.Record("cpu.total", now.Add(-1*time.Minute), 55.0)
	store.Record("mem.used_pct", now.Add(-1*time.Minute), 71.25)

	saved, err = store.SaveIfDirty()
	if err != nil || !saved {
		t.Fatalf("expected SaveIfDirty to persist, got (%v, %v)", saved, err)
	}

	// Verify 0700 parent dir and 0600 file permissions.
	dirInfo, err := os.Stat(filepath.Dir(dbPath))
	if err != nil {
		t.Fatal(err)
	}
	if perm := dirInfo.Mode().Perm(); perm != 0o700 {
		t.Fatalf("expected parent dir mode 0700, got %04o", perm)
	}
	fileInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if perm := fileInfo.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected db file mode 0600, got %04o", perm)
	}

	// Verify gzip-compressed versioned JSON envelope on disk.
	rawBytes, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(bytes.NewReader(rawBytes))
	if err != nil {
		t.Fatalf("expected valid gzip file: %v", err)
	}
	decoded, err := io.ReadAll(gz)
	_ = gz.Close()
	if err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal(decoded, &env); err != nil {
		t.Fatalf("expected valid JSON inside gzip: %v", err)
	}
	if env["version"] != float64(1) {
		t.Fatalf("expected format version 1, got %v", env["version"])
	}

	// Second SaveIfDirty without changes must skip disk I/O.
	saved2, err := store.SaveIfDirty()
	if err != nil || saved2 {
		t.Fatalf("expected second SaveIfDirty to skip, got (%v, %v)", saved2, err)
	}
	if st := store.Stats(); st.SaveCount != 1 || st.Dirty {
		t.Fatalf("expected SaveCount=1 and Dirty=false, got %+v", st)
	}

	// Reload into a fresh Store instance and verify exact round-trip fidelity.
	reloaded := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{
			Path:          dbPath,
			SaveInterval:  60 * time.Second,
			RetentionDays: 30,
		},
		Now: func() time.Time { return now },
	})
	if err := reloaded.Load(); err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	cpuPts := reloaded.Query("cpu.total", time.Time{}, time.Time{})
	memPts := reloaded.Query("mem.used_pct", time.Time{}, time.Time{})
	if len(cpuPts) != 2 || cpuPts[0].Value != 42.5 || cpuPts[1].Value != 55.0 {
		t.Fatalf("reloaded cpu.total mismatch: %+v", cpuPts)
	}
	if len(memPts) != 1 || memPts[0].Value != 71.25 {
		t.Fatalf("reloaded mem.used_pct mismatch: %+v", memPts)
	}
	if st := reloaded.Stats(); st.Dirty || st.SeriesCount != 2 || st.TotalPoints != 3 {
		t.Fatalf("unexpected reloaded stats: %+v", st)
	}
}

// @satisfies TST-072 DES-135 REQ-102
func TestStorageCorruptAndUnreadableFilePreservation(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name    string
		content []byte
		wantErr string
	}{
		{name: "not gzip", content: []byte("plain corrupt bytes"), wantErr: "corrupt gzip"},
		{name: "bad json inside gzip", content: gzipBytes(t, []byte("{broken json")), wantErr: "corrupt JSON"},
		{name: "unsupported version", content: gzipBytes(t, []byte(`{"version":99,"series":{}}`)), wantErr: "unsupported database format version"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dbPath := filepath.Join(t.TempDir(), "monitoring.db.gz")
			if err := os.WriteFile(dbPath, tc.content, 0o600); err != nil {
				t.Fatal(err)
			}
			store := storage.NewStore(storage.StoreOptions{
				Config: storage.Config{Path: dbPath, SaveInterval: time.Minute, RetentionDays: 30},
				Now:    func() time.Time { return now },
			})
			err := store.Load()
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
			after, readErr := os.ReadFile(dbPath)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if !bytes.Equal(after, tc.content) {
				t.Fatalf("corrupt file was modified during failed Load")
			}
		})
	}

	// Failed Save must not overwrite an existing valid file or crash.
	dir := t.TempDir()
	blocker := filepath.Join(dir, "file-not-dir")
	if err := os.WriteFile(blocker, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	badPath := filepath.Join(blocker, "monitoring.db.gz")
	store := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{Path: badPath, SaveInterval: time.Minute, RetentionDays: 30},
		Now:    func() time.Time { return now },
	})
	store.Record("cpu.total", now, 10.0)
	if err := store.Save(); err == nil {
		t.Fatal("expected Save error when parent path is not a directory")
	}
	if st := store.Stats(); st.LastSaveError == "" || !st.Dirty {
		t.Fatalf("expected LastSaveError set and Dirty preserved on failed Save, got %+v", st)
	}
	equal(t, read(t, blocker), "existing")
}

// @satisfies TST-071 REQ-103 REQ-104 REQ-105
func TestStorageRetentionPurgeBootPeriodicAndLiveTightening(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "monitoring.db.gz")
	var clockMu sync.Mutex
	curTime := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	nowFn := func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return curTime
	}
	advance := func(d time.Duration) {
		clockMu.Lock()
		curTime = curTime.Add(d)
		clockMu.Unlock()
	}

	store := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{Path: dbPath, SaveInterval: time.Minute, RetentionDays: 30},
		Now:    nowFn,
	})

	// Record points across retention boundary:
	// - 40d old: expired under 30d
	// - 30d + 1s old: strictly older than cutoff -> expired
	// - exactly 30d old: retained
	// - 10d old: retained under 30d, expired once tightened to 7d
	// - 1d old: retained under both 30d and 7d
	t0 := nowFn()
	store.Record("expired.only", t0.Add(-40*24*time.Hour), 1.0)
	store.Record("cpu.total", t0.Add(-30*24*time.Hour-time.Second), 2.0)
	store.Record("cpu.total", t0.Add(-30*24*time.Hour), 3.0)
	store.Record("cpu.total", t0.Add(-10*24*time.Hour), 4.0)
	store.Record("cpu.total", t0.Add(-1*24*time.Hour), 5.0)

	removed := store.Purge(t0)
	if removed != 2 {
		t.Fatalf("expected 2 purged points, got %d", removed)
	}
	equal(t, strings.Join(store.SeriesNames(), ","), "cpu.total")
	pts := store.Query("cpu.total", time.Time{}, time.Time{})
	if len(pts) != 3 || pts[0].Value != 3.0 || pts[1].Value != 4.0 || pts[2].Value != 5.0 {
		t.Fatalf("unexpected retained points after 30d purge: %+v", pts)
	}

	// Save current 3 points, advance clock by 10 days, and verify boot Load purges the now-40d-old point.
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	advance(10 * 24 * time.Hour)

	reloaded := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{Path: dbPath, SaveInterval: time.Minute, RetentionDays: 30},
		Now:    nowFn,
	})
	if err := reloaded.Load(); err != nil {
		t.Fatal(err)
	}
	reloadedPts := reloaded.Query("cpu.total", time.Time{}, time.Time{})
	if len(reloadedPts) != 2 || reloadedPts[0].Value != 4.0 || reloadedPts[1].Value != 5.0 {
		t.Fatalf("expected boot Load to purge 40d-old point, got %+v", reloadedPts)
	}
	if st := reloaded.Stats(); !st.Dirty || st.TotalPurged != 1 {
		t.Fatalf("expected boot-purged store to be marked dirty with TotalPurged=1, got %+v", st)
	}

	// Tightening retention via UpdateConfig immediately purges points older than 15 days (4.0 is now 20d old) and keeps active Path.
	reloaded.UpdateConfig(storage.Config{
		Path:          "/ignored/other/path.db.gz",
		SaveInterval:  10 * time.Second,
		RetentionDays: 15,
	})
	equal(t, reloaded.Path(), dbPath)
	afterTighten := reloaded.Query("cpu.total", time.Time{}, time.Time{})
	if len(afterTighten) != 1 || afterTighten[0].Value != 5.0 {
		t.Fatalf("expected immediate purge after tightening retention, got %+v", afterTighten)
	}
	if st := reloaded.Stats(); st.RetentionDays != 15 || st.SaveIntervalSec != 10 {
		t.Fatalf("expected live updated retention/interval, got %+v", st)
	}
}

// @satisfies TST-071 DES-134 DES-135 REQ-103 REQ-104 REQ-105
func TestStorageRunPeriodicSyncAndConcurrency(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "concurrent.db.gz")
	logger := &testStorageLogger{}
	base := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	store := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{
			Path:          dbPath,
			SaveInterval:  25 * time.Millisecond,
			RetentionDays: 30,
		},
		Now:    func() time.Time { return base },
		Logger: logger,
	})

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		store.Run(ctx)
	}()

	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		w := w
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 40; i++ {
				ts := base.Add(time.Duration(i) * time.Second)
				store.Record(fmt.Sprintf("worker.%d", w), ts, float64(i))
				store.RecordBatch(ts, map[string]float64{"shared.cpu": float64(i + w)})
			}
		}()
	}
	for r := 0; r < 3; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 40; i++ {
				_ = store.Query("shared.cpu", base, base.Add(time.Minute))
				_ = store.SeriesNames()
				_ = store.Stats()
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		store.UpdateConfig(storage.Config{
			SaveInterval:  20 * time.Millisecond,
			RetentionDays: 30,
		})
		_ = store.Purge(base)
	}()

	wg.Wait()

	waitUntil(t, 2*time.Second, func() bool {
		st := store.Stats()
		return st.SaveCount >= 1 && !st.Dirty
	}, "periodic database save completion")

	cancel()
	select {
	case <-runDone:
	case <-time.After(2 * time.Second):
		t.Fatal("Store.Run did not exit after context cancellation")
	}

	if logger.countLevel("INFO") == 0 {
		t.Fatal("expected INFO log on periodic database save")
	}
	if logger.countLevel("ERROR") != 0 {
		t.Fatalf("unexpected ERROR logs during concurrent sync: %d", logger.countLevel("ERROR"))
	}

	// Verify persisted file loads cleanly with all 4 worker series + shared.cpu.
	verify := storage.NewStore(storage.StoreOptions{
		Config: storage.Config{Path: dbPath, SaveInterval: time.Minute, RetentionDays: 30},
		Now:    func() time.Time { return base },
	})
	if err := verify.Load(); err != nil {
		t.Fatalf("failed to reload concurrently persisted database: %v", err)
	}
	equal(t, strings.Join(verify.SeriesNames(), ","), "shared.cpu,worker.0,worker.1,worker.2,worker.3")
	if pts := verify.Query("worker.0", time.Time{}, time.Time{}); len(pts) != 40 {
		t.Fatalf("expected 40 points in worker.0, got %d", len(pts))
	}
}
