# Chase 0.48 — Scheduled autonomous learning

[Español](version-0.48.md) · [English](version-0.48.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Lucas's request (2026-12-22): a long-term autonomous learning
system inside Chase. Full detail in
[aprendizaje-autonomo.en.md](aprendizaje-autonomo.en.md).

## What landed

- `internal/aprendizaje` package: persisted configuration (eight
  Muse topics, owner timezone defaulting to America/Bogota,
  searches at 08:00 and 20:00, report at 22:00, caps), a
  categorized knowledge base with canonical-URL dedup, update
  notices and mastered state, queries in Spanish, English, Chinese
  and Japanese, duplicate/ad/noise filtering, reading the original
  and up to two external links at destination, proposed skills in
  quarantine with nothing installed, and a daily report with real
  links and unverified items apart.
- A real 12-hour window: official X API with `start_time` when
  `CHASE_X_BEARER_TOKEN` exists; on the web, older dates are
  discarded and undated items stay unverified, never news.
- Closed scheduled action `aprendizaje` (`ciclo`|`informe`) on the
  existing persistent scheduler, idempotent on activation and
  removed on pause; a non-owner cannot schedule cycles or change
  topics, and while paused scheduled runs do not search.
- Surfaces: `/aprendizaje` in the central registry (29 commands,
  owner only), closed owner phrases, `chase aprendizaje` CLI and a
  read-only model tool (state and report; cycles are triggered by
  the owner or the scheduler).

## Activation

- «activa el aprendizaje autonomo» schedules 08:00, 20:00, 22:00.
- «ejecuta ciclo de aprendizaje» runs a cycle now.
- «informe de aprendizaje» delivers today's report.
- «aprendizaje temas: topic one; topic two» changes topics.
- «pausa aprendizaje» stops scheduled runs.
- In a terminal: `chase aprendizaje [estado|ciclo|informe|activar|pausar|temas]`.

## Honest limits

Without the X API, X itself may not be visible and some findings
are web mirrors (GitHub, documentation, blogs); the web 12-hour
window depends on the date the source carries. Post comments only
count if the page read carries them. No tool is installed without
owner confirmation and no proposed skill activates itself. Not yet
tested on the real Reno7. ChaseOS remains at 0.39.
