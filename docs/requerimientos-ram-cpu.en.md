# Chase RAM and CPU requirements (measured, not guessed)

> **Historical measurement (2026-12-15, previous numbering).** The figures belong to that measurement and version; the current binary is Chase 0.06 of the new series.

[Español](requerimientos-ram-cpu.md)

Author: Lucas Mateo Tabares Franco. Measured on 2026-12-15.
Version measured: **Chase 0.20.0**, `linux/amd64` binary of
12,230,808 bytes, on a 4-core server under parallel load (load
average 1.48–2.89 during measurement). Synthetic 201-note brain.
No model key: everything measured is deterministic and costs
**0 tokens**. RAM is scarce on small devices, so this page gives
measured figures and per-device profiles, so nobody has to guess
whether Chase fits their hardware.

## What Chase actually uses (process peak RSS)

| Task (0 tokens) | Peak RAM | Median time |
|---|---|---|
| Startup (`chase -version`) | 14 MB | 0.02 s |
| Natural-language math, empty brain | — | 0.02 s |
| Math with a 201-note brain | 35 MB | 0.23 s |
| Graph of 201 notes / 600 links | 26 MB | 0.11 s |
| Example backtest (trading) | 36 MB | 0.28 s |
| Trading status | 35 MB | 0.23 s |
| Memory search | 34 MB | 0.29 s |
| Scheduler at rest | 35 MB | 0% CPU |
| Desktop at rest | 33 MB | 0% CPU |

Hard-ceiling test with cgroup (`systemd-run -p MemoryMax=…`, no
swap): math and graph completed under a **32 MB** ceiling; at
24 MB they no longer completed. The Chase process lives in
~32–36 MB; the rest of the device's RAM is for the operating
system and whatever else runs on it.

CPU: **1 core is enough**. Pinned to a single core
(`taskset -c 0`), math over a 201-note brain took 0.25 s; most of
it is indexing the brain at startup, not the task. At rest, 0%
CPU: Chase does not burn processor while waiting.

Disk: installed binary ~12 MB; v0.20.0 release downloads run
4.6–5.2 MB depending on architecture (amd64, arm64, armv7, armv6,
386, riscv64, ppc64le, s390x, macOS, Windows, Termux/Android).
Your brain grows with your notes; the program does not.

## Profiles by device (total device RAM)

| Total RAM | What fits | Example |
|---|---|---|
| 128 MB | Deterministic Chase + channels, model in the cloud or on another LAN machine. Light Linux. | IoT gateway, Linux router, small ARM board |
| 256 MB | The above comfortably, medium brain, 24/7 scheduler | Raspberry Pi Zero 2 W / Pi 3, old mini-PC |
| 512 MB–1 GB | Desktop, several channels, large brain, documents | Raspberry Pi 4 (1 GB), phone with Termux |
| 2 GB | All of the above with headroom + measured local Qwen2.5-0.5B (646 MB peak RAM, 4/5 tasks) | Modest PC, Pi 4/5, cheap VPS |
| 4 GB | Chase + measured local Qwen2.5-1.5B (1,888 MB peak RAM, 4/5) | Desktop PC, Pi 5 |
| 8 GB+ | Chase + measured local Qwen2.5-3B (3,596 MB peak RAM, 5/5); larger models per RAM, the model is the limit, not Chase | Workstation |

Rule of thumb: **Chase = ~36 MB; the local model is what sizes
the machine**. Without a local model, any Linux device with
128 MB total RAM can carry Chase. With one, add the model's RAM
(see [OFFLINE_AND_MODELS.en.md](OFFLINE_AND_MODELS.en.md), where
each tested model declares its measured RAM).

## Chase in Internet-of-Things (IoT) setups

Chase is a binary for an operating system (Linux, Windows,
macOS, Android/Termux), **not firmware for microcontrollers**
like the ESP32: in an IoT deployment it runs on the **gateway**
(Raspberry Pi, Linux router, farm mini-PC) and sensors are read
over the local network or through files Chase processes at
0 tokens: CSV/JSON sensor logs, thresholds, scheduled alerts and
summaries without spending tokens. Because the process fits in
32 MB and sleeps at 0% CPU, it can share a 128–256 MB gateway
with the rest of the farm system.

The author wrote about this: *El internet de las cosas en la
agricultura* (The Internet of Things in Agriculture, 622 pages,
DOI [10.5281/zenodo.24403624](https://doi.org/10.5281/zenodo.24403624),
read at https://lucasmateo.cloud/libro/internet-cosas).

## Honest comparison with other agents

Mind the metric: for Chase we give the **measured process peak**;
for the others, the **documented whole-machine minimum** each
project publishes (checked 2026-12-15). They are not the same
figure, and we say so rather than inflate the comparison.

| Agent | Documented minimum (machine) | Recommended | Source |
|---|---|---|---|
| **Chase** | Measured process: 36 MB peak, 32 MB ceiling proven; device from 128 MB | 256 MB without local model | This measurement |
| Hermes Agent | 1 GB RAM, 1 core, 500 MB disk (Docker, cloud model) | 2–4 GB, 2 cores | Official Docker guide, summarized at [heyhermes.app](https://www.heyhermes.app/guides/hermes-agent-hardware-requirements) |
| OpenClaw | 1 GB RAM, 1 core, ~500 MB disk | 2 GB+ | Official FAQ/Raspberry Pi pages, summarized at [oneclickclaw.io](https://oneclickclaw.io/guides/openclaw-server-requirements) |
| Claude Code | 4 GB RAM or more, x64/ARM64 | — | Anthropic's official requirements, summarized at [omniscio.com](https://omniscio.com/guides/claude-code-system-requirements) |
| Dify (self-hosted) | 2 cores, 4 GiB RAM | 8 GB in real use | [docs.dify.ai](https://docs.dify.ai/en/self-host/deploy/advanced-deployments/local-source-code) |
| n8n (self-hosted) | No official minimum; its Compose guide asks 4 GB and 2 vCPU for the full stack | 2–4 GB by workflow | Summary at [zerocli.com](https://zerocli.com/blog/n8n-system-requirements/) |
| Open WebUI | No official minimum; its embedding model uses ~500 MB per worker | 2 GB+ without local model | Summary at [partvps.com](https://partvps.com/servers/open-webui) |

The difference is not magic: Chase is a single Go binary with no
Python/Node, no mandatory browser and no whole catalogs loaded
into memory; local tools do the work and the model —if used at
all— only writes with minimal context. In exchange, the others
have larger ecosystems; see
[comparativa-agentes.en.md](comparativa-agentes.en.md).

## Fitting Chase to a very limited device

```bash
# 1 core and a hard memory ceiling (Linux with systemd)
systemd-run --scope -p MemoryMax=64M -p MemorySwapMax=0 \
  chase -cerebro ~/cerebro "1234 * 56"

# Without systemd: cap the Go heap and threads
GOMEMLIMIT=48MiB GOMAXPROCS=1 chase

# Small-context model: declare its real window
CHASE_MODEL_CONTEXT_TOKENS=2048 chase
```

And the decision that saves the most RAM: keep the model in the
cloud or on another LAN machine, and let deterministic Chase on
the small device do the usual 0-token work.

## Reproduce the measurement

```bash
/usr/bin/time -v chase -cerebro <brain> "1234 * 56"
# Maximum resident set size = process peak RAM
chase graph -cerebro <brain>
```

Measured 2026-12-15 on Chase 0.20.0; if a future version changes
these figures materially, this page gets updated with the new
measurement, not with an estimate.
