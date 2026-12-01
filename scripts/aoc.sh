#!/bin/sh
set -eu

action=${1:-}
year=${2:-}
day=${3:-}

case "$year" in
  [0-9][0-9][0-9][0-9]) ;;
  *) echo "invalid year: $year" >&2; exit 2 ;;
esac

if [ "$action" = test-year ]; then
  [ -d "$year" ] || { echo "edition not found: $year" >&2; exit 1; }
  exec go test "./$year/..."
fi

case "$day" in 0[1-9]) day=${day#0};; esac
case "$day" in
  [1-9]|[12][0-9]|3[01]) ;;
  *) echo "invalid day: $day" >&2; exit 2 ;;
esac

day=$(printf '%02d' "$day")
dir="$year/day$day"
[ -d "$dir" ] || { echo "challenge not found: $dir" >&2; exit 1; }

case "$action" in
  run)
    if [ -f "$dir/input.txt" ]; then exec go run "./$dir" "$dir/input.txt"; fi
    exec go run "./$dir"
    ;;
  build) exec go build -o "$dir/aoc" "./$dir" ;;
  test) exec go test "./$dir" ;;
  perf) exec scripts/perf.sh "$year" "$day" ;;
  profile) exec scripts/profile.sh "$year" "$day" all ;;
  profile-cpu)
    scripts/profile.sh "$year" "$day" cpu
    exec go tool pprof -http=:0 "$dir/reports/aoc.test" "$dir/reports/cpu.prof"
    ;;
  profile-memory)
    scripts/profile.sh "$year" "$day" memory
    exec go tool pprof -sample_index=inuse_space -http=:0 "$dir/reports/aoc.test" "$dir/reports/memory.prof"
    ;;
  coverage)
    mkdir -p "$dir/reports"
    exec go test -coverprofile="$dir/reports/coverage.out" "./$dir"
    ;;
  clean)
    rm -f "$dir/aoc" "$dir/reports/cpu.prof" "$dir/reports/memory.prof" "$dir/reports/aoc.test" "$dir/reports/coverage.out"
    ;;
  *) echo "unknown action: $action" >&2; exit 2 ;;
esac
