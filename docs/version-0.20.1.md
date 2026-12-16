# Chase 0.20.1 — trabajo de campo genérico e instaladores visibles

[Español](version-0.20.1.md) · [English](version-0.20.1.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Trabajo de campo a 0 tokens, genérico y local:** registro de
  fincas/lotes/caficultores en Excel/CSV, cruce por código (el
  código manda, el nombre no), programación de visitas S/N,
  viáticos con km estimados marcados, seguimientos de entrega y
  pendientes. Se pide en lenguaje natural: «estado de campo»,
  «programación de visitas», «viáticos», «pendientes de campo»,
  «finca <código>», «busca finca <nombre>», con la carpeta
  autorizada en el mensaje o en `CHASE_FIELDWORK_DIR`. Los datos
  viven solo en tu equipo; nada se sube ni va a un modelo, y tu
  Excel original nunca se toca.
- **Instaladores imposibles de perder:** el README abre con los
  comandos de instalación de un solo paso (Windows PowerShell,
  Linux/macOS/Termux y APK Android) y una tabla de descarga
  directa por plataforma (Windows `.zip` con `chase.exe`, APK,
  Linux `.tar.gz`/`.deb`, macOS Intel/Apple Silicon, Termux y
  `SHA256SUMS.txt`). Ya instalado, `/update` sube solo.
- Estados del mapa de capacidades actualizados a lo realmente
  disponible en la versión estable.
