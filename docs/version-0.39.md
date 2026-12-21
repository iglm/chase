# Chase 0.39 — Campo híbrido offline, Termux al máximo, skills, arnés y puerta visual

[Español](version-0.39.md) · [English](version-0.39.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Lucas autorizó el 2026-12-21 redesplegar las actualizaciones en todos
los instaladores. Esta versión recoge todo lo construido ese día tras
la 0.38, sin perder nada y sin destruir la app ni el proyecto: contra
la base de la noche anterior van 113 archivos agregados, 51
modificados y cero eliminados. De Gemini solo entró lo que no
destruye Chase, contrastado contra el repositorio vivo.

## Qué trae

- **Modo campo híbrido offline, en todas las superficies** (no solo
  Termux): decisión local primero —herramientas deterministas a cero
  tokens, modelo local sin señal, nube cuando vuelve la cobertura—,
  caída al campo conservando el contexto de la sesión y fragmentos
  locales cuando la nube falla, cola offline idempotente por huella
  que sincroniza sola al reconectar sin duplicar, captura de nota de
  campo y GPS en palabras ordinarias y semáforo único de señal, nube,
  modelo local, Termux, cola y biblioteca. Guía Reno7 en
  [campo-hibrido.md](campo-hibrido.md).
- **Termux al máximo y APK cableada**: 40 capacidades Termux:API en
  palabras ordinarias con freno de confirmación del dueño para SMS y
  llamadas; la APK usa Termux por el intent oficial RUN_COMMAND con
  panel de semáforos, modo campo y modo pánico, cambios aditivos y
  reversibles. Guías: [termux-api-maximo.md](termux-api-maximo.md) ·
  [apk-termux.md](apk-termux.md).
- **termuxbridge y aprobaciones atómicas**: frontera de confianza con
  máquina de estados, idempotencia, protocolo estructurado, auditoría
  NDJSON rotativa, cancelación por grupo de procesos sin huérfanos y
  aprobaciones de un solo uso anti-replay (consumo atómico persistido
  antes de despachar). CLI `approvals` con inspect/prune.
  [termuxbridge.md](termuxbridge.md)
- **Herramientas locales nuevas**: shareinbox seguro con filtro de
  secretos en la frontera de ingreso, docdiff determinista con
  detector de contradicciones y CLI `diff-audit`, telemetría de costo
  y latencia que nunca bloquea con CLI `usage-summary`, localorch para
  que un modelo local pequeño sin tool-calling nativo use todas las
  herramientas Go, y router por perfiles genérico sobre el catálogo
  vivo completo de proveedores, nunca limitado a OpenRouter y 7api.
- **Skills y automejora real**: pack de la casa 16 más cosecha de
  google/skills 9 = 25 skills embebidas, catálogo seleccionable
  `/skills`, solo carga la skill que encaja; automejora con registro
  append-only encadenado por hash, propuestas con caso y prueba,
  cuarentena y aprobación solo con la palabra del dueño.
  [skills-y-automejora.md](skills-y-automejora.md)
- **Arnés recursivo gobernado** cosechado de Harness2:
  Propose–Probe–Compose con contraste conductual y evidencia, ocho
  componentes editables, candidato en cuarentena; componer nunca
  activa y activar exige compuerta de regresión y la palabra del
  dueño. [arnes-recursivo.md](arnes-recursivo.md)
- **Puerta visual única**: panel webui local en loopback servido por
  el mismo binario, onboarding de tres pasos con botones grandes,
  vistas de chat, comparador, aprobaciones y mantenimiento sin JSON
  crudo para el usuario normal (el JSON queda en modo técnico),
  lanzadores de un clic para Linux, Windows y Termux:Widget,
  atajos de widget y scripts start/stop/status, `START_HERE.md` y
  guía de producto honesta en [producto.md](producto.md).
- **Chase Xbox** para Modo Desarrollador (pantalla nativa en la
  consola, cerebro en el servidor por la API) y **`/api` reparado**
  como bloque de conexión listo para copiar; el selector de
  proveedores quedó en `/provider`.
- **Compuerta RAM reparada**: el umbral de devolución del heap se
  recalibró con las cifras medidas y la medición exige que cada
  réplica devuelva, no solo la mediana.

## Honesto

Falta la prueba real de Lucas en el Reno7 sin señal, la instalación
en su consola Xbox y la ISO en hardware real. El daemon único de la
0.38 sigue sin activarse en producción. La prueba en Linux y
Telegram sigue siendo la compuerta.
