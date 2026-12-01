# How to convert, render, and serve documentation

## Convert existing HTML or man content

### HTML to canonical man source

```sh
gtroff convert --from html --to roff --strict -i docs.html -o tool.1
```

### Man source to HTML

```sh
gtroff convert --from roff --to html -i tool.1 -o tool.html
gtroff convert --from roff --to html --fragment --assets omit-fonts -i tool.1 -o fragment.html
```

`--strict` fails before writing if unsupported HTML tags, inline scripts/styles, or unmodeled roff constructs produce diagnostics.

## Render HTML or paginated PNG/JPEG previews

```sh
gtroff render --format html --theme dark -o tool.html tool.1
gtroff render --format png --width 1000 --page-height 1400 -o page.png tool.1
gtroff image generate --format jpg --quality 90 --single -o tool.jpg tool.1
```

- Multi-page image exports create `page-001.png`, `page-002.png`, etc., unless `--single` fits within `--max-height` and `--max-pixels`.
- Use `--section HEADING` or `--node ID` (from `gtroff ast`) to render only a targeted subtree.

## Serve and search a local man-page collection

```sh
gtroff serve --root ./man --listen 127.0.0.1:8080
```

`gtroff serve` builds a read-only in-memory index over the explicit `--root` directories and binds to loopback by default (`--allow-remote` is required for non-loopback addresses).

See [Conversion reference](convert.md), [HTML rendering](html.md), [Image rendering](images.md), and [HTTP server](serve.md).
