# Recursive harness (Harness² harvest)

Harvest of [google-research/harness2](https://github.com/google-research/harness2)
(Apache-2.0) in native Go, no Python: `internal/arnes`.

## What was harvested

- **Task-level Propose–Probe–Compose recursion**: an editor proposes
  edits, each is probed alone against the base, and the behavioral
  contrast (delta, new errors, criticals) decides what composes,
  without ground truth. Budget `k`, parallel mode (explores wider,
  bounded probes) and sequential mode (refines deeper, carrying the
  composed harness and accumulated evidence).
- **Eight editable components**: system prompt, guardrails, memory,
  tool guidance, subagents, skills, scripts and plugins.
- **Harnessing-level recursion**: persistent lessons in append-only
  NDJSON (0600) with a hash chain, evidence required, secrets redacted,
  guiding future cycles.

## Contrast with the existing Hermes self-improvement

Hermes already provided the redacted registry, proposal with origin
case and test, quarantine, curator and rollback, and the governed
registry (`internal/autonomia/automejora`) the regression gate with
human approval. What was missing was the cycle: nothing proposed,
probed or contrasted, and the governed registry had no caller. The
harness fills that gap and deposits the candidate into that registry,
in quarantine.

## Governance (brakes that stay)

- Composing **does not activate**: the candidate is born quarantined;
  activation requires the regression gate and the owner's word.
- Guardrails, scripts and plugins **never compose on their own**: they
  stay pending the owner.
- House-forbidden edits, critical errors, new errors, sub-threshold
  delta or evidence-free improvement: not composed.
- No lesson without evidence; no secret in lessons or candidates.

## Exact activation

On any channel, as owner: "arnes recursivo" reports the real lesson
state; "ejecuta ciclo de arnes recursivo" runs a deterministic
0-token cycle and leaves the candidate quarantined in `~/.chase/arnes/`
(or `CHASE_ARNES_DIR`). Command: `/arnes [ciclo]`.

## Honest limits

The channel probe is deterministic against house invariants; the
executor is injectable for real task probes (model, tools) without
changing the package. The candidate is never applied to any live
component on its own.
