# Deterministic planning and execution engine in Go (`internal/plan`)

[Español](arquitectura-planificador-ejecutor-go.md)

Chase plans in a fixed 5-field structure and executes deterministic
streaks at **0 tokens**: orchestration, state, dependencies,
verification and local steps live in Go stdlib inside the binary; the
model only enters steps declared `modelo`, inside budget, with the
minimum sufficient context (objective + dependency outputs + step).

- Plan states: draft, active, paused, blocked, completed, cancelled.
  Step states: pending, ready, running, done, blocked, skipped,
  obsolete (stored in Spanish, like the rest of Chase).
- DAG validation rejects cycles and missing dependencies; eligible
  steps prefer local route, then weight; critical path is computed.
- Deterministic templates: data/CSV, document review, finance,
  repo/code. Placeholders `{{paso-N.output}}` and `{{var.x}}` resolve
  from stored outputs; unresolved ones are declared, never invented.
- Execution streaks run at most 12 local steps per turn, verify each
  output (`non_empty`, `has_numbers`, `contains_keys`,
  `citations_valid`), cache identical inputs by hash, stop surgically
  on missing data, budget or confirmation, and resume with
  `el dato es clave=valor` without repeating finished steps.
- Persistence is atomic (temp + rename), 0600, schema-versioned and
  file-locked; secrets are masked before anything is stored.
- Natural language: `crea plan:`, `planifica y ejecuta:`,
  `sigue el plan`, `pausa/cancela/reanuda el plan`, `salta paso N`,
  `estado del plan`, `verifica el plan`, `plan doctor`.
