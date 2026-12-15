# Chase — agente liviano en Go, memoria cerebro y presupuesto de tokens

[Español](README.md) · [English](README.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

> Chase lleva el nombre del Shih Tzu de Lucas: pequeño, fiel y siempre atento, sin gastar de más.

Un agente personal que **no quema tokens**: lo frecuente se responde
con scripts deterministas (0 tokens), la memoria vive en archivos
Markdown estilo cerebro y solo entran al prompt los fragmentos que
caben en un presupuesto cerrado. Go, solo biblioteca estándar, un
binario único.

## Por qué quema tokens un agente pesado

1. Mete el historial completo en cada turno.
2. Carga todas las skills y herramientas siempre, se usen o no.
3. Llama al modelo hasta para decir la hora.
4. No tiene presupuesto: si el contexto crece, la factura crece.

Arquitectura completa, instalador y correcciones de conversación:
[docs/arquitectura.md](docs/arquitectura.md) · [docs/setup.md](docs/setup.md).

## Cómo lo evita este diseño

| Pieza | Qué hace | Ahorro |
|---|---|---|
| Router determinista | Hora, fecha, presupuesto, búsqueda en memoria sin modelo | 100 % en lo frecuente |
| Memoria cerebro | `MEMORY.md` índice <10 KB + temas + diarios + handoff + carta | Nada se carga entero |
| Búsqueda BM25 | Solo fragmentos relevantes, tope en bytes | Contexto mínimo |
| Empacador | Prompt = línea de sistema + fragmentos que caben + pregunta | Presupuesto duro |
| Presupuesto | Tope por turno y por día, ledger JSONL, falla cerrado | Nunca gasto sorpresa |
| Modelo por niveles | Barato para el diario, fuerte solo si se pide | Costo por tarea |
| Skills bajo demanda | Índice de una línea; el cuerpo carga solo si el tema coincide | Sin catálogo gigante |

## Uso

```bash
go build -o chase ./cmd/chase
./chase setup                          # instalador guiado, como Hermes: API, Telegram, WhatsApp, dueño, GemBridge
./chase "¿qué hora es?"                 # determinista, 0 tokens
./chase "busca: presupuesto tokens"     # memoria, 0 tokens
./chase -dry "¿cómo ahorro tokens?"     # muestra prompt y estimación
CHASE_API_KEY=... CHASE_MODEL_CHEAP=... ./chase "pregunta abierta"
```

Proveedor por defecto: **7API** (`https://7api.st/v1`, compatible con OpenAI),
modelo diario `glm-5.3-flash`. La clave va solo por la variable de
entorno `SEVENAPI_API_KEY`, nunca en archivos ni en el chat; `.env.example`
trae solo los nombres. Sin clave, el agente trabaja en modo determinista + memoria.
Se puede cambiar con `CHASE_API_BASE`, `CHASE_MODEL_CHEAP` y `CHASE_MODEL_STRONG`.

## Estructura

```
cmd/chase/        CLI
internal/router/   intenciones deterministas (0 tokens)
internal/memory/   cerebro Markdown + BM25
internal/packer/   prompt mínimo bajo presupuesto, skills bajo demanda
internal/budget/   topes y ledger de tokens
internal/model/    cliente OpenAI-compatible, niveles barato/fuerte
internal/agent/    núcleo compartido CLI/Telegram
internal/telegram/ canal Telegram, pairing aprobado por el dueño
internal/whatsapp/ canal WhatsApp, webhook + allowlist
internal/gembridge/ GemBridge MCP opcional, solo lectura + fallback local
internal/setup/    instalador guiado bilingüe (chase setup), secretos ocultos, env 600
examples/cerebro/  memoria de ejemplo (ficticia)
docs/              diseño completo ES/EN
```

## Estado

Versión estable v0.13.0 probada con `go vet`, `go test ./...` y corrida
`-dry` en CI. Canal Telegram listo (long polling, chats privados,
pairing: el dueño aprueba códigos/IDs con `/approve` desde su
Telegram, como Hermes): ver [docs/telegram.md](docs/telegram.md). Necesita
un bot propio de BotFather; no reutilizar el token de otro bot en
marcha. WhatsApp listo en paralelo (webhook localhost, allowlist): ver [docs/whatsapp.md](docs/whatsapp.md). GemBridge opcional listo (manos en el servidor, solo lectura,
fallback local sin dependencia): ver [docs/gembridge.md](docs/gembridge.md).
Instalador guiado listo (ver [docs/setup.md](docs/setup.md)): va mostrando
API, canales, dueño y GemBridge paso a paso y escribe el entorno con 600.
Saludo, identidad, «¿qué modelo eres?» y `/status` responden natural y
veraz con 0 tokens; la memoria solo entra si es relevante (sin
contaminar saludos ni preguntas ajenas) y el ledger no guarda preguntas.
Pendiente: número propio, herramientas de escritura con aprobación,
compactación de sesión.

Internet, X/Facebook oficiales y cron seguro: [docs/internet-social-cron.md](docs/internet-social-cron.md) — `web:`, `lee:`, `investiga:`, `x:`, `facebook:`, `programa: diario 07:00 :: web: …`, `chase -scheduler`. Todo enlace público lo lee el motor [lectura-web-universal](https://github.com/iglm/lectura-web-universal) (metadatos primero, 0 tokens).

## Instalación

Linux, Windows, macOS y Termux/Android, sin Python: [docs/instalacion.md](docs/instalacion.md). Binarios en [Releases](https://github.com/iglm/chase/releases).

Sin comandos que aprender: intención natural (web, enlaces, cron, Gemini) y texto largo por trozos: [docs/natural-y-texto-largo.md](docs/natural-y-texto-largo.md).

Android nativo (APK, sin Termux): [docs/android.md](docs/android.md) — chat, configuración cifrada con Keystore y servicio Telegram/cron en el teléfono.

API/modelo a elección (7API por defecto, cualquier compatible con OpenAI sin listado infinito) y **cadena de respaldo automática** tipo Hermes: `CHASE_FALLBACK_MODELS` y `CHASE_FALLBACKS` (`base|modelo|clave`).

Endurecimiento (segunda opinión) y opción Gemini gratis oficial configurable (el preset sigue siendo 7API): [docs/endurecimiento.md](docs/endurecimiento.md) — estado atómico con locks, PDF por etapas, anti-inyección, cron validado y fallback con circuit breaker, sin perder la esencia.

Uso diario (ronda 2): recordatorios con snooze, bóveda de notas/listas/tareas, notas de voz, clima/titulares/TRM, ofimática y copia en una frase: [docs/uso-diario.md](docs/uso-diario.md).

Herramientas locales embebidas en Go (router tool-first, citas de fuentes, mismo `libchase.so` en Android sin recompilar salvo release): [docs/herramientas-locales.md](docs/herramientas-locales.md).

Chase como mini sistema operativo dentro del instalable (capas, kernel router, permisos, memoria, canales, actualización y límites Android/Play): [docs/sistema-operativo-chase.md](docs/sistema-operativo-chase.md).

Chase en cada plataforma (Linux, macOS, Windows, Android APK y Termux: poderoso en todas, limitaciones Android honestas sin imponerlas al escritorio, Termux más libre que el APK, tabla de qué esperar en cada una): [docs/plataformas.md](docs/plataformas.md).

Universal y móvil sin depender de ninguna tienda (Android: AlarmManager, WorkManager y servicio en primer plano pieza por pieza, APK firmado propio por sideload, F-Droid, Termux y PWA/companion; iPhone futuro con `gomobile bind` → XCFramework y cáscara SwiftUI, App Store/TestFlight/AltStore UE y límites de fondo iOS de frente; tabla de compilación Go `GOOS`/`GOARCH`; el tamaño del archivo no importa, el presupuesto de tokens sí): [docs/universal-movil.md](docs/universal-movil.md).

Medición real de ahorro de 14 días (ledger con turnos y gasto del proveedor, informe en lenguaje natural y CLI, ahorro estimado con línea base declarada): [docs/medicion-ahorro.md](docs/medicion-ahorro.md).

Voz y OCR nativos en Android (dictado y lectura del sistema, OCR Tesseract en el teléfono empaquetable en la versión estable, sin inflar tokens y con límites honestos): [docs/voz-ocr-android.md](docs/voz-ocr-android.md).

Estado actual (herramientas en el binario hoy, cómo cita sus fuentes y qué sigue pendiente, sin anunciar nada que no exista): [docs/ESTADO.md](docs/ESTADO.md).

Notas de la versión estable v0.13.0: [docs/version-0.13.0.md](docs/version-0.13.0.md). Documentos/proyecto/agenda/correo: [docs/documentos-proyecto-agenda-correo.md](docs/documentos-proyecto-agenda-correo.md). Notas v0.9.0: [docs/version-0.9.0.md](docs/version-0.9.0.md). Notas anteriores: [docs/version-0.8.0.md](docs/version-0.8.0.md).

Memoria semántica local para carpetas/libros pesados (BM25 + conceptos ES/EN, vectores int8 persistentes, 0 tokens) y primera carpeta en 2 minutos sin comandos («mi primera carpeta es ~/Libros» → «busca abonado en mi carpeta»): [docs/memoria-semantica-primera-carpeta.md](docs/memoria-semantica-primera-carpeta.md).
## Por qué Chase frente al top de agentes

Chase gana donde importa el costo por turno: herramientas locales primero, offline en lo frecuente, contexto mínimo y modelo de frontera solo escaso. En la misma labor medida gastó 772 tokens frente a 15.565 de Hermes. Comparación honesta, agente por agente, con debilidades: [docs/comparativa-agentes.md](docs/comparativa-agentes.md).

Catálogo maestro de 120 herramientas deterministas (12 familias, despacho por nombre, 0 tokens): [docs/version-0.13.0.md](docs/version-0.13.0.md).
