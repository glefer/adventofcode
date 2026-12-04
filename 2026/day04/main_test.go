package main

import (
	"strings"
	"testing"
)

func TestTotalInstructions(t *testing.T) {
	input := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

	got, err := totalInstructions(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != 16 {
		t.Fatalf("totalInstructions() = %d, want 16", got)
	}
}

func TestTotalInstructionsWindowsNewlines(t *testing.T) {
	got, err := totalInstructions("rgbrgb\r\n?rv\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if got != 5 {
		t.Fatalf("totalInstructions() = %d, want 5", got)
	}
}

func TestGiantBarcodeInstructions(t *testing.T) {
	input := `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`

	got, err := giantBarcodeInstructions(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != 16 {
		t.Fatalf("giantBarcodeInstructions() = %d, want 16", got)
	}
}

func TestMinimumInstructions(t *testing.T) {
	for _, tt := range []struct {
		barcode string
		want    int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
		{"r?b?", 3},
		{"r?o", 3},
	} {
		t.Run(tt.barcode, func(t *testing.T) {
			got, err := minimumInstructions(tt.barcode)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("minimumInstructions(%q) = %d, want %d", tt.barcode, got, tt.want)
			}
		})
	}
}

func TestMinimumInstructionsRejectsInvalidColor(t *testing.T) {
	if _, err := minimumInstructions("rxv"); err == nil {
		t.Fatal("minimumInstructions should reject an invalid color")
	}
}

func BenchmarkPart1(b *testing.B) {
	input := strings.Repeat("rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n", 1000)
	b.ReportAllocs()
	b.SetBytes(int64(len(input)))

	for b.Loop() {
		instructions, err := totalInstructions(input)
		if err != nil {
			b.Fatal(err)
		}
		benchmarkInstructionCount = instructions
	}
}

var benchmarkInstructionCount int

func BenchmarkPart2(b *testing.B) {
	barcodeDocument := `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`
	input := strings.Repeat(barcodeDocument+"\n", 1000)
	b.ReportAllocs()
	b.SetBytes(int64(len(input)))

	for b.Loop() {
		instructions, err := giantBarcodeInstructions(input)
		if err != nil {
			b.Fatal(err)
		}
		benchmarkInstructionCount = instructions
	}
}
