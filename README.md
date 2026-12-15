# Chase — agente liviano en Go que no quema tokens

[Español](README.md) · [English](README.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

> Chase lleva el nombre del Shih Tzu de Lucas: pequeño, fiel y
> siempre atento, sin gastar de más.

Chase es un agente personal en **un solo binario Go** pensado para
una regla simple: **las manos hacen el trabajo; la boca solo
explica**. Lo frecuente se resuelve con herramientas locales
deterministas a **0 tokens**; la memoria vive en archivos Markdown
estilo cerebro y solo entran al prompt los fragmentos relevantes
que caben en un presupuesto duro. El modelo entra al final, escaso,
cuando hace falta redactar o razonar sobre evidencia ya reunida.

**Chase no depende de servidor, de GemBridge ni de Gemini.**
Funciona completo y solo, offline en lo frecuente. GemBridge es una
mano externa **opcional** para encargos grandes; si no está, Chase
sigue igual y el encargo espera.

Versión actual del código: **0.15.0**
([notas](docs/version-0.15.0.md)). Instaladores y APK se publican
por versión estable en
[Releases](https://github.com/iglm/chase/releases); un Chase ya
instalado se actualiza con `/update` (checksum SHA-256 verificado,
respaldo de la versión anterior, sin checksum no instala).


![Arquitectura de Chase](docs/assets/arquitectura-chase.svg)

![Tokens: Chase frente a Hermes](docs/assets/tokens-chase-vs-hermes.svg)

![120 herramientas deterministas](docs/assets/herramientas-120.svg)

![GemBridge opcional](docs/assets/gembridge-opcional.svg)

![Plataformas](docs/assets/plataformas-chase.svg)

## Por qué no quema tokens

Un agente pesado mete el historial completo en cada turno, carga
todas las skills siempre y llama al modelo hasta para decir la
hora. Chase hace lo contrario:

| Pieza | Qué hace |
|---|---|
| Router determinista | Hora, fecha, estado, presupuesto y búsqueda en memoria sin modelo |
| Herramientas locales primero | Cálculo, conversión, datos, documentos y planificación exactos en Go, 0 tokens |
| Memoria cerebro | `MEMORY.md` índice <10 KB + temas + diarios; búsqueda BM25/semántica local, solo fragmentos relevantes |
| Empacador con presupuesto | Sistema corto + hilo + fragmentos que caben + pregunta; tope por turno y por día, ledger JSONL, falla cerrado |
| Modelo por niveles | Barato para el diario, fuerte solo escaso y explícito; cadena de respaldo automática verificada por sondas |
| Skills bajo demanda | Índice de una línea; el cuerpo carga solo si el tema coincide |
| Plan antes de ejecutar | Plan de 5 campos, pasos con estado y evidencia, ejecución en lote de pasos locales, done-check |

Evidencia pública, reproducible en este repo: en la misma labor
medida Chase gastó **772 tokens frente a 15.565 de Hermes**
([docs/chase-vs-hermes.md](docs/chase-vs-hermes.md)); batería de
**1.000 pruebas offline en 1.000/1.000**
([docs/pruebas-1000.md](docs/pruebas-1000.md)); benchmark
profesional con fallas documentadas, no escondidas
([docs/benchmark-profesional.md](docs/benchmark-profesional.md));
comparación honesta agente por agente, con debilidades
([docs/comparativa-agentes.md](docs/comparativa-agentes.md)).

## Qué trae hoy

- **Lenguaje natural sin comandos que aprender**: buscar, leer un
  enlace, recordar, programar, crear un proyecto o encargar a
  Gemini se pide en frases normales. Los comandos (`/update`,
  `/goal`, `/status`) existen, pero no son obligatorios.
- **Herramientas precargadas en Go**: calculadora y conversiones
  (arroba, carga de café, fanegada incluidas), encadenamiento
  multi-paso de finanzas/estadística/agro, catálogo maestro de
  **120 herramientas deterministas**, suite universal y suite
  avanzada Excel/PDF/repos. Todo local, sin shell.
- **Datos, formatos y libros pesados**: CSV/TSV/JSON con números
  colombianos, ofimática, conversión con acta SHA-256, PDF con
  citas por página (mapa ToUnicode, nunca cita texto ilegible),
  EPUB y carpeta completa tipo NotebookLM con memoria semántica
  local y citas por documento.
- **Internet citado**: lectura de enlaces públicos sin cuenta ni
  cookies (motor
  [lectura-web-universal](https://github.com/iglm/lectura-web-universal)),
  búsqueda sin clave por defecto, síntesis con fuentes [1][2] y
  puerta que bloquea citas inventadas. Clima, titulares RSS y TRM
  oficial siempre con fuente y hora.
- **Uso diario**: recordatorios con snooze, notas/listas/tareas,
  agenda local con exportación `.ics`, documentos, modo proyecto,
  correo local que **nunca envía solo**, automatizaciones seguras
  sin shell, notas de voz con transcripción declarada.
- **Canales**: CLI, APK Android nativo (chat, configuración
  cifrada con Keystore, voz y OCR en español en el teléfono),
  Telegram con pairing aprobado por el dueño, WhatsApp con
  allowlist que falla cerrado, cron seguro sin shell.
- **`/goal`, planificador y mejorador de prompts**: meta
  persistente planificada, motor de planes con dependencias y
  evidencia obligatoria, y autotraductor de peticiones a 0 tokens.
- **Delegación opcional a Gemini vía GemBridge**: contrato
  `chase-gembridge-v1`, encargo con lease atómico y heartbeat,
  entrega con evidencia y hashes, verificación mecánica en Chase.
  Productor ≠ verificador. Sin GemBridge, nada de esto es
  requisito. Ver
  [docs/contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md).

## Modelo y claves

Proveedor por defecto: **7API** (`https://7api.st/v1`, compatible
con OpenAI), modelo diario `glm-5.3-flash`, fuerte escaso
`gpt-6.3-astra`, alternativa `claude-opus-5-5`, con cadena de
respaldo automática. Cualquier API compatible con OpenAI sirve
cambiando base, modelo y clave; la API de Google con tier gratis
es solo una opción configurable, el preset sigue siendo 7API.
Detalle y sondas: [docs/modelos-7api.md](docs/modelos-7api.md).

La clave va **solo por variable de entorno** (`SEVENAPI_API_KEY`),
nunca en archivos del repo ni en el chat; `.env.example` trae solo
nombres. Sin clave, Chase trabaja determinista + memoria a
0 tokens. El ledger nunca guarda el texto de las preguntas.

## Instalación y uso

Linux, macOS, Windows, Termux y APK Android:
[docs/instalacion.md](docs/instalacion.md) ·
[docs/android.md](docs/android.md) ·
[docs/plataformas.md](docs/plataformas.md) (qué esperar en cada
plataforma, limitaciones Android honestas sin imponerlas al
escritorio).

```bash
go build -o chase ./cmd/chase
./chase setup                 # instalador guiado: API, canales, dueño, GemBridge opcional
./chase "¿qué hora es?"        # determinista, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase -dry "¿cómo ahorro tokens?"   # muestra prompt y estimación
```

## Estructura

```
cmd/chase/     CLI y servicios (Telegram, WhatsApp, scheduler)
internal/      46 paquetes: router, tools, memory, plan, goal,
               budget, model, library, pdfread, datatable,
               delegate, gembridge, telegram, whatsapp, updater…
android/       APK nativo; el mismo binario Go va como libchase.so
docs/          documentación bilingüe ES/EN (52 pares)
benchmarks/    arnés y datos crudos reproducibles
examples/      cerebro de ejemplo ficticio
deploy/        unidades systemd de ejemplo
scripts/       instaladores de una línea
```

Go 1.23, biblioteca estándar; única dependencia:
`github.com/iglm/lectura-web-universal` (motor propio de lectura
web). Sin shell arbitrario, sin cookies de sesión, sin plugins
descargables, anti-SSRF, allowlist que falla cerrado y estado
atómico con permisos 0600. Endurecimiento completo:
[docs/endurecimiento.md](docs/endurecimiento.md) ·
[docs/blindaje-integral-chase-go.md](docs/blindaje-integral-chase-go.md).

## Estado y límites honestos

Foto completa y verificable: [docs/ESTADO.md](docs/ESTADO.md) ·
arquitectura: [docs/arquitectura.md](docs/arquitectura.md) ·
herramientas: [docs/herramientas-locales.md](docs/herramientas-locales.md).

Pendientes declarados, no disfrazados: número propio de WhatsApp
para envío real, prueba de voz/OCR en teléfono real del dueño,
iPhone diseñado pero no construido (exige Mac/Xcode), APK firmado
con clave local (no Play Store; Chase no depende de ninguna
tienda) y medición real de ahorro de 14 días en curso para
confirmar la proyección anual. Auditoría de poda del repo:
[docs/auditoria-poda-repo.md](docs/auditoria-poda-repo.md).
