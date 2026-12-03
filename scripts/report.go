package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/glefer/adventofcode/internal/performance"
	"github.com/glefer/adventofcode/internal/report"
)

var benchLine = regexp.MustCompile(`^(Benchmark\S+?)(?:-\d+)?\s+(\d+)\s+([0-9.]+)\s+ns/op(?:\s+([0-9.]+)\s+MB/s)?(?:\s+([0-9.]+)\s+B/op)?(?:\s+([0-9.]+)\s+allocs/op)?`)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(a []string) error {
	if len(a) < 1 {
		return fmt.Errorf("usage: report.go day YEAR DAY | year YEAR | all")
	}
	switch a[0] {
	case "day":
		if len(a) != 3 {
			return fmt.Errorf("usage: report.go day YEAR DAY")
		}
		y, e := strconv.Atoi(a[1])
		if e != nil || y < 2015 {
			return fmt.Errorf("invalid year")
		}
		d, e := strconv.Atoi(a[2])
		if e != nil || d < 1 || d > 31 {
			return fmt.Errorf("invalid day")
		}
		return writeDay(y, d)
	case "year":
		if len(a) != 2 {
			return fmt.Errorf("usage: report.go year YEAR")
		}
		y, e := strconv.Atoi(a[1])
		if e != nil || y < 2015 {
			return fmt.Errorf("invalid year")
		}
		return writeYear(y)
	case "all":
		es, e := os.ReadDir(".")
		if e != nil {
			return e
		}
		for _, x := range es {
			if x.IsDir() && len(x.Name()) == 4 {
				if y, e := strconv.Atoi(x.Name()); e == nil {
					if e = writeYear(y); e != nil {
						return e
					}
				}
			}
		}
		return updateRoot()
	default:
		return fmt.Errorf("unknown report mode %q", a[0])
	}
}
func writeDay(y, d int) error {
	dir := filepath.Join(strconv.Itoa(y), fmt.Sprintf("day%02d", d))
	rd := filepath.Join(dir, "reports")
	raw, e := os.ReadFile(filepath.Join(rd, "benchmark.txt"))
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	bs, e := parseBench(string(raw))
	if e != nil {
		return e
	}
	var ms []performance.Metrics
	if b, e := os.ReadFile(filepath.Join(rd, "run-performance.json")); e == nil {
		if e = json.Unmarshal(b, &ms); e != nil {
			return fmt.Errorf("parse runtime metrics: %w", e)
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	process, e := parseProcess(filepath.Join(rd, "process-time.txt"))
	if e != nil {
		return e
	}
	if len(bs) == 0 && len(ms) == 0 && process == nil {
		return fmt.Errorf("no measurements found in %s; run just bench or just perf first", dir)
	}
	gover, _ := exec.Command("go", "version").Output()
	commit, _ := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
	measuredAt, e := latestMeasurementTime(rd)
	if e != nil {
		return e
	}
	r := report.Report{SchemaVersion: 2, Year: y, Day: d, MeasuredAt: measuredAt, Commit: strings.TrimSpace(string(commit)), Environment: report.Environment{OS: runtime.GOOS, Architecture: runtime.GOARCH, GoVersion: goVersion(string(gover)), CPU: cpuName(), GOMAXPROCS: runtime.GOMAXPROCS(0)}, Runtime: ms, Benchmarks: bs, BenchmarkCommand: benchmarkCommand(string(raw)), Process: process}
	var j, m bytes.Buffer
	if e = r.WriteJSON(&j); e != nil {
		return e
	}
	if e = r.WriteMarkdown(&m); e != nil {
		return e
	}
	if e = atomic(filepath.Join(rd, "performance.json"), j.Bytes()); e != nil {
		return e
	}
	if e = atomic(filepath.Join(rd, "performance.md"), m.Bytes()); e != nil {
		return e
	}
	fmt.Println("Updated", rd)
	return nil
}

func latestMeasurementTime(dir string) (time.Time, error) {
	var latest time.Time
	for _, name := range []string{"benchmark.txt", "run-performance.json", "process-time.txt"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return time.Time{}, err
		}
		if info.ModTime().After(latest) {
			latest = info.ModTime()
		}
	}
	if latest.IsZero() {
		return time.Time{}, fmt.Errorf("no measurement files found in %s", dir)
	}
	return latest.UTC(), nil
}

func benchmarkCommand(data string) string {
	for _, line := range strings.Split(data, "\n") {
		if strings.HasPrefix(line, "# Command: ") {
			return strings.TrimPrefix(line, "# Command: ")
		}
	}
	return ""
}

func parseBench(data string) ([]report.Benchmark, error) {
	type sum struct {
		report.Benchmark
		ns, b, alloc, mb float64
	}
	order := []string{}
	groups := map[string]*sum{}
	s := bufio.NewScanner(strings.NewReader(data))
	for s.Scan() {
		m := benchLine.FindStringSubmatch(s.Text())
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		ns, _ := strconv.ParseFloat(m[3], 64)
		v := groups[m[1]]
		if v == nil {
			v = &sum{Benchmark: report.Benchmark{Name: m[1]}}
			groups[m[1]] = v
			order = append(order, m[1])
		}
		v.Samples++
		v.Iterations += n
		v.ns += ns
		if m[4] != "" {
			x, _ := strconv.ParseFloat(m[4], 64)
			v.mb += x
		}
		if m[5] != "" {
			x, _ := strconv.ParseFloat(m[5], 64)
			v.b += x
		}
		if m[6] != "" {
			x, _ := strconv.ParseFloat(m[6], 64)
			v.alloc += x
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	out := make([]report.Benchmark, 0, len(order))
	for _, name := range order {
		v := groups[name]
		k := float64(v.Samples)
		v.NSPerOp = v.ns / k
		v.BytesPerOp = v.b / k
		v.AllocsPerOp = v.alloc / k
		v.MBPerSecond = v.mb / k
		out = append(out, v.Benchmark)
	}
	return out, nil
}
func parseProcess(path string) (*report.Process, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	raw := string(data)
	p := &report.Process{Raw: raw}
	floatValue := func(pattern string, scale float64) *float64 {
		m := regexp.MustCompile(pattern).FindStringSubmatch(raw)
		if len(m) < 2 {
			return nil
		}
		v, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return nil
		}
		v *= scale
		return &v
	}
	uintValue := func(pattern string, scale uint64) *uint64 {
		m := regexp.MustCompile(pattern).FindStringSubmatch(raw)
		if len(m) < 2 {
			return nil
		}
		v, err := strconv.ParseUint(strings.ReplaceAll(m[1], ",", ""), 10, 64)
		if err != nil {
			return nil
		}
		v *= scale
		return &v
	}
	p.ElapsedSeconds = floatValue(`([0-9.]+)\s+real\b`, 1)
	if p.ElapsedSeconds == nil {
		if m := regexp.MustCompile(`(?m)^Elapsed .*: ([0-9:]+(?:\.[0-9]+)?)$`).FindStringSubmatch(raw); len(m) > 1 {
			if v, ok := parseClock(m[1]); ok {
				p.ElapsedSeconds = &v
			}
		}
	}
	p.UserSeconds = floatValue(`([0-9.]+)\s+user\b`, 1)
	if p.UserSeconds == nil {
		p.UserSeconds = floatValue(`(?m)^User time \(seconds\):\s*([0-9.]+)`, 1)
	}
	p.SystemSeconds = floatValue(`([0-9.]+)\s+sys\b`, 1)
	if p.SystemSeconds == nil {
		p.SystemSeconds = floatValue(`(?m)^System time \(seconds\):\s*([0-9.]+)`, 1)
	}
	p.PeakRSSBytes = uintValue(`(?mi)^\s*([0-9,]+)\s+maximum resident set size`, 1)
	if p.PeakRSSBytes == nil {
		p.PeakRSSBytes = uintValue(`(?mi)^Maximum resident set size \(kbytes\):\s*([0-9,]+)`, 1024)
	}
	p.PeakMemoryFootprintBytes = uintValue(`(?mi)^\s*([0-9,]+)\s+peak memory footprint`, 1)
	p.PageFaults = uintValue(`(?mi)^\s*([0-9,]+)\s+page faults`, 1)
	if p.PageFaults == nil {
		major := uintValue(`(?mi)^Major \(requiring I/O\) page faults:\s*([0-9,]+)`, 1)
		minor := uintValue(`(?mi)^Minor \(reclaiming a frame\) page faults:\s*([0-9,]+)`, 1)
		if major != nil || minor != nil {
			total := uint64(0)
			if major != nil {
				total += *major
			}
			if minor != nil {
				total += *minor
			}
			p.PageFaults = &total
		}
	}
	vol := uintValue(`(?mi)^\s*([0-9,]+)\s+voluntary context switches`, 1)
	invol := uintValue(`(?mi)^\s*([0-9,]+)\s+involuntary context switches`, 1)
	if vol == nil {
		vol = uintValue(`(?mi)^Voluntary context switches:\s*([0-9,]+)`, 1)
	}
	if invol == nil {
		invol = uintValue(`(?mi)^Involuntary context switches:\s*([0-9,]+)`, 1)
	}
	if vol != nil || invol != nil {
		total := uint64(0)
		if vol != nil {
			total += *vol
		}
		if invol != nil {
			total += *invol
		}
		p.ContextSwitches = &total
	}
	p.Instructions = uintValue(`(?mi)^\s*([0-9,]+)\s+instructions retired`, 1)
	p.CPUCycles = uintValue(`(?mi)^\s*([0-9,]+)\s+cycles(?: elapsed)?`, 1)
	return p, nil
}
func parseClock(s string) (float64, bool) {
	parts := strings.Split(s, ":")
	values := make([]float64, len(parts))
	for i, p := range parts {
		v, e := strconv.ParseFloat(p, 64)
		if e != nil {
			return 0, false
		}
		values[i] = v
	}
	var sec float64
	for _, v := range values {
		sec = sec*60 + v
	}
	return sec, true
}
func goVersion(s string) string {
	fields := strings.Fields(s)
	if len(fields) >= 3 {
		return fields[2]
	}
	return strings.TrimSpace(s)
}
func cpuName() string {
	if runtime.GOOS == "darwin" {
		if b, err := exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output(); err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "model name") {
				return strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
			}
		}
	}
	return ""
}

