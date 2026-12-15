# Proveedores y routers: la lista desplegable de Chase

[Español](proveedores.md) · [English](proveedores.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

![Chase eligiendo proveedor](assets/proveedores-chase.webp)

Chase habla un solo idioma con el modelo: **Chat Completions
compatible con OpenAI** (`POST {base}/chat/completions`). Por eso
la lista desplegable de `chase setup` y de **Configurar** en
Android no es decoración: cada opción rellena URL base, variable
de clave y modelo inicial, y todo queda editable. **7API sigue
siendo el preset** y Chase sigue completo sin servidor, sin
GemBridge y sin Gemini.

## La lista

| # | Proveedor | Tipo | URL base | Variable de clave | Modelo inicial editable |
|---:|---|---|---|---|---|
| 1 | **7API** | Nube, preset | `https://7api.st/v1` | `SEVENAPI_API_KEY` | `glm-5.3-flash` |
| 2 | **OpenRouter** | Nube | `https://openrouter.ai/api/v1` | `OPENROUTER_API_KEY` | `openrouter/auto` |
| 3 | **9Router** | Local/self-hosted | `http://127.0.0.1:20128/v1` | `NINE_ROUTER_API_KEY` | `kr/claude-sonnet-4.5` |
| 4 | **OmniRouter.app** | Nube | `https://omnirouter.app/api/v1` | `OMNI_API_KEY` | `Flux/claude-opus-5.5` |
| 5 | Google Gemini | Nube, compatibilidad | `https://generativelanguage.googleapis.com/v1beta/openai` | `GEMINI_API_KEY` | `gemini-3.1-flash-lite` |
| 6 | OpenAI | Nube | `https://api.openai.com/v1` | `OPENAI_API_KEY` | `gpt-4o-mini` |
| 7 | Groq | Nube | `https://api.groq.com/openai/v1` | `GROQ_API_KEY` | `openai/gpt-oss-20b` |
| 8 | Together AI | Nube | `https://api.together.ai/v1` | `TOGETHER_API_KEY` | `openai/gpt-oss-20b` |
| 9 | DeepSeek | Nube | `https://api.deepseek.com` | `DEEPSEEK_API_KEY` | `deepseek-flash` |
| 10 | Mistral AI | Nube | `https://api.mistral.ai/v1` | `MISTRAL_API_KEY` | `mistral-small-latest` |
| 11 | xAI | Nube | `https://api.x.ai/v1` | `XAI_API_KEY` | `grok-3-mini` |
| 12 | **OmniRoute** | Local/self-hosted | `http://127.0.0.1:20128/v1` | `OMNIROUTE_API_KEY` | `auto` |
| 13 | LiteLLM Proxy | Local/self-hosted | `http://127.0.0.1:4000/v1` | `LITELLM_API_KEY` | alias tuyo |
| 14 | Ollama Cloud | Nube | `https://ollama.com/v1` | `OLLAMA_API_KEY` | `gpt-oss:20b` |
| 15 | Ollama | Local | `http://127.0.0.1:11434/v1` | opcional | modelo descargado |
| 16 | LM Studio | Local | `http://127.0.0.1:1234/v1` | opcional | modelo cargado |
| 17 | Otro compatible | Nube o local | editable | `CHASE_API_KEY` | editable |

Ojo con los homónimos, que se prestan a enredo:
**OmniRouter.app** es un gateway en la nube;
**OmniRoute** es un gateway local que corre en tu equipo.
**9Router** también es local y comparte el puerto 20128 con
OmniRoute: no corren los dos a la vez con el puerto por defecto.

## Cómo se configura

```bash
# En la nube, ejemplo OpenRouter:
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=tu-clave

# Gateway local, ejemplo 9Router corriendo en tu equipo:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=tu-clave

# OmniRouter.app:
CHASE_PROVIDER=omnirouter
OMNI_API_KEY=tu-clave
```

Reglas que no se negocian:

- La clave de un proveedor **nunca** se manda en silencio a otro
  host. Cada preset lee su variable; `CHASE_API_KEY` es la
  genérica explícita del dueño.
- `CHASE_API_BASE` (o `CHASE_BASE_URL`), `CHASE_MODEL_CHEAP`
  (o `CHASE_MODEL`) y `CHASE_MODEL_STRONG` siempre mandan sobre
  el preset. El modelo inicial es un punto de partida editable,
  no una promesa de catálogo: la fuente viva es `/models` de
  cada proveedor y tu cuenta.
- OpenRouter recibe los encabezados opcionales de atribución
  `HTTP-Referer` y `X-OpenRouter-Title` (también `X-Title`);
  se apagan o cambian con `CHASE_HTTP_REFERER` y
  `CHASE_APP_TITLE` vacíos o propios.
- Los locales deben estar **corriendo** y alcanzables. En
  Android, `127.0.0.1` es el teléfono, no tu computador: para
  un gateway en tu PC usa su IP de red local, Tailscale/VPN o
  un servidor accesible, con contraseña y clave exigida.
- Sin clave y sin gateway, Chase no se cae: responde
  determinista y desde la memoria a 0 tokens.

La cadena de respaldo sigue igual: modelo diario, respaldos de
la misma API (`CHASE_FALLBACK_MODELS`), Google opcional si lo
configuras, y otras APIs en `CHASE_FALLBACKS`
(`base|modelo|clave` separadas por `;`). Presupuesto duro y
ledger no cambian por proveedor: cambiar de puerta no abre la
billetera.

En `chase setup`, OpenRouter trae **selector de modelos**: modelo diario (Enter = `openrouter/auto`) y modelo fuerte opcional (Enter = omitir), con opción de escribir otro ID exacto del catálogo.
