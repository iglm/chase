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
# salir. Sin root y sin proot. Guías: docs/termux-experto.md
# (Android 11-15, todas las marcas) y docs/plataformas-experto.md.
# Primer éxito: tras instalar, si el binario trae el doctor
# (desde 0.01, `chase plataforma`, alias `chase termux`), corre una
# auditoría SOLO LECTURA que no cambia nada; si no lo trae, lo
# dice en llano y no falla. Saltarla: CHASE_TERMUX_SIN_AUDITORIA=1.
# Reversa al Chase anterior:  sh termux.sh revertir
#   (vuelve a ~/.local/share/chase/chase.anterior sin tocar tu
#   configuración ni tu cerebro; ver docs/termux-experto.md)
# Forzar reinstalación: CHASE_TERMUX_FORCE=1 · Arranque al
# encender con Termux:Boot: CHASE_TERMUX_BOOT=1
set -eu
REPO="iglm/chase"
ASSET="chase-termux-android-arm64.tar.gz"
DEST="${CHASE_HOME:-$HOME/.local/share/chase}"
BIN_DIR="${PREFIX:-$HOME/../usr}/bin"
# Puente APK: sin allow-external-apps=true Termux ignora el intent
# RUN_COMMAND y la APK no puede agarrar Termux. Idempotente.
mkdir -p "$HOME/.termux"
grep -qx 'allow-external-apps=true' "$HOME/.termux/termux.properties" 2>/dev/null || echo 'allow-external-apps=true' >> "$HOME/.termux/termux.properties"
MARKER="$DEST/.termux-instalado"

# Reversa: vuelve al binario guardado en chase.anterior. Lo
# conserva intacto (copia, no mueve), guarda el binario que
# reemplaza como chase.antes-de-revertir y retira el marcador de
# versión para que la próxima instalación ofrezca la última
# release otra vez. Configuración y cerebro no se tocan. Va
# antes de los chequeos de Termux/arquitectura: la reversa y la
# ayuda deben funcionar siempre, también si algo ya salió mal.
revertir() {
  if [ ! -f "$DEST/chase.anterior" ]; then
    echo "No hay un Chase anterior guardado en $DEST/chase.anterior."
    echo "Nada que revertir: tu Chase actual quedó como estaba."
    exit 1
  fi
  mkdir -p "$DEST" "$BIN_DIR"
  if [ -f "$DEST/chase" ]; then
    cp "$DEST/chase" "$DEST/chase.antes-de-revertir"
  fi
  cp "$DEST/chase.anterior" "$DEST/chase.tmp.$$"
  chmod +x "$DEST/chase.tmp.$$"
  mv "$DEST/chase.tmp.$$" "$DEST/chase"
  ln -sf "$DEST/chase" "$BIN_DIR/chase"
  rm -f "$MARKER"
  echo "Listo: volviste al Chase anterior."
  echo "El que reemplazas quedó guardado en $DEST/chase.antes-de-revertir"
  echo "y chase.anterior sigue intacto, por si quieres repetir la reversa."
  echo "Tu configuración y tu cerebro no se tocaron."
  echo "Si luego quieres la última versión otra vez, corre el instalador."
  exit 0
}

case "${1:-}" in
  "") ;;
  revertir|reversa|volver) revertir ;;
  ayuda|--help|-h)
    echo "Instalar o actualizar Chase en Termux:  sh termux.sh"
    echo "Volver al Chase anterior:               sh termux.sh revertir"
    echo "Auditoría solo lectura:       chase plataforma"
    echo "Guía completa: docs/termux-experto.md en el repo de Chase."
    exit 0
    ;;
  *)
    echo "No entiendo «$1». Opciones: sin argumentos (instalar), revertir, ayuda." >&2
    exit 2
    ;;
esac

if [ -z "${TERMUX_VERSION:-}" ] && [ ! -d /data/data/com.termux ]; then
  echo "Esto es para Termux en Android. En Linux/macOS usa:"
  echo "  curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh"
  exit 1
