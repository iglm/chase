# Parallel tools, subagents and Swarm

[Español](swarm-subagentes.md) · [English](swarm-subagentes.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase no longer resolves one thing per turn. When work splits
into independent pieces, it runs them **at the same time**:
several local tools in parallel, subagents with a role each, and
Swarm-style batches. All in natural language, no commands.

## How to ask

| Request | What happens |
|---|---|
| `en paralelo: cuánto es 2+2; convierte 5 kg a libras; sha256 de hola` | Local tools run at once, 0 tokens |
| `subagentes: revisa el costo; busca el riesgo; propón la salida` | Each subtask goes to a Chase clone with one of the 6 roles |
| `swarm: tarea 1; tarea 2; tarea 3` | Same thing, meant for batches |
| `¿qué es swarm?` | Short explanation, 0 tokens |

Subtasks are separated by `;` or one per line; numbering (`1.`,
`-`, `•`) is understood and stripped.

## The 6 roles

Each subagent carries one role, in rotation: **research** (facts
and sources), **strategy** (options and recommendation),
**execution** (direct result), **opposition** (flaws and risks,
no complacency), **optimization** (simplest and cheapest) and
**quality control** (figures and completeness). The swarm looks
at the problem from several sides instead of repeating itself.

## House rules

- **Local tools first**: a subtask a local tool can solve runs in
  parallel at 0 tokens and never calls the model. Chase does use
  AI, extremely efficiently.
- **Always bounded**: at most 12 subtasks per batch, 4 workers
  at once (`CHASE_SWARM_WORKERS`, cap 8), at most 3 model
  subagents per swarm and 2 simultaneous model calls, with a
  per-subtask time limit. Dependent-sounding subtasks run serially. A humble machine is never flooded.
- **A subagent never spawns its own swarm**: depth 1, so spend
  cannot explode uncontrolled.
- **Consequential actions never run in the swarm**: delete, send,
  pay, publish and the like come back for your one-by-one
  confirmation, exactly like a normal turn.
- **Shared budget**: model spend for the whole swarm lands in the
  same daily ledger; the daily ceiling rules the entire swarm,
  not each subagent.
- **Failures declared**: a failed subtask is reported in place
  and the rest carry on; synthesis is deterministic (0 tokens),
  with ok/fail counts and swarm time versus one-by-one time.
- **Stable order**: results arrive in the order requested, not
  finish order.

## Inside

The engine is `internal/swarm`: jobs with a role, semaphore-
bounded workers, per-job timeout via context, failure and panic
isolation, preserved order and quorum voting (the same bacterial
quorum-sensing idea as `internal/microbe`: several agreeing is a
decision, one alone is noise). Chat wiring lives in
`internal/agent/swarm_answer.go` and uses agent clones
(`CloneForParallelChat`) with their own per-turn state and
mutex-guarded shared stores.

## Automatic, without asking (M-299)

No prefix needed: if your message carries several parts (list, lines, `;`, several asks joined by "and"/"also", or an avalanche), Chase decomposes it, **announces the deployment** and runs in parallel; dependent parts run in series. A deep task fans out to role subagents over the same topic. Avalanches queue in waves of 12 until nothing is left pending. A simple question or a single tool is never hijacked. The real ceiling is the daily budget, checked up front; consequential actions still come back for one-by-one confirmation.
