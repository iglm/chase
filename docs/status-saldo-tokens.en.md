# Detailed status: API balance and tokens by model

[Español](status-saldo-tokens.md)

Typing `status` (or `/status`) shows, at 0 model tokens:

- The provider in use, daily model, strong model when configured,
  the automatic fallback chain and the last model that answered.
- **Live API balance** for that provider when it exposes a
  balance endpoint to a normal key: a legacy existing provider (`GET /v1/balance`,
  account balance plus the daily model's rate), OpenRouter
  (`GET /api/v1/auth/key`, that key's spend and cap/remaining
  when a cap is set; total account balance needs a management
  key and is labeled as such), DeepSeek (`GET /user/balance`),
  and gateways offering OpenRouter-style `/credits`. Read-only,
  short timeout, 60-second cache; the key is never shown.
- Providers with no balance endpoint (OpenAI, Google Gemini,
  local Ollama/LM Studio/9Router/OmniRoute/LiteLLM, ...) say so
  plainly; a balance is never invented. If the query fails, the
  error is shown and measured local spend still follows.
- **Today's tokens, detailed**: total against the daily budget
  and how much is left, input, output, model calls, 0-token
  turns vs model turns, and the **per-model breakdown** (input +
  output tokens and call count each). Locally estimated usage
  (API reported none) is declared separately.
- Estimated cost today when a real rate exists: the provider's reported
  rate for the daily model, or your
  `CHASE_PRICE_IN_PER_MTOK` / `CHASE_PRICE_OUT_PER_MTOK` prices.
- Last 7 days and all-time ledger totals, memory, GemBridge,
  web, social and cron, as before.

`CHASE_STATUS_BALANCE=off` disables the live query and keeps
status 100% local. Chase still depends on no server, GemBridge
or Gemini: offline, status answers with the local detail and
declares it could not query the balance.
