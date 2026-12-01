# Go library tutorials

These walkthroughs show how to embed `github.com/arran4/golang-gtroff` as a Go library. Every example is backed by runnable Go code in [doc_tutorials_example_test.go](../doc_tutorials_example_test.go) and [TXTAR fixtures](../testdata/tutorials).

## 1. Raw tokens vs source-aware AST vs semantic man model

`gtroff` separates physical syntax from semantic interpretation:

| Layer | Entrypoint | Keeps exact source/diagnostics | Use when |
| --- | --- | --- | --- |
| Document tokens | `groff.ParseDocument` | Yes (`DocumentToken.RawLine`, byte `Span`) | Inspecting line-by-line tokens, custom handlers, or raw requests |
| Source AST | `groff.ParseAST` | Yes (`AST.Source()`, `NodeID`, `Span`) | Navigating sections/blocks/lines without macro execution |
| Semantic man model | `man.Build` | Retains `man.Origin` provenance | Reading grouped sections, paragraphs, and `.TP` definitions |

```go
input := ".TH TOOL 1\n.SH NAME\ntool \\- inspect roff input\n.SH DESCRIPTION\nReads manual pages.\n"
doc, err := groff.ParseDocument(strings.NewReader(input), groff.WithPackage("man"))
if err != nil {
	return err
}
tree, err := groff.ParseAST(strings.NewReader(input), groff.WithPackage("man"))
if err != nil {
	return err
}
model, err := man.Build(tree, man.Options{Strict: true})
if err != nil {
	return err
}
fmt.Printf("tokens=%d astRoot=%s title=%s\n", len(doc.Tokens), tree.Root().Kind(), model.Metadata.Title)
```

Output:

```text
tokens=5 astRoot=document title=TOOL
```

## 2. Extract `ENVIRONMENT` variables with source provenance

Use `source.Load` with an `io/fs.FS` (such as `os.DirFS` in production or `fstest.MapFS` in tests) to load a bounded document graph, then query and extract records with `query.ParseSelector` and `extract.Select`. Each `extract.Record` retains the definition term, description, physical file name, line/column span, and SHA-256 digest without running groff macros.

```go
fsys := fstest.MapFS{
	"tool.1": {Data: []byte(".TH TOOL 1\n.SH NAME\ntool \\- sample tool\n.so env.1\n")},
	"env.1":  {Data: []byte(".SH ENVIRONMENT\n.TP\n.B TOOL_HOME\nDirectory for tool data.\n.TP\n.B TOOL_CACHE\nDirectory for cached output.\n")},
}
set, err := source.Load(ctx, fsys, "tool.1", source.Options{})
if err != nil {
	return err
}
sel, err := query.ParseSelector(`section[name="ENVIRONMENT"] definition`)
if err != nil {
	return err
}
report, err := extract.Select(ctx, set, sel, extract.Options{})
if err != nil {
	return err
}
for _, rec := range report.Records {
	fmt.Printf("%s|%s:%d|%s\n", rec.Term, rec.Source.Name, rec.Span.Start.Line, strings.TrimSpace(rec.Description))
}
```

Output:

```text
TOOL_HOME|env.1:2|Directory for tool data.
TOOL_CACHE|env.1:5|Directory for cached output.
```

Notes and limits:

- Inspect `report.Complete`, `report.QueryComplete`, and `set.Diagnostics()` before treating an empty `Records` slice as proof that no variables exist.
- For an external indexer or catalogue tool, map `rec.Term`, `rec.Description`, `rec.Source.Name`, `rec.Span.Start.Line`, and `rec.Source.Digest` directly into your own schema without leaking `gtroff` internal node IDs across snapshots.

## 3. Handle malformed input, missing includes, and custom macros

By default (`Strict: false`), `source.Load` retains diagnostics on `set.Diagnostics()` instead of failing immediately on unknown requests or missing `.so` includes. Pass `source.Options{Strict: true}` to fail with `source.ErrStrict`:

```go
if _, err := source.Load(ctx, fsys, "broken.1", source.Options{Strict: true}); errors.Is(err, source.ErrStrict) {
	// Strict mode refused unknown macros or unresolved includes.
}
```

To parse domain-specific macros without warnings, register a `groff.CustomHandler`:

```go
type unknownMacroHandler struct{}

func (unknownMacroHandler) CanHandle(cmd, _ string) bool { return cmd == ".UNKNOWN_MACRO" }
func (unknownMacroHandler) Parse(_, args, _ string) (groff.Token, error) {
	return groff.TokenText(args), nil
}

reg := groff.NewRegistry()
reg.RegisterCustom(unknownMacroHandler{})
doc, err := groff.ParseDocument(strings.NewReader(".UNKNOWN_MACRO hello\n"), groff.WithRegistry(reg), groff.WithStrict(true))
```

For multi-line custom environments, use `BlockHandler` via `groff.WithBlockHandler`; see [Block capture](blocks.md).

## 4. Author a manual page and apply source-preserving edits

Use `author.NewManPage` when generating a new canonical page from scratch, and use `edit.New` when modifying existing roff source without reformatting untouched lines:

```go
page, err := author.NewManPage("DEMO", "1")
if err != nil {
	return err
}
sec, err := page.AddSection("ENVIRONMENT")
if err != nil {
	return err
}
if err := sec.AddDefinition("DEMO_DIR", "Working directory."); err != nil {
	return err
}
var buf bytes.Buffer
if err := page.WriteRoff(&buf); err != nil {
	return err
}

set, err := source.Load(ctx, fstest.MapFS{"demo.1": {Data: buf.Bytes()}}, "demo.1", source.Options{})
if err != nil {
	return err
}
working, err := edit.New(set, edit.Options{})
if err != nil {
	return err
}
sel, _ := query.ParseSelector(`definition[term="DEMO_DIR"]`)
plan, err := working.Plan(ctx, edit.Command{
	Select:    sel,
	Operation: edit.ReplaceDescription,
	Text:      "Updated directory.",
	Rewrite:   true, // Required when replacing formatted/protected description lines.
})
if err != nil {
	return err
}
if err := working.Apply(plan); err != nil {
	return err
}
var updated bytes.Buffer
_ = working.WriteSource(ctx, &updated, "demo.1")
```

Resulting source:

```roff
.TH "DEMO" "1" "" "" ""
.SH "\f[B]ENVIRONMENT\f[R]"
.PP
.TP ""
\&\f[B]DEMO_DIR\f[R]

\&Updated directory.
```

See [Source-preserving editing](edit.md), [HTML/roff conversion](convert.md), and [HTML rendering](html.md) for writer contracts and output bounds.
