# Monthly LLM panel — what each model does and what it is for

Updated: 2026-12-16 · Source: `https://openrouter.ai/api/v1/models?output_modalities=all` · 774 models

This panel regenerates itself every month (GitHub Actions, day 1) to decide with data which model Chase uses for each job. Prices in US$ per 1M input/output tokens; they change, Chase reads them live before spending. Being in the catalog does not prove quality: that is tested model by model before adopting.

## How to decide

| Job | What to look for here |
|---|---|
| Daily work | `openrouter/auto` router or cheap text with tools |
| Strong code | code routers (`auto-code`, `pareto-code`) or a coder specialist |
| No money (zero balance) | `:free` variants of each class, declared, never a silent default |
| No hurry | `:batch` variants, half price: summarize books, index, translate |
| Summarize/extract/classify | cheap decision or summarize/extract specialists |
| Research with citations | models with web search (Sonar and similar) |
| Memory and search | embeddings + rerank, ideally free or local |
| Offline | open weights downloadable to Chase's own engine, per RAM and license |

## Monthly summary

- Free (`:free`): 27 · Batch (`:batch`): 101 · Open weights: 235
- Decisions: 53
- Embeddings: 48
- Rerank: 14
- Transcription: 40
- Speech: 51
- Image: 78
- Video: 33
- Audio: 5
- Text: 452

## Local catalog (offline, Chase's own engine)

Chase downloads the model and its own verified engine; it does not depend on Ollama or any external program. `chase modelo-local` checks RAM and recommends. Tested in Spanish in Chase:

| Local model | Machine | Download | RAM | Spanish tested | License |
|---|---|---|---|---|---|
| Qwen2.5 0.5B Q4_K_M | 2 GB | 491 MB | 646 MB | 4/5 | Apache-2.0 |
| Qwen2.5 1.5B Q4_K_M | 4 GB+ | 1117 MB | 1888 MB | 4/5 | Apache-2.0 |
| SmolLM2 360M Q8_0 | 2 GB | 386 MB | 570 MB | 3/5 | verify before adopting |
| SmolLM2 1.7B | 4 GB+ | 1056 MB | 2824 MB | 3/5 | verify before adopting |
| Llama 3.2 1B | 4 GB+ | 808 MB | 1508 MB | 1/5, not recommended in Spanish | verify before adopting |

Local auxiliaries: with the local model and own engine, text, decisions and embeddings also run on the machine; rerank is local BM25 plus decision-auxiliary reordering. Vision is not faked with a text-only model. Under 2 GB RAM: API or deterministic tools.

Downloadable candidates from the live catalog: 235 open-weight models ("open weights, downloadable" note in the tables below), by class: Decisions 17, Embeddings 19, Rerank 2, Transcription 9, Image 2, Text 186. Before adopting one: verify commercial license, GGUF size per RAM and real Spanish; the monthly panel flags new ones.

## Decisions (53)

classify and decide routes without writing: routing, tagging, approve/reject

| Model | What it does | What it is for in Chase | Context | US$/1M in/out | Notes |
|---|---|---|---|---|---|
| `antdigital/lingdt-decision-fast-1.0:free` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 32k | 0/0 | free, open weights, downloadable |
| `nvidia/nemotron-3.5-decision-8b:free` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 131k | 0/0 | free, open weights, downloadable |
| `parallel/decisions-fast` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 32k | 0/0 | - |
| `perplexity/pplx-decider-flash-v1.3:free` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0/0 | free |
| `perplexity/pplx-decider-v1.3:free` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0/0 | free |
| `respan/span-01-lite` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | - | 0/0 | - |
| `respan/span-01-lite:free` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | - | 0/0 | free |
| `~perplexity/pplx-decider-flash-latest:free` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0/0 | free, moving alias |
| `~perplexity/pplx-decider-latest:free` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0/0 | free, moving alias |
| `baseten/joey-1` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 16k | 0.01/0 | open weights, downloadable |
| `perplexity/pplx-decider-flash-v1.2` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.01/0 | open weights, downloadable, expires 2026-12-28 |
| `respan/span-02` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 131k | 0.01/0 | - |
| `~perplexity/pplx-decider-flash-latest` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.01/0 | moving alias, expires 2026-12-28 |
| `liquid/d1.2` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 65k | 0.02/0 | - |
| `liquid/d1.3` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 65k | 0.02/0 | - |
| `perplexity/pplx-decider-v1.2` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.02/0 | open weights, downloadable |
| `respan/span-01` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | - | 0.02/0 | - |
| `~liquid/d1-latest` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 65k | 0.02/0 | moving alias |
| `~perplexity/pplx-decider-latest` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.02/0 | moving alias |
| `baseten/elephant-1` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 16k | 0.035/0 | open weights, downloadable |
| `baseten/groundhog-1` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 131k | 0.035/0 | open weights, downloadable |
| `cloudflare/clef-flash` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 24k | 0.038/0 | open weights, downloadable |
| `scaledown/classify-1` | text+image+file -> decisions | classify texts and documents | 1000k | 0.04/0 | - |
| `jaredpalmer/kev-4b` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 8k | 0.042/0 | open weights, downloadable |
| `liquid/d1-ultra` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 32k | 0.042/0 | - |
| `liquid/d1.3-ultra` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 65k | 0.042/0 | - |
| `microsoft/microsoft-decision-1` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 32k | 0.042/0 | - |
| `microsoft/microsoft-decision-1.1` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 32k | 0.042/0 | - |
| `morph/prism` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 16k | 0.042/0 | - |
| `morph/reflex` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 65k | 0.042/0 | - |
| `nvidia/nemotron-3.5-decision-8b` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 131k | 0.042/0 | open weights, downloadable |
| `togethercomputer/tev1-4b-experimental` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 32k | 0.042/0 | open weights, downloadable |
| `typesafe/jev-1.13` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.042/0 | - |
| `typesafe/jev-1.14` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.042/0 | - |
| `~liquid/d1-ultra-latest` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 65k | 0.042/0 | moving alias |
| `~typesafe/jev-latest` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.042/0 | moving alias |
| `upstage/solar-decide` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 524k | 0.05/0 | - |
| `upstage/solar-decide-flash` | text -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 524k | 0.05/0 | - |
| `nace-ai/drex-max` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.06/0 | expires 2026-12-19 |
| `nace-ai/drex-max-finance` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.06/0 | expires 2026-12-19 |
| `nace-ai/drex-max-v2` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.06/0 | - |
| `heygen/heygen-decision-1-turbo` | text+image+video+audio -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.09/0 | - |
| `baseten/bison-1` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 135k | 0.1/0 | open weights, downloadable |
| `baseten/mammoth-1` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 16k | 0.1/0 | open weights, downloadable |
| `cloudflare/clairic` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 65k | 0.1/0 | open weights, downloadable |
| `google/gemini-decision-1` | text+image+audio+video+file -> decisions (web search) | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.1/0 | - |
| `google/gemini-decision-2` | text+image+audio+video+file -> decisions (web search) | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.1/0 | - |
| `openai/gpt-6-luna-decisions` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 1050k | 0.1/0 | - |
| `~google/gemini-decision-latest` | text+image+audio+video+file -> decisions (web search) | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.1/0 | moving alias |
| `heygen/heygen-decision-1` | text+image+video+audio -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 262k | 0.14/0 | - |
| `cloudflare/clef-omni` | text+image+audio+video -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 65k | 0.15/0 | open weights, downloadable |
| `cloudflare/clef` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 65k | 0.192/0 | open weights, downloadable |
| `cloudflare/clef-2` | text+image -> decisions | classify and decide routes without writing: routing, tagging, approve/reject | 65k | 0.24/0 | open weights, downloadable |

## Embeddings (48)

semantic memory: turn text into vectors to search by meaning

