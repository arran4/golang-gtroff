# Documentation comparison contract v1

This recipe version is 1.0.0. It expects `goroff diff` and capabilities `semantic-diff`, `source-diff`, `source-provenance`, `bounded-includes`, `json-output`, and `jsonl-output`.

## Compare semantic changes vs source bytes

```sh
goroff diff before.1 after.1
goroff diff --format summary before.1 after.1
goroff diff --view source --format unified before.1 after.1
goroff diff --format json before.1 after.1
goroff diff --format jsonl before.1 after.1
```

- Flags precede positional `BEFORE` and `AFTER`. One side (never both) may be `-` for stdin; pass `--root DIR` if stdin includes local `.so` files.
- `--no-includes` restricts comparison to the root files and unexpanded include directives.
- `--strict` exits `1` on source/model/uninterpreted diagnostics or ambiguous matches.
- Exit codes: `0` equal under the chosen view, `1` differences/ambiguities/strict diagnostics, `2` invalid flags/view/format, `3` input/I/O/limit/cancellation failure (partial report may still print).
