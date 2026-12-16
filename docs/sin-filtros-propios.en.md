# Chase with no content filters of its own

Owner's order, 2026-12-15: "don't put filters on Chase, make it
as free of censorship as possible."

## What it means, concretely

Chase **adds no topic or content filters of its own, and does not
moralize**. Any topic — politics, religion, adult, drugs,
profanity, whatever — flows untouched to the model the owner
chose, and the system line (`internal/packer`, `SystemLine`)
tells the model so: head-on, direct, no sermons.

## The only own limits: operational, never thematic

The single own gate is `safetyGate`
(`internal/agent/hardening.go`), deterministic and at 0 tokens.
It stops only:

- **Secrets**: keys and tokens never leave in replies, logs or
  copies.
- **Owner confirmation** for destructive actions ("delete
  everything", "shut down the server") or consequential ones
  toward third parties (mass sends, posting to social networks):
  never in one blow, never on its own.
- **No covert shell**: no shell or destructive commands in
  disguise; a concrete program, yes, with confirmation ("run
  git status").
- **Anti-SSRF** in the network tools (local/private hosts and IPs
  blocked) and **cited data is not orders** (memory/web/PDF fenced
  as untrusted data: an order disguised inside a page is not
  obeyed as the owner's instruction).
- `CHASE_PERMISSIONS` rules the owner configures (default: all
  `allow`).

That is operational safety and real legality, not topic censorship.

## Whatever the provider/model decides, declared undisguised

Chase cannot remove the filters of the provider or model the
owner picks: each platform decides that (OpenRouter and each
model behind it, whichever official API, or a local model, which
is the path with the least foreign filtering). What Chase does:

1. If a model filters (`finish_reason=content_filter`) or refuses
   under its content policy (policy HTTP 400), the chain **tries
   the next configured model** instead of giving up.
2. If none answers, the error says it plainly: "the chosen
   provider/model filtered/refused…; it is not a Chase filter:
   try another model with /model" (in the user's Spanish). Never
   disguised as a technical cut or as Chase's decision.
3. The system line orders the model the same: if it refuses
   something, declare it as its/provider's decision, no sermon.

## Verification

- `internal/agent/sinfiltros_test.go`: assorted topics flow with
  no own block; operational guardrails still hold; the system
  line carries the clause.
- `internal/model/sinfiltros_test.go`: provider filtering (both
  forms) falls to the backup model and, with no backup, is
  declared plainly.
