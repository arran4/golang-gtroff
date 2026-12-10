#!/bin/sh
# Run the development suites; CI also checks native release artifacts.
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
bin=$tmp
# Go is a native Windows process under Git Bash.
if command -v cygpath >/dev/null 2>&1; then
    bin=$(cygpath -am "$tmp")
fi
export CGO_ENABLED=${CGO_ENABLED:-0}
suffix=$(go env GOEXE)

if [ "$mode" = all ] || [ "$mode" = core ]; then
    go test -count=1 ./...
    CGO_ENABLED=0 go build -o "$bin/gtroff$suffix" ./cmd/gtroff
    go test -count=1 -tags integration ./integration -run '^TestExecutableFlows$' -args -gtroff "$bin/gtroff$suffix"
fi
if [ "$mode" = all ] || [ "$mode" = desktop ]; then
    go -C desktop test -count=1 ./...
    # Do not let the headless CLI discover a sibling viewer.
    mkdir -p "$bin/desktop"
    CGO_ENABLED=0 go -C desktop build -o "$bin/desktop/gtroff-view$suffix" ./cmd/gtroff-view
    go test -count=1 -tags integration ./integration -run '^TestExecutableInfoDoesNotOpenDisplay$' -args -viewer "$bin/desktop/gtroff-view$suffix"
fi
if [ "$mode" = all ] || [ "$mode" = script ]; then
    go -C script test -count=1 ./...
    CGO_ENABLED=0 go -C script build -o "$bin/gtroff-tengo$suffix" ./cli
    go test -count=1 -tags integration ./integration -run '^TestSelfContainedScriptExecutable$' -args -tengo "$bin/gtroff-tengo$suffix"
fi
