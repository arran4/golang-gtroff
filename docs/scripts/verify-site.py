#!/usr/bin/env python3
"""Verify maintained docs/*.md relative links, staged Hugo content, and built subpath HTML."""
from __future__ import annotations

import argparse
import re
import sys
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urljoin, urlsplit

DOCS = Path(__file__).resolve().parents[1]
ROOT = DOCS.parent
CONTENT = DOCS / "content"
PUBLIC = DOCS / "public"
SUBPATH_PREFIX = "/golang-gtroff/"

MD_LINK = re.compile(r"\!?\[[^\]]*\]\(([^)\s]+)(?:\s+\"[^\"]*\")?\)")


class LinkParser(HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.links: list[str] = []

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        for name, value in attrs:
            if not value:
                continue
            if name in ("href", "src"):
                self.links.append(value)


def check_markdown_links() -> list[str]:
    errors: list[str] = []
    for md in sorted(DOCS.glob("*.md")):
        text = md.read_text(encoding="utf-8")
        in_fence = False
        for lineno, line in enumerate(text.splitlines(), 1):
            if line.strip().startswith("```"):
                in_fence = not in_fence
                continue
            if in_fence:
                continue
            for match in MD_LINK.finditer(line):
                target = match.group(1)
                path, _, _ = target.partition("#")
                if not path or path.startswith(("http:", "https:", "mailto:", "#")):
                    continue
                resolved = (md.parent / path).resolve()
                if not resolved.exists():
                    errors.append(f"{md.relative_to(ROOT)}:{lineno}: broken relative link {target!r}")
    return errors


def check_staged_links() -> list[str]:
    errors: list[str] = []
    for md in sorted(CONTENT.rglob("*.md")):
        text = md.read_text(encoding="utf-8")
        if not text.startswith("---\n"):
            errors.append(f"{md.relative_to(ROOT)}: missing YAML frontmatter")
        # Staged leaf pages (anything except _index.md) are served as <dir>/index.html.
        page_dir = md.parent if md.name == "_index.md" else md.parent / md.stem
        in_fence = False
        for lineno, line in enumerate(text.splitlines(), 1):
            if line.strip().startswith("```"):
                in_fence = not in_fence
                continue
            if in_fence:
                continue
            for match in MD_LINK.finditer(line):
                target = match.group(1)
                path, _, _ = target.partition("#")
                if not path or path.startswith(("http:", "https:", "mailto:", "#")):
                    continue
                dest = (page_dir / path).resolve()
                if not dest.is_relative_to(CONTENT.resolve()):
                    errors.append(f"{md.relative_to(ROOT)}:{lineno}: staged link escapes content: {target!r}")
                    continue
                # Valid if it resolves to <dest>.md, <dest>/_index.md, or a tracked directory under content.
                md_file = dest.with_suffix(".md")
                index_file = dest / "_index.md"
                if not (md_file.is_file() or index_file.is_file()):
                    errors.append(f"{md.relative_to(ROOT)}:{lineno}: broken staged Hugo link {target!r}")
    return errors


def resolve_public_path(url_path: str) -> Path | None:
    if url_path == "/golang-gtroff" or url_path == SUBPATH_PREFIX:
        candidate = PUBLIC / "index.html"
        return candidate if candidate.is_file() else None
    if not url_path.startswith(SUBPATH_PREFIX):
        return None
    rel = unquote(url_path[len(SUBPATH_PREFIX):]).lstrip("/")
    if not rel:
        candidate = PUBLIC / "index.html"
        return candidate if candidate.is_file() else None
    direct = PUBLIC / rel
    if direct.is_file():
        return direct
    if (direct / "index.html").is_file():
        return direct / "index.html"
    return None


def check_built_html() -> list[str]:
    if not PUBLIC.is_dir():
        return [f"built site directory missing: {PUBLIC}"]
    errors: list[str] = []
    html_files = sorted(PUBLIC.rglob("*.html"))
    if not html_files:
        return [f"no HTML files found in {PUBLIC}"]

    for html_file in html_files:
        rel_html = html_file.relative_to(PUBLIC).as_posix()
        base_url = f"https://arran4.github.io{SUBPATH_PREFIX}{rel_html}"
        parser = LinkParser()
        parser.feed(html_file.read_text(encoding="utf-8"))
        for raw in parser.links:
            if raw.startswith(("mailto:", "javascript:", "data:", "#")):
                continue
            resolved = urlsplit(urljoin(base_url, raw))
            if resolved.scheme in ("http", "https") and resolved.netloc != "arran4.github.io":
                continue
            if not resolved.path.startswith("/golang-gtroff"):
                errors.append(f"{rel_html}: internal link escapes subpath {SUBPATH_PREFIX}: {raw!r}")
                continue
            if resolve_public_path(resolved.path) is None:
                errors.append(f"{rel_html}: broken internal link {raw!r} -> {resolved.path}")
    return errors


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--staged-only", action="store_true", help="skip checking docs/public HTML output")
    args = parser.parse_args()

    errors = check_markdown_links() + check_staged_links()
    if not args.staged_only:
        errors.extend(check_built_html())
    if errors:
        for err in errors:
            print(f"ERROR: {err}", file=sys.stderr)
        return 1
    if args.staged_only:
        print("Verified Markdown sources and staged Hugo content")
    else:
        html_count = len(list(PUBLIC.rglob("*.html")))
        print(f"Verified Markdown sources, staged content, and {html_count} built HTML pages under {SUBPATH_PREFIX}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
