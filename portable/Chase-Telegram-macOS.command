#!/bin/sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
export CHASE_PORTABLE_DIR="$ROOT" CHASE_CEREBRO="$ROOT/cerebro" CHASE_ENV_FILE="$ROOT/config/chase.env"
case "$(uname -m)" in
  arm64) BIN="$ROOT/bin/macos-arm64/chase" ;;
  x86_64) BIN="$ROOT/bin/macos-amd64/chase" ;;
  *) echo "Arquitectura macOS no incluida: $(uname -m)"; exit 1 ;;
esac
chmod +x "$BIN" 2>/dev/null || true
[ -f "$CHASE_ENV_FILE" ] || "$BIN" setup
echo "Chase Telegram activo desde USB. Ctrl+C antes de retirar la memoria."
exec "$BIN" -telegram
