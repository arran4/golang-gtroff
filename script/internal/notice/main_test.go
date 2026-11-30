package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractNotice(t *testing.T) {
	srcDir := t.TempDir()
	want := []byte("MIT License\n\nCopyright (c) 2019 Daniel Kang\n")
	if err := os.WriteFile(filepath.Join(srcDir, "LICENSE"), want, 0644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "TENGO-LICENSE.txt")
	err := extractNotice(dest, env{
		resolveModuleDir: func(module string) (string, error) {
			if module != "github.com/d5/tengo/v2" {
				t.Fatalf("unexpected module %q", module)
			}
			return srcDir, nil
		},
		readFile:  os.ReadFile,
		writeFile: os.WriteFile,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("mismatch got=%q err=%v", got, err)
	}
}
