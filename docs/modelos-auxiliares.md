# Modelos auxiliares por clase (tipo Hermes)

[English](modelos-auxiliares.en.md)

Un solo modelo de texto no alcanza: los catálogos (OpenRouter y
otros) separan los modelos en clases —texto, imagen, video, voz,
decisiones, embeddings— y modalidades de entrada
(texto/imagen/archivo/audio/video). Chase tiene un **modelo
auxiliar por clase**, configurable en la misma API principal o en
otro proveedor por clase.

**Herramientas locales primero, siempre.** Lo determinista local,
la memoria BM25/semántica local, el OCR/voz del dispositivo y el
código plano corren primero a 0 tokens. El modelo auxiliar solo
entra cuando lo local no alcanza, y su gasto queda en el registro
como cualquier llamada al modelo (visible en `status`).

## Clases

| Clase | Para qué | Variable |
|---|---|---|
| `vision` | imagen/archivo → texto | `CHASE_MODEL_VISION` |
| `image` | texto → imagen | `CHASE_MODEL_IMAGE` |
| `video` | video → texto | `CHASE_MODEL_VIDEO` |
| `speech` | texto → voz (TTS) | `CHASE_MODEL_SPEECH` |
| `transcription` | audio → texto (STT) | `CHASE_MODEL_TRANSCRIPTION` (= `CHASE_STT_MODEL`) |
| `embeddings` | texto → vectores | `CHASE_MODEL_EMBEDDINGS` |
| `decision` | clasificar / puntuar / sí-no | `CHASE_MODEL_DECISION` |
| `rerank` | reordenar resultados por relevancia | `CHASE_MODEL_RERANK` |

Sin configurar: visión/video/decisiones usan tu modelo diario en
modo **auto** (declarado así, nunca disfrazado). Imagen, voz,
transcripción y embeddings quedan **sin configurar** con
honestidad: un modelo de texto diario no puede hacer eso.

## Configurar hablando, sin URLs

- `/model auxiliares` — ver todas las clases y qué tienen puesto.
- `/model vision` — lista solo los modelos de tu API que sirven
  para esa clase, según las modalidades que la propia API publica.
- `/model vision 3` — pone el número 3 como auxiliar de visión,
  guardado en `chase.env` y activo sin reiniciar. Igual con
  `imagen`, `video`, `voz`, `transcripcion`, `embeddings` y
  `decisiones`. También vale el ID exacto.

## Otro proveedor por clase

Cada clase acepta `_BASE` y `_KEY` propios, por ejemplo
embeddings en tu Ollama local y visión en otra API oficial,
con el diario en OpenRouter (recomendado):

```ini
CHASE_MODEL_EMBEDDINGS=nomic-embed-text
CHASE_MODEL_EMBEDDINGS_BASE=http://127.0.0.1:11434/v1
CHASE_MODEL_VISION=<id de tu API>
```

La clave de una clase solo se envía a la base configurada para
esa misma clase; nunca se filtra la clave principal a otro host.

## Estudio de clases: qué llama cada una y qué va local primero

| Clase | Llamada | Primero local (0 tokens) |
|---|---|---|
| texto diario/fuerte | `/chat/completions` | herramientas deterministas y memoria |
| visión/video/decisiones | `/chat/completions` | OCR local, reglas y router determinista |
| imagen | `/images/generations` | plantillas/SVG locales |
| voz (TTS) | `/audio/speech` | TTS del dispositivo |
| transcripción (STT) | `/audio/transcriptions` | voz/OCR de Android, Vosk local |
| embeddings | `/embeddings` | BM25 + memoria semántica local |
| rerank | `/rerank` | ranking BM25 local |

La clasificación de un modelo sale de las modalidades que la
propia API publica (`architecture.input/output_modalities` en
OpenRouter) y de pistas claras del ID (embed, tts, whisper,
rerank, decision); nunca se quema una lista de modelos de ejemplo.

## Chase recomienda, con el precio listado

Chase mismo te recomienda qué modelo poner en cada clase, con el
**precio tal como lo lista tu API** (OpenRouter lo publica por
modelo; en `chase setup` el selector diario/fuerte también lo
muestra, leído del catálogo público antes de pegar la clave):

- `/model auxiliares` — por clase, el modelo ★ recomendado por
  Chase con su precio listado y el porqué en una línea.
- `/model vision` — la lista de esa clase **ordenada por mi
  recomendación** (no alfabética): los 5 primeros llevan
  ★ recomendado #n con razones, cada línea con su precio listado
  (entrada/salida por 1M tokens, por imagen o por petición, según
  publique el catálogo). `/model vision 1` pone mi recomendación.

Criterio determinista y local (0 tokens, sin quemar modelos de
ejemplo): sirve para la clase según modalidades publicadas,
precio listado (más barato sube; gratis sube pero se avisa que
los tiers gratis tienen límites), contexto publicado, tool
calling en clases de chat, pistas de ligero/rápido
(flash/mini/haiku/lite) y preview/beta baja. Si el catálogo no
publica precio, la línea dice «sin precio publicado»: nunca se
inventa un número.
Paneo OpenRouter 2026-12-16 (774 modelos, qué encaja por clase): [openrouter-modelos-auxiliares.md](openrouter-modelos-auxiliares.md).
