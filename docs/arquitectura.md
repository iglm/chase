# Arquitectura de Chase: poderoso con casi 0 tokens

[Español](arquitectura.md) · [English](arquitectura.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase es un agente personal en Go (solo biblioteca estándar, un
binario único) diseñado contra el problema real de los agentes
pesados: **queman tokens en cada turno** porque cargan historial,
catálogos de skills/herramientas y llaman al modelo hasta para
saludar. Chase invierte el orden: lo frecuente cuesta **0 tokens**,
la memoria entra solo si es relevante y el modelo es el último
recurso, siempre con presupuesto cerrado.

«Casi 0» es honesto: una pregunta abierta sí usa el modelo. Lo que
desaparece es el gasto tonto — saludos, estado, hora, identidad,
búsqueda en memoria y comandos nunca llegan al modelo.

## El flujo de cada mensaje

```
mensaje (CLI / Telegram / WhatsApp)
  │
  1. Router determinista ── saludo, identidad, modelo, /status,
  │                          hora, fecha, presupuesto, ayuda,
  │                          comandos desconocidos        → 0 tokens
  2. GemBridge explícito ── solo si el mensaje empieza por
  │                          «gembridge:», solo lectura    → 0 tokens
  3. Memoria cerebro ────── BM25 con stopwords y umbral de
  │                          relevancia; sin fragmentos débiles
  4. Empacador ──────────── persona + identidad real + solo la
  │                          memoria relevante que cabe
  5. Modelo por niveles ─── barato (OpenRouter recomendado); fuerte solo
  │                          si se pide; tope duro de salida
  6. Ledger ─────────────── tokens entrada/salida y ruta; nunca
                             el texto de la pregunta
```

## Las piezas y por qué ahorran

| Pieza | Qué hace | Ahorro / garantía |
|---|---|---|
| Router determinista (`internal/router`) | Saludo natural según la hora, identidad y modelo configurado reales, `/status` real, hora/fecha, presupuesto, ayuda, gracias/despedida, comandos desconocidos con puntero a `/help` | 100 % en lo frecuente; nunca inventa el modelo |
| Memoria cerebro (`internal/memory`) | Markdown plano: índice `MEMORY.md` <10 KB, temas, diarios, handoff, carta. BM25 sobre párrafos, tope en bytes, máximo 6 fragmentos | Nada se carga entero; la memoria vive en archivos, no en el prompt |
| Puerta de relevancia | Stopwords ES/EN fuera, términos deduplicados, fragmentos bajo el 35 % del mejor (o bajo el piso absoluto) se descartan | Un saludo o una pregunta ajena reciben **cero** memoria: sin contaminación |
| Empacador (`internal/packer`) | Persona Chase + identidad/modelo real + solo memoria relevante que cabe en el presupuesto; sin memoria relevante, la sección ni existe | Prompt mínimo; el modelo puede decir qué modelo es sin alucinar |
| Presupuesto y ledger (`internal/budget`) | Tope por turno (2000 entrada / 500 salida) y por día (50000), estimación conservadora, falla cerrado, ledger JSONL 600 **sin texto de preguntas** | Nunca gasto sorpresa; la contabilidad no contamina memoria ni registros |
| Modelo por niveles (`internal/model`) | Cliente compatible con OpenAI; OpenRouter recomendado (`openrouter/auto`), fuerte opcional; clave solo por entorno | Costo por tarea, no por conversación |
| Android nativo (`android/`) | APK con el binario Go embebido como `libchase.so` arm64, UI Java, secretos cifrados con Keystore, servicio en primer plano Telegram/cron; sin Termux ni servidor | El teléfono es el anfitrión; mismo núcleo y presupuesto |
| Skills bajo demanda | Índice de una línea (~15 tokens); el cuerpo carga solo si el tema coincide y cabe | Sin catálogo gigante en cada turno |
| GemBridge opcional (`internal/gembridge`) | MCP en el servidor del dueño, explícito (`gembridge:`), solo lectura por defecto, timeout 5 s, circuit breaker, salida truncada, fallback local declarado | Manos poderosas sin depender del servidor ni cargar herramientas |
| Telegram (`internal/telegram`) | Long polling, chats privados, allowlist que falla cerrado, pairing aprobado por el dueño (`/approve <código>`, como Hermes), códigos como hash, estado 600 | Extraños cuestan 0 tokens; nadie depende de Muse para dar acceso |
| WhatsApp (`internal/whatsapp`) | Webhook Cloud API oficial o Evolution separado, allowlist que falla cerrado, grupos/estados/propios ignorados, deduplicación, localhost por defecto | La puerta grande, sin tocar el número de otro agente |
| Encargos (`internal/delegate`) | Tareas grandes al espacio conjunto GemBridge: Chase deja el encargo, Gemini reclama con lease atómico y ejecuta, Chase verifica con evidencia | 0 tokens de Chase; productor ≠ verificador |
| Instalador (`internal/setup`) | `chase setup`: asistente guiado bilingüe tipo Hermes | Instalar sin saber qué variable va dónde |

## Conversación que se siente bien (correcciones 2026-12-15)

Lucas probó Chase y la experiencia era mala: el saludo, `/status` y
«¿qué modelo eres?» caían al modelo con memoria irrelevante. Quedó
corregido y fijado con pruebas de conversación:

- **Saludo natural y determinista:** «¡Buenas tardes! Soy Chase 🐶…»
  según la hora, 0 tokens, sin volcar memoria. «Hola, ¿qué hora
  es?» saluda y responde la pregunta real.
- **Identidad y modelo veraces:** «¿qué modelo eres?» responde el
  modelo y proveedor realmente configurados (p. ej.
  `openrouter/auto` vía OpenRouter), o admite que no hay modelo y cómo
  conectarlo. La misma identidad real va inyectada en el prompt.
- **`/status` real:** modelo/proveedor, tokens de hoy contra el tope
  diario, topes por turno, tamaño de la memoria y GemBridge
  encendido/apagado. Sin secretos.
- **Sin secuestros:** «¿cómo ahorro tokens?» es pregunta abierta
  para el modelo, no un parte de presupuesto; «¿cuántos tokens he
  gastado?» sí es determinista.
- **Comandos desconocidos** responden con ayuda, no con un volcado.
- **Sin modelo** la respuesta es honesta y amable (qué falta y
  `chase setup`), con a lo sumo 2 fragmentos relevantes, nunca el
  volcado crudo de memoria de antes.

## Instalador guiado (`chase setup`)

Como Hermes: va mostrando cada paso y pidiendo cada dato, en
español o inglés. Detalle completo en [setup.md](setup.md).

1. **Modelo:** OpenRouter recomendado, otra API oficial/local compatible o sin modelo;
   URL base, modelo barato/fuerte y clave **oculta** al teclear
   (terminal sin eco en Linux).
2. **Telegram:** cómo crear el bot propio con BotFather, token
   oculto, ID del dueño y aprobados extra.
3. **WhatsApp:** Cloud API oficial o Evolution separado, números
   permitidos y credenciales ocultas.
4. **GemBridge opcional:** URL, token oculto y herramientas.
5. **Memoria y registro:** carpeta cerebro y ledger.

Validación en el momento (URL https —http solo localhost—, formato
de token, IDs, números), prueba de conexión opcional sin gastar
tokens de modelo (`GET /models`, `getMe`), resumen con secretos
**enmascarados** y escritura atómica del entorno con permisos
**600** y respaldo 600 del archivo anterior. Ningún secreto se
imprime en pantalla, errores ni registros.

## Seguridad

- Claves y tokens solo por entorno o por el archivo 600 del
  instalador; nunca en el repo, el chat ni los registros.
- Allowlist que falla cerrado en ambos canales: un extraño cuesta
  0 tokens y solo puede pedir acceso por pairing.
- GemBridge solo lectura por defecto; escritura/ejecución se
  rechaza salvo lista explícita del dueño.
- Presupuesto que falla cerrado: agotado el día, Chase responde
  determinista o se niega, nunca quema en silencio.
- Un canal, un dueño: bot y número propios; nunca reutilizar los
  de Hermes ni de otro agente en marcha.

## Despliegue

```bash
go build -o chase ./cmd/chase
./chase setup -setup-out /etc/chase/chase.env   # guiado, 600
./chase -telegram -cerebro /opt/chase/cerebro -ledger /var/lib/chase/ledger.jsonl
./chase -whatsapp -cerebro /opt/chase/cerebro -ledger /var/lib/chase/ledger.jsonl
```

Servicios systemd de ejemplo en `deploy/`. Chase corre en paralelo
a Hermes: se comparan gasto (ledger) y calidad antes de mover
cualquier canal principal.

## Límites honestos y ruta

- Pregunta abierta = modelo, con presupuesto; «casi 0» no es 0.
- Sin historial de conversación por diseño (es lo que quema
  tokens); la continuidad vive en la memoria cerebro.
- Pendiente: herramientas de escritura con aprobación acotada,
  compactación de sesión, número WhatsApp propio en producción.
