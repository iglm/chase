# Chase on Termux at full power: the whole phone

[Español](termux-api-maximo.md) · [English](termux-api-maximo.en.md) ·
[Termux expert](termux-experto.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

## What changed

The Termux:API package existed with 7 declared commands and no
caller: declared capacity, not wired. Now the full catalog is
wired in ordinary words, as a model tool (`herramienta_termux`)
and with a `/termux` command, all in Go at 0 tokens, no shell:
every capability is one binary from a closed allowlist with
validated arguments.

## Activation on your phone (once)

1. Install **Termux** and **Termux:API** from **F-Droid** (same
   source for both; mixing Play Store with F-Droid breaks signing).
2. In Termux: `pkg install termux-api`, with Chase installed there
   (`/update` updates it).
3. Settings > Apps > **Termux:API** > Permissions: grant **one by
   one** only what you want — Camera, Microphone, Location, SMS,
   Phone, Contacts, Notifications, Call log. Without a permission,
   that capability is declared missing and the rest keep working.
4. On ColorOS/Reno7 also allow background activity and autostart
   for Termux so Chase stays alive with the screen off.
5. Open Chase in Termux and say "termux estado": it confirms what
   is live and what is missing.

## In ordinary words

"take a photo" («toma una foto»), "record 30 seconds of audio",
"where am I?", torch on/off, sensor reads, last SMS, contacts,
call log, speak aloud («di: …»), native notification, clipboard
read/write, battery, Wi-Fi, persistent scheduled work that
survives reboot, wake-lock, and the offline field queue. SMS and
calls carry a brake: Chase shows exactly what would happen and
only the exact confirmation phrase sends or calls, owner only.

## Offline field work

Photos and audio enter the idempotent outbox (same hash = same
record): when signal returns they are delivered exactly once,
never duplicated, originals never overwritten.

## Honest limits

- Camera and microphone need Termux in the foreground (Android).
- Outside Android, Chase declares the capability lives on your
  phone and gives this guide; it never fakes execution.
- SMS and calls never go out without your exact confirmation.
- **The basics are proven on a real Reno7, the rest is not**:
  the owner ran "termux estado" on his OPPO Reno7 (2026-12-21)
  with 47 of 47 capabilities present, and the APK imported his
  Termux configuration and entered with a model (0.43: "it
  worked"). What remains untested on that phone is use with
  permissions granted one by one —photo, GPS, torch, audio— and
  the hybrid field mode without signal.
