#!/bin/sh
set -eu

if [ "$#" -ne 2 ]; then
	echo "usage: just new YEAR DAY" >&2
	exit 2
fi

year=$1
day=$2

case "$year" in
	[0-9][0-9][0-9][0-9]) ;;
	*) echo "invalid year: $year" >&2; exit 2 ;;
esac

case "$day" in 0[1-9]) day=${day#0};; esac
case "$day" in
	[1-9]|[12][0-9]|3[01]) ;;
	*) echo "invalid day: $day" >&2; exit 2 ;;
esac

day=$(printf '%02d' "$day")
target="$year/day$day"
[ ! -e "$target" ] || { echo "challenge already exists: $target" >&2; exit 1; }

mkdir -p "$target"
sed "s/{{YEAR}}/$year/g;s/{{DAY}}/$day/g" templates/day/main.go.tmpl > "$target/main.go"
cp templates/day/main_test.go.tmpl "$target/main_test.go"

if [ ! -f "$year/README.md" ]; then
	cat > "$year/README.md" <<EOF
# Advent of Code $year

<!-- generated:days:start -->
<!-- generated:days:end -->
EOF
fi

echo "Created $target"
