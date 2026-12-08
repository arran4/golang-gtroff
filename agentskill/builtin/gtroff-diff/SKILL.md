---
name: gtroff-diff
description: Compare roff/man documentation revisions semantically or as unified source diffs with gtroff diff. Use when separating formatting noise from content changes, summarizing changelogs, or checking ambiguous/uninterpreted regions.
license: CC0-1.0
metadata:
  version: "1.1.0"
  contract: "gtroff-diff-v1"
---

Use `gtroff diff` (or the Go `docdiff` package) to compare two manual revisions either semantically (`--view semantic`, default) or byte-for-byte (`--view source`).

Check `gtroff commands --format json` first to verify `diff` and `semantic-diff` are compiled into the active binary. Read [comparison recipes](references/diff.md) for output formats, ambiguity handling, and exit codes.

- **Choose `gtroff diff` (`--view semantic`)** to ignore flowing line wraps, fonts, and spacing requests while catching changed definitions, preformatted code, metadata, and link targets.
- **Choose `gtroff diff --format summary`** for a compact changelog with old/new values and counts.
- **Choose `gtroff diff --view source --format unified`** (or `git diff`) when you need conventional unified source hunks, including CRLF and trailing-newline checks.
- **Never treat semantic differences as source patches**; `--format unified` requires `--view source`.

Always inspect `complete`, `status`, and `[uninterpreted source]` notices: an equal semantic projection does not guarantee full GNU groff runtime equivalence.
