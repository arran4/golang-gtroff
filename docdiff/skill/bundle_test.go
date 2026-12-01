package skill_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arran4/golang-gtroff/docdiff/skill"
	"github.com/arran4/golang-gtroff/internal/cli"
	"github.com/arran4/golang-gtroff/manlib"
)

func TestDiffSkillBundleAndRecipes(t *testing.T) {
	bundle, err := skill.Load()
	if err != nil {
		t.Fatal(err)
	}
	license, err := os.ReadFile("../../agentskill/LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	bundledLicense, err := bundle.ReadFile("LICENSE")
	if err != nil || !bytes.Equal(license, bundledLicense) {
		t.Fatalf("LICENSE mismatch: %v", err)
	}
	caps := map[string]bool{}
	for _, item := range cli.GetInventory() {
		for _, c := range item.Capabilities {
			caps[c] = true
		}
	}
	for _, req := range bundle.Manifest().Contracts.Capabilities {
		if !caps[req] {
			t.Fatalf("unsupported capability %q", req)
		}
	}
	fsys := fstest.MapFS{
		"before.1": {Data: []byte(".TH TOOL 1\n.SH ENVIRONMENT\n.TP\n.B HOME\nOld.\n")},
		"after.1":  {Data: []byte(".TH TOOL 1\n.SH ENVIRONMENT\n.TP\n.B HOME\nNew.\n")},
	}
	run := func(wantExit int, args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		code := cli.Run(args, cli.Environment{
			Out:      &out,
			Err:      &stderr,
			OpenRoot: func(string) (manlib.Root, io.Closer, error) { return manlib.Root{FS: fsys}, nil, nil },
		})
		if code != wantExit {
			t.Fatalf("%v -> exit %d (want %d) stderr=%s", args, code, wantExit, stderr.String())
		}
		return out.String()
	}

	textOut := run(1, "diff", "before.1", "after.1")
	if !strings.Contains(textOut, "Changed definition: HOME") {
		t.Fatalf("unexpected text output:\n%s", textOut)
	}
	summaryOut := run(1, "diff", "--format", "summary", "before.1", "after.1")
	if !strings.Contains(summaryOut, "Summary (semantic):") {
		t.Fatalf("unexpected summary output:\n%s", summaryOut)
	}
	unifiedOut := run(1, "diff", "--view", "source", "--format", "unified", "before.1", "after.1")
	if !strings.Contains(unifiedOut, "--- before.1\n+++ after.1") {
		t.Fatalf("unexpected unified output:\n%s", unifiedOut)
	}
	jsonOut := run(1, "diff", "--format", "json", "before.1", "after.1")
	if !json.Valid([]byte(jsonOut)) {
		t.Fatalf("invalid json output")
	}
	_ = run(2, "diff", "--view", "semantic", "--format", "unified", "before.1", "after.1")
}
