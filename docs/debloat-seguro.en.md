# Safe ADB debloat

[Español](debloat-seguro.md)

Package `internal/debloat`: remove Android bloat without root and
without risking a bricked phone.

## Rules

- **Nothing is ever uninstalled.** Only `pm disable-user --user 0`
  and its inverse `pm enable`: reversible, app data kept.
- **Green/red catalog.** Green: vendor filler and optional
  preinstalled apps (Bixby, Xiaomi ads, preinstalled music/video…).
  Red: system, telephony, launcher, keyboard, permissions, Google
  services, plus by pattern every `com.android.providers.*`,
  `*.systemui`, `*.launcher`, keyboard and permission-controller
  family. Anything not in the catalog is unknown and blocked like
  red. Re-enabling does allow red packages: returning to normal is
  the recovery path.
- **Hashed plan.** The plan (serial, action, steps, starting
  inventory) carries a SHA-256; it runs only if the person types
  `CONFIRMO <first 12 of the hash>`. An edited plan no longer matches
  its hash, and even with a recomputed hash every step is
  reclassified before touching the device.
- **Backup and inventory gate.** Before running: a fresh (≤24 h)
  inventory of the same device, intact against its stored hash, and
  a verified backup (≤7 days, with SHA-256) covering photos,
  contacts, documents and chats. Each blocker is explained in plain
  language. With the gate closed, ADB is never called at all.
- **Mid-run failure:** execution stops at the first error, reports
  what was applied, and `Revertir` re-enables exactly that, in
  reverse order. `pm` output must declare the new state; exit 0
  without that line does not count as done.

## Battery: tests before debloat

`DiagnosticarBateria` analyzes readings (from `dumpsys battery` via
`ParsearDumpsysBattery`, or noted by hand) and detects:

- **Overnight test:** idle drain with screen off. Healthy is
  0.3–1 %/h; over 2 %/h is high. `ProtocoloPruebaNoche` gives the
  no-instrument steps and `EvaluarNoche` judges the pair of readings.
- **Level jumps:** a ≥5 % drop or ≥3 % rise within ≤20 min while not
  charging → miscalibrated gauge or damaged cell.
- **Screen-on drain:** over 20 %/h is high (typical 8–15 %/h).
- **Health and swelling:** health other than `good`, temperature
  ≥45 °C (high) or ≥55 °C (critical), and a swollen battery declared
  by whoever holds the device. A critical report **blocks the
  gate**: with a damaged battery you don't experiment; technician
  first, debloat later.

## Go usage

```go
runner := debloat.ADBRunner{}
inv, _ := debloat.CapturarInventario(ctx, runner, serial, time.Now())
plan, _ := debloat.ConstruirPlan(serial, debloat.Desactivar, pedidos, inv, time.Now())
fmt.Print(plan.Resumen()) // show it and ask for the exact confirmation
res, err := debloat.Ejecutar(ctx, runner, plan, confirmacionEscrita, compuerta)
```

Tests: `go test ./internal/debloat/` (catalog, plan, hash, gate,
execution with a fake runner, rollback, battery and parsing).
