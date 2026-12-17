#!/bin/sh
# D35/D96 Linux: ajustes de accesibilidad del SO. PLANTILLA del dueno,
# no ejecutada por este tramo. uso: accesibilidad-gsettings.sh letra-grande|contraste|sin-movimiento|lector
set -eu
command -v gsettings >/dev/null 2>&1 || { echo "sin gsettings (no GNOME): usar el panel de accesibilidad del escritorio" >&2; exit 3; }
case "${1:-}" in
  letra-grande) gsettings set org.gnome.desktop.interface text-scaling-factor 1.25;;
  contraste) gsettings set org.gnome.desktop.a11y.interface high-contrast true;;
  sin-movimiento) gsettings set org.gnome.desktop.interface enable-animations false;;
  lector) gsettings set org.gnome.desktop.a11y.applications screen-reader-enabled true;;
  *) echo "uso: letra-grande|contraste|sin-movimiento|lector" >&2; exit 2;;
esac
echo "ajuste aplicado por el dueno: $1"
