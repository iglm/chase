#!/usr/bin/env python3
"""Fail CI if a new Go package under internal/ is unreachable from cmd/chase
and not explicitly listed in scripts/paquetes-experimentales.txt."""
import argparse
import os
import re
import sys
from collections import deque
from pathlib import Path

ALLOWLIST_PATH = Path("scripts/paquetes-experimentales.txt")


def find_packages() -> tuple[dict[str, set[str]], set[str]]:
    pkg_imports: dict[str, set[str]] = {}
    for root in ("cmd", "internal"):
        for dirpath, _, files in os.walk(root):
            gofiles = [f for f in files if f.endswith(".go") and not f.endswith("_test.go")]
            if not gofiles:
                continue
            pkg = dirpath.replace(os.sep, "/")
            imps: set[str] = set()
            for gf in gofiles:
                with open(os.path.join(dirpath, gf), encoding="utf-8", errors="ignore") as f:
                    txt = f.read()
                for m in re.findall(r'"github\.com/iglm/chase/([^"]+)"', txt):
                    if m != pkg:
                        imps.add(m)
            pkg_imports[pkg] = imps

    seen = {"cmd/chase"}
    q = deque(["cmd/chase"])
    while q:
        cur = q.popleft()
        for nxt in pkg_imports.get(cur, ()):
            if nxt not in seen and nxt in pkg_imports:
                seen.add(nxt)
                q.append(nxt)
    all_internal = {p for p in pkg_imports if p.startswith("internal/")}
    unreach = all_internal - seen
    return pkg_imports, unreach


def load_allowlist() -> set[str]:
    if not ALLOWLIST_PATH.exists():
        return set()
    out = set()
    for line in ALLOWLIST_PATH.read_text(encoding="utf-8").splitlines():
        s = line.split("#", 1)[0].strip()
        if s:
            out.add(s)
    return out


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--write", action="store_true", help="Write current unreachable packages to allowlist")
    args = ap.parse_args()

    _, unreach = find_packages()
    if args.write:
        header = (
            "# Paquetes internos actualmente no enlazados desde cmd/chase.\n"
            "# Gate: scripts/verificar-alcanzabilidad.py falla si aparece un\n"
            "# paquete huérfano nuevo sin cablearlo o declararlo aquí.\n"
        )
        body = "\n".join(sorted(unreach)) + ("\n" if unreach else "")
        ALLOWLIST_PATH.write_text(header + body, encoding="utf-8")
        print(f"Escritos {len(unreach)} paquetes en {ALLOWLIST_PATH}")
        return 0

    allow = load_allowlist()
    new_orphans = sorted(unreach - allow)
    stale_entries = sorted(allow - unreach)
    if new_orphans:
        print("ERROR: nuevos paquetes internos inalcanzables desde cmd/chase:", file=sys.stderr)
        for p in new_orphans:
            print("  -", p, file=sys.stderr)
        print("Conéctalos desde cmd/chase o añádelos con justificación en scripts/paquetes-experimentales.txt.", file=sys.stderr)
        return 1
    if stale_entries:
        print(f"AVISO: {len(stale_entries)} paquete(s) de la lista ya son alcanzables o fueron eliminados:")
        for p in stale_entries:
            print("  -", p)
    print(f"OK: 0 huérfanos nuevos ({len(unreach)} declarados en {ALLOWLIST_PATH})")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
