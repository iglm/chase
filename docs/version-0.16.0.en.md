# Chase v0.16.0 — Provider dropdown and a living README

[Español](version-0.16.0.md) · [English](version-0.16.0.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

## What ships

- **Provider dropdown** in `chase setup` and Android
  **Settings**, from one canonical registry
  (`internal/model/providers.go`): un proveedor compatible (preset de entonces), OpenRouter,
  local 9Router, OmniRouter.app, Google Gemini, OpenAI, Groq,
  Together AI, DeepSeek, Mistral AI, xAI, local OmniRoute,
  LiteLLM Proxy, Ollama Cloud, local Ollama, LM Studio and any
  other OpenAI-compatible API. Details:
  [proveedores.en.md](proveedores.en.md).
- `CHASE_PROVIDER` picks the preset; each key is read only for
  its own provider (`OPENROUTER_API_KEY`, `NINE_ROUTER_API_KEY`,
  `OMNI_API_KEY`, `OMNIROUTE_API_KEY`, …) and never silently sent
  to another host. Base URL and models stay editable and
  override the preset.
- OpenRouter gets optional `HTTP-Referer` /
  `X-OpenRouter-Title` attribution; keyless loopback gateways
  now count as an available model.
- **Creative ES/EN README** with new illustrations of Chase on
  the coffee farm and choosing a provider, plus the SVG diagrams
  for architecture, tokens, tools, optional GemBridge and
  platforms.

## Honest limits

9Router, OmniRoute, LiteLLM, Ollama and LM Studio must be
running and reachable; on Android `127.0.0.1` is the phone.
Starting models are editable and the live catalog wins (each
provider's `/models`). Chase depends on none of them: with no
key and no gateway it answers deterministically at 0 tokens,
and GemBridge stays an optional external hand.
