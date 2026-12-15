# Chase 0.17.2 — OpenRouter model selector in `chase setup`

[Español](version-0.17.2.md)

- When you pick **OpenRouter** in the guided installer, Chase now
  asks which models you want, as Lucas requested after testing on
  Windows: first the **daily model** (Enter = `openrouter/auto`,
  or DeepSeek V4.1 Flash, Gemini 3.5 Flash, GPT-4o mini, Claude
  Haiku 5.5, or any exact catalog ID), then the **optional strong
  model** (Enter = skip, or DeepSeek V4 Pro, Claude Sonnet 5.5,
  Gemini 2.5 Pro, GPT-5.5, or any exact ID).
- No new friction: the URL stays automatic, you only paste your
  key, and two Enters keep the previous behavior
  (`openrouter/auto`, no strong model).
- Your picks are saved as `CHASE_MODEL_CHEAP` /
  `CHASE_MODEL_STRONG` in your `chase.env`.
- Update with `/update` or re-run your system's installer.
