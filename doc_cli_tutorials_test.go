package groff_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arran4/golang-gtroff/internal/atomicfile"
	"github.com/arran4/golang-gtroff/internal/cli"
	"github.com/arran4/golang-gtroff/manlib"
	"golang.org/x/tools/txtar"
)

func TestCLITutorialWorkflow(t *testing.T) {
	ar, err := txtar.ParseFile("testdata/tutorials/cli-workflow.txtar")
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{}
	want := map[string]string{}
	for _, f := range ar.Files {
		if strings.HasSuffix(f.Name, ".1") {
			files[f.Name] = &fstest.MapFile{Data: append([]byte(nil), f.Data...)}
		} else {
			want[f.Name] = string(f.Data)
		}
	}
	run := func(args ...string) (int, string, string) {
		t.Helper()
		var out, stderr bytes.Buffer
		code := cli.Run(args, cli.Environment{
			Out:      &out,
			Err:      &stderr,
			Open:     func(name string) (io.ReadCloser, error) { return fs.FS(files).Open(name) },
			OpenRoot: func(string) (manlib.Root, io.Closer, error) { return manlib.Root{FS: files}, nil, nil },
			WriteEditedOutput: func(_ context.Context, dst string, _ []atomicfile.SourceGuard, data []byte) error {
				files[dst] = &fstest.MapFile{Data: append([]byte(nil), data...)}
				return nil
			},
			WriteOutput: func(dst, _ string, data []byte) error {
				files[dst] = &fstest.MapFile{Data: append([]byte(nil), data...)}
				return nil
			},
		})
		return code, out.String(), stderr.String()
	}

	// 1. Validate & lint.
	if code, _, stderr := run("validate", "--strict", "app.1"); code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
	code, lintJSON, stderr := run("lint", "--required", "NAME,SYNOPSIS,DESCRIPTION,ENVIRONMENT", "--format", "json", "app.1")
	if code != 0 {
		t.Fatalf("lint failed: %d %s", code, stderr)
	}
	var lintReport struct {
		Complete bool  `json:"complete"`
		Findings []any `json:"findings"`
	}
	if err := json.Unmarshal([]byte(lintJSON), &lintReport); err != nil || !lintReport.Complete || len(lintReport.Findings) != 0 {
		t.Fatalf("unexpected lint report: %s err=%v", lintJSON, err)
	}

	// 2. Extract ENVIRONMENT variables as CSV.
	code, csvOut, stderr := run("extract", "--format", "csv", "--fields", "term,description,file,line", `section[name="ENVIRONMENT"] definition`, "app.1")
	if code != 0 || csvOut != want["expected.csv"] {
		t.Fatalf("csv mismatch code=%d stderr=%q got=%q want=%q", code, stderr, csvOut, want["expected.csv"])
	}

	// 3. Query option description.
	code, optOut, stderr := run("query", "--format", "text", `section[name="OPTIONS"] definition[term="--verbose"]`, "app.1")
	if code != 0 || !strings.Contains(optOut, strings.TrimSpace(want["expected.option.txt"])) {
		t.Fatalf("option query failed code=%d stderr=%q out=%q", code, stderr, optOut)
	}

	// 4. Dry-run preview, explicit -o write, and verify converted HTML.
	code, preview, stderr := run("edit", "--dry-run", "--select", `definition[term="MYAPP_CACHE"]`, "--operation", "replace-description", "--text", "Updated cache directory.", "app.1")
	if code != 0 || !strings.Contains(preview, "Updated cache directory") {
		t.Fatalf("preview failed code=%d stderr=%q out=%q", code, stderr, preview)
	}
	code, _, stderr = run("edit", "-o", "app.updated.1", "--select", `definition[term="MYAPP_CACHE"]`, "--operation", "replace-description", "--text", "Updated cache directory.", "app.1")
	if code != 0 {
		t.Fatalf("edit -o failed code=%d stderr=%q", code, stderr)
	}
	code, htmlOut, stderr := run("render", "--format", "html", "app.updated.1")
	if code != 0 || !strings.Contains(htmlOut, "Updated cache directory.") {
		t.Fatalf("render failed code=%d stderr=%q", code, stderr)
	}
}
