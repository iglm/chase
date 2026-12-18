# Chase 0.51.0 — Experto en plataformas

[Español](version-0.51.0.md) · [English](version-0.51.0.en.md)

Termux experto generalizado a toda plataforma, cableado extremo a extremo:
`internal/termuxexpert` (clasificación Android 11–15, adaptadores por marca
Samsung/Xiaomi/Motorola/OPPO/Realme/Vivo/Pixel, límites por RAM, supervivencia,
instalador con SHA-256 obligatorio, capa cero de seguridad, skill desde fallo)
y `internal/platformexpert` (Windows, macOS, Linux, Android, Termux y ChaseOS:
instalación, arranque, supervivencia, actualización, desinstalación y fricción
honesta declarada). Aportes propios: detección real de perfil (getprop,
/proc/meminfo, Termux:API/Boot), medición antes/después con reversa si no
mejora, prueba A/B de RAM virtual/90 Hz, debloat en tandas de 5 con lista roja,
límites propios al arrancar en Termux, ruta natural en el agente y comandos
`chase plataforma [plataforma]` y `chase termux`, todo a 0 tokens.
Honesto: no probado aún en el Reno7 real ni en hardware real de ChaseOS;
Windows/macOS sin firma/notarización declarados; sin APK por keystore estable.
Guías: [termux-experto.md](termux-experto.md) ·
[plataformas-experto.md](plataformas-experto.md).
