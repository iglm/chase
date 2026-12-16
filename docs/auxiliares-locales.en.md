# Local auxiliaries

Owner order, 2026-12-16: "local auxiliaries." When Chase runs on
its downloaded local model and its own managed engine (no Ollama,
no API), the auxiliary classes that engine can truly do run **on
your machine**, not on an API:

| Class | Local today | How |
|---|---|---|
| Auxiliary text | ✅ | Same local model, managed engine |
| Decisions (classify/score) | ✅ | Same local model in chat mode |
| Embeddings | ✅ | Same GGUF, engine started with `--embedding` (`/v1/embeddings`) |
| Rerank | ✅ | Local BM25 ranking first; the decision auxiliary reorders and Chase validates the permutation before trusting it |
| Vision / video | ❌ honest | The tested local catalog is text-only: Chase does not fake sight. OCR and local tools first; real vision = a vision model on your API or a local one you point at (`CHASE_MODEL_VISION` + `_BASE`) |
| Speech (TTS) | Device first | On the phone, the device voice; own local TTS not yet, API optional |
| Transcription (STT) | Device first | Device dictation; own local transcription not yet, API optional |
| Image / video generation | ❌ honest | No local engine yet; promising it on a humble PC would not be honest, API optional |
| Audio decision | ❌ honest | Needs an audio model, API optional |

In chat, in any channel:

- "auxiliares locales" (local auxiliaries) — your machine's live
  table: what runs local, what goes through your API, and what is
  missing, with the honest route.
- "modelo local" → "descárgalo" (download it) — if you do not have
  the model yet, Chase recommends by your RAM, downloads it and
  uses it itself; local auxiliaries turn on with it, nothing else
  to configure.
- `/model auxiliares` — the slots by class, marked "local en tu
  equipo, sin API" (local on your machine, no API) where it
  applies, plus your API options with prices.

Rules that do not change: deterministic local tools first, always;
the auxiliary only enters when local cannot do it; a key only ever
travels to the base configured for its own class; and no class is
declared local if the engine cannot do it.