func writeYear(y int) error {
	dir := strconv.Itoa(y)
	p := filepath.Join(dir, "README.md")
	orig, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		orig = []byte(fmt.Sprintf("# Advent of Code %d\n\n<!-- generated:days:start -->\n<!-- generated:days:end -->\n", y))
	} else if err != nil {
		return err
	}
	stars := readStars(string(orig))

	es, e := os.ReadDir(dir)
	if e != nil {
		return e
	}
	var rows strings.Builder
	rows.WriteString("| Day | Part 1 | Part 2 | Time (P1 / P2) | Allocated (P1 / P2) | Allocs (P1 / P2) | Report |\n|---|---|---|---:|---:|---:|---|\n")
	for _, x := range es {
		if x.IsDir() && strings.HasPrefix(x.Name(), "day") {
			d, e := strconv.Atoi(strings.TrimPrefix(x.Name(), "day"))
			if e == nil {
				reportDir := filepath.Join(dir, x.Name(), "reports")
				if _, e = os.Stat(filepath.Join(reportDir, "benchmark.txt")); e == nil || fileExists(filepath.Join(reportDir, "run-performance.json")) {
					if e = writeDay(y, d); e != nil {
						return e
					}
				}
				metrics, e := readRuntimeMetrics(filepath.Join(reportDir, "performance.json"))
				if e != nil {
					return e
				}
				link := "—"
				if fileExists(filepath.Join(reportDir, "performance.md")) {
					link = fmt.Sprintf("[Performance](%s/reports/performance.md)", x.Name())
				}
				part1, part2 := stars[d][0], stars[d][1]
				if part1 == "" {
					part1 = "—"
				}
				if part2 == "" {
					part2 = "—"
				}
				fmt.Fprintf(&rows, "| %02d | %s | %s | %s | %s | %s | %s |\n",
					d, part1, part2,
					runtimeMetricPair(metrics, func(m performance.Metrics) string { return time.Duration(m.DurationNS).String() }),
					runtimeMetricPair(metrics, func(m performance.Metrics) string { return formatBytes(m.AllocatedBytes) }),
					runtimeMetricPair(metrics, func(m performance.Metrics) string { return strconv.FormatUint(m.Allocations, 10) }),
					link,
				)
			}
		}
	}
	updated, e := report.UpdateGeneratedSection(string(orig), "days", strings.TrimSpace(rows.String()))
	if e != nil {
		return e
	}
	return atomic(p, []byte(updated))
}

