#!/bin/sh
# Run the full CGO-free development suites; CI also runs native/release checks.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
case "${1:-all}" in
    all|core|desktop|script) [ "$#" -le 1 ] || exit 2 ;;
    *) echo "Usage: scripts/test.sh [all|core|desktop|script]" >&2; exit 2 ;;
esac
mode=${1:-all}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' 0
# Go is a native Windows process under Git Bash.
GTROFF_TEST_BIN_DIR=$tmp
if command -v cygpath >/dev/null 2>&1; then
    GTROFF_TEST_BIN_DIR=$(cygpath -am "$tmp")
fi
export GTROFF_TEST_BIN_DIR
# Honor CI's explicit native CGO setting for source tests, but build portable fixtures.
export CGO_ENABLED=${CGO_ENABLED:-0}
suffix=$(go env GOEXE)

if [ "$mode" = all ] || [ "$mode" = core ]; then
    CGO_ENABLED=0 go build -o "$GTROFF_TEST_BIN_DIR/gtroff$suffix" ./cmd/gtroff
    CGO_ENABLED=0 go build -o "$GTROFF_TEST_BIN_DIR/docgen$suffix" ./cmd/docgen
    go test -count=1 ./...
fi
if [ "$mode" = all ] || [ "$mode" = desktop ]; then
    # Do not let the headless CLI discover a sibling viewer.
    mkdir -p "$GTROFF_TEST_BIN_DIR/desktop"
    CGO_ENABLED=0 go -C desktop build -o "$GTROFF_TEST_BIN_DIR/desktop/gtroff-view$suffix" ./cmd/gtroff-view
    go -C desktop test -count=1 ./...
fi
if [ "$mode" = all ] || [ "$mode" = script ]; then
    CGO_ENABLED=0 go -C script build -o "$GTROFF_TEST_BIN_DIR/gtroff-tengo$suffix" ./cli
    go -C script test -count=1 ./...
fi
