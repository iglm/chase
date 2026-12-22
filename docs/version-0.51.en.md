# Chase 0.51 — Fix: the chosen model governs every channel

[Español](version-0.51.md) · [English](version-0.51.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Lucas reported live (2026-12-22 12:59): he typed
"gpt-6.3-astra" on Telegram, Chase answered "Done: daily model
= gpt-6.3-astra (7API), saved in chase.env and active right
away, no restart" and /model showed it as daily and strong, yet
the next answer closed with "Your primary API/model failed
(glm-5.3-flash: … context deadline exceeded) and I answered
automatically with the fallback deepseek-v4-flash-0731". One
model was announced and the engine called another.

## Root, proven on the server

Each channel (Telegram, API, WhatsApp, scheduler) is a process
with its own in-memory model client. The choice was saved to
`./chase.env`, relative to each service's working directory:
`/opt/chase/chase.env` on Telegram and `/chase.env` on the API,
two different files. And startup loads the systemd environment
(`/etc/chase/chase.env`, with
`CHASE_MODEL_CHEAP=glm-5.3-flash`), which the file never
overrides because loading does not replace an already-set
variable. The 12:32 choice landed in Telegram's file, the 0.50
deploy restarted the services at 12:42 and the engine fell back
to the environment model, while the file still said
gpt-6.3-astra. Live reproduction before fixing: through the
API, /model actual showed glm-5.3-flash with the file holding
gpt-6.3-astra; choosing by bare number worked in that process
and restarting the service brought glm-5.3-flash back.

## What changed

- **Shared choice state**: daily, strong and per-class
  auxiliaries live in `modelo-actual.json` (`CHASE_MODEL_STATE`
  when the owner sets it, otherwise next to the ledger),
  written atomically with a cross-process lock and per-field
  merge, so switching the daily model in one channel does not
  erase the strong model set in another.
- **Declared automatic reload**: every channel reads that state
  before each turn and at startup. A switch made in one channel
  governs the next call in all of them, with no restart, and
  survives restarts because the owner's choice outranks the
  startup environment. A choice saved for another base is
  ignored and declared, never applied blindly to another API;
  switching provider updates the choice to the new provider's
  models.
- **Effective, not just saved**: /model and /status show the
  model the engine will call and its source (saved choice with
  path and date, or startup configuration).
- **Honest fallback notice**: it names the real chosen primary,
  even when it was cooling down and a fallback answered with no
  failure that turn; Chase never answers with another model in
  silence.
- **Exact-case regression**: choice by exact name in one
  channel, verification of which model receives the next call
  in another channel and after restart, with /model and /status
  showing the effective model and its source.

Model names and prices listed by the configured API are the
reseller's labels exactly as its catalog publishes them; Chase
does not claim the real identity behind each label.

## Honest limits

- Server WhatsApp still runs `allowlist=0 numeros`: a known
  fail-closed state, not part of this fix.
- ChaseOS reached 0.49; this fix enters on its next pass.
- Not yet tested on the real Reno7: Lucas installs 0.51 over
  the top and tests; on Termux, `/update` once.
