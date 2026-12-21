#!/data/data/com.termux/files/usr/bin/bash
# Abrir Chase (Termux:Widget): levanta el panel local solo si no
# está corriendo y abre el navegador. Copiar a ~/.shortcuts/ y
# chmod +x. Fuera de Termux degrada: imprime la URL.
set -euo pipefail

CHASE_BIN="${CHASE_BIN:-$(command -v chase || echo "$HOME/go/bin/chase")}"
ADDR="${CHASE_WEB_ADDR:-127.0.0.1:8080}"
URL="http://${ADDR}/"
LOG_DIR="${LOG_DIR:-$HOME/.chase/logs}"
mkdir -p "$LOG_DIR"

if [ ! -x "$CHASE_BIN" ]; then
  echo "ERROR: no se encontró el binario en $CHASE_BIN"
  read -r -p "Pulsa Enter para cerrar..." _ || true
  exit 1
fi

PORT="${ADDR##*:}"
is_listening() {
  if command -v ss >/dev/null 2>&1; then
    ss -ltn 2>/dev/null | grep -q ":${PORT} "
    return $?
  fi
  if command -v nc >/dev/null 2>&1; then
    nc -z 127.0.0.1 "$PORT" >/dev/null 2>&1
    return $?
  fi
  return 1
}

if ! is_listening; then
  nohup "$CHASE_BIN" webui "$ADDR" >>"$LOG_DIR/webui.log" 2>&1 &
  sleep 1
fi

if command -v termux-open-url >/dev/null 2>&1; then
  termux-open-url "$URL" >/dev/null 2>&1 || true
elif command -v am >/dev/null 2>&1; then
  am start -a android.intent.action.VIEW -d "$URL" >/dev/null 2>&1 || true
else
  echo "Abre en tu navegador: $URL"
fi

command -v termux-toast >/dev/null 2>&1 && termux-toast "Chase abierto en $ADDR" || true
