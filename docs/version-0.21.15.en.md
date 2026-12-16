# Chase 0.21.15 — Local model from chat, just like the terminal

[Español](version-0.21.15.md)

Author: Lucas Mateo Tabares Franco · MIT License

- Lucas's correction (2026-12-16): from Telegram Chase answered
  with instructions to install Ollama by hand. That is friction:
  chat must do the same as the terminal.
- Now "which local model fits this machine?" in any channel
  (Telegram, desktop, terminal, WhatsApp) checks the machine's
  real RAM, recommends the model tested in Spanish and offers to
  download it itself, without touching your API.
- "download it" or "use a local model" downloads the model and
  Chase's own engine, smoke-tests it, switches live with no
  restart and persists it for the next start. It never tells you
  to install Ollama or external runtimes.
- On Telegram, downloading and switching provider is owner-only;
  approved users may ask for the recommendation.
