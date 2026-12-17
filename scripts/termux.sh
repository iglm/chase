#!/bin/sh
# Chase en Termux (Android) con UN comando corto:
#   curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh | sh
# Instala las dependencias mínimas (curl, tar, certificados),
# corre el instalador oficial (verifica SHA-256) y deja Chase
# listo para `chase setup`. Sin root.
set -eu
if [ -z "${TERMUX_VERSION:-}" ] && [ ! -d /data/data/com.termux ]; then
  echo "Esto es para Termux en Android. En Linux/macOS usa:"
  echo "  curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh"
  exit 1
fi
case "$(uname -m)" in
  aarch64|arm64) ;;
  *) echo "Termux en $(uname -m) no tiene instalador Chase (solo arm64)."; exit 1 ;;
esac
echo "Preparando Termux (curl, tar, certificados)..."
pkg install -y curl tar ca-certificates
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
echo ""
echo "Listo. Siguiente paso, una sola vez:  chase setup"
echo "Para que Chase siga vivo con la pantalla apagada:"
echo "  termux-wake-lock"
echo "y desactiva la optimización de batería de Termux en los ajustes de Android."
echo "Desinstalar:  sh ~/.local/share/chase/uninstall.sh"
