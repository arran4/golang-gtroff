package textdiff

import (
	"context"
	"strings"
	"testing"
)

func TestUnifiedBasicCRLFAndNoFinalNewline(t *testing.T) {
	out, patchable, err := Unified(context.Background(), "before.1", "after.1",
		[]byte(".TH TOOL 1\n"),
		[]byte(".TH \"TOOL\" \"1\"\r\n"),
		UnifiedOptions{})
	if err != nil || !patchable {
		t.Fatalf("unexpected err=%v patchable=%v", err, patchable)
	}
	got := string(out)
	if !strings.Contains(got, "--- before.1\n+++ after.1\n@@ -1,1 +1,1 @@\n-.TH TOOL 1\n+.TH \"TOOL\" \"1\"\\r\n") {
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
