# Hybrid field mode offline with Termux

Chase keeps working in the field with no internet, and uses the
cloud when there is signal without losing the thread.
Local-first decision: deterministic at 0 tokens, local model
with no signal, cloud when signal returns. If the cloud fails,
it falls back to the local field model with session context and
local library fragments instead of degrading threadless.

Say "modo campo híbrido" for traffic lights, "nota de campo: …"
and "gps de campo: lat,lon" to queue captures idempotently, and
"destino sync: <folder>" so the queue delivers itself on
reconnect without duplicating. The Termux core is
self-sufficient without the APK: ui_bridge and the local panel
are off by default. Approvals live in the local queue (source of
truth), consumed atomically once, anti-replay by target+digest;
a Termux notification never approves alone. CLI:
`chase approvals list|approve|reject|inspect <id>|prune`.
Shareinbox accepts data extensions only, never executes what it
receives, and quarantines credential-looking text with NDJSON
audit by hash only. Reno7 guide: Termux + Termux:API from
F-Droid, download the local model once with signal, permissions
one by one, unrestricted battery for Termux. Honest limit: your
real no-signal Reno7 test is still pending.

Boot script at `~/.termux/boot/chase.sh`: wake-lock, doctor,
lockfile against duplicate instances, `chase daemon` in
background. Without wake-lock Android may kill it; doctor says so.

## Local panel `chase webui` (whole system)

`chase webui [127.0.0.1:8080]` serves the light visual door on
computer, server and Termux: traffic lights/doctor, persisted
profile selector (`profile_override` in the cerebro; `auto`
removes it), filtered usage and 8 MiB-bounded diff-audit, all
reusing campohibrido without duplicating the full desktop.
Loopback only, foreign Host rejected. No profile blocks
providers: routing stays generic over the full live catalog.
Termux:Widget shortcut at
`scripts/termux-shortcuts/abrir-chase.sh` (copy to
`~/.shortcuts/`, `chmod +x`).

Views with real depth: `/chat` (full agent), `/diff`, `/approvals`, `/maintenance` and `/start`; launchers at `scripts/termux-shortcuts/abrir-chase.sh` and `scripts/chase-panel.desktop`. Not three buttons: every card opens real work.
