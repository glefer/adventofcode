#!/bin/sh
set -eu

mode=$1

run_benchmarks() {
	package=$1
	output=$2
	kind=$3

	case "$kind" in
		quick) count=1; duration=100ms ;;
		reference) count=10; duration=1s ;;
		*) echo "unknown benchmark mode: $kind" >&2; exit 2 ;;
	esac

	mkdir -p "$(dirname "$output")"
	temporary="$output.tmp.$$"
	trap 'rm -f "$temporary"' EXIT HUP INT TERM

	printf "# Command: GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -count=%s -benchtime=%s -cpu=1 %s\n" \
		"$count" "$duration" "$package" > "$temporary"
	GOMAXPROCS=1 go test -run '^$' -bench . -benchmem \
		-count="$count" -benchtime="$duration" -cpu=1 "$package" >> "$temporary"
	mv "$temporary" "$output"
	trap - EXIT HUP INT TERM
	cat "$output"
}

run_day() {
	year=$1
	day=$2
	kind=$3
	validate_year "$year"
	day=$(normalize_day "$day")
	target="$year/day$day"
	[ -d "$target" ] || { echo "challenge not found: $target" >&2; exit 1; }
	run_benchmarks "./$target" "$target/reports/benchmark.txt" "$kind"
}

run_year() {
	year=$1
	validate_year "$year"
	[ -d "$year" ] || { echo "edition not found: $year" >&2; exit 1; }
	found=0
	for target in "$year"/day[0-9][0-9]; do
		[ -d "$target" ] || continue
		found=1
		run_benchmarks "./$target" "$target/reports/benchmark.txt" reference
	done
	[ "$found" -eq 1 ] || { echo "no challenges found in $year" >&2; exit 1; }
}

validate_year() {
	case "$1" in
		[0-9][0-9][0-9][0-9]) ;;
		*) echo "invalid year: $1" >&2; exit 2 ;;
	esac
}

normalize_day() {
	day=$1
	case "$day" in 0[1-9]) day=${day#0};; esac
	case "$day" in
		[1-9]|[12][0-9]|3[01]) printf '%02d' "$day" ;;
		*) echo "invalid day: $day" >&2; exit 2 ;;
	esac
}

case "$mode" in
	day)
		[ "$#" -eq 4 ] || { echo "usage: scripts/bench.sh day YEAR DAY quick|reference" >&2; exit 2; }
		run_day "$2" "$3" "$4"
		;;
	year)
		[ "$#" -eq 2 ] || { echo "usage: scripts/bench.sh year YEAR" >&2; exit 2; }
		run_year "$2"
		;;
	all)
		[ "$#" -eq 1 ] || { echo "usage: scripts/bench.sh all" >&2; exit 2; }
		found=0
		for year in [0-9][0-9][0-9][0-9]; do
			[ -d "$year" ] || continue
			found=1
			run_year "$year"
		done
		[ "$found" -eq 1 ] || { echo "no editions found" >&2; exit 1; }
		;;
	*) echo "usage: scripts/bench.sh day YEAR DAY quick|reference | year YEAR | all" >&2; exit 2 ;;
esac
