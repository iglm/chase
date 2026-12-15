# /context-transfer: anti-semantic-degradation handoff

[Español](context-transfer.md)

When a chat fills up, gets compacted, or work moves to another agent,
context degrades: exact paths are lost, done and pending get mixed
up, and the next agent fills gaps by inventing. Chase fixes this with
a structured **6-point block**, generated in deterministic Go at
**0 tokens** from real state (goal, plan, owner note), ready to paste
into a new chat or a delegated task.

## Usage

- `/context-transfer` — block from the active goal and plan.
- `/context-transfer <literal note>` — the owner's note goes verbatim
  into point 4.
- Also: `transferencia de contexto`.

## The 6 points

1. **Main objective and goals** (active goal or plan objective).
2. **Done and pending tasks**, separated: done only with evidence;
   pending with state and route.
3. **People / agents and their role**.
4. **Decisions taken and why** (includes goal criteria).
5. **Links and files mentioned**, verbatim: repo, `plan_id`, local
   cerebro, version. Nothing is shortened or "fixed".
6. **Exact next step** (next eligible plan step).

## Anti-invention rules

- Whatever is not on record is marked `pendiente / no verificado`
  (pending / unverified); the receiver must not fill it in: verify it
  or ask.
- Possible secrets are masked before rendering (type yes, value
  never); evidence lines `sha256: <hash>  <path>` stay verbatim
  because they are proof, not credentials.
- Output capped at 8,000 runes (chat limit): truncation is declared
  and point 6 always survives intact at the end.
- Path perimeter via `filepath.Clean` + `EvalSymlinks`
  (`transfer.ValidatePath`): no authorized root or an escape via
  `..`/symlink fails closed.
- No server, no GemBridge, no model: 100% local. GemBridge/Gemini may
  *receive* the block inside a delegated task, but Chase does not
  depend on them to generate it.

Implementation: `internal/transfer` (block, redaction, perimeter) wired
in `internal/agent/meta.go`. Tests cover verbatim preservation, marked
pendings, masked secrets, safe truncation, and path perimeter.
