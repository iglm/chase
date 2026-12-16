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

**Real test and limits:** the harness is proven with a fake
non-agentic model that leaks reasoning and tool-calls and ends
up delivering the clean answer after repair
(`TestManagedTinyRepairsNonAgenticLeakage`), with trimmed
context and ceiling respected. Quality with a concrete
0.5B–3B model on user hardware remains a declared field test,
not claimed without measuring.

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
