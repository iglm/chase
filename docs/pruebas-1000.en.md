# 1,000 Chase tests: errors found and fixed

[Español](pruebas-1000.md) · [English](pruebas-1000.en.md)

Author: Lucas Mateo Tabares Franco · MIT License · 2026-12-15

A reproducible battery of 1,000 cases against the real Chase CLI,
offline, with no keys and no network: every case requires a
non-empty answer, 0+0 tokens, and the expected value computed in
advance (answering *something* is not enough). Harness and raw data
live in `benchmarks/pruebas-1000-2026-12-15/`
(`correr_1000.py`, `resultados-antes.csv`, `resultados-despues.csv`).

## Result

- Before: **729/1,000** passing.
- After fixing: **1,000/1,000**, with `go vet ./...` and
  `go test ./...` green across all 39 packages.

Categories: arithmetic and natural language (250), conversions
(150), agro/finance (120), dates/text/hash/encoding (110),
router/safety/identity (150), notes/lists/tasks/project/agenda/
documents (150), files/library (40), and adversarial (30).

## Real errors found (271 failures, 17 classes)

1. Web search hijacked "what can you do" and "what model are
   you": the deterministic router now runs before web, and an
   explicit memory search is not claimed as a budget readout.
2. Stacked vocatives ("oye chase, herramientas") broke anchored
   intents; they are now stripped in a loop.
3. No deterministic refusals for shell, "delete everything",
   shutting down the server, mass/external sends, or revealing
   keys.
4. Incomplete natural math: "dividido entre", "multiplicado por",
   "elevado a", "7 a la 3" and "√144" fell through to the model.
5. Unknown time units (minutes, hours, days, weeks, years) in
   conversions.
6. Dose only in `kg/ha`: "200 kilos por hectarea para 2
   hectareas" was rejected.
7. "cuenta las palabras de…", "base64 de…" and "json formatea…"
   were not recognized.
8. Spanish dates ("25 de diciembre", "dentro de 10 días", ranges
   with written months) fell through to web/model.
9. "que notas tienes", "mis notas", "muestra la lista de
   mercado", "lista documentos" and "que documentos tienes" did
   not query the local vault.
10. "crea un proyecto llamado X" was rejected for a missing goal;
    it is now created with the goal left to define.
11. "agenda mañana a las 10…" created a cron reminder instead of
    an agenda event.
12. "lee el archivo datos.csv" only looked in the process
    directory; it now resolves inside Chase's own space (cerebro
    and state dir).
13. Emoji-only or one-letter messages fell into search/memory;
    they now get a friendly 0-token pointer.
14. Incomplete identity: "cual es tu nombre" and "eres hermes"
    did not answer as Chase.

## How to repeat it

```sh
go build -o /tmp/chase ./cmd/chase
python3 benchmarks/pruebas-1000-2026-12-15/correr_1000.py /tmp/chase /tmp/resultados.csv
```

Honest limit: this is an offline battery of the deterministic
layer; it does not measure model synthesis quality or live
channels (Telegram is tested in production separately).
