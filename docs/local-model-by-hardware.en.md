# Local model by your hardware — no API, no fuss

[Español](modelo-local-segun-hardware.md) · [English](local-model-by-hardware.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Not everyone has an API key, and nobody should need to be an
engineer to use Chase. That is why there is one command:

```bash
chase modelo-local
```

## Also from chat, no terminal needed

Lucas's order (2026-12-16): from Telegram Chase must do it just
like in the terminal, never telling you to install anything. In
any channel (Telegram, desktop, terminal, WhatsApp) plain
language is enough: "which local model fits this machine?"
recommends by real RAM and offers to download it itself (asking
changes nothing); "download it" or "use a local model" downloads
the model and Chase's own engine, smoke-tests it, switches live
with no restart and persists it for the next start. Your saved
API key is not deleted. On Telegram, downloading/switching is
owner-only; approved users may ask for the recommendation.

It detects your RAM, recommends the best local model actually
tested in Spanish for that machine (2 GB → Qwen2.5 0.5B, 4 GB →
Qwen2.5 1.5B, 8 GB+ → Qwen2.5 1.5B; Apache-2.0, official Hugging
Face GGUF. Qwen2.5 3B is excluded: Qwen Research License,
non-commercial only (see licensing-monetization.en.md)), and asks one simple question: download it once and
work offline with no key and no per-use cost, paste an API key
instead (`chase setup`), or not now. The download is size-verified
and `chase.env` is written for you. Below 2 GB no local model is
honest: use an API key or deterministic mode.

Options: `--solo-recomendar` (recommend only), `--si` (download
without asking), `CHASE_RAM_GB=4` (manual RAM override). On
ChaseOS the first boot offers this same choice before the chat.

## Hugging Face and the other local engines (no llama bias)

Lucas's correction (2026-12-16): three distinct layers. **Hugging
Face is the library** — the big public store of open models (GGUF,
safetensors, ONNX) Chase downloads its tested model from; its cloud
Inference Providers route (`router.huggingface.co/v1`, your HF token)
is one more API option in `chase setup`, not local. **Engines** run
the model on your machine, all OpenAI-compatible and already in
Chase's selector: llama.cpp (lightest, old PCs, ChaseOS), Ollama
(easiest on a normal PC), LM Studio and Jan (windowed apps searching
Hugging Face), GPT4All (modest machines), LocalAI (full local
server) and vLLM (GPU high-end, loads straight from Hugging Face).
**Gateways** FreeLLM/freelm join free tiers behind a local endpoint
with your keys: not offline, never sold as such.

`chase modelo-local` now **detects an engine already running** and
offers to use it with no download; only if none runs does it propose
the tested Hugging Face model for your RAM. Full map anytime:
`chase modelo-local --motores`.
