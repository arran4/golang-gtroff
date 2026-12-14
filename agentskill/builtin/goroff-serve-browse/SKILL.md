---
name: goroff-serve-browse
description: Serve and search explicit local manual-page directories over read-only HTTP with goroff serve, or launch the optional goroff-view desktop viewer when installed. Use when browsing local man trees safely without shell execution.
license: CC0-1.0
metadata:
  version: "1.2.0"
  contract: "goroff-serve-browse-v1"
---

Use `goroff serve` (or the Go `manlib` package) to index, search, and serve explicit local manual-page directories over a read-only HTTP interface. Use `goroff view` only when the optional `goroff-view` desktop executable is separately installed.

Check `goroff commands --format json` before invoking commands, and read [serve and viewer recipes](references/serve-browse.md) for bind policies, bounds, and safety guarantees.

- **Choose `goroff serve`** for an in-process, read-only local HTTP documentation browser and search index over one or more `--root DIR` trees.
- **Keep local loopback binding** (`127.0.0.1:8080`, default) unless remote access is explicitly requested via `--allow-remote`.
- **Keep `--system-search` off** (default) unless probing system `apropos`/`whatis` binaries is explicitly desired.
- **Check `goroff-view` availability** before recommending `goroff view`: the core headless binary intentionally omits GUI dependencies and forwards `goroff view` to an external `goroff-view` binary.

`goroff serve` never executes groff macros, writes to source directories, or scans implicit home/system paths without explicit flags.
