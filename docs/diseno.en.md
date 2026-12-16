# Design: Chase, token-light agent

[Español](diseno.md) · [English](diseno.en.md)

## Problem

A heavy personal agent burns tokens because every turn drags along
history, the skill catalog, tool descriptions and old results. Cost
grows with the conversation, not with the question's difficulty.

## Principle

The model is the last resort, not the first step. Order per turn:

1. **Deterministic router** (0 tokens): time, date, budget, help,
   memory search.
2. **Cerebro memory**: Markdown files (index <10 KB, topics,
   dailies, handoff, letter). BM25 search returns snippets, never
   whole files or history.
3. **Packer**: minimal prompt under a hard input budget (default
   2000 tokens) and a fixed max output (500).
4. **Tiered models**: cheap for daily turns; strong only with an
   explicit flag.
5. **Ledger**: every call is recorded; when the day exhausts its
   budget (default 50000), the agent refuses and stays in
   deterministic mode. Fail-closed, never surprise spend.

## Why Go?

Single dependency-free binary, millisecond startup, low memory,
simple concurrency for channels, and already the house companion
language. Rust would give the same with more development friction;
Python drags an interpreter and packages. For an agent living on a
small server answering messages, Go is the sweet spot. Token
lightness, note, does not come from the language: it comes from the
router, snippet memory and the budget. Go only makes the process
light too.

## Memory: the cerebro model

Same as the public cerebro repo: short `MEMORY.md` index, detail in
`memory/topics/`, dailies `memory/YYYY-MM-DD.md`,
`handoff_latest.md` for handover and `letter_to_future.md` for
continuity. Memory syncs via Git across instances with a lock; the
agent only reads snippets. Writing memory is an approved tool, not
an automatic model side effect.

## Skills and tools

One-line index per skill (~15 tokens). A skill body loads only when
its trigger matches the message and fits the budget. Allowlisted
tools; writes and execution ask for scoped approval. No giant
catalog per turn.

## Missing (v0.2+)

WhatsApp/Telegram channels, approved tools, extractive session
compaction, prefix caching where the provider supports it, and a
tokens-per-question-type benchmark.

## Recommended provider: OpenRouter

The client is OpenAI-compatible and suggests OpenRouter
(`https://openrouter.ai/api/v1`) with the daily model
`openrouter/auto`; official platform APIs or a local model also
work, and Chase does not recommend grey-area platforms. The key
is read only from the environment (`OPENROUTER_API_KEY`, with
`CHASE_API_KEY` as fallback) and is never stored in files, repos
or chat. `CHASE_API_BASE`, `CHASE_MODEL_CHEAP` and
`CHASE_MODEL_STRONG` switch provider or models without code
changes. With no key in the environment, the agent calls no model:
it answers in deterministic + memory mode. The `-dry` test shows
the prompt and estimate without spending balance.
