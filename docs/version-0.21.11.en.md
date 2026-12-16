# Chase 0.21.11 — Hugging Face and local engines, no llama bias

[Español](version-0.21.11.md) · [English](version-0.21.11.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

- Lucas's correction: local models are not only downloading a GGUF
  for llama.cpp. Hugging Face is the big open-model library; engines
  are llama.cpp, Ollama, LM Studio, Jan, GPT4All, LocalAI and vLLM;
  FreeLLM/freelm are non-offline gateways.
- `chase modelo-local` detects an engine already running and offers
  to use it with no download; `chase modelo-local --motores` shows
  the full honest map.
- New Hugging Face (Inference Providers) provider in `chase setup`
  and Android: cloud with your HF token, not local.
- Updated bilingual guide:
  [local-model-by-hardware.en.md](local-model-by-hardware.en.md).
