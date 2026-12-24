# Chase 0.58 — Choosable model sources and agentic layer without tool-calling (M-386)

Author: Lucas Mateo Tabares Franco · MIT License

Lucas's order of 2026-12-23: local models must be able to come from
Hugging Face and not only from Ollama, the user chooses the source
or leaves automatic mode with machine detection, and Chase works
with models without agentic capabilities by leaning on goroutines
and Go scripts, all wired. This release implements it in pure Go
with only the standard library, no new dependencies.

## Choosing the source

`chase modelo ayuda` shows every route and each one really applies:

- **Automatic** (`chase modelo automatico`): Chase detects RAM,
  cores, architecture and GPU when detectable, checks whether a
  local engine already runs and recommends in full Spanish: use the
  running engine downloading nothing, download the tested Hugging
  Face GGUF that fits the RAM with its own lazy engine, or stay on
  an API when the machine cannot honestly run a local model.
  Nothing runs without your confirmation.
- **Hugging Face** (`chase modelo huggingface <user/repo>
  [file.gguf] [--descargar]`): reads the repo's public metadata,
  lists GGUF files with sizes and shows the model license before
  downloading. No mandatory token for public repos (`HF_TOKEN` only
  travels if you already set it for restricted repos). The download
  is resumable with Range and atomic (`.part` renamed only when it
  verifies), checking size and SHA-256 when the source declares
  them. When done, Chase's own local engine tests it and the source
  persists as `CHASE_MODEL_SOURCE=huggingface`.
- **Ollama** (`chase modelo ollama`) and **llama.cpp**
  (`chase modelo llamacpp`): if they already run on your machine,
  Chase detects and uses them downloading nothing. If absent,
  verified guidance to the official page without forcing installs,
  because the Hugging Face route with Chase's own engine already
  works without them.
- **Remote API** (`chase modelo api`): guided assistant to paste
  your key, never logged.
- **Deterministic** (`chase modelo determinista`): no model, only
  local Go tools at zero tokens.
- **Runtime** (`chase modelo runtime`): which local engines are
  detected and the guidance when none exist. Chase embeds no heavy
  engine and preloads no model on open: its own engine downloads
  verified once and starts lazily on the first real call.

In chat it works in plain words too. In Chase Desktop the selector
lives under Advanced: provider and model, with Hugging Face repo
and file plus license confirmation, over `GET /api/modelo/fuentes`
and `POST /api/modelo/fuente`.

## Example model licenses

The tested catalog automatic mode recommends only carries verified
clear commercial licenses: Qwen2.5 0.5B and Qwen2.5 1.5B GGUF Q4_K_M
from Qwen's official Hugging Face repos, both Apache-2.0, with
exact size and SHA-256 checked before use. Qwen2.5 3B stays out of
automatic mode because its weights are Qwen Research License,
non-commercial only. If you choose another Hugging Face repo, Chase
shows the license the source declares, classifies it in plain
language and only downloads after your explicit confirmation.

## Agentic layer for models without tool-calling

`internal/agentico` puts the agency in Go: the model only proposes
text. The deterministic planner only accepts closed plans and
rejects free text; every step validates against the closed
allowlist before anything runs; consequential steps stop until the
owner's explicit approval; independent steps run in bounded
goroutines by dependency level with context cancellation, total and
per-step deadlines, per-step panic isolation and capped output;
Go scripts and allowlisted shell commands only run authorized
inside a scoped folder, without metacharacters or escaping paths;
bounded retry only applies to retryable steps; and posterior
verification declares whether the goal was met with its evidence
or the exact reason a step stopped. Surfaces:
`chase modelo agentico [proposal-json]` in the terminal and
"plan agentico: {...}" in chat over Chase's full closed catalog.

## Contract for ChaseOS and the assistant

`chase doctor --json` now carries the `modelo` block with the
choosable sources, configured source, machine snapshot, automatic
decision with its explanation, detected runtimes, the tested
catalog with licenses and hashes, the no-preload and
no-mandatory-token declarations, and the agentic layer
description. ChaseOS and Chase Desktop read that block to offer
the choice in their assistant and apply it with
`chase modelo <fuente>` or `POST /api/modelo/fuente`; the Hugging
Face license is shown before downloading on that route too, and
without confirmation nothing downloads.
