# Actualización, /goal, planificación y mejorador de prompts

[Español](update-goal-plan-prompt.md) · [English](update-goal-plan-prompt.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Cuatro piezas pedidas por Lucas el 2026-12-15, todas sin quemar
tokens como Hermes: herramientas locales primero, modelo solo si
hace falta y con presupuesto cerrado.

## /update y búsqueda periódica

- `/update` o «busca actualizaciones»: consulta la última release
  de GitHub y dice si estás al día. 0 tokens de modelo.
- `/update aplicar` o «actualízate»: descarga el instalador de tu
  plataforma, verifica SHA-256 contra `SHA256SUMS.txt`, guarda
  respaldo `.prev` y reemplaza el binario atómicamente. Sin
  checksum no instala; si algo falla, nada queda a medias.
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
