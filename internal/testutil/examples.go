package testutil

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ReadExample(t *testing.T, filename string) string {
	t.Helper()

	path := filepath.Join("..", "..", "..", "examples", filename)
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		t.Skipf("skipping: %s not found", path)
	}
	if err != nil {
		t.Fatalf("reading example %s: %v", path, err)
	}
	return strings.TrimRight(string(raw), "\r\n")
}
