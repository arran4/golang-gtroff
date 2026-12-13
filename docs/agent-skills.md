# Portable agent recipes

`gtroff skills` exposes static, versioned instructions for supported `gtroff`
workflows. These bundles are documentation and operational guidance, not runtime
plugins; installed commands and capabilities remain discoverable through
generated help and `gtroff commands --format json`.

## Bundled core skills

| Skill | Focus |
| --- | --- |
| `gtroff-author-convert` | Create canonical man pages, convert HTML/roff, and render HTML or PNG/JPEG |
| `gtroff-diff` | Semantic comparison, compact summaries, and unified source diffs |
| `gtroff-edit` | Source-preserving edits, dry-run previews, and guarded explicit writes |
| `gtroff-inspect-lint` | Syntax validation, ASTs, include graphs, feature analysis, and policy linting |
| `gtroff-query-extract` | Structural selectors, source-linked extraction records, and provenance |
| `gtroff-serve-browse` | Read-only local HTTP serving/search and optional `gtroff-view` launching |
| `gtroff-workflows` | Workflow selection, capability detection, and chained verification pipelines |

Build-dependent capabilities (such as Tengo scripting, excluded by `-tags noscripting`)
are only advertised by builds that actually include those backends.

```sh
gtroff skills list --format json
gtroff skills show gtroff-query-extract
gtroff skills show --format json gtroff-query-extract
gtroff help skills export
```

`list` reports `schemaVersion: 1`, name, version, description, and manifest SHA-256.
Text `show` writes `SKILL.md`; JSON `show` writes the complete deterministic manifest.
Neither command opens host files. Each bundle links only to its own `references/`
files; no vendor-specific UI files or invocation protocol are required.

## Explicit local export

Choose a parent directory yourself:

```sh
gtroff skills export --dir ./chosen-skills --format json gtroff-query-extract
```

This creates `./chosen-skills/<NAME>/` containing `SKILL.md`, `references/*.md`,
`LICENSE`, and `manifest.json`. Export is the explicit local installation mechanism;
there is no separate installer, remote marketplace, registration, implicit
home-directory discovery, or command execution. An agent reads the exported
entrypoint using its own supported loading mechanism.

Every existing destination is refused, including an identical bundle, file, or
symlink. Local customizations are preserved. To examine an updated recipe,
export to a fresh parent and compare it yourself. There is no overwrite flag.
Missing parent directories may be created; unknown names are rejected before any
filesystem mutation.

All files stage and sync in an owned sibling directory before one rename publishes
the bundle. Failure removes that owned staging directory where possible. Parent
directories may remain. Cancellation is checked before publication. This assumes
an exclusive writer and trusted local filesystem; it is not a concurrent
filesystem transaction or a promise of power-loss durability. A stdout failure
while printing the receipt can occur after a successful export. Inspect the
chosen destination before retrying; existing files remain protected.

Exit codes: `0` success, `1` existing destination, `2` invalid arguments/name/format,
`3` I/O, cancellation, or unavailable host export capability. Embedders must inject
`cli.Environment.ExportSkill` explicitly to permit filesystem exports; the
normal generated executable supplies `agentskill.Export`.

## Version and source contract

Each bundle version records `inventorySchema: 1`, any feature-specific schema
versions it requires, and the exact capability IDs checked against `cli.GetInventory()`.
The manifest uses `portable-skill-v1`, lists sorted authored-file lengths and SHA-256
hashes, and excludes its own bytes from that list. `list` hashes the entire manifest.
Export receipts also list `manifest.json`. Artifacts contain no host paths or
timestamps; only the receipt's directory reflects the chosen destination.

Project-owned skills share the canonical licence in `agentskill/LICENSE`.
The core and optional scripting bundles include its exact bytes as `LICENSE`
when exported; external bundles loaded through `LoadFS` keep their own files.
Original skill instructions and examples are dedicated under **CC0-1.0** (see [legal code](../agentskill/LICENSE)). This grant applies to the recipe content, not the Go implementation, GNU-derived materials or third-party works. The licence is also exported with each recipe.

## Go API

```go
bundle, err := agentskill.Lookup(agentskill.Name)
if err != nil {
	return err
}
if err := bundle.WriteFile(ctx, output, "SKILL.md"); err != nil {
	return err
}
receipt, err := agentskill.Export(ctx, agentskill.Name, chosenParent)
```

Import `github.com/arran4/golang-gtroff/agentskill`. `List`, `Lookup`, `LoadFS`, `LoadProjectFS`,
`Manifest`, `Files`, and `ReadFile` expose immutable snapshots through copied
slices/bytes. `WriteFile` only uses the supplied writer; an I/O failure can
retain a prefix. `Export` and `ExportBundle` are the sole filesystem operations.
Artifact paths must be relative clean slash paths; traversal, absolute paths, and
backslashes are rejected. Unknown bundle names cannot become filesystem paths.
Working external-package examples are in `agentskill/example_test.go`.
