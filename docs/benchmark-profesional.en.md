# Chase professional benchmark: serious tests, exact prompts, yearly cost

[Español](benchmark-profesional.md)

Date: 2026-12-15. Author: Lucas Mateo Tabares Franco.
Reproducible artifacts: `benchmarks/benchmark-profesional-2026-12-15/`.

65 tasks with exact prompts and computed ground truth in `tareas*.json`,
3 repetitions each, truly offline (`unshare -rn`, `env -i`, no keys):
20 complex executable tasks (18 passed), 20 serious data/folder/PDF/book/
injection/negation tasks (4 passed) and 25 multi-step math/finance/coffee
tasks (0 passed offline). Total 22/65, 0 tokens. Honest reading: local
tools are exact and free; serious multi-step work still needs a model or
tool chaining. Chase did not invent answers. All 43 failures are documented
with prompt and ground truth so anyone can rerun them.

Reproduce: build Chase, then `CHASE_BIN=/tmp/chase python3
correr_benchmark.py --repeticiones 3` and `python3 modelo-economico.py
--verificar` inside the benchmark folder.

Yearly projection (editable assumptions in `supuestos-economicos.csv`,
scenarios, not invoices): at 50 turns/day, Chase USD 3.94/year (cheap),
29.57 (mid), 118.26 (frontier); Hermes USD 209.09 / 1,508.36 / 5,929.43.
Prior same-task measurement: Hermes 15,565 tokens vs Chase 772
(`docs/chase-vs-hermes.en.md`).
