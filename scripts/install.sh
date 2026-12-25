#!/bin/sh
# Chase installer: Linux, macOS and Termux (Android). No Python needed.
set -eu
REPO="iglm/chase"
OS=$(uname -s); ARCH=$(uname -m)
IS_TERMUX=0
{ [ -n "${TERMUX_VERSION:-}" ] || [ -d /data/data/com.termux ]; } && IS_TERMUX=1
case "$OS" in
  Linux)
    if [ -n "${TERMUX_VERSION:-}" ] || [ -d /data/data/com.termux ]; then
      case "$ARCH" in aarch64|arm64) LABEL=termux-android-arm64;;
        *) echo "Termux en $ARCH no tiene instalador Chase (solo arm64)."; exit 1;; esac
    elif [ "$ARCH" = x86_64 ]; then LABEL=linux-amd64
    elif [ "$ARCH" = aarch64 ] || [ "$ARCH" = arm64 ]; then LABEL=linux-arm64
    elif [ "$ARCH" = armv7l ]; then LABEL=linux-armv7
    elif [ "$ARCH" = armv6l ]; then LABEL=linux-armv6
    elif [ "$ARCH" = i686 ] || [ "$ARCH" = i386 ]; then LABEL=linux-386
    elif [ "$ARCH" = riscv64 ]; then LABEL=linux-riscv64
    elif [ "$ARCH" = ppc64le ]; then LABEL=linux-ppc64le
    elif [ "$ARCH" = s390x ]; then LABEL=linux-s390x
    else echo "Arquitectura no soportada: $ARCH"; exit 1; fi;;
  Darwin)
    if [ "$ARCH" = arm64 ]; then LABEL=macos-arm64
    elif [ "$ARCH" = x86_64 ]; then LABEL=macos-amd64
    else echo "Arquitectura macOS no soportada: $ARCH"; exit 1; fi;;
  *) echo "Sistema no soportado: $OS (en Windows usa install.ps1)"; exit 1;;
esac
DEST="${CHASE_HOME:-$HOME/.local/share/chase}"
BIN_DIR="${CHASE_BIN:-$HOME/.local/bin}"
[ -n "${TERMUX_VERSION:-}" ] && BIN_DIR="${PREFIX:-$HOME/../usr}/bin"
mkdir -p "$DEST" "$BIN_DIR"
# Resolver el tag UNA vez: asset y sums salen de la misma release,
# aunque se publique otra entre las dos descargas (H14).
LATEST_URL=$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest")
TAG=${LATEST_URL##*/}
case "$TAG" in v*) ;; *) echo "No pude resolver la última versión de Chase."; exit 1;; esac
BASE="https://github.com/$REPO/releases/download/$TAG"
echo "Descargando Chase $TAG ($LABEL)..."
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
curl -fL "$BASE/chase-$LABEL.tar.gz" -o "$TMP/chase.tar.gz"
curl -fL "$BASE/SHA256SUMS.txt" -o "$TMP/SHA256SUMS.txt"
if [ -n "${CHASE_RELEASE_PUBKEY_PEM:-}" ] && [ -f "$CHASE_RELEASE_PUBKEY_PEM" ]; then
  curl -fL "$BASE/SHA256SUMS.txt.sig" -o "$TMP/SHA256SUMS.txt.sig"
  base64 -d "$TMP/SHA256SUMS.txt.sig" > "$TMP/sums.sig.raw"
  openssl pkeyutl -verify -pubin -inkey "$CHASE_RELEASE_PUBKEY_PEM" -rawin -in "$TMP/SHA256SUMS.txt" -sigfile "$TMP/sums.sig.raw" >/dev/null 2>&1 \
    || { echo "Firma Ed25519 inválida en SHA256SUMS.txt: no instalo nada."; exit 1; }
