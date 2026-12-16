# Chase v0.7.0 — versión estable

[Español](version-0.7.0.md) · [English](version-0.7.0.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase v0.7.0 reúne en una versión estable el endurecimiento de la
primera segunda opinión y las funcionalidades de uso diario de la
ronda dos, sin perder su norte: capaz y económico por sí solo, sin
servidor ni GemBridge obligatorios, lo frecuente a 0 tokens,
presupuesto duro y lenguaje natural sin comandos que aprender.

## Novedades

- Recordatorios completos con snooze, recurrencias y resumen de la
  mañana, sobre el cron seguro sin shell.
- Bóveda de notas, listas y tareas separada de la memoria episódica,
  con reemplazo por entidad y borrado explícito.
- Notas de voz económicas en Telegram y WhatsApp, con límites antes
  de descargar y una sola transcripción configurable.
- Clima sin clave, titulares RSS deduplicados y TRM oficial del
  dólar, citados con fuente y hora.
- Lectura de archivos CSV, XLSX, ODS, DOCX, ODT y JSON en el
  binario, con ficha y totales a 0 tokens.
- Estado atómico con locks y `schema_version`, ledger por chat,
  anti-inyección indirecta, PDF por etapas con BM25, fallback con
  backoff y circuit breaker.
- API y modelo a elección con **un proveedor compatible como preset de entonces** (hoy el recomendado es OpenRouter); la API de Google
  con tier gratis oficial es solo una opción de compatibilidad y
  respaldo, sin rotar claves ni evadir cuotas.
- Navegador y lector web universal integrados por defecto, canales
  Telegram y WhatsApp con allowlist/pairing, cron seguro, instalador
  guiado y GemBridge opcional con fallback local.
- `chase -version` y el estado del agente muestran la versión.

## Instalación y actualización

Descarga el paquete de tu sistema o `Chase.apk` desde
[Releases](https://github.com/iglm/chase/releases/tag/v0.7.0), o usa
el instalador por terminal de [instalacion.md](instalacion.md), que
siempre trae la última versión estable. Verifica `SHA256SUMS.txt`.
El APK requiere Android 8.0+ y va firmado con la clave local del
proyecto; para Play hará falta la clave del dueño y la ficha completa.

## Límites honestos

La transcripción de voz por defecto (`whisper-1` vía el proveedor configurado) es
configurable y debe probarse contra la API real de cada dueño. La
visión de fotos todavía pregunta la intención antes de gastar; no
describe imágenes por defecto. WhatsApp necesita número y ruta
propios. Publicar en redes sigue siendo decisión humana.
