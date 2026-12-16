# Auxiliary models by class (Hermes-style)

[Español](modelos-auxiliares.md)

One text model is not enough: catalogs (OpenRouter and others)
split models into classes — text, image, video, speech, decisions,
embeddings — and input modalities (text/image/file/audio/video).
Chase has one **auxiliary model per class**, configurable on the
primary API or on a different provider per class.

**Local tools first, always.** Deterministic local tools, local
BM25/semantic memory, on-device OCR/voice and plain code run
first at 0 tokens. The auxiliary model only runs when local
cannot do the job, and its spend lands in the ledger like any
model call (visible in `status`).

## Classes

| Class | What for | Variable |
|---|---|---|
| `vision` | image/file → text | `CHASE_MODEL_VISION` |
| `image` | text → image | `CHASE_MODEL_IMAGE` |
| `video` | video → text | `CHASE_MODEL_VIDEO` |
| `speech` | text → voice (TTS) | `CHASE_MODEL_SPEECH` |
| `transcription` | audio → text (STT) | `CHASE_MODEL_TRANSCRIPTION` (= `CHASE_STT_MODEL`) |
| `embeddings` | text → vectors | `CHASE_MODEL_EMBEDDINGS` |
| `decision` | classify / score / yes-no | `CHASE_MODEL_DECISION` |
| `rerank` | reorder results by relevance | `CHASE_MODEL_RERANK` |

Unset: vision/video/decision use your daily model in **auto**
mode (declared as such, never disguised). Image, speech,
transcription and embeddings stay honestly **unconfigured**: a
daily text model cannot do those.

## Configure by talking, no URLs

- `/model auxiliares` — see every class and what it has.
- `/model vision` — lists only models from your API that serve
  that class, per the modalities the API itself publishes.
- `/model vision 3` — sets number 3 as the vision auxiliary,
  saved in `chase.env`, active without restart. Same for
  `imagen`, `video`, `voz`, `transcripcion`, `embeddings` and
  `decisiones`. Exact IDs work too.

## A different provider per class

Each class accepts its own `_BASE` and `_KEY`, e.g. embeddings on
your local Ollama and vision on another official API, daily
on OpenRouter (recommended):

```ini
CHASE_MODEL_EMBEDDINGS=nomic-embed-text
CHASE_MODEL_EMBEDDINGS_BASE=http://127.0.0.1:11434/v1
CHASE_MODEL_VISION=<id from your API>
```

A class key is only ever sent to that same class's configured
base; the primary key never leaks to another host.

## Class study: what each calls and what runs local first

| Class | Call | Local first (0 tokens) |
|---|---|---|
| daily/strong text | `/chat/completions` | deterministic tools and memory |
| vision/video/decision | `/chat/completions` | local OCR, rules, deterministic router |
| image | `/images/generations` | local templates/SVG |
| speech (TTS) | `/audio/speech` | device TTS |
| transcription (STT) | `/audio/transcriptions` | Android voice/OCR, local Vosk |
| embeddings | `/embeddings` | BM25 + local semantic memory |
| rerank | `/rerank` | local BM25 ranking |

A model's class comes from the modalities the API itself
publishes (`architecture.input/output_modalities` on OpenRouter)
and clear ID hints (embed, tts, whisper, rerank, decision); no
example model list is ever hardcoded.

## Chase recommends, with the listed price

Chase itself recommends which model to put in each class, with
the **price exactly as your API lists it** (OpenRouter publishes
it per model; in `chase setup` the daily/strong selector shows it
too, read from the public catalog before you paste any key):

- `/model auxiliares` — per class, the ★ model Chase recommends,
  with its listed price and the reason in one line.
- `/model vision` — that class's list **ordered by my
  recommendation** (not alphabetically): the top 5 carry
  ★ recommended #n with reasons, every line with its listed
  price (in/out per 1M tokens, per image or per request, as the
  catalog publishes). `/model vision 1` sets my recommendation.

Deterministic local criteria (0 tokens, no hardcoded example
models): serves the class per published modalities, listed price
(cheaper ranks higher; free ranks higher but is flagged, free
tiers have limits), published context, tool calling on
chat-shaped classes, light/fast hints (flash/mini/haiku/lite),
and preview/beta ranks lower. If the catalog publishes no price,
the line says "no published price": a number is never invented.
OpenRouter scan 2026-12-16 (774 models, what fits per class): [openrouter-auxiliary-models.en.md](openrouter-auxiliary-models.en.md).
