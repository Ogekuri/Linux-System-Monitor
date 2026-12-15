package tests

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/Ogekuri/Linux-System-Monitor/src/sysinfo"
)

// @satisfies TST-047 DES-106 REQ-070
func TestSysinfoCollectorSyntheticProc(t *testing.T) {
	proc := t.TempDir()
	write(t, filepath.Join(proc, "loadavg"), "0.42 0.35 0.21 1/312 4211\n")
	write(t, filepath.Join(proc, "stat"), "cpu  100 20 30 850 0 0 0 0 0 0\ncpu0 50 10 15 425 0 0 0 0 0 0\n")
	write(t, filepath.Join(proc, "meminfo"), "MemTotal:       16384000 kB\nMemFree:         2048000 kB\nMemAvailable:   12288000 kB\nSwapTotal:       4096000 kB\nSwapFree:        3072000 kB\n")
	write(t, filepath.Join(proc, "uptime"), "12345.67 45678.90\n")

	c := sysinfo.NewCollector(proc)

	// First sample computes cumulative percentages.
	first, err := c.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if first.Load.Load1 != 0.42 || first.Load.Load5 != 0.35 || first.Load.Load15 != 0.21 {
		t.Fatalf("unexpected loadavg: %+v", first.Load)
	}
	if first.UptimeSeconds != 12345.67 {
		t.Fatalf("unexpected uptime: %v", first.UptimeSeconds)
	}
	if first.CPU.Cores <= 0 {
		t.Fatalf("expected positive CPU cores, got %d", first.CPU.Cores)
	}
	if math.Abs(first.CPU.UsagePercent-15.0) > 0.01 || math.Abs(first.CPU.UserPercent-12.0) > 0.01 || math.Abs(first.CPU.SystemPercent-3.0) > 0.01 {
		t.Fatalf("unexpected first CPU percentages: %+v", first.CPU)
	}
	if first.Memory.TotalBytes != 16384000*1024 || first.Memory.AvailableBytes != 12288000*1024 || first.Memory.UsedBytes != 4096000*1024 {
		t.Fatalf("unexpected memory bytes: %+v", first.Memory)
	}
	if math.Abs(first.Memory.UsedPercent-25.0) > 0.01 || math.Abs(first.Memory.SwapUsedPercent-25.0) > 0.01 {
		t.Fatalf("unexpected memory percentages: %+v", first.Memory)
	}

	// Second sample advances /proc/stat by 100 ticks: +40 user, +10 system, +50 idle -> 50% usage.
	write(t, filepath.Join(proc, "stat"), "cpu  140 20 40 900 0 0 0 0 0 0\n")
	second, err := c.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(second.CPU.UsagePercent-50.0) > 0.01 || math.Abs(second.CPU.UserPercent-40.0) > 0.01 || math.Abs(second.CPU.SystemPercent-10.0) > 0.01 || math.Abs(second.CPU.IdlePercent-50.0) > 0.01 {
		t.Fatalf("unexpected differential CPU percentages: %+v", second.CPU)
	}
}
