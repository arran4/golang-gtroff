# Comparing manual revisions (`goroff diff`)

`goroff diff` complements line-based tools like `git diff` by comparing the semantic man-page model (sections, definitions, metadata, links, preformatted blocks) separately from exact source bytes.

## 1. Semantic diff vs `git diff` / `--view source`

Consider two revisions where `DESCRIPTION` was only re-wrapped onto one line and `.B TOOL_HOME` changed font style to `.I TOOL_HOME`, while `TOOL_HOME`'s description text actually changed:

```roff
.\" v1.1
.TH TOOL 1
.SH DESCRIPTION
Reads
configuration files.
.SH ENVIRONMENT
.TP
.B TOOL_HOME
Old directory.
```

```roff
.\" v2.1
.TH TOOL 1
.SH DESCRIPTION
Reads configuration files.
.SH ENVIRONMENT
.TP
.I TOOL_HOME
New directory.
```

Running `goroff diff v1.1 v2.1` ignores the line rewrap and font change and highlights only the semantic edit:

```text
ENVIRONMENT

  Changed definition: TOOL_HOME (v1.1:6 -> v2.1:5)
    Before: Old directory.
    After:  New directory.

1 change: 1 modified.
```

When you actually want line-by-line source hunks (for example, to generate a patch or inspect CRLF / final-newline changes), pass `--view source --format unified`:

```sh
goroff diff --view source --format unified v1.1 v2.1
```

`--format unified` is rejected on semantic comparisons (exit `2`) because semantic differences are structural projections, not source-applicable patches.

## 2. Compact changelog (`--format summary`)

For release notes or reviewing multiple sections at a glance, use `--format summary`:

```sh
goroff diff --format summary before.1 after.1
```

```text
Summary (semantic): 3 changes: 1 added, 1 removed, 1 modified. [man-content-projection, status=different, complete=true]
ENVIRONMENT:
  - definition LEGACY_DIR
  + definition TOOL_CACHE: Cache directory.
  ~ definition TOOL_HOME: Old directory. -> New directory.
```

## 3. Preformatted blocks, references, and ambiguous terms

- **Preformatted blocks (`.EX`/`.EE`, `.nf`/`.fi`)**: indentation and line breaks are preserved as significant semantic content, unlike flowing prose paragraphs.
- **References**: link text wrapping is folded, while target URLs and manual references are tracked accurately (`url: https://old.example` -> `https://new.example`).
- **Repeated ambiguous terms**: `docdiff` never guesses pairings by ordinal when a term repeats within the same scope; both candidate lists are surfaced explicitly, and exit code `1` is returned.
- **Unsupported/opaque syntax**: unknown macros or unsupported blocks are labeled `[uninterpreted source]` and compared as exact source spans so unmodeled behavior is never silently ignored.

## 4. Go API (`docdiff.Compare`)

See [docdiff/tutorial_example_test.go](../docdiff/tutorial_example_test.go) and [Diff reference](diff.md) for runnable Go examples, machine-readable `--format json` / `--format jsonl` schemas, and resource budgets.
