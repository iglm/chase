# Hardening — the second-opinion list

[Español](endurecimiento.md) · [English](endurecimiento.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase was born to spend almost nothing: deterministic router
(0 tokens), cerebro memory by snippets, hard budget with ledger,
autonomous without a server or GemBridge (those are optional),
natural language with no commands to learn. This list hardens
that essence; it does not inflate it. Every improvement passes
the same test: does it save or protect tokens, work without a
server, and get used by speaking naturally? If not, it stays out.

## What was applied

| Flagged risk | Fix in Chase |
|---|---|
| Concurrent writes / corrupt state | `internal/statefile`: atomic writes (temp + rename, 0600) and cross-process file locks; session, ledger and access use them |
| Ledger not split by chat | Entries may carry `chat` and `workspace`; today's total per chat, never storing question text |
| Old schema breaks new binary | `schema_version` in state files and non-destructive automatic migration from the previous format |
| Indirect injection in web/PDF/memory | Quoted content enters as **untrusted data, never instructions**; disguised orders inside a page are ignored as instructions |
| Shell-less cron with parameters | Payload validation: a job cannot schedule another job, no `../`, fetch only to public URLs (anti-SSRF) |
| Telegram pairing / WhatsApp replay | Pairing attempt limit per ID with expiry; timestamp window and deduplication on the webhook |
| Retry chains burn time/credit | Short backoff between fallbacks and per-provider circuit breaker; 400 does not walk the chain |
| Memory drift | Type/freshness weighting: index and topics outweigh old daily notes; per-file size cap |
| Ambiguous references ("and that?") | Last-artifacts registry per thread: last link, PDF, task and cron, at 0 tokens |
| Long PDF blows the budget | Staged reader `internal/pdfread`: card first (pages/size/text or scanned), chunks with page numbers, BM25 search, only relevant snippets reach the model; scanned without OCR is declared, never invented |
| Noise before chunking | Repeated header/footer and page-number filter before splitting long text |
| Install without diagnosis | `chase setup` explains errors in plain language (rejected key, missing model, no network, balance) and leaves a 5-second smoke test + `doctor` |
| Opaque budget/privacy | "how much have I spent today?" and "what do you store from this chat?" answer from the local ledger, 0 tokens |
| Output always at the cap | Light profiles: "briefly", "as a list", "cite sources" adjust the output cap |

## What did not change (the essence)

- Frequent things still cost 0 tokens; open questions run under a
  closed per-turn and per-day budget, failing closed.
- Without a server and without GemBridge Chase stays complete;
  GemBridge and Gemini are optional hands for big tasks.
- No commands to learn: natural intent on Telegram, WhatsApp,
  CLI and APK.
- No new dependencies: Go, standard library, one binary.
- Installers/APK are not rebuilt on every change; packaging
  happens per stable version.

## Honest limits

- A scanned PDF with no text layer needs external OCR; Chase
  declares it instead of hallucinating.
- On Android without a server, the OS may kill background
  processes: Telegram/cron depend on the app staying alive or a
  machine being on.
- Extractive compaction without a model can lose nuance; the
  short thread and last artifacts reduce re-asking, not eliminate it.

Provider: the recommended preset is **OpenRouter** (or an official/local API; no grey-area platforms). Google Gemini (official free tier, AI Studio key) is only a configurable option in `chase setup` or via `GEMINI_API_KEY`; it joins as fallback, respecting limits, never rotating keys or evading quotas.

## System/user fencing, truncation and fallback chain (2026-12-15)

- **Separate roles:** trusted instructions travel in the `system`
  role; the user question and quoted data (web, PDF, memory,
  thread, long-text notes) travel in the `user` role, with data
  inside `<<<DATOS-NO-CONFIABLES-<nonce>>>` fences whose nonce is
  random per call. Fenced content cannot forge its own closing
  fence, and role/chat-template markers inside are neutralized.
  Owner skills are trusted configuration and go in `system`.
  Applies to chat, web research, PDF and long text.
- **Truncation = retryable failure:** `finish_reason=length`,
  empty or filtered content is no longer delivered as an answer:
  the chain automatically falls to the next model. If none
  answers completely, Chase delivers sources/fragments or an
  extractive summary, never a cut-off reply as if it were fine.
  Truncation does not trip the circuit breaker (it depends on
  the prompt, not endpoint health).
- **Automatic chain to the next cheaper model:** if the current
  model fails (network, key, rate limit, 5xx, model not found,
  truncation, empty), Chase tries the next in the chain, and so
  on up to 5 attempts, with short backoff and circuit breaker.
  Order: primary → official free Gemini if the owner set
  `GEMINI_API_KEY` → same-API fallback models
  (`CHASE_FALLBACK_MODELS`, cheapest first) → other APIs
  (`CHASE_FALLBACKS`). With no fallback configuration on the
  legacy existing base, the built-in chain applies:
  `deepseek-v4-flash-0731 → deepseek-v4.1-flash`
  (verified in that provider's `/models` listing on 2026-12-15);
  `CHASE_FALLBACK_MODELS=none` disables it and an owner list wins.
  A 400 naming `reasoning_effort` or `max_tokens` retries the
  same endpoint in its dialect before falling to the next model;
  a generic 400 still does not burn the chain.
