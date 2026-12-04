# Advent of Code 2026 — Day 04 performance

Measured: 2026-12-04T15:00:55Z

Environment: darwin/arm64, go1.27.4, Apple M4, GOMAXPROCS=1
Benchmark command: `GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -count=1 -benchtime=100ms -cpu=1 ./2026/day04`

## Runtime measurements

| Phase | Time | Allocated | Allocs | Heap allocated | Heap reserved | Runtime memory | GC cycles | GC pause |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Part 1 | 386.25µs | 65536 B | 1 | 203056 B | 4030464 B | 7883016 B | 0 | 0 ns |
| Part 2 | 1.954666ms | 68128 B | 7 | 296408 B | 4030464 B | 7883016 B | 0 | 0 ns |

## Benchmarks

| Name | Samples | ns/op | B/op | allocs/op | MB/s |
|---|---:|---:|---:|---:|---:|
| BenchmarkPart1 | 1 | 400512.00 | 98304.00 | 1.00 | 114.85 |
| BenchmarkPart2 | 1 | 392429.00 | 227872.00 | 7.00 | 214.05 |

## Process measurements

- Elapsed: 3.100000 s
- User CPU: 0.000000 s
- System CPU: 0.000000 s
- Peak RSS: 5373952 bytes
- Peak memory footprint: 3457528 bytes
- Page faults: 6
- Context switches: 212
- Instructions: 68949205
- CPU cycles: 43878712

Raw benchmark output: [`benchmark.txt`](benchmark.txt).
