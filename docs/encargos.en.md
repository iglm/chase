# Big assignments: Chase leaves the task, Gemini executes it

[Español](encargos.md) · [English](encargos.en.md)

Big tasks are not done by burning tokens in chat. Chase **leaves
them as assignments** in the shared GemBridge workspace, Gemini
**claims them under a lease**, executes there and delivers with
evidence; Chase **verifies** mechanically. Producer ≠ verifier,
and the final word belongs to the owner.

## Use from Chase (0 tokens)

```text
big task: audit the whole book and deliver a report with evidence
assignments
tarea ENC-20261215-020500-auditar-el-libro
verify ENC-20261215-020500-auditar-el-libro
```

- `big task:` / `delegate:` (Spanish: `tarea grande:` / `encargo:`)
  creates the assignment and replies with its ID and state.
- `assignments` (Spanish: `encargos`) lists state and lease.
- `tarea <ID>` shows one assignment.
- `verify <ID>` runs the mechanical verification and writes the
  verdict.

With no shared space configured, Chase says so and stays local: it
never pretends it delegated.

## Configuration

```bash
CHASE_SHARED_DIR=/srv/gembridge-fork-ws/encargos
```

The guided installer (`chase setup`, step 4) asks for it. Under
systemd the folder goes in `ReadWritePaths` (already included in
`deploy/`). The folder is the shared space: Gemini already writes
its reports there; assignments live in their subfolder.

## File protocol (no invented tools)

| File | Written by | Rule |
|---|---|---|
| `<ID>.md` | Chase | Immutable assignment: task, how to claim, what to deliver |
| `<ID>.lease.json` | Gemini/worker | **Atomic** claim (`O_EXCL` or hard link, never overwrite): `worker`, `claimed_at`, `heartbeat_at`, `expires_at` (+30 min) |
| `<ID>.resultado.md` | Gemini/worker | Delivery: what was done, verifiable **evidence**, what is missing, risks |
| `<ID>.verificacion.md` | Chase | Mechanical verdict: `verificada` or `rechazada` with the exact problem |

## Lease: nobody steps on anybody

1. Claiming means creating the lease without overwriting. If a
   live lease exists, the task belongs to another worker: hands off.
2. The worker renews `heartbeat_at`/`expires_at` every 10 minutes
   while executing.
3. Expired lease = free task again (`pendiente`), reassignable
   without fighting a dead process.
4. States: `pendiente → reclamada → entregada → verificada |
   rechazada`.

## Chase's mechanical verification

`verify <ID>` checks, with no model and without editing the
delivery:

- `<ID>.resultado.md` exists and is substantial (≥200 bytes);
- it carries a verifiable **evidence** section (paths, commands,
  hashes, links, counts);
- the lease of whoever claimed it is on record.

If something is missing: `rechazada` with the exact problem to fix
and redeliver. If it passes: `verificada`, noting the final word
belongs to the owner. Chase never approves itself and never
approves without evidence.

## Why this way

- The big task's context lives in shared-space files, not in
  Chase's prompt: **0 Chase tokens**.
- Gemini works with its own tools and context; Chase only leaves,
  lists and verifies.
- Everything stays auditable on disk: assignment, lease, result
  and verdict, with dates.

## Live wire through GemBridge (2026-12-15)

Gemini no longer needs anyone to paste the assignment: connected
through GemBridge it uses the Go companion's
`workflow_chase_encargos` — `list` → `claim` (atomic 30-min lease)
→ `heartbeat` → `deliver` with evidence — over this same folder.
Chase verifies on its own when listing assignments (0 tokens).
Without a server/GemBridge, Chase stays 100% local and assignments
simply wait in the folder.

Full contract: [contrato-chase-gembridge.en.md](contrato-chase-gembridge.en.md).
