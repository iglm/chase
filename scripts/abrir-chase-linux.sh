#!/usr/bin/env bash
set -euo pipefail
CHASE_BIN="${CHASE_BIN:-$(command -v chase || echo "$HOME/go/bin/chase")}"
ADDR="${CHASE_WEB_ADDR:-127.0.0.1:8080}"
URL="http://${ADDR}/"
LOG_DIR="${LOG_DIR:-$HOME/.chase/logs}"
mkdir -p "$LOG_DIR"
[ -x "$CHASE_BIN" ] || { echo "ERROR: no se encontró Chase en $CHASE_BIN"; exit 1; }
PORT="${ADDR##*:}"
if ! (command -v ss >/dev/null 2>&1 && ss -ltn 2>/dev/null | grep -q ":${PORT} "); then
  nohup "$CHASE_BIN" webui "$ADDR" >>"$LOG_DIR/webui.log" 2>&1 &
  sleep 1
fi
command -v xdg-open >/dev/null 2>&1 && xdg-open "$URL" >/dev/null 2>&1 || echo "Abre en tu navegador: $URL"
