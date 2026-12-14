# Building and installing goroff

The headless command builds for Linux, Windows and macOS on amd64 and arm64. It uses bundled fonts and needs neither system groff nor CGO. Standard builds include pure-Go Tengo scripting (`goroff script` and `goroff script --repl`); compile with `-tags noscripting` if you need a binary without Tengo. The optional Linux desktop viewer (`goroff-view`) has its own build and display requirements.

Build from a checkout with Go 1.26 or newer:

```sh
go build -o goroff ./cmd/goroff
go build -tags noscripting -o goroff-noscripting ./cmd/goroff
go install ./cmd/goroff
```

## Release archives and packages

Check [GitHub Releases](https://github.com/arran4/golang-roff/releases) for available downloads. The packaging configuration produces headless archives and Debian, RPM, APK and Arch Linux packages. The Linux amd64/X11 viewer uses a separate archive.

Verify the downloaded archive against its release checksum before extracting it. For example (replace VERSION with the release version):

```sh
sha256sum --ignore-missing -c goroff_VERSION_checksums.txt
tar -xzf goroff_VERSION_linux_amd64.tar.gz
sudo install -m 0755 goroff /usr/local/bin/goroff
goroff version
```

On macOS use `shasum -a 256`; on Windows use PowerShell's `Get-FileHash -Algorithm SHA256` and extract the ZIP archive. macOS and Windows builds are not advertised as signed distributions.

Linux packages install the binary, manual pages, completion scripts, notices and example source.

```sh
sudo dpkg -i goroff_VERSION_linux_amd64.deb
man goroff-render
```

## Man pages and shell completions

```sh
goroff man > goroff.1
goroff man render > goroff-render.1
goroff completion bash > goroff.bash
goroff completion zsh > _goroff
goroff completion fish > goroff.fish
goroff completion powershell > goroff.ps1
```

Bash completions can be sourced directly. Zsh uses its usual `fpath`/compinit mechanism; Fish reads its completion directory and PowerShell can dot-source its script. Completions suggest commands, flags and filenames, not selector or flag-value enums.

## Developer candidate builds

The CI configuration is in `.github/workflows/ci.yaml`. GoReleaser builds candidates; the workflow publishes the verified assets for a version tag. Snapshot builds do not publish a release.

Use the GoReleaser version pinned in CI:

```sh
go mod tidy
go -C desktop mod tidy
go generate ./...
go test ./...
go test -tags noscripting ./...
goreleaser check
goreleaser release --snapshot --clean
go run ./cmd/releasecheck --dist dist --native
```

The release checker inspects archive contents, architecture, checksums, build metadata, source tarball presence, license notices (`LICENSE`, `LICENSES/GFDL-1.3.txt`, `LICENSES/MIT-Tengo.txt`, `LICENSE-Go-Fonts.txt`, `LICENSE-Go-Image.txt`), and native executable behaviour (`version`, `--help`, `validate`, `render`, `edit`, `diff`, `skills`, `commands`, `script`, and `script --repl`). The optional viewer uses `.goreleaser-view.yaml` and `dist-view/`:

```sh
goreleaser release --config .goreleaser-view.yaml --snapshot --clean
go run ./cmd/releasecheck --dist dist-view --viewer --native
```

To run the full multi-platform verification matrix on GitHub Actions **without** publishing a release, trigger a manual `workflow_dispatch` on `CI/CD` with `mode=full`. Publishing runs only for an immutable `vMAJOR.MINOR.PATCH[-prerelease]` tag reachable from `main` after maintainer approval, and uses explicit single-owner publication (`release` job gated by `release-ready`).

On Linux/X11, test the extracted viewer binary from the desktop module using Xvfb, xauth and xdotool:

```sh
cd desktop
CGO_ENABLED=0 xvfb-run -a -s '-screen 0 1600x1200x24 -nolisten tcp' go test ./cmd/goroff-view -run '^TestX11Executable$' -count=1 -gui-smoke -gui-binary /absolute/path/to/goroff-view
```

See [viewer requirements](viewer.md) and [licensing and attribution](licensing.md).
