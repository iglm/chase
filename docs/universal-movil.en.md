# Universal and mobile Chase: Android without depending on Play, a future iPhone, and one Go core

[Español](universal-movil.md) · [English](universal-movil.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase is **one agent with many doors**: the same Go core —a
deterministic router that answers frequent requests at 0 tokens,
cerebro memory in Markdown, local tools, a hard budget, and a model
only for open questions— compiled for desktop, server, Android and,
in the future, iPhone. What changes between platforms is not
Chase's intelligence: it is **what the host system allows it to do**
and **which store or path the installable arrives through**.

This document gathers the solutions to mobile limits with no
makeup: how to work within Android's rules (AlarmManager,
WorkManager, foreground service), how to distribute without
depending on Google Play (own-signed sideload APK, F-Droid, Termux,
PWA/companion), what an iPhone Chase built with Go would look like
(gomobile + SwiftUI) and which iOS limits cannot be promised, and
the universal Go build table by `GOOS`/`GOARCH`.

Companion documents: [plataformas.en.md](plataformas.en.md) (what to
expect on each platform), [android.en.md](android.en.md) (the
current APK), [sistema-operativo-chase.en.md](sistema-operativo-chase.en.md)
(layers, permissions and Android/Play limits) and
[instalacion.en.md](instalacion.en.md). What exists today and what
is a future route are always distinguished: the Android APK and
Termux exist; the iPhone app, the F-Droid listing and the
PWA/companion are **design and route**, not announcements.

## Principles that rule everything mobile

1. **No store owns Chase.** Play and the App Store are optional
   shop windows, not foundations. The core does not depend on Play
   services (no mandatory FCM, no store-exclusive APIs) and there
   must always be at least one install and update path outside the
   store: own-signed APK and F-Droid on Android; companion/PWA as
   the door on iPhone.
2. **The host system rules the background.** Android and iOS
   protect the battery by killing or deferring processes. Chase
   does not fight that with tricks: it splits its work into pieces
   the system blesses (alarms, deferrable work, visible
   owner-started sessions, notifications) and honestly declares
   whatever ran late.
3. **Permanent presence lives on a powered-on machine.** A bot that
   never sleeps and Swiss-watch cron are the job of the owner's PC,
   Raspberry Pi or VPS (the *companion*). The phone is a capable
   but intermittent host, and also an excellent door to that
   companion.
4. **File size does not matter; the token budget does.** A few
   extra megabytes of binary are paid once at download; tokens are
   paid every turn, forever. A local tool that saves model calls
   is never cut to save megabytes (details below).
5. **The owner's data, always exportable.** Memory in Markdown, a
   one-phrase backup as a readable zip (never secrets). If a store
   closes its door, the owner takes their notebook and carries on
   through another path losing nothing.

Farm example: Chase is the same farm manager everywhere. At the
farmhouse (desktop/server) the door is open all day; in your pocket
(phone) he works the hours the house owner —Android or iOS— sets.
You do not change the manager's brain when he changes house; you
respect each house's schedule and tell the truth about what he can
do in each one.

## Android: real limits and their solution, piece by piece

Android is not a rule-free pocket Linux: it defers, batches and
kills background work to protect the battery (Doze, App Standby,
job quotas), and each manufacturer adds its own aggressive saving.
Chase's answer is not an eternal process in disguise, but
**splitting the work** across the official mechanisms, each for
what it is good at:

| Need | Right mechanism | What it guarantees | Honest limit |
|---|---|---|---|
| Reminder at a set time | **AlarmManager** | Wakes the app at the time (exact with permission; inexact without) | Exact needs the owner's permission; alarms are cleared on reboot and must be rescheduled |
| Deferrable work (sync, morning summary, cleanup, network retries) | **WorkManager** | Survives process death and reboot; honors constraints (network, charging, battery) and retries with backoff | Not a clock: the system picks the moment; 15-minute periodic minimum; expedited work has a quota |
| Long owner-started session (attending Telegram for a while, processing something big) | Typed **foreground service**, visible notification | The system respects it while it runs, because the owner sees it and started it | Typed and declared; the current `dataSync` type caps at 6 hours per 24 hours on Android 15+ and cannot start from boot |
| 24/7 bot/cron that never sleeps | **Powered-on companion** (PC/Raspberry/VPS) or Termux with wake-lock | Real presence and powered-on-machine punctuality | The phone alone does not promise it; Termux depends on manufacturer and battery |
| Alerting the owner | Local notification / channel message | An alert without hijacking the screen | Notification permission; no full screen except alarms |
| Reading an owner file | System picker (SAF/photo picker) | Access to the chosen file only | Sandbox: no seeing other apps' files, no asking for all-files access |

