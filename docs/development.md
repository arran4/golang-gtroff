# Development

Use Go 1.26 or newer. The headless module contains the parser, AST, semantic model, CLI, rendering and HTTP library. The optional viewer lives in the separate `desktop` module.

## Tests and generation

```sh
go test ./...
go vet ./...
go run ./cmd/gen -check
go generate ./...
git diff --exit-code
```

Plain `go test ./...` runs unit and in-process tests without building CLI executables. Process-level tests skip unless `GTROFF_TEST_BIN_DIR` names an absolute directory of prebuilt fixtures. To run the full suites from the repository root (on Windows, use a native absolute path for the directory):

```sh
export GTROFF_TEST_BIN_DIR="$(mktemp -d)"
trap 'rm -rf "$GTROFF_TEST_BIN_DIR"' EXIT
bash scripts/build-test-binaries.sh "$GTROFF_TEST_BIN_DIR" core desktop script
export GTROFF_REQUIRE_TEST_BINARIES=1
go test ./...
go -C desktop test ./...
go -C script test ./...
```

CI prepares each fixture once per runner and reuses it for the process tests and race-test suite. Release archive verification remains separate. Explicit X11 smoke accepts `-gui-binary` or the prebuilt viewer in `GTROFF_TEST_BIN_DIR`.

Edit the catalogue or templates in `cmd/gen/` to change generated parser code. See [generation](generation.md) and [scenario fixtures](scenarios.md) for tooling and intentional golden-file updates.

## Documentation

The maintained guides live in `docs/*.md`. The [documentation site guide](documentation-site.md) explains how to preview them locally.
