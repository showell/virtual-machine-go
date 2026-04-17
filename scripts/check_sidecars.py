#!/usr/bin/env python3
"""Check parity between source files and their .claude sidecars.

Every source file in a scanned directory should have a sibling
<basename>.claude file. Orphan sidecars (no matching source) are
also flagged. Exempt source filenames are listed explicitly.

Silent on success. On drift: prints what's missing / orphaned,
exits 1.

This is the bridge for the enumerate-and-bridge pattern applied
to documentation: sidecars describe decisions and flow, sources
encode the code, and a sidecar is stale unless its source is
still there.
"""
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent

# (directory_relative_to_repo_root, source_glob)
SCAN_PATHS = [
    (".",  "*.go"),
    ("ui", "*.html"),
]

# Source filenames (not stems) that explicitly do not need a sidecar.
EXEMPT_SOURCES: set[str] = set()


def check_dir(dir_path: Path, source_glob: str) -> list[str]:
    if not dir_path.exists():
        return [f"{dir_path}: scan directory missing"]

    sources = {
        p.stem for p in dir_path.glob(source_glob)
        if p.name not in EXEMPT_SOURCES
    }
    sidecars = {p.stem for p in dir_path.glob("*.claude")}

    missing = sorted(sources - sidecars)
    orphans = sorted(sidecars - sources)

    if not missing and not orphans:
        return []

    label = str(dir_path.relative_to(REPO_ROOT))
    if label == ".":
        label = "(repo root)"

    lines = []
    if missing:
        lines.append(f"{label}: source files without sidecars:")
        for stem in missing:
            lines.append(f"  {stem}{source_glob[1:]} (expected {stem}.claude)")
    if orphans:
        lines.append(f"{label}: orphan sidecars (no matching source):")
        for stem in orphans:
            lines.append(f"  {stem}.claude")
    return lines


def main() -> int:
    all_problems: list[str] = []
    for rel_dir, glob in SCAN_PATHS:
        all_problems.extend(check_dir(REPO_ROOT / rel_dir, glob))

    if not all_problems:
        return 0

    for line in all_problems:
        print(line)
    return 1


if __name__ == "__main__":
    sys.exit(main())
