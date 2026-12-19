# Historical compatible-catalog probe: which models answered (2026-12-15)

> **Historical document.** Catalog probe from its date, kept as evidence; current models and prices are read live and in [panel-llm-mensual.en.md](panel-llm-mensual.en.md).

[Español](sonda-catalogo-historica.md)

> Historical measurement record, not a provider recommendation.
> For new installs Chase suggests **OpenRouter** (recommended),
> each platform's **official API**, or local runtimes. An
> already-configured compatible setup keeps working silently,
> without being featured in setup, Android, the README or these
> docs. See [proveedores.en.md](proveedores.en.md).

Cheap probe of all 44 models in the live `/v1/models` catalog: one
minimal call per model (`Reply only: OK`, `max_tokens=64`,
`reasoning_effort=low`, temperature 0) plus one retry on 502/503.
Raw data: `benchmarks/chase-vs-hermes-2026-12-15/sonda-catalogo.csv`.

## Result

| Class | N | Models |
|---|---:|---|
| Works clean | 21 | claude-haiku-5-5 (slow: 28.4 s), claude-opus-5-5, claude-opus-5-5-max (19.3 s), deepseek-v4.1-flash-1017-abliterated, deepseek-v4.1-flash-1017-abliterated-fast, deepseek-v4.1-flash-1214-abliterated, glm-5.3, glm-5.3-abliterated, glm-5.3-flash, gpt-5.5, gpt-5.6-luna, gpt-5.6-sol, gpt-6-luna, gpt-6-sol, gpt-6.1-sol, gpt-6.2-astra, gpt-6.3-astra, grok-4.6, grok-4.7, kimi-k3, kimi-k3.1-pro |
| Works but inflates context | 6 | gemini-4-neon (6,924 input tokens), glm-5.3-flash-uncensored (14,033), glm-5.3-uncensored (14,348), gpt-5.6-terra (3,475), gpt-6-astra (4,133), gpt-6.2-sol (5,082). The route injects a huge hidden prompt: discarded for Chase. |
| Empty from reasoning | 2 | deepseek-v4-flash-0731 and glm-5.2 burned all 64 output tokens reasoning (`finish_reason=length`, empty content). With `max_tokens=500` deepseek-v4-flash-0731 does answer: useful only with a wide cap. |
| Unavailable | 15 | 503: claude-fable-5-2, claude-opus-4-6/4-7/4-8, deepseek-v4.1-flash, deepseek-v4.1-flash-1017, gemini-4-argon, grok-4.5. 403 "currently unavailable": claude-opus-5, deepseek-v4.1-flash-1017-hq, mimo-v2.6-flash, mimo-v2.6-pro. 429/422 busy: claude-sonnet-5, gemini-4-carbon. Different format: claude-sonnet-5-5. |

## Why it works in one agent and not another

No magic: the measured catalog was an aggregator with different routes per model.

1. **Different API format.** `claude-sonnet-5-5` rejects
   `/v1/chat/completions` (400 `unsupported_api_format`): it only
   accepts Anthropic-format `/v1/messages`. An agent speaking
   Anthropic can use it; an OpenAI-compatible one cannot. Even in
   its own format it returned 429.
2. **Output cap.** Chase asks for at most 500 tokens with low
   reasoning; Hermes asks for thousands and sends tools. A reasoning
   model with a short cap returns empty in Chase and answers in
   Hermes (deepseek-v4-flash-0731: empty at 64, OK at 500 in both
   shapes).
3. **Route-inflated context.** Some routes inject hidden prompts of
   3,500 to 14,348 tokens. In Hermes that hides inside its 15,501
   tokens; in Chase it breaks the budget and shows.
4. **Route and moment availability.** 503/403/429 come from the
   upstream provider, not the agent: deepseek-v4.1-flash and
   mimo-v2.6-flash failed identically in Chase shape, Hermes
   tool shape and minimal shape. Kimi-k3 gave 502 in the previous
   probe and OK in this one: intermittence, not incompatibility.
5. **Parameters.** Temperature, `reasoning_effort`, `max_tokens`
   vs `max_completion_tokens` and tools change which route accepts
   the request; that is why Chase retries the dialect on 400 and
   treats empty/truncation as a retryable failure.

