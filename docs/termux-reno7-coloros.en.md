# Chase on Termux on an OPPO Reno7 (ColorOS): install, startup and safe cleanup

[Español](termux-reno7-coloros.md) · [English](termux-reno7-coloros.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

## Install (idempotent, arm64, SHA-256 verified)

1. Install Termux from F-Droid (not the outdated Play Store build).
2. In Termux, one command:

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh | sh
chase setup
```

The installer only accepts arm64, installs just the missing
dependencies (`curl`, `tar`, `coreutils`), resolves the latest
release once and verifies the SHA-256 of
`chase-termux-android-arm64.tar.gz` against that same release's
`SHA256SUMS.txt`: no valid checksum, no install, and any failure
leaves the previous Chase untouched. It is **idempotent**:
running it again on the same version does not re-download or
touch the binary (a tag+SHA-256 marker lives in
`~/.local/share/chase/.termux-instalado`), and offline it keeps
the installed Chase. Force a reinstall with
`CHASE_TERMUX_FORCE=1` before the command.

## Startup with wake-lock and phone limits

```bash
chase-arranque            # chat, alive with the screen off
chase-arranque -scheduler # scheduled jobs
chase-arranque -telegram  # Telegram bot, if you configured one
```

`chase-arranque` (left by the installer) takes
`termux-wake-lock`, exports phone limits —
`CHASE_WASM_PERFIL=celular` (Wasm plasmids: 4 MiB memory, 2 s
per call, 1 MiB input, 64 KiB output, vs 16 MiB/5 s/16 MiB on
desktop), `GOMEMLIMIT=384MiB` and `GOGC=50`, respecting values
you already set — and releases the wake-lock on exit, Ctrl-C
included. Inside Termux the phone Wasm profile turns itself on
even for plain `chase`; fine-tune within caps via
`CHASE_WASM_MEMORIA_PAGINAS`, `CHASE_WASM_TIMEOUT_MS`,
`CHASE_WASM_ENTRADA_BYTES` and `CHASE_WASM_SALIDA_BYTES`.

Start on power-on (optional): install Termux:Boot from F-Droid,
open it once and reinstall with `CHASE_TERMUX_BOOT=1` before the
command above; `~/.termux/boot/chase.sh` then launches the
scheduler with wake-lock (edit it to `-telegram` if your Chase
is a bot).

## ColorOS: stop it killing Termux

Exact names vary by ColorOS version:

1. Long-press the Termux icon → **App info** → **Battery usage**
   → allow background activity / no restriction.
2. **Settings → Apps → Auto-start** → enable Termux.
3. Exclude Termux from battery saver if ColorOS offers it.
4. In recents, lock Termux with the **padlock** and never
   swipe it away with "clear all": that kills it wake-lock or not.

Honest note: even so, ColorOS may kill Termux in the
background. Guaranteed 24/7 presence is still a powered-on
machine at home (PC, Raspberry, server); the Reno7 is a great
pocket Chase, not a server promise.

## Reno7 diagnosis and safe cleanup (step by step)

In Chase chat just say it naturally — "mi Reno7 está lento",
"limpieza segura para mi reno 7 paso a paso", "se me llena el
almacenamiento del Reno7", "Chase se muere en Termux, ColorOS
lo mata" — and Chase delivers this same guide at 0 tokens.
Chase never deletes anything on your phone by itself: it guides
and you confirm each deletion.

**Diagnose first (delete nothing):**

1. Settings → Storage: free space and biggest category. Healthy
   target: 10–15 % free.
2. Settings → Battery: top app in 24 h; an app you barely use
   on top is the suspect.
3. Heating up without gaming or charging? ColorOS version under
   Settings → About device.

**Safe cleanup, in order:**

1. Verified backup first (open a photo from cloud or PC) before
   deleting local copies.
2. Photos and Files trash; Downloads and duplicate `.apk`
   installers, checked one by one.
3. WhatsApp → Settings → Storage and data → Manage storage:
   big videos in the heaviest chats, never whole chats unchecked.
4. Uninstall unused apps; for big apps you keep, "Clear cache".
   **Cache yes, "Clear data" no** (logs you out, may lose local
   files).
5. No "cleaner" or RAM-booster apps, and don't hand-delete
   `Android/data` folders.
6. Restart, update ColorOS and apps, measure again.

**Battery and heat:** auto brightness, short screen timeout; an
app draining unused gets updated, restricted or removed; hot
while charging means case off and never charge under a pillow.
Swollen battery, odd smell or shutdowns while charged: stop
charging it and go to a repair shop.
