package script_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/arran4/golang-gtroff/edit"
	"github.com/arran4/golang-gtroff/script"
	"github.com/arran4/golang-gtroff/source"
)

func sampleDoc(t *testing.T, body string) *source.Set {
	t.Helper()
	set, err := source.Read(context.Background(), strings.NewReader(body), "tool.1", source.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func TestHumanAPICreateDirectAndRawRoff(t *testing.T) {
	code := `
doc.create("tool.1", "TOOL", "1")
doc.add_section("NAME", "tool - sample utility")
doc.add_section("DESCRIPTION")
doc.append_roff("DESCRIPTION", ` + "`\n.PP\nAdditional documentation.\n.B Important:\nThis feature requires configuration.\n`" + `)
doc.add_section("ENVIRONMENT")
doc.add_definition("ENVIRONMENT", "TOOL_HOME", "Directory for tool data.")
print("title=" + doc.title())
print("changes=" + string(doc.changes()))
doc.emit(doc.preview())
`
	res, err := script.Run(context.Background(), script.Request{Name: "create.tengo", Code: []byte(code)}, script.Options{AllowEdits: true})
	if err != nil {
		t.Fatal(err)
	}
	out := string(res.Output)
	if !strings.Contains(out, "title=TOOL\n") || !strings.Contains(out, "changes=1\n") {
		t.Fatalf("unexpected print output:\n%s", out)
	}
	if !strings.Contains(out, "+.B Important:\n") || !strings.Contains(out, "TOOL_HOME") {
		t.Fatalf("missing raw roff or definition in preview:\n%s", out)
	}
	raw, err := res.Working.Data("tool.1")
	if err != nil || !strings.Contains(string(raw), ".B Important:\nThis feature requires configuration.\n") {
		t.Fatalf("unexpected source:\n%s err=%v", raw, err)
	}
}

func TestElementHandlesLiveDescriptionAndBulkLoops(t *testing.T) {
	set := sampleDoc(t, ".TH TOOL 1\n.SH DESCRIPTION\nReads inputs.\n.SH ENVIRONMENT\n.TP\n.B TOOL_HOME\nOld directory.\n.TP\n.B TOOL_CACHE\nOld cache.\n")
	code := `
env := doc.section("ENVIRONMENT")
home := env.definition("TOOL_HOME")
home.set_description("Updated directory.")
print(home.description())

for d in doc.definitions("ENVIRONMENT") {
    if d.term == "TOOL_CACHE" {
        d.set_description("Updated cache.")
    }
}
print(doc.definition("ENVIRONMENT", "TOOL_CACHE").description())
doc.emit_json(home.data())
`
	res, err := script.Run(context.Background(), script.Request{Name: "handles.tengo", Sources: set, Code: []byte(code)}, script.Options{AllowEdits: true})
	if err != nil {
		t.Fatal(err)
	}
	out := string(res.Output)
	if !strings.Contains(out, "Updated directory.\nUpdated cache.\n") {
		t.Fatalf("unexpected handle output:\n%s", out)
	}
	if !strings.Contains(out, `"term":"TOOL_HOME"`) {
		t.Fatalf("missing json data:\n%s", out)
	}
}

func TestSelectionMissingAmbiguousAndStaleHandles(t *testing.T) {
	set := sampleDoc(t, ".TH TOOL 1\n.SH ENVIRONMENT\n.TP\n.B DUP\nFirst.\n.TP\n.B DUP\nSecond.\n")
	// Missing section / ambiguous definition return explicit ErrSelection.
	for _, code := range []string{
		`doc.section("NO_SUCH_SECTION")`,
		`doc.definition("DUP")`,
		`doc.select_one("definition")`,
	} {
		if _, err := script.Run(context.Background(), script.Request{Sources: set, Code: []byte(code)}, script.Options{}); !errors.Is(err, edit.ErrSelection) {
			t.Fatalf("%s: expected ErrSelection, got %v", code, err)
		}
	}

	// Generic paragraph handle becomes ErrStale after any mutation; ambiguous DUP becomes ErrStale after mutation.
	stalePara := `
p := doc.select("paragraph")[0]
doc.add_section("NOTES", "Added.")
p.remove()
`
	set2 := sampleDoc(t, ".TH TOOL 1\n.SH DESCRIPTION\nOne paragraph.\n")
	if _, err := script.Run(context.Background(), script.Request{Sources: set2, Code: []byte(stalePara)}, script.Options{AllowEdits: true}); !errors.Is(err, edit.ErrStale) {
		t.Fatalf("expected ErrStale for mutated paragraph handle, got %v", err)
	}

	staleDup := `
dups := doc.definitions("ENVIRONMENT")
doc.add_section("NOTES", "Added.")
dups[0].set_description("Nope.")
`
	if _, err := script.Run(context.Background(), script.Request{Sources: set, Code: []byte(staleDup)}, script.Options{AllowEdits: true}); !errors.Is(err, edit.ErrStale) {
		t.Fatalf("expected ErrStale for ambiguous definition after mutation, got %v", err)
	}
}

func TestMoveRemoveAndElementAppendRoff(t *testing.T) {
	set := sampleDoc(t, ".TH TOOL 1\n.SH DESCRIPTION\nBody.\n.SH ENVIRONMENT\n.TP\n.B FIRST\nOne.\n.TP\n.B SECOND\nTwo.\n")
	code := `
env := doc.section("ENVIRONMENT")
env.append_roff(` + "`\n.TP\n.B THIRD\nThree.\n`" + `)
second := env.definition("SECOND")
first := env.definition("FIRST")
second.move_before(first)
doc.definition("THIRD").remove()
for d in doc.definitions("ENVIRONMENT") {
    print(d.term)
}

`
	res, err := script.Run(context.Background(), script.Request{Sources: set, Code: []byte(code)}, script.Options{AllowEdits: true})
	if err != nil {
		t.Fatal(err)
	}
	if string(res.Output) != "SECOND\nFIRST\n" {
		t.Fatalf("unexpected order/output:\n%q", string(res.Output))
	}
}

func TestHandlesRejectReplacementTargets(t *testing.T) {
	set := sampleDoc(t, ".TH TOOL 1\n.SH ENVIRONMENT\n.TP\n.B DUP\nFirst.\n.TP\n.B DUP\nSecond.\n")
	for _, code := range []string{
		`old := doc.definitions()[0]; old.remove(); old.set_description("Wrong target.")`,
		`old := doc.definitions()[0]; old.remove(); doc.remove(old)`,
		`old := doc.definitions()[0]; doc.replace_roff("source", ".TH TOOL 1\n.SH ENVIRONMENT\n.TP\n.B DUP\nReplacement.\n"); old.set_description("Wrong target.")`,
	} {
		result, err := script.Run(context.Background(), script.Request{Sources: set, Code: []byte(code)}, script.Options{AllowEdits: true})
		if !errors.Is(err, edit.ErrStale) || result.Working != nil {
			t.Fatalf("replacement handle escaped: result=%+v err=%v", result, err)
		}
	}
}

func TestDirectOperationsRequireExplicitMultipleSelection(t *testing.T) {
	set := sampleDoc(t, ".SH ENVIRONMENT\n.TP\n.B DUP\nOne.\n.TP\n.B DUP\nTwo.\n")
	for _, code := range []string{
		`doc.set_description("DUP", "Unsafe.")`,
		`doc.set_description("MISSING", "Missing.")`,
		`doc.remove("definition")`,
		`doc.append_roff("MISSING", ".PP\nUnintended.\n")`,
		`doc.edit({selector:"definition",operation:"delete"})`,
		`doc.edit({selector:"definition[term=MISSING]",operation:"delete"})`,
		`doc.edit({selector:"definition",restrict:{all:true},operation:"find-replace-source",find:"ABSENT",text:"x"})`,
	} {
		r, err := script.Run(context.Background(), script.Request{Sources: set, Code: []byte(code)}, script.Options{AllowEdits: true})
		if !errors.Is(err, edit.ErrSelection) || r.Working != nil {
			t.Fatalf("implicit selection %s: %+v %v", code, r, err)
		}
	}
	r, err := script.Run(context.Background(), script.Request{Sources: set, Code: []byte(`doc.set_description("DUP", "Explicit.", {all:true})`)}, script.Options{AllowEdits: true, Edit: edit.Options{Strict: true}})
	if err != nil || strings.Count(r.Working.Sources().File(1).AST().Source(), "Explicit.") != 2 {
		t.Fatalf("explicit collection: %+v %v", r, err)
	}
}

func TestFilteredGenericHandleTargetsItsPhysicalSpan(t *testing.T) {
	set := sampleDoc(t, ".SH DESCRIPTION\n.PP\nFirst.\n.PP\nSecond.\n")
	for _, code := range []string{
		`doc.select_one("paragraph[text*=Second.]").remove()`,
		`doc.remove(doc.select_one("paragraph[text*=Second.]"))`,
	} {
		r, err := script.Run(context.Background(), script.Request{Sources: set, Code: []byte(code)}, script.Options{AllowEdits: true})
		if err != nil {
			t.Fatal(code, err)
		}
		after := r.Working.Sources().File(1).AST().Source()
		if !strings.Contains(after, "First.") || strings.Contains(after, "Second.") {
			t.Fatalf("filtered handle removed wrong paragraph: %s", after)
		}
	}
}

func TestSectionTraversalKeepsTheSelectedOccurrence(t *testing.T) {
	set := sampleDoc(t, ".SH ENVIRONMENT\n.TP\n.B FIRST\nOne.\n.SH ENVIRONMENT\n.TP\n.B SECOND\nTwo.\n")
	r, err := script.Run(context.Background(), script.Request{Sources: set, Code: []byte(`
sections := doc.sections()
print(len(sections[0].definitions()), sections[0].definition("FIRST").term)
print(len(sections[1].definitions()), sections[1].definition("SECOND").term)
`)}, script.Options{})
	if err != nil || string(r.Output) != "1 FIRST\n1 SECOND\n" {
		t.Fatalf("section traversal crossed occurrences: %q %v", r.Output, err)
	}
	r, err = script.Run(context.Background(), script.Request{Sources: set, Code: []byte(`doc.sections()[0].add_definition("NEW", "New.")`)}, script.Options{AllowEdits: true})
	if !errors.Is(err, edit.ErrSelection) || r.Working != nil {
		t.Fatalf("ambiguous parent accepted: %+v %v", r, err)
	}
}
