//go:build !js && noscripting

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/arran4/golang-gtroff/agentskill"
	"github.com/arran4/golang-gtroff/internal/cli"
)

func TestNoScriptingConfigurationInProcess(t *testing.T) {
	run := func(args []string, input string, want int) (string, string) {
		t.Helper()
		var out, stderr bytes.Buffer
		env, err := configureProcessEnvironment(cli.ProcessEnvironment(t.Context(), strings.NewReader(input), &out, &stderr, cli.BuildInfo{Version: "test"}))
		if err != nil {
			t.Fatal(err)
		}
		code := cli.Run(args, env)
		if code != want {
			t.Fatalf("%v: exit %d want %d: stdout=%s stderr=%s", args, code, want, out.String(), stderr.String())
		}
		return out.String(), stderr.String()
	}

	expected, err := agentskill.List()
	if err != nil {
		t.Fatal(err)
	}
	skillsOut, _ := run([]string{"skills", "list", "--format", "json"}, "", 0)
	if strings.Contains(skillsOut, "gtroff-script-repl") {
		t.Fatalf("noscripting configuration advertised scripting skill: %s", skillsOut)
	}
	var listed struct {
		SchemaVersion int               `json:"schemaVersion"`
		Skills        []agentskill.Info `json:"skills"`
	}
	if err := json.Unmarshal([]byte(skillsOut), &listed); err != nil || listed.SchemaVersion != 1 || len(listed.Skills) != len(expected) {
		t.Fatalf("unexpected noscripting skills list: err=%v out=%s", err, skillsOut)
	}
	run([]string{"skills", "show", "gtroff-script-repl"}, "", 2)

	cmdsOut, _ := run([]string{"commands", "--format", "json"}, "", 0)
	var inv struct {
		Commands []struct {
			Name         string   `json:"name"`
			Capabilities []string `json:"capabilities"`
		} `json:"commands"`
	}
	if err := json.Unmarshal([]byte(cmdsOut), &inv); err != nil {
		t.Fatal(err)
	}
	for _, c := range inv.Commands {
		if c.Name == "script" {
			joined := strings.Join(c.Capabilities, ",")
			if strings.Contains(joined, "tengo") || !strings.Contains(joined, "scripting-disabled") {
				t.Fatalf("unexpected noscripting script capabilities: %v", c.Capabilities)
			}
		}
	}

	_, scriptErr := run([]string{"script", "-"}, `doc.emit("hi")`, 3)
	if !strings.Contains(scriptErr, "noscripting") {
		t.Fatalf("unexpected disabled script message: %s", scriptErr)
	}
	_, replErr := run([]string{"script", "--repl", "--prompt=false"}, ":quit\n", 3)
	if !strings.Contains(replErr, "noscripting") {
		t.Fatalf("unexpected disabled repl message: %s", replErr)
	}

	out, _ := run([]string{"validate", "--strict"}, ".TH TEST 1\n.SH NAME\ntest\n", 0)
	if !strings.Contains(out, "valid") {
		t.Fatalf("validate failed under noscripting: %s", out)
	}
}
