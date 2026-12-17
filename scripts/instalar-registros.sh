#!/bin/sh
# D61/D84/D87: prepara los registros por SO en un directorio de staging
# para revision del dueno. NUNCA escribe en directorios del sistema ni
# ejecuta instaladores: imprime los comandos que el dueno correria.
# uso: instalar-registros.sh <linux|windows|macos> <dir_staging>
set -eu
SO="${1:?so}"; DEST="${2:?dir_staging}"
RAIZ=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$DEST"
case "$SO" in
linux)
  cp "$RAIZ/plantillas/linux/chase.desktop" "$RAIZ/plantillas/linux/chase-abrir-con.desktop" "$DEST/"
  cp "$RAIZ/plantillas/linux/chase-bandeja-autostart.desktop" "$DEST/"
  cp "$RAIZ/plantillas/linux/atajos-globales.sh" "$DEST/"
  echo "staging listo en $DEST. El dueno, tras revisar, correria:"
  echo "  cp $DEST/chase*.desktop ~/.local/share/applications/"
  echo "  cp $DEST/chase-bandeja-autostart.desktop ~/.config/autostart/"
  echo "  update-desktop-database ~/.local/share/applications/  # registra Abrir con (D87)"
  echo "  sh $DEST/atajos-globales.sh                            # atajo global (D61/D84)"
  ;;
windows)
  cp "$RAIZ/plantillas/windows/chase-abrir-con.reg" "$DEST/"
  echo "staging listo en $DEST. El dueno ajusta rutas y luego importa el .reg (doble clic o reg import)."
  ;;
macos)
  cp "$RAIZ/plantillas/macos/com.chase.bandeja.plist" "$DEST/"
  echo "staging listo en $DEST. El dueno copiaria el plist a ~/Library/LaunchAgents/ y haria launchctl load."
  ;;
*) echo "so desconocido: $SO (linux|windows|macos)" >&2; exit 2;;
esac
echo "nota: nada se instalo en el sistema desde aqui"
