package script_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/arran4/golang-gtroff/script"
	"github.com/arran4/golang-gtroff/source"
)

func ExampleRun() {
	ctx := context.Background()
	set, err := source.Read(ctx, strings.NewReader(".SH ENVIRONMENT\n.TP\nTOOL_HOME\nDirectory.\n"), "tool.1", source.Options{})
	if err != nil {
		panic(err)
	}
	program := `for def in doc.definitions("ENVIRONMENT") { print(def.term + ": " + def.description()) }`
	result, err := script.Run(ctx, script.Request{Name: "extract.tengo", Code: []byte(program), Sources: set}, script.Options{})
	if err != nil {
		panic(err)
	}
	fmt.Print(string(result.Output))
	// Output: TOOL_HOME: Directory.
}

func ExampleRun_edit() {
	ctx := context.Background()
	set, err := source.Read(ctx, strings.NewReader(".SH ENVIRONMENT\n.TP\n.B TOOL_HOME\nOld directory.\n"), "tool.1", source.Options{})
	if err != nil {
		panic(err)
	}
	program := `
env := doc.section("ENVIRONMENT")
home := env.definition("TOOL_HOME")
home.set_description("Updated directory.")
print(home.description())
`
	result, err := script.Run(ctx, script.Request{Name: "edit.tengo", Sources: set, Code: []byte(program)}, script.Options{AllowEdits: true})
	if err != nil {
		panic(err)
	}
	fmt.Print(string(result.Output))
	fmt.Println("pending files:", len(result.Working.Changes()))
	fmt.Println("original retained:", strings.Contains(set.File(1).AST().Source(), "Old directory."))
	// Output:
	// Updated directory.
	// pending files: 1
	// original retained: true
}

func ExampleRun_create() {
	program := `
doc.create("new.1", "NEW", "1")
doc.add_section("NAME", "new - demonstration")
doc.add_section("ENVIRONMENT")
doc.add_definition("ENVIRONMENT", "TOOL_HOME", "Directory for tool data.")
doc.write("new.1")
`
	result, err := script.Run(context.Background(), script.Request{Code: []byte(program)}, script.Options{AllowEdits: true, AllowWriteRequests: true})
	if err != nil {
		panic(err)
	}
	// These are staged intents, not file writes. The application must authorize
	// the destination and enforce original-file guards at its storage boundary.
	fmt.Println("new:", result.Created, "requests:", len(result.Writes))
	fmt.Println(result.Writes[0].Destination)
	// Output:
	// new: true requests: 1
	// new.1
}

func ExampleNewSession() {
	ctx := context.Background()
	session, err := script.NewSession(ctx, script.Request{}, script.SessionOptions{})
	if err != nil {
		panic(err)
	}
	publish := func(_ context.Context, result *script.Result) error {
		_, err := fmt.Print(string(result.Output))
		return err
	}
	for _, code := range []string{`count := 0; next := func() { count++; return count }`, `doc.emit_json(next())`, `doc.emit_json(next())`} {
		if _, err := session.Eval(ctx, script.Cell{Code: []byte(code)}); err != nil {
			panic(err)
		}
		// A publication error leaves Pending available; retry Publish, not Eval.
		if err := session.Publish(ctx, publish); err != nil {
			panic(err)
		}
	}
	// Output:
	// 1
	// 2
}
