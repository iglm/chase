# Updates, /goal, planning first, and the prompt improver

[Español](update-goal-plan-prompt.md) · [English](update-goal-plan-prompt.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Four pieces requested by Lucas on 2026-12-15, all without burning
tokens like Hermes: local tools first, model only when needed and
under a hard budget.

## /update and periodic checks

- `/update` or "check for updates": queries the latest GitHub
  release and says whether you are current. 0 model tokens.
- `/update aplicar` ("apply"): downloads your platform installer,
  verifies SHA-256 against `SHA256SUMS.txt`, keeps a `.prev`
  backup, and atomically replaces the binary. No checksum, no
  install; on any failure nothing is left half-done.
- Periodic check: the scheduler (`chase -scheduler`) checks every
  24 hours (`CHASE_UPDATE_INTERVAL_HOURS`) and reports a new
  version, so no client stays on an old version unknowingly. It
  only self-applies when the owner sets `CHASE_AUTO_UPDATE=1`.
  Disable checks with `CHASE_UPDATE_CHECK=off`.
- Android: update by installing the new APK from the release (no
  Google Play dependency); `/update` reports the version.

## /goal

- `/goal <goal>`: saves one persistent goal, already planned, with
  steps, criteria, and questions.
- `/goal`: status and next step. `/goal completar` (complete),
  `/goal pausar`, `/goal reanudar`, "paso 2 hecho" (step 2 done),
  "agrega criterio …" (add criterion). All local, 0 tokens, atomic
  0600 `meta.json` next to the ledger (`CHASE_GOAL_PATH`).

## Planning first

- "planifica: <mission>" returns, before executing: objective,
  type, steps, local tools, token budget (0 when a tool suffices),
  risks, verification, and questions when a key fact is missing.
  Good planning saves hours of work.

## Prompt improver (request autotranslator)

- "mejora este prompt: …" fixes common typos, structures the
  request into Objective/Context/Constraints/Output/Verification
  without inventing data, and asks about ambiguity. 0 tokens.
- When an open request reaches the model, its structured version
  rides in the same call: the owner needs no prompt engineering
  and no extra call is spent.