### AlarmManager: reminders on time, without pretending

- A reminder the owner asks for "tomorrow at 7" is scheduled with
  AlarmManager, not with a sleeping process counting seconds. If
  the process dies, the alarm still exists in the system.
- **Exact only with permission.** On new installs the exact-alarm
  permission (`SCHEDULE_EXACT_ALARM`) is denied by default and the
  owner grants it in settings when they want punctuality. Without
  it, Chase degrades to an inexact alarm (it may batch with others
  and arrive minutes later) **and says so**, instead of faking
  exactness. The broad `USE_EXACT_ALARM` permission is for
  clock/calendar apps as a core function; Chase does not ask for
  it.
- **Always reschedule:** alarms are lost on reboot, on app update
  and on time-zone changes. On start, Chase reschedules from its
  saved state (reminders on disk, atomic writes) and declares the
  ones already overdue.
- An alarm wakes, alerts and ends: it is not a back door to keep
  living in the background.

### WorkManager: deferrable work, deferred with guarantees

- Everything that can wait —sync, morning summary, network retries,
  cleanup, backups— goes to WorkManager with constraints (network
  available, charging, battery not critical) and retries with
  growing backoff. It survives Android killing the process and
  reboots, because the system keeps the queue.
- WorkManager **does not promise an exact time**: it promises
  "when possible, under these constraints". Periodic work has a
  15-minute minimum and expedited (near-immediate) work has a quota
  based on app usage. So Chase's cron on the phone is declared as
  "as soon as possible with the system's permission", and late
  work is reported on return, not disguised.
- Unique named work so two syncs do not step on each other, and
  state on disk to resume without duplicating effects (a message
  is not sent twice because the process died halfway).

### Foreground service: visible sessions, not covert residency

- When the owner switches on "Telegram/cron" in the APK, a
  **visible** foreground service runs with its notification, as
  Android requires. It is a session the owner started and can
  stop, not a hidden daemon.
- Android 14+ requires declaring the service **type** and its
  permission, and Play additionally requires a declaration with
  description, impact and video. The current type, `dataSync`,
  caps at **6 hours per 24 hours** on Android 15+ and cannot be
  launched from boot: that is why **a 24/7 bot from the phone alone
  is not promised**. Types such as `shortService` (sessions of a
  few minutes), `remoteMessaging` (messaging continuity between
  devices) or `specialUse` (with declaration and justification)
  are evaluated by their real intended use, without assuming Play
  will approve them or using them as a wild card.
- The battery-optimization exemption can be granted by the owner
  by hand in settings (on sideload/Termux it helps a lot); asking
  for it from the app is restricted on Play to specific cases, so
  Chase does not demand it: it explains it and degrades honestly
  without it.

### What Android does not allow, said upfront

- **Receiving WhatsApp does not live on the phone alone:** the
  official webhook needs an internet-reachable endpoint. That is
  the companion's job; the APK is a door for chatting and for
  Telegram.
- **No automating other apps** via accessibility, no SMS, no
  overlays, no all-files access: that is not Chase, and Play also
  restricts or forbids it for autonomous agents. Shared content
  enters through the system picker or an intent, file by file.
- **No downloaded code:** new tools arrive with the signed APK
  version, not as plugins fetched from the internet. Updating
  means installing the next stable version, verified by SHA-256.

## Distributing on Android without depending on Play

Play can be one more shop window the day a complete listing exists
(signed AAB, up-to-date target, foreground-service declaration,
truthful data safety). But Chase **does not depend on Play** to
exist, install or update. The paths, from most direct to most
accompanied:

### 1. Sideload: own-signed APK, no Play

- The APK is signed with **the owner's own key** (keystore kept
  outside the repo, with serious backup: losing that key means
  existing installs cannot be updated, because Android only accepts
  updates with the same signature; you would have to uninstall and
  reinstall, saving the data backup first).
- It is published in Releases with its **SHA-256** and the signing
  certificate fingerprint, so anyone can verify the file is the
  real one before installing. The local debug key is never the
  publishing key.
