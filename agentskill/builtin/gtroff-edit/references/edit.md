# Source-preserving edit contract v1

This recipe version is 1.1.1. It expects command-inventory schemaVersion 1, query schemaVersion 1, edit schemaVersion 1, and capabilities `source-backed-editing`, `stateless-query`, `selection-restrictions`, `in-memory-plans`, `explicit-guarded-output`, and `bounded-includes`.

## Preview and inspect changes first

```sh
gtroff edit --strict --dry-run --select 'section[name="ENVIRONMENT"]' --operation append-definition --term TOOL_CACHE --text 'Cache directory.' tool.1
gtroff edit --strict --dry-run --format json --select 'definition[term="TOOL_HOME"]' --operation replace-description --text 'Updated home.' tool.1
```

- `--dry-run` builds the full plan and verifies that the modified source reparses without introducing new parser or unresolved-include regressions, without writing to disk.
- `--format diff` prints unified source-review hunks with digest headers; escaped control or invalid bytes are not exact patch input. Use JSON or raw output when exact bytes matter; `--format json` outputs exact byte spans and base64-encoded before/after buffers (`schemaVersion: 1`); `--format raw` writes the full resulting physical source of `--source` (or root).

## Common operations

| Operation | Target selector | Key flags | Representation |
| --- | --- | --- | --- |
| `append-section` | `source[source-id=1]` / `document` | `--heading`, optional `--text` | Canonical `.SH` (literal escaped) |
| `append-paragraph` | `source` / `document` / `section` | `--text` | Canonical `.PP` (literal escaped) |
| `append-definition` | `section` / `subsection` | `--term`, `--text` | Canonical `.TP` (literal escaped) |
| `replace-description` | `definition` (semantic) | `--text`, optional `--rewrite` | Escaped literal body |
| `insert-before` / `insert-after` | any match | `--text` | Exact raw roff bytes |
| `replace-source` | any match | `--text` | Exact raw roff bytes |
| `find-replace-source` | any match | `--find`, `--text` | Exact raw byte replacement |
| `move-before` / `move-after` | any match | `--destination` | Exact raw slice relocation |
| `delete` | any match | (none) | Exact span removal |

## Restrictions, rewrites and included files

- Unrestricted edits require exactly one matching target; zero or multiple matches fail with exit `1` and leave the document unchanged. Use `--nth N`, `--range M:N`, `--first N`, or `--all` to authorize intentional selection counts (empty selections still fail). `--strict` rejects pre-existing and newly introduced source/include diagnostics independently of explicit multi-target restrictions. For `find-replace-source`, missing search text fails on a single target or when absent from every selected target; partial matches across an explicit multi-target selection patch matching spans and report `find-absent` diagnostics.
- `replace-description` returns an error if the existing description contains non-plain macros/escapes unless `--rewrite` is explicitly passed.
- Included `.so`/`.mso` files are read-only by default. Pass `--include-edits` only when editing included files is intentionally authorized; `--root DIR` confines include resolution.

## Explicit guarded writes

```sh
gtroff edit --strict -o tool.updated.1 --select 'definition[term="TOOL_HOME"]' --operation replace-description --text 'Updated home.' tool.1
gtroff edit --strict --in-place --select 'definition[term="TOOL_HOME"]' --operation replace-description --text 'Updated home.' tool.1
```

- `-o FILE` writes the updated root (or `--source NAME`) atomically to a new destination, refusing aliases of loaded input files.
- `--in-place` records SHA-256 digests and sizes of every loaded file before planning and refuses to commit if any file changed on disk concurrently.
- Batch edits can be supplied via `--commands commands.json` (`schemaVersion: 1`, `commands: [...]`, up to 64 KiB / 256 commands).
- Exit codes: `0` success, `1` selection/validation/rewrite-required/stale-guard rejection, `2` usage/flag error, `3` I/O/resource limit/cancellation.

---
This reference and its examples are dedicated to the public domain under CC0 1.0 (`../LICENSE`).
