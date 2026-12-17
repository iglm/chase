# Chase 0.23.0 — Evidence loop and blended orders

[Español](version-0.23.0.md) · [English](version-0.23.0.en.md)

The orders of 16 December 2026 blended with judgment: the philosophy rules
over any loose order that contradicts it, premium stays paused until
16 December 2027 and the operating systems are repaired in their sibling
repo in sync with this version.

## New

- Bounded evidence loop: when the model declares "me falta X" (I am missing
  X), Chase searches memory, notes and the web at zero model tokens, fences
  the evidence and makes one bounded second call answering only from it.
  Two rounds maximum.
- Citation verification: any URL outside the evidence is marked unverified.
- Open questions also consult the "recuerda que…" notes vault, with secrets
  filtered before reaching the prompt.
- Graceful degradation: if the whole model chain fails, a plain reply with
  the single safe next step and local tools still at zero tokens.
- Spanish resistance battery separate from regression, bilingual license
  matrix and headline figures with their scope declared.

## Declared pending

Native provider tool-calling and the shared durable channel inbox/outbox
remain redesigns with a plan; the current loop reacts to the honest
"me falta X" declaration without burning tokens every turn.
