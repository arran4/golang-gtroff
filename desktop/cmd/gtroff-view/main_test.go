package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/arran4/golang-gtroff/internal/testbinary"
)

func TestExecutableInfoDoesNotOpenDisplay(t *testing.T) {
	path := testbinary.Path(t, "desktop/gtroff-view")
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	for _, arg := range []string{"--help", "--version"} {
		cmd := exec.CommandContext(ctx, path, arg)
		cmd.Env = append(os.Environ(), "DISPLAY=")
		out, e := cmd.CombinedOutput()
		if e != nil || len(out) == 0 {
			t.Fatal(arg, e, string(out))
		}
	}
	if runtime.GOOS == "linux" {
		cmd := exec.CommandContext(ctx, path, "-")
		cmd.Env = append(os.Environ(), "DISPLAY=")
		cmd.Stdin = strings.NewReader(".SH NAME\ntext\n")
		var out bytes.Buffer
		cmd.Stderr = &out
		err := cmd.Run()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 3 || !strings.Contains(out.String(), "open Shiny window") {
			t.Fatal("missing display did not produce clear backend error", err, out.String())
		}
	}
}
