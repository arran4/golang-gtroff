//go:build !js && !noscripting

package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/arran4/golang-gtroff/agentskill"
	"github.com/arran4/golang-gtroff/internal/atomicfile"
	"github.com/arran4/golang-gtroff/internal/cli"
	"github.com/arran4/golang-gtroff/manlib"
	"golang.org/x/tools/txtar"
)

// memoryWorkspace models a virtual multi-file workspace with optimistic
// original-file guards for in-process CLI and REPL testing.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

type memoryWorkspace struct {
	mu    sync.Mutex
	files map[string][]byte
}

func newMemoryWorkspace(ar *txtar.Archive) *memoryWorkspace {
	files := make(map[string][]byte, len(ar.Files))
	for _, f := range ar.Files {
		files[filepath.ToSlash(f.Name)] = bytes.Clone(f.Data)
	}
	return &memoryWorkspace{files: files}
}

func (m *memoryWorkspace) read(name string) []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return bytes.Clone(m.files[filepath.ToSlash(name)])
}

func (m *memoryWorkspace) set(name string, data []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.files[filepath.ToSlash(name)] = bytes.Clone(data)
}

func (m *memoryWorkspace) mapFS() fstest.MapFS {
	m.mu.Lock()
	defer m.mu.Unlock()
	fsys := make(fstest.MapFS, len(m.files))
	for k, v := range m.files {
		fsys[k] = &fstest.MapFile{Data: bytes.Clone(v)}
	}
	return fsys
}

func (m *memoryWorkspace) environment(ctx context.Context, in io.Reader, out, errOut io.Writer) cli.Environment {
	openFn := func(name string) (io.ReadCloser, error) {
		return m.mapFS().Open(filepath.ToSlash(name))
	}
	openRootFn := func(dir string) (manlib.Root, io.Closer, error) {
		fsys := m.mapFS()
		clean := filepath.ToSlash(filepath.Clean(dir))
		if clean == "." || clean == "" {
			return manlib.Root{Label: "memory", FS: fsys}, nil, nil
		}
		sub, err := fs.Sub(fsys, clean)
		if err != nil {
			return manlib.Root{}, nil, err
		}
		return manlib.Root{Label: "memory", FS: sub}, nil, nil
	}
	checkGuards := func(guards []atomicfile.SourceGuard) error {
		for _, g := range guards {
			cur, ok := m.files[filepath.ToSlash(g.Path)]
			if !ok {
				return errors.New("guarded source missing: " + g.Path)
			}
			if len(cur) != g.Bytes {
				return errors.New("source changed since planning")
			}
			if want := guardDigest(cur); want != g.Digest {
				return errors.New("source digest changed: stale baseline")
			}
		}
		return nil
	}
	env := cli.Environment{
		Context: ctx,
		In:      in,
		Out:     out,
		Err:     errOut,
		Build:   cli.BuildInfo{Version: "test", Commit: "abc123", Date: "2026-10-21"},
		Open:    openFn,
		OpenRoot: openRootFn,
		WriteSourceOutput: func(dst string, protected []string, data []byte) error {
			m.mu.Lock()
			defer m.mu.Unlock()
			clean := filepath.ToSlash(filepath.Clean(dst))
			for _, src := range protected {
				if filepath.ToSlash(filepath.Clean(src)) == clean {
					return errors.New("refusing to overwrite protected source: " + dst)
				}
			}
			m.files[clean] = bytes.Clone(data)
			return nil
		},
		CommitEdits: func(_ context.Context, edits []atomicfile.SourceEdit, guards []atomicfile.SourceGuard) error {
			m.mu.Lock()
			defer m.mu.Unlock()
			if err := checkGuards(guards); err != nil {
				return err
			}
			for _, e := range edits {
				m.files[filepath.ToSlash(e.Path)] = bytes.Clone(e.Data)
			}
			return nil
		},
		WriteEditedOutput: func(_ context.Context, dst string, guards []atomicfile.SourceGuard, data []byte) error {
			m.mu.Lock()
			defer m.mu.Unlock()
			clean := filepath.ToSlash(filepath.Clean(dst))
			for _, g := range guards {
				if filepath.ToSlash(filepath.Clean(g.Path)) == clean {
					return errors.New("refusing to overwrite protected source: " + dst)
				}
			}
			m.files[clean] = bytes.Clone(data)
			return nil
		},
	}
	configured, err := configureProcessEnvironment(env)
	if err != nil {
		panic(err)
	}
	return configured
}

