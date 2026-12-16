# Chase 0.22.0 — Integración grande: swarm, filita, cola inteligente, offline de campo

[English](version-0.22.0.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Arreglo modelo local en Telegram (M-289):** rutas absolutas del
  motor y del modelo; ya no falla «descárgalo» por resolver la
  ruta relativa contra su propia carpeta.
- **Pensamientos visibles (M-290):** bloque 🧠 con el reasoning
  del modelo, apagable diciendo «oculta tu razonamiento».
- **Auxiliares locales (M-291/M-292):** texto, decisiones,
  embeddings y rerank corren en tu equipo con el motor propio;
  definición y tabla de las 11 clases documentadas.
- **Swarm y subagentes (M-296/M-299):** varias herramientas a la
  vez, subagentes con roles y enjambre que se activa solo según
  la tarea, informando el despliegue. Presupuesto comprobado
  antes de gastar; lo consecuente vuelve para confirmación.
- **Filita tipo persona (M-300):** si mandas otra tarea mientras
  Chase trabaja, acusa recibo con tu puesto en la fila y sigue
  en orden; lo rápido local se resuelve sin parar el proceso.
- **Cadena firmada (M-301):** `internal/chainlog`, identidad
  did:key y anclaje OpenTimestamps opcional. Sin NFT ni token.
- **60 herramientas locales nuevas (M-304):** hogar, campo,
  negocio, datos, texto, código, tiempo, finanzas, educación,
  viajes, seguridad y energía. Deterministas, 0 tokens.
- **Cola inteligente (M-311):** urgente primero, pausada se
  reanuda, quien desbloquea va antes aunque sea grande, luego
  fácil S→M→L. Di «plan de la cola».
- **Offline de campo (M-315):** di «prepárame para offline» y el
  modelo local queda como reserva sin tocar tu API: con internet
  responde tu API (con su cadena de fallback, incluida tu
  pasarela local 9Router/OmniRoute si la configuraste) y sin
  señal responde el modelo local. Si dices que no, no insiste.
