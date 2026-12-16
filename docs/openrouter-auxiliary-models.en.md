# OpenRouter scan: auxiliary models for Chase and ChaseOS

[Español](openrouter-modelos-auxiliares.md)

Author: Lucas Mateo Tabares Franco · MIT License

Scan date: 2026-12-16. Live OpenRouter catalog read with
`output_modalities=all`: **774 models**. By output: text 452,
image 64, decisions 53, speech 51, embeddings 48, transcription 40,
video 31, rerank 14, plus multimodal combinations. Prices move:
Chase reads them live in `chase setup` and `/model auxiliares`;
this table is the day's snapshot, not a hard-coded list.

## The idea, plainly

An old PC running ChaseOS needs no big GPU if it has an API key:
local tools resolve first at 0 tokens and only when they cannot
does a cheap specialist model enter per class. Without an API,
Chase stays complete in local/deterministic mode. The API is a
borrowed hand, never a dependency.

## What fits per class (paid, stable; 2026-12-16 snapshot)

Prices as listed by OpenRouter that day. Text/decisions/
embeddings/rerank: USD per 1M input/output tokens. Speech and
transcription units vary by model (second, character or token):
Chase shows the listed unit without disguising it.

| Class | Fitting candidates | Listed price |
|---|---|---|
| Auxiliary text | `inclusionai/ling-3.0-flash`, `mistralai/mistral-nemo`, `deepseek/deepseek-v4.1-flash` | 0.021/0.063 · 0.029/0.03 · 0.05/0.48 |
| Vision | `qwen/qwen4-35b-a3b`, `qwen/qwen3.7-flash`, `google/gemma-4-26b-a4b-it` | 0.024/0.144 · 0.03/0.13 · 0.09/0.27 |
| Video (understanding) | `qwen/qwen4-35b-a3b`, `z-ai/glm-5.3-flash` | 0.024/0.144 · 0.074/0.24 |
| Decisions | `liquid/d1.3`, `nvidia/nemotron-3.5-decision-8b`, `perplexity/pplx-decider-flash-v1.2` | 0.02/0 · 0.042/0 · 0.01/0 |
| Audio decision | `google/gemini-decision-2`, `heygen/heygen-decision-1-turbo` | 0.10/0 · 0.09/0 |
| Embeddings | `intfloat/multilingual-e5-large`, `nvidia/nemotron-3.5-embed-1b`, `cohere/embed-multilingual-v3.0` | 0.01 · 0.015 · 0.10 |
| Rerank | `cohere/rerank-5-fast`, `mongodb/rerank-3-lite`, `nvidia/nemotron-3.5-rerank-8b` | 0.02 · 0.02 · 0.05 |
| Transcription | `openai/whisper-large-v3-turbo`, `cohere/transcribe-2-nano`, `nvidia/nemotron-3.5-transcribe` | listed unit; Whisper 99+ languages |
| Speech (TTS) | `hexgrad/kokoro-82m` (Spanish), `qwen/qwen-audio-3.1-tts-flash`, `google/gemini-3.8-flash-lite-tts` | listed unit |
| Image | `black-forest-labs/flux-3-1-image`, `recraft/recraft-v4.1-flash`, `google/gemini-nano-banana-3` | per image token / mixed |
| Video generation | no default recommendation | 31 models, almost all priced 0 in the catalog: real cost is per second at the endpoint and is not promised unread |

## What changed in Chase with this scan

1. The full catalog is read (`output_modalities=all`): before,
   OpenRouter returned text-output only and auxiliary classes
   were invisible.
2. Classification uses published output modalities and endpoints
   (`decisions`, `speech`, `transcription`, `embeddings`,
   `rerank`, `image`, `video`), not name hints. Video generation
   is a separate class from video understanding.
3. Decision models are called through their dedicated
   `/decisions` endpoint, with typed answers and probability,
   not through chat.
4. Ranking prefers cheap paid stable models over free/batch/
   moving-alias/preview and one-trick specialists.
5. `chase setup` with OpenRouter suggests the auxiliary pack per
   class at today's price; Enter accepts, "n" skips, and every
   class can change later with `/model <class>`.

## Honest limits

- Spanish quality was not benchmarked model by model with a paid
  key; ranking is deterministic (class, price, context, tools,
  declared multilingual support, stability), not our benchmark.
- Video and music generation stay out of the default pack: high
  per-second cost or unpublished in the catalog.
- Free tiers exist and Chase lists them, but they are not the
  recommended default: they throttle and disappear.
