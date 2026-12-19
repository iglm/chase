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

## Owner decision ratified on 2026-12-18: do not revert without his word

On 2026-12-18 the owner, Lucas Mateo Tabares Franco, ratified this
policy after testing it on his own phone and ordered it protected so
no other artificial intelligence reverts it silently, and declared
publicly in the README in all 10 languages: **Chase does not limit
legal adult content between adults**. Since Chase 0.06 that
declaration is also tested behavior, not just intent: the
deterministic legal-adult route (`internal/agent/adulto_legal.go`)
resolves before the model, keeps the query exactly as the person
wrote it and, if a model refuses legal adult content, retries with
uncensored models from the live catalog and ultimately through the
deterministic route; a model's refusal is never the final answer. The
hard limits remain intact: minors, non-consensual content and
anything illegal are always refused.

Repository protection: `.github/CODEOWNERS` makes the owner the
required reviewer of this policy's sensitive paths, of the README
declaration and of the CI workflows, and the `main` branch carries
GitHub protection against deletion and force pushes, with code-owner
review and CI checks required to merge third-party changes. No agent,
human or artificial, must revert this policy, weaken the legal-adult
route or remove the README declaration without the owner's express
word recorded in the change.

## Additional verification (0.06)

- `internal/agent/adulto_legal_test.go`: the adult query is kept with
  no added terms, adult sexual health is answered without refusal,
  and illegal content involving minors is not treated as a legal
  adult topic.
- `internal/model/uncensored_test.go`: the retry with uncensored
  models from the live catalog.
