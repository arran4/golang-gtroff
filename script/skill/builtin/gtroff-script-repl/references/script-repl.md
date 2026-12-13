# Conditional update and interactive review

The portable bundle is version 1.1.1, requiring the built-in batch and REPL
backends. `gtroff commands --format json` describes flags and reports whether
scripting is enabled or `-tags noscripting` disabled it. A read-only probe is:

```sh
printf 'print("Tengo ready")\n' | gtroff script -
```

Given a page containing `ENVIRONMENT` definitions, save as `update.tengo`:

```tengo
for definition in doc.definitions("ENVIRONMENT") {
    if definition.term == "TOOL_HOME" {
        definition.set_description("Directory for current tool data.")
    }
}
doc.emit(doc.preview())
```

```sh
gtroff script --allow-edits --in-place --dry-run update.tengo page.1
# After reviewing the preview and receiving authorization for these originals:
gtroff script --allow-edits --in-place update.tengo page.1
```

The script has no imports, filesystem, shell or network access. `--allow-edits`
permits memory changes. Batch `--in-place` commits changed captured originals
after successful execution/output and original-source checks. Includes require
`--include-edits` for mutation; select an explicit root when resolving includes.

```sh
gtroff script --repl --prompt=false --allow-edits page.1
```

Enter one cell per line:

```tengo
doc.sections()
doc.definitions("ENVIRONMENT")
doc.set_description("ENVIRONMENT", "TOOL_HOME", "Directory for current tool data.")
```

Enter `:diff` to review, `:status` to inspect authorization and `:quit` to leave
without writing. To commit originals, start with `--in-place` and explicitly use
`:commit`. For a copy, start with `--write-target copy.1` and call
`doc.write("copy.1")`; the target flag alone does not write.

New pages use `doc.create("new.1", "NEW", "1")`, `doc.add_section("NAME",
"new - demonstration")` and `doc.add_definition(section, term, description)`.
Raw fragments use `doc.append_roff("DESCRIPTION", ".PP\nExtra text.\n")`;
one leading newline in a multiline fragment is removed for convenience. For
exact byte transformations, use advanced `doc.edit` source operations instead.

Low-level maps remain useful for generic pipelines:

```tengo
doc.edit({selector:"definition", operation:"replace-description",
          text:"Shared description.", restrict:{all:true}})
```

Complex descriptions require explicit `{rewrite:true}`. That opts into canonical
replacement and may remove formatting within that description. Untouched source
bytes remain preserved. Failed selection/validation produces no partial batch
changes. REPL cells recover independently; a recovered error still affects exit
status. Exit classes are 0 success, 1 script/selection/capability, 2 usage, and
3 I/O/resource/cancellation. Source previews with escaped invalid/control bytes
are labeled as reviews, not applicable patches.

---
This reference and its examples are dedicated to the public domain under CC0 1.0 (`../LICENSE`).
