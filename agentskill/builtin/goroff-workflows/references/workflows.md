# Workflow selection and capability detection v1

This recipe version is 1.1.1. It expects command-inventory schemaVersion 1 and capabilities `command-inventory`, `agent-discovery`, `stateless-query`, `source-backed-editing`, and `structural-lint`.

## Detect capabilities before choosing optional tools

```sh
goroff commands --format json
goroff skills list --format json
```

- Core commands include `validate`, `ast`, `sources`, `query`, `extract`, `analyze`, `lint`, `diff`, `edit`, `render`, `image`, `convert`, `serve`, `view`, `skills`, `commands`, `man`, and `completion`.
- Build-dependent capabilities:
  - `goroff-view` (`desktop` module): launched by `goroff view`; requires `goroff-view` on `PATH` and a display environment.
  - `goroff script` / `--repl`: included in standard `goroff` builds; `-tags noscripting` builds report `"scripting-disabled"` and exit `3` on `goroff script`.

## Multi-step verification pipeline

When updating an existing man page safely:

```sh
goroff validate --strict tool.1
goroff query --format json 'definition[term="TOOL_HOME"]' tool.1
goroff edit --dry-run --select 'definition[term="TOOL_HOME"]' --operation replace-description --text 'Updated home.' tool.1
goroff edit -o tool.next.1 --select 'definition[term="TOOL_HOME"]' --operation replace-description --text 'Updated home.' tool.1
goroff lint --required NAME,SYNOPSIS,DESCRIPTION,ENVIRONMENT tool.next.1
goroff render --format html -o tool.html tool.next.1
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

---
This reference and its examples are dedicated to the public domain under CC0 1.0 (`../LICENSE`).
