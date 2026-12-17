#!/bin/sh
# Pruebas de instaladores P1 sin red: curl falso sirve un
# tarball local con su SHA256SUMS; HOME temporal. Verifica
# .desktop + icono en Linux, aviso PATH con la línea exacta,
# comando corto Termux (sintaxis y guarda no-Termux) y
# desinstalador que conserva la configuración.
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT INT TERM
export HOME="$TMP/home"
mkdir -p "$HOME" "$TMP/pkg/chase" "$TMP/fakebin" "$TMP/release"
printf '#!/bin/sh\necho chase-fake\n' > "$TMP/pkg/chase/chase"
chmod +x "$TMP/pkg/chase/chase"
cp "$ROOT/scripts/uninstall.sh" "$TMP/pkg/chase/"
cp "$ROOT/assets/icon/chase.png" "$TMP/pkg/chase/"
ARCH=$(uname -m)
case "$ARCH" in
  x86_64) LABEL=linux-amd64 ;; aarch64|arm64) LABEL=linux-arm64 ;;
  *) echo "arquitectura de prueba no soportada: $ARCH" >&2; exit 1 ;;
esac
tar -czf "$TMP/release/chase-$LABEL.tar.gz" -C "$TMP/pkg" chase
(cd "$TMP/release" && sha256sum "chase-$LABEL.tar.gz" > SHA256SUMS.txt)
cat > "$TMP/fakebin/curl" <<'FAKE'
#!/bin/sh
# curl falso: -w imprime la URL efectiva; -o copia el archivo.
out=""; url=""
while [ $# -gt 0 ]; do
  case "$1" in
    -o) out=$2; shift ;;
    -w) printf 'https://github.com/iglm/chase/releases/tag/v9.9.9'; exit 0 ;;
    -*) ;;
    *) url=$1 ;;
  esac
  shift
done
cp "$FAKE_RELEASE/$(basename "$url")" "$out"
FAKE
chmod +x "$TMP/fakebin/curl"
# PATH sin ~/.local/bin a propósito: debe salir el aviso exacto.
out=$(FAKE_RELEASE="$TMP/release" PATH="$TMP/fakebin:/usr/bin:/bin" SHELL=/bin/bash \
  sh "$ROOT/scripts/install.sh")
printf '%s\n' "$out" | grep -q 'Acceso directo creado'
printf '%s\n' "$out" | grep -q 'AVISO PATH'
printf '%s\n' "$out" | grep -q "export PATH=\"$HOME/.local/bin:\$PATH\""
printf '%s\n' "$out" | grep -q 'uninstall.sh'
[ -x "$HOME/.local/bin/chase" ]
DESKTOP="$HOME/.local/share/applications/chase.desktop"
[ -f "$DESKTOP" ]
grep -q '^\[Desktop Entry\]' "$DESKTOP"
grep -q "^Exec=\"$HOME/.local/bin/chase\" desktop" "$DESKTOP"
grep -q '^Icon=chase' "$DESKTOP"
[ -f "$HOME/.local/share/icons/hicolor/512x512/apps/chase.png" ]
# Con PATH correcto no hay aviso.
out=$(FAKE_RELEASE="$TMP/release" PATH="$TMP/fakebin:$HOME/.local/bin:/usr/bin:/bin" \
  sh "$ROOT/scripts/install.sh")
if printf '%s\n' "$out" | grep -q 'AVISO PATH'; then
  echo "aviso PATH indebido con PATH correcto" >&2; exit 1
fi
# Termux: sintaxis y guarda fuera de Termux.
sh -n "$ROOT/scripts/termux.sh"
if env -u TERMUX_VERSION sh "$ROOT/scripts/termux.sh" >"$TMP/termux.out" 2>&1; then
  # En un Termux real esto instalaría; en CI debe negarse.
  if [ ! -d /data/data/com.termux ]; then
    echo "termux.sh debio negarse fuera de Termux" >&2; exit 1
  fi
fi
grep -q 'Esto es para Termux' "$TMP/termux.out" || [ -d /data/data/com.termux ]
# Desinstalador: quita binario/enlace/.desktop, conserva config.
mkdir -p "$HOME/.config/chase"
printf 'CHASE_LANG=es\n' > "$HOME/.config/chase/chase.env"
sh "$ROOT/scripts/uninstall.sh" --yes >"$TMP/uninstall.out"
[ ! -e "$HOME/.local/bin/chase" ]
[ ! -d "$HOME/.local/share/chase" ]
[ ! -f "$DESKTOP" ]
[ -f "$HOME/.config/chase/chase.env" ]
grep -q 'se conservan' "$TMP/uninstall.out" || grep -q 'conservan' "$TMP/uninstall.out"
echo "instaladores tests ok"
