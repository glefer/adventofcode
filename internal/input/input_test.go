package input

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpen(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		data    string
		wantErr bool
	}{
		{name: "stdin", data: "pipe"}, {name: "dash", args: []string{"-"}, data: "pipe"}, {name: "too many", args: []string{"a", "b"}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Open(tc.args, strings.NewReader(tc.data))
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v", err)
			}
			if err == nil {
				defer r.Close()
				got, _ := io.ReadAll(r)
				if string(got) != tc.data {
					t.Fatalf("got %q", got)
				}
			}
		})
	}
	t.Run("file", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "input")
		if err := os.WriteFile(p, []byte("file"), 0600); err != nil {
			t.Fatal(err)
		}
		r, err := Open([]string{p}, strings.NewReader(""))
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		got, _ := io.ReadAll(r)
		if string(got) != "file" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("contextual error", func(t *testing.T) {
		_, err := Open([]string{"missing"}, strings.NewReader(""))
		if err == nil || !strings.Contains(err.Error(), "missing") {
			t.Fatalf("err=%v", err)
		}
	})
}
