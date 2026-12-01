set shell := ["sh", "-cu"]

default:
    @just --list

new year day:
    scripts/new-day.sh {{ quote(year) }} {{ quote(day) }}
run year day:
    scripts/aoc.sh run {{ quote(year) }} {{ quote(day) }}
build year day:
    scripts/aoc.sh build {{ quote(year) }} {{ quote(day) }}
test year day:
    scripts/aoc.sh test {{ quote(year) }} {{ quote(day) }}
test-year year:
    scripts/aoc.sh test-year {{ quote(year) }}
test-all:
    go test ./...
bench year day:
    scripts/bench.sh day {{ quote(year) }} {{ quote(day) }} reference
bench-quick year day:
    scripts/bench.sh day {{ quote(year) }} {{ quote(day) }} quick
bench-year year:
    scripts/bench.sh year {{ quote(year) }}
bench-all:
    scripts/bench.sh all
perf year day:
    scripts/aoc.sh perf {{ quote(year) }} {{ quote(day) }}
profile year day:
    scripts/aoc.sh profile {{ quote(year) }} {{ quote(day) }} all
profile-cpu year day:
    scripts/aoc.sh profile-cpu {{ quote(year) }} {{ quote(day) }}
profile-memory year day:
    scripts/aoc.sh profile-memory {{ quote(year) }} {{ quote(day) }}
coverage year day:
    scripts/aoc.sh coverage {{ quote(year) }} {{ quote(day) }}
compare before after:
    command -v benchstat >/dev/null 2>&1 || { echo 'Install benchstat: go install golang.org/x/perf/cmd/benchstat@latest' >&2; exit 1; }
    benchstat {{ quote(before) }} {{ quote(after) }}
report year day:
    GOMAXPROCS=1 go run ./scripts/report.go day {{ quote(year) }} {{ quote(day) }}
report-year year:
    GOMAXPROCS=1 go run ./scripts/report.go year {{ quote(year) }}
report-all:
    GOMAXPROCS=1 go run ./scripts/report.go all
fmt:
    find . -name '*.go' -type f -print0 | xargs -0 gofmt -w
lint:
    test -z "$(find . -name '*.go' -type f -print0 | xargs -0 gofmt -l)"
    go vet ./...
check:
    just fmt
    just lint
    go test ./...
    go test -race ./...
clean year day:
    scripts/aoc.sh clean {{ quote(year) }} {{ quote(day) }}
doctor:
    scripts/doctor.sh
