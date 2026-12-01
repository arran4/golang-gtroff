# Getting started

`gtroff` is a pure-Go library and CLI toolkit for reading, querying, analysing, editing, converting and rendering a documented subset of roff and Linux manual pages. It needs no C toolchain, GNU `groff`, browser process, or font database.

## Installation and building from source

Requires Go 1.26 or newer (`go.mod` specifies `1.26.0` / toolchain `go1.26.10`).

### Install prebuilt or from source

```sh
git clone https://github.com/arran4/golang-gtroff.git
cd golang-gtroff
CGO_ENABLED=0 go build -o ./gtroff ./cmd/gtroff
./gtroff help
./gtroff version
```

Or install directly with Go:

```sh
go install github.com/arran4/golang-gtroff/cmd/gtroff@latest
```

### Core vs optional builds

| Artifact / Module | What it provides | Build / Run |
| --- | --- | --- |
| Core CLI (`./cmd/gtroff`) | `validate`, `ast`, `sources`, `query`, `extract`, `analyze`, `lint`, `edit`, `render`, `image`, `convert`, `serve`, `view` launcher, `skills`, `commands`, `man`, `completion` | `go build ./cmd/gtroff` |
| Desktop viewer (`desktop/`) | Optional Shiny GUI (`gtroff-view`) used directly or via `gtroff view` | `go -C desktop build ./cmd/gtroff-view` |
| Optional scripting module (when enabled in a build) | Embedded Tengo scripting and persistent interactive REPL | Built from the separate scripting module when available |

## Using `gtroff` as a Go dependency

Add the root module to your Go project:

```sh
go get github.com/arran4/golang-gtroff
```

### First Go program

Parse a manual page into a source-aware AST, build the semantic man model, and extract the `NAME` section:

```go
package main

import (
	"fmt"
	"log"
	"strings"

	groff "github.com/arran4/golang-gtroff"
	"github.com/arran4/golang-gtroff/man"
)

func main() {
	src := ".TH GREET 1\n.SH NAME\ngreet \\- print a greeting\n.SH DESCRIPTION\nWrites a greeting.\n"
	tree, err := groff.ParseAST(strings.NewReader(src), groff.WithPackage("man"))
	if err != nil {
		log.Fatal(err)
	}
	doc, err := man.Build(tree, man.Options{Strict: true})
	if err != nil {
		log.Fatal(err)
	}
	name, err := doc.SelectSection("NAME", false)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(name.Text(man.TextOptions{}))
}
```

Output:

```text
NAME
greet - print a greeting
```

For full walkthroughs covering raw tokens, queries, `ENVIRONMENT` extraction, bounded includes, authoring and source-preserving edits, read [Go library tutorials](go-tutorials.md).

## First manual page and CLI workflow

Save this file as `hello.1`:

```roff
.TH HELLO 1
.SH NAME
hello \- a sample command
.SH SYNOPSIS
.B hello
.SH DESCRIPTION
A small manual page.
.SH ENVIRONMENT
.TP
.B HELLO_MODE
Controls output formatting.
```

Validate syntax, inspect structure, extract `ENVIRONMENT` variables, and render HTML:

```sh
./gtroff validate --strict hello.1
./gtroff lint --required NAME,SYNOPSIS,DESCRIPTION hello.1
./gtroff ast --select section:NAME --format text hello.1
./gtroff extract --format csv --fields term,description,file,line 'section[name="ENVIRONMENT"] definition' hello.1
./gtroff render --format html -o hello.html hello.1
```

Next steps:

- [Go library tutorials](go-tutorials.md) — complete runnable Go programs and TXTAR-tested workflows.
- [CLI workflows](workflows.md) — everyday command-line tasks.
- [Library guide](library.md) and [CLI reference](cli.md) — package and flag contracts.
- [Compatibility](compatibility.md) — supported roff/man subset and non-goals.
