package agentskill_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arran4/golang-gtroff/agentskill"
	"github.com/arran4/golang-gtroff/internal/atomicfile"
	"github.com/arran4/golang-gtroff/internal/cli"
	"github.com/arran4/golang-gtroff/manlib"
	"github.com/arran4/golang-gtroff/query"
	"golang.org/x/tools/txtar"
)

func TestWorkflowMultiStepPipeline(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "workflows", "*.txtar"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("expected workflow txtar scenarios")
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			ar, err := txtar.ParseFile(path)
			if err != nil {
				t.Fatal(err)
			}
			files := map[string]*fstest.MapFile{}
			byName := map[string]string{}
			for _, f := range ar.Files {
				byName[f.Name] = strings.TrimSpace(string(f.Data))
				if strings.HasSuffix(f.Name, ".1") {
					files[f.Name] = &fstest.MapFile{Data: append([]byte(nil), f.Data...)}
				}
			}
			fsys := fstest.MapFS(files)
			run := func(args ...string) []byte {
				t.Helper()
				var out, stderr bytes.Buffer
				code := cli.Run(args, cli.Environment{
					Out:      &out,
					Err:      &stderr,
					Open:     func(name string) (io.ReadCloser, error) { return fs.FS(fsys).Open(name) },
					OpenRoot: func(string) (manlib.Root, io.Closer, error) { return manlib.Root{FS: fsys}, nil, nil },
					WriteEditedOutput: func(_ context.Context, dst string, _ []atomicfile.SourceGuard, data []byte) error {
						fsys[dst] = &fstest.MapFile{Data: append([]byte(nil), data...)}
						return nil
					},
				})
				if code != 0 || stderr.Len() != 0 {
					t.Fatalf("%v -> %d %s", args, code, stderr.String())
				}
				return out.Bytes()
			}
			// 1. Inspect capability inventory first.
			var inv cli.CommandsResult
			if err := json.Unmarshal(run("commands", "--format", "json"), &inv); err != nil || inv.SchemaVersion != 1 || len(inv.Commands) == 0 {
				t.Fatalf("commands inventory failed: %v", err)
			}
			// 2. Validate strict input.
			_ = run("validate", "--strict", "--format", "json", "input.1")
			// 3. Query definition before editing.
			var qr query.Result
			if err := json.Unmarshal(run("query", "--format", "json", `definition[term="`+byName["query.term"]+`"]`, "input.1"), &qr); err != nil || len(qr.Matches) != 1 {
				t.Fatalf("query failed: %v matches=%d", err, len(qr.Matches))
			}
			// 4. Preview edit, then write to explicit output file.
			preview := run("edit", "--dry-run", "--select", `definition[term="`+byName["query.term"]+`"]`, "--operation", "replace-description", "--text", byName["replace.text"], "input.1")
			if len(preview) == 0 {
				t.Fatal("expected non-empty dry-run preview")
			}
			_ = run("edit", "-o", "updated.1", "--select", `definition[term="`+byName["query.term"]+`"]`, "--operation", "replace-description", "--text", byName["replace.text"], "input.1")
			// 5. Lint and render updated output.
			_ = run("lint", "--required", "NAME,SYNOPSIS,DESCRIPTION,ENVIRONMENT", "--format", "json", "updated.1")
			htmlOut := run("render", "--format", "html", "updated.1")
			if !bytes.Contains(htmlOut, []byte(byName["want.html.substring"])) {
				t.Fatalf("rendered html missing expected text %q", byName["want.html.substring"])
			}
			// 6. Verify umbrella skill exists in registry.
			if _, err := agentskill.Lookup("gtroff-workflows"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
