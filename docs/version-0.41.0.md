# Chase 0.41.0 — Modelo local según tu PC y cambio fácil de modelo/proveedor (M-346)

[Español](version-0.41.0.md) · [English](version-0.41.0.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Modelo local adecuado para tu PC

Chase detecta la RAM real del equipo en Linux (`/proc/meminfo`),
Windows (`GlobalMemoryStatusEx`) y macOS (`sysctl hw.memsize`),
solo con la biblioteca estándar y sin dependencias nuevas, y
recomienda el modelo local adecuado para ese PC. En un sistema
desconocido lo dice con honestidad en vez de inventar una cifra;
`CHASE_RAM_GB` sigue mandando si la defines.

## Cambio fácil de modelo/proveedor

- Frases abiertas en lenguaje natural: «cámbiame el modelo»,
  «ponme otro proveedor», «quiero otro modelo», «se cayó la API»,
  «muéstrame los modelos/proveedores» y destino por nombre de
  cualquier proveedor público.
- Desktop: botón visible de proveedor/modelo en el encabezado y
  cambio en 1 paso al elegir en el selector, sin botón extra.
- Telegram: botones inline de proveedor/modelo con callback solo
  del dueño en chat privado; el texto completo sigue durable.
- Fallback claro: respaldo automático y temporal, sin cambiar tu
  configuración, con reintento tras el enfriamiento.

La versión vive en `internal/buildinfo` (`Version = "0.41.0"`) y
coincide con `docs/ESTADO.md`, `docs/ESTADO.en.md` y la primera
entrada de ambos CHANGELOG, verificado por
`scripts/verificar-version.sh` en CI.
