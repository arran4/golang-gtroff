#!/usr/bin/env python3
"""Stage the maintained docs/*.md guides as structured Hugo Book content.

Do not commit the generated content; docs/*.md remains the only source of truth.
"""
from __future__ import annotations

import json
import re
from pathlib import Path

DOCS = Path(__file__).resolve().parents[1]
ROOT = DOCS.parent
CONTENT_DOCS = DOCS / "content" / "docs"
REPO_BLOB = "https://github.com/arran4/golang-gtroff/blob/main/"
REPO_TREE = "https://github.com/arran4/golang-gtroff/tree/main/"

# Link destinations in the original docs refer to other Markdown files or to
# repository sources. On the site, link local guides to their Hugo paths.
LINK = re.compile(r"(\!?\[[^\]]*\]\()([^)]+)(\))")

# Map known guides into logical navigation sections; unmapped docs/*.md fall
# back to "reference" alphabetically so independent branches integrate cleanly.
SECTION_ORDER: dict[str, list[str]] = {
    "getting-started": [
        "getting-started.md",
        "releasing.md",
    ],
    "tutorials": [
        "go-tutorials.md",
        "cli-tutorials.md",
        "diff-tutorial.md",
        "script-tutorial.md",
    ],
    "how-to": [
        "how-to-query-extract.md",
        "how-to-edit-validate.md",
        "how-to-convert-render.md",
        "workflows.md",
    ],
    "agents": [
        "agents.md",
        "agent-skills.md",
    ],
    "contributing": [
        "development.md",
        "generation.md",
        "scenarios.md",
        "documentation-site.md",
    ],
}


def build_placement(files: list[Path]) -> dict[str, tuple[str, int]]:
    placement: dict[str, tuple[str, int]] = {}
    for section, names in SECTION_ORDER.items():
        for weight, name in enumerate(names, 1):
            placement[name] = (section, weight * 10)
    ref_weight = 10
    for path in files:
        if path.name not in placement:
            placement[path.name] = ("reference", ref_weight)
            ref_weight += 10
    return placement


def link_target(
    target: str,
    source: Path,
    src_section: str,
    names: set[str],
    placement: dict[str, tuple[str, int]],
) -> str:
    path, sep, fragment = target.partition("#")
    if not path or path.startswith(("http:", "https:", "mailto:", "#", "/")):
        return target
    if path.endswith(".md") and Path(path).name in names and "/" not in path:
        dst_name = Path(path).name
        dst_section, _ = placement[dst_name]
        stem = Path(path).stem
        if dst_section == src_section:
            base = f"../{stem}/"
        else:
            base = f"../../{dst_section}/{stem}/"
        return base + (sep + fragment if sep else "")
    resolved = (source.parent / path).resolve()
    if resolved.is_relative_to(ROOT.resolve()):
        rel = resolved.relative_to(ROOT.resolve()).as_posix()
        if resolved.is_file():
            return REPO_BLOB + rel + (sep + fragment if sep else "")
        if resolved.is_dir():
            return REPO_TREE + rel + (sep + fragment if sep else "")
    return target


def main() -> None:
    files = sorted(DOCS.glob("*.md"))
    names = {p.name for p in files}
    placement = build_placement(files)

    sections = set(SECTION_ORDER.keys()) | {"reference"}
    for section in sections:
        dest = CONTENT_DOCS / section
        dest.mkdir(parents=True, exist_ok=True)
        for old in dest.glob("*.md"):
            if old.name != "_index.md":
                old.unlink()

    for source in files:
        section, weight = placement[source.name]
        dest = CONTENT_DOCS / section
        original = source.read_text(encoding="utf-8")
        heading = next(
            (m.group(1).strip() for line in original.splitlines() if (m := re.match(r"^# (.+)$", line))),
            source.stem,
        )
        rewritten = LINK.sub(
            lambda match: match.group(1)
            + link_target(match.group(2), source, section, names, placement)
            + match.group(3),
            original,
        )
        header = (
            "---\n"
            + "title: "
            + json.dumps(heading)
            + "\n"
            + f"weight: {weight}\n"
            + "---\n\n"
            + "<!-- Generated from docs/"
            + source.name
            + "; edit the source file. -->\n\n"
        )
        (dest / source.name).write_text(header + rewritten, encoding="utf-8")
    print(f"Staged {len(files)} maintained guides for Hugo across {len(sections)} sections")


if __name__ == "__main__":
    main()
