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

check_deps() {
    default_deps=$(go list -deps ./cmd/gtroff)
    if printf '%s\n' "$default_deps" | grep -qE 'shiny|glfw|jezek/xgb|golang\.org/x/mobile'; then
        echo 'Standard headless command imported an optional GUI dependency' >&2
        exit 1
    fi
    if ! printf '%s\n' "$default_deps" | grep -q 'github\.com/d5/tengo/v2'; then
        echo 'Standard headless command missed Tengo dependency' >&2
        exit 1
    fi
    noscripting_deps=$(go list -tags noscripting -deps ./cmd/gtroff)
    if printf '%s\n' "$noscripting_deps" | grep -qE 'shiny|glfw|jezek/xgb|golang\.org/x/mobile|github\.com/d5/tengo|/script($|/)'; then
        echo 'noscripting command imported an optional GUI or scripting dependency' >&2
        exit 1
    fi
}

if [ "$mode" = all ] || [ "$mode" = core ]; then
    check_deps
    go test -count=1 ./...
    go test -tags noscripting -count=1 ./cmd/gtroff ./internal/cli ./agentskill
    CGO_ENABLED=0 go build -o "$bin/gtroff$suffix" ./cmd/gtroff
    CGO_ENABLED=0 go build -tags noscripting -o "$bin/gtroff-noscripting$suffix" ./cmd/gtroff
    go test -count=1 -tags integration ./integration -run '^(TestExecutableFlows|TestSelfContainedScriptExecutable)$' -args -gtroff "$bin/gtroff$suffix"
    go test -count=1 -tags integration ./integration -run '^TestNoScriptingExecutable$' -args -noscripting "$bin/gtroff-noscripting$suffix"
fi
if [ "$mode" = all ] || [ "$mode" = desktop ]; then
    go -C desktop test -count=1 ./...
    # Do not let the headless CLI discover a sibling viewer.
    mkdir -p "$bin/desktop"
    CGO_ENABLED=0 go -C desktop build -o "$bin/desktop/gtroff-view$suffix" ./cmd/gtroff-view
    go test -count=1 -tags integration ./integration -run '^TestExecutableInfoDoesNotOpenDisplay$' -args -viewer "$bin/desktop/gtroff-view$suffix"
fi
if [ "$mode" = script ]; then
    check_deps
    go test -count=1 ./script/... ./cmd/gtroff ./internal/cli ./agentskill
    go test -tags noscripting -count=1 ./cmd/gtroff ./internal/cli ./agentskill
    CGO_ENABLED=0 go build -o "$bin/gtroff$suffix" ./cmd/gtroff
    CGO_ENABLED=0 go build -tags noscripting -o "$bin/gtroff-noscripting$suffix" ./cmd/gtroff
    go test -count=1 -tags integration ./integration -run '^TestSelfContainedScriptExecutable$' -args -gtroff "$bin/gtroff$suffix"
    go test -count=1 -tags integration ./integration -run '^TestNoScriptingExecutable$' -args -noscripting "$bin/gtroff-noscripting$suffix"
fi
