# Chase 0.19.5 — OpenRouter recommended, no grey-area platforms

[Español](version-0.19.5.md) · [English](version-0.19.5.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **OpenRouter is the recommended provider** and first in
  `chase setup` and Android Settings: Enter picks it, the URL is
  automatic and you only paste your key.
- Chase suggests **OpenRouter**, each platform's **official API**
  (Google, OpenAI, Groq, Together, DeepSeek, Mistral, xAI), or a
  **local model** on your machine (Ollama, LM Studio, llama.cpp,
  LocalAI, vLLM, Jan, GPT4All).
- **Grey-area platforms are not named or recommended** in setup,
  Android, the README or current documentation.
- An existing compatible configuration **keeps working
  silently** so nothing breaks, under a generic name in status
  and identity; when reconfiguring, the suggestion is to migrate
  to OpenRouter, an official API or a local model.
- Includes the previous batch's auxiliary models by category and
  anticipatory local tools, always with local tools first.
- **Termux fixed:** `chase setup` no longer answers "I don't know
  /data/data/com.termux/... yet". The Termux binary is now static
  linux/arm64 (the Android one received its own path as first
  argument) and Chase also drops that duplicated path if a
  launcher inserts it.
- **Test marathon M-205:** 86 router phrases, 120 local-hands/
  security tasks and 196 CLI/setup/desktop tasks. Fixed market
  list-first phrasing, notes/agenda hijacks, agenda event
  creation, personal questions leaking to web search, typo
  arithmetic, `Downloads/file` paths collapsing to the folder
  (trashing a file no longer trashes the whole folder), `run`
  escaping roots or leaking secrets via cat/grep/cp/mv or path
  scripts, `.envrc/.p12/.pfx` sensitivity, FIFO hangs,
  `.jar/.desktop` opening, `CHASE_DESKTOP_PORT`, and
  `chase version|update|help` plus the `connectors` filter.
  Full suite green on the server after the fixes.
