# Chase 0.21.11 — Hugging Face y motores locales sin sesgo llama

[Español](version-0.21.11.md) · [English](version-0.21.11.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- Corrección de Lucas: el modelo local no es solo descargar un GGUF
  para llama.cpp. Hugging Face es la gran biblioteca de modelos
  abiertos; los motores son llama.cpp, Ollama, LM Studio, Jan,
  GPT4All, LocalAI y vLLM; FreeLLM/freelm son pasarelas no offline.
- `chase modelo-local` detecta un motor ya corriendo en el equipo y
  ofrece usarlo sin descargar nada; `chase modelo-local --motores`
  muestra el mapa completo honesto.
- Nuevo proveedor Hugging Face (Inference Providers) en el selector
  de `chase setup` y Android: nube con tu token HF, no local.
- Guía bilingüe actualizada:
  [modelo-local-segun-hardware.md](modelo-local-segun-hardware.md).
