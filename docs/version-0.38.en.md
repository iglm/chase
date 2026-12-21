# Chase 0.38 — jcode RAM adoption reconciled: single daemon and heap that returns

[Español](version-0.38.md) · [English](version-0.38.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Reconciliation authorized by Lucas: the RAM adoption was born on
0.30 as another parallel "0.31" and now integrates onto the complete
0.37 tree as 0.38, losing no front (waves 5-9, commands, management,
tools, bare /model and the Excel live alongside the eight memory
techniques). The "0.31" that stands in history is the waves 5-9 one;
that branch's RAM content lives in this note from now on. The daemon
is **not activated in production** in this version: it ships in the
binary and its deploy unit, and the classic modes keep serving.
Installers and ISO await the owner's word, untouched.

Adoption of jcode's memory techniques on the measured 0.30
baseline (idle ~21 MiB PSS per process; 200,000×8 table peaking at
~341 MiB with post PSS identical to the peak indefinitely, because
the heap was neither collected nor purged without pressure or a
limit).

## What changed, by technique

1. **Single multi-channel daemon.** `chase daemon` (or `-daemon`,
   channels via `-daemon-channels telegram,scheduler,whatsapp,api,desktop`
   or `CHASE_DAEMON_CHANNELS`) runs telegram + scheduler + WhatsApp
   + API/desktop as goroutines over **one** shared agent and
   cerebro. Without a list it starts the configured channels and
   skips unconfigured ones with a declared note; with an explicit
   list, a requested but unconfigured channel is an error before
   anything starts. API and desktop share one HTTP server (UI at
   `/`, API at `/v1`). New `deploy/chase-daemon.service` unit (soft
   `MemoryHigh`, declared conflict with the old units). The
   `-telegram`, `-scheduler`, `-whatsapp`, `api` and `desktop`
   modes stay intact.
2. **Shared cerebro.** The immutable snapshot already swapped via
   `atomic.Pointer`; refresh now debounces
   (`CHASE_CEREBRO_REFRESH_DEBOUNCE_MS`, default 1500 ms, first
   reload never deferred) and the old snapshot's heap is returned
   to the OS in the background when idle heap justifies it.
3. **Soft limit and peak return.** Outside Termux too: soft
   `GOMEMLIMIT` by RAM with a generous 512 MiB floor, 1/8 of
   physical RAM and a 1 GiB cap — calibrated against the baseline,
   where 64 MiB returned the heap but made the table ~5x slower.
   The owner's `GOMEMLIMIT` wins; `CHASE_RAM_OFF=1` disables and
   `CHASE_RAM_LIMIT_MIB` sets the owner's value. After a heavy
   turn/tool (idle heap >48 MiB) and on idle, rate-limited
   `FreeOSMemory` brings post PSS back near idle.
4. **Idle hibernation.** After `CHASE_IDLE_HIBERNATE_MIN` minutes
   without turns (default 15, 0 disables), derived caches drop:
   loaded skill bodies, the in-RAM session copy (canonical state,
   including the thread document, stays in `sessions.json` and
   reloads on use), web-search cache and term LRU. Never while a
   turn runs.
5. **Immutables without copying.** The tool loop no longer grows
   the prompt with every observation nor duplicates them in a
   second string: immutable base prompt, latest observation whole
   (pruned to 6000 runes), earlier ones under a 6000-rune total
   budget, citation chain capped at 24,000 runes, cuts declared.
6. **Limits before executing.** Declared input ceiling
   `CHASE_MAX_INPUT_MIB` (default 16 MiB) on piped stdin, terminal
   line, agent JSONL, desktop chat and `/v1/chat/completions`
   (declared 413; before: 128 MiB or unbounded). Tool output
   capped at the source at 16,000 runes, cut declared in text.
7. **Lazy.** Skills keep only frontmatter resident; the body is
   read from `SKILL.md` on match and can be dropped. Tool catalog
   and registry build once and cache (with name/alias index). The
   local engine no longer starts at process birth; it starts on
   the first real model call, once per process (offline reserve
   too). `CHASE_LOCAL_ENGINE_EAGER=1` restores eager start.
   Auxiliary slots keep their own endpoints.
8. **Benchmark and gate.** `scripts/medir-ram.py` measures
   reproducible PSS (idle, table peak/post, daemon vs two
   processes) and the CI `ram` job requires post PSS back near
   idle.

## Measurement

Measured on the real binary (PSS from `/proc/<pid>/smaps_rollup`,
fresh HOME per replica, deterministic routes; 0.30 baseline
N=5, adoption N=5 for table/daemon and N=3 for sessions/skills;
measured on the adoption branch before reconciling it as 0.38):

| Scenario | 0.30 (baseline) | Adoption (0.38) | Δ |
|---|---|---|---|
| api idle | 21,708 KiB | 22,332 KiB | noise |
| api 200k×8 table peak | 351,288 KiB | 359,188 KiB | does not drop, by design |
| api table post 6 s | 351,092 KiB (never returned) | 36,516 KiB | **−89.6%** |
| daemon scheduler+api (1 process) | — | 24,632 KiB | **−29.5%** vs 2 processes |
| api+scheduler (2 processes, sum) | — | 34,960 KiB | reference |
| idle with 200 skills (~8 KiB bodies) | 39,724 KiB | 30,224 KiB | **−23.9%** |
| 1 session ×10 turns, post | 26,692 KiB | 27,180 KiB | noise |
| 10 sessions ×1 turn, post | 26,752 KiB | 26,356 KiB | noise |

The table peak does not drop (the soft limit is generous on
purpose so real work is not punished); what changes is that the
post returns near idle instead of staying at the peak forever.
The daemon saves ~10.3 MiB against two processes with only two
channels; with telegram/whatsapp the saving grows. Idle and
sessions stay in the 0.30 neighbourhood (differences within
replica noise).

## Declared limits

Installers, ISO and release workflows untouched, awaiting the
owner's word. The daemon is not activated in production in this
version and has not been tested against real Telegram/WhatsApp:
the owner's real test remains the gate. With a local engine, the first model-needing turn pays
engine start (boot used to); status may show the engine configured
before it is resident.
