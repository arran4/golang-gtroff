# Development

Use Go 1.26 or newer. The headless module contains the parser, AST, semantic model, CLI, Tengo scripting engine, rendering and HTTP library. The optional viewer lives in the separate `desktop` module.

## Tests and generation

For the complete local CGO-free test suites, run from the repository root:

```sh
./scripts/test.sh
```

The script needs only Go and standard development shell utilities, prepares temporary executables automatically, runs the core, optional desktop and scripting tests without a display, and cleans up. No installed binaries, environment setup, root access, C compiler or X11 tools are required. Run `./scripts/test.sh core` (or `desktop` or `script`) to test one module.

Use `go test ./...` (and `go test -tags noscripting ./...`) for ordinary source tests, including in-process scripting/REPL and real filesystem boundary coverage. The separate `integration/` package is enabled only with the `integration` build tag; the script supplies the explicit executable paths (`-goroff`, `-noscripting`, and `-viewer`). Integration tests never build or discover binaries. CI runs the same complete suites, generation and vet checks, race instrumentation, platform-specific checks and native release-artifact verification. Actual X11 smoke testing is separate and requires an explicitly built viewer and the X11 test tools.

```sh
go vet ./...
go run ./cmd/gen -check
go generate ./...
git diff --exit-code
```

Edit the catalogue or templates in `cmd/gen/` to change generated parser code. See [generation](generation.md) and [scenario fixtures](scenarios.md) for tooling and intentional golden-file updates.

## Documentation

The maintained guides live in `docs/*.md`. The [documentation site guide](documentation-site.md) explains how to preview them locally.
