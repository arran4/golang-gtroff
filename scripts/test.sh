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
bin=$tmp
if command -v cygpath >/dev/null 2>&1; then
    bin=$(cygpath -am "$tmp")
fi
# Honor CI's explicit native CGO setting for source tests, but build portable fixtures.
export CGO_ENABLED=${CGO_ENABLED:-0}
suffix=$(go env GOEXE)

if [ "$mode" = all ] || [ "$mode" = core ]; then
    CGO_ENABLED=0 go build -o "$bin/gtroff$suffix" ./cmd/gtroff
    go test -count=1 ./...
    go test -count=1 -tags integration ./integration -run '^TestExecutableFlowsfi
if [ "$mode" = all ] || [ "$mode" = desktop ]; then
    # Do not let the headless CLI discover a sibling viewer.
    mkdir -p "$bin/desktop"
    CGO_ENABLED=0 go -C desktop build -o "$bin/desktop/gtroff-view$suffix" ./cmd/gtroff-view
    go -C desktop test -count=1 ./...
    go test -count=1 -tags integration ./integration -run '^TestExecutableInfoDoesNotOpenDisplayfi
if [ "$mode" = all ] || [ "$mode" = script ]; then
    CGO_ENABLED=0 go -C script build -o "$bin/gtroff-tengo$suffix" ./cli
    go -C script test -count=1 ./...
    go test -count=1 -tags integration ./integration -run '^TestSelfContainedScriptExecutablefi
 -args -gtroff "$bin/gtroff$suffix"
fi
if [ "$mode" = all ] || [ "$mode" = desktop ]; then
    # Do not let the headless CLI discover a sibling viewer.
    mkdir -p "$bin/desktop"
    CGO_ENABLED=0 go -C desktop build -o "$bin/desktop/gtroff-view$suffix" ./cmd/gtroff-view
    go -C desktop test -count=1 ./...
fi
if [ "$mode" = all ] || [ "$mode" = script ]; then
    CGO_ENABLED=0 go -C script build -o "$bin/gtroff-tengo$suffix" ./cli
    go -C script test -count=1 ./...
fi
 -args -viewer "$bin/desktop/gtroff-view$suffix"
fi
if [ "$mode" = all ] || [ "$mode" = script ]; then
    CGO_ENABLED=0 go -C script build -o "$bin/gtroff-tengo$suffix" ./cli
    go -C script test -count=1 ./...
fi
 -args -gtroff "$bin/gtroff$suffix"
fi
if [ "$mode" = all ] || [ "$mode" = desktop ]; then
    # Do not let the headless CLI discover a sibling viewer.
    mkdir -p "$bin/desktop"
    CGO_ENABLED=0 go -C desktop build -o "$bin/desktop/gtroff-view$suffix" ./cmd/gtroff-view
    go -C desktop test -count=1 ./...
fi
if [ "$mode" = all ] || [ "$mode" = script ]; then
    CGO_ENABLED=0 go -C script build -o "$bin/gtroff-tengo$suffix" ./cli
    go -C script test -count=1 ./...
fi
 -args -tengo "$bin/gtroff-tengo$suffix"
fi
 -args -gtroff "$bin/gtroff$suffix"
fi
if [ "$mode" = all ] || [ "$mode" = desktop ]; then
    # Do not let the headless CLI discover a sibling viewer.
    mkdir -p "$bin/desktop"
    CGO_ENABLED=0 go -C desktop build -o "$bin/desktop/gtroff-view$suffix" ./cmd/gtroff-view
    go -C desktop test -count=1 ./...
fi
if [ "$mode" = all ] || [ "$mode" = script ]; then
    CGO_ENABLED=0 go -C script build -o "$bin/gtroff-tengo$suffix" ./cli
    go -C script test -count=1 ./...
fi
 -args -viewer "$bin/desktop/gtroff-view$suffix"
fi
if [ "$mode" = all ] || [ "$mode" = script ]; then
    CGO_ENABLED=0 go -C script build -o "$bin/gtroff-tengo$suffix" ./cli
    go -C script test -count=1 ./...
fi
 -args -gtroff "$bin/gtroff$suffix"
fi
if [ "$mode" = all ] || [ "$mode" = desktop ]; then
    # Do not let the headless CLI discover a sibling viewer.
    mkdir -p "$bin/desktop"
    CGO_ENABLED=0 go -C desktop build -o "$bin/desktop/gtroff-view$suffix" ./cmd/gtroff-view
    go -C desktop test -count=1 ./...
fi
if [ "$mode" = all ] || [ "$mode" = script ]; then
    CGO_ENABLED=0 go -C script build -o "$bin/gtroff-tengo$suffix" ./cli
    go -C script test -count=1 ./...
fi
