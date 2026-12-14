---
name: goroff-workflows
description: Choose the right goroff workflow across direct roff editing, structural CLI tools, and optional backends, and detect installed capabilities before running multi-step documentation pipelines.
license: CC0-1.0
metadata:
  version: "1.2.0"
  contract: "goroff-workflows-v1"
---

Use this umbrella recipe when deciding *how* to read, modify, verify, or render roff/man documentation and how to detect which optional backends are installed in the active `goroff` executable.

Read [workflow selection and multi-step recipes](references/workflows.md) before chaining commands.

## Choose the right approach

1. **Direct source editing**: prefer editing the `.1` / `.ms` file directly for trivial single-file text fixes where you already see the exact lines and no include graph or structural selector is needed.
2. **Structural CLI tools (`goroff query`, `extract`, `edit`, `lint`, `analyze`, `render`)**: prefer these for semantic targeting, repeatable source-preserving edits, dry-run previews, bounded includes, and machine-readable CI checks.
3. **Tengo scripting (`goroff script` / `--repl`)**: included in the standard `goroff` executable (unless built with `-tags noscripting`); prefer direct scripting for conditional transformations, loops over document elements, bulk updates, and programmatic generation.
4. **Comparison (`goroff diff`)**: use semantic diff to compare document meaning without formatting noise or `--view source` for exact-byte diffs.

## Detect installed capabilities accurately

- Run `goroff commands --format json` to inspect the installed command inventory and capability IDs.
- **Verify backend availability in `commands --format json`**: builds compiled with `-tags noscripting` keep `goroff script --help` for discoverability, report `"scripting-disabled"` in `commands --format json`, and exit `3` on `goroff script` explaining how to build without `-tags noscripting`.
- Verify dry-run previews (`--dry-run`) and explicit writes (`-o FILE` or `--in-place`) before mutating user files.

## License

This skill prose and its examples are dedicated to the public domain under CC0 1.0 (`LICENSE`).
