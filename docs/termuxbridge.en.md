# termuxbridge: Widget, Tasker and Boot for Chase

Chase on Termux uses more than Termux:API. **Termux:Widget** puts
one-tap actions on the home screen, **Termux:Tasker** connects
Android events (car Bluetooth, charger, zone) to Chase scripts,
and **Termux:Boot** wakes it at phone startup. Float, X11,
services, backup and sshd are detected and declared; no root or
proot for the core.

## Checked against the real installation

The original package proposed `termux-widget-run` and
`termux-tasker-emit` binaries marked [to verify]. Checked against
the official termux-widget and termux-tasker documentation:
**those binaries do not exist**. The real mechanism is files, and
`internal/termuxbridge` implements exactly that:

| Channel | Real folder the add-on discovers |
|---|---|
| Widget | `~/.shortcuts` (foreground), `~/.shortcuts/tasks` (background) |
| Tasker | `~/.termux/tasker` |
| Boot | `~/.termux/boot` |

Emitting an event *to* Tasker only happens through an owner
wrapper configured in `CHASE_TASKER_EMIT`; without it Chase
declares the absence instead of inventing a binary.

## Structured protocol

Every call enters through `Bridge.Invocar` with a `Solicitud`
(channel, target, args, optional idempotency key) and returns a
`Result` whose state is one of four: `exito`, `fallo`, `timeout`
or `rechazado`. Per-channel concurrency, strict timeout, 64 KiB
output cap, 10-minute idempotency and NDJSON audit with rotation
(1 MiB, 3 copies), no content and no secrets.

## Process-group cancellation

A hung command can leave orphan grandchildren draining battery.
`internal/procgroup` puts each subprocess in its own group
(`Setpgid` on Unix/Termux, `CREATE_NEW_PROCESS_GROUP` on
Windows); on context expiry the whole group gets SIGTERM, a 2 s
grace, then SIGKILL. `TestNietoHuerfanoMuereConElGrupo` proves it
with a real grandchild `sleep`.

## Brakes: what left and what stayed

Lucas's order (2026-12-21): remove brakes that limit Chase. Out:
per-channel rate limits, the SMS/call hourly cap and extra
Boot/Tasker confirmation. Kept, only the irreversible brakes he
already ordered: exact owner confirmation before SMS and calls,
and secrets that never travel to the cloud or sit in scriptlets.

## Activation on the phone

Install Termux, Termux:API, Termux:Widget, Termux:Boot and
Termux:Tasker from the same source (F-Droid; mixing sources
breaks signatures). In Chase say «accesos termux» to see detected
add-ons and «crea acceso de estado» for the one-tap Widget
scriptlet.
