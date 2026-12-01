# Inspection, analysis and lint contract v1

This recipe version is 1.0.0. It expects command-inventory schemaVersion 1, analyze/lint schemaVersion 1, and capabilities `syntax-inspection`, `ast-export`, `source-graph`, `feature-analysis`, `structural-lint`, `bounded-includes`, and `source-provenance`.

## Syntax, AST and include provenance

```sh
goroff validate --strict --format json tool.1
goroff ast --format json --select section:ENVIRONMENT tool.1
goroff sources --root ./man --format json man/tool.1
```

- `--package man|ms|roff` selects the parser macro context (default `man`).
- `sources` resolves bounded local `.so`/`.mso` includes under the input directory or explicit `--root`. Pass `--no-includes` to record references without loading target files.
- `ast --select` accepts `node:ID`, `path:/0/1`, or `section:HEADING`.

## Feature analysis

```sh
goroff analyze --format json tool.1
goroff analyze --details --no-includes tool.1
goroff analyze --rules rules.json --format jsonl tool.1
```

- `analyze` classifies macros/requests/escapes as recognized, parsed, modeled, unsupported, or opaque without guessing semantics.
- JSONL output emits a summary envelope followed by individual finding envelopes (`schemaVersion: 1`).

## Collection linting and policy

```sh
goroff lint --required NAME,SYNOPSIS,DESCRIPTION --format json tool.1
goroff lint --closed-world --root ./man --format text man/*.1
goroff lint --rules policy.json --fail-on warning man/*.1
```

- `--enable` / `--disable` selectively toggle built-in rule IDs; `--required` enforces required section headings.
- `--closed-world` checks manual `.BR`/`.IR`/cross-references against the complete supplied document collection.
- `--fail-on` accepts `auto` (default), `error`, `warning`, `info`, or `never`.
- Exit codes:
  - `validate`, `ast`, `sources`, `analyze`: `0` clean/permissive, `1` strict diagnostics, `2` usage/rules error, `3` I/O/resource limit/cancellation.
  - `lint`: `0` passed threshold, `1` lint findings met `--fail-on` or `--strict` rejected diagnostics, `2` usage/policy config error, `3` I/O/resource limit/cancellation.
