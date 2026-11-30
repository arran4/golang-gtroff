# Tengo function reference

Start with the [scripting tutorial](script-tutorial.md). These functions are
provided by the optional Tengo build in batch scripts and persistent sessions.
They operate on one working document with its captured include files.

## Parameters, results and errors

`heading` is an exact section name; `term` is an exact definition term. `text`
is literal UTF-8 text escaped for roff by authoring helpers. `roff` is an unescaped
fragment; its helpers remove one initial LF or CRLF, and appends ensure line
boundaries. `selector` uses the [structural selector grammar](query.md).
`target` and `destination` accept a selector string or a real element handle.
`view` is `"semantic"` (default) or `"syntax"`. `name` is a captured physical source
name, defaulting to the root where optional. All strings are Tengo strings;
convert byte arrays deliberately with native `string(bytes)` when appropriate.

Read functions require no edit or write authorization. Except `create`, functions
that inspect a document require a current document. Named singular lookup and
ordinary mutations require one target; zero or multiple matches fail. Collection
lookups return arrays, including an empty array. Presence checks return true
when at least one match exists and do not establish uniqueness.

Mutation functions require `--allow-edits` (Go `AllowEdits`) and change memory
only. Unless a row says otherwise, their result is an integer **source patch
count**, not a count of semantic differences. A move can produce two patches.
New section/definition helpers return a handle to the appended element.

`opts` accepts one explicit restriction: `{all:true}`, `{nth:1}`, `{from:1,to:3}`
or `{firstN:2}`. Indices are one-based. A standalone `{rewrite:true}` authorizes
canonical replacement of a complex description and still requires a unique
target. Explicit all/range/firstN makes a collection operation intentional;
`--strict` still requires exactly one match and rejects diagnostics. Unknown
options, conflicting restrictions and invalid argument counts/types fail.

Errors include invalid argument/selector, no current document, missing or
ambiguous selection, stale handle, denied capability, invalid replacement,
description requiring rewrite, and resource/cancellation failure. Go callers
can classify the `script`/`edit`/`query` error identities. Tengo reports an
execution error with source position; it has no host exception recovery API.
Failed batch programs publish no edits, output or write intents. Failed REPL
cells restore prior variables, document, handle validity and staged output.

## Inspection and selection

All rows below are read-only and require no authorization.

| Signature | Parameters and return value | Example / selection behavior |
| --- | --- | --- |
| `doc.title()` | Root `.TH` title string | `print(doc.title())` |
| `doc.metadata()` | Map with `title`, `section`, `date`, `source`, `manual` strings | `print(doc.metadata().section)` |
| `doc.text([name])` | Extracted plain text string for a captured source | `print(doc.text())`; unknown source produces no records |
| `doc.source([name])` | Exact physical source byte array | `doc.emit(doc.source())`; unknown name fails |
| `doc.sources()` | Sorted array of physical source name strings | `doc.emit_json(doc.sources())` |
| `doc.sections()` | Section handle array | `for s in doc.sections() { print(s.name) }` |
| `doc.section(heading)` | One section handle | `doc.section("ENVIRONMENT")`; requires one match |
| `doc.has_section(heading)` | Presence boolean | `if !doc.has_section("NOTES") { /* create it */ }` |
| `doc.definitions([heading])` | Definition handle array, optionally restricted to named sections | `doc.definitions("ENVIRONMENT")`; collections include all matching sections |
| `doc.definition(term)` / `doc.definition(heading, term)` | One definition handle | `doc.definition("ENVIRONMENT", "TOOL_HOME")`; requires one match |
| `doc.has_definition(term)` / `doc.has_definition(heading, term)` | Presence boolean | `doc.has_definition("TOOL_HOME")` |
| `doc.paragraphs([heading])` | Paragraph handle array, optionally within named sections | `doc.paragraphs("DESCRIPTION")` |
| `doc.select(selector[, view])` | Handle array for arbitrary structural matches | `doc.select("section[name=ENVIRONMENT] definition")` |
| `doc.select_one(selector[, view])` | Exactly one handle | `doc.select_one("definition[term=TOOL_HOME]")` |
| `doc.query(selector[, view])` | Snapshot record array: `index`, `kind`, `name`, `term`, `text`, `raw` bytes, `source`, `digest`, `line`, `column`, `offset`, `end` | `doc.emit_json(doc.query("definition")[0])`; requery after edits |
| `doc.extract(selector, format)` | Formatted extraction byte array; formats follow [extraction](extract.md) | `doc.emit(doc.extract("definition", "jsonl"))` |
| `doc.quote(text)` | A safely quoted selector value string | `"definition[term=" + doc.quote(term) + "]"` |
| `doc.changes()` | Number of physical files changed against baseline | `print(doc.changes())` |
| `doc.changed_files()` | Array of changed physical source name strings | `doc.emit_json(doc.changed_files())` |
| `doc.preview([format])` | Source line diff bytes (`"diff"`, default) or exact-byte JSON preview (`"json"`) | `doc.emit(doc.preview())`; output/work limits apply |

## Creation and mutation

Every row requires edit authorization. File writes need a separate explicit
operation described in the next table. Existing source/model validation and
included-file ownership checks also apply.