| Model | What it does | What it is for in Chase | Context | US$/1M in/out | Notes |
|---|---|---|---|---|---|
| `nvidia/nemotron-3.5-embed-1b:free` | text+image -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0/0 | free |
| `nvidia/nemotron-3.5-embed-8b:free` | text+image -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0/0 | free |
| `perplexity/pplx-embed-v1-0.6b` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0.004/0 | open weights, downloadable |
| `baai/bge-base-en-v1.5` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.005/0 | open weights, downloadable |
| `intfloat/e5-base-v2` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.005/0 | open weights, downloadable |
| `sentence-transformers/all-minilm-l12-v2` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.005/0 | open weights, downloadable |
| `sentence-transformers/all-minilm-l6-v2` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.005/0 | open weights, downloadable |
| `sentence-transformers/all-mpnet-base-v2` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.005/0 | open weights, downloadable |
| `sentence-transformers/multi-qa-mpnet-base-dot-v1` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.005/0 | open weights, downloadable |
| `sentence-transformers/paraphrase-minilm-l6-v2` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.005/0 | open weights, downloadable |
| `thenlper/gte-base` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.005/0 | open weights, downloadable |
| `baai/bge-large-en-v1.5` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.01/0 | open weights, downloadable |
| `baai/bge-m3` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.01/0 | open weights, downloadable |
| `intfloat/e5-large-v2` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.01/0 | open weights, downloadable |
| `intfloat/multilingual-e5-large` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.01/0 | open weights, downloadable |
| `openai/text-embedding-3-small:batch` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.01/0 | batch half price |
| `qwen/qwen3-embedding-8b` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 40k | 0.01/0 | open weights, downloadable |
| `thenlper/gte-large` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.01/0 | open weights, downloadable |
| `nvidia/nemotron-3.5-embed-1b` | text+image -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0.015/0 | - |
| `amazon/titan-embed-text-v2` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.02/0 | - |
| `mongodb/voyage-4-lite` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0.02/0 | - |
| `openai/text-embedding-3-small` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.02/0 | - |
| `perplexity/pplx-embed-v2-context-0.6b` | text+image -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0.02/0 | open weights, downloadable |
| `qwen/qwen3-embedding-4b` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0.02/0 | open weights, downloadable |
| `perplexity/pplx-embed-v1-4b` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0.03/0 | open weights, downloadable |
| `openai/text-embedding-ada-002:batch` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.05/0 | batch half price |
| `mongodb/voyage-4` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0.06/0 | - |
| `openai/text-embedding-3-large:batch` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.065/0 | batch half price |
| `google/gemini-embedding-001:batch` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 20k | 0.075/0 | batch half price |
| `cohere/embed-5-fast` | text+image -> embeddings | semantic memory: turn text into vectors to search by meaning | 128k | 0.08/0 | - |
| `amazon/titan-embed-text-v1` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.1/0 | - |
| `cohere/embed-english-v3.0` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.1/0 | - |
| `cohere/embed-multilingual-v3.0` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 512 | 0.1/0 | - |
| `google/gemini-embedding-2:batch` | text+image+file+audio+video -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.1/0 | batch half price |
| `mistralai/mistral-embed-2312` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.1/0 | - |
| `openai/text-embedding-ada-002` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.1/0 | - |
| `cohere/embed-5-pro` | text+image -> embeddings | semantic memory: turn text into vectors to search by meaning | 128k | 0.12/0 | - |
| `cohere/embed-v4` | image+text -> embeddings | semantic memory: turn text into vectors to search by meaning | 128k | 0.12/0 | - |
| `mongodb/voyage-4-large` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0.12/0 | - |
| `mongodb/voyage-code-4` | text -> embeddings | coding: generate and fix code | 32k | 0.12/0 | - |
| `mongodb/voyage-multimodal-3.5` | text+image -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0.12/0 | - |
| `perplexity/pplx-embed-v2-context-9b` | text+image -> embeddings | semantic memory: turn text into vectors to search by meaning | 32k | 0.12/0 | open weights, downloadable |
| `openai/text-embedding-3-large` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.13/0 | - |
| `google/gemini-embedding-001` | text -> embeddings | semantic memory: turn text into vectors to search by meaning | 20k | 0.15/0 | - |
| `mistralai/codestral-embed-2505` | text -> embeddings | coding: generate and fix code | 8k | 0.15/0 | - |
| `google/gemini-embedding-2` | text+image+file+audio+video -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.2/0 | - |
| `google/gemini-embedding-2-preview` | text+image+file+audio+video -> embeddings | semantic memory: turn text into vectors to search by meaning | 8k | 0.2/0 | - |
| `amazon/titan-embed-image-v1` | text+image -> embeddings | semantic memory: turn text into vectors to search by meaning | 128 | 0.8/0 | - |

## Rerank (14)

reorder search candidates to keep the best ones

| Model | What it does | What it is for in Chase | Context | US$/1M in/out | Notes |
|---|---|---|---|---|---|
| `amazon/rerank-v1` | text -> rerank | reorder search candidates to keep the best ones | 512 | 0/0 | - |
| `cohere/rerank-4-fast` | text -> rerank | reorder search candidates to keep the best ones | 32k | 0/0 | - |
| `cohere/rerank-4-pro` | text -> rerank | reorder search candidates to keep the best ones | 32k | 0/0 | - |
| `cohere/rerank-v3.5` | text -> rerank | reorder search candidates to keep the best ones | 4k | 0/0 | - |
| `nvidia/nemotron-3.5-rerank-8b:free` | text+image -> rerank | reorder search candidates to keep the best ones | 32k | 0/0 | free |
| `cohere/rerank-5-fast` | text -> rerank | reorder search candidates to keep the best ones | 32k | 0.02/0 | - |
| `mongodb/rerank-2.5-lite` | text -> rerank | reorder search candidates to keep the best ones | 32k | 0.02/0 | - |
| `mongodb/rerank-3-lite` | text -> rerank | reorder search candidates to keep the best ones | 32k | 0.02/0 | - |
| `cohere/rerank-5-pro` | text -> rerank | reorder search candidates to keep the best ones | 32k | 0.05/0 | - |
| `mongodb/rerank-2.5` | text -> rerank | reorder search candidates to keep the best ones | 32k | 0.05/0 | - |
| `mongodb/rerank-3` | text -> rerank | reorder search candidates to keep the best ones | 32k | 0.05/0 | - |
| `nvidia/nemotron-3.5-rerank-8b` | text+image -> rerank | reorder search candidates to keep the best ones | 32k | 0.05/0 | - |
| `qwen/qwen3-reranker-0.6b` | text -> rerank | reorder search candidates to keep the best ones | 32k | 0.2/0 | open weights, downloadable |
| `qwen/qwen3-reranker-8b` | text -> rerank | reorder search candidates to keep the best ones | 40k | 0.2/0 | open weights, downloadable |

## Transcription (40)

turn audio into text: voice notes, meetings, videos

| Model | What it does | What it is for in Chase | Context | US$/1M in/out | Notes |
|---|---|---|---|---|---|
| `fish-audio/transcribe-2-pro:free` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 0/0 | free |
| `qwen/qwen-audio-3.1-asr-flash` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 0.15/0.47 | - |
| `qwen/qwen-audio-3.1-asr-flash-filetrans` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 0.15/0.47 | - |
| `openai/gpt-4o-mini-transcribe` | audio -> transcription | turn audio into text: voice notes, meetings, videos | 128k | 1.25/5 | - |
| `google/gemini-3.5-transcribe` | audio -> transcription | turn audio into text: voice notes, meetings, videos | 98k | 2/12 | - |
| `openai/gpt-4o-transcribe` | audio -> transcription | turn audio into text: voice notes, meetings, videos | 128k | 2.5/10 | - |
| `nvidia/nemotron-3.5-asr-streaming-multilingual-0.6b` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 3.325/0 | open weights, downloadable |
| `openai/whisper-large-v3-turbo` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 3.33/0 | open weights, downloadable |
| `qwen/qwen3-asr-0.6b` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 3.33/0 | open weights, downloadable |
| `openai/whisper-large-v3` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 7.5/0 | open weights, downloadable |
| `qwen/qwen3-asr-1.7b` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 7.5/0 | open weights, downloadable |
| `cohere/transcribe-2-nano` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 8.33/0 | - |
| `nvidia/nemotron-3.5-transcribe` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 16.66/0 | open weights, downloadable |
| `mistralai/voxtral-mini-3b-2507` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 16.67/0 | open weights, downloadable |
| `moondream/parakeet-ultra` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 16.67/0 | open weights, downloadable |
| `nvidia/parakeet-tdt-0.6b-v3` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 16.67/0 | - |
| `cohere/transcribe-2` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 25/0 | - |
| `x-ai/grok-stt-2.0` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 27.78/0 | - |
| `mistralai/voxtral-mini-transcribe-3-0:batch` | audio -> transcription | turn audio into text: voice notes, meetings, videos | 65k | 29.17/0 | batch half price |
| `mistralai/voxtral-small-transcribe-3-0:batch` | audio -> transcription | turn audio into text: voice notes, meetings, videos | 65k | 33.33/0 | batch half price |
| `meta/muse-voice-transcribe-1.0` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 50/0 | - |
| `mistralai/voxtral-mini-transcribe` | audio -> transcription | turn audio into text: voice notes, meetings, videos | 16k | 50/0 | - |
| `mistralai/voxtral-small-24b-2507-stt` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 50/0 | open weights, downloadable |
| `mistralai/voxtral-mini-transcribe-3-0` | audio -> transcription | turn audio into text: voice notes, meetings, videos | 65k | 58.33/0 | - |
| `elevenlabs/scribe-v2` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 61.11/0 | - |
| `elevenlabs/scribe-v2-medical` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 61.11/0 | - |
| `mistralai/voxtral-small-transcribe-3-0` | audio -> transcription | turn audio into text: voice notes, meetings, videos | 65k | 66.67/0 | - |
| `deepgram/nova-3` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 71.67/0 | - |
| `openai/gpt-transcribe` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 75/0 | - |
| `assemblyai/universal-3-5-pro` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 83.33/0 | - |
| `assemblyai/universal-3-6-pro` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 83.33/0 | - |
| `fish-audio/transcribe-1` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 100/0 | - |
| `fish-audio/transcribe-1-pro` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 100/0 | - |
| `openai/whisper-1` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 100/0 | - |
| `stepfun/stepaudio-3-asr-max` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 166.7/0 | - |
| `google/chirp-3` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 266.7/0 | - |
| `microsoft/mai-transcribe-2` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 1e+05/0 | - |
| `microsoft/mai-transcribe-2.5` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 1e+05/0 | - |
| `microsoft/azure-llm-speech` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 3.6e+05/0 | - |
| `microsoft/mai-transcribe-1.5` | audio -> transcription | turn audio into text: voice notes, meetings, videos | - | 3.6e+05/0 | expires 2026-12-22 |

## Speech (51)

read aloud: spoken replies, podcasts, accessibility