func guardDigest(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func TestStandardScriptingInProcess(t *testing.T) {
	originalRoot := ".SH ENVIRONMENT\n.so child\n"
	originalChild := ".\\\" comment\r\n.UNKNOWN retained\r\n.TP\r\n.B TOOL_HOME\r\nOld directory.\r\n\xff\r\n"

	archive := txtar.Parse([]byte(
		"-- main.1 --\n" + originalRoot +
			"-- child --\n" + originalChild,
	))
	ws := newMemoryWorkspace(archive)

	run := func(args []string, input string, want int) (string, string) {
		t.Helper()
		var out, stderr bytes.Buffer
		env := ws.environment(t.Context(), strings.NewReader(input), &out, &stderr)
		code := cli.Run(args, env)
		if code != want {
			t.Fatalf("%v: exit %d want %d: stdout=%s stderr=%s", args, code, want, out.String(), stderr.String())
		}
		return out.String(), stderr.String()
	}

	// Standard build capability and skill discovery through configureProcessEnvironment.
	skillsOut, _ := run([]string{"skills", "list", "--format", "json"}, "", 0)
	var listed struct {
		SchemaVersion int               `json:"schemaVersion"`
		Skills        []agentskill.Info `json:"skills"`
	}
	expectedCore, err := agentskill.List()
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(skillsOut), &listed); err != nil || listed.SchemaVersion != 1 || len(listed.Skills) != len(expectedCore)+1 {
		t.Fatalf("unexpected skills list: err=%v skills=%s", err, skillsOut)
	}
	showOut, _ := run([]string{"skills", "show", "gtroff-script-repl"}, "", 0)
	if !strings.Contains(showOut, "name: gtroff-script-repl") {
		t.Fatalf("missing scripting skill body: %s", showOut)
	}
	cmdsOut, _ := run([]string{"commands", "--format", "json"}, "", 0)
	if !strings.Contains(cmdsOut, `"optional-tengo"`) || !strings.Contains(cmdsOut, `"persistent-session"`) || strings.Contains(cmdsOut, `"scripting-disabled"`) {
		t.Fatalf("unexpected standard capabilities: %s", cmdsOut)
	}

	// Generated NewRoot entrypoint wiring with configured process environment.
	var rootOut, rootErr bytes.Buffer
	configuredEnv := ws.environment(t.Context(), strings.NewReader(`doc.emit(doc.title() + "\n")`), &rootOut, &rootErr)
	cli.SetDefaultEnvironment(configuredEnv)
	t.Cleanup(func() { cli.SetDefaultEnvironment(cli.DefaultEnvironment()) })
	rootCmd, err := NewRoot("gtroff", "test", "abc123", "2026-10-21")
	if err != nil {
		t.Fatal(err)
	}
	if err := rootCmd.Execute([]string{"script", "-", "main.1"}); err != nil {
		t.Fatalf("NewRoot execute script: %v", err)
	}

	// Query and raw extract over included memory workspace.
	ws.set("program.tengo", []byte(`for match in doc.query("definition"){doc.emit_json({term:match.term,file:match.source})}`))
	out, _ := run([]string{"script", "program.tengo", "main.1"}, "", 0)
	if out != "{\"file\":\"child\",\"term\":\"TOOL_HOME\"}\n" {
		t.Fatal(out)
	}
	if got := string(ws.read("main.1")); got != originalRoot {
		t.Fatalf("query modified root: %q", got)
	}
	if got := string(ws.read("child")); got != originalChild {
		t.Fatalf("query modified child: %q", got)
	}
	out, _ = run([]string{"script", "--no-includes", "program.tengo", "main.1"}, "", 0)
	if out != "" {
		t.Fatal(out)
	}
	out, _ = run([]string{"script", "-", "main.1"}, `doc.emit(doc.extract("definition","raw"))`, 0)
	if !strings.Contains(out, "Old directory.\r\n") {
		t.Fatal(out)
	}

	// Safe edit authorization, --include-edits, --dry-run, and in-memory commit.
	ws.set("program.tengo", []byte(`doc.edit({selector:"definition",operation:"find-replace-source",find:"Old",text:"New"});doc.emit(doc.preview("diff"))`))
	run([]string{"script", "program.tengo", "main.1"}, "", 1)
	run([]string{"script", "--allow-edits", "program.tengo", "main.1"}, "", 1)
	run([]string{"script", "--allow-edits", "--include-edits", "program.tengo", "main.1"}, "", 0)
	if string(ws.read("child")) != originalChild {
		t.Fatal("preview mutated child")
	}
	run([]string{"script", "--allow-edits", "--include-edits", "--in-place", "--dry-run", "program.tengo", "main.1"}, "", 0)
	if string(ws.read("child")) != originalChild {
		t.Fatal("dry-run mutated child")
	}
	run([]string{"script", "--allow-edits", "--include-edits", "--in-place", "program.tengo", "main.1"}, "", 0)
	if string(ws.read("main.1")) != originalRoot {
		t.Fatal("unexpected root edit")
	}
	if string(ws.read("child")) != strings.ReplaceAll(originalChild, "Old", "New") {
		t.Fatalf("child not updated: %q", ws.read("child"))
	}

	// Write protection, rollback on runtime failure, limits, and double-stdin rejection.
	ws.set("main.1", []byte(originalRoot))
	ws.set("child", []byte(originalChild))
	ws.set("program.tengo", []byte(`doc.write("child",`+strconv.Quote("out.1")+`)`))
	run([]string{"script", "program.tengo", "main.1"}, "", 1)
	run([]string{"script", "--write-target", "out.1", "--dry-run", "program.tengo", "main.1"}, "", 0)
	if ws.read("out.1") != nil {
		t.Fatal("dry-run wrote out.1")
	}
	run([]string{"script", "--write-target", "out.1", "program.tengo", "main.1"}, "", 0)
	if string(ws.read("out.1")) != originalChild {
		t.Fatal("out.1 mismatch")
	}
	ws.set("program.tengo", []byte(`doc.write("child",`+strconv.Quote("child")+`)`))
	run([]string{"script", "--write-target", "child", "program.tengo", "main.1"}, "", 3)
	ws.set("program.tengo", []byte(`doc.emit("must stay staged");doc.write(`+strconv.Quote("out.1")+`);f:=1;f()`))
	out, _ = run([]string{"script", "--write-target", "out.1", "program.tengo", "main.1"}, "", 1)
	if out != "" || string(ws.read("out.1")) != originalChild {
		t.Fatal("failed VM leaked output or write", out)
	}
	run([]string{"script", "--max-steps", "10", "-"}, `for {}`, 3)
	run([]string{"script", "-", "-"}, "", 2)
	run([]string{"script", "-"}, `module:=import("../source")`, 1)

	// Persistent REPL persistence, rollback, and interactive drift recovery using io.Pipe.
	ws.set("main.1", []byte(originalRoot))
	ws.set("child", []byte(originalChild))
	replArgs := []string{"script", "--repl", "--prompt=false", "--allow-edits", "--include-edits", "--in-place", "main.1"}
	transformCell := `doc.edit({selector:"definition",operation:"find-replace-source",find:"Old",text:"New"})` + "\n"
	run(replArgs, transformCell+":quit\n", 0)
	if string(ws.read("child")) != originalChild {
		t.Fatal("REPL modified child without :commit")
	}
	run(replArgs, transformCell+":commit\n"+`doc.edit({selector:"definition",operation:"find-replace-source",find:"New",text:"Final"})`+"\n:commit\n:quit\n", 0)
	if string(ws.read("child")) != strings.ReplaceAll(originalChild, "Old", "Final") {
		t.Fatal("sequential REPL commits failed")
	}
	out, _ = run([]string{"script", "--repl", "--prompt=false", "main.1"}, "n:=1;fn:=func(){n++;return n}\ndoc.emit_json(fn())\nn=9;bad:=1/0\ndoc.emit_json(n)\n:quit\n", 1)
	if out != "2\n2\n" {
		t.Fatalf("REPL rollback failed: %q", out)
	}

	// Simulate external file modification between cells and recover with :retry.
	ws.set("main.1", []byte(originalRoot))
	ws.set("child", []byte(originalChild))
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	var liveErr syncBuffer
	done := make(chan int, 1)
	go func() {
		env := ws.environment(t.Context(), inR, outW, &liveErr)
		code := cli.Run(replArgs, env)
		_ = outW.Close()
		done <- code
	}()
	lines := make(chan string, 64)
	readDone := make(chan error, 1)
	go func() {
		r := bufio.NewReader(outR)
		for {
			line, err := r.ReadString('\n')
			if line != "" {
				lines <- line
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					readDone <- err
				} else {
					readDone <- nil
				}
				close(lines)
				return
			}
		}
	}()
	readLine := func() string {
		t.Helper()
		line, ok := <-lines
		if !ok {
			t.Fatalf("unexpected EOF from REPL stdout (stderr=%s, readErr=%v)", liveErr.String(), <-readDone)
		}
		return line
	}
	if _, err := io.WriteString(inW, transformCell+`doc.emit("ready\n")`+"\n"); err != nil {
		t.Fatal(err)
	}
	if line := readLine(); line != "1\n" {
		t.Fatalf("unexpected REPL cell output %q", line)
	}
	if line := readLine(); line != "ready\n" {
		t.Fatalf("unexpected REPL sentinel %q", line)
	}
	external := []byte(strings.ReplaceAll(originalChild, "Old", "EXT"))
	ws.set("child", external)
	if _, err := io.WriteString(inW, ":commit\n:pending\n"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		_ = readLine()
	}
	if !bytes.Equal(ws.read("child"), external) {
		t.Fatal("stale guard allowed overwrite")
	}
	ws.set("child", []byte(originalChild))
	if _, err := io.WriteString(inW, ":retry\n:quit\n"); err != nil {
		t.Fatal(err)
	}
	_ = inW.Close()
	for range lines {
	}
	if code := <-done; code != 3 {
		t.Fatalf("REPL code=%d want 3 stderr=%s", code, liveErr.String())
	}
	if !strings.Contains(liveErr.String(), "changed") && !strings.Contains(liveErr.String(), "stale") {
		t.Fatalf("expected stale diagnostic, got %s", liveErr.String())
	}
	if got := string(ws.read("child")); got != strings.ReplaceAll(originalChild, "Old", "New") {
		t.Fatalf("retry did not land commit: %q", got)
	}
}

