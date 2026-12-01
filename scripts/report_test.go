package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseBenchAggregatesSamples(t *testing.T) {
	got, err := parseBench("BenchmarkPart1-1 10 100 ns/op 5 MB/s 20 B/op 2 allocs/op\nBenchmarkPart1-1 20 300 ns/op 7 MB/s 40 B/op 4 allocs/op\n")
	if err != nil || len(got) != 1 || got[0].Samples != 2 || got[0].NSPerOp != 200 || got[0].BytesPerOp != 30 || got[0].AllocsPerOp != 3 || got[0].MBPerSecond != 6 {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}

func TestReadStars(t *testing.T) {
	got := readStars("| Day | Part 1 | Part 2 | Report |\n|---|---|---|---|\n| 01 | ⭐ | — | [Report](day01/reports/performance.md) |\n")
	if got[1] != [2]string{"⭐", "—"} {
		t.Fatalf("got %v", got)
	}
}

func TestParseProcessNormalizesLinuxRSS(t *testing.T) {
	p := filepath.Join(t.TempDir(), "time.txt")
	data := "User time (seconds): 0.01\nSystem time (seconds): 0.02\nElapsed (wall clock) time (h:mm:ss or m:ss): 0:00.03\nMaximum resident set size (kbytes): 12\nMinor (reclaiming a frame) page faults: 4\nVoluntary context switches: 2\n"
	if err := os.WriteFile(p, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := parseProcess(p)
	if err != nil || got.PeakRSSBytes == nil || *got.PeakRSSBytes != 12*1024 || got.PageFaults == nil || *got.PageFaults != 4 || got.ContextSwitches == nil || *got.ContextSwitches != 2 || got.ElapsedSeconds == nil || *got.ElapsedSeconds != 0.03 {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}

func TestParseProcessReadsMacMetrics(t *testing.T) {
	path := filepath.Join(t.TempDir(), "time.txt")
	data := "        0.22 real         0.03 user         0.01 sys\n             5488640  maximum resident set size\n                   1  page faults\n                   2  voluntary context switches\n                 124  involuntary context switches\n            41451466  instructions retired\n            27683902  cycles elapsed\n             3588624  peak memory footprint\n"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := parseProcess(path)
	if err != nil || got.ElapsedSeconds == nil || *got.ElapsedSeconds != .22 || got.UserSeconds == nil || *got.UserSeconds != .03 || got.SystemSeconds == nil || *got.SystemSeconds != .01 || got.PeakRSSBytes == nil || *got.PeakRSSBytes != 5488640 || got.PeakMemoryFootprintBytes == nil || *got.PeakMemoryFootprintBytes != 3588624 || got.PageFaults == nil || *got.PageFaults != 1 || got.ContextSwitches == nil || *got.ContextSwitches != 126 || got.Instructions == nil || *got.Instructions != 41451466 || got.CPUCycles == nil || *got.CPUCycles != 27683902 {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}
