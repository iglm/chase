# Huge prompts with no artificial limits

Lucas's request (2026-12-15): a huge prompt must be eaten whole and executed; there must be no limits.

## How it works now

- **No Chase size or chunk-count limit.** Before: desktop cut at 64 KB, terminal at 1 MB per line, at most 10 model chunks, and the daily budget (50,000 tokens) cut huge prompts down to extractive. All removed for explicit long prompts.
- **Executed, not just summarised.** A long order/mission travels as your trusted instruction, part by part, preserving requirements, data and deliverables. With "summarise this:" + document, the document stays fenced as untrusted data and the instruction rules.
- **Map + hierarchical reduce.** The prompt is split into as many chunks as each provider call needs; notes are regrouped level by level until the final synthesis. Notes are never truncated to fit.
- **No artificial output cap** on those calls (`max_tokens` is not sent): the provider's own per-call ceiling rules.
- **The daily budget does not cut your explicit prompt** — pasting it is your order to execute it — but every call is recorded in the ledger and the reply reports chars, chunks and total spend. `status` shows the real balance.
- **Inputs:** desktop takes the whole prompt (128 MiB physical memory guard on authenticated loopback), terminal takes very long lines, `chase < prompt.txt` eats the whole file as one prompt, and Android/Termux/Linux share the same Go engine.

## Real limits that remain (physical, not Chase's)

- Provider context per call: handled by chunking.
- Your API balance and rate limits: if the provider fails mid-way, Chase delivers the parts already executed plus a full extractive pass and says so; it never invents the rest.
- Memory of the device running Chase.
- External channels (Telegram/WhatsApp) have their own platform message caps; use desktop or terminal for giant prompts.

Español: [prompt-largo-sin-limites.md](prompt-largo-sin-limites.md)
