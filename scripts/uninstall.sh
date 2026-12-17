#!/bin/sh
# Chase uninstaller: Linux, macOS y Termux (Android).
# Quita el binario, el enlace en PATH y el acceso directo
# .desktop. Tu cerebro y tu configuración NO se tocan salvo que
# pidas --purge y lo confirmes escribiendo BORRAR.
# Uso: sh uninstall.sh [--yes] [--purge]
set -eu
DEST="${CHASE_HOME:-$HOME/.local/share/chase}"
BIN_DIR="${CHASE_BIN:-$HOME/.local/bin}"
[ -n "${TERMUX_VERSION:-}" ] && BIN_DIR="${PREFIX:-$HOME/../usr}/bin"
YES=0; PURGE=0
for arg in "$@"; do
  case "$arg" in
    --yes|-y) YES=1 ;;
    --purge) PURGE=1 ;;
    *) echo "Uso: sh uninstall.sh [--yes] [--purge]" >&2; exit 2 ;;
  esac
done
echo "Se quitará:"
echo "  - $BIN_DIR/chase (enlace, solo si apunta a esta instalación)"
echo "  - $DEST (binario y archivos de la instalación)"
[ -f "${XDG_DATA_HOME:-$HOME/.local/share}/applications/chase.desktop" ] && \
  echo "  - ${XDG_DATA_HOME:-$HOME/.local/share}/applications/chase.desktop (acceso directo)"
if [ "$PURGE" = 1 ]; then
  echo "  - --purge: también ~/.config/chase (configuración y claves) y el cerebro por defecto"
else
  echo "Tu configuración (~/.config/chase) y tu cerebro se conservan."
  echo "Para borrarlos también: sh uninstall.sh --purge"
fi
if [ "$YES" != 1 ]; then
  printf '¿Seguir? [s/N]: '
  read -r resp
  case "$resp" in s|S|si|SI|sí) ;; *) echo "Cancelado. Nada se quitó."; exit 0 ;; esac
fi
# Enlace: solo si apunta a DEST/chase; un chase ajeno no se toca.
if [ -L "$BIN_DIR/chase" ]; then
  target=$(readlink "$BIN_DIR/chase")
  case "$target" in
    "$DEST/chase"|chase) rm -f "$BIN_DIR/chase"; echo "Enlace quitado: $BIN_DIR/chase" ;;
    *) echo "Aviso: $BIN_DIR/chase apunta a $target (no es esta instalación); no lo toco." ;;
  esac
elif [ -e "$BIN_DIR/chase" ]; then
  echo "Aviso: $BIN_DIR/chase no es un enlace de esta instalación; no lo toco."
fi
# Acceso directo e icono (Linux).
APPS="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
ICONS="${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/512x512/apps"
rm -f "$APPS/chase.desktop" "$ICONS/chase.png"
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$APPS" 2>/dev/null || true
# Instalación: nunca borrar / ni el HOME por un DEST mal puesto.
case "$DEST" in
  ""|"/"|"$HOME") echo "DEST peligroso ($DEST): no borro nada más." >&2; exit 1 ;;
esac
if [ -d "$DEST" ]; then rm -rf "$DEST"; echo "Instalación quitada: $DEST"; fi
if [ "$PURGE" = 1 ]; then
  printf 'Esto borra configuración, claves y cerebro por defecto. Escribe BORRAR para confirmar: '
  read -r frase
  if [ "$frase" = "BORRAR" ]; then
    rm -rf "$HOME/.config/chase"
    echo "Configuración borrada: ~/.config/chase"
    echo "Si tu cerebro vive en otra carpeta (CHASE_CEREBRO/portable/USB), bórralo tú a mano: no adivino cuál es."
  else
    echo "Sin BORRAR no purgo nada. La configuración queda intacta."
  fi
fi
echo "Chase desinstalado. Para volver: curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh"
