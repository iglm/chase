# Chase v0.7.0 — stable release

[Español](version-0.7.0.md) · [English](version-0.7.0.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase v0.7.0 brings the first second-opinion hardening round and the
round-two daily-use features into one stable release without losing
its north star: capable and economical on its own, with no mandatory
server or GemBridge, frequent work at 0 tokens, a hard budget, and
natural language with no commands to learn.

## What's new

- Full reminders with snooze, recurrences, and a morning summary,
  built on the safe no-shell scheduler.
- A notes, lists, and tasks vault separate from episodic memory,
  with replacement by entity and explicit deletion.
- Economical voice notes on Telegram and WhatsApp, with limits
  checked before download and one configurable transcription.
- Keyless weather, deduplicated RSS headlines, and the official USD
  exchange rate (TRM), cited with source and time.
- In-binary reading of CSV, XLSX, ODS, DOCX, ODT, and JSON files,
  with a summary card and totals at 0 tokens.
- Atomic state with locks and `schema_version`, per-chat ledger,
  indirect prompt-injection defenses, staged PDF reading with BM25,
  and fallback with backoff and a circuit breaker.
- API and model of your choice with **a compatible provider as the then preset** (today OpenRouter is recommended); Google's
  official free-tier API is only a compatibility and fallback
  option, with no key rotation or quota evasion.
- Universal web browsing and reading built in by default, Telegram
  and WhatsApp channels with allowlist/pairing, safe cron, a guided
  installer, and optional GemBridge with local fallback.
- `chase -version` and the agent status now show the version.

## Install and update

Download your system's package or `Chase.apk` from
[Releases](https://github.com/iglm/chase/releases/tag/v0.7.0), or use
the terminal installer in [instalacion.en.md](instalacion.en.md),
which always fetches the latest stable release. Verify
`SHA256SUMS.txt`. The APK requires Android 8.0+ and is signed with
the project's local key; Play will require the owner's key and a
complete store listing.

## Honest limits

The default voice transcription (`whisper-1` via the configured provider) is
configurable and should be tested against each owner's real API.
Photo vision still asks for intent before spending; it does not
describe images by default. WhatsApp needs its own number and route.
Posting to social networks remains a human decision.
