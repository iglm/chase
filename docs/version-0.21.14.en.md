# Chase 0.21.14 — Own local engine: no Ollama, nothing to install

[Español](version-0.21.14.md)

Author: Lucas Mateo Tabares Franco · MIT License

- Lucas's order (2026-12-16): no depending on Ollama or similar;
  Chase itself must download and use the local model.
- `chase modelo-local` checks your RAM, recommends the model
  tested in Spanish (2 GB: Qwen2.5 0.5B; 4 GB+: 1.5B,
  Apache-2.0), downloads it from Hugging Face and also downloads
  Chase's own engine: llama.cpp pinned at b13361 (MIT), official
  package verified by exact size and SHA-256 before use.
- Chase smoke-tests the engine with your model before saying done.
- Opening `chase` starts the engine invisibly on 127.0.0.1 with a
  free port and stops it on exit. You never type engine commands
  or install Ollama, LM Studio or anything like them. Those
  engines remain an option (`chase modelo-local --motores`).
- Verified own-engine platforms: Linux x64/arm64, Windows
  x64/arm64, macOS Apple Silicon and Android arm64. Elsewhere
  Chase says so plainly and offers an API key.
- Really tested on 2026-12-16 on the server: model and engine
  download, automatic engine start when opening Chase, a local
  model reply and engine shutdown on exit, with no external
  engine running.
