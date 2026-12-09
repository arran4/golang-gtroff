// Package testbinary resolves externally prepared executables for process tests.
package testbinary

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Path returns a fixture executable; it never builds or searches PATH.
func Path(t testing.TB, name string) string {
	t.Helper()
	dir := os.Getenv("GTROFF_TEST_BIN_DIR")
	if dir == "" {
		if os.Getenv("GTROFF_REQUIRE_TEST_BINARIES") == "1" {
			t.Fatal("GTROFF_TEST_BIN_DIR is required")
		}
		t.Skip("process test requires a prebuilt executable; see docs/development.md")
	}
	if !filepath.IsAbs(dir) {
		t.Fatalf("GTROFF_TEST_BIN_DIR must be absolute: %q", dir)
	}
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(dir, name)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("required test executable %s: %v", path, err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("test executable is not a regular file: %s", path)
	}
	return path
}
