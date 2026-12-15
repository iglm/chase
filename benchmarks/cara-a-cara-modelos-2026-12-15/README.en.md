# 7API model head-to-head — 2026-12-15

[Español](README.md)

Project author: Lucas Mateo Tabares Franco.

Four 7API models (`glm-5.3-flash`, `gpt-6.3-astra`,
`claude-opus-5-5`, `kimi-k3.1-pro`) against the 25 multi-step tasks
Chase failed offline at 0 tokens in the professional benchmark
(`../benchmark-profesional-2026-12-15/tareas-serias-matematicas.json`):
exact prompt, same format instruction in `system`, temperature 0,
`reasoning_effort=low` (Chase shape), `max_tokens=1500`, one
repetition, retry only on 429/502/503 or a 400 dialect error.
Authorized hard cap: US$1; actual estimated cost: US$0.109368
(7API balance US$9.2747 → US$9.1637, with unrelated concurrent use in
the window). Correct = every `espera[]` value within tolerance
(±0.5% or ±0.011) in the answer.

Reproduce: `SEVENAPI_API_KEY=... python3 correr_cara_a_cara.py
../benchmark-profesional-2026-12-15/tareas-serias-matematicas.json
resultados.json`. The key comes only from the environment, never
from files.

Data: `resultados.json` (raw, with answers), `resumen.csv`.
Analysis and recommendation: `../../docs/modelos-7api.en.md`.
