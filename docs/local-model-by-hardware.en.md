# Local model by your hardware — no API, no fuss

[Español](modelo-local-segun-hardware.md) · [English](local-model-by-hardware.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Not everyone has an API key, and nobody should need to be an
engineer to use Chase. That is why there is one command:

```bash
chase modelo-local
```

It detects your RAM, recommends the best local model actually
tested in Spanish for that machine (2 GB → Qwen2.5 0.5B, 4 GB →
Qwen2.5 1.5B, 8 GB+ → Qwen2.5 3B; Apache-2.0, official Hugging
Face GGUF), and asks one simple question: download it once and
work offline with no key and no per-use cost, paste an API key
instead (`chase setup`), or not now. The download is size-verified
and `chase.env` is written for you. Below 2 GB no local model is
honest: use an API key or deterministic mode.

Options: `--solo-recomendar` (recommend only), `--si` (download
without asking), `CHASE_RAM_GB=4` (manual RAM override). On
ChaseOS the first boot offers this same choice before the chat.
