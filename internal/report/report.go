// Package report defines the versioned performance report format.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/glefer/adventofcode/internal/performance"
)

type Environment struct {
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	GoVersion    string `json:"go_version"`
	CPU          string `json:"cpu,omitempty"`
	GOMAXPROCS   int    `json:"gomaxprocs"`
}
type Benchmark struct {
	Name        string  `json:"name"`
	Samples     int     `json:"samples"`
	Iterations  int     `json:"iterations"`
	NSPerOp     float64 `json:"ns_per_op"`
	BytesPerOp  float64 `json:"bytes_per_op,omitempty"`
	AllocsPerOp float64 `json:"allocs_per_op,omitempty"`
	MBPerSecond float64 `json:"mb_per_second,omitempty"`
}
type Process struct {
	ElapsedSeconds           *float64 `json:"elapsed_seconds,omitempty"`
	UserSeconds              *float64 `json:"user_seconds,omitempty"`
	SystemSeconds            *float64 `json:"system_seconds,omitempty"`
	PeakRSSBytes             *uint64  `json:"peak_rss_bytes,omitempty"`
	PeakMemoryFootprintBytes *uint64  `json:"peak_memory_footprint_bytes,omitempty"`
	PageFaults               *uint64  `json:"page_faults,omitempty"`
	ContextSwitches          *uint64  `json:"context_switches,omitempty"`
	Instructions             *uint64  `json:"instructions,omitempty"`
	CPUCycles                *uint64  `json:"cpu_cycles,omitempty"`
	Raw                      string   `json:"raw,omitempty"`
}
type Report struct {
	SchemaVersion    int                   `json:"schema_version"`
	Year             int                   `json:"year"`
	Day              int                   `json:"day"`
	MeasuredAt       time.Time             `json:"measured_at"`
	Commit           string                `json:"commit,omitempty"`
	Environment      Environment           `json:"environment"`
	Runtime          []performance.Metrics `json:"runtime,omitempty"`
	Benchmarks       []Benchmark           `json:"benchmarks,omitempty"`
	BenchmarkCommand string                `json:"benchmark_command,omitempty"`
	Process          *Process              `json:"process,omitempty"`
}

func (r Report) WriteJSON(w io.Writer) error {
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(r)
}
func (r Report) WriteMarkdown(w io.Writer) error {
	write := func(format string, args ...any) error {
		_, err := fmt.Fprintf(w, format, args...)
		return err
	}

	if err := write("# Advent of Code %d — Day %02d performance\n\nMeasured: %s\n\nEnvironment: %s/%s, %s", r.Year, r.Day, r.MeasuredAt.Format(time.RFC3339), r.Environment.OS, r.Environment.Architecture, r.Environment.GoVersion); err != nil {
		return err
	}
	if r.Environment.CPU != "" {
		if err := write(", %s", r.Environment.CPU); err != nil {
			return err
		}
	}
	if err := write(", GOMAXPROCS=%d\n", r.Environment.GOMAXPROCS); err != nil {
		return err
	}
	if r.BenchmarkCommand != "" {
		if err := write("Benchmark command: `%s`\n\n", r.BenchmarkCommand); err != nil {
			return err
		}
	}

	if err := write("## Runtime measurements\n\n| Phase | Time | Allocated | Allocs | Heap allocated | Heap reserved | Runtime memory | GC cycles | GC pause |\n|---|---:|---:|---:|---:|---:|---:|---:|---:|\n"); err != nil {
		return err
	}
	for _, m := range r.Runtime {
		if err := write("| %s | %s | %d B | %d | %d B | %d B | %d B | %d | %d ns |\n", m.Phase, time.Duration(m.DurationNS), m.AllocatedBytes, m.Allocations, m.HeapAllocBytes, m.HeapSysBytes, m.RuntimeSysBytes, m.GCCycles, m.GCPauseNS); err != nil {
			return err
		}
	}
	if err := write("\n## Benchmarks\n\n| Name | Samples | ns/op | B/op | allocs/op | MB/s |\n|---|---:|---:|---:|---:|---:|\n"); err != nil {
		return err
	}
	for _, b := range r.Benchmarks {
		if err := write("| %s | %d | %.2f | %.2f | %.2f | %.2f |\n", b.Name, b.Samples, b.NSPerOp, b.BytesPerOp, b.AllocsPerOp, b.MBPerSecond); err != nil {
			return err
		}
	}
	if r.Process != nil {
		if err := write("\n## Process measurements\n\n"); err != nil {
			return err
		}
		if r.Process.ElapsedSeconds != nil {
			if err := write("- Elapsed: %.6f s\n", *r.Process.ElapsedSeconds); err != nil {
				return err
			}
		}
		if r.Process.UserSeconds != nil {
			if err := write("- User CPU: %.6f s\n", *r.Process.UserSeconds); err != nil {
				return err
			}
		}
		if r.Process.SystemSeconds != nil {
			if err := write("- System CPU: %.6f s\n", *r.Process.SystemSeconds); err != nil {
				return err
			}
		}
		if r.Process.PeakRSSBytes != nil {
			if err := write("- Peak RSS: %d bytes\n", *r.Process.PeakRSSBytes); err != nil {
				return err
			}
		}
		if r.Process.PeakMemoryFootprintBytes != nil {
			if err := write("- Peak memory footprint: %d bytes\n", *r.Process.PeakMemoryFootprintBytes); err != nil {
				return err
			}
		}
		if r.Process.PageFaults != nil {
			if err := write("- Page faults: %d\n", *r.Process.PageFaults); err != nil {
				return err
			}
		}
		if r.Process.ContextSwitches != nil {
			if err := write("- Context switches: %d\n", *r.Process.ContextSwitches); err != nil {
				return err
			}
		}
		if r.Process.Instructions != nil {
			if err := write("- Instructions: %d\n", *r.Process.Instructions); err != nil {
				return err
			}
		}
		if r.Process.CPUCycles != nil {
			if err := write("- CPU cycles: %d\n", *r.Process.CPUCycles); err != nil {
				return err
			}
		}
	}
	return write("\nRaw benchmark output: [`benchmark.txt`](benchmark.txt).\n")
}
func UpdateGeneratedSection(original, section, content string) (string, error) {
	start, end := "<!-- generated:"+section+":start -->", "<!-- generated:"+section+":end -->"
	a, b := strings.Index(original, start), strings.Index(original, end)
	if a < 0 || b < a {
		return "", fmt.Errorf("generated section %q markers missing or invalid", section)
	}
	return original[:a+len(start)] + "\n" + content + "\n" + original[b:], nil
}