- Honest friction: Android asks to allow "install from this source"
  the first time and Play Protect may show its warning. The install
  guide explains it, with no shortcuts asking for dangerous
  permissions. Updating means installing the new APK over the old
  one (same signature, higher `versionCode`); Chase may **announce**
  a new version, but it does not silently self-update or download
  executable code on its own.
- Decisive advantage: nobody can remove Chase from its people's
  phones over a store review. Trust comes from the signature, the
  published hash and the open MIT code, not a store seal.

### 2. F-Droid: the free store (a route, not yet listed)

- **Official F-Droid** builds from source, requires a free license
  in everything included (Chase is MIT and Go with the standard
  library, a good starting point), complete metadata, and reviews
  anti-features (tracking, non-free services, etc.). It signs with
  its key, except for verified reproducible builds, where it can
  ship the APK with the developer's signature. In exchange:
  updates at the pace of its build queue, not instantly.
- **Own F-Droid repository** (hosted by the owner): the user adds
  the repo once in their F-Droid client and receives updates with
  the owner's signature at the owner's pace. Faster and fully
  under control; trust rests on verifying the repo fingerprint
  when adding it.
- Either way F-Droid fits the essence: no Play services, no
  tracking, open code. It is a declared route, not a listing that
  already exists.

### 3. Termux: the free binary on the phone

- Termux (installed from F-Droid, not the outdated Play version)
  runs Chase's real Android ARM64 binary in a terminal, no root:
  **freer than the APK** —long processes your way, files in the
  Termux space and shared storage with permission, coexistence
  with the tools in that environment—.
- With `termux-wake-lock` and no battery optimization for Termux,
  Telegram and cron can live on the phone; add-ons such as
  Termux:Boot can relaunch it at power-on. Even so, some
  manufacturers kill Termux anyway: guaranteed presence still
  belongs to the companion.
- Honest costs: it is a terminal (whoever does not want a black
  screen should use the APK) and secrets go through
  environment/0600 file inside Termux, not the Keystore as in the
  APK.

### 4. PWA/companion: the phone as door, the companion as house

- A **PWA** (installable web app) alone cannot be the full Chase:
  the browser allows no background daemon, no free file access,
  and no Keystore-grade secret storage. As a **door** to a
  companion, though, it is excellent.
- The **companion** is Chase running on the owner's powered-on
  machine (PC, Raspberry Pi, VPS): 24/7 Telegram/WhatsApp/cron,
  the reachable webhook and the full memory live there. The phone
  opens the PWA (or Telegram/WhatsApp) and talks to it; web push
  notifications arrive on Android and, on iPhone, from iOS 16.4
  with the PWA added to the home screen.
- Security is non-negotiable: the companion is not exposed to the
  internet without authentication; access goes through the local
  network, a VPN/Tailscale, or a tunnel with TLS and the owner's
  credential. Secrets live on the companion, not in the phone's
  browser.
- This route is also the universal bridge: the same door works on
  Android, iPhone and any browser while each native app matures at
  its own pace.

| Android path | For whom | 24/7 background | Update | Dependency |
|---|---|---|---|---|
| Own-signed sideload APK | Anyone, no terminal | Visible session; alarms and deferrable work | New APK verified by SHA-256 | No store |
| F-Droid (official or own repo) | Those already living in free software | Same as the APK | F-Droid client | F-Droid as channel, not owner |
| Play (when a listing exists) | Those who only install from Play | Same, with service declaration | Play | Optional shop window |
| Termux | Those wanting freedom and a terminal | With wake-lock, manufacturer permitting | New binary | Termux/F-Droid to install Termux |
| PWA + companion | Permanent presence and WhatsApp | Yes, on the companion | On the companion | Owner's powered-on machine |


## Future iPhone: the same Go, a SwiftUI shell, iOS limits upfront

Today **there is no iPhone app**; this is the route design for when
it is built, announcing nothing that does not exist. The good news:
Go compiles for iOS and Chase's core does not need rewriting. The
honest news: iOS is even stricter than Android in the background,
and part of Chase on iPhone will be a door to the companion, not a
resident.

### How it is built: gomobile bind + XCFramework + SwiftUI

- The Go core is packaged as a library with **`gomobile bind`**,
  which produces an **XCFramework** (slices for a real arm64 iPhone
  and for the simulator) ready to link into an Xcode project. It is
  not a loose binary as on desktop: on iOS everything lives inside
  the signed app.
