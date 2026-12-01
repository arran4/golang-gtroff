# Tengo document programs

Start with [Automate a documentation update](script-tutorial.md), then use the
[complete function reference](script-reference.md) for argument types, return
values, selection errors, mutation and write authorization.

The optional `script/` module embeds the Tengo engine in pure Go. It
shares the existing stateless selectors, source sets, extraction records and
source-backed editor. It does not evaluate roff macros or install a plugin runtime.
The default core module remains independent of Tengo.

```sh
CGO_ENABLED=0 go -C script build -o ../gtroff ./cli
./gtroff script script/examples/inspect.tengo script/examples/environment.1
./gtroff script --allow-edits --in-place --dry-run script/examples/transform.tengo script/examples/environment.1
./gtroff script --allow-edits --write-target new.1 script/examples/create.tengo
```

The optional binary is self-contained; it requires no external script process.
It uses the shared CLI's documented flags-before-input convention. Its ordinary
query/extract/edit/render commands remain available. A core build exposes generated
`script` help/inventory but returns an explanatory backend-unavailable error
without opening inputs. These are unreleased development APIs/builds.

`SCRIPT [DOCUMENT]` names explicit inputs; at most one may be `-` for stdin.
Omitting DOCUMENT gives no current document, rather than silently consuming stdin.
Named documents share bounded local include resolution, `--root` and
`--no-includes`. Script modules/file imports stay disabled even when a document
root is authorized. Loaded includes are references, not macro execution.

## Document manipulation and element handles

Tengo owns program variables, functions, collections, and control flow.
For simple static manual pages, editing the roff source directly is simpler.
Use scripting when you need conditional transformations, loops across definitions,
bulk updates, or programmatic document generation.

The host exposes `doc` and `print(args...)`:

### Direct document functions

| Function | Behavior |
| --- | --- |
| `doc.create(name[, title, section])` or `doc.create(name, metaMap)` | Create a new in-memory man page (requires `--allow-edits`) |
| `doc.title()` / `doc.metadata()` | Read root `.TH` title or full metadata map |
| `doc.sections()` / `doc.section(heading)` / `doc.has_section(heading)` | List section handles, require one unique section, or check presence |
| `doc.definitions([section])` / `doc.definition([section,] term)` / `doc.has_definition([section,] term)` | List definition handles, require one unique definition, or check presence |
| `doc.paragraphs([section])` / `doc.select(selector[, view])` / `doc.select_one(selector[, view])` | Select paragraphs or arbitrary structural matches as element handles |
| `doc.add_section(heading[, text])` | Append a canonical `.SH` section (and optional `.PP`), returning its handle |
| `doc.add_paragraph([section,] text)` | Append an escaped literal `.PP` paragraph |
| `doc.add_definition(section, term, description)` | Append an escaped literal `.TP` definition, returning its handle |
| `doc.set_description([section,] term, text[, opts])` | Update a definition's description (`opts` accepts `{rewrite: true, all: true}`) |
| `doc.append_roff([section,] roff)` | Append a raw, unescaped roff fragment validated by reparse |
| `doc.insert_roff_before(target, roff)` / `doc.insert_roff_after(target, roff)` / `doc.replace_roff(target, roff)` | Insert or replace raw roff relative to a selector or element handle |
| `doc.find_replace_roff(target, find, replace[, opts])` | Replace exact raw byte substrings within matched spans |
| `doc.remove(target[, opts])` | Remove one unique element (or pass `{all: true}` / restriction map) |
| `doc.move_before(target, dest)` / `doc.move_after(target, dest)` | Relocate matched source spans |
| `doc.text([name])` / `doc.source([name])` / `doc.sources()` | Read extracted plain text, exact physical bytes, or sorted file names |
| `doc.preview([format])` | Review pending changes as unified line `"diff"` (default) or `"json"` bytes |
| `doc.changes()` / `doc.changed_files()` | Count or list files modified against the original baseline |
| `print(...)` / `doc.print(...)` / `doc.println(...)` | Stage readable text without quotes around ordinary strings |
| `doc.emit(strOrBytes)` / `doc.emit_json(data)` | Stage exact bytes or deterministic JSONL records |
| `doc.write([source,] destination)` | Stage an explicit file write intent (requires `--write-target`) |

