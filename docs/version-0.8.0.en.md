# Chase v0.8.0 — stable release

[Español](version-0.8.0.md) · [English](version-0.8.0.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase v0.8.0 rebuilds everything into one stable release: embedded
local tools, cited answers and universal platforms, without losing
its north: capable and cheap on its own, no mandatory server or
GemBridge, frequent work at 0 tokens, hard budget and natural
language with no commands to learn. The then preset was a compatible
provider (today OpenRouter is recommended); the
official Google API free tier is only a compatibility and fallback
option.

## What's new

- 17 embedded local Go tools at 0 tokens: calculator, conversions
  with coffee arroba and carga, dates, percentage, interest,
  planting density, fertilizer dose, rule of three, average, text,
  hash, UUID, password, JSON, base64 and URL. Say "tools" and Chase
  lists the catalog.
- Tool-first router: local tool first, then cited web, then model.
  Frequent work burns no tokens.
- Perplexity-style citations by default, with a deterministic gate
  blocking invented or missing citations, and a "sources only:
  <topic>" mode at 0 tokens.
- Hardening: system/user anti-injection fencing, truncation as a
  retryable failure and automatic fallback chain to the next
  cheapest model.
- Platforms without wearing Android down: APK limits are documented
  honestly without imposing them on Linux, Mac, Windows or Termux.
  Universal mobile challenge with future iPhone and no Google Play
  dependency; file size does not matter, token budget does.

## Install and update

Download your system package or `Chase.apk` from
[Releases](https://github.com/iglm/chase/releases/tag/v0.8.0), or use
the terminal installer in [instalacion.en.md](instalacion.en.md).
Verify `SHA256SUMS.txt`. The APK requires Android 8.0+ and is signed
with the project's local key.

## Honest limits

iPhone is designed and documented, not built: it requires a Mac
with Xcode to compile and sign. WhatsApp needs its own number and
route. Voice remains configurable and must be tested against each
owner's real API.
