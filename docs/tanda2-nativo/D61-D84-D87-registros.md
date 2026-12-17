# D61 / D84 / D87 — Registros por sistema operativo

Plantillas instalables en `plantillas/`; `bin/instalar-registros.sh`
solo prepara un staging y dice qué correría el dueño. **Ningún
instalador se ejecutó en este tramo** y nada se escribió en directorios
del sistema.

| Pieza | Linux | Windows | macOS |
|---|---|---|---|
| Abrir con Chase (D87) | `chase-abrir-con.desktop` con MimeType + `update-desktop-database` | `chase-abrir-con.reg` (menú contextual HKCU) | exige app `.app` con `CFBundleDocumentTypes` (no hay plantilla suelta honesta) |
| Bandeja/autostart (D84) | `chase-bandeja-autostart.desktop` en `~/.config/autostart` | clave `Run` en el `.reg` | `com.chase.bandeja.plist` LaunchAgent |
| Atajo global (D61/D84) | `atajos-globales.sh` (GNOME gsettings; sway/i3/KDE declarados) | `RegisterHotKey` dentro de la app nativa (Win+Espacio, Win+D) | atajo dentro de la `.app` (Carbon/Shortcuts) |
| Núcleo destino | `bin/chase-abrir-con`, `bin/chase-dictado`, `bin/chase-bucle-voz` | mismos núcleos tras el envoltorio nativo | idem |

Honesto: los binarios `chase-desktop`, `chase-bandeja` y
`chase-dictado-global` que nombran las plantillas son el envoltorio
nativo por SO que aún no existe como tal (la UI hoy es web loopback,
tanda 1). Las plantillas fijan el contrato de nombres/comandos para
que ese envoltorio se construya contra algo estable; registrarlas hoy
sin esos binarios dejaría entradas muertas, por eso van a staging.
