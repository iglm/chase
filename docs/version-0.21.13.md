# Chase 0.21.13 — Paneo OpenRouter: auxiliares de verdad

[English](version-0.21.13.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- Catálogo OpenRouter completo (`output_modalities=all`, 774
  modelos el 2026-12-16): decisiones, voz, transcripción,
  embeddings, rerank, imagen y video ya no quedan invisibles.
- Clasificación por modalidades/endpoints publicados; generación
  de video separada de entender video.
- Modelos de decisiones por `/decisions` con respuesta tipada y
  probabilidad; clasificar usa esa ruta si hay modelo dedicado.
- Ranking: pago barato estable sobre gratis/batch/alias/preview y
  especialistas de una sola tarea; multilingüe declarado suma.
- `chase setup` sugiere el paquete auxiliar por clase con precio
  de hoy (Enter acepta, «n» omite). Sin API, Chase sigue local.
- Paneo completo: [openrouter-modelos-auxiliares.md](openrouter-modelos-auxiliares.md).