- The **shell is native SwiftUI**: chat, settings, file picker,
  share sheet (a share extension to "send to Chase" a link or
  document), local notifications and, if they earn their place,
  widgets and App Intents/shortcuts. The shell is thin on purpose:
  the logic —router, memory, budget, tools— stays in Go, shared
  with Android and desktop.
- The Go↔Swift boundary stays **narrow**: `gomobile bind` only
  admits simple types (numbers, booleans, strings, `[]byte`,
  interfaces and structs of simple fields), so the API between
  core and shell travels as bounded text/JSON, just as the APK
  talks to its binary today. No leaking internal architecture into
  the shell.
- Secrets in the iOS **Keychain** (the Keystore's counterpart);
  memory and data in the app sandbox, exportable in the usual
  readable zip backup. Without a model key, deterministic plus
  memory at 0 tokens, same as everywhere.
- Building and signing requires **macOS with Xcode** and an Apple
  developer account to distribute. The iPhone app cannot be
  produced from Linux the way desktop binaries are crossed:
  crossing code is not the same as packaging and signing for iOS.

### How it is distributed: App Store, TestFlight and AltStore/EU

| Path | What it is | Honest limit |
|---|---|---|
| **App Store** | The official shop window: Apple review, truthful privacy labels, paid developer program | Review can reject or demand changes; no downloading executable code or self-updating outside the store |
| **TestFlight** | Official beta: team-internal testers and up to thousands of external testers with beta review | Builds expire (90 days); it is for testing, not permanent distribution |
| **AltStore / alternative stores in the EU** | In the European Union, the DMA forces Apple to allow alternative stores and web distribution, with Apple notarization | EU only, with its own rules and costs; outside the EU there is no general sideloading as on Android |
| **Classic AltStore outside the EU** | Installs with your own Apple ID from a computer | Personal signature expiring after 7 days on a free account, with a small app cap: a workaround for the owner, not a public channel |
| **PWA + companion** | Installable web door to the owner's powered-on Chase | No local daemon; depends on the companion for background and channels |

The lesson is the same as with Play, only harder: on iPhone the
store rules far more, so the design **does not put its eggs in the
App Store basket**. If Apple says no, Chase on iPhone still exists
as a PWA/Telegram/WhatsApp door to the companion, and the native
app is an improvement, not a condition of existence. Ad Hoc and
Enterprise are not public channels and are not faked as such.

### iOS background limits and their solution, piece by piece

iOS allows no user daemons: no 24/7 live process, no eternal
Telegram long polling, no clockwork cron, no Termux equivalent (no
general shell or JIT for normal apps). What the system does bless,
and how Chase would use it:

| Need | iOS mechanism | Honest limit |
|---|---|---|
| Reminder at a set time | **Local notification scheduled** in advance | The system keeps a limited pending quota (64 per app): schedule the next ones and refill when the app opens |
| Deferrable work (sync, summary) | **BGTaskScheduler** (`BGAppRefreshTask`/`BGProcessingTask`) | Opportunistic: iOS decides if and when, by usage and battery; no guaranteed time |
| Long downloads/uploads | Background `URLSession` | Only system-managed network transfer, not free computation |
| Alerting from the companion | **Push (APNs)**, including silent push to wake briefly | Silent push is throttled and may not arrive; it is not a guaranteed command channel |
| 24/7 presence (Telegram, WhatsApp, exact cron) | **Powered-on companion** + iPhone as door | On the iPhone alone it is not promised; same truth as Android, stricter |
| Glancing (next reminder, status) | Widgets and Live Activities | Timelines with a system budget; they are not live processes |

Honest parity on iPhone: full chat with the same core, local
memory, deterministic answers at 0 tokens, model under budget in
the foreground, reminders by notification, sharing links and files
into Chase. What not: resident bot, exact background cron and file
freedom. Whoever needs that, companion; the iPhone, a first-class
door.

## Universal: one Go core, GOOS/GOARCH build table

Go cross-compiles from any development machine by just declaring
the system (`GOOS`) and architecture (`GOARCH`). Chase, standard
library only with `CGO_ENABLED=0` on desktop/server, comes out as a
**single static binary**: the same file runs on every Linux
distribution of its architecture with no glibc/musl dependency.
Crossing does not replace testing on the real device or
packaging/signing for each store.

| Destination | `GOOS` | `GOARCH` | Packaging | Notes |
|---|---|---|---|---|
| Linux PC/server 64-bit | `linux` | `amd64` | Static binary, `.deb` | The full 24/7 house |
| Linux ARM 64 (Raspberry Pi 4/5, ARM servers) | `linux` | `arm64` | Static binary, `.deb` | Ideal low-power companion |
| Linux ARM 32 (old Pis) | `linux` | `arm` (`GOARM=7`, or `6`/`5` per board) | Static binary | Declaring the right `GOARM` matters |
| Linux 32-bit x86 | `linux` | `386` | Static binary | Rescued old machines |
| Linux RISC-V / POWER / s390x | `linux` | `riscv64` / `ppc64le` / `s390x` | Static binary | Same code, untouched |
| macOS Apple Silicon | `darwin` | `arm64` | Native binary | Gatekeeper asks one click the first time |
| macOS Intel | `darwin` | `amd64` | Native binary | Same as above |
| Windows 10/11 64-bit | `windows` | `amd64` | `chase.exe` | SmartScreen warns without a commercial signature; verify SHA-256 |
| Windows ARM | `windows` | `arm64` | `chase.exe` | ARM laptops |
| Real Android phone | `android` | `arm64` | Embedded in the APK (`libchase.so`, arm64-v8a) or binary for Termux | The current APK; Android 8.0+ |
| Android ARM 32 / emulator | `android` | `arm` / `amd64` / `386` | Per-architecture APK or bundle | Do not load every architecture into one APK if they can be split |
| Real iPhone (future) | `ios` | `arm64` | XCFramework via `gomobile bind`, inside the signed SwiftUI app | Needs macOS + Xcode to package and sign |
| iOS simulator (future) | `ios` | `amd64` (plus arm64 slice per Mac) | XCFramework slice | Development only |
| FreeBSD and other Unix | `freebsd` (etc.) | `amd64` / `arm64` | Static binary | If someone asks, the code is already there |

House rules when building: one architecture per artifact (no fat
APK with everything if the store or sideload allows splitting),
SHA-256 published per file, accumulated stable versions instead of
rebuilding for every tweak, and testing on the real device or
system before announcing. CI builds and verifies; the announcement
comes when the artifact exists, not before.

## File size does not matter; the token budget does

This is a design decision, not an oversight:

- **The file is paid once.** Downloading a few extra megabytes of
  binary or APK costs seconds and a corner of storage. In exchange,
  every embedded local tool —deterministic router, BM25 memory,
  notes, cited weather, link and file reading— answers without
  calling the model.
- **Tokens are paid forever.** Every turn that stuffs full history,
  skill catalogs or trivial questions into the model is a daily
  toll that never ends. That is why Chase has a hard per-turn and
  per-day budget, a ledger, snippets that fit, and fail-closed
  behavior: the metric that rules is **tokens per turn and cost per
  day**, not megabytes per installable.
- Farm example: the binary is the sack of fertilizer bought once
  and kept in the storehouse; tokens are the day wage paid every
  day. Nobody saves storehouse space by firing the worker who does
  the frequent work for free.
- Honest limits of "does not matter": poor connections and phones
  with little space exist, so size stays reasonable without
  obsession —one architecture per artifact, compressed releases
  where it helps, no embedding unused data— and stores have their
  caps. What is not done is cutting local capability that saves
  model calls to show off a skinny installable, or using exotic
  compressors that trigger antivirus or slow startup.

## Recommended route, promising no dates

1. **Honest Android background:** reminders with AlarmManager
   (exact only with permission, rescheduling on start), deferrable
   work with WorkManager, and the foreground service as a visible,
   short owner session; withdraw any 24/7-bot-from-the-phone-alone
   promise.
2. **Distribution without Play first:** sideload APK signed with
   the owner's own key, published SHA-256 and fingerprint, a clear
   install guide; evaluate official F-Droid and/or an own
   repository. Play, when a complete listing exists, as an extra
   shop window.
3. **PWA/companion:** an installable, authenticated web door to the
   owner's powered-on Chase, for 24/7 presence, WhatsApp and any
   phone —iPhone included— without waiting on stores.
4. **iPhone when there is a Mac, an account and review time:**
   prototype `gomobile bind` → XCFramework + a thin SwiftUI shell,
   TestFlight first, App Store if review allows, AltStore/EU where
   it applies; the PWA/companion remains the floor nobody can
   withdraw.

Acceptance criterion for each step: it works on the real device,
bilingual documentation in the same change, limits declared with
no makeup, and no capability announced before it exists. Truthful
current status in [ESTADO.en.md](ESTADO.en.md).
