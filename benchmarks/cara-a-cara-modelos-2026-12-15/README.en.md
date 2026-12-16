# Historical model head-to-head (measured route) — 2026-12-15

[Español](README.md)

Project author: Lucas Mateo Tabares Franco.

Four models from the route measured at the time (`glm-5.3-flash`, `gpt-6.3-astra`,
`claude-opus-5-5`, `kimi-k3.1-pro`) against the 25 multi-step tasks
Chase failed offline at 0 tokens in the professional benchmark
(`../benchmark-profesional-2026-12-15/tareas-serias-matematicas.json`):
exact prompt, same format instruction in `system`, temperature 0,
`reasoning_effort=low` (Chase shape), `max_tokens=1500`, one
repetition, retry only on 429/502/503 or a 400 dialect error.
Authorized hard cap: US$1; actual estimated cost: US$0.109368
(that account's balance US$9.2747 → US$9.1637, with unrelated concurrent use in
the window). Correct = every `espera[]` value within tolerance
(±0.5% or ±0.011) in the answer.

Reproduce (base and key only via environment): `CHASE_API_BASE=<compatible-base> CHASE_API_KEY=... python3 correr_cara_a_cara.py
../benchmark-profesional-2026-12-15/tareas-serias-matematicas.json
resultados.json`. The key comes only from the environment, never
from files.

Data: `resultados.json` (raw, with answers), `resumen.csv`.
Historical analysis: `../../docs/sonda-catalogo-historica.en.md`.
Not a provider recommendation: for new installs Chase
suggests OpenRouter (recommended), official APIs, or local
runtimes.
