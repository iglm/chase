# Chase 0.46 — Independent verifier

[Español](version-0.46.md) · [English](version-0.46.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

The design and Go prototype Lucas brought on 2026-12-22 are now
integrated into Chase as `internal/verificador`, checked against
the live tree: the existing figures-and-citations verifier
(`internal/verifier`) and the durable uncertain-effects registry
from 0.44 are not redone; what is new is the independent verifier
with a case contract and a gate before saying “done”.

Chase produces, another process verifies as an adversary and
no delivery put through the gate ships as finished unless it passes deterministic criteria
with evidence. Producer different from verifier or the verdict is
`fail`; the local deterministic zero-token layer rules and an
adversarial model can block or ask for human review, never approve
alone; a claim without evidence and an external effect without a
receipt block; a secret in the text blocks without showing the
value. Verdicts `pass`, `fail` and `needs_human`, with at most two
automatic correction rounds and the third in the person's hands.

Activation: `chase verificar ejemplo` prints the case template,
`chase verificar <caso.json>` verifies and saves the hashed report
next to the case (exit 0 `pass`, 1 `fail`, 3 `needs_human`),
`/verificar [caso.json]` on any channel and
`herramienta_verificador` for the model. Full detail in
[verificador-independiente.en.md](verificador-independiente.en.md).

Honest: PDF page counting is approximate by markers, the
adversarial model layer is an interface off by default (not wired
to a provider) and ChaseOS remains at 0.39.