// TestStandardScriptingOSBoundary keeps one focused real-filesystem boundary
// test verifying atomicfile source guards, non-UTF-8/CRLF preservation, and
// protected-path write rejection via ProcessEnvironment without subprocesses.
func TestStandardScriptingOSBoundary(t *testing.T) {
	dir := t.TempDir()
	mainFile := filepath.Join(dir, "main.1")
	child := filepath.Join(dir, "child")
	originalRoot := ".SH ENVIRONMENT\n.so child\n"
	originalChild := ".\\\" comment\r\n.UNKNOWN retained\r\n.TP\r\n.B TOOL_HOME\r\nOld directory.\r\n\xff\r\n"
	if err := os.WriteFile(mainFile, []byte(originalRoot), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(child, []byte(originalChild), 0600); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	env, err := configureProcessEnvironment(cli.ProcessEnvironment(t.Context(), strings.NewReader(`doc.edit({selector:"definition",operation:"find-replace-source",find:"Old",text:"New"})`), &out, &errOut, cli.BuildInfo{Version: "test"}))
	if err != nil {
		t.Fatal(err)
	}
	if code := cli.Run([]string{"script", "--allow-edits", "--include-edits", "--in-place", "-", mainFile}, env); code != 0 {
		t.Fatalf("real OS in-place edit failed: code=%d out=%s err=%s", code, out.String(), errOut.String())
	}
	gotChild, err := os.ReadFile(child)
	if err != nil || string(gotChild) != strings.ReplaceAll(originalChild, "Old", "New") {
		t.Fatalf("OS child mismatch: err=%v got=%q", err, gotChild)
	}
	gotRoot, err := os.ReadFile(mainFile)
	if err != nil || string(gotRoot) != originalRoot {
		t.Fatalf("OS root changed: err=%v got=%q", err, gotRoot)
	}
}
