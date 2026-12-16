# Endurecimiento — lista de la segunda opinión

[Español](endurecimiento.md) · [English](endurecimiento.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase nació para gastar casi nada: router determinista (0 tokens),
memoria cerebro por fragmentos, presupuesto duro con registro,
autónomo sin servidor ni GemBridge (eso es opcional), lenguaje
natural sin comandos. Esta lista endurece esa esencia; no la infla.
Cada mejora pasa la misma prueba: ¿ahorra o protege tokens, sirve
sin servidor y se usa hablando natural? Si no, no entra.

## Qué se aplicó

| Riesgo señalado | Corrección en Chase |
|---|---|
| Escrituras concurrentes / estado corrupto | `internal/statefile`: escritura atómica (temporal + rename, 0600) y lock de archivo entre procesos; sesión, ledger y acceso lo usan |
| Ledger sin separar por chat | Cada entrada puede llevar `chat` y `workspace`; total de hoy por chat sin guardar texto de preguntas |
| Esquema viejo rompe binario nuevo | `schema_version` en archivos de estado y migración automática no destructiva desde el formato anterior |
| Inyección indirecta en web/PDF/memoria | El contenido citado entra como **datos no confiables, nunca instrucciones**; órdenes disfrazadas dentro de una página se ignoran como instrucción |
| Cron sin shell pero con parámetros | Validación de payload: un trabajo no programa otro, sin `../`, fetch solo a URLs públicas (anti-SSRF) |
| Pairing Telegram / replay WhatsApp | Límite de intentos de pairing por ID con expiración; ventana de timestamp y deduplicación en webhook |
| Reintentos en cadena queman tiempo/saldo | Backoff corto entre respaldos y circuit breaker por proveedor; 400 no recorre la cadena |
| Deriva de memoria | Ponderación por tipo/frescura: índice y temas pesan más que diarios viejos; tope de tamaño por archivo |
| Referencias ambiguas («y eso?») | Registro de últimos artefactos del hilo: último enlace, PDF, tarea y cron, a 0 tokens |
| PDF largo revienta presupuesto | Lector por etapas `internal/pdfread`: ficha primero (páginas/tamaño/texto o escaneado), trozos con página, búsqueda BM25 y solo fragmentos relevantes al modelo; escaneado sin OCR se declara, no se inventa |
| Ruido antes de trocear | Filtro de encabezados/pies repetidos y números de página antes de partir texto largo |
| Instalación sin diagnóstico | `chase setup` explica errores en lenguaje llano (clave rechazada, modelo inexistente, sin red, saldo) y deja prueba de humo de 5 segundos + `doctor` |
| Presupuesto/privacidad opacos | «¿cuánto llevo hoy?» y «¿qué tienes guardado de este chat?» responden del registro local, 0 tokens |
| Salida siempre al tope | Perfiles livianos: «en breve», «en lista», «cita fuentes» ajustan el tope de salida |

## Lo que no cambió (la esencia)

- Lo frecuente sigue costando 0 tokens; lo abierto, presupuesto
  cerrado por turno y por día, falla cerrado.
- Sin servidor y sin GemBridge Chase sigue completo; GemBridge y
  Gemini son manos opcionales para tareas grandes.
- Sin comandos que aprender: intención natural en Telegram,
  WhatsApp, CLI y APK.
- Sin dependencias nuevas: Go, biblioteca estándar, un binario.
- Instaladores/APK no se recompilan en cada cambio; se empaqueta
  por versiones estables.

## Límites honestos

- PDF escaneado sin capa de texto necesita OCR externo; Chase lo
  declara en vez de alucinar.
- En Android sin servidor, el sistema puede matar procesos en
  segundo plano: Telegram/cron dependen de la app viva o de un
  equipo encendido.
- La compactación extractiva sin modelo puede perder matices; el
  hilo corto y los últimos artefactos reducen re-preguntas, no las
  eliminan.

Proveedor: el recomendado es **OpenRouter** (o una API oficial/local; no plataformas grises). Google Gemini (tier gratis oficial, clave de AI Studio) es solo una opción configurable en `chase setup` o con `GEMINI_API_KEY`; entra como respaldo, respetando límites, sin rotar claves ni evadir cuotas.

## Cercado system/user, truncamiento y cadena de fallback (2026-12-15)

- **Roles separados:** las instrucciones confiables viajan en el
  rol `system`; la pregunta del usuario y los datos citados
  (web, PDF, memoria, hilo, notas de texto largo) viajan en el
  rol `user`, con los datos dentro de cercas
  `<<<DATOS-NO-CONFIABLES-<nonce>>>` de nonce aleatorio por
  llamada. El contenido cercado no puede forjar su cierre y los
  marcadores de rol/plantilla de chat dentro se neutralizan.
  Las skills del dueño son configuración confiable y van en
  `system`. Aplica a chat, investigación web, PDF y texto largo.
- **Truncamiento = fallo reintentable:** `finish_reason=length`,
  contenido vacío o filtrado ya no se entrega como respuesta:
  la cadena baja automáticamente al siguiente modelo. Si ninguno
  responde completo, Chase entrega fuentes/fragmentos o resumen
  extractivo, nunca una respuesta cortada como si estuviera bien.
  El truncamiento no activa el circuit breaker (depende del
  prompt, no de la salud del endpoint).
- **Cadena automática al siguiente más barato:** si el modelo
  actual falla (red, clave, límite, 5xx, modelo inexistente,
  truncamiento, vacío), Chase prueba el siguiente de la cadena,
  y así hasta 5 intentos, con backoff corto y circuit breaker.
  Orden: principal → Gemini gratis oficial si el dueño puso
  `GEMINI_API_KEY` → modelos de respaldo de la misma API
  (`CHASE_FALLBACK_MODELS`, del más barato al siguiente) → otras
  APIs (`CHASE_FALLBACKS`). Sin configuración de respaldo en la
  base de una configuración existente compatible, aplica la cadena incorporada
  `deepseek-v4-flash-0731 → deepseek-v4.1-flash`
  (verificados en el listado `/models` de ese proveedor el 2026-12-15);
  `CHASE_FALLBACK_MODELS=none` la apaga y una lista propia manda.
  Un 400 que nombra `reasoning_effort` o `max_tokens` reintenta
  el mismo endpoint en su dialecto antes de bajar de modelo; un
  400 genérico sigue sin quemar la cadena.
