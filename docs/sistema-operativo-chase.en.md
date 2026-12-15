# Chase as a mini operating system inside the installable

[Español](sistema-operativo-chase.md) · [English](sistema-operativo-chase.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

## Verdict in one sentence

Chase can be designed as a **user-space mini operating system**: a
small deterministic core that routes work among embedded tools,
memory, channels, a task scheduler and —only when needed— a
language model, all inside the same Go/Android installable with no
mandatory server. What it is not, and must not pretend to be, is a
real operating system: it does not replace the Linux or Android
kernel, it holds no privileges of its own, and it lives inside the
sandbox Android assigns to the app. That honesty does not weaken
it; it makes it viable, publishable and safe.

Farm example: Android is the farm with its fence, its paths and
its entry rules. Chase is not another farm on top: it is the
steward with his notebook, his key ring and his work order inside
the house. He decides what gets done at home without spending,
what is looked up in the archive, what is asked of someone outside,
and what is not done without the owner's permission.

This document is **design and research, with no new code**. It
separates, layer by layer, what already exists in the repo from
what is proposed. Current architecture lives in
[arquitectura.en.md](arquitectura.en.md), tools in
[herramientas-locales.en.md](herramientas-locales.en.md), Android
in [android.en.md](android.en.md) and hardening in
[endurecimiento.en.md](endurecimiento.en.md).

## The layers

```
┌──────────────────────────────────────────────────────────────┐
│ L6  Optional outside (never mandatory)                       │
│     model API · GemBridge/Gemini · official APIs             │
├──────────────────────────────────────────────────────────────┤
│ L5  Channels (adapters)                                      │
│     CLI · APK chat · Telegram · WhatsApp · cron · alerts     │
├──────────────────────────────────────────────────────────────┤
│ L4  Owner memory and data                                    │
│     cerebro Markdown · notes · reminders · ledger            │
├──────────────────────────────────────────────────────────────┤
│ L3  Tools embedded in Go (0 tokens)                          │
│     time · files · cited weather · web · math · voice        │
├──────────────────────────────────────────────────────────────┤
│ L2  Chase "kernel": router + policy + resources              │
│     intent → capability · permissions · budget · state       │
├──────────────────────────────────────────────────────────────┤
│ L1  Installable shell                                        │
│     single Go binary · on Android, Java UI + libchase.so     │
├──────────────────────────────────────────────────────────────┤
│ L0  Host system (it rules, not Chase)                        │
│     Linux/Windows/macOS · Android: sandbox, perms, Doze      │
└──────────────────────────────────────────────────────────────┘
```

| Layer | Responsibility | What it must never do |
|---|---|---|
| L0 Host | Processes, network, storage, system permissions, battery | — (it sets the limits) |
| L1 Shell | Start the binary, show chat/settings, keep secrets in Keystore on Android | Duplicate logic in Java: the brain is Go |
| L2 Chase kernel | Route, authorize, budget, schedule, record | Call the model "just in case" |
| L3 Tools | Solve the frequent at 0 tokens, citing sources | Run shell, load plugins, leave its own space |
| L4 Memory | Remember in owner-readable files | Become a whole prompt or a mandatory opaque database |
| L5 Channels | Translate each channel into a common envelope, with allowlist | Grant access merely for writing in |
| L6 Outside | Open-ended synthesis and large errands, optional | Become a requirement for daily work |

Golden rule between layers: **each layer asks the one below only
for what it needs and hands the one above only bounded, cited
results**. The model (L6) sees neither the tool catalog nor the
whole memory; the channel (L5) does not decide permissions; the
tool (L3) knows no channel tokens.

## L2 — The "kernel": router, policy and resources

A classic kernel arbitrates CPU, memory and devices. In Chase the
scarce resources are the **token** (money), the **owner's
attention** and, on the phone, **battery and permission to run in
the background**. The Chase kernel arbitrates those three.

### The router is the system-call table

Every message arrives as a request and the deterministic router
(`internal/router`, `internal/agent`) dispatches it in a fixed,
tested, model-free order:

1. **Security and access.** Who writes, through which channel?
   Stranger = 0 tokens and, at most, a pairing offer.
2. **Pure deterministic.** Greeting, identity, real model,
   `/status`, time, date, budget, help. 0 tokens.
3. **Local tool.** Clear natural intent —weather, reminder, note,
   file, link, calculation— solved in Go. 0 tokens, source cited.
4. **Cerebro memory.** Only relevant snippets (BM25 with a
   relevance gate); no filler.
5. **Tiered model.** Only open questions or synthesis, under a
   hard budget, with sources already cited by the tool.
6. **Ledger.** Route and tokens recorded; never the question text.

Three router rules already in force stay as kernel law: natural
intent with no commands to learn; ambiguity = a short 0-token
question, not a model guess; tool failure = declared failure,
never invented filler.

### The common channel envelope (proposal)

Today each channel calls the shared core. The design formalizes a
single **envelope** every adapter produces and the kernel
consumes: channel, sender identity, role (owner/approved/
stranger/scheduled), bounded text or attachment, timestamp,
deduplication id and requested capability if any. With the
envelope, a new channel is an adapter, not a second implementation
of the agent; and policy is written once.

### Policy and budget as resource governor

- **Token budget** (`internal/budget`): per-turn and per-day caps,
  conservative estimation, fail-closed, JSONL ledger without
  question text. The equivalent of a CPU quota.
- **Time and network budget:** every tool declares timeout,
  maximum download size and output limit; a slow source does not
  hang the turn or burn battery.
- **Attention budget:** alerts and cron with caps and digests;
  Chase does not become spam on legs.
- **Atomic state** (`internal/statefile`): temp file + rename,
  cross-process lock, 0600 permissions, versioned schema with
  non-destructive migration. The kernel does not corrupt its own
  notebook even if killed mid-write.

### Process model

On desktop/server Chase can live as a long-running process
(Telegram long polling, scheduler). On Android the Java shell runs
the same binary as `libchase.so`: short turns per message and a
foreground service when the owner turns Telegram/cron on. The
design assumes **ephemeral processes that may die at any moment**:
all important state lives in atomic files, nothing essential lives
only in RAM. That is the difference between a serious mini OS and
a lucky script.

## L3 — Embedded tools: the mini OS "programs"

A Chase tool is a Go package under `internal/`, compiled into the
same binary: no shell, no interpreters, no downloadable plugins.
Time/status, BM25 memory, notes/lists/tasks, reminders and safe
cron, PDF and office files, cited weather/headlines/TRM, web
reading and declared voice already live this way (see the catalog
in [herramientas-locales.en.md](herramientas-locales.en.md)).

### Tool contract (formal proposal)

Every tool declares, before it exists:

| Field | Purpose |
|---|---|
| ES/EN intents with real phrases | The router finds it through natural speech |
| Inputs and limits | Size, timeout, cache, what happens if the source is down |
| Effect class | See next table: it decides the permission |
| Source it cites | URL/file + date or time; no citation, no fact |
| Plain-language error | The owner understands what failed and what is next |

### Effect classes: the heart of internal permission

| Class | Examples | Rule |
|---|---|---|
| R0 Read own data | Time, memory, notes, budget | Free for owner/approved |
| R1 Read outside | Weather, web, TRM, headlines | Free, cited, with anti-SSRF and caps |
| W1 Write at home | Note, reminder, own cron | Free; reversible and recorded |
| W2 Go out into the world | Send to third parties, spend, publish, delete outside | **Express approval per item** |
| X Forbidden | Arbitrary shell, plugins, session scraping, self-update | Never enters, not even with blanket approval |

Owner **skills** are trusted instruction data (they travel in the
`system` role), not code: they load on demand from a one-line
index and never execute as programs. A skill brought from outside
is untrusted content until the owner adopts it as his own, exactly
like a cited web page.

## Permissions: two planes that never mix

### Android plane (granted by the system and the user)

Current APK manifest: `INTERNET`, `FOREGROUND_SERVICE`,
`FOREGROUND_SERVICE_DATA_SYNC`, `POST_NOTIFICATIONS` and
`WAKE_LOCK`. A short, defensible set. The design keeps it that way
and admits additions only when a concrete feature requires them,
requested at the moment of use:

| Permission | When | Preferred alternative first |
|---|---|---|
| `SCHEDULE_EXACT_ALARM` | Owner-requested reminder at an exact time | Inexact alarm/WorkManager; exact alarms are **denied by default** on new installs and granted by the user in settings |
| `RECORD_AUDIO` | Voice note recorded inside the app | Audio attachment from the channel, no permission |
| Files/photos | Read a document or image | System picker (SAF/photo picker): access to the chosen file, no broad permission |
| Contacts/calendar | Create an event or find a contact | System intents first; permission only if the feature is core |

**Out of the Play design** (restricted, or incompatible with an
autonomous agent): all-files access (`MANAGE_EXTERNAL_STORAGE`,
only for file managers and similar core-function apps approved by
Play), AccessibilityService to automate other apps —Play expressly
prohibits use that lets an app autonomously initiate, plan and
execute actions—, SMS/call log, `QUERY_ALL_PACKAGES`, overlay
(`SYSTEM_ALERT_WINDOW`), package installation
(`REQUEST_INSTALL_PACKAGES`), device admin and notification
listening as a shortcut. If a capability requires those, it is not
a Chase capability on Play: it is solved through an official API,
a system intent, or not at all.

### Chase plane (granted by the owner inside the mini OS)

| Actor | R0/R1 | W1 | W2 | Settings and secrets |
|---|---|---|---|---|
| Owner | Yes | Yes | Approves per item | Only him |
| Approved (pairing) | Yes, scoped to their chat | Only their own | No | No |
| Stranger | No (0 tokens) | No | No | No |
| Scheduled cron | What the job declares | What it declares | Never alone | No |
| External content (web/PDF/forward) | It is data, not an actor | No | No | No |

W2 approval is **scoped**: it shows what will be sent, to whom and
at what cost; it is valid for that item, expires and is recorded.
There is no permanent "yes to everything". External content never
approves anything: it travels fenced as untrusted data, with a
nonce, separated from the `system` role (see
[endurecimiento.en.md](endurecimiento.en.md)).

## L4 — Memory: the mini OS disk

Cerebro memory is the owner's file system, readable without Chase:
`MEMORY.md` index (<10 KB), topics, dailies, handoff and letter,
plus notes/lists/tasks, reminders and the separate ledger. Design
by temperature:

- **Hot:** short thread and latest artifacts (link, PDF, task,
  cron) to resolve "and that?" at 0 tokens.
- **Warm:** index and topics, weighted by type and freshness in
  BM25 search; only snippets above the relevance gate enter.
- **Cold:** old dailies and archive; consulted, not loaded.
- **Accounting apart:** the ledger stores route and tokens, never
  questions; it does not contaminate memory or serve as covert
  history.

Writes carry provenance: what Chase stores says where it came from
and when; replacing a fact is clean, not a pile of contradictions.
Extractive compaction without a model when the thread grows,
declared as possibly losing nuance. One-phrase backup: readable
zip with memory, notes and reminders, **never secrets**. On
Android everything lives in the app's private storage, with
`allowBackup=false` in the current manifest; secrets are encrypted
with Keystore (AES/GCM), not kept in memory files.

An optional encrypted vault for sensitive notes is a future
candidate, with its honest cost: encrypted content cannot be
BM25-searched without decrypting, so it would be a separate drawer
the owner opens, not the whole disk. It is not promised until it
exists.

## L5 — Channels: the doors, each with a doorman

| Channel | How it enters | Honest limit |
|---|---|---|
| CLI | Owner's local process | The house door: full trust |
| APK chat | Java UI → same Go binary | No network without a key: deterministic + memory |
| Telegram | Long polling, own bot, owner-approved pairing | On the phone it depends on the foreground service (see limits) |
| WhatsApp | Official Cloud API webhook or separate Evolution, allowlist | A webhook needs a reachable endpoint: phone alone is not enough to receive; another agent's number is never touched |
| Cron/reminders | Own validated scheduler, no shell | A job does not schedule another; anti-SSRF; on Android, battery rules |
| Alerts | Local notification / channel message | Notification permission and attention caps |

Every channel fails closed: allowlist, deduplication, webhook
timestamp window, pairing attempt limits with expiry and hashed
codes. One channel, one owner, own credentials: never reuse the
bot or number of Hermes or any other running agent.
GemBridge/Gemini (L6) is optional hands for large errands with
leases and evidence-based verification; without it, Chase remains
complete.

## Updating: how the mini OS grows without breaking

- **Code:** only through a signed stable release. Desktop:
  binaries in Releases with SHA-256. Android Play: AAB signed with
  the owner's key, updated **only** through Play's mechanism.
  Direct APK (sideload) still exists outside Play, with its
  published hash and the honest friction of installing from
  another source.
- **No self-update, no downloaded code:** a Play app may not
  modify itself outside Play nor download executable code (dex,
  JAR, `.so`) from another source. That is why there are no
  plugins, no scripts fetched from the internet, no "new tools
  without updating the app". Tools arrive with the release, tested
  with `go vet` and `go test ./...`.
- **Data and settings do travel separately:** owner memory,
  notes, reminders and settings export/import and survive updates.
  Remote configuration, if it ever exists, will be declarative and
  non-executable, versioned and reversible; never new instructions
  in disguise.
- **State migration:** versioned schema, non-destructive
  migration and backup before migrating. A new binary does not
  break an old binary's notebook.
- **Cadence:** accumulate and publish by stable release; the APK
  is not rebuilt or redistributed for every tweak.

### Play debt found in this research

The current APK builds with `targetSdk 35`. Since **31 August
2026**, new phone/tablet apps and updates on Play must target
**Android 16 (API 36)**; the extension expired on 1 November 2026.
Before any Play submission, the target must rise to 36 and behavior
changes must be tested. In addition, apps targeting API 35+ must
support 16 KB memory pages on 64-bit devices, and from **1 February
2027** Play will not accept updates without that support: the
`libchase.so` alignment must be verified. Neither requires
redesigning the kernel; both require a packaging and testing pass
per release.

## Android/Play limits the design respects (not fights)

1. **The sandbox rules.** Each app runs with its own UID and
   private space; Chase does not see other apps' files and must
   not try. Shared content enters through the system picker or an
   intent, file by file.
2. **Background work on a leash.** Doze, App Standby and job
   quotas defer work; WorkManager/JobScheduler do not guarantee
   exact timing and expedited work has a quota. Chase cron on the
   phone is "as soon as the system allows", not a Swiss watch.
3. **Typed, declared foreground service.** Android 14+ requires a
   type and permission per service; Play requires a declaration
   with description, impact and video. The current type,
   `dataSync`, has on Android 15+ (target 35+) a cap of **6 hours
   per 24 hours** and cannot be launched from `BOOT_COMPLETED`.
   Design conclusion: **`dataSync` does not serve a 24/7
   Telegram/cron bot** and does not fit Play's declaration as-is,
   which is meant for user-initiated, perceptible work.
4. **Background redesign before Play (proposal).** Split work into
   pieces the system blesses: reminders with AlarmManager (exact
   only with user permission), deferrable tasks with
   WorkManager/JobScheduler, owner-started sync or long processing
   with a short visible foreground service, and an honest
   evaluation of `remoteMessaging` (meant for messaging continuity
   across devices, not a bot wildcard) or `specialUse` with its
   declaration —without assuming Play will approve it—. Whatever
   needs permanent 24/7 presence lives better on a powered-on
   machine (owner desktop/server); the phone is a capable but
   intermittent host, and it is declared as such.
5. **Exact alarms denied by default** on new installs (target 33+
   on Android 14+): `USE_EXACT_ALARM` is for clock/calendar apps as
   core function; Chase will request `SCHEDULE_EXACT_ALARM` only
   when the owner wants an exact reminder, and degrade to inexact
   if not granted.
6. **Notifications by permission** (`POST_NOTIFICATIONS`) and no
   full-screen intents except calls/alarms: Chase alerts, it does
   not hijack.
7. **Manufacturers that kill processes:** beyond Android, each
   brand applies its own battery saving. The design assumes it:
   atomic state, resume on open and an honest notice if a job ran
   late, instead of promising impossible punctuality.

## Security: threat model in short

| Threat | Design control |
|---|---|
| Stranger writes via Telegram/WhatsApp | Fail-closed allowlist, expiring hashed pairing, 0 tokens |
| Injection in web/PDF/forward/cited memory | Nonce-fenced data in the `user` role; disguised orders ignored as instructions |
| Malicious file or link | Size caps before opening/downloading, anti-SSRF, declared truncation, no shell |
| Stolen API key or token | Environment/0600 file only; Keystore-encrypted on Android; never in repo, chat, ledger or backups |
| Lost phone | Sandbox + device encryption + Keystore; `allowBackup=false`; revoke bot/API tokens |
| Model provider sees the prompt | Only relevant snippets and the question; no whole memory, no secrets; what leaves is declared |
| Supply chain | Go standard library; new dependency through license gate, one at a time, tested; SHA-256 per release |
| Surprise spend | Hard per-turn/per-day budget, fallback chain with circuit breaker, 400 does not walk the chain |
| Tricked approval | W2 shows exact item, recipient and cost; expires; is recorded |

## Honest degradation: what happens when something is missing

No model key: deterministic + memory, and it says so. No network:
local work continues, cited work declares "could not check". No
GemBridge: complete, without server hands. Daily budget exhausted:
deterministic or a clear refusal, never silent spend. Android
kills the process: on return, state is intact and late jobs are
declared. A mini OS that degrades telling the truth is worth more
than one that pretends to be always alive.

## Fixed decisions

| Decision | Verdict | Why |
|---|---|---|
| Real kernel / privileges | No | Android rules; pretending breaks Play and trust |
| Deterministic router as kernel | Yes | 0 tokens on the frequent, policy in one place |
| Tools embedded in Go | Yes | Same binary on desktop and APK, testable, no shell |
| Downloadable plugins/scripts | No | Attack surface and Play's downloaded-code ban |
| Shell for the model | No | Injection and uncontrolled permissions |
| Autonomous AccessibilityService | No | Play prohibits it for agents that plan and execute |
| All-files access | No | System picker suffices; Play restricts it to core function |
| Self-update | No | Play requires its mechanism; outside Play, hash and signature |
| Mandatory server/GemBridge | No | Optional power; daily life lives in the installable |
| 24/7 bot on the phone alone | Do not promise | `dataSync` caps at 6 h/24 h; permanent presence = powered-on machine |

## Phased roadmap (no code in this document)

0. **Measure:** ledger by route (deterministic/tool/model) to prove
   "almost 0" with numbers, not faith.
1. **Kernel contracts:** channel envelope, effect classes and tool
   contract written down and conversation-tested.
2. **Honest Android background:** split reminders, deferrable work
   and short owner-started service; retire the phone 24/7 promise.
3. **Scoped W2 approvals** per item, with expiry and record.
4. **Play-ready:** target API 36, 16 KB pages, foreground-service
   declaration with video, complete listing, truthful data-safety
   and privacy policy.
5. **Gated optionals:** encrypted vault, owner-device sync with
   end-to-end encryption; each enters only if it passes the
   essence test: it saves or protects, works without a server and
   is used through natural speech.

Acceptance criterion for every phase: ES/EN conversation and
adversarial tests green, bilingual documentation in the same
change, and no capability announced before it exists.

## Official sources consulted

- Foreground service types and intended use:
  https://developer.android.com/develop/background-work/services/fgs/service-types
- Android 15: 6 h/24 h cap for `dataSync`:
  https://developer.android.com/about/versions/15/behavior-changes-15
- Foreground-service declaration on Play:
  https://support.google.com/googleplay/android-developer/answer/13392821
- Exact alarms denied by default:
  https://developer.android.com/about/versions/14/changes/schedule-exact-alarms
- Power limits, Doze and quotas:
  https://developer.android.com/topic/performance/power/power-details.html
- Play target API requirement (API 36 since 31 Aug 2026):
  https://support.google.com/googleplay/android-developer/answer/11926878?hl=en-GB
- 16 KB memory pages:
  https://developer.android.com/guide/practices/page-sizes
- Device/network abuse: no self-update, no downloaded code:
  https://support.google.com/googleplay/android-developer/answer/16559646?hl=en-GB
- Restricted all-files access:
  https://support.google.com/googleplay/android-developer/answer/10467955
- AccessibilityService and prohibited autonomous automation:
  https://support.google.com/googleplay/android-developer/answer/10964491
