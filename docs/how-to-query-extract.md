# How to query and extract manual documentation

## Extract environment variables from a manual page

### CLI

```sh
goroff extract --format csv --fields term,description,file,line 'section[name="ENVIRONMENT"] definition' app.1
```

For streaming JSON records with source SHA-256 digests and headings:

```sh
goroff extract --format jsonl 'section[name="ENVIRONMENT"] definition' app.1
```

### Go

```go
set, err := source.Load(ctx, fsys, "app.1", source.Options{})
if err != nil {
	return err
}
sel, err := query.ParseSelector(`section[name="ENVIRONMENT"] definition`)
if err != nil {
	return err
}
report, err := extract.Select(ctx, set, sel, extract.Options{})
```

Read `rec.Term`, `rec.Description`, `rec.Source.Name`, `rec.Span.Start.Line`, and `rec.Source.Digest` from `report.Records`. Check `report.Complete` and `report.QueryComplete` before assuming all records were collected.

## Find documentation for an option

Match by exact option flag or substring:

```sh
goroff query --format text 'section[name="OPTIONS"] definition[term="--verbose"]' app.1
goroff query --format json 'definition[term^="--"]' app.1
```

To inspect the underlying syntax macro line rather than the semantic man projection:

```sh
goroff query --view syntax --format grep 'macro[macro=".B"][arg.0="--verbose"]' app.1
```

## Export structured records without losing provenance

- Use `--format json` when downstream consumers require `complete`, `queryComplete`, and `diagnostics`.
- Use `--format raw` to extract exact physical source bytes for a section or definition.
- Use `--root DIR` when resolving `.so`/`.mso` includes from a bounded directory, or `--no-includes` to leave include directives unexpanded.

See [Query reference](query.md) and [Extract reference](extract.md).
