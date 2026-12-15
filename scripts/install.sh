#!/bin/sh
# Chase installer: Linux, macOS and Termux (Android). No Python needed.
set -eu
REPO="iglm/chase"
OS=$(uname -s); ARCH=$(uname -m)
case "$OS" in
  Linux)
    if [ -n "${TERMUX_VERSION:-}" ] || [ -d /data/data/com.termux ]; then LABEL=termux-android-arm64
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
    if [ "$ARCH" = arm64 ]; then LABEL=macos-arm64; else LABEL=macos-amd64; fi;;
  *) echo "Sistema no soportado: $OS (en Windows usa install.ps1)"; exit 1;;
esac
DEST="${CHASE_HOME:-$HOME/.local/share/chase}"
BIN_DIR="${CHASE_BIN:-$HOME/.local/bin}"
[ -n "${TERMUX_VERSION:-}" ] && BIN_DIR="${PREFIX:-$HOME/../usr}/bin"
mkdir -p "$DEST" "$BIN_DIR"
URL="https://github.com/$REPO/releases/latest/download/chase-$LABEL.tar.gz"
echo "Descargando Chase ($LABEL)..."
curl -fL "$URL" -o /tmp/chase.tar.gz
tar -xzf /tmp/chase.tar.gz -C "$DEST" --strip-components=1
chmod +x "$DEST/chase"
ln -sf "$DEST/chase" "$BIN_DIR/chase"
echo "Chase instalado en $BIN_DIR/chase"
echo "Siguiente paso: chase setup   (instalador guiado: API, Telegram, WhatsApp)"
case ":$PATH:" in *":$BIN_DIR:"*) ;; *) echo "Agrega $BIN_DIR a tu PATH si 'chase' no se encuentra.";; esac
