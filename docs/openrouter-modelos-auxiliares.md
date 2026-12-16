# Paneo OpenRouter: modelos auxiliares para Chase y ChaseOS

[English](openrouter-auxiliary-models.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Fecha del paneo: 2026-12-16. Catálogo vivo leído de OpenRouter con
`output_modalities=all`: **774 modelos**. Por salida: texto 452,
imagen 64, decisiones 53, voz 51, embeddings 48, transcripción 40,
video 31, rerank 14 y combinaciones multimodales el resto. Los
precios cambian: Chase los lee en vivo en `chase setup` y en
`/model auxiliares`; esta tabla es la foto del día, no una lista
quemada en el código.

## La idea, en simple

Un PC viejo con ChaseOS no necesita GPU grande si tiene una clave
API: las herramientas locales resuelven primero a 0 tokens y solo
cuando no alcanzan entra un modelito especialista barato por clase.
Sin API, Chase sigue completo en modo local/determinista. La API es
una mano prestada, nunca una dependencia.

## Qué encaja por clase (pagos estables, foto 2026-12-16)

Precios listados por OpenRouter ese día. En texto/decisiones/
embeddings/rerank: US$ por 1M tokens entrada/salida. En voz y
transcripción la unidad listada varía por modelo (segundo, carácter
o token): Chase la muestra como unidad listada, sin disfrazarla.

| Clase | Candidatos que encajan | Precio listado |
|---|---|---|
| Texto auxiliar | `inclusionai/ling-3.0-flash`, `mistralai/mistral-nemo`, `deepseek/deepseek-v4.1-flash` | 0,021/0,063 · 0,029/0,03 · 0,05/0,48 |
| Visión | `qwen/qwen4-35b-a3b`, `qwen/qwen3.7-flash`, `google/gemma-4-26b-a4b-it` | 0,024/0,144 · 0,03/0,13 · 0,09/0,27 |
| Video (entender) | `qwen/qwen4-35b-a3b`, `z-ai/glm-5.3-flash` | 0,024/0,144 · 0,074/0,24 |
| Decisiones | `liquid/d1.3`, `nvidia/nemotron-3.5-decision-8b`, `perplexity/pplx-decider-flash-v1.2` | 0,02/0 · 0,042/0 · 0,01/0 |
| Decisión de audio | `google/gemini-decision-2`, `heygen/heygen-decision-1-turbo` | 0,10/0 · 0,09/0 |
| Embeddings | `intfloat/multilingual-e5-large`, `nvidia/nemotron-3.5-embed-1b`, `cohere/embed-multilingual-v3.0` | 0,01 · 0,015 · 0,10 |
| Rerank | `cohere/rerank-5-fast`, `mongodb/rerank-3-lite`, `nvidia/nemotron-3.5-rerank-8b` | 0,02 · 0,02 · 0,05 |
| Transcripción | `openai/whisper-large-v3-turbo`, `cohere/transcribe-2-nano`, `nvidia/nemotron-3.5-transcribe` | unidad listada; Whisper 99+ idiomas |
| Voz (TTS) | `hexgrad/kokoro-82m` (español), `qwen/qwen-audio-3.1-tts-flash`, `google/gemini-3.8-flash-lite-tts` | unidad listada |
| Imagen | `black-forest-labs/flux-3-1-image`, `recraft/recraft-v4.1-flash`, `google/gemini-nano-banana-3` | por token de imagen / mixto |
| Generación de video | sin recomendación por defecto | 31 modelos, casi todos con precio 0 en el catálogo: el costo real va por segundo en el endpoint y no se promete sin leerlo |

## Qué cambió en Chase con este paneo

1. El catálogo se lee completo (`output_modalities=all`): antes
   OpenRouter devolvía solo salida texto y las clases auxiliares
   quedaban invisibles.
2. La clasificación usa las modalidades de salida y endpoints que
   publica la API (`decisions`, `speech`, `transcription`,
   `embeddings`, `rerank`, `image`, `video`), no pistas del nombre.
   Generación de video es clase separada de entender video.
3. Los modelos de decisiones se llaman por su endpoint dedicado
   `/decisions`, con respuestas tipadas y probabilidad, no por chat.
4. El ranking prefiere pago barato y estable sobre gratis/batch/
   alias móvil/preview y sobre especialistas de una sola tarea.
5. `chase setup` con OpenRouter sugiere el paquete auxiliar por
   clase con precio de hoy; Enter lo acepta, «n» lo omite y cada
   clase se cambia después con `/model <clase>`.

## Límites honestos

- No se probó calidad en español modelo por modelo con clave paga;
  el ranking es determinista (clase, precio, contexto, herramientas,
  multilingüe declarado, estabilidad), no un benchmark propio.
- Generación de video y música quedan fuera del paquete por
  defecto: costo por segundo alto o no publicado en el catálogo.
- Los tiers gratis existen y Chase los lista, pero no son el
  defecto recomendado: se limitan y desaparecen.
