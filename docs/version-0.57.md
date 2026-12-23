# Chase 0.57 — Cosecha GitHub adicional P0/P1 segura (M-386)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Esta versión implementa la cosecha adicional del informe del
2026-12-23 reimplementando patrones en Go puro con solo biblioteca
estándar, sin copiar código ajeno y sin dependencias nuevas. El
paquete nuevo es `internal/cosechagithub` y la superficie principal
es `chase cosecha ayuda`, junto con `chase doctor --json` como
autoprueba determinista a cero tokens.

## Qué entró

- MCP con lista blanca y aprobación por herramienta de un solo uso,
  atada al hash de los argumentos, y catálogo MCP aislado que filtra
  licencias no cosechables y exige aislamiento declarado para
  herramientas que escriben o usan red.
- Memoria local BM25 exportable a Markdown, con escaneo de secretos
  antes de guardar, propuestas de cambio revisables que solo se
  aplican con aprobación humana y grafo de relaciones entre recuerdos.
- Formularios de terminal sin dependencias, pasarela con presupuesto
  en pesos colombianos, caché con vencimiento y failover ordenado por
  costo, y plan de navegador aprobado solo para http/https que
  complementa a Lightpanda y rechaza evadir muros o captchas.
- Almacén local JSONL append-only con fsync como patrón equivalente
  declarado a SQLite sin CGO, vigilancia de carpetas autorizadas con
  debounce y goroutine cancelable, snapshot con manifiesto de hashes
  y deshacer, referencias a llavero sin secretos en texto plano y
  backoff exponencial con tope y cancelación.
- Automatizaciones declarativas reanudables por checkpoint, límites
  de herramientas, detección opcional de Ollama y LocalAI sin embeber
  ningún motor, panel local ligero en loopback, verificador
  independiente del productor, evaluación determinista de sesiones y
  compresión reversible de contexto por hash que nunca vuelve
  telegráfica la respuesta final.

## Qué no entró y por qué

SQLite sin CGO, chromedp, go-git, las librerías de llavero y la TUI
de Charm no entran como dependencias en esta versión porque su peso
y su comportamiento en Android y Termux no están medidos en casa;
entran sus patrones seguros con biblioteca estándar. Lo rechazado
del informe —rotar planes pagos, inyección anti-bot, descarga de
libros con riesgo de derechos, extracción masiva de contactos,
WhatsApp no oficial, sincronizar sesiones autenticadas, OSINT de
correo y automatización de navegador sin auditoría— no entra.

## Contrato para ChaseOS y la vitrina

ChaseOS consume el binario linux-amd64 del asset
`chase-linux-amd64.tar.gz` de la release y verifica la instalación
ejecutando `chase doctor --json`, que debe responder con
`"ok": true` y la versión esperada. La vitrina genera su
`latest.json` con `chase cosecha latest <tag> <assets...>` a partir
de los datos reales de la release, con `SHA256SUMS.txt` como fuente
de huellas. Chase Desktop expone la misma autoprueba en
`/api/cosecha/doctor` y comparte la configuración
`CHASE_COSECHA_DIR` con la línea de comandos.
