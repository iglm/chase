# Auxiliary models: definition and documentation

[Español](modelos-auxiliares.md)

## Definition

An **auxiliary model** is an AI model specialized in **one single
class of work** —seeing images, hearing audio, speaking,
generating images, classifying, turning text into vectors— that
Chase calls **only when that work appears** and local tools cannot
do it. It does not replace the main model: it helps it with what
the main model cannot do.

Farm example: Chase is the foreman who organizes the day and
talks with you. Auxiliaries are the specialists he calls only
when needed: the one who looks at the photo of the sick leaf
(vision), the one who transcribes the worker's audio
(transcription), the one who reads the report aloud (speech),
the one who orders 200 notes by relevance (rerank). There is
still one foreman; specialists come per task and leave.

## The three layers (in this order, always)

1. **Deterministic local tools** — Chase code on your machine:
   calculator, local BM25/semantic memory, device OCR and voice,
   spreadsheets, charts, rules. They are not models, spend no
   tokens, and **always go first**.
2. **Main model** — the daily (cheap) and strong tiers, from your
   API or the local model Chase downloads and runs with its own
   managed engine. It writes and reasons in text.
3. **Auxiliary models by class** — specialists for what the main
   model cannot do: see, hear, speak, draw, classify, vectorize,
   reorder. They can live on your API or, for the classes the
   managed engine can do, **on your machine**
   ([local auxiliaries](auxiliares-locales.en.md)).

If one layer solves it, the ones below are not called. If an
auxiliary fails or is not configured, Chase degrades to local and
says so; it never invents the result.

## The 11 classes

| Class | In → out | Example | Local first | Local on managed engine? | When unset |
|---|---|---|---|---|---|
| `text` auxiliary text | text → text | draft something separately | tools + memory | ✅ same local model | auto: your daily model |
| `vision` | image/file → text | "what disease does this leaf have?" | local OCR | ❌ local model is text-only; no fake sight | auto only if your daily can see; with a local daily it stays unset |
| `image` | text → image | "generate an image of a shih tzu" | local templates/SVG | ❌ no local engine yet | honestly unset |
| `video` | video → text | summarize a farm video | local media inspector | ❌ text-only local | same as vision |
| `video_generation` | text/image → video | a short promo clip | local script | ❌ not honest on a humble PC | unset |
| `speech` (TTS) | text → audio | "say out loud: hello Lucas" | device voice | device first; own TTS not yet | unset |
| `transcription` (STT) | audio → text | turn an audio into text | device dictation | device first; own STT not yet | unset |
| `embeddings` | text → vectors | search by meaning | BM25 + local semantic memory | ✅ same GGUF with `--embedding` | auto-local with managed engine; otherwise unset |
| `decision` | state → classify/score yes-no | "classify this: …" | rules and deterministic router | ✅ same local model in chat mode | auto: your daily model |
| `rerank` | query + documents → order | order notes by relevance | local BM25 ranking | ✅ BM25 first, decision auxiliary reorders, permutation validated | no own slot: uses decisions |
| `audio_decision` | audio → classify/score | is this audio a complaint or an order? | local rules | ❌ needs an audio model | unset |

**Auto** means: the class inherits your daily model and Chase
declares it as such ("auto: tu modelo diario"), never disguised
as a specialist. Only chat classes your daily can truly do are
inherited.

## Talking to it, no URLs or odd commands

- "auxiliares locales" (local auxiliaries) — what runs on your
  machine with no API, what goes through your API, and what is
  missing, with each class's honest route.
- `/model auxiliares` — every class, what is set ("local en tu
  equipo, sin API" where it applies), and your API's ★
  recommended model with its listed price.
- `/model vision` — lists only your API models that serve that
  class, ordered by Chase's recommendation.
- `/model vision 3` — sets number 3 as the vision auxiliary,
  saved and active without restarting. Same with `imagen`,
  `video`, `voz`, `transcripcion`, `embeddings`, `decisiones`.
  The exact ID also works.
- "modelo local" → "descárgalo" (download it) — Chase recommends
  by your RAM, downloads model and its own engine and uses them
  itself, no Ollama; text, decisions, embeddings and rerank turn
  local with it.

## Environment configuration (optional)

Each class has its own variable and guardrails:

```ini
CHASE_MODEL_VISION=<id>            # likewise TEXT, IMAGE, VIDEO,
CHASE_MODEL_VIDEO_GENERATION=<id>  # SPEECH, TRANSCRIPTION,
CHASE_MODEL_AUDIO_DECISION=<id>    # EMBEDDINGS, DECISION, RERANK
CHASE_MODEL_<CLASS>_BASE=<url>     # another provider for that class only
CHASE_MODEL_<CLASS>_KEY=<key>      # that class's key only
CHASE_MODEL_<CLASS>_ENABLED=1      # 0 turns the class off: degrades to local
CHASE_MODEL_<CLASS>_TIMEOUT_SECONDS=90
CHASE_MODEL_<CLASS>_MAX_INPUT_RUNES=8000
CHASE_MODEL_<CLASS>_MAX_OUTPUT_TOKENS=0  # defaults: 90 s and 8000 runes; output 0 = no own cap
```

`CHASE_MODEL_TRANSCRIPTION` accepts the historical alias
`CHASE_STT_MODEL` (with matching `_BASE`/`_KEY`).

## Rules that protect your money and your keys

- **Local first, always.** The auxiliary only enters when local
  cannot do it, and its spend lands in the ledger like any model
  call (visible in `status`).
- **One key per class, no leaks.** A class's key is only sent to
  the base configured for that same class; the main key never
  travels to another host.
- **No faking.** If the model cannot do the class (a text model
  cannot see), the slot stays unset and Chase says so. A model's
  classification comes from the modalities its own API publishes,
  not from a burned-in list of examples.
- **Recommendation with listed price.** Chase recommends per
  class with the price exactly as your API publishes it; if it
  publishes none, it says "sin precio publicado" (no published
  price), never inventing a number. OpenRouter scan 2026-12-16
  (774 models):
  [openrouter-auxiliary-models.en.md](openrouter-auxiliary-models.en.md).
- **Switchable per class.** `_ENABLED=0` or oversized input
  degrades cleanly to local mode, without calling the model.

See also: [local auxiliaries](auxiliares-locales.en.md) ·
[local model by hardware](modelo-local-segun-hardware.md) ·
[local tools](herramientas-locales.en.md).
