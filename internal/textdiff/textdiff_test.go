package textdiff

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// applyUnified reads conventional line counts and newline markers independently
// of the differ. A patch advertised as applicable must reconstruct exact bytes.
func applyUnified(t *testing.T, before, patch []byte) []byte {
	t.Helper()
	lines := strings.SplitAfter(string(before), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	var out strings.Builder
	at := 0
	var previous byte
	for _, line := range strings.SplitAfter(string(patch), "\n")[2:] {
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "@@ ") {
			var a, ac, b, bc int
			if _, err := fmt.Sscanf(line, "@@ -%d,%d +%d,%d @@", &a, &ac, &b, &bc); err != nil {
				t.Fatal(err, line)
			}
			start := a - 1
			if ac == 0 {
				start = a
			}
			if start < at || start > len(lines) {
				t.Fatalf("bad patch position %d after %d", start, at)
			}
			for at < start {
				out.WriteString(lines[at])
				at++
			}
			continue
		}
		if line[0] == '\\' {
			if previous != '-' {
				s := out.String()
				out.Reset()
				out.WriteString(strings.TrimSuffix(s, "\n"))
			}
			continue
		}
		previous = line[0]
		if line[0] == ' ' || line[0] == '-' {
			if at >= len(lines) || strings.TrimSuffix(lines[at], "\n") != strings.TrimSuffix(line[1:], "\n") {
				t.Fatalf("patch context mismatch at %d: %q", at, line)
			}
			at++
		}
		if line[0] == ' ' || line[0] == '+' {
			out.WriteString(line[1:])
		}
	}
	for ; at < len(lines); at++ {
		out.WriteString(lines[at])
	}
	return []byte(out.String())
}

func TestUnifiedAppliesToExactSource(t *testing.T) {
	pairs := [][2]string{
		{"", "new\r\n"}, {"old", ""}, {"a\nb", "a\nb\n"},
		{"old\n" + strings.Repeat("context\n", 20) + "last", "new\n" + strings.Repeat("context\n", 20) + "last\n"},
		{"old\r\nunchanged\r\n", "new\r\nunchanged\r\n"},
	}
	rng := rand.New(rand.NewSource(1))
	makeText := func() string {
		var s strings.Builder
		for range rng.Intn(15) {
			s.WriteString([]string{"a", "b", "a", "\ttext", "µ"}[rng.Intn(5)])
			s.WriteString([]string{"\n", "\r\n"}[rng.Intn(2)])
		}
		return strings.TrimSuffix(s.String(), []string{"", "\n"}[rng.Intn(2)])
	}
	for range 1000 {
		pairs = append(pairs, [2]string{makeText(), makeText()})
	}
	for _, p := range pairs {
		patch, applicable, err := Unified(context.Background(), "a", "b", []byte(p[0]), []byte(p[1]), UnifiedOptions{})
		if err != nil || !applicable {
			t.Fatalf("diff: %v applicable=%v", err, applicable)
		}
		if bytes.Equal([]byte(p[0]), []byte(p[1])) {
			continue
		}
		if got := applyUnified(t, []byte(p[0]), patch); string(got) != p[1] {
			t.Fatalf("source patch failed:\nbefore=%q\nafter=%q\ngot=%q\n%s", p[0], p[1], got, patch)
		}
	}
}

func TestUnifiedLimitsCancellationAndLargeInput(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if out, _, err := Unified(ctx, "a", "b", nil, []byte("x"), UnifiedOptions{}); !errors.Is(err, context.Canceled) || len(out) != 0 {
		t.Fatalf("canceled: %q %v", out, err)
	}
	if out, _, err := Unified(context.Background(), "a", "b", nil, []byte("x"), UnifiedOptions{MaxBytes: 5}); !errors.Is(err, ErrLimit) || len(out) != 0 {
		t.Fatalf("output limit: %q %v", out, err)
	}
	before := strings.Repeat("context\n", 50000)
	after := "new\n" + before
	patch, _, err := Unified(context.Background(), "a", "b", []byte(before), []byte(after), UnifiedOptions{MaxWork: 1, MaxBytes: 1000})
	if err != nil || len(patch) > 1000 || string(applyUnified(t, []byte(before), patch)) != after {
		t.Fatalf("large bounded diff: %v", err)
	}
}

func TestUnifiedBasicCRLFAndNoFinalNewline(t *testing.T) {
	out, patchable, err := Unified(context.Background(), "before.1", "after.1",
		[]byte(".TH TOOL 1\n"),
		[]byte(".TH \"TOOL\" \"1\"\r\n"),
		UnifiedOptions{})
	if err != nil || !patchable {
		t.Fatalf("unexpected err=%v patchable=%v", err, patchable)
	}
	got := string(out)
	if !strings.Contains(got, "--- before.1\n+++ after.1\n@@ -1,1 +1,1 @@\n-.TH TOOL 1\n+.TH \"TOOL\" \"1\"\r\n") {
		t.Fatalf("unexpected unified output:\n%s", got)
	}

	out2, patchable2, err := Unified(context.Background(), "a.1", "b.1",
		[]byte("alpha\nbeta"),
		[]byte("alpha\nbeta\n"),
		UnifiedOptions{})
	if err != nil || !patchable2 {
		t.Fatalf("unexpected err=%v patchable=%v", err, patchable2)
	}
	if !strings.Contains(string(out2), "-beta\n\\ No newline at end of file\n+beta\n") {
		t.Fatalf("missing no-newline marker:\n%s", string(out2))
	}
}

func TestUnifiedUnsafeBytesAndReadableFormatting(t *testing.T) {
	out, patchable, err := Unified(context.Background(), "a.1", "b.1",
		[]byte(".SH X\r\n\xff old\r\n"),
		[]byte(".SH X\r\n\xff new\r\n"),
		UnifiedOptions{})
	if err != nil || patchable {
		t.Fatalf("expected patchable=false, got patchable=%v err=%v", patchable, err)
	}
	got := string(out)
	if !strings.Contains(got, "-\\xff old\\r\n+\\xff new\\r\n") {
		t.Fatalf("unexpected unsafe byte diff:\n%s", got)
	}
}

func TestLocalizedChange(t *testing.T) {
	before := "The configuration loader searches each configured directory in deterministic order before applying fallback defaults for optional plugins."
	after := "The configuration loader searches each configured directory in parallel order before applying fallback defaults for optional plugins."
	bSnip, aSnip, ok := LocalizedChange(before, after, 64)
	if !ok {
		t.Fatal("expected localized snippet")
	}
	if !strings.Contains(bSnip, "... each configured directory in deterministic order before applying fallback ...") {
		t.Fatalf("unexpected before snippet: %s", bSnip)
	}
	if !strings.Contains(aSnip, "... each configured directory in parallel order before applying fallback ...") {
		t.Fatalf("unexpected after snippet: %s", aSnip)
	}
}
