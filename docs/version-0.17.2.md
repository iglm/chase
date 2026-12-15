# Chase 0.17.2 — selector de modelos de OpenRouter en `chase setup`

[English](version-0.17.2.en.md)

- Al escoger **OpenRouter** en el instalador guiado, Chase ahora
  pregunta qué modelos quieres, como pidió Lucas tras probarlo en
  Windows: primero el **modelo diario** (Enter =
  `openrouter/auto`, o DeepSeek V4.1 Flash, Gemini 3.5 Flash,
  GPT-4o mini, Claude Haiku 5.5, u otro ID exacto del catálogo)
  y luego el **modelo fuerte opcional** (Enter = omitir, o
  DeepSeek V4 Pro, Claude Sonnet 5.5, Gemini 2.5 Pro, GPT-5.5,
  u otro ID exacto).
- Sin fricción nueva: la URL sigue automática, solo pegas tu
  clave, y con dos Enter queda igual que antes
  (`openrouter/auto`, sin modelo fuerte).
- Lo escogido se guarda en `CHASE_MODEL_CHEAP` /
  `CHASE_MODEL_STRONG` de tu `chase.env`.
- Actualiza con `/update` o repite el instalador de tu sistema.