| Model | What it does | What it is for in Chase | Context | US$/1M in/out | Notes |
|---|---|---|---|---|---|
| `bytedance-seed/seed-audio-1-0` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 0/2500 | - |
| `bytedance-seed/seed-audio-1-5` | text+image+audio+video -> speech | read aloud: spoken replies, podcasts, accessibility | - | 0/2500 | - |
| `fish-audio/s2.1-pro-free:free` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 0/0 | free |
| `fish-audio/s3-pro:free` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 0/0 | free |
| `heygen/heygen-voice-1-turbo:free` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 0/0 | free |
| `qwen/qwen-audio-3.1-tts-flash` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 0.23/1.87 | - |
| `google/gemini-2.5-flash-tts` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 8k | 0.5/10 | - |
| `google/gemini-3.8-flash-lite-tts` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 32k | 0.5/6 | - |
| `google/gemini-3.8-flash-tts` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 32k | 0.5/9 | - |
| `qwen/qwen-audio-3.1-tts-next` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 0.93/1.87 | - |
| `hexgrad/kokoro-82m` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 4k | 0.99/0 | - |
| `google/gemini-2.5-pro-tts` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 8k | 1/20 | - |
| `google/gemini-3.1-flash-tts-preview` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 32k | 1/20 | - |
| `heygen/heygen-voice-1-turbo` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 4/0 | - |
| `canopylabs/orpheus-3b-0.1-ft` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 4k | 7/0 | - |
| `sesame/csm-1b` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 4k | 7/0 | - |
| `fish-audio/drama-3` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 10/0 | - |
| `mistralai/voxtral-mini-tts-3-0` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 4k | 13/0 | - |
| `stepfun/stepaudio-3-tts` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 14/0 | - |
| `assemblyai/assemblyai-tts-1` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | - |
| `assemblyai/assemblyai-tts-1-1` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | - |
| `fish-audio/s1` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | expires 2026-12-31 |
| `fish-audio/s2-pro` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | - |
| `fish-audio/s2.1-pro` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | - |
| `fish-audio/s3-pro` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | - |
| `heygen/heygen-voice-1` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | - |
| `microsoft/mai-voice-2-flash` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | expires 2026-12-31 |
| `microsoft/mai-voice-2.1-flash` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | - |
| `qwen/qwen-audio-3.0-tts-flash` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | - |
| `speechify/simba-3.5` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 15/0 | - |
| `x-ai/grok-voice-tts-1.0` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 15k | 15/0 | - |
| `mistralai/voxtral-mini-tts-2603` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 4k | 16/0 | - |
| `bytedance-seed/seed-tts-3-0` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 20/0 | - |
| `qwen/qwen-audio-3.0-tts-plus` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 20/0 | - |
| `qwen/qwen3-tts-1.7b` | text -> speech | read aloud: spoken replies, podcasts, accessibility | 4k | 20/0 | - |
| `microsoft/mai-voice-2` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 22/0 | expires 2026-12-31 |
| `microsoft/mai-voice-2.1` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 22/0 | - |
| `deepgram/aura-2` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 30/0 | - |
| `qwen/qwen-audio-3.1-tts-plus` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 30/0 | - |
| `elevenlabs/eleven-flash-v2` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 40/0 | - |
| `elevenlabs/eleven-flash-v2.5` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 40/0 | - |
| `elevenlabs/eleven-turbo-v2` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 40/0 | - |
| `elevenlabs/eleven-turbo-v2.5` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 40/0 | - |
| `elevenlabs/eleven-v3-conversational` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 40/0 | - |
| `elevenlabs/eleven-v4-turbo` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 40/0 | - |
| `deepgram/flux-tts` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 45/0 | - |
| `minimax/speech-2.8-turbo` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 60/0 | - |
| `elevenlabs/eleven-multilingual-v2` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 80/0 | - |
| `elevenlabs/eleven-v3` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 80/0 | - |
| `elevenlabs/eleven-v4` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 80/0 | - |
| `minimax/speech-2.8-hd` | text -> speech | read aloud: spoken replies, podcasts, accessibility | - | 100/0 | - |

## Image (78)

create or edit images: covers, illustrations, background removal

