package main

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/arran4/golang-gtroff/cmd"
	"github.com/arran4/golang-gtroff/internal/cli"
)

func TestCLICompatibilityParity(t *testing.T) {
	var out1, err1 bytes.Buffer
	code1 := cli.Run([]string{"version"}, cli.Environment{
		Out: &out1, Err: &err1,
		Build: cli.BuildInfo{Version: "integration-test", Commit: "abc123", Date: "2026-10-21"},
	})
	var out2, err2 bytes.Buffer
	code2 := cli.Run([]string{"--version"}, cli.Environment{
		Out: &out2, Err: &err2,
		Build: cli.BuildInfo{Version: "integration-test", Commit: "abc123", Date: "2026-10-21"},
	})
	if code1 != 0 || code2 != 0 {
		t.Fatalf("cli.Run version non-zero: %d, %d", code1, code2)
	}
	if want := "gtroff integration-test (commit abc123, built 2026-10-21)\n"; out1.String() != want {
		t.Fatalf("injected version output: got %q, want %q", out1.String(), want)
	}
	if out1.String() != out2.String() {
		t.Fatalf("cli.Run version mismatch:\n%s\nvs\n%s", out1.String(), out2.String())
	}

	var hOut1, hErr1 bytes.Buffer
	hCode1 := cli.Run([]string{"help", "image", "generate"}, cli.Environment{Out: &hOut1, Err: &hErr1})
	var hOut2, hErr2 bytes.Buffer
	hCode2 := cli.Run([]string{"image", "generate", "--help"}, cli.Environment{Out: &hOut2, Err: &hErr2})
	if hCode1 != 0 || hCode2 != 0 {
		t.Fatalf("cli.Run help image generate non-zero: %d, %d", hCode1, hCode2)
	}
	if hOut1.String() != hOut2.String() {
		t.Fatalf("cli.Run help image generate mismatch:\n%s\nvs\n%s", hOut1.String(), hOut2.String())
	}
}

func TestRun_WrappedErrExitCode(t *testing.T) {
	// Verify that errors.As properly unwraps ErrExitCode through arbitrary error wrapping.
	inner := errors.New("underlying failure")
	wrapped := fmt.Errorf("outer context: %w", &cmd.ErrExitCode{Err: inner, Code: cli.ExitIO})

	var exitCode *cmd.ErrExitCode
	if !errors.As(wrapped, &exitCode) {
		t.Fatal("errors.As failed to locate ErrExitCode in wrapped error")
	}
	if exitCode.Code != cli.ExitIO {
		t.Fatalf("expected code %d, got %d", cli.ExitIO, exitCode.Code)
	}
	if exitCode.Err != inner {
		t.Fatalf("expected inner error %v, got %v", inner, exitCode.Err)
	}

	// Verify standard exit status mapping constants
	if cli.ExitOK != 0 || cli.ExitInvalid != 1 || cli.ExitUsage != 2 || cli.ExitIO != 3 {
		t.Fatalf("exit status constants diverged from contract: OK=%d, Invalid=%d, Usage=%d, IO=%d",
			cli.ExitOK, cli.ExitInvalid, cli.ExitUsage, cli.ExitIO)
	}
}
