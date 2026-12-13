# Tengo scripting package

This package embeds Tengo (`github.com/d5/tengo/v2` v2.17.0) over `goroff`'s source, query, extraction, and source-preserving editing APIs. It is compiled into the standard `./cmd/goroff` executable by default; source builds can exclude it with `-tags noscripting`.

Build the standard CGO-free executable from the repository root:

```sh
CGO_ENABLED=0 go build -o goroff ./cmd/goroff
./goroff script script/examples/inspect.tengo script/examples/environment.1
```

Exclude Tengo from a source build:

```sh
CGO_ENABLED=0 go build -tags noscripting -o goroff ./cmd/goroff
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
go test -count=1 ./script/...
go test -race -count=1 ./script/...
go vet ./script/...
go test -tags noscripting -count=1 ./cmd/goroff ./internal/cli ./agentskill
```

Go examples are executable in `example_test.go`. In-process CLI/REPL coverage (for both standard and `-tags noscripting` configurations) lives in `cmd/goroff/scripting_test.go` and `cmd/goroff/scripting_disabled_test.go`, while executable integration smoke runs via `./scripts/test.sh script` (using `integration/tengo_test.go`).

## Attribution and packaging notice

`github.com/d5/tengo/v2` is MIT licensed. Extract or verify its notice from the pinned module during packaging:

```sh
go run ./script/internal/notice -o LICENSES/MIT-Tengo.txt
```

Distributed binaries embedding Tengo must accompany the distribution with that MIT copyright and permission notice ([`LICENSES/MIT-Tengo.txt`](../LICENSES/MIT-Tengo.txt)). This does not alter the root project's license or publication/provenance gates. See [the scripting guide](../docs/script.md) for API contracts, bounds, and safety notes.
