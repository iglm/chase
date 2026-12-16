# Chase 0.18.3 — /model: your API's models, live switching

Lucas asked (2026-12-15): "if I type /model it lets me switch
models; for that it has to read the API, the available models,
and let me work."

## What it does

- `/model` reads the live catalog from the configured API
  (`GET {base}/models` with your key, 0 model tokens) and shows it
  numbered, with price per 1M tokens when the API publishes it
  (OpenRouter does) and a `← actual` marker. No hardcoded lists
  that rot: what you see is what your key can use.
- `/model <word>` filters (e.g. `/model flash`, `/model deepseek`,
  `/model free`); over 50 matches it shows 50 and asks for a filter.
- `/model <number>` or `/model <exact-id>` switches the daily
  model; `/model fuerte <number|id>` switches the strong one.
  Natural language works too (Spanish): "qué modelos hay",
  "cambia el modelo a X", "modelo actual".
- The switch applies **live, no restart**, and persists to
  `chase.env` (`CHASE_MODEL_CHEAP` / `CHASE_MODEL_STRONG`),
  preserving the rest of the file and its keys (0600). The last
  numbered list is cached next to the ledger (`model-list.json`),
  so numbers work in the next message or on Telegram too.
- With no API configured it guides you to `chase setup` instead of
  failing. If the API does not answer, it declares the error and
  changes nothing.

Works the same for OpenRouter, 7API and any OpenAI-compatible
provider configured in setup, in terminal, desktop, Telegram and
WhatsApp, because it lives in the agent's message flow.

## Evidence

- New tests `TestModelCommandListFilterSwitchPersist` and
  `TestModelCommandNoAPI` (fake catalog with auth and pricing:
  list, filter, switch by number and ID, strong, persist without
  touching the key, natural language) green on the server, with
  clean `go vet` in model/envfile/agent.
- Real terminal-chat smoke against a local catalog: `/model`
  listed 2 models with prices, `/model 1` switched and saved to
  `chase.env`, `modelo actual` confirmed the new daily model.
  0 tokens.
