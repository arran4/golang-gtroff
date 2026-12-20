//go:build !js

package agentskill_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arran4/golang-gtroff/agentskill"
	"github.com/arran4/golang-gtroff/internal/cli"
)

func TestSkillsCLI(t *testing.T) {
	dir := t.TempDir()
	run := func(args []string, want int) []byte {
		t.Helper()
		var out, stderr bytes.Buffer
		code := cli.Run(args, cli.ProcessEnvironment(t.Context(), strings.NewReader(""), &out, &stderr, cli.BuildInfo{}))
		if code != want {
			t.Fatal(args, code, stderr.String(), out.String())
		}
		return out.Bytes()
	}
	b := run([]string{"skills", "list", "--format", "json"}, 0)
	var listed struct {
		SchemaVersion int
		Skills        []agentskill.Info
	}
	expected, e := agentskill.List()
	if e != nil {
		t.Fatal(e)
	}
	if e := json.Unmarshal(b, &listed); e != nil || listed.SchemaVersion != 1 || len(listed.Skills) != len(expected) {
		t.Fatal(e, string(b))
	}
	if !bytes.Contains(run([]string{"skills", "show", agentskill.Name}, 0), []byte("name: "+agentskill.Name)) {
		t.Fatal("missing entrypoint")
	}
	target := filepath.Join(dir, "chosen-parent")
	b = run([]string{"skills", "export", "--dir", target, "--format", "json", agentskill.Name}, 0)
	var receipt agentskill.Receipt
	if e := json.Unmarshal(b, &receipt); e != nil {
		t.Fatal(e)
	}
	bundle, e := agentskill.Lookup(agentskill.Name)
	if e != nil {
		t.Fatal(e)
	}
	for _, file := range bundle.Files() {
		actual, e := os.ReadFile(filepath.Join(target, agentskill.Name, filepath.FromSlash(file.Path)))
		if e != nil || !bytes.Equal(actual, file.Data) {
			t.Fatal(file.Path, e)
		}
	}
	custom := filepath.Join(target, agentskill.Name, "SKILL.md")
	if e := os.WriteFile(custom, []byte("local customization"), 0600); e != nil {
		t.Fatal(e)
	}
	run([]string{"skills", "export", "--dir", target, agentskill.Name}, 1)
	saved, e := os.ReadFile(custom)
	if e != nil || string(saved) != "local customization" {
		t.Fatal("overwrote local skill", e)
	}
	traversal := filepath.Join(dir, "must-not-exist")
	run([]string{"skills", "export", "--dir", traversal, "../escape"}, 2)
	if _, e := os.Stat(traversal); !os.IsNotExist(e) {
		t.Fatal("created traversal destination", e)
	}
	run([]string{"skills", "export", agentskill.Name}, 2)
	for _, leaf := range []string{"list", "show", "export"} {
		if !strings.Contains(string(run([]string{"skills", leaf, "--help"}, 0)), "gtroff skills "+leaf) {
			t.Fatal(leaf)
		}
	}
}