func readRuntimeMetrics(path string) (map[int]performance.Metrics, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return map[int]performance.Metrics{}, nil
	}
	if err != nil {
		return nil, err
	}
	var measured report.Report
	if err := json.Unmarshal(data, &measured); err != nil {
		return nil, fmt.Errorf("parse runtime report %s: %w", path, err)
	}
	byPart := make(map[int]performance.Metrics, len(measured.Runtime))
	for _, metric := range measured.Runtime {
		if metric.Part > 0 {
			byPart[metric.Part] = metric
		}
	}
	return byPart, nil
}

func runtimeMetricPair(metrics map[int]performance.Metrics, format func(performance.Metrics) string) string {
	values := [2]string{"—", "—"}
	for part := 1; part <= 2; part++ {
		if metric, ok := metrics[part]; ok {
			values[part-1] = format(metric)
		}
	}
	return values[0] + " / " + values[1]
}

func formatBytes(n uint64) string {
	units := []string{"B", "KiB", "MiB", "GiB"}
	value := float64(n)
	unit := 0
	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%d %s", n, units[unit])
	}
	return fmt.Sprintf("%.1f %s", value, units[unit])
}

func readStars(markdown string) map[int][2]string {
	stars := make(map[int][2]string)
	for _, line := range strings.Split(markdown, "\n") {
		columns := strings.Split(line, "|")
		if len(columns) < 5 {
			continue
		}
		day, err := strconv.Atoi(strings.TrimSpace(columns[1]))
		if err != nil {
			continue
		}
		stars[day] = [2]string{strings.TrimSpace(columns[2]), strings.TrimSpace(columns[3])}
	}
	return stars
}

func fileExists(path string) bool { _, e := os.Stat(path); return e == nil }
func updateRoot() error {
	orig, e := os.ReadFile("README.md")
	if e != nil {
		return e
	}
	es, e := os.ReadDir(".")
	if e != nil {
		return e
	}
	var rows strings.Builder
	for _, x := range es {
		if x.IsDir() && len(x.Name()) == 4 {
			if _, e := strconv.Atoi(x.Name()); e == nil {
				fmt.Fprintf(&rows, "- [%s](%s/README.md)\n", x.Name(), x.Name())
			}
		}
	}
	updated, e := report.UpdateGeneratedSection(string(orig), "editions", strings.TrimSpace(rows.String()))
	if e != nil {
		return e
	}
	return atomic("README.md", []byte(updated))
}
func atomic(p string, b []byte) error {
	tmp := p + ".tmp"
	if e := os.WriteFile(tmp, b, 0644); e != nil {
		return e
	}
	if e := os.Rename(tmp, p); e != nil {
		os.Remove(tmp)
		return e
	}
	return nil
}
