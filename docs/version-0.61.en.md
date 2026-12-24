# Chase 0.61 — One-step OpenRouter auxiliaries (M-437)

Adding the OpenRouter API is enough. Chase discovers the full
catalog (`output_modalities=all`), proposes per class the cheap
option that works, the balanced one and the quality one, and with
`/model auxiliares activar` configures the balanced package for
embeddings, rerank, decision, transcription, voice, image, video
generation, vision, video and audio decision, according to what
the catalog publishes.

- Without an API, with the API down or out of balance, Chase stays
  in local mode and declares the limit. OpenRouter is never a
  mandatory dependency.
- Declared monthly cap: US$5 for auxiliaries
  (`CHASE_AUX_MAX_USD_MES`; per class
  `CHASE_MODEL_<CLASS>_MAX_USD_MES`; explicit 0 = no cap).
- Auditable per-call log at `~/.chase/aux-audit.jsonl` (class,
  model, tokens, reported cost or -1 if the API does not report
  it, latency and result; never text or keys).
- Sensitive data (credentials, health, law) never leaves to an
  auxiliary; the gate blocks only that call and Chase stays in
  local mode.
- Free routes marked temporary: they can be limited or disappear
  and are never the basis of operation.
- Endpoints verified against the real OpenRouter catalog on
  2026-12-24 (810 models): embeddings `/embeddings`, rerank
  `/rerank`, decision `/decisions`, transcription
  `/audio/transcriptions`, voice `/audio/speech`, image `/images`
  on OpenRouter (`/images/generations` on compatible APIs) and
  async video `/videos` declared as a job, not as a link.
- Local comes first and the main model carries the context;
  auxiliaries enter only at closed points.

## Per-class downloadable local models (Lucas's extension)

The same classes can run on the person's machine when the
hardware allows, without depending on OpenRouter or spending
balance. Nothing comes preloaded: each model downloads only with
confirmation, from Hugging Face, resumable, with verified
commercial license, exact size and SHA-256 checked before use.
Optional external engines (llama.cpp, whisper.cpp, Piper, ONNX),
never CGO inside the Go binary.

- Embeddings: Nomic Embed Text v1.5 Q4_K_M (84 MB, Apache-2.0,
  1 GB+ RAM) with llama.cpp; index versioned by model and
  dimension.
- Transcription: Whisper small q5_1 (190 MB, MIT, 1 GB+ RAM) with
  whisper.cpp; ideal for sensitive audio or poor connection.
- Rerank: MS MARCO MiniLM L6 v2 ONNX quint8 (23 MB, Apache-2.0,
  1 GB+ RAM); local BM25 first and relative order, no fixed
  threshold.
- Voice: Piper es_ES davefx medium (63 MB, 1 GB+ RAM); verify the
  voice license before redistributing it.
- Decision and text: Chase's local model with its own engine
  (2 GB+ RAM), only as a tool and never before the main model.
- Image and video generation: not ready locally for humble
  machines; optional API with cost confirmation, declared as such.

Per class the person chooses downloaded local, OpenRouter with
their API, or off (`CHASE_AUX_<CLASS>_MODO=local|openrouter|apagado`).
Local goes first when it serves.

## Harvest of Gemini's second opinion (verified)

Incorporated: double spending lock (local cap plus a warning if
the OpenRouter key has no limit of its own, via `GET /api/v1/key`),
`provider: {data_collection: "deny", zdr: true}` by default, a
hard `#privado`/`privado/` rule plus a secret detector instead of
promising magical health/law detection, an anti-sentinel filter
(price -1 and prompt 0 with per-request charge are never "free"),
rerank by relative order without threshold, versioned embeddings
index, log without raw content, temporary `:free` routes, no
blind retries on expensive or async endpoints, and decision and
video configured but off by default until they prove value in a
measurable batch. Discarded: freezing decision and video entirely
(Lucas's order is that adding the API suffices for the classes
per real support; they keep a switch) and just-in-time-only
activation without a package (the one-step package Lucas asked
for stays, with the unproven parts off).
