# Chase 0.22.4 — Switch API/model in one tap + local algorithms

[Español](version-0.22.4.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Switch provider and model with no commands (M-328):** if
  the API fails, you are no longer trapped. In natural
  language (terminal and Telegram): "qué modelo estás usando"
  states the active provider/model; "cambia de modelo",
  "cambia de proveedor" and "la API falló, cambia" give
  numbered options showing which already have a key
  configured, and you reply with just the number. "Usa el
  proveedor groq" switches directly. The desktop has a visible
  provider/model selector with active state and a "Probar
  conexión" (test connection) button. Everything applies
  live, no restart, and persists. Keys are never pasted in
  chat: only the variable name where they live is shown.
  Guide: [cambiar-proveedor-modelo.en.md](cambiar-proveedor-modelo.en.md).
- **Automatic fallback with a clear notice (M-328):** if the
  main provider/model fails (timeout, 401/403/429/5xx), Chase
  retries on its own with the next configured one or the local
  model and tells you what failed and who answered, without
  losing your message. If the whole chain fails, the error
  carries the one-tap exit ("cambia de proveedor").
- **Sober startup and desktop (Lucas's correction):** no
  repeated photo spam in terminal, desktop or icons; the
  official photo lives once in the repo and page. What matters
  is how powerful Chase is.
- **Local algorithms from scratch (M-328):**
  `internal/algoritmos` package, pure standard library, ideas
  from TheAlgorithms/Go (MIT) implemented from scratch with
  tests: Aho-Corasick, Dijkstra, Levenshtein and an LRU cache,
  in natural language at 0 tokens. Guide:
  [algoritmos-locales.en.md](algoritmos-locales.en.md).
- **No premium:** the free version stays complete and functional.
