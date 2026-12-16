# Modelos auxiliares: definición y documentación

[English](modelos-auxiliares.en.md)

## Definición

Un **modelo auxiliar** es un modelo de IA especialista en **una
sola clase de trabajo** —ver imágenes, escuchar audio, hablar,
generar imágenes, clasificar, convertir texto en vectores— que
Chase llama **solo cuando ese trabajo aparece** y las herramientas
locales no alcanzan. No reemplaza al modelo principal: lo ayuda
en lo que el principal no sabe o no puede hacer.

Ejemplo de finca: Chase es el mayordomo que organiza el día y
habla contigo. Los auxiliares son los especialistas que llama
solo cuando hacen falta: el que mira la foto de la hoja enferma
(visión), el que transcribe el audio del jornalero
(transcripción), el que lee el informe en voz alta (voz), el que
ordena 200 notas por relevancia (rerank). El mayordomo sigue
siendo uno; los especialistas entran por tarea y se van.

## Las tres capas (en este orden, siempre)

1. **Herramientas locales deterministas** — código de Chase en tu
   equipo: calculadora, memoria BM25/semántica local, OCR y voz
   del dispositivo, Excel, gráficos, reglas. No son modelos, no
   gastan tokens y **siempre van primero**.
2. **Modelo principal** — el diario (barato) y el fuerte, de tu
   API o el modelo local que Chase descarga y corre con su motor
   propio. Redacta y razona en texto.
3. **Modelos auxiliares por clase** — especialistas para lo que
   el principal no hace: ver, oír, hablar, dibujar, clasificar,
   vectorizar, reordenar. Pueden vivir en tu API o, en las clases
   que el motor propio puede, **en tu equipo**
   ([auxiliares locales](auxiliares-locales.md)).

Si una capa resuelve, las de abajo no se llaman. Si un auxiliar
falla o no está configurado, Chase degrada a local y lo dice,
nunca inventa el resultado.

## Las 11 clases

| Clase | Entra → sale | Ejemplo | Primero local | ¿Local con motor propio? | Sin configurar |
|---|---|---|---|---|---|
| `text` texto auxiliar | texto → texto | redactar un borrador aparte | herramientas + memoria | ✅ mismo modelo local | auto: tu modelo diario |
| `vision` visión | imagen/archivo → texto | «¿qué enfermedad tiene esta hoja?» | OCR local | ❌ el modelo local es solo texto; no finge ver | auto solo si tu diario ve; con diario local queda sin configurar |
| `image` imagen | texto → imagen | «genera una imagen de un shih tzu» | plantillas/SVG locales | ❌ sin motor local todavía | sin configurar, con honestidad |
| `video` video | video → texto | resumir un video de la finca | inspector de media local | ❌ solo texto local | igual que visión |
| `video_generation` generar video | texto/imagen → video | un clip corto de promoción | guion local | ❌ no honesto en PC humilde | sin configurar |
| `speech` voz (TTS) | texto → audio | «di en voz alta: hola Lucas» | voz del dispositivo | dispositivo primero; TTS propio aún no | sin configurar |
| `transcription` transcripción (STT) | audio → texto | pasar un audio a texto | dictado del dispositivo | dispositivo primero; STT propio aún no | sin configurar |
| `embeddings` embeddings | texto → vectores | buscar por significado | BM25 + memoria semántica local | ✅ mismo GGUF con `--embedding` | auto local si hay motor propio; si no, sin configurar |
| `decision` decisiones | estado → clasificar/puntuar sí-no | «clasifica esto: …» | reglas y router determinista | ✅ mismo modelo local en modo chat | auto: tu modelo diario |
| `rerank` rerank | consulta + documentos → orden | ordenar notas por relevancia | ranking BM25 local | ✅ BM25 primero y el auxiliar de decisiones reordena, con permutación validada | sin ranura propia, usa decisiones |
| `audio_decision` decisión de audio | audio → clasificar/puntuar | ¿este audio es reclamo o pedido? | reglas locales | ❌ necesita modelo de audio | sin configurar |

