# Documentation website

The [gtroff documentation site](https://arran4.github.io/golang-gtroff/) uses Hugo Book. The original guides in `docs/*.md` are the single source of truth; the staging script places each guide into its navigation section (`getting-started`, `tutorials`, `how-to`, `agents`, `reference`, or `contributing`) and rewrites relative links. Edit `docs/*.md` or `docs/content/**/_index.md` rather than staged output files.

## Preview and verify locally

Use Hugo extended (CI pins `0.169.0`).

```sh
git submodule update --init --recursive
python3 docs/scripts/stage-docs.py
hugo --source docs --minify --baseURL 'https://arran4.github.io/golang-gtroff/'
python3 docs/scripts/verify-site.py
```

Output is written to `docs/public/`. For local browsing use `hugo --source docs server`.

GitHub Pages builds and checks links via `.github/workflows/pages.yml` and deploys eligible pushes to public `main`.
