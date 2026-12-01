# How to edit, author, and validate documentation

## Update a definition without rewriting the entire document

Run a `--dry-run` preview first:

```sh
goroff edit --dry-run --select 'definition[term="MYAPP_CACHE"]' \
  --operation replace-description \
  --text 'Updated cache directory.' app.1
```

Write to a new file (`-o`) or perform a digest-guarded replacement (`--in-place`):

```sh
goroff edit -o app.next.1 --select 'definition[term="MYAPP_CACHE"]' \
  --operation replace-description \
  --text 'Updated cache directory.' app.1
```

If the existing description uses complex formatting macros or inline escapes, `edit` exits `1` until you pass `--rewrite` explicitly. Untouched lines outside the patched byte range keep their original formatting, comments, and line endings.

## Generate a manual page programmatically

### Go (`author` package)

```go
page, err := author.NewManPage("MYAPP", "1", author.WithDate("2026-11-30"))
if err != nil {
	return err
}
_, err = page.AddSection("NAME", author.Paragraph("myapp - manage cache"))
_, err = page.AddSection("ENVIRONMENT", author.Definition("MYAPP_CACHE", "Cache directory."))
err = page.WriteRoff(out)
```

### CLI (`edit --create`)

```sh
goroff edit --create --title MYAPP --section 1 \
  --operation append-section --heading NAME --text 'myapp - manage cache' -o myapp.1
```

For small static pages with custom roff macros, writing the `.1` file directly is often simpler than using canonical generators.

## Validate and lint a documentation collection

```sh
goroff validate --strict man/*.1
goroff lint --required NAME,SYNOPSIS,DESCRIPTION --closed-world --root ./man man/*.1
```

- `validate` checks syntax and unknown requests/macros.
- `lint --closed-world` verifies manual cross-references against the supplied collection and enforces section/definition conventions.
- Use `--fail-on warning` or `--rules policy.json` in CI gates.

See [Edit reference](edit.md), [Authoring reference](author.md), and [Lint reference](lint.md).
