#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 2 ]]; then
    echo "Usage: bash scripts/build-test-binaries.sh OUTPUT_DIR core|desktop|script|generator [...]" >&2
    exit 2
fi
mkdir -p "$1"
output=$(cd "$1" && pwd -P)
shift
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
cd "$root"
# Go is a native Windows process under Git Bash.
if command -v cygpath >/dev/null 2>&1; then
    output=$(cygpath -am "$output")
fi
export CGO_ENABLED=0
suffix=$(go env GOEXE)
for module in "$@"; do
    case "$module" in
        core)
            go build -trimpath -ldflags '-X main.version=integration-test -X main.commit=abc123 -X main.date=2026-10-21' -o "$output/gtroff$suffix" ./cmd/gtroff
            go build -o "$output/docgen$suffix" ./cmd/docgen
            ;;
        desktop)
            # Keep the optional viewer away from the headless CLI sibling lookup.
            mkdir -p "$output/desktop"
            go -C desktop build -o "$output/desktop/gtroff-view$suffix" ./cmd/gtroff-view
            ;;
        script)
            go -C script build -o "$output/gtroff-tengo$suffix" ./cli
            ;;
        generator)
            go build -o "$output/gtroff-gen$suffix" ./cmd/gen
            ;;
        *)
            echo "Unknown test binary group: $module" >&2
            exit 2
            ;;
    esac
done
