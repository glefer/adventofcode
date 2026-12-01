#!/bin/sh
set -eu

year=$1
day=$2
kind=$3
dir="$year/day$day"
reports="$dir/reports"

mkdir -p "$reports"
case "$kind" in
	cpu)
		go test -o "$reports/aoc.test" -run '^$' -bench 'BenchmarkPart(1|2)' \
			-benchtime=3s -cpuprofile="$reports/cpu.prof" "./$dir"
		;;
	memory)
		go test -o "$reports/aoc.test" -run '^$' -bench 'BenchmarkPart(1|2)' \
			-benchtime=3s -memprofile="$reports/memory.prof" "./$dir"
		;;
	all)
		go test -o "$reports/aoc.test" -run '^$' -bench 'BenchmarkPart(1|2)' \
			-benchtime=3s -cpuprofile="$reports/cpu.prof" \
			-memprofile="$reports/memory.prof" "./$dir"
		;;
	*) echo "unknown profile: $kind" >&2; exit 2 ;;
esac
