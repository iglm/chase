# Chase.apk wired to Termux

[Español](apk-termux.md) · [English](apk-termux.en.md)

Chase.apk and Chase in Termux are no longer two islands: the APK
uses Termux:API capabilities (camera, GPS, sensors, SMS with a
brake, calls with a brake, contacts, clipboard, voice,
flashlight, battery, Wi-Fi, fingerprint and the rest of the
catalog) in ordinary words, just like inside Termux: "toma una
foto", "¿dónde estoy?", "termux estado".


> **Proven on a real phone (0.43, 2026-12-21):** the owner installed the 0.43 APK on his OPPO Reno7, the APK imported his Gemini configuration from Termux when he granted the permission and entered with a model; confirmed by him: "it worked". The APK works with and without Termux, and the "Importar configuración de Termux" button declares what it imported or which link was missing.

## How it works (without destroying the app)

Additive, reversible changes on the existing app; nothing was
rewritten. The APK cannot execute binaries from Termux's
sandbox, so it uses Termux's official `RUN_COMMAND` intent:

1. The Go binary embedded in the APK asks its Java layer over
   loopback (127.0.0.1) with a rotating session token.
2. Java validates against a closed allowlist of `termux-*`
   binaries and fires the intent to `RunCommandService`.
3. Termux runs it in its own context and returns stdout, stderr
   and exit code via `PendingIntent`; Chase answers in chat.

SMS and calls keep their brake: the exact text or number is
shown first and only the owner's confirmation executes; retries
after a cut never duplicate (idempotency key). Every attempt is
kept in a local NDJSON audit with rotation (binary, decision,
duration; never texts or secrets), shareable as evidence from
the panel.

In the interface, **En este teléfono → 📱 Termux**: a light
native panel with a doctor board (traffic lights for Termux,
Termux:API, permission, compatible signatures and bridge),
request permission, open Termux, field mode, rotate token,
share audit and **panic mode** (turns the bridge off instantly).

## Activation on the Reno7 (once)

1. Install Termux and Termux:API from F-Droid (same source;
   mixing Play Store with F-Droid breaks signatures).
2. In Termux: `pkg install termux-api` and enable external
   apps: line `allow-external-apps=true` in
   `~/.termux/termux.properties`; restart Termux.
3. Settings → Apps → Chase → Permissions → Additional
   permissions → "Run commands in Termux environment": Chase
   only.
4. Settings → Apps → Termux:API → Permissions: one by one,
   only what you want to use.
5. ColorOS/Reno7: Settings → Battery → Termux and Chase →
   "Allow background activity" and "Auto-start".
6. In Chase.apk tap **📱 Termux**, then say "termux estado":
   the traffic lights confirm what is alive.

Photos and audio collected via the APK land in
`Download/Chase-campo` (shared storage: Termux cannot write
into the APK's private sandbox). Camera and microphone may
require Termux visible on screen. Termux persistent jobs are
scheduled from Chase inside Termux; the APK already has its own
Telegram/cron.

Reversible: remove the RUN_COMMAND permission, set
`allow-external-apps=false`, or turn on panic mode, and the
bridge shuts off without touching the app.

Author: Lucas Mateo Tabares Franco · MIT License
