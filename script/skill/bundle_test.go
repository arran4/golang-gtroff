package skill_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arran4/golang-gtroff/agentskill"
	"github.com/arran4/golang-gtroff/internal/cli"
	"github.com/arran4/golang-gtroff/manlib"
	"github.com/arran4/golang-gtroff/script"
	"github.com/arran4/golang-gtroff/script/skill"
	"github.com/arran4/golang-gtroff/scriptapi"
)

func environment(t *testing.T, fsys fstest.MapFS, out, stderr io.Writer) cli.Environment {
	t.Helper()
	e, err := skill.Configure(cli.Environment{
		Context: context.Background(), Out: out, Err: stderr,
		Open:     func(name string) (io.ReadCloser, error) { return fsys.Open(name) },
		OpenRoot: func(string) (manlib.Root, io.Closer, error) { return manlib.Root{FS: fsys}, nil, nil },
		Script:   script.Run,
		ScriptSession: func(ctx context.Context, r scriptapi.Request, o scriptapi.SessionOptions) (scriptapi.Session, error) {
			return script.NewSession(ctx, r, o)
		},
		ExportSkill: agentskill.Export,
	})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestBundleDiscoveryAndProtectedExport(t *testing.T) {
	b, err := skill.Load()
	if err != nil {
		t.Fatal(err)
	}
	again, _ := skill.Load()
	if b.Info() != again.Info() || b.Info().Version != "1.1.0" {
		t.Fatal("nondeterministic identity")
	}
	license, err := os.ReadFile("../../agentskill/LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	copyLicense, err := b.ReadFile("LICENSE")
	if err != nil || !bytes.Equal(license, copyLicense) {
		t.Fatal("license drift", err)
	}
	capabilities := map[string]bool{}
	for _, command := range cli.GetInventory() {
		for _, capability := range command.Capabilities {
			capabilities[capability] = true
		}
	}
	for _, required := range b.Manifest().Contracts.Capabilities {
		if !capabilities[required] {
			t.Fatal("missing capability", required)
		}
	}
	var out, stderr bytes.Buffer
	e := environment(t, nil, &out, &stderr)
	for _, args := range [][]string{{"skills", "list", "--format", "json"}, {"skills", "show", "--format", "json", skill.Name}} {
		out.Reset()
		if code := cli.Run(args, e); code != 0 || !json.Valid(out.Bytes()) || !strings.Contains(out.String(), skill.Name) {
			t.Fatal(args, code, out.String(), stderr.String())
		}
	}
	dir := t.TempDir()
	args := []string{"skills", "export", "--dir", dir, skill.Name}
	if code := cli.Run(args, e); code != 0 {
		t.Fatal(code, stderr.String())
	}
	for _, file := range b.Files() {
		data, err := os.ReadFile(filepath.Join(dir, skill.Name, file.Path))
		if err != nil || !bytes.Equal(data, file.Data) {
			t.Fatal(file.Path, err)
		}
	}
	if code := cli.Run(args, e); code != cli.ExitInvalid {
		t.Fatal("overwrote existing bundle", code)
	}
	out.Reset()
	if code := cli.Run([]string{"skills", "list", "--format", "json"}, cli.Environment{Out: &out, Err: &stderr}); code != 0 || strings.Contains(out.String(), skill.Name) {
		t.Fatal("core falsely advertises Tengo", code, out.String())
	}
	if _, err := skill.Configure(cli.Environment{}); err == nil {
		t.Fatal("accepted unavailable backends")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := agentskill.ExportBundle(ctx, b, filepath.Join(dir, "canceled")); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestPublishedSkillPrograms(t *testing.T) {
	b, _ := skill.Load()
	ref, _ := b.ReadFile("references/script-repl.md")
	var programs []string
	for _, part := range strings.Split(string(ref), "```tengo\n")[1:] {
		programs = append(programs, strings.SplitN(part, "```", 2)[0])
	}
	if len(programs) != 3 {
		t.Fatal("review added recipe examples", len(programs))
	}
	original := ".TH TOOL 1\n.SH ENVIRONMENT\n.TP\n.B TOOL_HOME\nOld path.\n.TP\n.B PATH\nSearch path.\n"
	fsys := fstest.MapFS{"page.1": {Data: []byte(original)}, "update.tengo": {Data: []byte(programs[0])}}
	var out, stderr bytes.Buffer
	e := environment(t, fsys, &out, &stderr)
	if code := cli.Run([]string{"script", "--allow-edits", "--in-place", "--dry-run", "update.tengo", "page.1"}, e); code != 0 || !strings.Contains(out.String(), "+\\&Directory for current tool data.") {
		t.Fatal(code, out.String(), stderr.String())
	}
	if string(fsys["page.1"].Data) != original {
		t.Fatal("dry run changed source")
	}
	out.Reset()
	e.In = strings.NewReader(programs[1] + ":diff\n:status\n:quit\n")
	if code := cli.Run([]string{"script", "--repl", "--prompt=false", "--allow-edits", "page.1"}, e); code != 0 || !strings.Contains(out.String(), "TOOL_HOME") || !strings.Contains(out.String(), "+\\&Directory for current tool data.") {
		t.Fatal(code, out.String(), stderr.String())
	}
	fsys["advanced.tengo"] = &fstest.MapFile{Data: []byte(programs[2] + "\ndoc.emit(doc.source())\n")}
	out.Reset()
	if code := cli.Run([]string{"script", "--allow-edits", "advanced.tengo", "page.1"}, e); code != 0 || strings.Count(out.String(), "Shared description.") != 2 {
		t.Fatal(code, out.String(), stderr.String())
	}
}
