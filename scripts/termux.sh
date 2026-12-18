#!/bin/sh
# Chase en Termux (Android arm64) con UN comando corto:
#   curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh | sh
#
# Idempotente: correrlo dos veces deja lo mismo. Si ya está la
# última versión (marcador tag+SHA-256 en
# ~/.local/share/chase/.termux-instalado) no re-descarga ni toca
# el binario; sin red y con Chase ya instalado, conserva lo que
# hay y sale bien. Solo instala dependencias que falten, verifica
# el SHA-256 del asset arm64 contra SHA256SUMS.txt de la misma
# release (sin checksum válido no instala nada, y un fallo nunca
# deja un chase a medias: la versión anterior queda intacta).
# Deja además `chase-arranque`: wake-lock + límites de celular
# (perfil Wasm celular, GOMEMLIMIT/GOGC suaves) y wake-unlock al
# salir. Sin root. Guía ColorOS/Reno7: docs/termux-reno7-coloros.md
# Forzar reinstalación: CHASE_TERMUX_FORCE=1 · Arranque al
# encender con Termux:Boot: CHASE_TERMUX_BOOT=1
set -eu
REPO="iglm/chase"
ASSET="chase-termux-android-arm64.tar.gz"
if [ -z "${TERMUX_VERSION:-}" ] && [ ! -d /data/data/com.termux ]; then
  echo "Esto es para Termux en Android. En Linux/macOS usa:"
  echo "  curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh"
  exit 1
fi
case "$(uname -m)" in
  aarch64|arm64) ;;
  *) echo "Termux en $(uname -m) no tiene instalador Chase (solo arm64)."; exit 1 ;;
esac
DEST="${CHASE_HOME:-$HOME/.local/share/chase}"
BIN_DIR="${PREFIX:-$HOME/../usr}/bin"
MARKER="$DEST/.termux-instalado"
mkdir -p "$DEST" "$BIN_DIR"

# Escribe stdin en $1 solo si el contenido cambia (idempotente:
# segunda corrida no toca mtime ni duplica nada).
escribir_si_cambia() {
  _dest=$1
  _tmp="$_dest.tmp.$$"
  cat > "$_tmp"
  if [ -f "$_dest" ] && cmp -s "$_tmp" "$_dest"; then
    rm -f "$_tmp"
  else
    mv "$_tmp" "$_dest"
  fi
  chmod +x "$_dest"
}

# chase-arranque: wake-lock mientras Chase vive, límites de
# celular y wake-unlock al salir (también con Ctrl-C).
instalar_arranque() {
  escribir_si_cambia "$BIN_DIR/chase-arranque" <<EOF
#!/bin/sh
# Arranque de Chase en Termux: wake-lock + límites de celular.
# Uso: chase-arranque [argumentos de chase]  (sin argumentos: chat)
export CHASE_WASM_PERFIL="\${CHASE_WASM_PERFIL:-celular}"
export GOMEMLIMIT="\${GOMEMLIMIT:-384MiB}"
export GOGC="\${GOGC:-50}"
_wake=0
if command -v termux-wake-lock >/dev/null 2>&1; then
  if termux-wake-lock; then _wake=1; else echo "Aviso: termux-wake-lock falló; ColorOS puede dormir a Chase." >&2; fi
else
  echo "Aviso: falta termux-wake-lock (instala Termux:API); ColorOS puede dormir a Chase." >&2
fi
_unlock() {
  if [ "\$_wake" = 1 ]; then
    _wake=0
    termux-wake-unlock 2>/dev/null || true
  fi
}
trap _unlock EXIT
trap 'exit 130' INT TERM
"$DEST/chase" "\$@"
_st=\$?
exit "\$_st"
EOF
  if [ "${CHASE_TERMUX_BOOT:-}" = 1 ]; then
    mkdir -p "$HOME/.termux/boot"
    escribir_si_cambia "$HOME/.termux/boot/chase.sh" <<EOF
#!/bin/sh
# Termux:Boot: Chase vivo al encender (scheduler con wake-lock).
# Si tu Chase es bot de Telegram, cambia -scheduler por -telegram.
exec "$BIN_DIR/chase-arranque" -scheduler
EOF
  fi
}

ya_instalado() {
  [ -x "$DEST/chase" ] && [ -f "$MARKER" ]
}

conservar_y_salir() {
  instalar_arranque
  ln -sf "$DEST/chase" "$BIN_DIR/chase"
  echo "$1"
  echo "Arranca con:  chase-arranque        (wake-lock + límites de celular)"
  exit 0
}

# Dependencias mínimas, solo las que falten.
PKGS=""
command -v curl >/dev/null 2>&1 || PKGS="$PKGS curl"
command -v tar >/dev/null 2>&1 || PKGS="$PKGS tar"
command -v sha256sum >/dev/null 2>&1 || PKGS="$PKGS coreutils"
if [ -n "$PKGS" ]; then
  echo "Preparando Termux (faltan:$PKGS)..."
  # shellcheck disable=SC2086
  pkg install -y $PKGS
