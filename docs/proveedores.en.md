# Providers and routers: Chase's dropdown list

[Español](proveedores.md) · [English](proveedores.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

![Chase choosing a provider](assets/proveedores-chase.webp)

Chase speaks one language to the model: **OpenAI-compatible Chat
Completions** (`POST {base}/chat/completions`). That is why the
dropdown in `chase setup` and in Android **Settings** is not
decoration: each option fills in the base URL, key variable and
starting model, and everything stays editable. **OpenRouter is the recommended preset**; official platform APIs or a local model also work, and Chase does not recommend grey-area platforms. Chase remains complete without a server,
without GemBridge and without Gemini.

## Recommendation rule

Chase suggests **OpenRouter** as the main door, each platform's
**official API** (Google, OpenAI, Groq, Together, DeepSeek,
Mistral, xAI), or a **local model** on your machine (Ollama,
LM Studio, llama.cpp, LocalAI, vLLM, Jan, GPT4All and your own
local gateways). Chase **does not recommend grey-area
platforms** and does not name them in setup, Android, the README
or this list. If you already had an earlier compatible
configuration, it keeps working silently so nothing breaks, but
the suggestion when reconfiguring is to migrate to OpenRouter,
an official API or a local model.

## The list

| # | Provider | Kind | Base URL | Key variable | Editable starting model |
|---:|---|---|---|---|---|
| 1 | **OpenRouter** | Cloud, recommended | `https://openrouter.ai/api/v1` | `OPENROUTER_API_KEY` | `openrouter/auto` |
| 2 | **9Router** | Local/self-hosted | `http://127.0.0.1:20128/v1` | `NINE_ROUTER_API_KEY` | `kr/claude-sonnet-4.5` |
| 3 | **OmniRouter.app** | Cloud | `https://omnirouter.app/api/v1` | `OMNI_API_KEY` | `Flux/claude-opus-5.5` |
| 4 | Google Gemini | Cloud, compatibility | `https://generativelanguage.googleapis.com/v1beta/openai` | `GEMINI_API_KEY` | `gemini-3.1-flash-lite` |
| 5 | OpenAI | Cloud | `https://api.openai.com/v1` | `OPENAI_API_KEY` | `gpt-4o-mini` |
| 6 | Groq | Cloud | `https://api.groq.com/openai/v1` | `GROQ_API_KEY` | `openai/gpt-oss-20b` |
| 7 | Together AI | Cloud | `https://api.together.ai/v1` | `TOGETHER_API_KEY` | `openai/gpt-oss-20b` |
| 8 | DeepSeek | Cloud | `https://api.deepseek.com` | `DEEPSEEK_API_KEY` | `deepseek-flash` |
| 9 | Mistral AI | Cloud | `https://api.mistral.ai/v1` | `MISTRAL_API_KEY` | `mistral-small-latest` |
| 10 | xAI | Cloud | `https://api.x.ai/v1` | `XAI_API_KEY` | `grok-3-mini` |
| 11 | **OmniRoute** | Local/self-hosted | `http://127.0.0.1:20128/v1` | `OMNIROUTE_API_KEY` | `auto` |
| 12 | LiteLLM Proxy | Local/self-hosted | `http://127.0.0.1:4000/v1` | `LITELLM_API_KEY` | your alias |
| 13 | Ollama Cloud | Cloud | `https://ollama.com/v1` | `OLLAMA_API_KEY` | `gpt-oss:20b` |
| 14 | Ollama | Local | `http://127.0.0.1:11434/v1` | optional | downloaded model |
| 15 | LM Studio | Local | `http://127.0.0.1:1234/v1` | optional | loaded model |
| 16 | **FreeLLM** | Local/self-hosted | `http://127.0.0.1:3001/v1` | `FREELLM_API_KEY` | `auto` |
| 17 | **freelm** | Local/self-hosted | `http://127.0.0.1:4000/v1` | `FREELM_API_KEY` | `auto` |
| 18 | llama.cpp | Local | `http://127.0.0.1:8080/v1` | optional | loaded model |
| 19 | LocalAI | Local/self-hosted | `http://127.0.0.1:8080/v1` | optional | served model |
| 20 | vLLM | Local/self-hosted | `http://127.0.0.1:8000/v1` | optional | served model |
| 21 | Jan | Local | `http://127.0.0.1:1337/v1` | optional | loaded model |
| 22 | GPT4All | Local | `http://127.0.0.1:4891/v1` | optional | loaded model |
| 23 | Other compatible | Cloud or local | editable | `CHASE_API_KEY` | editable |

Mind the look-alike names: **OmniRouter.app** is a cloud
gateway; **OmniRoute** is a local gateway on your machine.
**9Router** is also local and shares port 20128 with OmniRoute:
they do not run at the same time on the default port.
**FreeLLM** and **freelm** are look-alikes too: FreeLLM uses its
unified key on port 3001 (some installs use 3000: edit
`CHASE_API_BASE`); freelm runs via `freelm serve` on 4000, the
same port as LiteLLM. llama.cpp and LocalAI share 8080. In
`chase setup`, every local provider asks for the model: type the
exact name of the model you downloaded or loaded (Enter keeps
the editable default), and the key is optional unless your
local server requires one.

## Configuration

```bash
# Cloud, OpenRouter example:
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=your-key

# Local gateway, 9Router running on your machine:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=your-key

# OmniRouter.app:
CHASE_PROVIDER=omnirouter
OMNI_API_KEY=your-key
```

Non-negotiable rules:

- One provider's key is **never** silently sent to another host.
  Each preset reads its own variable; `CHASE_API_KEY` is the
  owner's explicit generic.
- `CHASE_API_BASE` (or `CHASE_BASE_URL`), `CHASE_MODEL_CHEAP`
  (or `CHASE_MODEL`) and `CHASE_MODEL_STRONG` always override
  the preset. The starting model is an editable starting point,
  not a catalog promise: the live source is each provider's
  `/models` and your account.
- OpenRouter receives the optional attribution headers
  `HTTP-Referer` and `X-OpenRouter-Title` (plus `X-Title`);
  blank or replace them with `CHASE_HTTP_REFERER` and
  `CHASE_APP_TITLE`.
- Local gateways must be **running** and reachable. On Android,
  `127.0.0.1` is the phone, not your computer: for a gateway on
  your PC use its LAN IP, Tailscale/VPN or an accessible server,
  with password and required key.
- With no key and no gateway, Chase does not fall over: it
  answers deterministically and from memory at 0 tokens.

The fallback chain is unchanged: daily model, same-API
fallbacks (`CHASE_FALLBACK_MODELS`), optional Google if you
configure it, and other APIs in `CHASE_FALLBACKS`
(`base|model|key` separated by `;`). Hard budget and ledger do
not change per provider: changing doors does not open the wallet.

In `chase setup`, OpenRouter includes a **model selector**: daily model (Enter = `openrouter/auto`) and optional strong model (Enter = skip), with an option to type any exact catalog ID.
