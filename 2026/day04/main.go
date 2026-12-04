// Advent of Code 2026 - Day 4 - https://adventofcode.com/2026/day/4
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
	flags := flag.NewFlagSet("day04", flag.ContinueOnError)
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
		if err := runPart(string(data), 1, totalInstructions, &metrics); err != nil {
			return err
		}
	}
	if *part == "2" || *part == "both" {
		if err := runPart(string(data), 2, giantBarcodeInstructions, &metrics); err != nil {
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
		metrics := performance.Measure(name, number, calculate)
		if solveErr != nil {
			return solveErr
		}
		*reports = append(*reports, metrics)
		return metrics.WriteText(os.Stdout, fmt.Sprintf("ADVENT OF CODE 2026 — Day 04 — %s", name), fmt.Sprintf("%s result: %d", name, result))
	}
	calculate()
	if solveErr != nil {
		return solveErr
	}
	fmt.Printf("%s: %d\n", name, result)
	return nil
}

func totalInstructions(input string) (int, error) {
	input = strings.TrimSuffix(input, "\n")
	if input == "" {
		return 0, nil
	}

	total := 0
	for line, barcode := range strings.Split(input, "\n") {
		barcode = strings.TrimSuffix(barcode, "\r")
		instructions, err := minimumInstructions(barcode)
		if err != nil {
			return 0, fmt.Errorf("barcode on line %d: %w", line+1, err)
		}
		total += instructions
	}
	return total, nil
}

func giantBarcodeInstructions(input string) (int, error) {
	barcode := strings.NewReplacer("\n", "", "\r", "").Replace(input)
	return minimumInstructions(barcode)
}

func minimumInstructions(barcode string) (int, error) {
	if barcode == "" {
		return 0, fmt.Errorf("barcode is empty")
	}
	for index := range barcode {
		switch barcode[index] {
		case 'r', 'o', 'y', 'g', 'b', 'v', '?':
		default:
			return 0, fmt.Errorf("invalid color %q at position %d", barcode[index], index+1)
		}
	}

	pattern := make([]byte, len(barcode))
	for length := 1; length <= len(barcode); length++ {
		clear(pattern[:length])
		valid := true
		for position := range barcode {
			color := barcode[position]
			if color == '?' {
				continue
			}
			slot := position % length
			if pattern[slot] != 0 && pattern[slot] != color {
				valid = false
				break
			}
			pattern[slot] = color
		}
		if valid {
			return length, nil
		}
	}
	return len(barcode), nil
}
