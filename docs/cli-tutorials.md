# CLI tutorials

This walkthrough covers a realistic command-line lifecycle for a manual page: validating, linting, querying, extracting `ENVIRONMENT` variables, making source-preserving edits with previews and explicit writes, converting, and rendering HTML. All steps are verified in-process by [doc_cli_tutorials_test.go](../doc_cli_tutorials_test.go) and [cli-workflow.txtar](../testdata/tutorials/cli-workflow.txtar).

> **Note:** In `goroff`, flags precede positional arguments (`goroff COMMAND [FLAGS] INPUT`). Pass `--` before a filename starting with `-`.

## Input manual page

Save `app.1`:

```roff
.TH MYAPP 1
.SH NAME
myapp \- manage application cache
.SH SYNOPSIS
.B myapp
[\-\-verbose]
.SH DESCRIPTION
Manages cache directories.
.SH OPTIONS
.TP
.B \-\-verbose
Print detailed progress to stderr.
.SH ENVIRONMENT
.TP
.B MYAPP_CACHE
Directory used for cached artifacts.
```

## 1. Validate syntax and lint structure

```sh
goroff validate --strict app.1
goroff lint --required NAME,SYNOPSIS,DESCRIPTION,ENVIRONMENT --format json app.1
```

- `validate --strict` exits `0` when all syntax is recognized and no warnings occur (exit `1` on warnings under `--strict`, exit `2` on invalid flags, exit `3` on I/O limits).
- `lint --format json` outputs a JSON report with `"complete": true` and `"findings": []` when all required sections exist.

## 2. Query options and extract `ENVIRONMENT` records

```sh
goroff query --format text 'section[name="OPTIONS"] definition[term="--verbose"]' app.1
goroff extract --format csv --fields term,description,file,line 'section[name="ENVIRONMENT"] definition' app.1
```

CSV output:

```csv
term,description,file,line
MYAPP_CACHE,"Directory used for cached artifacts.
",app.1,14
```

- Definition records preserve exact line numbers (`14` is the `.TP` item line in `app.1`) and physical filenames.
- Use `--format jsonl` when streaming records from many documents, or `--format json` when you need top-level completion flags (`complete`, `queryComplete`) and diagnostics.

## 3. Preview and apply a source-preserving edit

Always inspect a preview before modifying disk files:

```sh
goroff edit --dry-run --select 'definition[term="MYAPP_CACHE"]' \
  --operation replace-description \
  --text 'Updated cache directory.' app.1
```

Apply to an explicit output file (`-o`) or guard-checked in-place replacement (`--in-place`):

```sh
goroff edit -o app.updated.1 --select 'definition[term="MYAPP_CACHE"]' \
  --operation replace-description \
  --text 'Updated cache directory.' app.1
```

- Without `-o` or `--in-place`, `edit` never modifies files on disk.
- `--in-place` records SHA-256 digests of every loaded source and refuses to write if any file changed on disk during planning.
- If a selector matches 0 or multiple definitions, `edit` exits `1` without writing unless you narrow the selector or pass `--nth`, `--range`, `--first`, or `--all`.

## 4. Render HTML or convert

```sh
goroff render --format html -o app.html app.updated.1
goroff convert --from roff --to html --fragment --assets omit-fonts -i app.updated.1 -o app-fragment.html
```

- `render` writes a complete self-contained HTML page (with embedded fonts by default).
- Use `goroff serve --root .` to browse and search the updated manual collection over local HTTP (`127.0.0.1:8080`).

See [CLI reference](cli.md), [Query reference](query.md), [Extract reference](extract.md), and [Edit reference](edit.md) for all flags and resource limits.
