#!/bin/sh
# Compuerta mecánica de versión (H5 de la auditoría 2026-12-16):
# buildinfo == ESTADO ES/EN == primera entrada de CHANGELOG ES/EN.
# Cero dependencias: sh + grep + sed. Falla ruidoso si divergen,
# para que la «foto honesta» no vuelva a quedarse 25 versiones atrás.
set -eu
cd "$(dirname "$0")/.."

ver=$(sed -n 's/.*Version = "\([0-9][0-9.]*\)".*/\1/p' internal/buildinfo/buildinfo.go | head -n 1)
[ -n "$ver" ] || { echo "ERROR: no leí Version en internal/buildinfo/buildinfo.go" >&2; exit 1; }

falla=0
chequea() { # archivo, patrón con la versión
  if ! grep -qF "$2" "$1"; then
    echo "ERROR: $1 no declara la versión $ver (busqué: $2)" >&2
    falla=1
  fi
}
chequea docs/ESTADO.md "Versión del código $ver"
chequea docs/ESTADO.md "Version = \"$ver\""
chequea docs/ESTADO.en.md "Code version $ver"
chequea docs/ESTADO.en.md "Version = \"$ver\""

for f in CHANGELOG.md CHANGELOG.en.md; do
  primera=$(grep -m 1 '^## \[' "$f" || true)
  case "$primera" in
    "## [$ver]"*) ;;
    *) echo "ERROR: la primera entrada de $f es '$primera', no [$ver]" >&2; falla=1 ;;
  esac
done

[ "$falla" -eq 0 ] || exit 1
echo "Versión coherente en buildinfo, ESTADO ES/EN y CHANGELOG ES/EN: $ver"
