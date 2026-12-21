# Chase 0.40 — Termux update repaired, phone care, and an updates button in the APK

[Español](version-0.40.md) · [English](version-0.40.en.md)

Born from Lucas's real test on his Reno7 (2026-12-21): he installed
the update in Termux and Chase could not apply it, because the PIE
binary launches through the Android linker and the updater resolved
its executable as `/apex/com.android.runtime/bin/linker64`, trying to
create the `.chase-prev` backup on a read-only filesystem. On top of
that, asking "mejor mi celular" ("make my phone better") got a model
answer inventing a systemd unit on Android.

- **`/update` in Termux repaired at the root**: if the resolved
  executable is the linker or any system path (`/apex`, `/system`,
  `/vendor`, `/product`), the target is Termux's writable path,
  `$PREFIX/bin/chase` (or argv[0]'s when writable). Nothing is ever
  written next to `linker64`. The read-only message on Termux no
  longer suggests systemd or sudo: it gives the exact `cp` to
  `$PREFIX/bin`.
- **"Mejor mi celular" and "hazte cargo del celular"** ("take care of
  my phone") enter the deterministic device-diagnostic route, at zero
  tokens, with the improvement plan and daily-care activation
  ("termux estado" permission traffic lights, offline queue,
  maintenance and update notices), without inventing systemd on
  Android.
- **"⬇ Buscar y aplicar actualizaciones" button in the APK**, in the
  status panel: it checks the latest release, compares with the
  installed version, downloads `Chase.apk`, verifies its SHA-256
  against `SHA256SUMS.txt`, and launches the Android installer for
  the owner to confirm. Nothing installs silently and data is kept.
  On a computer the same button leaves `/update` ready to send.

Honest: Lucas's real Reno7 test is still pending —applying `/update`
in Termux up to 0.40, tapping the button in the APK, and saying
"mejor mi celular"— and the ISO is still untested on real hardware.
