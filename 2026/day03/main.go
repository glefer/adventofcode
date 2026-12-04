// Advent of Code 2026 - Day 3 - https://adventofcode.com/2026/day/3
// Usage: go run ./2026/day03 [input.txt]
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/glefer/adventofcode/internal/input"
	"github.com/glefer/adventofcode/internal/performance"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("day03", flag.ContinueOnError)
	part := flags.String("part", "1", "which part to run (1, 2, or both)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *part != "1" && *part != "2" && *part != "both" {
		return fmt.Errorf("invalid part %q: want 1, 2, or both", *part)
	}
	source, err := input.Open(flags.Args(), os.Stdin)
	if err != nil {
		return err
	}
	defer source.Close()

	data, err := io.ReadAll(source)
	if err != nil {
		return err
	}

	var metrics []performance.Metrics
	if *part == "1" || *part == "both" {
		if err := runPart(string(data), 1, countSquares, &metrics); err != nil {
			return err
		}
	}
	if *part == "2" || *part == "both" {
		if err := runPart(string(data), 2, countSquaresAnyAngle, &metrics); err != nil {
			return err
		}
	}
	if path := os.Getenv("AOC_PERF_JSON"); path != "" && performance.Enabled() {
		file, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("create performance data: %w", err)
		}
		writeErr := performance.WriteJSON(file, metrics)
		closeErr := file.Close()
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func runPart(data string, number int, solve func(string) (int, error), reports *[]performance.Metrics) error {
	result := 0
	var solveErr error
	calculate := func() { result, solveErr = solve(data) }
	name := fmt.Sprintf("Part %d", number)
	if performance.Enabled() {
		measured := performance.Measure(name, number, calculate)
		if solveErr != nil {
			return solveErr
		}
		*reports = append(*reports, measured)
		return measured.WriteText(os.Stdout, fmt.Sprintf("ADVENT OF CODE 2026 — Day 03 — %s", name), fmt.Sprintf("%s result: %d", name, result))
	}
	calculate()
	if solveErr != nil {
		return solveErr
	}
	fmt.Printf("%s: %d\n", name, result)
	return nil
}

func countSquares(input string) (int, error) {
	rows, err := parseRows(input)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	width := len(rows[0])

	squares := 0
	for top := range rows {
		for left := 0; left < width; left++ {
			if rows[top][left] != '#' {
				continue
			}
			maxSide := min(len(rows)-top, width-left)
			for side := 1; side < maxSide; side++ {
				bottom, right := top+side, left+side
				if rows[top][right] == '#' && rows[bottom][left] == '#' && rows[bottom][right] == '#' {
					squares++
				}
			}
		}
	}
	return squares, nil
}

func countSquaresAnyAngle(input string) (int, error) {
	rows, err := parseRows(input)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	width := len(rows[0])
	trees := make([]forestPoint, 0)
	for y, row := range rows {
		for x := 0; x < width; x++ {
			if row[x] == '#' {
				trees = append(trees, forestPoint{x: x, y: y})
			}
		}
	}

	diagonals := 0
	for i, first := range trees {
		for _, second := range trees[i+1:] {
			dx, dy := second.x-first.x, second.y-first.y
			x1, y1 := first.x+second.x-dy, first.y+second.y+dx
			x2, y2 := first.x+second.x+dy, first.y+second.y-dx
			if x1%2 != 0 || y1%2 != 0 || x2%2 != 0 || y2%2 != 0 {
				continue
			}
			x1, y1, x2, y2 = x1/2, y1/2, x2/2, y2/2
			if inside(rows, width, x1, y1) && inside(rows, width, x2, y2) && rows[y1][x1] == '#' && rows[y2][x2] == '#' {
				diagonals++
			}
		}
	}
	return diagonals / 2, nil
}

type forestPoint struct {
	x, y int
}

func inside(rows []string, width, x, y int) bool {
	return x >= 0 && x < width && y >= 0 && y < len(rows)
}

func parseRows(input string) ([]string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, nil
	}

	rows := strings.Split(input, "\n")
	width := -1
	for y, row := range rows {
		row = strings.TrimSuffix(row, "\r")
		rows[y] = row
		if width < 0 {
			width = len(row)
		}
		if len(row) != width {
			return nil, fmt.Errorf("row %d has width %d; want %d", y+1, len(row), width)
		}
		for x := range row {
			if row[x] != '#' && row[x] != '.' {
				return nil, fmt.Errorf("invalid map character %q at row %d, column %d", row[x], y+1, x+1)
			}
		}
	}
	return rows, nil
}
