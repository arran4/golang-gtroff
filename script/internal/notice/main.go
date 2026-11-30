// Command notice extracts the pinned upstream Tengo LICENSE notice at packaging time.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type env struct {
	resolveModuleDir func(module string) (string, error)
	readFile         func(path string) ([]byte, error)
	writeFile        func(path string, data []byte, perm os.FileMode) error
}

func defaultEnv() env {
	return env{
		resolveModuleDir: func(module string) (string, error) {
			out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", module).Output()
			if err != nil {
				return "", fmt.Errorf("resolve %s: %w", module, err)
			}
			return strings.TrimSpace(string(out)), nil
		},
		readFile:  os.ReadFile,
		writeFile: os.WriteFile,
	}
}

func extractNotice(outPath string, e env) error {
	if outPath == "" {
		return errors.New("output path (-o) is required")
	}
	dir, err := e.resolveModuleDir("github.com/d5/tengo/v2")
	if err != nil {
		return err
	}
	if dir == "" {
		return errors.New("empty Tengo module directory; download module dependencies first")
	}
	data, err := e.readFile(filepath.Join(dir, "LICENSE"))
	if err != nil {
		return err
	}
	if !bytes.Contains(data, []byte("MIT License")) {
		return errors.New("upstream Tengo LICENSE missing expected MIT notice")
	}
	return e.writeFile(outPath, data, 0644)
}

func main() {
	var outPath string
	flag.StringVar(&outPath, "o", "", "output LICENSE notice path")
	flag.Parse()
	if err := extractNotice(outPath, defaultEnv()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
