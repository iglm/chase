# MEMORY.md — índice (ejemplo ficticio)

Índice corto, siempre bajo 10 KB. El detalle vive en `memory/topics/`.
El agente nunca carga todo: busca fragmentos por relevancia (BM25) y
solo mete en el prompt los que caben en el presupuesto de tokens.

- Presupuesto de tokens del agente: ver `memory/topics/presupuesto.md`.
- Handoff y carta: `memory/handoff_latest.md`, `memory/letter_to_future.md`.
