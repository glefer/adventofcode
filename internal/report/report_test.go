package report

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestWriteMarkdown(t *testing.T) {
	r := Report{Year: 2026, Day: 1, MeasuredAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Environment: Environment{OS: "darwin", Architecture: "arm64", GoVersion: "go1.27.4", GOMAXPROCS: 1}, BenchmarkCommand: "go test -bench"}
	var b bytes.Buffer
	if err := r.WriteMarkdown(&b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "Day 01 performance") || !strings.Contains(b.String(), "Benchmarks") || !strings.Contains(b.String(), "Benchmark command: `go test -bench`") {
		t.Fatal(b.String())
	}
}
func TestUpdateGeneratedSection(t *testing.T) {
	got, err := UpdateGeneratedSection("before\n<!-- generated:days:start -->\nold\n<!-- generated:days:end -->\nafter", "days", "new")
	if err != nil || !strings.Contains(got, "new") || !strings.Contains(got, "before") || !strings.Contains(got, "after") {
		t.Fatalf("got=%q err=%v", got, err)
	}
	if _, err := UpdateGeneratedSection("none", "days", "x"); err == nil {
		t.Fatal("expected error")
	}
}
