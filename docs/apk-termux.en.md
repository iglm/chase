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
request permission, import the Termux configuration, open
Termux, field mode, rotate token, share audit and **panic mode**
(turns the bridge off instantly).

## Activation (once, almost all automatic)

Since 0.42/0.43 you no longer enable the bridge by hand: the
Termux installer and Chase running in Termux write
`allow-external-apps=true` by themselves (idempotent and
reversible), and the APK requests the command permission on open
when Termux is installed and it has no configuration of its own.
Granting it imports your Termux configuration (any
provider-catalog key, with its fallback, encrypted in the
Keystore and never overwriting the APK's own configuration) and
restarts the binary; every open without its own configuration
and with the permission already granted imports by itself before
starting and declares the result. The **"Importar configuración
de Termux"** button (📱 Termux panel, "Configurar Chase" and the
startup screen) repeats the import whenever you want and says
what it imported or which link was missing, without showing
secrets.

The only parts left in your hands:

1. Install Termux and Termux:API from F-Droid (same source;
   mixing Play Store with F-Droid breaks signatures) and, in
   Termux, `pkg install termux-api` with Chase installed there
   (`/update` updates it; after the first update, close Termux
   completely and reopen it once so the bridge takes).
2. Open the APK and grant the "Run commands in Termux
   environment" permission when it asks (Chase only).
3. Settings → Apps → Termux:API → Permissions: one by one,
   only what you want to use (camera, location, SMS…).
4. ColorOS/Reno7: Settings → Battery → Termux and Chase →
   "Allow background activity" and "Auto-start".
5. In Chase.apk tap **📱 Termux**, then say "termux estado":
   the traffic lights confirm what is alive.

Without Termux the APK still works: the interface opens,
deterministic tools answer at zero tokens and configuration
happens inside, in "Configurar Chase".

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
