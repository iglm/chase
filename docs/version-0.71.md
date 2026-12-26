# Chase 0.71 — notas de versión

Fecha: 2026-12-26. Reparación pedida por Lucas en vivo (misión M-627): Chase descargó Granite 3.1 8B pero no mostró progreso, repitió la oferta ante «como vam», no descargó los auxiliares locales y el estado se contradecía.

## Novedades principales

- **Híbrido local + API paga:** instalar el modelo local ya no borra tu API. Lo diario corre con el modelo local a 0 costo y privado; la API paga queda como modelo fuerte (solo cuando se pide) y primer respaldo si el local falla, con el gasto medido en el registro. Se persiste con `CHASE_HYBRID=local-api` y `/status` declara el modo.
- **Auxiliares locales propios:** junto al modelo principal baja el paquete auxiliar (~360 MB): embeddings Nomic Embed Text v1.5 (84 MB), transcripción Whisper small (190 MB), voz Piper es_ES davefx (63 MB) y rerank MS MARCO MiniLM (23 MB), en la carpeta `auxiliares/`. Embeddings arranca en su propio motor llama.cpp; transcripción, voz y rerank quedan descargados para sus motores locales (whisper.cpp, Piper, ONNX). Comando nuevo: «descarga los auxiliares locales». Las líneas de entorno ya no apuntan texto/decisión/embeddings al modelo principal disfrazado de auxiliar.
- **Descarga con progreso real:** «como vam», «como va», «cuanto falta» y variantes responden el estado real (porcentaje, MB, velocidad, estimación y hace cuánto se actualizó), sin pasar por el modelo. Estado atómico, respaldo desde los bytes reales del archivo parcial, un segundo «descárgalo» no arranca otra descarga, latido cada minuto con progreso y plazo propio de 6 horas para descargas de varios GB. «ok» con oferta pendiente descarga por ruta determinista.
- **Estado honesto:** `/status` muestra modo híbrido, paquete auxiliar medido en disco y sonda del motor local sobre la base viva del cliente, sin contradecirse.

## Límites honestos

- Transcripción, voz y rerank locales necesitan sus motores externos (whisper.cpp, Piper, ONNX Runtime); los modelos quedan descargados y declarados, el motor no se finge.
- Visión e imagen/video locales siguen sin prometer en PC humilde: API opcional.
- Firma Ed25519 de releases sigue sin clave del dueño; releases sin firma, declarado.
- Prueba física en HP, teléfono, Windows, macOS y USB sigue pendiente del dueño; CI/QEMU no sustituyen hardware real.
