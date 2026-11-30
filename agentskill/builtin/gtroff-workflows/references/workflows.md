# Workflow selection and capability detection v1

This recipe version is 1.0.0. It expects command-inventory schemaVersion 1 and capabilities `command-inventory`, `agent-discovery`, `stateless-query`, `source-backed-editing`, and `structural-lint`.

## Detect capabilities before choosing optional tools

```sh
gtroff commands --format json
gtroff skills list --format json
```

- Core builds include `validate`, `ast`, `sources`, `query`, `extract`, `analyze`, `lint`, `edit`, `render`, `image`, `convert`, `serve`, `view`, `skills`, `commands`, `man`, and `completion`.
- Optional capabilities:
  - `gtroff-view` (`desktop` module): launched by `gtroff view`; requires `gtroff-view` on `PATH` and a display environment.
  - `gtroff script` / `--repl` (`script` module): requires the optional pure-Go `script/cli` executable; core builds exit `3` on `gtroff script`.
  - `gtroff diff`: check `gtroff commands --format json` for `diff` before calling it.

## Multi-step verification pipeline

When updating an existing man page safely:

```sh
gtroff validate --strict tool.1
gtroff query --format json 'definition[term="TOOL_HOME"]' tool.1
gtroff edit --dry-run --select 'definition[term="TOOL_HOME"]' --operation replace-description --text 'Updated home.' tool.1
gtroff edit -o tool.next.1 --select 'definition[term="TOOL_HOME"]' --operation replace-description --text 'Updated home.' tool.1
gtroff lint --required NAME,SYNOPSIS,DESCRIPTION,ENVIRONMENT tool.next.1
gtroff render --format html -o tool.html tool.next.1
```

## Choose output formats intentionally

| Need | Preferred format |
| --- | --- |
| Human inspection | `--format text` or `--format diff` |
| Structured single report | `--format json` |
| Streaming records / large inputs | `--format jsonl` |
| Spreadsheet / field extraction | `--format csv --fields ...` or `--format tsv` |
| Line-oriented editor jump | `--format grep` |
| Exact unchanged source bytes | `--format raw` |
