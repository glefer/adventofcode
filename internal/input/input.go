// Package input provides ownership-safe input opening for challenges.
package input

import (
	"fmt"
	"io"
	"os"
)

// Open uses stdin when no path is supplied or the path is "-". Closing its
// returned reader never closes stdin itself.
func Open(args []string, stdin io.Reader) (io.ReadCloser, error) {
	if len(args) > 1 {
		return nil, fmt.Errorf("expected at most one input path, got %d arguments", len(args))
	}
	if len(args) == 0 || args[0] == "-" {
		return io.NopCloser(stdin), nil
	}
	file, err := os.Open(args[0])
	if err != nil {
		return nil, fmt.Errorf("open input %q: %w", args[0], err)
	}
	return file, nil
}
