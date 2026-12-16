# Chase v0.9.0 — stable release

[Español](version-0.9.0.md) · [English](version-0.9.0.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase v0.9.0 consolidates three work batches into one stable
release, keeping its north star: capable and economical on its own,
no mandatory server or GemBridge, frequent work at 0 tokens, a hard
budget and natural language with no commands to learn. The then preset was a compatible
provider (today OpenRouter is recommended); Google's official free-tier API is only a
compatibility and fallback option.

## What's new

- **Multi-step chaining at 0 tokens**
  ([encadenamiento-multi-paso.en.md](encadenamiento-multi-paso.en.md)):
  the serious problems that used to score 0/25 without a model —
  finance, regression/statistics and dosing/coffee — are now solved
  inside the binary, with no model and no network, numbered steps,
  formulas with numbers substituted and a verification line that
  closes the loop in reverse. Measured result: 25/25 at 0 tokens.
- **Local semantic memory and first folder in 2 minutes**
  ([memoria-semantica-primera-carpeta.en.md](memoria-semantica-primera-carpeta.en.md)):
  "my first folder is ~/Books" indexes recursively with SHA-256
  dedup and "search fertilizer in my folder" answers with citations
  by file and page/chapter/sheet. Hybrid search fuses BM25 with
  local ES/EN semantics (128-dimension int8 vectors, persistent
  sidecar keyed by SHA-256 fingerprints) via RRF: nothing leaves
  the machine and it costs 0 tokens.
- **Real 14-day savings measurement**
  ([medicion-ahorro.en.md](medicion-ahorro.en.md)): the local
  ledger separates provider-measured spend, answered turns and
  estimated avoided cost with its declared baseline. Ask in natural
  language ("14-day savings report"), tap the APK button, or run
  `chase -usage-days 14`. A partial window never poses as 14 days,
  and money only appears with owner-configured prices.
- **Native voice and OCR on Android**
  ([voz-ocr-android.en.md](voz-ocr-android.en.md)): dictation with
  the system recognizer, local text-to-speech and on-device
  Tesseract 5 Spanish OCR, with owner confirmation before any
  action. In this stable release the OCR payload ships inside the
  APK: the release workflow downloads it from the pinned
  coordinates and verifies its SHA-256 before building (see
  `android/vendor/README.md`); it is never downloaded at runtime
  and the photo never leaves the phone by default. Honest limits:
  it reads printed Spanish well in a sharp, upright photo; it does
  poorly with handwriting, blur, glare or tilted receipts, and it
  takes seconds. Offline dictation quality and language depend on
  the phone and manufacturer.

## Install and update

Download your system's package or `Chase.apk` from
[Releases](https://github.com/iglm/chase/releases/tag/v0.9.0), or use
the terminal installer in [instalacion.en.md](instalacion.en.md).
