package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDocumentationGenerator(t *testing.T) {
	work := t.TempDir()
	t.Chdir(work)
	check := func(wantSuccess bool, args ...string) {
		t.Helper()
		err := run(args)
		if wantSuccess != (err == nil) {
			t.Fatalf("docgen %v: %v", args, err)
		}
	}
	check(false) // A check may not create the missing documentation tree.
	if entries, err := os.ReadDir(work); err != nil || len(entries) != 0 {
		t.Fatal("check created files", entries, err)
	}
	check(true, "--write")
	check(true)
	first := filepath.Join(work, "docs", "generated", "man", "gtroff.1")
	last := filepath.Join(work, "docs", "generated", "completions", "gtroff.ps1")
	if err := os.WriteFile(first, []byte("original first output"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(last); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(last, 0700); err != nil {
		t.Fatal(err)
	}
	check(false, "--write")
	data, err := os.ReadFile(first)
	if err != nil || string(data) != "original first output" {
		t.Fatalf("late destination failure partially regenerated docs: %q %v", data, err)
	}
}
