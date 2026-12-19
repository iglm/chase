# Chase expert on every platform

[Español](plataformas-experto.md) · [English](plataformas-experto.en.md) ·
[Termux expert](termux-experto.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase is not an expert only on Termux: it is an expert on
**the platform it lives on** — Windows, macOS, Linux, Android
(app and Termux), ChaseOS on USB, Raspberry Pi and servers,
and iPhone as a PWA. On each one the promise is the same: the
machine **feels like new** and Chase stays alive without
getting in the way, under the same discipline: layer-zero
safety, read-only audit first, before/after measurement, and
every change reversible and confirmed.

## The doctor: `chase plataforma`

Since **version 0.01** of the new series, one command audits the platform Chase
is running on, changing nothing:

```bash
chase plataforma    # on Android/Termux, alias: chase termux
```

It reports, ordered by impact and risk, with the reversal for
each recommendation: system and architecture, Chase version
and update channel, free space, memory and memory pressure,
battery and power (where applicable), network and DNS,
permissions and the location of the binary and the `PATH`,
autostart and background killers, backup, and the state of
configuration and cerebro. Whatever it cannot check on that
platform it declares unchecked; it does not assume it. On a
On a Chase older than the new series the command does not exist: update
with `/update` or reinstall, then run it again.

Your first success on any platform is the same: install, run
`chase plataforma`, read the audit, and only then
`chase setup`. On Termux the installer runs that read-only
audit automatically if the command exists; full guide in
[termux-experto.en.md](termux-experto.en.md).

## Layer zero, the same everywhere

1. **Read-only audit before any change.**
2. **Verified backup** (open a file from the backup) before
   deleting or moving local copies.
3. **Verified download:** SHA-256 against the same release's
   `SHA256SUMS.txt`. Without a valid checksum nothing installs,
   and a SmartScreen or Gatekeeper warning is resolved by
   verifying the checksum and the origin, never by disabling
   the antivirus or system protection.
4. **Least privilege:** Chase runs as your user, without admin
   or `sudo` for daily use; if a step asks for elevation, the
   audit says why and what it touches.
5. **Reversible and confirmed:** every adjustment declares its
   inverse before being applied; destructive or consequential
   steps ask for your explicit confirmation. No third-party
   "optimizers", registry cleaners, or RAM boosters.
6. **Hardware stop:** swollen battery, heat without use, a
   disk with errors, or random shutdowns are a repair shop,
   not software. Declare it and stop.

## Before/after measurement

The "feels like new" promise is checked the same on a PC as
on a phone: baseline first, same indicators 24–48 hours
later, under similar use. Minimum indicators per platform:
free space (guide target 10–15% free), opening time of your
most-used app or task (stopwatch, 3 times, keep the middle
one), free memory under your typical load, battery drain at
idle and with the screen on where applicable, and whether
Chase answers after an hour without touching the machine. If
a number gets worse, that change is reverted and noted.

## Expert per platform

### Windows 10/11

- Install via PowerShell or the Releases zip; `chase` on your
  user's `PATH` and a Desktop shortcut. If PowerShell was
  already open, close it and open a new one.
- SmartScreen: "More info" → "Run anyway" **only** after
  verifying the SHA-256 and that it came from the official
  release. Never disable Defender to install.
- Staying alive: sleep and hibernation turn Chase off too; for
  continuous presence, "never sleep" while plugged in or a
  dedicated machine. Autostart is a scheduled task under your
  user, declared and reversible, not hidden services.
- Typical slowness: nearly full disk, a loaded startup,
  half-applied Windows Update, and a duplicated third-party
  antivirus. Measure, disable from startup what you do not use
  (reversible from Task Manager), and measure again. No
  registry cleaners.

### macOS (Intel and Apple Silicon)

- Terminal installer or the tarball for your architecture;
  Gatekeeper is resolved with right-click → Open only after
  verifying checksum and origin. Do not disable Gatekeeper or
  SIP.
- Staying alive: `caffeinate` or Settings → Battery/Energy so
  it does not sleep while plugged in if you want presence;
  start-at-login is a visible, reversible login item.
- Typical slowness: full disk, forgotten login items, Spotlight
  indexing after an update, and Intel apps running under
  Rosetta. Measure with Activity Monitor before touching
  anything.

### Linux (PC, server, Raspberry Pi)

- Static binary: the same Chase runs on Debian, Ubuntu,
  Fedora, Arch, Alpine and derivatives, on amd64, arm64,
  armv7, armv6, 386, riscv64, ppc64le and s390x; `.deb`
  packages where they apply. Installs to `~/.local/bin` with a
  desktop shortcut when there is a desktop.
- Staying alive: a systemd user service (`systemctl --user`)
  with `loginctl enable-linger` on servers and Raspberry Pi,
  declared and reversible; on laptops, check lid-close sleep
  before blaming Chase.
- Typical slowness: full disk (logs and package caches), no
  memory headroom with swap on a slow disk, and startup
  services nobody uses anymore. Measure with `df`, `free`, and
  `systemd-analyze blame` before disabling anything, and note
  each disabled service with its inverse.
- On Raspberry Pi and ARM boards: a healthy SD card and an
  adequate power supply beat any tweak; a worn-out SD card is
  declared, not "optimized".

### Android: app and Termux

- Two paths, one Chase: the **Android app** when published in
  Releases, or native **Termux** arm64 with no root and no
  proot, Android 11 to 15, Samsung, Xiaomi, Motorola, OPPO,
  Realme, Vivo and Pixel.
- The enemy is each brand's background killer: unrestricted
  battery for Termux/Chase, autostart allowed, and a lock in
  Recents. Per-brand table, measurement, and reversal in
  [termux-experto.en.md](termux-experto.en.md); the app in
  [android.en.md](android.en.md).
- Debloat only optional, reversible, and behind a backup and
  inventory gate: [debloat-seguro.en.md](debloat-seguro.en.md).

### ChaseOS and USB

- **Portable USB:** Chase travels on the stick and runs on the
  host PC (Windows, Linux, macOS) without installing; the host
  must stay on, and there is no autorun on plug-in, by design
  of all three systems. Treat the USB as a key: it carries
  your credentials. Guide: [usb-portable.en.md](usb-portable.en.md).
- **ChaseOS (mini system on USB):** boots an x86_64 PC from
  the USB into a minimal system with Chase on console. Honest
  status: validated in a virtual machine; booting on real
  hardware is declared pending until tested on each machine,
  and the audit says so instead of assuming it. Guide:
  [usb-mini-sistema-operativo.en.md](usb-mini-sistema-operativo.en.md).

### iPhone (PWA)

- No store: Safari → Share → Add to Home Screen. It is a
  window onto the Chase running on your PC, server, or Android
  phone; if that machine sleeps, the PWA does not answer, and
  that is declared rather than disguised. Guide:
  [pwa-iphone.en.md](pwa-iphone.en.md).

## Update and revert, everywhere

- Update: `/update` inside the chat, with verified SHA-256 and
  a backup of the previous version; no checksum, no install.
- Revert on Termux: `sh scripts/termux.sh revertir` goes back
  to `~/.local/share/chase/chase.anterior`, keeping
  configuration and cerebro. On other platforms, reversal is
  reinstalling the previous release's package after verifying
  its checksum, or restoring the binary `/update` backed up;
  the audit says which applies on your machine.
- Uninstalling keeps configuration and cerebro unless you
  explicitly ask for complete deletion.

## Testing honesty

Each platform declares its testing status in the audit: tested
on real hardware, tested in a virtual machine, or not tested
yet. In particular, the Termux expert package is **not tested
on a real OPPO Reno7**, and ChaseOS is validated in a virtual
machine with real hardware pending. What is untested is marked
as such; it is never announced as fact.

Per-platform installation: [instalacion.en.md](instalacion.en.md) ·
Termux expert: [termux-experto.en.md](termux-experto.en.md)
