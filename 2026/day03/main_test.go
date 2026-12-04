package main

import (
	"strings"
	"testing"
)

var benchmarkSquareCount int

func TestCountSquares(t *testing.T) {
	for _, tt := range []struct {
		name string
		grid string
		want int
	}{
		{"single wide", `
#...#
.....
.....
.....
#...#`, 1},
		{"single offset", `
.#..#
.....
.....
.#..#`, 1},
		{"single adjacent", `
.....
.....
.##..
.##..`, 1},
		{"single irregular", `
#.###
.##.#
##.##
.#.#.
.##.#`, 1},
		{"two nested", `
#..#
.##.
.##.
#..#`, 2},
		{"two separated", `
#...#
.....
..#.#
.....
#.#.#`, 2},
		{"two overlapping", `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, 2},
		{"two irregular", `
.##..
.##.#
.....
#.##.
..##.`, 2},
		{"five", `
#.#.#
.....
#.#.#
.....
#.#.#`, 5},
		{"dense", `
#####
#####
#####
#####
#####`, 30},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := countSquares(tt.grid)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("countSquares() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCountSquaresRejectsInvalidMap(t *testing.T) {
	for _, grid := range []string{"##\n#", "#x#"} {
		if _, err := countSquares(grid); err == nil {
			t.Fatalf("countSquares(%q) should return an error", grid)
		}
	}
}

func TestCountSquaresAnyAngle(t *testing.T) {
	for _, tt := range []struct {
		name string
		grid string
		want int
	}{
		{"axis aligned", `
#...#
.....
.....
.....
#...#`, 1},
		{"tilted", `
.#...
....#
.....
#....
...#.`, 1},
		{"diamond", `
..#..
.....
#...#
.....
..#..`, 1},
		{"large diamond", `
....#..
.......
#......
.......
......#
.......
..#....`, 1},
		{"six lattice squares", `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
		{"six rotated squares", `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
		{"five from part one", `
#.###
.##.#
##.##
.#.#.
.##.#`, 5},
		{"dense", `
#######
#######
#######
#######
#######
#######
#######`, 196},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := countSquaresAnyAngle(tt.grid)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("countSquaresAnyAngle() = %d, want %d", got, tt.want)
			}
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	grid := benchmarkGrid(140, 140)
	b.ReportAllocs()
	b.SetBytes(int64(len(grid)))

	for b.Loop() {
		count, err := countSquares(grid)
		if err != nil {
			b.Fatal(err)
		}
		benchmarkSquareCount = count
	}
}

func BenchmarkPart2(b *testing.B) {
	grid := benchmarkGrid(70, 70)
	b.ReportAllocs()
	b.SetBytes(int64(len(grid)))

	for b.Loop() {
		count, err := countSquaresAnyAngle(grid)
		if err != nil {
			b.Fatal(err)
		}
		benchmarkSquareCount = count
	}
}

func benchmarkGrid(width, height int) string {
	var mapBuilder strings.Builder
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if (x*31+y*17+x*y)%5 == 0 {
				mapBuilder.WriteByte('#')
			} else {
				mapBuilder.WriteByte('.')
			}
		}
		if y < height-1 {
			mapBuilder.WriteByte('\n')
		}
	}
	return mapBuilder.String()
}
