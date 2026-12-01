# Advent of Code 2026 — Day 01 performance

Measured: 2026-12-03T07:26:31Z

Environment: darwin/arm64, go1.27.4, Apple M4, GOMAXPROCS=1
Benchmark command: `GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -count=10 -benchtime=1s -cpu=1 ./2026/day01`

## Runtime measurements

| Phase | Time | Allocated | Allocs | Heap allocated | Heap reserved | Runtime memory | GC cycles | GC pause |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Input parsing | 185.042µs | 41608 B | 18 | 96496 B | 4030464 B | 7883016 B | 0 | 0 ns |
| Part 1 | 111.291µs | 24 B | 1 | 96520 B | 4030464 B | 7883016 B | 0 | 0 ns |

## Benchmarks

| Name | Samples | ns/op | B/op | allocs/op | MB/s |
|---|---:|---:|---:|---:|---:|
| BenchmarkReadOccurrences | 10 | 1739579.40 | 78584.00 | 24.00 | 223.94 |
| BenchmarkMostCommon/100 | 10 | 3011.30 | 24.00 | 1.00 | 0.00 |
| BenchmarkMostCommon/10000 | 10 | 281201.50 | 24.00 | 1.00 | 0.00 |
| BenchmarkMostCommon/100000 | 10 | 2851928.80 | 24.00 | 1.00 | 0.00 |
| BenchmarkPart1 | 10 | 1743639.90 | 78608.00 | 25.00 | 223.10 |
| BenchmarkPart2 | 10 | 1755090.00 | 78608.00 | 25.00 | 221.68 |

## Process measurements

- Elapsed: 0.300000 s
- User CPU: 0.000000 s
- System CPU: 0.000000 s
- Peak RSS: 5128192 bytes
- Peak memory footprint: 3211768 bytes
- Page faults: 1
- Context switches: 176
- Instructions: 42563475
- CPU cycles: 25547806

Raw benchmark output: [`benchmark.txt`](benchmark.txt).
