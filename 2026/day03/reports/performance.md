# Advent of Code 2026 — Day 03 performance

Measured: 2026-12-03T13:38:23Z

Environment: darwin/arm64, go1.27.4, GOMAXPROCS=1
Benchmark command: `GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -count=1 -benchtime=100ms -cpu=1 ./2026/day03`

## Runtime measurements

| Phase | Time | Allocated | Allocs | Heap allocated | Heap reserved | Runtime memory | GC cycles | GC pause |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Part 1 | 244.333µs | 2304 B | 1 | 121136 B | 8224768 B | 12077320 B | 0 | 0 ns |
| Part 2 | 9.111666ms | 81344 B | 12 | 223608 B | 8224768 B | 12077320 B | 0 | 0 ns |

## Benchmarks

| Name | Samples | ns/op | B/op | allocs/op | MB/s |
|---|---:|---:|---:|---:|---:|
| BenchmarkPart1 | 1 | 123335.00 | 2304.00 | 1.00 | 160.04 |
| BenchmarkPart2 | 1 | 551698.00 | 31040.00 | 10.00 | 9.01 |

## Process measurements

- Elapsed: 0.220000 s
- User CPU: 0.010000 s
- System CPU: 0.000000 s
- Peak RSS: 5439488 bytes
- Peak memory footprint: 3523064 bytes
- Page faults: 3
- Context switches: 152
- Instructions: 89097578
- CPU cycles: 44634981

Raw benchmark output: [`benchmark.txt`](benchmark.txt).