| Model | What it does | What it is for in Chase | Context | US$/1M in/out | Notes |
|---|---|---|---|---|---|
| `openrouter/auto` | text+image+audio+file+video -> text+image (tools, reasoning) | OpenRouter router: picks the model itself per question | 2000k | abierto/abierto | - |
| `openrouter/auto-beta` | text+image+audio+file+video -> text+image (tools, reasoning) | OpenRouter router: picks the model itself per question | 2000k | abierto/abierto | - |
| `openrouter/auto-code` | text+image+audio+file+video -> text+image (tools, reasoning) | OpenRouter router: picks the model itself per question | 2000k | abierto/abierto | - |
| `black-forest-labs/flux-3-1-image` | text+image -> image | create or edit images: covers, illustrations, background removal | 46k | 0/0 | - |
| `black-forest-labs/flux-3-image` | text+image -> image | create or edit images: covers, illustrations, background removal | 46k | 0/0 | - |
| `black-forest-labs/flux-3-image-klein` | text+image -> image | create or edit images: covers, illustrations, background removal | 46k | 0/0 | - |
| `black-forest-labs/flux.2-flex` | text+image -> image | create or edit images: covers, illustrations, background removal | 67k | 0/0 | - |
| `black-forest-labs/flux.2-klein-4b` | text+image -> image | create or edit images: covers, illustrations, background removal | 40k | 0/0 | open weights, downloadable |
| `black-forest-labs/flux.2-max` | text+image -> image | create or edit images: covers, illustrations, background removal | 46k | 0/0 | - |
| `black-forest-labs/flux.2-pro` | text+image -> image | create or edit images: covers, illustrations, background removal | 46k | 0/0 | - |
| `bytedance-seed/seedream-4.5` | image+text -> image | create or edit images: covers, illustrations, background removal | 4k | 0/0 | - |
| `bytedance-seed/seedream-5-0-flash` | text+image -> image | create or edit images: covers, illustrations, background removal | - | 0/0 | - |
| `bytedance-seed/seedream-5-0-lite` | text+image -> image | create or edit images: covers, illustrations, background removal | - | 0/0 | - |
| `bytedance-seed/seedream-5-0-pro` | text+image -> image | create or edit images: covers, illustrations, background removal | - | 0/0 | - |
| `bytedance-seed/seedream-5-5` | text+image -> image | create or edit images: covers, illustrations, background removal | - | 0/0 | - |
| `krea/k3-edit` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `krea/krea-2-large` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `krea/krea-2-medium` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `krea/krea-2-medium-turbo` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `meta/muse-image` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `qwen/qwen-image-2.1-pro` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `qwen/qwen-image-2.1-turbo` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `qwen/qwen-image-3` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `qwen/qwen-image-3-pro` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v2` | text -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v3` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4-pro` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4-pro-vector` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4-styles` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4-styles-pro` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4-styles-pro-vector` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4-styles-vector` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4-vector` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4.1` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4.1-flash` | text -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4.1-flash-v2` | text -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4.1-pro` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4.1-pro-vector` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4.1-utility` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4.1-utility-pro` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/recraft-v4.1-vector` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `recraft/remove-background` | image -> image | create or edit images: covers, illustrations, background removal | - | 0/0 | - |
| `sourceful/riverflow-v2-fast` | text+image -> image | create or edit images: covers, illustrations, background removal | 8k | 0/0 | - |
| `sourceful/riverflow-v2-pro` | text+image -> image | create or edit images: covers, illustrations, background removal | 8k | 0/0 | - |
| `sourceful/riverflow-v2.5-fast` | text+image -> image (reasoning) | create or edit images: covers, illustrations, background removal | 32k | 0/0 | - |
| `sourceful/riverflow-v2.5-pro` | text+image -> image (reasoning) | create or edit images: covers, illustrations, background removal | 32k | 0/0 | - |
| `sourceful/riverflow-v2.6-pro` | text+image -> image (reasoning) | create or edit images: covers, illustrations, background removal | 32k | 0/0 | - |
| `tencent/hy-image-v3.5-preview` | text+image -> image | create or edit images: covers, illustrations, background removal | 100k | 0/0 | - |
| `tencent/hy-world-2.1-panorama` | text -> image | create or edit images: covers, illustrations, background removal | 4k | 0/0 | - |
| `x-ai/grok-imagine-image-2.0` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | - |
| `x-ai/grok-imagine-image-2.0:batch` | text+image -> image | create or edit images: covers, illustrations, background removal | 65k | 0/0 | batch half price |
| `google/gemini-3.1-flash-lite-image:batch` | image+text -> image+text (reasoning, web search) | create or edit images: covers, illustrations, background removal | 65k | 0.125/0.75 | batch half price |
| `google/gemini-3.1-flash-lite-image` | image+text -> image+text (reasoning, web search) | create or edit images: covers, illustrations, background removal | 65k | 0.25/1.5 | - |
| `google/gemini-2.5-flash-image` | image+text -> image+text (web search) | create or edit images: covers, illustrations, background removal | 32k | 0.3/2.5 | expires 2027-03-15 |
| `google/gemini-3.1-flash-image` | image+text -> image+text (reasoning, web search) | create or edit images: covers, illustrations, background removal | 131k | 0.5/3 | - |
| `google/gemini-3.1-flash-image-preview` | image+text -> image+text (reasoning, web search) | create or edit images: covers, illustrations, background removal | 65k | 0.5/3 | expires 2026-12-28 |
| `google/gemini-nano-banana-2.1:batch` | image+text -> image+text (tools, reasoning, web search) | create or edit images: covers, illustrations, background removal | 65k | 0.75/3.75 | batch half price |
| `google/gemini-nano-banana-2.1` | image+text -> image+text (tools, reasoning, web search) | create or edit images: covers, illustrations, background removal | 65k | 1.5/7.5 | - |
| `google/gemini-nano-banana-3` | image+text -> image+text (tools, reasoning, web search) | create or edit images: covers, illustrations, background removal | 131k | 1.5/7.5 | - |
| `microsoft/mai-image-2.6-flash` | text+image -> image | create or edit images: covers, illustrations, background removal | 4k | 1.75/0 | - |
| `microsoft/mai-image-2.7-flash` | text+image -> image | create or edit images: covers, illustrations, background removal | 4k | 1.75/0 | - |
| `google/gemini-3-pro-image` | image+text -> image+text (tools, reasoning, web search) | create or edit images: covers, illustrations, background removal | 131k | 2/12 | - |
| `google/gemini-3-pro-image-preview` | image+text -> image+text (reasoning, web search) | create or edit images: covers, illustrations, background removal | 65k | 2/12 | expires 2026-12-28 |
| `minimax/minimax-h3-image` | text+image -> image | create or edit images: covers, illustrations, background removal | 4k | 2.3/0 | open weights, downloadable |
| `minimax/minimax-h3-image-highspeed` | text+image -> image | create or edit images: covers, illustrations, background removal | 4k | 2.3/0 | - |
| `openai/gpt-image-2.5-flare:batch` | text+image -> image | create or edit images: covers, illustrations, background removal | 400k | 4/4 | batch half price |
| `openai/gpt-image-2.5-sunburst:batch` | text+image -> image | create or edit images: covers, illustrations, background removal | 400k | 4/4 | batch half price |
| `openai/gpt-image-2.6-flare:batch` | text+image -> image | create or edit images: covers, illustrations, background removal | 400k | 4/4 | batch half price |
| `openai/gpt-image-2.6-sunburst:batch` | text+image -> image | create or edit images: covers, illustrations, background removal | 400k | 4/4 | batch half price |
| `microsoft/mai-image-2.6` | text+image -> image | create or edit images: covers, illustrations, background removal | 4k | 5/0 | - |
| `microsoft/mai-image-2.7` | text+image -> image | create or edit images: covers, illustrations, background removal | 4k | 5/0 | - |
| `openai/gpt-5.4-image-2` | image+text+file -> image+text (reasoning, web search) | create or edit images: covers, illustrations, background removal | 272k | 8/15 | - |
| `openai/gpt-image-2` | text+image -> image | create or edit images: covers, illustrations, background removal | 400k | 8/8 | expires 2027-02-10 |
| `openai/gpt-image-2.5-flare` | text+image -> image | create or edit images: covers, illustrations, background removal | 400k | 8/8 | - |
| `openai/gpt-image-2.5-sunburst` | text+image -> image | create or edit images: covers, illustrations, background removal | 400k | 8/8 | - |
| `openai/gpt-image-2.6-flare` | text+image -> image | create or edit images: covers, illustrations, background removal | 400k | 8/8 | - |
| `openai/gpt-image-2.6-sunburst` | text+image -> image | create or edit images: covers, illustrations, background removal | 400k | 8/8 | - |

## Video (33)

create video from text or image: clips and tutorials

| Model | What it does | What it is for in Chase | Context | US$/1M in/out | Notes |
|---|---|---|---|---|---|
| `alibaba/happyhorse-1.0` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `alibaba/happyhorse-1.1` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `alibaba/happywan` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `alibaba/happywan-prime` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `alibaba/wan-3.0` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `alibaba/wan-3.0-prime` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `black-forest-labs/flux-3-1-video` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `black-forest-labs/flux-3-video` | text+image+video -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `black-forest-labs/flux-video-edit` | text+video -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `black-forest-labs/flux-video-upscale` | text+video -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `bytedance/seedance-2.0` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `bytedance/seedance-2.0-fast` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `bytedance/seedance-2.0-mini` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `bytedance/seedance-2.5` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `bytedance/seedance-2.5-flash` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `google/veo-3.1` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `google/veo-3.1-fast` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `google/veo-3.1-lite` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `heygen/avatar-iv` | text+image+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `heygen/heygen-avatar-6` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `heygen/heygen-avatar-6-turbo` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `heygen/heygen-video-1` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `minimax/hailuo-2.3` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `minimax/hailuo-3` | text+image+video+audio -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `minimax/hailuo-3-max` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `runway/aleph-2` | text+image+video -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `runway/gen-4.5` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `tbc/mischief-1` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `x-ai/grok-imagine-video` | text+image+video -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `x-ai/grok-imagine-video-1.5` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `x-ai/grok-imagine-video-1.5-lite` | text+image -> video | create video from text or image: clips and tutorials | - | 0/0 | - |
| `google/gemini-omni-1.1-flash` | text+image+video -> text+video (reasoning, web search) | create video from text or image: clips and tutorials | 131k | 1.5/9 | - |
| `google/gemini-omni-1.2-flash` | text+image+video -> text+video (reasoning, web search) | create video from text or image: clips and tutorials | 131k | 1.5/9 | - |

## Audio (5)

converse with audio in and out

| Model | What it does | What it is for in Chase | Context | US$/1M in/out | Notes |
|---|---|---|---|---|---|
| `google/lyria-3-clip-preview` | text+image -> text+audio | converse with audio in and out | 1048k | 0/0 | - |
| `google/lyria-3-pro-preview` | text+image -> text+audio | converse with audio in and out | 1048k | 0/0 | - |
| `google/lyria-4` | text+audio -> text+audio | converse with audio in and out | 1048k | 0/0 | - |
| `openai/gpt-audio-mini` | text+audio -> text+audio (tools) | converse with audio in and out | 128k | 0.6/2.4 | expires 2027-01-20 |
| `openai/gpt-audio` | text+audio -> text+audio (tools) | converse with audio in and out | 128k | 2.5/10 | expires 2027-01-20 |

## Text (452)

chat, writing, code, analysis: the main model's general work

| Model | What it does | What it is for in Chase | Context | US$/1M in/out | Notes |
|---|---|---|---|---|---|
| `nvidia/switchyard` | text -> text | chat, writing, code, analysis: the main model's general work | 1000k | abierto/abierto | - |
| `openrouter/bodybuilder` | text -> text | OpenRouter router: picks the model itself per question | 128k | abierto/abierto | - |
| `openrouter/fusion` | text -> text | OpenRouter router: picks the model itself per question | 1000k | abierto/abierto | - |
| `openrouter/pareto-code` | text -> text (tools, reasoning) | OpenRouter router: picks the model itself per question | 2000k | abierto/abierto | - |
| `typesafe/jev-router` | audio+file+image+text+video -> text (tools, reasoning) | router: picks the model itself per question | 1000k | abierto/abierto | - |
| `~unbiased/pareto-latest` | text+image -> text | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | abierto/abierto | moving alias |
| `google/gemma-4-26b-a4b-it:free` | image+text+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0/0 | free, open weights, downloadable |
| `google/gemma-4-31b-it:free` | image+text+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0/0 | free, open weights, downloadable |
| `liquid/lfm-3-1.7b:free` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 0/0 | free, open weights, downloadable |
| `nvidia/nemotron-3-nano-omni-30b-a3b-reasoning:free` | text+audio+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 256k | 0/0 | free, open weights, downloadable |
| `nvidia/nemotron-3-ultra-550b-a55b:free` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1000k | 0/0 | free, open weights, downloadable |
| `nvidia/nemotron-3.5-lightning:free` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1000k | 0/0 | free, open weights, downloadable |
| `nvidia/nemotron-3.5-super-vl:free` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0/0 | free, open weights, downloadable |
| `openrouter/free` | text+image -> text (tools, reasoning) | OpenRouter router: picks the model itself per question | 200k | 0/0 | - |
| `recursive/flint-v1.1:free` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 0/0 | free, open weights, downloadable |
| `scaledown/toolcall-fast:free` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 100k | 0/0 | free |
| `scaledown/toolcall:free` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 1000k | 0/0 | free |
| `z-ai/glm-5.3:free` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0/0 | free, open weights, downloadable |
| `~recursive/flint-latest:free` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 0/0 | free, moving alias |
| `~z-ai/glm-latest:free` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0/0 | free, moving alias |
| `inclusionai/ling-3.0-flash` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 0.021/0.063 | open weights, downloadable |
| `z-ai/glm-5.3-flash:batch` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.023/0.068 | batch half price, open weights, downloadable |
| `openai/gpt-oss-20b:batch` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.024/0.112 | batch half price, open weights, downloadable |
| `qwen/qwen4-35b-a3b` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.024/0.144 | open weights, downloadable |
| `thinkingmachines/inkling-2-mini:tee` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.0241/0.0965 | open weights, downloadable |
| `mistralai/mistral-nemo` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 131k | 0.029/0.03 | open weights, downloadable |
| `qwen/qwen4-35b-a3b:tee` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.029/0.175 | open weights, downloadable |
| `openai/gpt-oss-120b:batch` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.0296/0.136 | batch half price, open weights, downloadable |
| `inference-net/schematron-v2-turbo` | text -> text | chat, writing, code, analysis: the main model's general work | 128k | 0.03/0.15 | open weights, downloadable |
| `nvidia/nemotron-3.5-lightning` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.03/0.15 | open weights, downloadable |
| `openai/gpt-oss-20b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.03/0.13 | open weights, downloadable |
| `qwen/qwen3.7-flash` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0.03/0.13 | - |
| `upstage/solar-mini-4-5` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 524k | 0.03/0.12 | - |
| `google/gemma-4-26b-a4b-it:tee` | image+text+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.032/0.117 | open weights, downloadable |
| `amazon/nova-micro-v1` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 128k | 0.035/0.14 | - |
| `deepseek/deepseek-v4.1-flash-1017:batch` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.035/0.149 | batch half price, open weights, downloadable |
| `qwen/qwen3.8-27b` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1024k | 0.035/1.5 | open weights, downloadable |
| `cohere/command-r7b-12-2024` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 128k | 0.0375/0.15 | open weights, downloadable |
| `sao10k/l3-lunaris-8b` | text -> text | chat, writing, code, analysis: the main model's general work | 8k | 0.04/0.05 | open weights, downloadable |
| `scaledown/extract` | text+image+file -> text | extract structured data from documents | 1000k | 0.04/0 | - |
| `scaledown/summarize` | text+image+file -> text | summarize long documents cheaply | 1000k | 0.04/0 | - |
| `tencent/hy-mt2-1.8b` | text -> text | chat, writing, code, analysis: the main model's general work | 8k | 0.044/0.177 | open weights, downloadable |
| `deepseek/deepseek-v4.1-flash-1017` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.045/0.25 | open weights, downloadable |
| `deepseek/deepseek-v4-flash-0731:batch` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.048/0.144 | batch half price, open weights, downloadable |
| `anthropic/claude-haiku-5.5:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 0.05/0.25 | batch half price |
| `deepseek/deepseek-v4.1-flash` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.05/0.48 | open weights, downloadable |
| `deepseek/deepseek-v4.1-flash-1214:batch` | text+image -> text (reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.05/0.2 | batch half price, open weights, downloadable |
| `deepseek/deepseek-v4.1-flash:batch` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.05/0.15 | batch half price, open weights, downloadable |
| `google/gemma-3-12b-it` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 131k | 0.05/0.15 | open weights, downloadable |
| `google/gemma-3-4b-it` | text+image -> text | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 131k | 0.05/0.1 | open weights, downloadable |
| `inference-net/schematron-v2-small` | text -> text | chat, writing, code, analysis: the main model's general work | 128k | 0.05/0.23 | open weights, downloadable |
| `liquid/lfm-2.5-24b-a2b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 128k | 0.05/0.7 | open weights, downloadable |
| `meta-llama/llama-3.1-8b-instruct` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 131k | 0.05/0.08 | open weights, downloadable |
| `meta-llama/llama-3.2-3b-instruct` | text -> text | chat, writing, code, analysis: the main model's general work | 131k | 0.05/0.33 | open weights, downloadable |
| `mistralai/mistral-small-24b-instruct-2501` | text -> text | chat, writing, code, analysis: the main model's general work | 32k | 0.05/0.08 | open weights, downloadable |
| `openai/gpt-5-nano` | text+image+file -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 0.05/0.4 | expires 2027-02-09 |
| `openai/gpt-6-luna-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.05/0.25 | batch half price |
| `openai/gpt-6-luna:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.05/0.25 | batch half price |
| `amazon/nova-lite-v1` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 300k | 0.06/0.24 | - |
| `deepseek/deepseek-v4-flash-0731` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.06/0.18 | open weights, downloadable |
| `ibm-granite/granite-4.2-8b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.06/0.15 | open weights, downloadable |
| `nvidia/nemotron-3-nano-30b-a3b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 0.06/0.24 | open weights, downloadable |
| `qwen/qwen3.8-27b:tee` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.06/1.25 | open weights, downloadable |
| `~deepseek/deepseek-v4-flash-latest` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.06/0.18 | moving alias |
| `z-ai/glm-4.7-flash` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.0605/0.4 | open weights, downloadable |
| `qwen/qwen3.5-35b-a3b` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.065/0.75 | open weights, downloadable |
| `qwen/qwen3.5-flash-02-23` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0.065/0.26 | - |
| `z-ai/glm-5.3` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.0697/1.4 | open weights, downloadable |
| `meta/muse-ember-1.1` | text+image+video+file+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.07/0.35 | - |
| `microsoft/phi-4` | text -> text | chat, writing, code, analysis: the main model's general work | 16k | 0.07/0.14 | open weights, downloadable, expires 2026-12-31 |
| `particle-ai/particle-1` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.07/0.5 | - |
| `tencent/hy4-flash` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.07/0.281 | open weights, downloadable |
| `qwen/qwen3.5-9b` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.074/0.108 | open weights, downloadable |
| `tencent/hy-mt2-30b-a3b` | text -> text | chat, writing, code, analysis: the main model's general work | 8k | 0.074/0.295 | open weights, downloadable |
| `tencent/hy-mt2-7b` | text -> text | chat, writing, code, analysis: the main model's general work | 8k | 0.074/0.295 | open weights, downloadable |
| `z-ai/glm-5.3-flash` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.074/0.24 | open weights, downloadable |
| `~z-ai/glm-flash-latest` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.074/0.24 | moving alias |
| `inclusionai/ling-3.1-flash` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.075/0.225 | open weights, downloadable |
| `mistralai/ministral-8b-2512:batch` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.075/0.075 | batch half price, open weights, downloadable |
| `mistralai/mistral-small-2603:batch` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.075/0.3 | batch half price, open weights, downloadable |
| `mistralai/mistral-small-3.2-24b-instruct` | image+text -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 131k | 0.075/0.2 | open weights, downloadable |
| `nvidia/nemotron-3-super-120b-a12b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 0.075/0.4 | open weights, downloadable |
| `openai/gpt-4o-mini:batch` | text+image+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 128k | 0.075/0.3 | batch half price |
| `prism-ml/ternary-bonsai-2-27b` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.075/0.5 | open weights, downloadable |
| `thinkingmachines/inkling-2-mini` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.075/0.3 | open weights, downloadable |
| `google/gemma-3-27b-it` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 131k | 0.08/0.16 | open weights, downloadable |
| `gryphe/mythomax-l2-13b` | text -> text | chat, writing, code, analysis: the main model's general work | 4k | 0.08/0.11 | open weights, downloadable |
| `liquid/lfm-3-1.7b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 0.08/0.2 | open weights, downloadable |
| `prism-ml/ternary-bonsai-2-9b` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.08/0.13 | open weights, downloadable |
| `qwen/qwen3-32b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.08/0.28 | open weights, downloadable |
| `z-ai/glm-5.3-flash:tee` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.08/0.5 | open weights, downloadable |
| `~z-ai/glm-flash-latest:tee` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.08/0.5 | moving alias |
| `deepseek/deepseek-v4-flash` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.09/0.18 | open weights, downloadable |
| `google/gemma-4-26b-a4b-it` | image+text+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.09/0.27 | open weights, downloadable |
| `openai/gpt-oss-120b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.09/0.36 | open weights, downloadable |
| `qwen/qwen3-235b-a22b-2507` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 262k | 0.09/0.55 | open weights, downloadable |
| `qwen/qwen3-next-80b-a3b-instruct` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 262k | 0.09/1.1 | open weights, downloadable |
| `upstage/solar-pro-4-contributor` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 524k | 0.09/0.36 | - |
| `google/gemma-4-31b-it:tee` | image+text+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 131k | 0.096/0.296 | open weights, downloadable |
| `anthropic/claude-haiku-5.5` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 0.1/0.5 | - |
| `bytedance-seed/seed-2.0-mini` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.1/0.4 | - |
| `bytedance/ui-tars-1.5-7b` | image+text -> text | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 128k | 0.1/0.2 | open weights, downloadable |
| `google/gemini-2.5-flash-lite` | text+image+file+audio+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.1/0.4 | - |
| `meta-llama/llama-4-scout` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1310k | 0.1/0.3 | open weights, downloadable |
| `meta/muse-ember` | text+image+video+file+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.1/0.5 | - |
| `meta/muse-spark-1.2-contributor` | text+image+video+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.1/0.2 | - |
| `meta/muse-spark-1.3-contributor` | text+image+video+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.1/0.2 | - |
| `mistralai/ministral-3b-2512` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 131k | 0.1/0.1 | open weights, downloadable |
| `mistralai/voxtral-small-24b-2507` | text+audio+file -> text (tools) | chat, writing, code, analysis: the main model's general work; reads files | 32k | 0.1/0.3 | open weights, downloadable |
| `openai/gpt-4.1-nano` | image+text+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1047k | 0.1/0.4 | - |
| `openai/gpt-5.4-nano:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 0.1/0.625 | batch half price |
| `openai/gpt-5.6-luna-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.1/0.6 | batch half price |
| `openai/gpt-5.6-luna:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.1/0.6 | batch half price |
| `openai/gpt-6-luna` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.1/0.5 | - |
| `openai/gpt-6-luna-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.1/0.5 | - |
| `qwen/qwen3-30b-a3b-instruct-2507` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 262k | 0.1/0.3 | open weights, downloadable |
| `rekaai/reka-edge` | image+text+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 16k | 0.1/0.1 | open weights, downloadable |
| `rekaai/reka-flash-3` | text -> text (reasoning) | chat, writing, code, analysis: the main model's general work | 65k | 0.1/0.2 | open weights, downloadable |
| `~anthropic/claude-haiku-latest` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 0.1/0.5 | moving alias |
| `~openai/gpt-luna-latest` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.1/0.5 | moving alias |
| `inclusionai/lingsante-3.1-air-vl` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 131k | 0.12/0.36 | open weights, downloadable, expires 2027-01-10 |
| `qwen/qwen3-14b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 40k | 0.12/0.24 | open weights, downloadable |
| `qwen/qwen3-30b-a3b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 40k | 0.12/0.5 | open weights, downloadable |
| `qwen/qwen3-coder-next` | text -> text (tools) | coding: generate and fix code | 262k | 0.12/0.8 | open weights, downloadable |
| `qwen/qwen3.6-35b-a3b` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.12/0.9 | open weights, downloadable |
| `google/gemini-3.1-flash-lite:batch` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.125/0.75 | batch half price |
| `meta/muse-glimmer-30b` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 131k | 0.13/0.9 | open weights, downloadable |
| `xiaomi/mimo-v2.6-flash` | text+image+video+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.14/0.28 | open weights, downloadable |
| `cohere/command-r-08-2024` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 128k | 0.15/0.6 | open weights, downloadable |
| `deepseek/deepseek-v4.1-flash-1214` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.15/0.6 | open weights, downloadable |
| `google/gemini-3.5-flash-lite:batch` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.15/1.25 | batch half price |
| `minimax/minimax-m3.1-flash` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.15/0.6 | open weights, downloadable |
| `mistralai/codestral-2508:batch` | text+file -> text (tools) | coding: generate and fix code | 256k | 0.15/0.45 | batch half price, expires 2026-12-31 |
| `mistralai/ministral-8b-2512` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.15/0.15 | open weights, downloadable |
| `mistralai/mistral-small-2603` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.15/0.6 | open weights, downloadable |
| `nvidia/nemotron-3.5-super-vl` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.15/0.47 | open weights, downloadable |
| `openai/gpt-4o-mini` | text+image+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 128k | 0.15/0.6 | - |
| `openai/gpt-4o-mini-2024-07-18` | text+image+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 128k | 0.15/0.6 | - |
| `perceptron/perceptron-mk1` | text+image+video -> text (reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 32k | 0.15/1.5 | - |
| `perceptron/perceptron-mk1.5` | text+image+video+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 36k | 0.15/1.5 | - |
| `qwen/qwen3-coder-30b-a3b-instruct` | text -> text (tools) | coding: generate and fix code | 262k | 0.15/0.6 | open weights, downloadable |
| `qwen/qwen3-vl-30b-a3b-instruct` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.15/0.6 | open weights, downloadable |
| `qwen/qwen3.8-flash` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0.15/0.47 | - |
| `qwen/qwen3.8-flash-next` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.15/0.5 | open weights, downloadable |
| `qwen/qwen3.8-omni-flash` | text+image+audio+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0.15/0.47 | - |
| `radixark/daisyrose-27b` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.15/1.875 | open weights, downloadable |
| `thinkingmachines/inkling-2-small` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.15/0.5 | open weights, downloadable |
| `upstage/solar-pro4` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 524k | 0.15/0.6 | - |
| `~deepseek/deepseek-flash-latest` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.15/0.6 | moving alias |
| `qwen/qwen3.8-27b:batch` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.16/2 | batch half price, open weights, downloadable |
| `openai/gpt-oss-safeguard-20b` | text -> text (tools, reasoning) | guardrail: detect risky content | 131k | 0.17/0.36 | open weights, downloadable |
| `meta-llama/llama-guard-4-12b` | image+text -> text | guardrail: detect risky content | 163k | 0.18/0.18 | open weights, downloadable |
| `qwen/qwen3.5-27b:tee` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.18/1.5 | open weights, downloadable |
| `qwen/qwen3.6-flash` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0.1875/1.125 | - |
| `moonshotai/kimi-k3` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.192/15.9 | open weights, downloadable |
| `~moonshotai/kimi-latest` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.192/15.9 | moving alias |
| `qwen/qwen3-coder-flash` | text -> text (tools) | coding: generate and fix code | 1000k | 0.195/0.975 | - |
| `cognitivecomputations/dolphin-mistral-24b-venice-edition` | text -> text | chat, writing, code, analysis: the main model's general work | 128k | 0.2/0.9 | open weights, downloadable |
| `google/gemma-4-31b-it` | image+text+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.2/0.4 | open weights, downloadable |
| `kt/midm-k-3.0-pro` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 261k | 0.2/0.8 | - |
| `mistralai/ministral-14b-2512` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.2/0.2 | open weights, downloadable |
| `openai/gpt-4.1-mini:batch` | image+text+file -> text (tools, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1047k | 0.2/0.8 | batch half price, expires 2027-01-14 |
| `openai/gpt-5.4-nano` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 0.2/1.25 | - |
| `openai/gpt-5.6-luna` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.2/1.2 | - |
| `openai/gpt-5.6-luna-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.2/1.2 | - |
| `qwen/qwen3-vl-235b-a22b-instruct` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.2/0.88 | open weights, downloadable |
| `ricursiveai/ripple-65b-preview` | text -> text (reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.2/0.6 | open weights, downloadable |
| `stepfun/step-3.7-flash` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 256k | 0.2/1.15 | open weights, downloadable |
| `z-ai/glm-4.5-air` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.2/1.1 | open weights, downloadable |
| `moonshotai/kimi-k3.1-pro` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.21/8.1 | open weights, downloadable |
| `~moonshotai/kimi-pro-latest` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.21/8.1 | moving alias |
| `deepseek/deepseek-v4-flash-vision-exp` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.2156/0.6468 | open weights, downloadable |
| `minimax/minimax-m3:batch` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 524k | 0.224/0.88 | batch half price, open weights, downloadable |
| `qwen/qwen3.7-plus:batch` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.23/0.92 | batch half price |
| `meta/muse-glimmer-30b:batch` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 131k | 0.24/0.96 | batch half price, open weights, downloadable |
| `qwen/qwen3.6-27b:tee` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.249/2.43 | open weights, downloadable |
| `bytedance-seed/seed-2.0-lite` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.25/2 | - |
| `deepseek/deepseek-chat-v3-0324` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 163k | 0.25/1 | open weights, downloadable |
| `deepseek/deepseek-chat-v3.1` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 163k | 0.25/0.95 | open weights, downloadable |
| `google/gemini-3-flash-preview:batch` | text+image+file+audio+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.25/1.5 | batch half price |
| `google/gemini-3.1-flash-lite` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.25/1.5 | - |
| `google/gemini-3.1-flash-lite-preview` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.25/1.5 | expires 2026-12-28 |
| `mistralai/mistral-large-2512:batch` | text+image+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 262k | 0.25/0.75 | batch half price, open weights, downloadable |
| `openai/gpt-5-mini` | text+image+file -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 0.25/2 | - |
| `openai/gpt-5.1-codex-mini` | image+text -> text (tools, reasoning) | coding: generate and fix code | 400k | 0.25/2 | - |
| `qwen/qwen3-vl-8b-instruct` | image+text -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.25/0.75 | open weights, downloadable |
| `deepseek/deepseek-chat` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 163k | 0.2574/1.029 | open weights, downloadable |
| `qwen/qwen-plus` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 1000k | 0.26/0.78 | - |
| `qwen/qwen3.5-122b-a10b` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.26/2.08 | open weights, downloadable |
| `qwen/qwen3.5-27b` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.26/2.6 | open weights, downloadable |
| `qwen/qwen3.5-plus-02-15` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0.26/1.56 | - |
| `deepseek/deepseek-v3.1-terminus` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 163k | 0.27/1 | open weights, downloadable |
| `deepseek/deepseek-v3.2-exp` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 163k | 0.27/0.41 | open weights, downloadable |
| `baidu/ernie-5.5-flash-preview` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1024k | 0.28/1.13 | open weights, downloadable |
| `deepseek/deepseek-v3.2` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 163k | 0.28/0.42 | open weights, downloadable |
| `z-ai/glm-5.3:batch` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.28/1.249 | batch half price, open weights, downloadable |
| `cohere/command-a-plus` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 192k | 0.3/1.5 | open weights, downloadable |
| `deepseek/deepseek-v4.1-flash-1017:tee` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.3/1.2 | open weights, downloadable |
| `google/gemini-3.5-flash-lite` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.3/2.5 | - |
| `inclusionai/ling-3.2-flash` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.3/0.9 | open weights, downloadable |
| `minimax/minimax-m2.5` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 65k | 0.3/1.2 | open weights, downloadable |
| `minimax/minimax-m3` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.3/1.2 | open weights, downloadable |
| `mistralai/codestral-2508` | text+file -> text (tools) | coding: generate and fix code | 256k | 0.3/0.9 | expires 2026-12-31 |
| `motif-technologies/motif-3` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 0.3/1.2 | open weights, downloadable |
| `qwen/qwen3-coder` | text -> text (tools) | coding: generate and fix code | 262k | 0.3/1 | open weights, downloadable |
| `qwen/qwen3.5-plus-20260420` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0.3/1.8 | - |
| `reflection/beam-1.0-501b-a23b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.3/1 | open weights, downloadable |
| `thedrummer/cydonia-24b-v4.1` | text -> text | chat, writing, code, analysis: the main model's general work | 131k | 0.3/0.5 | open weights, downloadable |
| `z-ai/glm-4.6v` | image+text+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 131k | 0.3/0.9 | open weights, downloadable |
| `~deepseek/deepseek-flash-latest:tee` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.3/1.2 | moving alias |
| `qwen/qwen3.6-27b` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.32/3.2 | open weights, downloadable |
| `qwen/qwen3.7-plus` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0.32/1.28 | - |
| `qwen/qwen3.6-plus` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0.325/1.95 | - |
| `amazon/nova-2-lite-v1` | text+image+video+file -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 0.33/2.75 | - |
| `meta-llama/llama-4-maverick` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 524k | 0.35/1 | open weights, downloadable |
| `mistralai/mistral-small-3.1-24b-instruct` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 128k | 0.351/0.555 | open weights, downloadable |
| `qwen/qwen-2.5-72b-instruct` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 32k | 0.36/0.4 | open weights, downloadable |
| `thinkingmachines/inkling-small:batch` | text+image+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 524k | 0.36/0.96 | batch half price, open weights, downloadable |
| `z-ai/glm-5.3-flashx` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.37/1.25 | - |
| `z-ai/glm-5.3-flashx-legal` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.37/1.25 | - |
| `moonshotai/kimi-k3.1-pro:batch` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.372/5.583 | batch half price, open weights, downloadable |
| `google/gemini-3.6-flash:batch` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.375/1.875 | batch half price, expires 2027-01-28 |
| `google/gemini-3.7-flash:batch` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.375/1.875 | batch half price, expires 2027-01-28 |
| `google/gemini-3.8-flash:batch` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.375/1.875 | batch half price |
| `openai/gpt-5.4-mini:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 0.375/2.25 | batch half price |
| `morph/morph-v3-fast:batch` | text -> text | chat, writing, code, analysis: the main model's general work | 81k | 0.4/0.6 | batch half price |
| `openai/gpt-4.1-mini` | image+text+file -> text (tools, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1047k | 0.4/1.6 | expires 2027-01-14 |
| `thedrummer/unslopnemo-12b` | text -> text | chat, writing, code, analysis: the main model's general work | 1024k | 0.4/0.4 | open weights, downloadable |
| `z-ai/glm-4.7` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 202k | 0.4/1.75 | open weights, downloadable |
| `tencent/hy4` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.417/1.25 | open weights, downloadable |
| `xiaomi/mimo-v2.6-pro` | text+image+video+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.435/0.87 | open weights, downloadable |
| `morph/morph-v3-large:batch` | text -> text | chat, writing, code, analysis: the main model's general work | 262k | 0.45/0.95 | batch half price |
| `thinkingmachines/inkling-small` | text+image+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 524k | 0.45/1.2 | open weights, downloadable |
| `anthropic/claude-haiku-4.5:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 200k | 0.5/2.5 | batch half price |
| `bytedance-seed/seed-2-1-turbo` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.5/2.5 | - |
| `deepseek/deepseek-r1-0528` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 163k | 0.5/2.15 | open weights, downloadable |
| `google/gemini-3-flash-preview` | text+image+file+audio+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.5/3 | - |
| `inclusionai/ling-3.2-air` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.5/1 | open weights, downloadable |
| `mistralai/mistral-large-2512` | text+image+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 262k | 0.5/1.5 | open weights, downloadable |
| `moonshotai/kimi-k2.5` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.5/2.5 | open weights, downloadable |
| `nvidia/nemotron-3-ultra-550b-a55b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 0.5/2.2 | open weights, downloadable |
| `openai/gpt-6.1-terra-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.5/2.5 | batch half price |
| `openai/gpt-6.1-terra:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 0.5/2.5 | batch half price |
| `xiaomi/mimo-v2.6-flash-mopd` | text+image+video+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.5/1 | open weights, downloadable |
| `z-ai/glm-4.6` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 202k | 0.5/2 | open weights, downloadable |
| `thedrummer/skyfall-36b-v2` | text -> text | chat, writing, code, analysis: the main model's general work | 32k | 0.55/0.8 | open weights, downloadable |
| `meta-llama/llama-3.3-70b-instruct` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 131k | 0.59/0.79 | open weights, downloadable |
| `elorian/glimpse` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.6/3 | - |
| `minimax/minimax-m2.7` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 196k | 0.6/1.8 | open weights, downloadable |
| `qwen/qwen3.5-397b-a17b` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.6/3.6 | open weights, downloadable |
| `writer/palmyra-x5` | text -> text | chat, writing, code, analysis: the main model's general work | 1040k | 0.6/6 | - |
| `z-ai/glm-4.5` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.6/2.2 | open weights, downloadable, expires 2026-12-31 |
| `z-ai/glm-4.5v` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 65k | 0.6/1.8 | open weights, downloadable, expires 2026-12-31 |
| `z-ai/glm-5.2` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.62/2.42 | open weights, downloadable |
| `openai/gpt-5.1:batch` | image+text+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 0.625/5 | batch half price |
| `moonshotai/kimi-k2.7-code` | text+image -> text (tools, reasoning) | coding: generate and fix code | 262k | 0.63/3.5 | open weights, downloadable |
| `amazon/ergo-1.0:tee` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.6375/1.988 | open weights, downloadable |
| `google/gemma-2-27b-it` | text -> text | chat, writing, code, analysis: the main model's general work | 8k | 0.65/0.65 | open weights, downloadable |
| `moonshotai/kimi-k2.6` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 0.65/3.41 | open weights, downloadable |
| `deepseek/deepseek-v4-pro-0813` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.66/1.98 | open weights, downloadable |
| `qwen/qwen-2.5-coder-32b-instruct` | text -> text | coding: generate and fix code | 32k | 0.66/1 | open weights, downloadable |
| `~deepseek/deepseek-pro-latest` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.66/1.98 | moving alias |
| `aion-labs/aion-3.0-mini` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.7/1.4 | - |
| `aion-labs/aion-3.5-mini` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 0.7/1.4 | - |
| `mistralai/mistral-large-4-0` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 0.7/2.1 | open weights, downloadable |
| `meta-llama/llama-3.1-70b-instruct` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 131k | 0.72/0.72 | open weights, downloadable |
| `google/gemini-3.5-flash:batch` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.75/4.5 | batch half price |
| `google/gemini-3.6-flash` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.75/3.75 | expires 2027-01-28 |
| `google/gemini-3.7-flash` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.75/3.75 | expires 2027-01-28 |
| `google/gemini-4-hydrogen:batch` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.75/3.75 | batch half price |
| `mistralai/mistral-medium-3-5:batch` | text+image+file -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 262k | 0.75/3.75 | batch half price, open weights, downloadable |
| `openai/gpt-5.4-mini` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 0.75/4.5 | - |
| `~openai/gpt-mini-latest` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 0.75/4.5 | moving alias |
| `aion-labs/aion-2.0` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 0.8/1.6 | - |
| `aion-labs/aion-rp-llama-3.1-8b` | text -> text | chat, writing, code, analysis: the main model's general work | 32k | 0.8/1.6 | open weights, downloadable |
| `amazon/nova-pro-v1` | text+image -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 300k | 0.8/3.2 | - |
| `minimax/minimax-m4` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 0.8/3.1 | - |
| `morph/morph-v3-fast` | text -> text | chat, writing, code, analysis: the main model's general work | 262k | 0.8/1.2 | - |
| `qwen/qwen2.5-vl-72b-instruct` | text+image -> text | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 128k | 0.8/1 | open weights, downloadable |
| `google/gemini-3.8-flash` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 0.825/4.125 | - |
| `relace/relace-apply-3` | text -> text | chat, writing, code, analysis: the main model's general work | 256k | 0.85/1.25 | - |
| `openai/gpt-5.2:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 0.875/7 | batch half price |
| `deepseek/deepseek-v4-pro` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1048k | 0.8882/1.508 | open weights, downloadable |
| `morph/morph-v3-large` | text -> text | chat, writing, code, analysis: the main model's general work | 262k | 0.9/1.9 | - |
| `z-ai/glm-5.1:tee` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 202k | 0.94/2.95 | open weights, downloadable |
| `amazon/ergo-1.0` | text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work | 1048k | 1/3 | open weights, downloadable |
| `anthropic/claude-haiku-4.5` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 200k | 1/5 | - |
| `anthropic/claude-sonnet-5.5:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 1/5 | batch half price |
| `anthropic/claude-sonnet-5:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 1/5 | batch half price |
| `google/gemini-3.1-pro-preview:batch` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1/6 | batch half price |
| `nousresearch/hermes-4-405b` | text -> text (reasoning) | search the web with citations | 131k | 1/3 | open weights, downloadable |
| `openai/gpt-4.1:batch` | image+text+file -> text (tools, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1047k | 1/4 | batch half price |
| `openai/gpt-5.6-terra-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/6 | batch half price |
| `openai/gpt-5.6-terra:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/6 | batch half price |
| `openai/gpt-6-sol-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/5 | batch half price |
| `openai/gpt-6-sol:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/5 | batch half price |
| `openai/gpt-6.1-sol-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/5 | batch half price |
| `openai/gpt-6.1-sol:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/5 | batch half price |
| `openai/gpt-6.1-terra` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/5 | - |
| `openai/gpt-6.1-terra-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/5 | - |
| `openai/gpt-6.2-sol-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/5 | batch half price |
| `openai/gpt-6.2-sol:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/5 | batch half price |
| `perplexity/sonar` | text+image -> text (web search) | research the web with citations | 127k | 1/1 | - |
| `relace/relace-search` | text -> text (tools) | search the web with citations | 256k | 1/3 | - |
| `stepfun/step-5` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 1/2.7 | open weights, downloadable |
| `tngtech/deepseek-r1t2-chimera` | text -> text (reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 1/2.625 | open weights, downloadable |
| `x-ai/grok-4.3:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 1/2 | batch half price |
| `z-ai/glm-5` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 204k | 1/3.2 | open weights, downloadable |
| `~openai/gpt-terra-latest` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1/5 | moving alias |
| `baidu/ernie-light-dt-1.0-intl` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1024k | 1.13/3.94 | - |
| `qwen/qwen3.8-max-0902:batch` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 262k | 1.15/3.45 | batch half price |
| `thinkingmachines/inkling` | text+image+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 1.2/5 | open weights, downloadable |
| `z-ai/glm-5-turbo` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 202k | 1.2/4 | - |
| `z-ai/glm-5v-turbo` | image+text+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 202k | 1.2/4 | - |
| `google/gemini-2.5-pro-preview` | file+image+text+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1.25/10 | expires 2026-12-28 |
| `meta/muse-spark-1.1` | text+image+video+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1.25/4.25 | - |
| `meta/muse-spark-1.2` | text+image+video+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1.25/4.25 | - |
| `meta/muse-spark-1.3` | text+image+video+file -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1.25/4.25 | - |
| `meta/muse-spark-open` | text+image+video+file+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1.25/4.25 | open weights, downloadable |
| `openai/gpt-4o:batch` | text+image+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 128k | 1.25/5 | batch half price |
| `openai/gpt-5` | text+image+file -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 1.25/10 | expires 2027-02-09 |
| `openai/gpt-5.1` | image+text+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 1.25/10 | - |
| `openai/gpt-5.1-codex` | text+image -> text (tools, reasoning) | coding: generate and fix code | 400k | 1.25/10 | - |
| `openai/gpt-5.1-codex-max` | text+image -> text (tools, reasoning) | coding: generate and fix code | 400k | 1.25/10 | - |
| `openai/gpt-5.4:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 1.25/7.5 | batch half price |
| `x-ai/grok-4.20` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 2000k | 1.25/2.5 | - |
| `x-ai/grok-4.20-multi-agent` | text+image+file -> text (reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 2000k | 1.25/2.5 | - |
| `x-ai/grok-4.3` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 1.25/2.5 | - |
| `z-ai/glm-5.1` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 204k | 1.4/4.4 | open weights, downloadable |
| `z-ai/glm-5.4` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 1.4/4.4 | open weights, downloadable |
| `~z-ai/glm-latest` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 1.4/4.4 | moving alias |
| `qwen/qwen4-max` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 1.425/4.275 | - |
| `qwen/qwen3.7-max` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1000k | 1.475/4.425 | - |
| `anthropic/claude-sonnet-4.6:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 1.5/7.5 | batch half price |
| `google/gemini-3.5-flash` | text+image+video+file+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1.5/9 | - |
| `google/gemini-4-hydrogen` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1.5/7.5 | - |
| `google/gemini-4-neon:batch` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1.5/7.5 | batch half price |
| `mistralai/mistral-medium-3-5` | text+image+file -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 262k | 1.5/7.5 | open weights, downloadable |
| `~google/gemini-flash-latest` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1.5/7.5 | moving alias |
| `~google/gemini-hydrogen-latest` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 1.5/7.5 | moving alias |
| `x-ai/grok-4.6:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 500k | 1.6/4.8 | batch half price |
| `x-ai/grok-4.7:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 500k | 1.6/4.8 | batch half price |
| `z-ai/glm-5.3-prime` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1000k | 1.68/5.28 | - |
| `openai/gpt-5.2` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 1.75/14 | - |
| `openai/gpt-5.2-chat` | file+image+text -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 128k | 1.75/14 | - |
| `openai/gpt-5.2-codex` | text+image -> text (tools, reasoning) | coding: generate and fix code | 400k | 1.75/14 | - |
| `openai/gpt-5.3-codex` | text+image+file -> text (tools, reasoning, web search) | coding: generate and fix code | 400k | 1.75/14 | - |
| `sakana/sakana-namazu` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 262k | 1.9/6 | - |
| `anthropic/claude-opus-5.5:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 2/10 | batch half price |
| `anthropic/claude-sonnet-5` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 2/10 | - |
| `anthropic/claude-sonnet-5.5` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 2/10 | - |
| `google/gemini-3.1-pro-preview` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 2/12 | - |
| `google/gemini-3.1-pro-preview-customtools` | text+audio+image+video+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 2/12 | - |
| `google/gemini-4-argon:batch` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 2/10 | batch half price |
| `google/gemini-4-carbon:batch` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 2/10 | batch half price |
| `mistralai/pixtral-large-2502` | text+image -> text | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 128k | 2/6 | - |
| `openai/gpt-4.1` | image+text+file -> text (tools, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1047k | 2/8 | - |
| `openai/gpt-5.6-terra` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2/12 | - |
| `openai/gpt-5.6-terra-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2/12 | - |
| `openai/gpt-6-sol` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2/10 | - |
| `openai/gpt-6-sol-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2/10 | - |
| `openai/gpt-6.1-sol` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2/10 | - |
| `openai/gpt-6.1-sol-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2/10 | - |
| `openai/gpt-6.2-sol` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2/10 | - |
| `openai/gpt-6.2-sol-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2/10 | - |
| `perplexity/sonar-deep-research` | text -> text (reasoning, web search) | research the web with citations | 128k | 2/8 | - |
| `perplexity/sonar-reasoning-pro` | text+image -> text (reasoning, web search) | research the web with citations | 128k | 2/8 | - |
| `qwen/qwen3.8-2.4t-a95b` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 1000k | 2/6 | open weights, downloadable |
| `qwen/qwen3.8-max-0902` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 2/6 | - |
| `sakana/fugu-max` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 2/6 | - |
| `x-ai/grok-4.5` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 500k | 2/6 | - |
| `x-ai/grok-4.6` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 500k | 2/6 | - |
| `x-ai/grok-4.7` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 500k | 2/6 | - |
| `~anthropic/claude-sonnet-latest` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 2/10 | moving alias |
| `~openai/gpt-sol-latest` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2/10 | moving alias |
| `~x-ai/grok-latest` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 500k | 2/6 | moving alias |
| `moonshotai/kimi-k3:batch` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 2.28/11.4 | batch half price, open weights, downloadable |
| `anthropic/claude-opus-4.5:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 200k | 2.5/12.5 | batch half price |
| `anthropic/claude-opus-4.6:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 2.5/12.5 | batch half price |
| `anthropic/claude-opus-4.7:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 2.5/12.5 | batch half price |
| `anthropic/claude-opus-4.8:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 2.5/12.5 | batch half price |
| `anthropic/claude-opus-5:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 2.5/12.5 | batch half price |
| `cohere/command-a` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 256k | 2.5/10 | open weights, downloadable |
| `cohere/command-r-plus-08-2024` | text -> text (tools) | chat, writing, code, analysis: the main model's general work | 128k | 2.5/10 | open weights, downloadable |
| `openai/gpt-4o` | text+image+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 128k | 2.5/10 | - |
| `openai/gpt-4o-2024-08-06` | text+image+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 128k | 2.5/10 | - |
| `openai/gpt-4o-2024-11-20` | text+image+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 128k | 2.5/10 | - |
| `openai/gpt-5.4` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2.5/15 | - |
| `openai/gpt-5.5:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2.5/15 | batch half price |
| `openai/gpt-5.6-sol-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2.5/15 | batch half price |
| `openai/gpt-5.6-sol:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 2.5/15 | batch half price |
| `aion-labs/aion-3.0` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 131k | 3/6 | - |
| `aion-labs/aion-3.5` | text -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work | 262k | 3/6 | - |
| `anthropic/claude-sonnet-4.5` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 3/15 | - |
| `anthropic/claude-sonnet-4.6` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 3/15 | - |
| `fireworks/ember-1` | text+image -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 3/15 | - |
| `google/gemini-4-neon` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 3/15 | - |
| `perplexity/sonar-pro` | text+image -> text (web search) | research the web with citations | 200k | 3/15 | - |
| `perplexity/sonar-pro-search` | text+image -> text (reasoning, web search) | research the web with citations | 200k | 3/15 | - |
| `~google/gemini-neon-latest` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 3/15 | moving alias |
| `anthropic/claude-fable-5.2:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 4/20 | batch half price |
| `anthropic/claude-opus-5.5` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 4/20 | - |
| `google/gemini-4-argon` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 4/20 | - |
| `google/gemini-4-carbon` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 4/20 | - |
| `juice/juice-1` | text+image -> text | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 32k | 4/22 | - |
| `meta/muse-wonder` | text+image+video+file+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 4/20 | - |
| `openai/gpt-6.2-astra-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 4/20 | batch half price |
| `openai/gpt-6.2-astra:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 4/20 | batch half price |
| `openai/gpt-6.3-astra:batch` | file+image+text+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 4/20 | batch half price |
| `qwen/qwen3.8-max-prime` | text+image+video -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 4/12 | - |
| `~anthropic/claude-opus-latest` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 4/20 | moving alias |
| `~google/gemini-carbon-latest` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 4/20 | moving alias |
| `~google/gemini-pro-latest` | audio+file+image+text+video -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1048k | 4/20 | moving alias |
| `xiaomi/mimo-v2.6-pro-ultraspeed` | text+image+video+audio -> text (tools, reasoning) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1048k | 4.35/8.7 | - |
| `anthropic/claude-fable-5.1:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 5/25 | batch half price |
| `anthropic/claude-fable-5:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 5/25 | batch half price |
| `anthropic/claude-opus-4.5` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 200k | 5/25 | - |
| `anthropic/claude-opus-4.6` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 5/25 | - |
| `anthropic/claude-opus-4.7` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 5/25 | - |
| `anthropic/claude-opus-4.8` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 5/25 | - |
| `anthropic/claude-opus-5` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 5/25 | - |
| `openai/gpt-4o-2024-05-13` | text+image+file -> text (tools) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 128k | 5/15 | expires 2027-01-13 |
| `openai/gpt-5.5` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 5/30 | - |
| `openai/gpt-5.6-sol` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 5/30 | - |
| `openai/gpt-5.6-sol-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 5/30 | - |
| `openai/gpt-6-astra-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 5/25 | batch half price |
| `openai/gpt-6-astra:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 5/25 | batch half price |
| `openai/gpt-chat-latest` | text+image+file -> text (tools, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 5/30 | - |
| `sakana/fugu-ultra` | text+image -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 1000k | 5/30 | - |
| `sakana/fugu-ultra-v2` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 5/30 | - |
| `anthropic/claude-opus-4.1:batch` | image+text+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 200k | 7.5/37.5 | batch half price, expires 2026-12-28 |
| `anthropic/claude-fable-5.2` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 8/40 | - |
| `anthropic/claude-mythos-5.2` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 8/40 | - |
| `openai/gpt-6.2-astra` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 8/40 | - |
| `openai/gpt-6.2-astra-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 8/40 | - |
| `openai/gpt-6.3-astra` | file+image+text+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 8/40 | - |
| `~anthropic/claude-fable-latest` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 8/40 | moving alias |
| `~openai/gpt-astra-latest` | file+image+text+audio -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 8/40 | moving alias |
| `anthropic/claude-fable-5` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 10/50 | - |
| `anthropic/claude-fable-5.1` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 10/50 | - |
| `anthropic/claude-mythos-5` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 10/50 | - |
| `anthropic/claude-mythos-5.1` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1000k | 10/50 | - |
| `openai/gpt-6-astra` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 10/50 | - |
| `openai/gpt-6-astra-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 10/50 | - |
| `openai/gpt-5.2-pro:batch` | image+text+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 10.5/84 | batch half price |
| `openai/gpt-5.6-cyber` | text+image -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots) | 400k | 12.5/75 | - |
| `anthropic/claude-opus-4.1` | image+text+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 200k | 15/75 | expires 2027-01-08 |
| `openai/gpt-5.4-pro:batch` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 15/90 | batch half price |
| `openai/gpt-5.5-pro:batch` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 15/90 | batch half price |
| `openai/gpt-5.2-pro` | image+text+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 400k | 21/168 | - |
| `openai/gpt-5.4-pro` | text+image+file -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 30/180 | - |
| `openai/gpt-5.5-pro` | file+image+text -> text (tools, reasoning, web search) | chat, writing, code, analysis: the main model's general work; sees images (photos, screenshots); reads files | 1050k | 30/180 | - |

