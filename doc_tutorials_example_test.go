package groff_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing/fstest"

	groff "github.com/arran4/golang-gtroff"
	"github.com/arran4/golang-gtroff/author"
	"github.com/arran4/golang-gtroff/edit"
	"github.com/arran4/golang-gtroff/extract"
	"github.com/arran4/golang-gtroff/man"
	"github.com/arran4/golang-gtroff/query"
	"github.com/arran4/golang-gtroff/source"
)

func ExampleParseAST_semanticComparison() {
	input := ".TH TOOL 1\n.SH NAME\ntool \\- inspect roff input\n.SH DESCRIPTION\nReads manual pages.\n"
	doc, err := groff.ParseDocument(strings.NewReader(input), groff.WithPackage("man"))
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}
	tree, err := groff.ParseAST(strings.NewReader(input), groff.WithPackage("man"))
	if err != nil {
		fmt.Println("ast error:", err)
		return
	}
	model, err := man.Build(tree, man.Options{Strict: true})
	if err != nil {
		fmt.Println("man error:", err)
		return
	}
	fmt.Printf("tokens=%d astRoot=%s title=%s\n", len(doc.Tokens), tree.Root().Kind(), model.Metadata.Title)
	// Output:
	// tokens=5 astRoot=document title=TOOL
}

func Example_extractEnvironmentVariables() {
	fsys := fstest.MapFS{
		"tool.1": {Data: []byte(".TH TOOL 1\n.SH ENVIRONMENT\n.TP\n.B TOOL_HOME\nDirectory for tool data.\n.TP\n.B TOOL_CACHE\nDirectory for cached output.\n")},
	}
	set, err := source.Load(context.Background(), fsys, "tool.1", source.Options{})
	if err != nil {
		fmt.Println("load error:", err)
		return
	}
	sel, err := query.ParseSelector(`section[name="ENVIRONMENT"] definition`)
	if err != nil {
		fmt.Println("selector error:", err)
		return
	}
	report, err := extract.Select(context.Background(), set, sel, extract.Options{})
	if err != nil {
		fmt.Println("extract error:", err)
		return
	}
	for _, rec := range report.Records {
		fmt.Printf("%s (%s:%d): %s\n", rec.Term, rec.Source.Name, rec.Span.Start.Line, strings.TrimSpace(rec.Description))
	}
	// Output:
	// TOOL_HOME (tool.1:3): Directory for tool data.
	// TOOL_CACHE (tool.1:6): Directory for cached output.
}

func Example_authorAndEditDocument() {
	page, err := author.NewManPage("DEMO", "1")
	if err != nil {
		fmt.Println("author error:", err)
		return
	}
	sec, err := page.AddSection("ENVIRONMENT")
	if err != nil {
		fmt.Println("section error:", err)
		return
	}
	if err := sec.AddDefinition("DEMO_DIR", "Working directory."); err != nil {
		fmt.Println("definition error:", err)
		return
	}
	var buf bytes.Buffer
	if err := page.WriteRoff(&buf); err != nil {
		fmt.Println("write error:", err)
		return
	}
	fsys := fstest.MapFS{"demo.1": {Data: buf.Bytes()}}
	set, err := source.Load(context.Background(), fsys, "demo.1", source.Options{})
	if err != nil {
		fmt.Println("load error:", err)
		return
	}
	working, err := edit.New(set, edit.Options{})
	if err != nil {
		fmt.Println("edit error:", err)
		return
	}
	sel, _ := query.ParseSelector(`definition[term="DEMO_DIR"]`)
	plan, err := working.Plan(context.Background(), edit.Command{
		Select:    sel,
		Operation: edit.ReplaceDescription,
		Text:      "Updated directory.",
		Rewrite:   true,
	})
	if err != nil {
		fmt.Println("plan error:", err)
		return
	}
	if err := working.Apply(plan); err != nil {
		fmt.Println("apply error:", err)
		return
	}
	var updated bytes.Buffer
	_ = working.WriteSource(context.Background(), &updated, "demo.1")
	fmt.Print(updated.String())
	// Output:
	// .TH "DEMO" "1" "" "" ""
	// .SH "\f[B]ENVIRONMENT\f[R]"
	// .PP
	// .TP ""
	// \&\f[B]DEMO_DIR\f[R]
	//
	// \&Updated directory.
}
