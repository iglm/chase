# Chase 0.22.0 — Big integration: swarm, queue, smart planning, field offline

[Español](version-0.22.0.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Local model fix on Telegram (M-289):** absolute engine/model
  paths; "download it" no longer fails on relative resolution.
- **Visible thoughts (M-290):** 🧠 reasoning block, toggleable
  by saying "hide your reasoning".
- **Local auxiliaries (M-291/M-292):** text, decisions,
  embeddings and rerank run on your machine with Chase's own
  engine; all 11 classes defined and documented.
- **Swarm and subagents (M-296/M-299):** parallel tools,
  role subagents and a swarm that activates by itself when the
  task needs it, announcing the deployment. Budget checked
  before spending; consequential actions ask first.
- **Person-like queue (M-300):** send another task while Chase
  works and it acknowledges your place in line, then runs in
  order; quick local answers don't stop the process.
- **Signed chain (M-301):** `internal/chainlog`, did:key
  identity and optional OpenTimestamps anchoring. No NFT/token.
- **60 new local tools (M-304):** home, field, business, data,
  text, code, time, finance, education, travel, security and
  energy. Deterministic, 0 tokens.
- **Smart queue (M-311):** urgent first, paused resumes,
  whatever unblocks others goes first even if big, then easy
  S→M→L. Say "plan de la cola" (queue plan).
- **Field offline (M-315):** say "prepárame para offline" and
  the local model becomes a reserve without touching your API:
  online your API answers (with its fallback chain, including
  a local 9Router/OmniRoute gateway if configured), offline
  the local model answers. Say no and it won't insist.
