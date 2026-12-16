#!/bin/sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
export CHASE_PORTABLE_DIR="$ROOT" CHASE_CEREBRO="$ROOT/cerebro" CHASE_ENV_FILE="$ROOT/config/chase.env"
case "$(uname -m)" in
  x86_64|amd64) BIN="$ROOT/bin/linux-amd64/chase" ;;
  aarch64|arm64) BIN="$ROOT/bin/linux-arm64/chase" ;;
  *) echo "Arquitectura Linux no incluida: $(uname -m)"; exit 1 ;;
esac
chmod +x "$BIN" 2>/dev/null || true
[ -f "$CHASE_ENV_FILE" ] || "$BIN" setup
echo "Chase Telegram activo desde USB. Ctrl+C antes de retirar la memoria."
exec "$BIN" -telegram
