# Actualización, /goal, planificación y mejorador de prompts

[Español](update-goal-plan-prompt.md) · [English](update-goal-plan-prompt.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Cuatro piezas pedidas por Lucas el 2026-12-15, todas sin quemar
tokens como Hermes: herramientas locales primero, modelo solo si
hace falta y con presupuesto cerrado.

## /update y búsqueda periódica

- `/update` a secas (o «actualízate») **se actualiza solo**, sin
  pedir «aplicar»: consulta la última release de GitHub, descarga
  el instalador de tu plataforma, verifica SHA-256 contra
  `SHA256SUMS.txt`, guarda respaldo `.prev` y reemplaza el binario
  atómicamente. Sin checksum no instala; si algo falla, nada queda
  a medias. 0 tokens de modelo. El alias viejo `/update aplicar`
  sigue valiendo.
- Al actualizar (y también si ya estás al día) Chase muestra un
  **informe pequeño de mejoras**: título y viñetas de las notas de
  la release, o del documento `docs/version-X.Y.Z.md` del tag si la
  API de GitHub dio 403. Nunca bloquea la actualización.
- «busca actualizaciones» / «hay actualización» solo consultan y
  avisan, sin aplicar.
- Al iniciar el chat en terminal o el desktop, Chase saluda con
  su **carita Shih Tzu en código** (ASCII, sin imágenes).
- Búsqueda periódica: el programador (`chase -scheduler`) revisa
  cada 24 horas (`CHASE_UPDATE_INTERVAL_HOURS`) y avisa si hay
  versión nueva, para que ningún cliente se quede en una versión
  vieja sin saberlo. Solo aplica sola si el dueño pone
  `CHASE_AUTO_UPDATE=1`. Apagar la búsqueda: `CHASE_UPDATE_CHECK=off`.
- Android: el APK se actualiza instalando el nuevo APK de la
  release (sin depender de Google Play); `/update` avisa la versión.

## /goal

- `/goal <meta>` o «mi meta es …»: guarda una meta persistente ya
  planificada, con pasos, criterios y preguntas.
- `/goal`: estado y siguiente paso. `/goal completar`,
  `/goal pausar`, `/goal reanudar`, «paso 2 hecho»,
  «agrega criterio …». Todo local, 0 tokens, archivo `meta.json`
  atómico 0600 junto al ledger (`CHASE_GOAL_PATH`).

## Planificación previa

- «planifica: <misión>» devuelve antes de ejecutar: objetivo,
  tipo, pasos, herramientas locales, presupuesto de tokens (0 si
  basta herramienta), riesgos, verificación y preguntas si falta
  un dato clave. Una buena planificación ahorra horas de trabajo.

## Mejorador de prompts (autotraductor de peticiones)

- «mejora este prompt: …» corrige typos comunes, estructura la
  petición en Objetivo/Contexto/Restricciones/Salida/Verificación
  sin inventar datos y pregunta lo ambiguo. 0 tokens.
- Además, cuando una petición abierta llega al modelo, su versión
  estructurada viaja en la misma llamada: el dueño no necesita
  saber prompt engineering y no se gasta una llamada extra.