fi
EXPECTED=$(awk -v f="chase-$LABEL.tar.gz" '$2 == f || $2 == "*"f {print $1; exit}' "$TMP/SHA256SUMS.txt")
if command -v sha256sum >/dev/null 2>&1; then ACTUAL=$(sha256sum "$TMP/chase.tar.gz" | awk '{print $1}');
else ACTUAL=$(shasum -a 256 "$TMP/chase.tar.gz" | awk '{print $1}'); fi
[ -n "$EXPECTED" ] && [ "$ACTUAL" = "$EXPECTED" ] || { echo "SHA-256 no coincide: no instalo un binario sin verificar."; exit 1; }
# Extraer a staging y solo entonces tocar la instalación: una
# extracción interrumpida no deja un chase a medias (H14).
mkdir -p "$TMP/extract"
tar -xzf "$TMP/chase.tar.gz" -C "$TMP/extract" --strip-components=1
[ -f "$TMP/extract/chase" ] || { echo "El paquete no trae el binario chase: no instalo nada."; exit 1; }
[ -f "$DEST/chase" ] && cp "$DEST/chase" "$DEST/chase.anterior"
cp -R "$TMP/extract/." "$DEST/"
chmod +x "$DEST/chase"
ln -sf "$DEST/chase" "$BIN_DIR/chase"
echo "Chase instalado en $BIN_DIR/chase"
# Linux con escritorio (no Termux, no macOS): acceso directo
# .desktop para abrir Chase Desktop desde el menú de
# aplicaciones, igual que el acceso directo de Windows.
if [ "$OS" = Linux ] && [ "$IS_TERMUX" = 0 ]; then
  DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
  APPS="$DATA_HOME/applications"
  mkdir -p "$APPS"
  ICON="utilities-terminal"
  if [ -f "$DEST/chase.png" ]; then
    ICON_DIR="$DATA_HOME/icons/hicolor/512x512/apps"
    mkdir -p "$ICON_DIR"
    cp "$DEST/chase.png" "$ICON_DIR/chase.png"
    ICON="chase"
  fi
  cat > "$APPS/chase.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Chase
GenericName=Agente liviano
Comment=Chase, tu agente liviano: chat local, lo frecuente cuesta 0 tokens
Exec="$BIN_DIR/chase" desktop
Icon=$ICON
Terminal=false
Categories=Utility;Chat;
Keywords=chase;agente;chat;ia;
StartupNotify=true
EOF
  chmod +x "$APPS/chase.desktop" 2>/dev/null || true
  command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$APPS" 2>/dev/null || true
  echo "Acceso directo creado: busca «Chase» en tu menú de aplicaciones (abre Chase Desktop)."
fi
echo "Siguiente paso: chase setup   (instalador guiado: modelo, auxiliares, Telegram opcional)"
case ":$PATH:" in
  *":$BIN_DIR:"*) ;;
  *)
    echo ""
    echo "AVISO PATH: $BIN_DIR no está en tu PATH, así que «chase» a secas puede no encontrarse."
    echo "Mientras tanto funciona con la ruta completa:  $BIN_DIR/chase setup"
    case "${SHELL:-}" in
      *fish) echo "Para arreglarlo en fish, corre:  fish_add_path $BIN_DIR" ;;
      *zsh)  echo "Para arreglarlo, agrega esta línea a ~/.zshrc y abre una terminal nueva:"
             echo "  export PATH=\"$BIN_DIR:\$PATH\"" ;;
      *)     echo "Para arreglarlo, agrega esta línea a ~/.bashrc (o ~/.profile) y abre una terminal nueva:"
             echo "  export PATH=\"$BIN_DIR:\$PATH\"" ;;
    esac
    ;;
esac
[ -f "$DEST/uninstall.sh" ] && echo "Desinstalar cuando quieras:  sh $DEST/uninstall.sh"

# Abrir la configuración guiada de una vez (Lucas 2026-12-18):
# la persona no debe quedar escribiendo comandos. Con curl | sh
# la entrada es la tubería, así que se lee de la terminal real.
if [ -z "${CHASE_NO_SETUP:-}" ] && [ -e /dev/tty ]; then
  echo "Ahora se abre la configuración guiada, una sola vez. Si la cierras, puedes repetirla con: chase setup"
  "$BIN_DIR/chase" setup </dev/tty || echo "La configuración no terminó; repítela cuando quieras con: chase setup"
fi
