#!/bin/sh
set -eu

year=$1
day=$2
dir="$year/day$day"
reports="$dir/reports"

if [ ! -f "$dir/input.txt" ]; then
	echo "local input required: $dir/input.txt" >&2
	exit 1
fi

mkdir -p "$reports"
binary=$(mktemp "${TMPDIR:-/tmp}/aoc.XXXXXX")
output=$(mktemp "${TMPDIR:-/tmp}/aoc.out.XXXXXX")
raw=$(mktemp "${TMPDIR:-/tmp}/aoc.time.XXXXXX")
json="$reports/run-performance.json.tmp"

case "$year/day$day" in
	2026/day01) set -- -mode both "$dir/input.txt" ;;
	2026/day02) set -- -part both "$dir/input.txt" ;;
	2026/day03) set -- -part both "$dir/input.txt" ;;
	2026/day04) set -- -part both "$dir/input.txt" ;;
	*) set -- "$dir/input.txt" ;;
esac

cleanup() {
	rm -f "$binary" "$output" "$raw" "$json"
}
trap cleanup EXIT HUP INT TERM

go build -o "$binary" "./$dir"
case "$(uname -s)" in
	Darwin)
		LC_ALL=C /usr/bin/time -l env GOMAXPROCS=1 AOC_PERF_JSON="$json" \
			"$binary" "$@" > "$output" 2> "$raw"
		;;
	Linux)
		LC_ALL=C /usr/bin/time -v env GOMAXPROCS=1 AOC_PERF_JSON="$json" \
			"$binary" "$@" > "$output" 2> "$raw"
		;;
	*) echo "unsupported OS: $(uname -s)" >&2; exit 2 ;;
esac

mv "$json" "$reports/run-performance.json"
mv "$raw" "$reports/process-time.txt"
cat "$output"
