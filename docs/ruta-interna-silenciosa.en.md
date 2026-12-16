# Silent internal routing: less friction, same Chase

[Español](ruta-interna-silenciosa.md)

Author: Lucas Mateo Tabares Franco · MIT License

Since version 0.21.5, whether Chase solved something with a local
tool, its memory, a web search or a model call is **internal
reasoning**, not part of the reply. The user gets the result
directly, without narrations such as "0 tokens", "local tool" or
"I passed only the relevant lines to the model". Chase does use
AI, extremely efficiently; what changes is that it stops
announcing it every turn.

## What stays visible

- **`/update` (0.21.7):** confirms briefly; the improvements
  report only appears if you ask ("informe de mejoras", "qué cambió").
- **On request:** `/status`, "what model are you?", budget, usage
  report, help, tools and connectors keep full model, token and
  spend detail.
- **Gates and blockers:** confirmations before destructive or
  consequential actions, exhausted budget, provider refusals or
  failures, and missing model configuration are still declared.
- **Sources:** citations and links backing an answer are never
  trimmed; only routing narration is removed.
- **Internal measurement:** the token ledger still records every
  turn and call; savings are measured the same, just not announced
  in every reply.

## How it is built, without breaking the scheme

A deterministic filter in the single reply funnel
(`internal/agent/seamless.go`) strips routing narration unless the
mechanism is explicitly asked about, and the system instruction
asks the model for the same silence. Routes, budget, memory,
channels and permissions do not change.
