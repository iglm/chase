# Chase expert on Termux: make your Android feel like new

[Español](termux-experto.md) · [English](termux-experto.en.md) ·
[Expert on every platform](plataformas-experto.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

## The promise, in plain words

**Make your phone feel like new**: apps open without thinking,
the battery lasts until night, and Chase stays alive with the
screen off. It is not magic and it is not promised blind: we
measure first, touch only what is safe, measure again under the
same rules, and compare. If the measurement does not improve,
we say so and revert whatever did not help. No program fixes a
damaged battery or physically exhausted storage: that is a
repair shop, and this guide declares it instead of hiding it.

Scope: **Android 11 to 15**, **arm64** phones, **Samsung,
Xiaomi, Motorola, OPPO, Realme, Vivo and Pixel**. Exact menu
names vary by brand and version; the guide gives the path per
brand, and when a menu does not appear under that name, search
Settings for the keyword shown.

> **Testing honesty:** Chase in Termux and the APK are proven
> on the owner's real OPPO Reno7 (2026-12-21: "termux estado"
> with 47 of 47 capabilities and the APK importing his
> configuration, "it worked"), but this diagnosis and safe
> cleanup package is **not tested end to end on that phone**
> nor on every model of every brand. It is built on
> the existing Termux installer, the house safety rules, and
> each maker's public documentation. What your phone reports in
> the audit overrides what this guide assumes. ColorOS/Reno7
> specific guide: [termux-reno7-coloros.en.md](termux-reno7-coloros.en.md).

## Layer zero: safety before speed

Layer zero comes first and is not negotiable. Without layer
zero there is no cleanup, no tuning, no debloat:

1. **Read-only audit first.** The first step changes nothing:
   it looks and reports. See "Your first success" below.
2. **Verified backup.** Before deleting any local copy, open a
   photo and a document from the backup (cloud or PC). A backup
   that was never opened is not a backup.
3. **No root, no proot.** Chase runs natively on Termux as an
   arm64 binary; it needs no root, no proot, and no Android
   protection switched off. If a guide asks for root, Play
   Protect off, or an APK from an unknown source to "speed
   up", that guide is not this one.
4. **Verified download.** The installer checks the package
   SHA-256 against the same release's `SHA256SUMS.txt`; without
   a valid checksum it installs nothing and the previous Chase
   stays intact.
5. **Every change reversible and confirmed.** Cache yes, data
   no. Disable yes (with its inverse), blind uninstall no. You
   confirm every step that deletes or disables; Chase guides,
   it does not delete your phone on its own.
6. **Stop immediately** if the battery is swollen, smells odd,
   heats up without use or charging, or the phone shuts down
   with charge left: stop charging it and go to a repair shop.
   With a damaged battery, no experiments.

## Your first success: install and audit, touching nothing

1. Install Termux from F-Droid (the Play Store build is
   outdated) and, inside Termux, one command:

   ```bash
   curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh | sh
   ```

2. When it finishes, the installer looks for the platform
   doctor and, **if it exists in your binary, runs your first
   success: a read-only audit** that changes nothing:

   ```bash
   chase plataforma    # alias: chase termux
   ```

   The command exists since **version 0.01** of the new series. On an older
   Chase the installer says so in plain words, does not fail,
   and leaves the step noted for when you update. To skip the
   automatic audit: put `CHASE_TERMUX_SIN_AUDITORIA=1` before
   the install command.

3. Only then: `chase setup` once, then `chase` or
   `chase-arranque` (wake-lock and phone limits to stay alive
   with the screen off).

The audit reports, touching nothing: Android and Chase
versions, architecture, free space, memory, battery and its
drain, which apps spend in the background, whether Termux has
unrestricted battery permission, network/DNS, and what it
recommends first, ordered by impact and risk. Every
recommendation says whether it is reversible and how to revert
it.

## Measure before and after (the promise is checked)

Record the baseline **before** changing anything, in normal
use, and repeat **24–48 hours later** under similar
conditions. Without this table, "feels like new" is worth
nothing:

| What to measure | How | Healthy guide target |
|---|---|---|
| Free space | Settings → Storage | 10–15% free or more |
| Opening your most-used app | Stopwatch, 3 times, keep the middle one | Lower than baseline |
| Idle drain | Battery % over one night unplugged, screen off | 0.3–1%/h; over 2%/h is high |
| Screen-on drain | % over 1 h of typical use | Typical 8–15%/h; over 20%/h is high |
| Heat | Does it heat up without gaming or charging? | No |
| Chase alive | Does it answer after 1 h of screen off? | Yes, with `chase-arranque` |

If a number gets worse after a change, that change is reverted
and noted. Measurement outranks opinion, including this
guide's.

## The expert work, in order

### 1. Storage: the most common brake

