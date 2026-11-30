# Optional Tengo module

This optional module embeds Tengo (`github.com/d5/tengo/v2` v2.17.0) over `gtroff`'s source, query, extraction, and source-preserving editing APIs. The core `github.com/arran4/golang-gtroff` module and default `./cmd/gtroff` executable have no dependency on Tengo.

Build a self-contained, CGO-free executable from the repository root:

```sh
CGO_ENABLED=0 go -C script build -o ../gtroff ./cli
./gtroff script script/examples/inspect.tengo script/examples/environment.1
```

## Quick example

```tengo
doc.create("new.1", "NEW", "1")
doc.add_section("NAME", "new - demonstration")
doc.add_section("ENVIRONMENT")
doc.add_definition("ENVIRONMENT", "TOOL_HOME", "Directory for tool data.")
doc.write("new.1")
```

Element handles and loops work over existing documents without constructing selector strings manually:

```tengo
env := doc.section("ENVIRONMENT")
home := env.definition("TOOL_HOME")
home.set_description("Updated directory.")
print(home.description())
```

Use direct roff editing when writing simple static pages; use scripting for conditional transforms, bulk loops, and programmatic generation. Low-level `doc.edit(commandMap)` remains available for batch/machine-generated transformations.

## Verification

```sh
go -C script test -count=1 ./...
go -C script test -race -count=1 ./...
go -C script vet ./...
```

Go examples are executable in `example_test.go`; `cli/main_test.go` builds and runs the optional binary.

## Attribution and packaging notice

`github.com/d5/tengo/v2` is MIT licensed. Rather than duplicating Tengo's license text in source control, extract the notice from the pinned module during packaging:

```sh
go -C script run ./internal/notice -o dist/TENGO-LICENSE.txt
```

Distributed binaries embedding Tengo must accompany the distribution with that MIT copyright and permission notice. This does not alter the root project's license or publication/provenance gates. See [the scripting guide](../docs/script.md) for API contracts, bounds, and safety notes.
