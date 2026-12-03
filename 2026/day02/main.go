// Advent of Code 2026 - Day 2 - https://adventofcode.com/2026/day/2
// Usage: go run ./2026/day02 [-part 1|2|both] [input.txt]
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

const waypoints = "roygbv"

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	part, inputArgs, err := parseOptions(args)
	if err != nil {
		return err
	}
	source, err := input.Open(inputArgs, os.Stdin)
	if err != nil {
		return err
	}
	defer source.Close()

	program, err := io.ReadAll(source)
	if err != nil {
		return err
	}

	var metrics []performance.Metrics
	if part == "1" || part == "both" {
		if err := runPart(string(program), 1, totalDistance, &metrics); err != nil {
			return err
		}
	}
	if part == "2" || part == "both" {
		if err := runPart(string(program), 2, bestDistance, &metrics); err != nil {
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

func parseOptions(args []string) (string, []string, error) {
	flags := flag.NewFlagSet("day02", flag.ContinueOnError)
	part := flags.String("part", "1", "which part to run (1, 2, or both)")
	if err := flags.Parse(args); err != nil {
		return "", nil, err
	}
	if *part != "1" && *part != "2" && *part != "both" {
		return "", nil, fmt.Errorf("invalid part %q: want 1, 2, or both", *part)
	}
	return *part, flags.Args(), nil
}

func runPart(program string, number int, solve func(string) (int, error), reports *[]performance.Metrics) error {
	var distance int
	var solveErr error
	calculate := func() { distance, solveErr = solve(program) }
	part := fmt.Sprintf("Part %d", number)
	if performance.Enabled() {
		metrics := performance.Measure(part, number, calculate)
		if solveErr != nil {
			return solveErr
		}
		*reports = append(*reports, metrics)
		return metrics.WriteText(os.Stdout,
			fmt.Sprintf("ADVENT OF CODE 2026 — Day 02 — %s", part),
			fmt.Sprintf("%s result: %d", part, distance),
		)
	}

	calculate()
	if solveErr != nil {
		return solveErr
	}
	fmt.Printf("%s: %d\n", part, distance)
	return nil
}

func totalDistance(program string) (int, error) {
	position, total := 0, 0
	for i, color := range strings.TrimSpace(program) {
		target := strings.IndexRune(waypoints, color)
		if target < 0 {
			return 0, fmt.Errorf("invalid waypoint color %q at offset %d", color, i)
		}

		steps := travelDistance(position, target)
		total += steps
		position = target
	}
	return total, nil
}

func bestDistance(program string) (int, error) {
	var remaining [len(waypoints)]int
	for offset, color := range strings.TrimSpace(program) {
		index := strings.IndexRune(waypoints, color)
		if index < 0 {
			return 0, fmt.Errorf("invalid waypoint color %q at offset %d", color, offset)
		}
		remaining[index]++
	}

	position, total := 0, 0
	for instructions := len(strings.TrimSpace(program)); instructions > 0; instructions-- {
		bestColor, bestSteps := -1, 0
		for color, count := range remaining {
			if count == 0 {
				continue
			}
			steps := travelDistance(position, color)
			if steps > bestSteps {
				bestColor, bestSteps = color, steps
			}
		}
		remaining[bestColor]--
		position = bestColor
		total += bestSteps
	}
	return total, nil
}

func travelDistance(from, target int) int {
	distance := (target - from + len(waypoints)) % len(waypoints)
	if distance == 0 {
		return len(waypoints)
	}
	return distance
}
