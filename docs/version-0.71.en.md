# Chase 0.71 — release notes

Date: 2026-12-26. Live repair requested by Lucas (mission M-627): Chase downloaded Granite 3.1 8B but showed no progress, repeated the offer on "como vam", did not download the local auxiliaries and contradicted itself in status.

## Highlights

- **Local + paid API hybrid:** installing the local model no longer wipes your API. Daily work runs on the local model at 0 cost and private; the paid API stays as strong tier (only when asked) and first fallback if local fails, with spend measured in the ledger. Persisted with `CHASE_HYBRID=local-api`; `/status` declares the mode.
- **Own local auxiliaries:** the auxiliary pack (~360 MB) downloads with the main model: Nomic Embed Text v1.5 embeddings (84 MB), Whisper small transcription (190 MB), Piper es_ES davefx speech (63 MB) and MS MARCO MiniLM rerank (23 MB), in `auxiliares/`. Embeddings starts on its own llama.cpp engine; transcription, speech and rerank are downloaded for their local engines (whisper.cpp, Piper, ONNX). New command: "descarga los auxiliares locales". Env lines no longer point text/decision/embeddings at the main model disguised as an auxiliary.
- **Download with real progress:** "como vam", "como va", "cuanto falta" and variants answer the real state (percent, MB, speed, ETA and freshness) without going through the model. Atomic state, fallback from real partial-file bytes, a second "descárgalo" does not start another download, one-minute progress heartbeat and its own 6-hour deadline for multi-GB downloads. Deterministic "ok" with a pending offer.
- **Honest status:** `/status` shows hybrid mode, the disk-measured auxiliary pack and probes the local engine on the client's live base, without contradicting itself.

## Honest limits

- Local transcription, speech and rerank need their external engines (whisper.cpp, Piper, ONNX Runtime); models are downloaded and declared, the engine is not faked.
- Local vision and image/video generation are still not promised on humble PCs: optional API.
- Ed25519 release signing still has no owner key; releases ship unsigned, declared.
- Physical tests on HP, phone, Windows, macOS and USB remain the owner's; CI/QEMU do not replace real hardware.
