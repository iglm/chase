# Chase 0.22.9 — Full audit and repair

[Español](version-0.22.9.md) · [English](version-0.22.9.en.md)

Line-by-line audit in six fronts (core, security, models/cost, memory,
channels, releases) with critical and high repairable findings fixed,
without changing the philosophy: token efficiency, local first, humble
hardware, autonomy with brakes.

## Fixed

- Session context built from the tail: recent turns are no longer lost.
- Honest per-call prompt: it no longer promises tools that call lacks.
- Model plan steps actually run, bounded and with accountable spend.
- Desktop token plus loopback origin check; confirmation bound to the exact
  order with expiry; local `chase.env` allowlist; MCP read-only by exact
  verbs; paths and URLs validated before use.
- Long text with declared estimated cost, bounded output per call and budget
  reservation; the owner's eat-it-whole order is respected.
- `openrouter/auto` sorted by price; provider-reported cost recorded in the
  ledger; a corrupt ledger stops spend instead of assuming zero.
- Secrets kept out of every fragment sent to the model; brain refreshed by
  modification time; backup without credentials, with manifest and
  verification before claiming success.
- WhatsApp webhook fail-closed without a secret, token only to Meta hosts,
  chunked replies; Telegram saves progress per message; Android no longer
  deadlocks between stdout and stderr.
- Releases build the requested tag, run tests before publishing and never
  sign the APK with an ephemeral key.

## Declared pending

The full model tool loop (observe, act, verify, correct within the turn)
and the shared durable channel inbox/outbox are redesigns with a plan in
the audit report, not patches.
