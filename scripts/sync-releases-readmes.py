#!/usr/bin/env python3
"""Synchronize release links, version, date, and real byte sizes across all README*.md files."""
import argparse
import json
import re
import subprocess
import sys
from pathlib import Path


def fmt_size(n: int) -> str:
    s = str(n)
    parts = []
    while s:
        parts.append(s[-3:])
        s = s[:-3]
    return " ".join(reversed(parts)) + " B"


def fetch_release(tag: str | None) -> tuple[str, str, dict[str, int]]:
    cmd = ["gh", "release", "view"]
    if tag:
        cmd.append(tag)
    cmd += ["--json", "tagName,publishedAt,assets"]
    raw = subprocess.check_output(cmd, text=True)
    data = json.loads(raw)
    t = data["tagName"]
    date = data["publishedAt"][:10]
    sizes = {a["name"]: int(a["size"]) for a in data["assets"]}
    return t, date, sizes


def update_readme(path: Path, tag: str, date: str, sizes: dict[str, int], check_only: bool) -> bool:
    orig = path.read_text(encoding="utf-8")
    text = orig
    ver_num = tag.lstrip("v")

    # Replace any Chase standalone download/tag links pointing at old versions
    # (never touch iglm/chase-os links).
    text = re.sub(
        r"(https://github\.com/iglm/chase/releases/download/)v0\.\d+(/)",
        rf"\g<1>{tag}\g<2>",
        text,
    )
    text = re.sub(
        r"(https://github\.com/iglm/chase/releases/tag/)v0\.\d+",
        rf"\g<1>{tag}",
        text,
    )
    # Update standalone Chase version references (keeping ChaseOS preloaded untouched).
    text = re.sub(
        r"(\[?Chase\s+)v0\.\d+\b(\]?)(?!\s+(?:precargado|preloaded))",
        lambda m: f"{m.group(1)}{tag}{m.group(2)}",
        text,
    )
    text = re.sub(
        r"(\[release\s+)v0\.\d+(\]\(https://github\.com/iglm/chase/releases/tag/)",
        rf"\g<1>{tag}\g<2>",
        text,
    )
    text = re.sub(
        r"(\|\s*\*\*Chase\*\*\s*\|\s*)v0\.\d+(\s*·\s*)\d{4}-\d{2}-\d{2}(\s*\|)",
        rf"\g<1>{tag}\g<2>{date}\g<3>",
        text,
    )
    # Update exact byte sizes in installer tables.
    for name, sz in sizes.items():
        new_sz = fmt_size(sz)
        text = re.sub(
            rf"(\[{re.escape(name)}\]\([^)]+\)\s*\|\s*)[\d ]+ B(\s*\|)",
            rf"\g<1>{new_sz}\g<2>",
            text,
        )

    changed = text != orig
    if changed and not check_only:
        path.write_text(text, encoding="utf-8")
    return changed


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--tag", help="Release tag (default: latest via gh)")
    ap.add_argument("--check", action="store_true", help="Exit non-zero if any README is out of sync")
    args = ap.parse_args()

    tag, date, sizes = fetch_release(args.tag)
    readmes = sorted(Path(".").glob("README*.md"))
    changed_files = []
    for p in readmes:
        if update_readme(p, tag, date, sizes, args.check):
            changed_files.append(p.name)

    if args.check:
        if changed_files:
            print(f"READMEs desfasados respecto a {tag}: {', '.join(changed_files)}", file=sys.stderr)
            return 1
        print(f"OK: {len(readmes)} READMEs sincronizados con {tag} ({date})")
        return 0

    print(f"Sincronizados con {tag} ({date}): {len(changed_files)}/{len(readmes)} modificados")
    for name in changed_files:
        print("  -", name)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