### Element handles

Handles returned by `doc.section(...)`, `doc.definition(...)`, `doc.definitions(...)`, and `doc.select(...)` expose read-only fields (`kind`, `name`, `term`, `source`, `line`, `column`, `offset`, `end`, `raw`) and methods:

- All elements: `text()`, `data()` (JSON-safe metadata map), `remove()`, `insert_roff_before(roff)`, `insert_roff_after(roff)`, `replace_roff(roff)`, `move_before(target)`, `move_after(target)`.
- Sections: `definitions()`, `definition(term)`, `paragraphs()`, `add_paragraph(text)`, `add_definition(term, desc)`, `append_roff(roff)`.
- Definitions: `description()` (reads the live description without the term), `set_description(text[, opts])`.

Section and definition handles re-resolve by unique identity across additions, moves and description edits (so `home.set_description("New.")` followed by `home.description()` returns `"New."`, and loops updating `doc.definitions()` stay valid). Deletion, raw replacement and document creation invalidate existing handles; reselect afterward. This prevents an old handle from targeting a different, same-named element. Ambiguous identities fail explicitly. Generic handles from `doc.select(...)` become stale after any document mutation. Handle fields and `data()` retain selection-time metadata; methods read the current target.

```tengo
env := doc.section("ENVIRONMENT")
home := env.definition("TOOL_HOME")
home.set_description("Updated directory.")
print(home.description())
```

### Advanced low-level commands

The existing structural command interface remains available for machine-generated pipelines, alongside `doc.query(selector[, view])`, `doc.extract(selector, format)`, and `doc.quote(text)`:

```tengo
for match in doc.query("definition") {
    if match.term == "TOOL_HOME" {
        doc.edit({selector: "definition[term=" + doc.quote(match.term) + "]",
                  operation: "replace-description", text: "New directory."})
    }
}
doc.edit({selector: "source[source-id=1]", operation: "append-section",
          heading: "NOTES", text: "Added by a document program."})
doc.emit(doc.preview("diff"))
```

See [editor operations/policies](edit.md). Both direct helpers and `doc.edit`
require exactly one target by default and reject zero or multiple matches unless
an explicit `restrict` restriction is supplied. Explicit multi-target edits
emit `broadcast` diagnostics and retain repeated-source deduplication.
`--strict` rejects source diagnostics without restricting explicit collection
restrictions. `restrict` accepts one-based positive `nth`, inclusive
`from`/`to`, `firstN`, or boolean `all`; an explicit zero is invalid. Query arrays
are captured values, not live cursors. Requery after edits; old ordinals never
magically retarget an object. Every command evaluates its selector in the current
candidate snapshot. Conflicts, stale plans and invalid owners remain errors.

Raw operations use exact string bytes, including literal escaped bytes. Named
append/description operations accept escaped literal UTF-8 and are explicitly
canonical. A byte-valued argument where a string is required is rejected; use
native `string(bytes)` deliberately when source bytes are intended. New malformed
source fails rather than being normalized into valid replacement characters.
Existing malformed/unknown/opaque/comment/CRLF/invalid bytes can remain untouched.
Complex descriptions require explicit rewrite. Reparse uses captured files only.

## Staged output and explicit files

A program gets a private working snapshot. Until the complete program succeeds,
edits, emissions and write intents remain private. Compilation/runtime/capability/
resource failure returns no partially changed working object, output or requests.
On success, memory changes are available to the Go host; files remain untouched.

CLI `--write-target FILE` authorizes exactly that destination; the program must
also call `doc.write(FILE)` (or `doc.write(source, FILE)`). Merely granting the
capability does not write. A mismatched/duplicate destination is an error.
CLI `--in-place` explicitly commits changed named originals after successful
execution and output. It requires `--allow-edits`; new virtual documents and a
modified stdin root need a copy destination. These two output modes are exclusive.
`--dry-run` suppresses filesystem callbacks for either mode.

