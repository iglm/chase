# Offline mode and models: tiny without fear, frontier without fear

[Español](OFFLINE_AND_MODELS.md) · [English](OFFLINE_AND_MODELS.en.md)

Author: Lucas Mateo Tabares Franco · MIT license

Modular guide. Full detail and recipe:
[modelos-pequenos-offline-frontera.en.md](modelos-pequenos-offline-frontera.en.md) ·
per-category auxiliaries:
[modelos-auxiliares.en.md](modelos-auxiliares.en.md) ·
providers: [proveedores.en.md](proveedores.en.md).

## The idea: Chase is the agent, the model only writes

Because Chase spends very few tokens, two advantages open up:

1. **Tiny local models, real offline.** A model with no agentic
   skills and no native *tool-calling* can drive Chase because
   the agentic logic —routing, tool execution, memory,
   planning, verification and error recovery— is deterministic
   Go code, not a talent demanded from the model.
2. **Frontier models without fear.** They are called rarely,
   with evidence already gathered by local tools and minimal
   context; quality is paid for by token scarcity.

## `tiny` profile: managing a non-agentic model

Implemented in `internal/model/managed.go` and wired into chat,
web, PDF and long text:

- Local tools first, always, at 0 tokens.
- Micro-task contract: "Chase is the agent, you only write the
  short final answer: no visible reasoning, no JSON, no
  tool-calls, no pretending you searched or executed".
- **Small window managed, not suffered** (`internal/model/context.go`):
  declare the real window with `CHASE_MODEL_CONTEXT_TOKENS`
  (e.g. `2048`); undeclared, the `tiny` profile assumes 2048
  instead of overflowing silently. Chase reserves the answer
  first (max 1/4 of the window), keeps the question verbatim,
  pages evidence by relevance at 0 tokens —deduplicated, in
  original order— and declares inside the prompt how many
  lines were paged out; the full evidence stays in local
  memory/graph and is re-paged on the next micro-task. If the
  provider rejects for context length, Chase halves the
  budget and retries (twice) instead of failing the turn.
  Long-text chunking adapts to the same window. The window
  limits **one call**, never Chase's memory or total work:
  state, tools, planning and verification live in Go, not in
  the model's context.
- Local cleanup of reasoning blocks and tool-call leakage,
  validation and **one** short repair if the model leaks
  format. Every attempt lands in the ledger.
- Automatic detection with a local runtime (Ollama, LM Studio,
  llama.cpp, LocalAI, vLLM, Jan, GPT4All) or a small loopback
  model; force it with `CHASE_MODEL_PROFILE=tiny`.

## Offline recipe (no key, no internet, no server)

```bash
# chase.env
CHASE_PROVIDER=ollama
CHASE_MODEL_CHEAP=qwen2.5:0.5b
# CHASE_MODEL_PROFILE=tiny   # optional: auto-detected
```

On Android, `127.0.0.1` is the phone, not the PC: the local
runtime must run on the same device as Chase.

**Honest minimum requirements:** the Chase binary is light and
deterministic work needs no model; the real requirement comes
from the local model you pick (a quantized 0.5B–3B runs on
modest hardware). Chase removes the agentic work from the
model, it does not invent knowledge for it: a small model
writes worse and knows less, and that is declared.

**Real test:** besides the harness with a fake non-agentic model
(`TestManagedTinyRepairsNonAgenticLeakage`), on 2026-12-15 six
real models from 360M to 3B were downloaded and tested with a
2048 context on the home server: full table with RAM, disk,
tokens and per-machine recommendation in
[modelos-pequenos-offline-frontera.en.md](modelos-pequenos-offline-frontera.en.md).
Summary: 2 GB → Qwen2.5-0.5B (4/5), 4 GB → Qwen2.5-1.5B (4/5),
8 GB → Qwen2.5-3B (5/5).
## Small models actually tested (2026-12-15): which one for your RAM

Do not guess: these 6 models were downloaded and tested on the
home server (4 vCPU, 15 GB RAM, no GPU, with parallel load from
other services) with llama.cpp `b13358`, `llama-server -c 2048`
and Chase with `CHASE_MODEL_CONTEXT_TOKENS=2048` —a truly small
context, no native tool-calling—. Same 5-task Spanish battery
for all: (1) deterministic calculation at 0 tokens, (2) write a
message with pre-computed figures without inventing, (3) 3-bullet
summary, (4) exact evidence (amount and date), (5) question over
121 notes with the datum hidden at line 74.