| Signature | Parameters and return value | Example / extra errors |
| --- | --- | --- |
| `doc.create(name)` | New virtual man page with empty metadata; returns `undefined` | `doc.create("new.1")` |
| `doc.create(name, title, section)` | New page with literal title and manual section; returns `undefined` | `doc.create("new.1", "NEW", "1")` |
| `doc.create(name, metadata)` | Metadata map with optional string keys `title`, `section`, `date`, `source`, `manual`; returns `undefined` | `doc.create("new.1", {title:"NEW",section:"1"})`; refuses to discard a created or dirty document |
| `doc.add_section(heading[, text])` | Append canonical section and optional paragraph; returns its handle | `doc.add_section("NOTES", "Extra information.")` |
| `doc.add_paragraph(text)` / `doc.add_paragraph(heading, text)` | Append literal paragraph to root or a unique section; returns patch count | `doc.add_paragraph("DESCRIPTION", "Use a configuration file.")` |
| `doc.add_definition(heading, term, text)` | Append literal definition to a unique section; returns new handle | `doc.add_definition("ENVIRONMENT", "TOOL_HOME", "Data directory.")` |
| `doc.set_description(term, text[, opts])` / `doc.set_description(heading, term, text[, opts])` | Replace literal definition description; returns patch count | `doc.set_description("TOOL_HOME", "New data directory.")`; complex descriptions need `{rewrite:true}` |
| `doc.remove(target[, opts])` | Delete selected source spans; returns patch count | `doc.remove("definition[term=OLD]")`; use `{all:true}` for deliberate bulk deletion |
| `doc.move_before(target, destination)` / `doc.move_after(target, destination)` | Move selected source to a unique destination; returns patch count | `doc.move_before("definition[term=B]", "definition[term=A]")`; overlap/ownership constraints apply |
| `doc.append_roff(roff)` / `doc.append_roff(heading, roff)` | Append raw fragment to root or a unique section; returns patch count | `doc.append_roff("DESCRIPTION", ".PP\nExtra text.\n")` |
| `doc.insert_roff_before(target, roff)` / `doc.insert_roff_after(target, roff)` | Insert raw fragment around target; returns patch count | `doc.insert_roff_before("section[name=NOTES]", ".PP\nNotice.\n")` |
| `doc.replace_roff(target, roff)` | Replace exact selected span with a raw fragment; returns patch count | `doc.replace_roff("paragraph[text*=Old]", "New text.\n")` |
| `doc.find_replace_roff(target, find, replacement[, opts])` | Replace nonempty exact byte substring within selected spans; returns patch count | `doc.find_replace_roff("source", "old/path", "new/path")` |
| `doc.edit(command)` | Advanced [editor command map](edit.md); returns patch count | `doc.edit({selector:"definition", operation:"replace-description",text:"Shared.",restrict:{all:true}})`; retains the advanced editor's non-strict broadcast/no-match diagnostics |

Raw replacement/deletion invalidates existing handles, even if a later element
has the same name. `doc.select` generic handles are snapshot-scoped and become
stale after any edit. Named section/definition handles survive additions, moves
and description edits while identity remains unique. An ambiguous target after
an edit fails instead of silently retargeting. Reselect after destructive edits.

## Output and publication

These functions return `undefined` and do not mutate document content.

| Signature | Behavior / authorization |
| --- | --- |
| `print(values...)` / `doc.println(values...)` | Stage readable values separated by spaces and followed by one newline. Ordinary strings are unquoted. No write authorization needed. |
| `doc.print(values...)` | Same readable output without an added final newline. |
| `doc.emit(stringOrBytes)` | Stage exact bytes without an added newline. Use `doc.source()` for source fidelity. |
| `doc.emit_json(value)` | Stage deterministic JSON plus LF; byte arrays encode as base64. Cycles/functions are errors; strings follow standard UTF-8 replacement rules. |
| `doc.write(destination)` / `doc.write(name, destination)` | Capture root or named source bytes as a write intent. Requires `--write-target destination` / Go `AllowWriteRequests`; it does not itself change host files. Empty/duplicate destinations, unavailable names and edits after a staged write fail. |

Read-only output is staged transactionally too. Output limits include automatic
REPL display. A failing display conversion rolls back the entire cell. REPL
expressions are evaluated once and displayed only after successful execution;
batch programs require explicit printing. Collections display headings or
term/description rows. Exact-byte output and JSON remain separate contracts.

Batch `--in-place` commits original-file changes after success and output. REPL
`--in-place` grants only an explicit `:commit`. `--dry-run` calls no filesystem
writer and does not acknowledge original baselines. Hosts must implement guarded
publication; retrying `Publish` must not reevaluate a successful program.

## Element methods and fields

Selection-time read-only fields are `kind`, `name`, `term`, `source`, `line`,
`column`, `offset`, `end`, and exact `raw` bytes. Methods perform live resolution;
`data()` retains snapshot metadata for machine records. Mutation methods require
edit authorization and follow the same validation and stale-handle rules.

| Receiver / signature | Return / behavior |
| --- | --- |
| Every element: `text()` | Current projected text string |
| Every element: `data()` | JSON-safe selection-time metadata map |
| Every element: `remove()` | Patch count; invalidates old handles |
| Every element: `insert_roff_before(roff)`, `insert_roff_after(roff)`, `replace_roff(roff)` | Patch count; raw fragment rules above |
| Every element: `move_before(destination)`, `move_after(destination)` | Patch count; unique destination required |
| Section: `definitions()`, `paragraphs()` | Arrays of descendant handles |
| Section: `definition(term)` | Exactly one descendant definition handle |
| Section: `add_paragraph(text)`, `append_roff(roff)` | Patch count |
| Section: `add_definition(term, description)` | Newly appended definition handle |
| Definition: `description()` | Current description string without term or trailing line endings |
| Definition: `set_description(text[, opts])` | Patch count; explicit rewrite policy applies |

```tengo
env := doc.section("ENVIRONMENT")
home := env.definition("TOOL_HOME")
home.set_description("Updated directory.")
print(home.description())
```

Runtime controls are listed in [persistent sessions](script-repl.md). Bounds,
same-process limitations and packaging attribution are in [scripting](script.md).
