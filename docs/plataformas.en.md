# Chase on every platform: powerful everywhere, honest on each one

[Español](plataformas.md) · [English](plataformas.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase is **the same agent** on Linux, macOS, Windows, Android (APK)
and Termux: a single Go binary, standard library only, cerebro
Markdown memory, a deterministic router that answers frequent
requests at 0 tokens, embedded local tools, a hard budget, and a
model only when the question is open-ended. There is no "real"
desktop version and a cut-down phone version: the core — router,
memory, notes, reminders, files, cited weather, web, calculation —
is identical because it is the same code compiled for each system.

What changes across platforms is not Chase's intelligence: it is
**what the host system lets it do**. A computer that stays on can
keep a process alive 24/7; Android, by contrast, protects the
battery and kills background processes. This document states,
without makeup, what to expect on each platform, so nobody promises
what the system will not allow — and so Android's limitations are
**not imposed** on the desktop, where they do not exist.

Step-by-step install: [instalacion.en.md](instalacion.en.md) ·
native Android: [android.en.md](android.en.md) · internal design:
[sistema-operativo-chase.en.md](sistema-operativo-chase.en.md) ·
tools: [herramientas-locales.en.md](herramientas-locales.en.md) ·
current status: [ESTADO.en.md](ESTADO.en.md).

## The idea in one line per platform

- **Linux** (PC, server, Raspberry Pi): the full house. Long-lived
  process, Telegram/cron 24/7, systemd if you want it,
  every architecture. This is where Chase lives best without asking
  anyone's permission.
- **macOS** (Intel and Apple Silicon): the same full house on your
  Mac. Native binary per architecture; only Gatekeeper asks for one
  click the first time.
- **Windows 10/11**: the same full house in `chase.exe`. Only
  SmartScreen warns the first time because the binary carries no
  commercial signature; verify the SHA-256 and run it.
- **Native Android APK**: full Chase in your pocket, no Termux and
  no server, with its own chat and Keystore-encrypted secrets. The
  limit is not Chase: it is Android guarding the battery (below).
- **Termux on Android**: the real Linux/Android binary running in a
  phone terminal. **Freer than the APK** — files, long processes,
  the Termux environment's tools — in exchange for using a terminal
  and minding the wake-lock and battery yourself.

## Table: what to expect on each platform

| Capability | Linux | macOS | Windows | Android APK | Termux |
|---|---|---|---|---|---|
| Full core (0-token router, memory, notes, reminders, files, cited weather, web, calculation) | Yes | Yes | Yes | Yes, same binary as `libchase.so` | Yes, same binary |
| Natural language, no commands to learn | Yes (CLI/Telegram) | Yes | Yes | Yes, in-app chat | Yes, via CLI/Telegram |
| Process alive 24/7 (Telegram, cron) | Yes, no friction | Yes, while the Mac is awake | Yes, while the PC is on | With a visible foreground service; Android may limit it (see limits) | Yes with `termux-wake-lock` and battery optimization off; the manufacturer can still kill it |
| Owner's files | Your whole disk, with your permission | Your whole disk, with your permission | Your whole disk, with your permission | Only the app's private space + the file you pick with the system picker | Termux space + shared storage if you grant it |
| Secrets | Environment or installer's 0600 file | Environment or 0600 file | Environment / local config | Encrypted with Android Keystore | Environment or 0600 file in Termux |
| Updates | New binary from Releases + SHA-256 | New binary + SHA-256 | New binary + SHA-256 | New APK (or Play, once a listing exists) | New binary + SHA-256 |
| No model key | Deterministic + memory, 0 tokens | Same | Same | Same | Same |
| Optional GemBridge/Gemini | Yes, if you configure it | Yes | Yes | Yes, as an optional task channel | Yes |

An honest reading of the table: on desktop and server Chase is a
resident agent with no leash; on the phone it is a complete agent
but **intermittent by the system's design**, not by our cut. Whoever
needs permanent presence (a bot that never sleeps, cron always on
the exact hour) puts it on a machine that stays on — an old PC, a
Raspberry Pi, a VPS — and uses the phone as a door. Whoever just
needs Chase in their pocket, the APK is more than enough.

## Desktop and server: no limitations inherited from Android

This deserves to be said plainly, because it is a design decision:
**Android's rules do not apply to the desktop.** On Linux, macOS
and Windows Chase can:

- Live as a long process (Telegram long polling and scheduler) with no foreground service, no 6-hour quotas, and no
  system killing it over battery.
- Read and write the files the owner authorizes on their disk, not
  just a private app folder.
- Run cron and reminders with the punctuality of a machine that
  stays on, and register as a system service (systemd on Linux; see
  `deploy/`).
- Update by replacing a SHA-256-verified binary whenever the owner
  decides, with no store in between.

The Linux binary is 100% static (`CGO_ENABLED=0`, no glibc, no
musl): the same file runs on Debian, Ubuntu, Fedora, Arch, Alpine
and other distros of its architecture, with builds for amd64,
arm64, armv7, armv6, 386, riscv64, ppc64le and s390x, plus `.deb`
packages. On macOS there are Intel and Apple Silicon binaries; on
Windows, `chase.exe` for Windows 10/11. Details and downloads:
[instalacion.en.md](instalacion.en.md).

Farm example: the desktop is the farmhouse, with its notebook, its
archive and the door open all day. Nobody puts pocket rules on the
house.

## Android APK: powerful, with Android's honest limits

The APK embeds Chase's real Go binary (`libchase.so`, arm64-v8a)
and the same desktop interface adapted to a phone: chat,
Keystore-encrypted settings, cerebro memory, ledger, reminders and
cron in the app's private storage, with no Termux and no server.
Requires Android 8.0+ (API 26). See [android.en.md](android.en.md).

The limits, stated up front:

1. **Background work on a leash.** Android (Doze, App Standby, job
   quotas) and each manufacturer's battery saver can defer or kill
   processes. The APK's Telegram/cron service runs in the foreground
   with a visible notification, as the system requires, and even so
   it is not a Swiss watch: a late job is declared when Chase comes
   back, never faked as on time.
2. **The current service type has a cap.** The `dataSync` foreground
   service type has, on Android 15+, a limit of 6 hours per 24 hours
   and cannot start from device boot. That is why **we do not
   promise a 24/7 bot from the phone alone**; the background redesign
   (AlarmManager reminders, deferrable WorkManager jobs, a short
   owner-started service) is described in
   [sistema-operativo-chase.en.md](sistema-operativo-chase.en.md).
3. **Exact alarms need permission.** A reminder at an exact time may
   require the owner to grant permission in settings; without it,
   Chase degrades to an inexact alarm and says so.
4. **The sandbox rules.** Chase does not see other apps' files.
   Shared content comes in through the system picker, file by file.
   We do not ask for all-files access, accessibility to automate
   other apps, SMS, or overlays: that is not Chase, and Google Play
   also restricts or forbids it for autonomous agents.
5. **Updates by stable release.** No downloaded code, no
   self-updating: new tools arrive with the signed APK release (with
   SHA-256), not one by one. The APK is not rebuilt or redistributed
   for every tweak.

None of this cuts the core: on the phone Chase still answers the
frequent at 0 tokens, remembers, takes notes, reminds when the
system lets it, reads links and files, cites the weather and
calculates. Powerful in your pocket; intermittent only where Android
rules.

## Termux: freer than the APK, with a terminal

Termux is the path for whoever wants **the real binary with terminal
freedom** on the phone: install Termux from F-Droid, download
Chase's Android ARM64 binary, and it runs natively, no root. See
[instalacion.en.md](instalacion.en.md).

What it gains over the APK:

- **Long processes your way:** Telegram and cron running in the
  Termux session, with `termux-wake-lock` so it does not sleep with
  the screen off (and Termux's battery optimization disabled in
  settings).
- **Open files and environment:** the Termux space is yours; with
  shared-storage permission, Chase works over visible phone folders
  and lives alongside whatever tools you install in Termux.
- **Same rhythm as desktop:** new binary whenever you want, config
  via environment/0600 file, `chase setup` just like on Linux.

What it costs, also up front:

- It is a terminal: whoever does not want a black screen is better
  off with the APK.
- Battery and manufacturer still rule: wake-lock helps, but some
  brands kill Termux anyway; guaranteed 24/7 presence is still a
  job for a machine that stays on.
- Secrets do not sit in Keystore as in the APK: they live in the
  environment or a 0600 file inside Termux, and guarding the phone
  means guarding that.

In short: APK to use Chase as an app; Termux to have Chase as a
resident, free agent on the phone. Both are the same Chase; the door
and the leash change.

## How to choose, in plain language

- **"I want Chase attending always, even while I sleep"** → Linux on
  a machine that stays on (PC, Raspberry Pi or VPS). The phone as a
  door via Telegram.
- **"I want Chase on my work computer"** → macOS or Windows, binary
  from Releases and `chase setup`. No mobile limitations.
- **"I want Chase in my pocket, no terminal"** → Android APK.
  Complete for daily use; cron and bot on Android's leash.
- **"I want full freedom on the phone and the terminal does not
  scare me"** → Termux. Freer than the APK, same binary.

And on all of them: with no model key, Chase still works
deterministically and from its memory at 0 tokens; with a key (OpenRouter recommended
by default or any OpenAI-compatible API, with an automatic fallback
chain), the model enters only for the open-ended question, under a
hard budget. GemBridge/Gemini is optional everywhere and mandatory
nowhere.

## Permanent rule: every platform, always (Lucas, 2026-12-18)

Every new Chase release updates and verifies **every** platform —
Windows, Linux, macOS, Termux Android, and the Android APK — plus
the server, with regenerated, verified installers on each. No
platform is left behind or declared ready without its proof. If a
platform cannot be verified in a batch, that is declared honestly,
with the reason, without selling the release as complete. The gate
lives in the release workflow: without an installer for every
platform, the release is not published as complete.
