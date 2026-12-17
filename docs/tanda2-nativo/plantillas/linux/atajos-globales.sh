#!/bin/sh
# D61/D84 Linux: atajos globales. PLANTILLA para que el dueno la revise y
# corra en SU sesion; este tramo no la ejecuta contra ningun sistema.
# Super+Espacio = invocar Chase/captura; Super+D = dictado global.
set -eu
if command -v gsettings >/dev/null 2>&1; then
  base=org.gnome.settings-daemon.plugins.media-keys
  gsettings set $base custom-keybindings "['/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/chase0/','/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/chase1/']"
  gsettings set $base.custom-keybinding:/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/chase0/ name 'Chase captura'
  gsettings set $base.custom-keybinding:/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/chase0/ command 'chase-desktop --captura-rapida'
  gsettings set $base.custom-keybinding:/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/chase0/ binding '<Super>space'
  gsettings set $base.custom-keybinding:/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/chase1/ name 'Chase dictado'
  gsettings set $base.custom-keybinding:/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/chase1/ command 'chase-dictado-global'
  gsettings set $base.custom-keybinding:/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/chase1/ binding '<Super>d'
  echo "atajos GNOME registrados (revertir: gsettings reset $base custom-keybindings)"
else
  echo "sin gsettings: en sway/i3 anadir a la config:" >&2
  echo '  bindsym $mod+space exec chase-desktop --captura-rapida' >&2
  echo '  bindsym $mod+d exec chase-dictado-global' >&2
  echo "en KDE: Preferencias > Atajos > personalizados, mismos comandos." >&2
fi
