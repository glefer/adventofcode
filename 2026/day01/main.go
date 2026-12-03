// Advent of Code 2026 - Day 1 - https://adventofcode.com/2026/day/1
// Usage: go run ./2026/day01 [-mode most|least|both] [input.txt]
package main

import (
	"bufio"
	"cmp"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strconv"

	"github.com/glefer/adventofcode/internal/input"
	"github.com/glefer/adventofcode/internal/performance"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
func run(args []string) error {
	mode, inputArgs, err := parseOptions(args)
	if err != nil {
		return err
	}
	source, err := input.Open(inputArgs, os.Stdin)
	if err != nil {
		return err
	}
	defer source.Close()
	enabled := performance.Enabled()
	var counts map[int]int
	var parseMetrics performance.Metrics
	parse := func() { counts, err = readOccurrences(source) }
	if enabled {
		parseMetrics = performance.Measure("Input parsing", 0, parse)
	} else {
		parse()
	}
	if err != nil {
		return err
	}
	modes := []string{mode}
	if mode == "both" {
		modes = []string{"most", "least"}
	}
	metrics := make([]performance.Metrics, 0, len(modes)+1)
	if enabled {
		metrics = append(metrics, parseMetrics)
		if err := parseMetrics.WriteText(os.Stdout, "ADVENT OF CODE 2026 — Day 01 — Input parsing", ""); err != nil {
			return err
		}
	}
	for _, selectedMode := range modes {
		part, selectIDs := 1, mostCommon
		if selectedMode == "least" {
			part, selectIDs = 2, leastCommon
		}
		var answer int
		solve := func() { answer = product(selectIDs(counts, 3)) }
		var solveMetrics performance.Metrics
		if enabled {
			solveMetrics = performance.Measure(fmt.Sprintf("Part %d", part), part, solve)
			metrics = append(metrics, solveMetrics)
		} else {
			solve()
		}
		if !enabled {
			fmt.Printf("Part %d: %d\n", part, answer)
			continue
		}
		title := fmt.Sprintf("ADVENT OF CODE 2026 — Day 01 — Part %d", part)
		if err := solveMetrics.WriteText(os.Stdout, title, fmt.Sprintf("Part %d result: %d", part, answer)); err != nil {
			return err
		}
	}
	if path := os.Getenv("AOC_PERF_JSON"); path != "" && enabled {
		f, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("create performance data: %w", err)
		}
		writeErr := performance.WriteJSON(f, metrics)
		closeErr := f.Close()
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
	flags := flag.NewFlagSet("day01", flag.ContinueOnError)
	mode := flags.String("mode", "most", "select most or least common IDs")
	if err := flags.Parse(args); err != nil {
		return "", nil, err
	}
	if *mode != "most" && *mode != "least" && *mode != "both" {
		return "", nil, fmt.Errorf("invalid mode %q: want most, least, or both", *mode)
	}
	return *mode, flags.Args(), nil
}

func readOccurrences(r io.Reader) (map[int]int, error) {
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanWords)
	counts := make(map[int]int)
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("invalid ID %q: %w", scanner.Text(), err)
		}
		counts[id]++
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}
func mostCommon(counts map[int]int, n int) []int {
	return selectCommon(counts, n, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
}

func leastCommon(counts map[int]int, n int) []int {
	return selectCommon(counts, n, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[a], counts[b]), cmp.Compare(a, b))
	})
}

func selectCommon(counts map[int]int, n int, compare func(int, int) int) []int {
	n = min(n, len(counts))
	if n <= 0 {
		return nil
	}
	top := make([]int, 0, n)
	for id := range counts {
		pos, _ := slices.BinarySearchFunc(top, id, compare)
		if pos >= n {
			continue
		}
		if len(top) < n {
			top = append(top, 0)
		}
		copy(top[pos+1:], top[pos:])
		top[pos] = id
	}
	return top
}
func product(values []int) int {
	result := 1
	for _, v := range values {
		result *= v
	}
	return result
}
