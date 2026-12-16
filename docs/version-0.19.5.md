# Chase 0.19.5 — OpenRouter recomendado, sin plataformas grises

[Español](version-0.19.5.md) · [English](version-0.19.5.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **OpenRouter es el proveedor recomendado** y el primero en
  `chase setup` y en Android Configurar: Enter lo escoge, la URL
  viene automática y solo pegas tu clave.
- Chase sugiere **OpenRouter**, las **APIs oficiales** de cada
  plataforma (Google, OpenAI, Groq, Together, DeepSeek, Mistral,
  xAI) o un **modelo local** en tu equipo (Ollama, LM Studio,
  llama.cpp, LocalAI, vLLM, Jan, GPT4All).
- **No se nombran ni se recomiendan plataformas grises** en
  setup, Android, README ni documentación vigente.
- Una configuración compatible ya existente **sigue funcionando
  en silencio** para no romper nada, con nombre genérico en
  status e identidad; al reconfigurar, la sugerencia es migrar
  a OpenRouter, una API oficial o un modelo local.
- Incluye los modelos auxiliares por categoría y las
  herramientas locales anticipatorias de la tanda anterior,
  siempre con herramientas locales primero.
- **Termux arreglado:** `chase setup` ya no responde «Ese comando
  no lo conozco todavía: /data/data/com.termux/...». El binario de
  Termux ahora es linux/arm64 estático (el de Android recibía su
  propia ruta como primer argumento) y Chase además descarta esa
  ruta duplicada si un lanzador la inserta.
