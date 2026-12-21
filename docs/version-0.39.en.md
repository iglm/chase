# Chase 0.39 — Offline hybrid field mode, Termux at maximum, skills, harness and visual door

[Español](version-0.39.md) · [English](version-0.39.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Lucas authorized on 2026-12-21 redeploying the updates in every
installer. This version gathers everything built that day after 0.38,
losing nothing and destroying neither the app nor the project:
against the previous night's base there are 113 files added, 51
modified and zero deleted. From Gemini only what does not destroy
Chase entered, contrasted against the live repository.

## What it brings

- **Offline hybrid field mode, on every surface** (not only Termux):
  local-first decision —deterministic tools at zero tokens, local
  model with no signal, cloud when coverage returns—, fall to the
  field keeping session context and local fragments when the cloud
  fails, fingerprint-idempotent offline queue that syncs by itself on
  reconnect without duplicating, field-note and GPS capture in
  ordinary words and one traffic light for signal, cloud, local
  model, Termux, queue and library. Reno7 guide in
  [campo-hibrido.en.md](campo-hibrido.en.md).
- **Termux at maximum and the APK wired**: 40 Termux:API capabilities
  in ordinary words with the owner's confirmation brake for SMS and
  calls; the APK uses Termux through the official RUN_COMMAND intent
  with a traffic-light panel, field mode and panic mode, additive and
  reversible changes. Guides:
  [termux-api-maximo.en.md](termux-api-maximo.en.md) ·
  [apk-termux.en.md](apk-termux.en.md).
- **termuxbridge and atomic approvals**: trust frontier with a state
  machine, idempotency, structured protocol, rotating NDJSON audit,
  process-group cancellation with no orphans and single-use
  anti-replay approvals (atomic consumption persisted before
  dispatch). `approvals` CLI with inspect/prune.
  [termuxbridge.en.md](termuxbridge.en.md)
- **New local tools**: secure shareinbox with a secret filter at the
  ingress frontier, deterministic docdiff with a contradiction
  detector and `diff-audit` CLI, cost and latency telemetry that
  never blocks with a `usage-summary` CLI, localorch so a small local
  model without native tool-calling can use every Go tool, and a
  profile router generic over the whole live provider catalog, never
  limited to OpenRouter and 7api.
- **Skills and real self-improvement**: house pack 16 plus
  google/skills harvest 9 = 25 embedded skills, selectable `/skills`
  catalog, only the fitting skill loads; self-improvement with an
  append-only hash-chained registry, proposals with case and test,
  quarantine and approval only with the owner's word.
  [skills-y-automejora.en.md](skills-y-automejora.en.md)
- **Governed recursive harness** harvested from Harness2:
  Propose–Probe–Compose with behavioral contrast and evidence, eight
  editable components, candidate in quarantine; composing never
  activates and activation requires the regression gate and the
  owner's word. [arnes-recursivo.en.md](arnes-recursivo.en.md)
- **One visual door**: local webui panel on loopback served by the
  same binary, three-step onboarding with large buttons, chat,
  comparer, approvals and maintenance views with no raw JSON for the
  normal user (JSON stays in technical mode), one-click launchers for
  Linux, Windows and Termux:Widget, widget shortcuts and
  start/stop/status scripts, `START_HERE.en.md` and an honest
  product guide in [producto.en.md](producto.en.md).
- **Chase Xbox** for Developer Mode (native screen on the console,
  brain on the server through the API) and **`/api` repaired** as the
  copy-ready connection block; the provider selector moved to
  `/provider`.
- **RAM gate repaired**: the heap-return threshold was recalibrated
  with the measured figures and the measurement requires every
  replica to return, not only the median.

## Honest

Lucas's real test on the Reno7 with no signal, the install on his
Xbox console and the ISO on real hardware are still pending. The
0.38 single daemon is still not activated in production. His test on
Linux and Telegram remains the gate.
