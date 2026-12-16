# Visible thoughts (reasoning)

Owner order, 2026-12-16: "I like it to show me the reasoning so
one can see the thoughts." Chase shows its thoughts at the end of
every reply — Telegram, desktop, terminal and WhatsApp — in a
separate block that never mixes into the answer itself:

```text
Chase's normal answer.

🧠 Pensamientos
• Así lo pensé: le pregunté al modelo de IA.
• Modelo: modelo@proveedor.
• Tokens del modelo: entrada 120, salida 45.
• Pensamiento del modelo:
<reasoning the model returned, when it returned any>
```

## What is shown

- **The turn's route** in plain language: local tool, memory, web
  with sources, AI model, optional external hand (GemBridge), or
  local rules with no model.
- **Model and tokens** when the model took part.
- **The model's own thought** when the provider returns it:
  `reasoning_content` field (DeepSeek, local llama.cpp),
  `reasoning` field (OpenRouter), or a local model's
  `<think>…</think>` block, lifted out of the answer so the answer
  stays clean. If the provider returns no reasoning, Chase does
  not invent it: only the route is shown.

## Honest limits

- Thoughts are capped at 1500 characters so the chat is not
  flooded, and any secret a model echoes back (keys, tokens) is
  redacted before display.
- The block is not stored in the conversation thread: it never
  pollutes later turns' context.
- For this block only, this supersedes the old silent internal
  route: the answer body stays clean, with no route narration;
  thoughts live in their own marked section.

## Turning it off or on

In natural language, in any channel:

- "oculta tu razonamiento" (hide your reasoning) — stops showing.
- "muestra tu razonamiento" (show your reasoning) — shows again.

The preference is stored next to the ledger
(`reasoning-pref.json`) so every channel on the machine agrees.
It can also be pinned by environment with
`CHASE_SHOW_REASONING=0` (hidden) or `=1` (visible); the
environment variable wins over the stored preference.
Default: **visible**.