fi

# Resolver el tag UNA vez: asset y sums salen de la misma release.
LATEST_URL=$(curl -fsSL -o /dev/null -w '%{url_effective}' \
  "https://github.com/$REPO/releases/latest" 2>/dev/null) || LATEST_URL=""
TAG=${LATEST_URL##*/}
case "$TAG" in
  v*) ;;
  *)
    if ya_instalado; then
      conservar_y_salir "Sin red o sin release nueva: conservo el Chase ya instalado, no toco nada."
    fi
    echo "No pude resolver la última versión de Chase y no hay uno instalado." >&2
    exit 1
    ;;
esac
BASE="https://github.com/$REPO/releases/download/$TAG"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT INT TERM
if ! curl -fL "$BASE/SHA256SUMS.txt" -o "$TMP/SHA256SUMS.txt"; then
  if ya_instalado; then
    conservar_y_salir "No pude bajar SHA256SUMS.txt: conservo el Chase ya instalado, no toco nada."
  fi
  echo "No pude bajar SHA256SUMS.txt: sin checksum no instalo." >&2
  exit 1
fi
EXPECTED=$(awk -v f="$ASSET" '{n=$2; sub(/^\*/,"",n); if (n == f) {print $1; exit}}' \
  "$TMP/SHA256SUMS.txt")
case "$EXPECTED" in
  *[!0-9a-f]*|"")
    echo "SHA256SUMS.txt no trae un SHA-256 válido para $ASSET: no instalo." >&2
    exit 1
    ;;
esac
[ "${#EXPECTED}" = 64 ] || {
  echo "SHA-256 de $ASSET con largo inválido: no instalo." >&2; exit 1; }

INST_TAG=""; INST_SHA=""
if [ -f "$MARKER" ]; then
  IFS=' ' read -r INST_TAG INST_SHA < "$MARKER" || true
fi
if [ "${CHASE_TERMUX_FORCE:-}" != 1 ] && ya_instalado &&
   [ "$INST_TAG" = "$TAG" ] && [ "$INST_SHA" = "$EXPECTED" ]; then
  conservar_y_salir "Chase $TAG ya estaba instalado y verificado (SHA-256 $EXPECTED): no re-descargo ni toco el binario."
fi

echo "Descargando Chase $TAG ($ASSET)..."
curl -fL "$BASE/$ASSET" -o "$TMP/chase.tar.gz"
ACTUAL=$(sha256sum "$TMP/chase.tar.gz" | awk '{print $1}')
if [ "$ACTUAL" != "$EXPECTED" ]; then
  echo "SHA-256 no coincide (esperado $EXPECTED, llegó $ACTUAL): no instalo; lo anterior queda intacto." >&2
  exit 1
fi
# Extraer a staging y solo entonces tocar la instalación.
mkdir -p "$TMP/extract"
tar -xzf "$TMP/chase.tar.gz" -C "$TMP/extract" --strip-components=1
[ -f "$TMP/extract/chase" ] || {
  echo "El paquete no trae el binario chase: no instalo nada." >&2; exit 1; }
chmod +x "$TMP/extract/chase"
# Respaldo solo si el binario cambia de verdad.
if [ -f "$DEST/chase" ]; then
  OLD_HASH=$(sha256sum "$DEST/chase" | awk '{print $1}')
  NEW_HASH=$(sha256sum "$TMP/extract/chase" | awk '{print $1}')
  if [ "$OLD_HASH" != "$NEW_HASH" ]; then
    cp "$DEST/chase" "$DEST/chase.anterior"
  fi
fi
cp -R "$TMP/extract/." "$DEST/"
chmod +x "$DEST/chase"
ln -sf "$DEST/chase" "$BIN_DIR/chase"
printf '%s %s\n' "$TAG" "$EXPECTED" > "$MARKER.tmp.$$"
mv "$MARKER.tmp.$$" "$MARKER"
instalar_arranque
echo "Chase $TAG instalado y verificado en $BIN_DIR/chase (SHA-256 $EXPECTED)."
echo ""
echo "Siguiente paso, una sola vez:  chase setup"
echo "Para que siga vivo con la pantalla apagada:  chase-arranque"
echo "  (pide wake-lock, baja memoria/Wasm a perfil celular y suelta al salir)"
echo "En ColorOS (p. ej. Reno7) además: icono de Termux presionado ->"
echo "  Información de la app -> Uso de batería -> actividad en segundo"
echo "  plano permitida; Ajustes -> Aplicaciones -> Inicio automático ->"
echo "  Termux; y bloquea Termux con el candado en apps recientes."
echo "Guía completa: docs/termux-reno7-coloros.md en el repo de Chase."
[ -f "$DEST/uninstall.sh" ] && echo "Desinstalar:  sh $DEST/uninstall.sh"
exit 0