fi
case "$(uname -m)" in
  aarch64|arm64) ;;
  *) echo "Termux en $(uname -m) no tiene instalador Chase (solo arm64)."; exit 1 ;;
esac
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

# Primer éxito: auditoría SOLO LECTURA del doctor de plataforma,
# solo si el binario instalado lo trae (serie nueva, desde 0.01). Se detecta en la
# ayuda para no invocar un comando que un Chase viejo no conoce
# (podría interpretarlo como un mensaje del chat). Nunca hace
# fallar la instalación: si la auditoría no existe o no termina,
# se dice en llano y Chase queda instalado igual.
primer_exito() {
  [ -x "$DEST/chase" ] || return 0
  if [ "${CHASE_TERMUX_SIN_AUDITORIA:-}" = 1 ]; then
    echo "Auditoría omitida porque lo pediste. Cuando quieras, solo lectura:"
    echo "  chase plataforma"
    return 0
  fi
  _ayuda=$("$DEST/chase" --help </dev/null 2>/dev/null || true)
  _doctor=""
  if printf '%s\n' "$_ayuda" | grep -Eq '(^|[^a-z])plataforma([^a-z]|$)'; then
    _doctor="plataforma"
  elif printf '%s\n' "$_ayuda" | grep -Eq '(^|[^a-z])termux([^a-z]|$)'; then
    _doctor="termux"
  fi
  if [ -z "$_doctor" ]; then
    echo "Tu Chase todavía no trae la auditoría de plataforma: actualiza con /update."
    echo "No pasa nada: cuando actualices, tu primer éxito será este comando,"
    echo "que solo mira y no cambia nada:"
    echo "  chase plataforma"
    return 0
  fi
  echo ""
  echo "Tu primer éxito: una auditoría de tu teléfono, solo lectura."
  echo "No cambia nada, no borra nada. Esto es lo que ve Chase:"
  echo ""
  if command -v timeout >/dev/null 2>&1; then
    timeout 60 "$DEST/chase" "$_doctor" </dev/null && _ok=1 || _ok=0
  else
    "$DEST/chase" "$_doctor" </dev/null && _ok=1 || _ok=0
  fi
  echo ""
  if [ "$_ok" = 1 ]; then
    echo "Listo. Eso fue solo mirar: tu teléfono quedó igual que antes."
    echo "Cuando quieras repetirla:  chase plataforma"
  else
    echo "La auditoría no terminó, pero Chase quedó instalado igual."
    echo "Pruébala luego a mano:  chase plataforma"
  fi
}

conservar_y_salir() {
  instalar_arranque
  ln -sf "$DEST/chase" "$BIN_DIR/chase"
  echo "$1"
  primer_exito
  echo "Arranca con:  chase-arranque   (sigue vivo con la pantalla apagada)"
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
echo "Listo: Chase $TAG quedó instalado y verificado."
primer_exito
echo ""
echo "Ahora, en orden:"
echo "  1. Una sola vez:  chase setup"
echo "  2. Para hablar con Chase:  chase"
echo "  3. Para que siga vivo con la pantalla apagada:  chase-arranque"
echo ""
echo "Un ajuste en tu teléfono, para que Android no duerma a Termux:"
echo "  Ajustes -> Aplicaciones -> Termux -> Batería -> Sin restricciones,"
echo "  y permite su inicio automático. El camino exacto por marca"
echo "  (Samsung, Xiaomi, Motorola, OPPO, Realme, Vivo, Pixel) está en"
echo "  docs/termux-experto.md del repo de Chase."
if [ -f "$DEST/chase.anterior" ]; then
  echo ""
  echo "¿Algo salió mal con esta versión? Vuelve a la anterior con:"
  echo "  sh termux.sh revertir"
  echo "  (o a mano: cp $DEST/chase.anterior $DEST/chase)"
fi
[ -f "$DEST/uninstall.sh" ] && echo "Desinstalar:  sh $DEST/uninstall.sh"
exit 0
