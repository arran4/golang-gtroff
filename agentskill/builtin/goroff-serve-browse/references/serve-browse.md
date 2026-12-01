# Serving and browsing contract v1

This recipe version is 1.0.0. It expects command-inventory schemaVersion 1 and capabilities `http-server`, `manlib-index`, `read-only-sandbox`, and `desktop-viewer-launcher`.

## Serve local manual directories

```sh
goroff serve --root ./man --listen 127.0.0.1:8080
goroff serve --root ./man/man1 --root ./man/man3 --theme dark --assets omit-fonts
```

- `--root` is required and repeatable; only files beneath explicit roots are indexed and served.
- `--listen` defaults to `127.0.0.1:8080`. Non-loopback bind addresses require `--allow-remote`.
- Bounds protect against oversized trees: `--max-pages` (default 10000, range 1..50000), `--max-total-bytes` (default 64 MiB), and `--max-file-bytes` (default 2 MiB).
- `--system-search` is disabled by default; when enabled, it probes `apropos`/`whatis` as a read-only search fallback.

## Optional desktop viewer (`goroff-view`)

```sh
goroff view --theme light --width 1000 tool.1
```

- `goroff view` forwards flags to the optional `goroff-view` binary (built from the separate `desktop/` module) and requires an available display environment.
- If `goroff-view` is not installed on `PATH` (or alongside `goroff`), `goroff view` exits nonzero without opening a window; use `goroff render --format html` or `goroff serve` in headless environments.
