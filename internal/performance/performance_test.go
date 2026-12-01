package performance

import (
	"bytes"
	"strings"
	"testing"
)

func TestMeasureAndFormats(t *testing.T) {
	m := Measure("solve", 1, func() { _ = make([]byte, 1024) })
	if m.Phase != "solve" || m.Part != 1 || m.DurationNS < 0 {
		t.Fatalf("metrics=%+v", m)
	}
	var text bytes.Buffer
	if err := m.WriteText(&text, "ADVENT OF CODE 2026", "Result: 1"); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Execution time", "Heap reserved", "GC pause", "Result: 1"} {
		if !strings.Contains(text.String(), s) {
			t.Fatalf("missing %q", s)
		}
	}
	var data bytes.Buffer
	if err := WriteJSON(&data, []Metrics{m}); err != nil || !strings.Contains(data.String(), `"duration_ns"`) {
		t.Fatalf("json=%s err=%v", data.String(), err)
	}
}
