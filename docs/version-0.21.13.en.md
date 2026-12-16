# Chase 0.21.13 — OpenRouter scan: real auxiliaries

[Español](version-0.21.13.md)

Author: Lucas Mateo Tabares Franco · MIT License

- Full OpenRouter catalog (`output_modalities=all`, 774 models on
  2026-12-16): decisions, speech, transcription, embeddings,
  rerank, image and video are no longer invisible.
- Classification by published modalities/endpoints; video
  generation separated from video understanding.
- Decision models through `/decisions` with typed answers and
  probability; classify uses that route when a dedicated model
  is configured.
- Ranking: cheap paid stable over free/batch/alias/preview and
  one-trick specialists; declared multilingual support counts.
- `chase setup` suggests the auxiliary pack per class at today's
  price (Enter accepts, "n" skips). Without an API, Chase stays
  local.
- Full scan: [openrouter-auxiliary-models.en.md](openrouter-auxiliary-models.en.md).