**Auto** significa: la clase hereda tu modelo diario y Chase lo
declara así («auto: tu modelo diario»), nunca disfrazado de
especialista. Solo heredan las clases de chat que tu diario puede
hacer de verdad.

## Hablarle, sin URLs ni comandos raros

- «auxiliares locales» — qué corre en tu equipo sin API, qué va
  por tu API y qué falta, con la ruta honesta de cada clase.
- `/model auxiliares` — todas las clases, qué tienen puesto
  («local en tu equipo, sin API» cuando aplica) y el modelo ★
  recomendado de tu API con su precio listado.
- `/model vision` — lista solo los modelos de tu API que sirven
  para esa clase, ordenados por recomendación de Chase.
- `/model vision 3` — pone el número 3 como auxiliar de visión,
  guardado y activo sin reiniciar. Igual con `imagen`, `video`,
  `voz`, `transcripcion`, `embeddings`, `decisiones`. También
  vale el ID exacto.
- «modelo local» → «descárgalo» — Chase recomienda según tu RAM,
  descarga modelo y motor propio y los usa él mismo, sin Ollama;
  texto, decisiones, embeddings y rerank quedan locales con él.

## Configuración por entorno (opcional)

Cada clase tiene su variable y guardarraíles propios:

```ini
CHASE_MODEL_VISION=<id>            # y así TEXT, IMAGE, VIDEO,
CHASE_MODEL_VIDEO_GENERATION=<id>  # SPEECH, TRANSCRIPTION,
CHASE_MODEL_AUDIO_DECISION=<id>    # EMBEDDINGS, DECISION, RERANK
CHASE_MODEL_<CLASE>_BASE=<url>     # otro proveedor solo para esa clase
CHASE_MODEL_<CLASE>_KEY=<clave>    # clave solo de esa clase
CHASE_MODEL_<CLASE>_ENABLED=1      # 0 apaga la clase: degrada a local
CHASE_MODEL_<CLASE>_TIMEOUT_SECONDS=90
CHASE_MODEL_<CLASE>_MAX_INPUT_RUNES=8000
CHASE_MODEL_<CLASE>_MAX_OUTPUT_TOKENS=0  # valores por defecto: 90 s y 8000 runas; salida 0 = sin tope propio
```

`CHASE_MODEL_TRANSCRIPTION` acepta el alias histórico
`CHASE_STT_MODEL` (y `_BASE`/`_KEY` equivalentes).

## Reglas que protegen tu plata y tus claves

- **Local primero, siempre.** El auxiliar solo entra cuando lo
  local no alcanza, y su gasto queda en el registro como
  cualquier llamada al modelo (visible en `status`).
- **Una clave por clase, sin filtraciones.** La clave de una
  clase solo se envía a la base configurada para esa misma clase;
  la clave principal nunca viaja a otro host.
- **Sin fingir.** Si el modelo no puede hacer la clase (un modelo
  de texto no ve), la ranura queda sin configurar y Chase lo
  dice. La clasificación de un modelo sale de las modalidades
  que la propia API publica, no de una lista quemada de ejemplos.
- **Recomendación con precio listado.** Chase recomienda por
  clase con el precio tal como lo publica tu API; si no publica
  precio, dice «sin precio publicado», nunca inventa un número.
  Paneo OpenRouter 2026-12-16 (774 modelos):
  [openrouter-modelos-auxiliares.md](openrouter-modelos-auxiliares.md).
- **Apagable por clase.** `_ENABLED=0` o entrada demasiado grande
  degrada limpio a modo local, sin llamar al modelo.

Ver también: [auxiliares locales](auxiliares-locales.md) ·
[modelo local según hardware](modelo-local-segun-hardware.md) ·
[herramientas locales](herramientas-locales.md).