```tengo
doc.create("new.1", "NEW", "1")
doc.add_section("NAME", "new - demonstration")
doc.write("new.1")
```

The copy intent captures the current physical bytes. Later edits/create make
pending intents stale; they cannot silently export older content. Root filenames,
byte ownership and original-source hashes remain separate. The virtual initial
header is an in-memory baseline; `source()` exports the complete new document.

The CLI verifies all captured document and named-script input hashes/aliases and uses the existing
staging/sync/rename/rollback engine. Input aliases, symlinks, stale disk data and
invalid targets fail. Each replacement is atomic when the host supports it; the
group is not crash-atomic and exclusive writer access is required. Failed restores
retain recovery paths. Stream serialization must succeed before filesystem writes.
A filesystem commit error can follow successful program execution; inspect the
reported recovery state. [Guarded writing/retry details](edit.md) apply.

The library `Run` never acquires a file writer or executes these intents. A Go
host must authorize paths and enforce its storage policy separately. Its request
contains explicit captured Sources and optional loading error. Handle that error
before execution. `Working.WriteSource` and `Working.Commit` provide the existing
explicit writer/guard boundary after success. Complete
[external-package examples](../script/example_test.go) exercise the API.

## Bounds, cancellation and WebAssembly

Defaults are 64 KiB script source, 20000 tokens, syntactic nesting 128, 4096
constant objects, 100000 statement/block checkpoints, 100000 VM object-accounting
units, 1000 host calls, 16 MiB staged output/requests, and a one-second compile/
execution deadline. CLI source loading defaults to 8 MiB/100000 nodes/256
occurrences/depth 16. Query/extraction/edit calls retain their independent bounded
work/resource policies. Go Options can adjust documented limits within ceilings.

Execution bounds cover native loops, recursive function bodies and host calls.
`__gtroff_` identifiers are reserved. Step counters measure source-level
checkpoints, not exact VM instructions. Cancellation and deadlines are checked
cooperatively, including functions retained by a session. Runtime errors retain
original user source locations.
The pinned engine uses one-byte call/local/capture operands. Before execution,
the adapter rejects calls above 255 explicit arguments and conservatively limits
distinct identifiers across each function and its descendants to 255. Compiled
local/parameter and constant-index bounds are checked before VM execution. These
checks also apply to standalone `Run`; they do not depend on a REPL session.

This is not an OS sandbox or a hard heap/time quota. Stock Tengo object counting
does not charge every allocated byte; a controlled test creates a 1 MiB byte value
within ten accounting units. String/byte value maxima are process-global in the
engine; the library does not mutate them. A large native operation, recursion
through cyclic native values or a blocking host callback is not made safe merely
by a surrounding deadline. Do not expose this same-process interpreter as a
hostile-code security boundary. Capability denial prevents the exposed APIs from
performing unrestricted filesystem/network/shell/import operations.

Normal JSON serialization bounds depth/nodes/bytes and rejects cycles/functions.
JSON follows standard UTF-8 replacement for strings; byte values encode as base64.
Use byte emission/source output for exact original bytes. Runtime/timing stats
remain separate from emitted records. Exit codes are 0 success, 1 script/selection/
capability errors, 2 CLI usage, 3 input/output/resource/cancellation failure.

Interactive [persistent Tengo REPL sessions](script-repl.md) share this same API
with automatic expression display and `:diff` / `:status` controls.

Pinned engine documentation and packaging-time notice extraction (`script/internal/notice`)
are documented in the [optional module guide](../script/README.md). Root
licensing/provenance/publication gates remain unchanged.

## Portable scripting skill

The optional executable exposes `gtroff-script-repl` through `skills list`,
`skills show gtroff-script-repl`, and explicit
`skills export --dir ./chosen-skills gtroff-script-repl`. The core executable
does not advertise this bundle. Export preserves local skills by refusing every
existing destination. See [portable agent recipes](agent-skills.md).
