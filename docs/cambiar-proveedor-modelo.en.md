# Switching provider and model in Chase (no commands)

[Español](cambiar-proveedor-modelo.md) · [English](cambiar-proveedor-modelo.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Since 0.22.4 (M-328), a failing API no longer traps you:
switch provider or model in plain words, in one tap, without
restarting or learning commands. Same in terminal, Telegram
and desktop.

## In natural language

- **"qué modelo estás usando"** (which model are you using) —
  active provider, daily and strong models, fallback chain
  and who answered last.
- **"cambia de modelo"** / **"usa otro modelo"** — numbered
  list of your API's models with prices; reply with just the
  number ("2") and it goes live.
- **"cambia de proveedor"** / **"usa otro proveedor"** /
  **"la API falló, cambia"** — numbered provider list with
  real state: active, ready (key already configured), local
  with no key, or missing key in a named variable. Reply with
  the number and Chase switches, persists and tests the
  connection.
- **"usa el proveedor groq"** / **"cambia a openrouter"** —
  direct switch by name.
- **"prueba la api"** — probes the active provider's catalog
  at 0 tokens and reports how many models it offers.

The bare-number reply works for 10 minutes after a list;
outside that, a lone number stays ordinary conversation.

## On the desktop

The sidebar carries the **Proveedor y modelo** selector:
active state, provider dropdown (showing which are ready),
daily-model dropdown, and "Cambiar proveedor", "Cambiar
modelo" and "Probar conexión" buttons. Applies without
restarting the desktop.

## Automatic fallback with a notice

If the main provider/model fails (timeout, 401, 403, 429,
5xx, model not found), Chase retries on its own with the next
in your configured chain — another model, another API or the
local model — and the reply carries the notice: what failed,
who answered and how to switch in one tap. Your message is
not lost. If the whole chain fails, the error also carries
the exit ("cambia de proveedor") instead of a bare code.

## Keys: never in chat

Each provider uses its own variable (`OPENROUTER_API_KEY`,
`GROQ_API_KEY`, `GEMINI_API_KEY`, …) in your `chase.env`. On
switch, the key comes from that provider's variable: a key is
never carried to another host. Chase only names the variable;
if it is missing, it tells you which one to set (or run
`chase setup`) and offers the providers already ready. Never
paste a key in chat.
