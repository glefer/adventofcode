package main

import (
	"strings"
	"testing"
)

var benchmarkDistance int

func TestParseOptions(t *testing.T) {
	for _, tt := range []struct {
		name    string
		args    []string
		part    string
		input   string
		wantErr bool
	}{
		{"default is part 1", []string{"input.txt"}, "1", "input.txt", false},
		{"part 1", []string{"-part", "1", "input.txt"}, "1", "input.txt", false},
		{"part 2", []string{"-part", "2", "input.txt"}, "2", "input.txt", false},
		{"both parts", []string{"-part", "both", "input.txt"}, "both", "input.txt", false},
		{"invalid part", []string{"-part", "3"}, "", "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			part, paths, err := parseOptions(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr = %v", err, tt.wantErr)
			}
			if err == nil && (part != tt.part || len(paths) != 1 || paths[0] != tt.input) {
				t.Fatalf("part = %q, paths = %v", part, paths)
			}
		})
	}
}

func TestTotalDistance(t *testing.T) {
	for _, tt := range []struct {
		program string
		want    int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	} {
		t.Run(tt.program, func(t *testing.T) {
			got, err := totalDistance(tt.program)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("totalDistance(%q) = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}

func TestTotalDistanceRejectsUnknownColor(t *testing.T) {
	if _, err := totalDistance("orx"); err == nil {
		t.Fatal("expected an error for an unknown waypoint color")
	}
}

func TestBestDistance(t *testing.T) {
	for _, tt := range []struct {
		program string
		want    int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	} {
		t.Run(tt.program, func(t *testing.T) {
			got, err := bestDistance(tt.program)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("bestDistance(%q) = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	program := strings.Repeat("roygbv", 100000)
	b.ReportAllocs()
	b.SetBytes(int64(len(program)))

	for b.Loop() {
		distance, err := totalDistance(program)
		if err != nil {
			b.Fatal(err)
		}
		benchmarkDistance = distance
	}
}

func BenchmarkPart2(b *testing.B) {
	program := strings.Repeat("roygbv", 100000)
	b.ReportAllocs()
	b.SetBytes(int64(len(program)))

	for b.Loop() {
		distance, err := bestDistance(program)
		if err != nil {
			b.Fatal(err)
		}
		benchmarkDistance = distance
	}
}
