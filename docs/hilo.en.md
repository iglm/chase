# Short conversation thread (without token burn)

[Español](hilo.md) · [English](hilo.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase follows each chat's thread without loading full history,
which is what makes heavy agents burn tokens.

## How it works

- **Per chat**: Telegram uses `telegram:<chat>`, WhatsApp
  `whatsapp:<number>`. One chat never sees another's thread.
- **Last 6 turns** verbatim, each capped at 500 characters.
- **Deterministic compaction**: older turns fold into an extractive
  summary (one line per exchange, 1200-char cap) computed by
  scripts, **0 model tokens**. No paying a model to summarize.
- **References**: last link and last topic kept; "and that?",
  "summarize it", "that link", "how much was it?" resolve against
  the thread and expand the memory search.
- **Bounded prompt**: the thread block caps at 2400 characters
  (~600 tokens worst case, usually far less) and counts against
  the same input budget; memory snippets yield before the thread.
- **Persistence**: `sessions.json` (0600) next to the ledger, max
  50 sessions, 48 h expiry. Conversation never enters the cerebro:
  thread is not permanent memory.

## Commands (0 tokens)

- `¿de qué hablamos?` or `/hilo` — current thread summary.
- `nuevo hilo` or `/nuevo` — forget the thread, start fresh.
