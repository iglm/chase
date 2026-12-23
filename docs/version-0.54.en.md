# Chase 0.54 — defensive security: approved plan with scope and hash-chained audit

Author: Lucas Mateo Tabares Franco · MIT License

Patterns harvested from Decepticon (BitterSecurity/Decepticon, Apache-2.0;
fork `iglm/Decepticon` and star by Lucas's order on 2026-12-23) and
inverted to defense. No offensive capability was harvested or is run:
no reconnaissance, no exploitation, no lateral movement, no command and
control. Only the ideas that protect the owner were taken.

- **Approved plan with scope** (its RoE/OPPLAN, inverted): no sensitive
  action should run without an operator-approved plan with goal,
  allowed folders, allowed actions, approver and expiry.
  `Plan.Validar` in `internal/seguridad` rejects unapproved plans,
  expired plans, unapproved actions and any path outside the allowlist.
- **Path allowlist** (its separate sandbox, inverted): paths are
  normalized to absolute, `../` escapes are blocked, and symlinks are
  resolved through the longest existing prefix, so a link inside the
  allowed folder cannot open folders outside it, not even for files
  that do not exist yet.
- **Hash-chained audit** (its findings log, reinforced): each
  `AuditoriaCadena` entry carries the SHA-256 hash of the previous one;
  tampering with an entry breaks the chain and `Verificar()` detects
  it. No secrets in the detail.
- **Read-only, 0-token surface**: `chase seguridad plan <plan.json>
  <action> [path]` says whether the approved plan allows that action on
  that path without running it, and `chase seguridad auditoria
  <auditoria.json>` verifies the chain. Alias `security`.
- What already lived in `internal/seguridad` stays intact: secret
  redaction before text goes to the cloud (`Redactar`), per-class
  allowed capabilities (`CapacidadOK`) and the simple audit.

Honest limit: in this version the plan and chained audit live as a
tested package plus a validation subcommand; wiring `Plan.Validar`
before every agent file/command tool and `AuditoriaCadena.Anotar` after
every action is the next step and is not announced as done.
