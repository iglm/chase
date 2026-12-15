# Plan engine: planning and executing without burning tokens

[Español](motor-de-planes.md)

Chase plans in a short structure, not long prose: everything
structural happens in deterministic Go at **0 tokens**, and the model
only enters steps that declare the `modelo` route (writing or
judgment).

## Fixed 5-field schema (`internal/plan`)

1. **Verifiable objective**: what "done" means, in one sentence.
2. **Atomic steps**: each with action, expected output, dependencies
   and state (`pendiente`, `en_curso`, `hecho`, `bloqueado`).
3. **Local vs. model route**: `local` (Go tool, 0 tokens), `modelo`
   (justifies a call within budget) or `pregunta` (an owner datum is
   missing; nothing is invented).
4. **Stop criterion / fail-closed**: missing datum, a step failing 3
   times (anti-loop) or budget near the ceiling ⇒ stop and ask only
   for the missing decision.
5. **Verification**: how closure is checked; a step is never marked
   done without concrete **evidence** (count, value, path, hash,
   citation).

S/M/L size from steps and budget; upfront budget with a hard ceiling
of 2000 tokens and 0 when a local tool suffices.

## Disciplined execution

- Persistent per-step state in `planes.json` (atomic, 0600,
  `schema_version`, cross-process lock): survives across chats.
- **Batch execution**: consecutive eligible local steps run in one
  pass without narrating intermediates; stops at the first model,
  question or blocked step.
- **Dependencies**: a step never runs before its dependency is done.
- **Anti-loop**: 3 failed attempts block the step asking for the
  datum instead of blindly retrying.
- **Done-check**: the plan only closes with every step done and
  evidenced; otherwise it lists what is missing.
- **Resume summary**: progress, exact next step and blockers in
  compact text at 0 tokens, without re-reading history.

## Natural-language use

- `crea plan: <objective>` or `/plan <objective>` — build and save.
- `estado del plan` — compact resume summary.
- `agrega paso al plan: convierte 2 cargas a kilos` — local step.
- `ejecuta el plan` — deterministic batch at 0 tokens.
- `paso del plan 2 hecho: <evidence>` — mark with evidence.
- `verifica el plan` — closure done-check.
- `planifica: <request>` remains the unsaved preview
  (`internal/planner`); `/goal` remains the single long-term goal.
  The plan engine is step-by-step execution.

## Full architecture (v0.14.0)

Plan and step state machines, cycle-free DAG, data/document/finance/
repo templates, `{{paso-N.output}}` and `{{var.x}}` placeholders,
rule-based verification, hash cache, streaks of up to 12 steps,
budget gate for model steps, secret masking before persistence and
closing audit. Full design:
[arquitectura-planificador-ejecutor-go.en.md](arquitectura-planificador-ejecutor-go.en.md).
