# Chase 0.50 — Fix: the tool loop no longer spins in silence

[Español](version-0.50.md) · [English](version-0.50.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Lucas reported live (2026-12-22): "chase is not answering, I
write to it and it says nothing". Server evidence showed the
root: in one Telegram turn the model requested the
`estado_chase` tool 19 times with varying arguments over about
51 seconds of silence, summing 90,021 input tokens, because the
anti-loop guard only caught the exact repeated call. Varying
arguments is not progress.

## What changed

- **Progress guard in the tool loop**: the same tool runs at
  most four times per turn for status tools (six otherwise,
  eight for source reading, parallel batches counting whole)
  and three hard errors in a row cut the loop; in both cases Chase demands the final answer
  synthesizing the evidence already gathered and declaring the
  gap, instead of spinning on.
- **Never raw JSON to the user**: budget, deadline, failed-pass,
  repeated invalid JSON and max-steps cuts no longer paste the
  tool call as if it were the answer; a safe reply with the gap
  declared goes out instead.
- **Renewed "typing…" on Telegram**: the action renews every
  four seconds while the turn works and stops on delivery, so a
  tool turn no longer reads as silence or death.
- **Exact-case regression**: a fake model requesting
  `estado_chase` with varying arguments and another piling up
  consecutive errors; both cut within six calls and deliver a
  synthesis with no raw JSON.

## Honest

The public API and Telegram were answering before the fix (API
in 2.7 s with 3,513 input tokens on a greeting); the damage was
the spinning turn. WhatsApp on the server still runs with
`allowlist=0 numeros`, a known fail-closed state and not part
of this fix. ChaseOS reached 0.49 in its own front; this fix
enters ChaseOS on its next pass. Not yet tested on Lucas's real
Reno7: his test is the gate.
