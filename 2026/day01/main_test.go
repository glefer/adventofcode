package main

import (
	"cmp"
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

func TestReadOccurrences(t *testing.T) {
	for _, tt := range []struct {
		name, input string
		want        map[int]int
		wantErr     bool
	}{
		{"empty", "", map[int]int{}, false},
		{"whitespace", " 1\t2\n1\r\n-3 0 ", map[int]int{1: 2, 2: 1, -3: 1, 0: 1}, false},
		{"long line", strings.Repeat("1 ", 40000), map[int]int{1: 40000}, false},
		{"invalid token", "1 nope 2", nil, true},
		{"overflow", "999999999999999999999999", nil, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readOccurrences(strings.NewReader(tt.input))
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr = %v", err, tt.wantErr)
			}
			if !maps.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMostCommon(t *testing.T) {
	for _, tt := range []struct {
		name   string
		counts map[int]int
		n      int
		want   []int
	}{
		{"frequency", map[int]int{1: 2, 2: 5, 3: 1, 4: 3}, 3, []int{2, 4, 1}},
		{"ties", map[int]int{8: 2, -1: 2, 0: 2, 3: 2}, 3, []int{-1, 0, 3}},
		{"too few", map[int]int{1: 1}, 3, []int{1}},
		{"empty", nil, 3, nil},
		{"zero", map[int]int{1: 1}, 0, nil},
		{"negative", map[int]int{1: 1}, -1, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := mostCommon(tt.counts, tt.n)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMostCommonAgainstFullSort(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := range 200 {
		counts := make(map[int]int)
		for j := 0; j < rng.Intn(100)+1; j++ {
			counts[rng.Intn(100)-50]++
		}
		n := rng.Intn(20)
		want := slices.Collect(maps.Keys(counts))
		slices.SortFunc(want, func(a, b int) int { return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b)) })
		want = want[:min(n, len(want))]
		if got := mostCommon(counts, n); !slices.Equal(got, want) {
			t.Fatalf("iteration %d: got %v, want %v", i, got, want)
		}
	}
}

func TestLeastCommon(t *testing.T) {
	for _, tt := range []struct {
		name   string
		counts map[int]int
		n      int
		want   []int
	}{
		{"frequency", map[int]int{45: 1, 78: 2, 55: 3, 10: 4, 99: 5}, 3, []int{45, 78, 55}},
		{"ties", map[int]int{8: 2, -1: 2, 0: 2, 3: 2}, 3, []int{-1, 0, 3}},
		{"too few", map[int]int{1: 1}, 3, []int{1}},
		{"empty", nil, 3, nil},
		{"zero", map[int]int{1: 1}, 0, nil},
		{"negative", map[int]int{1: 1}, -1, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := leastCommon(tt.counts, tt.n)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLeastCommonExampleProduct(t *testing.T) {
	counts := map[int]int{45: 1, 78: 2, 55: 3, 10: 4, 99: 5}
	if got := product(leastCommon(counts, 3)); got != 193050 {
		t.Fatalf("product = %d, want 193050", got)
	}
}

func TestParseOptions(t *testing.T) {
	for _, tt := range []struct {
		name    string
		args    []string
		mode    string
		path    string
		wantErr bool
	}{
		{"default", []string{"input.txt"}, "most", "input.txt", false},
		{"least common", []string{"-mode", "least", "input.txt"}, "least", "input.txt", false},
		{"both modes", []string{"-mode", "both", "input.txt"}, "both", "input.txt", false},
		{"invalid mode", []string{"-mode", "middle"}, "", "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mode, paths, err := parseOptions(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr = %v", err, tt.wantErr)
			}
			if err == nil && (mode != tt.mode || len(paths) != 1 || paths[0] != tt.path) {
				t.Fatalf("mode = %q, paths = %v", mode, paths)
			}
		})
	}
}

func TestProduct(t *testing.T) {
	for _, tt := range []struct {
		name   string
		values []int
		want   int
	}{
		{"empty", nil, 1}, {"positive", []int{2, 3, 4}, 24}, {"zero", []int{2, 0, 3}, 0}, {"negative", []int{-2, 3}, -6},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := product(tt.values); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

var benchmarkResult int
var benchmarkCounts map[int]int
var benchmarkIDs []int

func benchmarkInput(n, unique int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintln(&b, i%unique)
	}
	return b.String()
}

func BenchmarkReadOccurrences(b *testing.B) {
	input := benchmarkInput(100000, 1000)
	b.ReportAllocs()
	b.SetBytes(int64(len(input)))

	for b.Loop() {
		counts, err := readOccurrences(strings.NewReader(input))
		if err != nil {
			b.Fatal(err)
		}
		benchmarkCounts = counts
	}
}

func BenchmarkMostCommon(b *testing.B) {
	for _, size := range []int{100, 10000, 100000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			counts := make(map[int]int, size)
			for i := range size {
				counts[i] = i%100 + 1
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkIDs = mostCommon(counts, 3)
			}
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	input := benchmarkInput(100000, 1000)
	b.ReportAllocs()
	b.SetBytes(int64(len(input)))

	for b.Loop() {
		counts, err := readOccurrences(strings.NewReader(input))
		if err != nil {
			b.Fatal(err)
		}
		benchmarkResult = product(mostCommon(counts, 3))
	}
}

func BenchmarkPart2(b *testing.B) {
	input := benchmarkInput(100000, 1000)
	b.ReportAllocs()
	b.SetBytes(int64(len(input)))

	for b.Loop() {
		counts, err := readOccurrences(strings.NewReader(input))
		if err != nil {
			b.Fatal(err)
		}
		benchmarkResult = product(leastCommon(counts, 3))
	}
}