## Chain left after the probe (historical)

Daily: `glm-5.3-flash` (clean, 22 input tokens, 1.95 s,
US$0.025/M). Automatic fallback:
`deepseek-v4-flash-0731 → deepseek-v4.1-flash` (kimi-k3.1-pro left after the head-to-head: 11/25 HTTP 503).
`mimo-v2.6-flash` is out (403 in every shape) and
`deepseek-v4.1-flash` drops from daily to last fallback while it
stays on 503. An owner list via `CHASE_FALLBACK_MODELS` always wins.

Repeat a probe like this when the measured catalog changes: being listed in
`/v1/models` does not guarantee the model answers.

## Tier reading from that probe (historical, not a current recommendation)

- **Daily: `glm-5.3-flash`.** Clean, fast and cheap; frequent work
  never reaches the model at all.
- **Strong/frontier: `gpt-6.3-astra`** (default for
  `CHASE_MODEL_STRONG`, only when the strong tier is requested). It
  answered clean without inflating context (21 input tokens) and was
  correct on the classification task. Because Chase packs few
  tokens, the expensive model is used sparingly and delivers
  frontier quality at pocket cost.
- **Strong alternative: `claude-opus-5-5`** (clean, 2.34 s). Avoid
  its `-max` variant for daily use: 19.3 s.
- **Discarded even though they work:** context-inflating routes
  (gemini-4-neon, *-uncensored, gpt-5.6-terra, gpt-6-astra,
  gpt-6.2-sol), slow ones (claude-haiku-5-5, 28.4 s) and
  abliterated/uncensored variants as defaults, unverified quality.

## Serious head-to-head (2026-12-15, US$1 cap)

The 4 candidates against the 25 multi-step tasks Chase failed
offline (exact prompt, temperature 0, low reasoning,
`max_tokens=1500`, one repetition). Estimated cost US$0.109368 of
the authorized US$1 (balance US$9.2747 → US$9.1637 with concurrent
use). Raw data and reproducible harness:
`benchmarks/cara-a-cara-modelos-2026-12-15/`. Scoring verified by a
different agent: the original parser punished space thousands
separators, Unicode minus and LaTeX separators; fixed and re-scored
without spending API (Claude went from 15/25 to 24/25: it was not
failing math, it was failing format).

| Model | Correct | Values | Input/output tokens | Cost US$ | US$/correct | Median latency | Empty/errors |
|---|---:|---:|---:|---:|---:|---:|---:|
| gpt-6.3-astra | 25/25 | 97/97 | 115,982 / 13,785 | 0.084349 | 0.003374 | 9.45 s | 0/0 |
| claude-opus-5-5 | 24/25 | 93/97 | 8,698 / 21,871 | 0.021398 | 0.000892 | 23.63 s | 1/0 |
| glm-5.3-flash | 21/25 | 83/97 | 4,164 / 9,758 | 0.000348 | 0.000017 | 5.55 s | 2/0 |
| kimi-k3.1-pro | 13/25 | 51/97 | 3,740 / 7,170 | 0.003273 | 0.000252 | 6.87 s | 12/11 |

Honest reading:

- **Astra confirms the strong tier**: the only 25/25, and it solved
  FIN-06, where the other three burned their output reasoning and
  returned empty. But its route inflates input to 3,598–6,244
  tokens per call (median 3,646) for the same prompt that costs the
  others 161–350: 89% of its cost is hidden input. It stays pocket
  money (US$0.003374 per correct serious task) only because it is
  used sparingly and explicitly; never daily.
- **Opus is a real strong alternative**: 24/25 (100% of answered)
  and 3.8× cheaper per correct than Astra, but slow (23.63 s
  median) and also empty on FIN-06.
- **GLM stays daily**: 21/25, fastest, ~200× cheaper per correct
  than Astra; its 2 truncation empties already fall through to the
  automatic fallback.
- **Kimi leaves the fallback chain**: 13/13 of answered correct,
  but 11/25 returned HTTP 503 after retries. A fallback unavailable
  44% of the time is no fallback. New chain:
  `deepseek-v4-flash-0731 → deepseek-v4.1-flash`.
