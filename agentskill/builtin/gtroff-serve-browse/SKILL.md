---
name: gtroff-serve-browse
description: Serve and search explicit local manual-page directories over read-only HTTP with gtroff serve, or launch the optional gtroff-view desktop viewer when installed. Use when browsing local man trees safely without shell execution.
license: CC0-1.0
metadata:
  version: "1.1.0"
  contract: "gtroff-serve-browse-v1"
---

Use `gtroff serve` (or the Go `manlib` package) to index, search, and serve explicit local manual-page directories over a read-only HTTP interface. Use `gtroff view` only when the optional `gtroff-view` desktop executable is separately installed.

Check `gtroff commands --format json` before invoking commands, and read [serve and viewer recipes](references/serve-browse.md) for bind policies, bounds, and safety guarantees.

- **Choose `gtroff serve`** for an in-process, read-only local HTTP documentation browser and search index over one or more `--root DIR` trees.
- **Keep local loopback binding** (`127.0.0.1:8080`, default) unless remote access is explicitly requested via `--allow-remote`.
- **Keep `--system-search` off** (default) unless probing system `apropos`/`whatis` binaries is explicitly desired.
- **Check `gtroff-view` availability** before recommending `gtroff view`: the core headless binary intentionally omits GUI dependencies and forwards `gtroff view` to an external `gtroff-view` binary.

`gtroff serve` never executes groff macros, writes to source directories, or scans implicit home/system paths without explicit flags.
