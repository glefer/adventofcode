# Advent of Code 2026 — Day 02 performance

Measured: 2026-12-03T13:03:58Z

Environment: darwin/arm64, go1.27.4, Apple M4, GOMAXPROCS=1
Benchmark command: `GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -count=10 -benchtime=1s -cpu=1 ./2026/day02`

## Runtime measurements

| Phase | Time | Allocated | Allocs | Heap allocated | Heap reserved | Runtime memory | GC cycles | GC pause |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Part 1 | 14.5µs | 0 B | 0 | 59696 B | 4030464 B | 7883016 B | 0 | 0 ns |
| Part 2 | 8.25µs | 0 B | 0 | 61352 B | 4030464 B | 7883016 B | 0 | 0 ns |

## Benchmarks

| Name | Samples | ns/op | B/op | allocs/op | MB/s |
|---|---:|---:|---:|---:|---:|
| BenchmarkPart1 | 10 | 1532194.60 | 0.00 | 0.00 | 391.62 |
| BenchmarkPart2 | 10 | 4560667.30 | 0.00 | 0.00 | 131.61 |

## Process measurements

- Elapsed: 0.220000 s
- User CPU: 0.000000 s
- System CPU: 0.000000 s
- Peak RSS: 4947968 bytes
- Peak memory footprint: 3064312 bytes
- Page faults: 1
- Context switches: 94
- Instructions: 40497944
- CPU cycles: 21522456

Raw benchmark output: [`benchmark.txt`](benchmark.txt).