| Model (GGUF) | Disk | Peak model RAM* | Recommended total RAM | Result | Verdict |
|---|---|---|---|---|---|
| SmolLM2-360M-Instruct Q8_0 | 386 MB | 570 MB | 2 GB | 3/5 | Lightest; weak Spanish, truncates when writing |
| **Qwen2.5-0.5B-Instruct Q4_K_M** | 491 MB | 646 MB | **2 GB** | **4/5** | **Recommended minimum**: fast (15.8 s battery) |
| Llama 3.2 1B Instruct Q4_K_M | 808 MB | 1,508 MB | 4 GB | 1/5 | Not recommended in Spanish: altered a figure (2,590,000 → 259,000) |
| SmolLM2-1.7B-Instruct Q4_K_M | 1,056 MB | 2,824 MB | 6 GB | 3/5 | Too much RAM for what it delivers |
| **Qwen2.5-1.5B-Instruct Q4_K_M** | 1,117 MB | 1,888 MB | **4 GB** | **4/5** | **Recommended balance** |
| **Qwen2.5-3B-Instruct Q4_K_M** | 2,105 MB | 3,596 MB | **8 GB** | **5/5** | **Best quality** if your machine allows |

\* Peak RSS of the `llama-server` process with 2048 context,
measured in the test. Chase itself adds ~36 MB
([requerimientos-ram-cpu.en.md](requerimientos-ram-cpu.en.md));
the rest of the recommended RAM is OS and headroom. Licenses:
Qwen2.5 and SmolLM2, Apache-2.0; Llama 3.2, Meta community
license. Times are with the server under parallel load: on an
idle machine they will be lower, but no unmeasured speed is
claimed.

**Real battery tokens** (Chase ledger, reported by llama.cpp):
the deterministic task cost **0 tokens on all 6 models**;
writing/summary/evidence cost ~870–1,170 input tokens per call
(Chase system already shrunk for 2048 context) and 7–400 output
depending on the model. 5-task totals: Qwen2.5-0.5B 3,756+163,
Qwen2.5-1.5B 3,756+198, Qwen2.5-3B 3,748+152 tokens.

**The defect the test caught and the refinement applied:** task 5
failed on all 6 models in the first run (1,827–4,239 input
tokens): Chase chunked the 121 notes into 5 calls and the small
model truncated, losing the middle datum. Now, for a question
over long notes, Chase first extracts the relevant lines **at 0
tokens** (term overlap with the question) and makes **one single
micro-call** with only those lines; if the model fails, it
delivers the exact lines without inventing. Re-run: **5 of 6
models delivered the exact datum** (the 360M via the exact
extractive path after the model truncated; Llama 3.2 1B still
failed), with 1,035–1,339 input tokens. Small context stopped
being the limit: memory and search live in Chase (Go), the model
only writes the final answer.

Recipe with the recommended model for your RAM (4 GB example):

```bash
llama-server -m qwen2.5-1.5b-instruct-q4_k_m.gguf \
  --host 127.0.0.1 --port 8080 -c 2048
# chase.env
CHASE_PROVIDER=llamacpp
CHASE_MODEL_CHEAP=qwen2.5-1.5b-instruct
CHASE_MODEL_CONTEXT_TOKENS=2048
```

With 2 GB use `qwen2.5-0.5b-instruct-q4_k_m.gguf`; with 8 GB,
`qwen2.5-3b-instruct-q4_k_m.gguf`. Download the official Qwen
GGUFs from Hugging Face (`Qwen/Qwen2.5-0.5B-Instruct-GGUF`,
`Qwen/Qwen2.5-1.5B-Instruct-GGUF`, `Qwen/Qwen2.5-3B-Instruct-GGUF`).


## `frontier` profile

On the strong tier: the same scarce evidence gathered by local
tools, a cited-evidence contract and a hard token ceiling.
Force it with `CHASE_MODEL_PROFILE=frontier`; `normal` turns
the special profile off.

## Per-category auxiliaries

Vision, image, video, speech, transcription, embeddings,
rerank and decisions are configured per category with
`/model <class>`, reading your API's live catalog with listed
prices —no burned-in lists, no cron—. Local tools first: the
auxiliary only steps in when local tools are not enough.
Detail: [modelos-auxiliares.en.md](modelos-auxiliares.en.md).

## Recommended providers

OpenRouter first, official platform APIs, or a local model.
Chase does not recommend gray platforms; an existing compatible
configuration keeps working without appearing as a
recommendation. `/model` lists the models your API shows live
and `/status` shows balance and tokens per model.
