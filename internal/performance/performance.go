// Package performance captures per-phase runtime measurements.
package performance

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"
)

type Metrics struct {
	Phase           string `json:"phase"`
	Part            int    `json:"part,omitempty"`
	DurationNS      int64  `json:"duration_ns"`
	AllocatedBytes  uint64 `json:"allocated_bytes"`
	HeapAllocBytes  uint64 `json:"heap_alloc_bytes"`
	HeapSysBytes    uint64 `json:"heap_sys_bytes"`
	RuntimeSysBytes uint64 `json:"runtime_sys_bytes"`
	Allocations     uint64 `json:"allocations"`
	GCCycles        uint32 `json:"gc_cycles"`
	GCPauseNS       uint64 `json:"gc_pause_ns"`
}

func Enabled() bool { return os.Getenv("AOC_PERF") != "0" }

// Measure never forces a garbage collection and excludes formatting/reporting.
func Measure(phase string, part int, fn func()) Metrics {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	fn()
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	return Metrics{Phase: phase, Part: part, DurationNS: elapsed.Nanoseconds(), AllocatedBytes: after.TotalAlloc - before.TotalAlloc, HeapAllocBytes: after.HeapAlloc, HeapSysBytes: after.HeapSys, RuntimeSysBytes: after.Sys, Allocations: after.Mallocs - before.Mallocs, GCCycles: after.NumGC - before.NumGC, GCPauseNS: after.PauseTotalNs - before.PauseTotalNs}
}

func (m Metrics) WriteText(w io.Writer, title, result string) error {
	if _, err := fmt.Fprintln(w, title); err != nil {
		return err
	}
	if result != "" {
		if _, err := fmt.Fprintln(w, result); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w, "\n========== PERFORMANCE =========="); err != nil {
		return err
	}

	rows := []struct{ name, value string }{
		{"Execution time", time.Duration(m.DurationNS).String()},
		{"Allocated", formatBytes(m.AllocatedBytes)},
		{"Heap allocated", formatBytes(m.HeapAllocBytes)},
		{"Heap reserved", formatBytes(m.HeapSysBytes)},
		{"Runtime memory", formatBytes(m.RuntimeSysBytes)},
		{"Allocations", fmt.Sprint(m.Allocations)},
		{"GC cycles", fmt.Sprint(m.GCCycles)},
		{"GC pause", time.Duration(m.GCPauseNS).String()},
	}
	for _, r := range rows {
		if _, err := fmt.Fprintf(w, "%-20s: %s\n", r.name, r.value); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, "=================================")
	return err
}
func WriteJSON(w io.Writer, metrics []Metrics) error {
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(metrics)
}
func formatBytes(n uint64) string {
	const u = 1024
	if n < u {
		return fmt.Sprintf("%d B", n)
	}
	d, exp := uint64(u), 0
	for x := n / u; x >= u; x /= u {
		d *= u
		exp++
	}
	return fmt.Sprintf("%.2f %ciB", float64(n)/float64(d), "KMGTPE"[exp])
}
