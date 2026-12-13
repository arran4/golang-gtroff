---
name: gtroff-workflows
description: Choose the right gtroff workflow across direct roff editing, structural CLI tools, and optional backends, and detect installed capabilities before running multi-step documentation pipelines.
license: CC0-1.0
metadata:
  version: "1.1.0"
  contract: "gtroff-workflows-v1"
---

Use this umbrella recipe when deciding *how* to read, modify, verify, or render roff/man documentation and how to detect which optional backends are installed in the active `gtroff` executable.

Read [workflow selection and multi-step recipes](references/workflows.md) before chaining commands.

## Choose the right approach

1. **Direct source editing**: prefer editing the `.1` / `.ms` file directly for trivial single-file text fixes where you already see the exact lines and no include graph or structural selector is needed.
2. **Structural CLI tools (`gtroff query`, `extract`, `edit`, `lint`, `analyze`, `render`)**: prefer these for semantic targeting, repeatable source-preserving edits, dry-run previews, bounded includes, and machine-readable CI checks.
3. **Optional scripting (`gtroff script` / `--repl`)**: when the optional Tengo backend is installed, prefer direct scripting for conditional transformations, loops over document elements, bulk updates, and programmatic generation.
4. **Optional comparison (`gtroff diff`)**: when installed, use semantic diff to compare document meaning without formatting noise or `--view source` for exact-byte diffs.

## Detect installed capabilities accurately

- Run `gtroff commands --format json` to inspect the installed command inventory and capability IDs.
- **Do not assume an optional backend is installed solely from core help text**: if a core build exposes `gtroff script --help` for discoverability without the Tengo module compiled in, running `gtroff script` exits `3` explaining how to build the optional `script/cli` executable.
- Verify dry-run previews (`--dry-run`) and explicit writes (`-o FILE` or `--in-place`) before mutating user files.
