#!/bin/sh
# Compuerta de la página de descarga: todo archivo de release enlazado
# desde docs/descargar.html, docs/descargar.en.html y
# docs/assets/descargar.js debe existir de verdad en la última release
# de GitHub (HEAD sobre releases/latest/download/<archivo> = 200).
# Así la página nunca promete un instalador que la release no trae
# (p. ej. un APK que aún no existe).
#
# Uso: sh scripts/verificar-enlaces-descarga.sh [--sin-red]
#   --sin-red: solo coherencia interna (par ES/EN enlaza lo mismo y el
#   catálogo JS coincide con la tabla), sin tocar la red.
set -eu
cd "$(dirname "$0")/.."

BASE="https://github.com/iglm/chase/releases/latest/download/"
extrae() { grep -oh "$BASE[A-Za-z0-9._-]*" "$@" | sed "s|$BASE||" | sort -u; }

es=$(extrae docs/descargar.html)
en=$(extrae docs/descargar.en.html)
if [ "$es" != "$en" ]; then
  echo "ERROR: descargar.html y descargar.en.html no enlazan los mismos archivos" >&2
  echo "--- solo en ES o EN ---" >&2
  echo "$es
$en" | sort | uniq -u >&2
  exit 1
fi

# El catálogo JS (botón grande) debe estar cubierto por la tabla.
js=$(grep -oh '"chase[A-Za-z0-9._-]*"\|"SHA256SUMS.txt"' docs/assets/descargar.js | tr -d '"' | sort -u)
for f in $js; do
  echo "$es" | grep -qx "$f" || { echo "ERROR: $f está en el catálogo JS pero no en la tabla de la página" >&2; exit 1; }
done

n=$(echo "$es" | wc -l | tr -d ' ')
echo "Coherencia interna OK: $n archivos enlazados, par ES/EN idéntico."

if [ "${1:-}" = "--sin-red" ]; then
  echo "(--sin-red: no se verificó contra GitHub)"
  exit 0
fi

falla=0
for f in $es; do
  codigo=$(curl -sIL -o /dev/null -w '%{http_code}' --max-time 30 "$BASE$f" || echo 000)
  if [ "$codigo" = "200" ]; then
    echo "OK   $f"
  else
    echo "ERROR $f -> HTTP $codigo (no existe en la última release)" >&2
    falla=1
  fi
done
[ "$falla" -eq 0 ] || exit 1
echo "Todos los enlaces de descarga existen en la última release: $n/$n"
