# Chase v0.16.0 — Proveedores en lista desplegable y README vivo

[Español](version-0.16.0.md) · [English](version-0.16.0.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Qué entra

- **Lista desplegable de proveedores** en `chase setup` y en
  Android **Configurar**, desde un registro canónico único
  (`internal/model/providers.go`): un proveedor compatible (preset de entonces), OpenRouter,
  9Router local, OmniRouter.app, Google Gemini, OpenAI, Groq,
  Together AI, DeepSeek, Mistral AI, xAI, OmniRoute local,
  LiteLLM Proxy, Ollama Cloud, Ollama local, LM Studio y otro
  compatible con OpenAI. Detalle: [proveedores.md](proveedores.md).
- `CHASE_PROVIDER` elige preset; cada clave se lee solo para su
  proveedor (`OPENROUTER_API_KEY`, `NINE_ROUTER_API_KEY`,
  `OMNI_API_KEY`, `OMNIROUTE_API_KEY`, …) y nunca se manda en
  silencio a otro host. URL base y modelos quedan editables y
  mandan sobre el preset.
- OpenRouter recibe atribución opcional `HTTP-Referer` /
  `X-OpenRouter-Title`; los gateways locales sin clave en
  loopback ya cuentan como modelo disponible.
- **README creativo ES/EN** con ilustraciones nuevas de Chase en
  la finca cafetera y eligiendo proveedor, además de los
  diagramas SVG de arquitectura, tokens, herramientas,
  GemBridge opcional y plataformas.

## Límites honestos

9Router, OmniRoute, LiteLLM, Ollama y LM Studio deben estar
corriendo y alcanzables; en Android `127.0.0.1` es el teléfono.
Los modelos iniciales son editables y el catálogo vivo manda
(`/models` de cada proveedor). Chase no depende de ninguno:
sin clave ni gateway responde determinista a 0 tokens, y
GemBridge sigue siendo mano externa opcional.