In order, confirming each deletion: Photos and Files trash;
Downloads and duplicate `.apk` installers reviewed one by one;
large WhatsApp videos (Settings → Storage and data → Manage
storage) without deleting whole chats unreviewed; unused apps
out; on large apps you do use, **"Clear cache"**. Never "Clear
data" without knowing it signs you out and may lose local
files, and never delete `Android/data` folders by hand. No
"cleaner" apps or RAM boosters: they spend battery, inject
ads, and Android already manages its memory.

### 2. Battery: hunt whoever spends without use

Settings → Battery: if an app you barely open leads the last
24 h, it is the suspect. Update it, restrict its background,
or remove it. Auto brightness and a short screen timeout help
more than any third-party "saver". Charging hot: case off, and
never charge under a pillow.

### 3. Keep Android from killing Termux, per brand

Chase on Termux only helps if the system does not put it to
sleep. On every brand the idea is the same: **unrestricted
battery for Termux + autostart allowed + excluded from any
"cleanup"**. The path changes:

| Brand | Path (search the keyword if it does not match) |
|---|---|
| Samsung (One UI) | Settings → Apps → Termux → Battery → **Unrestricted**; and in Device care → Battery → Background usage limits, Termux must **not** be in "Sleeping apps" or "Deep sleeping apps" |
| Xiaomi (MIUI/HyperOS) | Settings → Apps → Termux → **Autostart** on and Battery saver → **No restrictions**; in Recents, long-press Termux and lock it |
| Motorola | Settings → Apps → Termux → Battery → **Unrestricted** (or "Don't optimize"); turn off adaptive optimization for Termux only if it keeps killing it |
| OPPO / Realme (ColorOS) | Long-press the Termux icon → App info → Battery usage → background activity allowed; Settings → Apps → **Autostart** → Termux; lock it in Recents |
| Vivo (Funtouch/OriginOS) | Settings → Battery → Background power consumption → Termux **allowed**; Settings → Apps → Autostart → Termux; lock it in Recents |
| Pixel | Settings → Apps → Termux → Battery → **Unrestricted**; adaptive battery can stay on for everything else |

On all of them: install Termux:API for the `chase-arranque`
wake-lock, and for Chase at phone boot, Termux:Boot with
`CHASE_TERMUX_BOOT=1` at install time. Honest: even with all
this, some makers kill Termux in the background sooner or
later. Guaranteed 24/7 presence is still a machine powered on
at home; the phone is a great pocket Chase, not a server
promise.

### 4. Update and restart, the boring thing that works

Update Android, your apps, and Chase (`/update` inside the
chat), and restart the phone once after cleanup. Many "slow
phones" are one app with a bug already fixed in its update.

### 5. Optional debloat, only behind a gate

Removing maker bloat is optional and comes last, never first:
only reversible disabling (`pm disable-user --user 0` and its
inverse `pm enable`), with a green/red catalog, a hashed plan
you confirm by typing the exact confirmation, a fresh
inventory, and a verified backup. Without the gate, ADB is not
called even once. Full design:
[debloat-seguro.en.md](debloat-seguro.en.md). Anything not in
the catalog is blocked just like the red list.

## What we never do

- Root, proot, disabling Play Protect, or installing APKs from
  unknown sources "to optimize".
- Uninstalling system apps or disabling telephony, the home
  screen, the keyboard, permissions, or Google services.
- Cleaner apps, RAM boosters, or third-party "savers".
- Deleting data, chats, or system folders without a verified
  backup and your explicit confirmation.
- Promising numbers without before/after measurement.

## Reversal: back to the previous Chase

Every update that changes the binary keeps the previous one at
`~/.local/share/chase/chase.anterior`. Going back is one
command, with the installer downloaded or the script already in
your Termux:

```bash
sh scripts/termux.sh revertir
```

Without the script at hand, the equivalent manual reversal:

```bash
cp ~/.local/share/chase/chase.anterior ~/.local/share/chase/chase
chmod +x ~/.local/share/chase/chase
```

The reversal keeps `chase.anterior` intact, saves the binary
it replaces as `chase.antes-de-revertir`, and removes the
version marker, so the next installer run offers the latest
release again. Your configuration and your cerebro are never
touched. Uninstall: `sh ~/.local/share/chase/uninstall.sh`
(keeps configuration and cerebro).

## If something goes wrong

- **The audit does not exist** ("unknown command", or the
  installer announced it): your Chase predates the new series: update with `/update`.
  Update with `/update` or by reinstalling, then run
  `chase plataforma`.
- **Chase dies with the screen off:** check the per-brand
  table, use `chase-arranque`, and confirm Termux:API is
  installed. If your brand keeps killing it, the audit reports
  it and the honest way out is a machine powered on at home.
- **No network while reinstalling:** the installer keeps the
  Chase already installed and exits cleanly; nothing is left
  half-done.
- **Checksum mismatch:** nothing was installed, on purpose.
  Retry on a good connection; if it persists, force nothing and
  report the release.

General installation: [instalacion.en.md](instalacion.en.md) ·
Chase as an Android app: [android.en.md](android.en.md) ·
Expert on Windows, macOS, Linux, Android and ChaseOS:
[plataformas-experto.en.md](plataformas-experto.en.md)
