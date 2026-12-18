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
[ -n "${FAKE_CURL_FAIL:-}" ] && exit 7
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
# Termux idempotente arm64: instala con SHA, segunda corrida no
# re-descarga ni toca el binario, pkg no se llama si nada falta,
# arranque con wake-lock/límites, SHA malo no rompe lo instalado,
# sin red conserva, y no-arm64 se niega.
mkdir -p "$TMP/thome" "$TMP/tprefix" "$TMP/trelease" "$TMP/tpkg/chase"
cat > "$TMP/tpkg/chase/chase" <<'FAKECHASE'
#!/bin/sh
echo "chase-fake perfil=${CHASE_WASM_PERFIL:-} gomem=${GOMEMLIMIT:-} gogc=${GOGC:-} args=$*"
FAKECHASE
chmod +x "$TMP/tpkg/chase/chase"
cp "$ROOT/scripts/uninstall.sh" "$TMP/tpkg/chase/"
tar -czf "$TMP/trelease/chase-termux-android-arm64.tar.gz" -C "$TMP/tpkg" chase
(cd "$TMP/trelease" && sha256sum chase-termux-android-arm64.tar.gz > SHA256SUMS.txt)
cat > "$TMP/fakebin/uname" <<'FAKE'
#!/bin/sh
echo "${FAKE_ARCH:-aarch64}"
FAKE
cat > "$TMP/fakebin/pkg" <<'FAKE'
#!/bin/sh
echo "pkg $*" >> "$PKG_LOG"
FAKE
cat > "$TMP/fakebin/termux-wake-lock" <<'FAKE'
#!/bin/sh
echo lock >> "$WAKE_LOG"
FAKE
cat > "$TMP/fakebin/termux-wake-unlock" <<'FAKE'
#!/bin/sh
echo unlock >> "$WAKE_LOG"
FAKE
chmod +x "$TMP/fakebin/uname" "$TMP/fakebin/pkg" \
  "$TMP/fakebin/termux-wake-lock" "$TMP/fakebin/termux-wake-unlock"
run_termux() {
  env TERMUX_VERSION=0.118.0 HOME="$TMP/thome" PREFIX="$TMP/tprefix" \
    FAKE_RELEASE="$TMP/trelease" PKG_LOG="$TMP/pkg.log" \
    PATH="$TMP/fakebin:/usr/bin:/bin" "$@" sh "$ROOT/scripts/termux.sh"
}
out=$(run_termux CHASE_TERMUX_BOOT=1)
printf '%s\n' "$out" | grep -q 'instalado y verificado'
printf '%s\n' "$out" | grep -q 'chase-arranque'
[ -x "$TMP/tprefix/bin/chase" ]
[ -x "$TMP/tprefix/bin/chase-arranque" ]
[ -x "$TMP/thome/.termux/boot/chase.sh" ]
grep -q '^v9.9.9 [0-9a-f]\{64\}$' "$TMP/thome/.local/share/chase/.termux-instalado"
[ ! -e "$TMP/pkg.log" ]
# Segunda corrida: ya estaba, binario intacto (centinela queda).
printf '# centinela-idempotente\n' >> "$TMP/thome/.local/share/chase/chase"
out=$(run_termux)
printf '%s\n' "$out" | grep -q 'ya estaba instalado'
grep -q 'centinela-idempotente' "$TMP/thome/.local/share/chase/chase"
[ ! -e "$TMP/pkg.log" ]
# Arranque: wake-lock, límites de celular, wake-unlock al salir.
: > "$TMP/wake.log"
out=$(WAKE_LOG="$TMP/wake.log" PATH="$TMP/fakebin:/usr/bin:/bin" \
  "$TMP/tprefix/bin/chase-arranque" hola)
printf '%s\n' "$out" | grep -q 'perfil=celular gomem=384MiB gogc=50 args=hola'
[ "$(cat "$TMP/wake.log")" = "lock
unlock" ]
# SHA que no coincide (forzando): se niega y lo instalado queda.
printf 'x' >> "$TMP/trelease/chase-termux-android-arm64.tar.gz"
if run_termux CHASE_TERMUX_FORCE=1 >"$TMP/termux-sha.out" 2>&1; then
  echo "termux.sh debio negarse con SHA-256 malo" >&2; exit 1
fi
grep -q 'SHA-256 no coincide' "$TMP/termux-sha.out"
grep -q 'centinela-idempotente' "$TMP/thome/.local/share/chase/chase"
# Sin red con Chase instalado: conserva y sale bien.
out=$(run_termux FAKE_CURL_FAIL=1)
printf '%s\n' "$out" | grep -q 'conservo el Chase ya instalado'
# No-arm64: se niega aunque sea Termux.
if run_termux FAKE_ARCH=x86_64 >"$TMP/termux-arch.out" 2>&1; then
  echo "termux.sh debio negarse fuera de arm64" >&2; exit 1
fi
grep -q 'solo arm64' "$TMP/termux-arch.out"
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
