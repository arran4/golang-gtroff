# Authoring, conversion and rendering contract v1

This recipe version is 1.0.0. It expects command-inventory schemaVersion 1, edit schemaVersion 1, and the capabilities `source-backed-editing`, `html-to-roff`, `roff-to-html`, `semantic-normalization`, `html-export`, `png-export`, and `jpeg-export`.

## Create a canonical man page

Bootstrap an in-memory man page and inspect or write it explicitly:

```sh
goroff edit --create --title MYTOOL --section 1 --operation append-section --heading NAME --text 'mytool - summary' --format raw
goroff edit --create --title MYTOOL --section 1 --operation append-section --heading NAME --text 'mytool - summary' -o mytool.1
```

For programmatic Go generation, prefer `author.NewManPage(title, section)` with `AddSection`, `AddParagraph`, `AddDefinition`, `Preformatted`, and `WriteRoff`. When extending an existing page by hand with complex custom macros, direct source editing is simpler than canonical generators.

## Convert between HTML and man source

```sh
goroff convert --from html --to roff -i page.html -o page.1
goroff convert --from roff --to html -i page.1 -o page.html
goroff convert --from roff --to html --fragment --assets omit-fonts -i page.1 -o fragment.html
```

- Flags precede positional arguments in `goroff`. For `convert`, use `-i` and `-o` (`-` means stdin/stdout).
- Pass `--strict` to fail if unsupported HTML tags or unmodeled roff constructs emit conversion diagnostics.
- Semantic HTML<->roff conversion normalizes supported document structures; it does not promise byte-for-byte round-tripping of arbitrary CSS, scripts, or low-level troff registers.

## Render HTML and paginated images

```sh
goroff render --format html --theme light -o page.html page.1
goroff render --format html --section ENVIRONMENT --fragment -o env.html page.1
goroff render --format png --width 1000 --page-height 1400 -o page.png page.1
goroff image generate --format jpg --quality 90 --single -o page.jpg page.1
```

- Multi-page image output writes numbered pages (for example `page-1.png`, `page-2.png`) unless `--single` is set and fits within `--max-height` / `--max-pixels`.
- Use `--assets omit-fonts` to omit embedded Go fonts from HTML when external styling is desired, or `--font-regular` / `--font-bold` / `--font-italic` / `--font-mono` with explicit local font files.
- Use `--node ID` (from `goroff ast`) or `--section HEADING` to render a single subtree instead of the full document.

## Exit codes and safety

- `0`: completed within bounds.
- `1`: `--strict` rejected conversion, semantic, or render diagnostics.
- `2`: invalid CLI arguments, theme, asset policy, or dimensions.
- `3`: I/O, resource ceiling exceeded, or cancellation.
- Output files via `-o` are written atomically and never overwrite loaded source inputs implicitly.
