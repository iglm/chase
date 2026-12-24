# Chase 0.63 — Catálogo local más allá de Qwen, según el equipo (M-441)

Orden de Lucas, 2026-12-24: ampliar el catálogo local más allá de
Qwen según el equipo, incluyendo modelos auxiliares locales tipo
embeddings, tomadores de decisión y demás clases.

## Modelo principal local por escalón

| RAM | Recomendado | Licencia | Español |
|---|---|---|---|
| 2 GB | Qwen2.5 0.5B Q4_K_M | Apache-2.0 | probado 4/5 |
| 4 GB | Qwen2.5 1.5B Q4_K_M | Apache-2.0 | probado 4/5 |
| 5-6 GB | SmolLM2 1.7B / Phi-3.5 mini 3.8B Q4_K_M | Apache-2.0 / MIT | sin probar en Chase, declarado |
| 10-12 GB | Mistral 7B Instruct v0.3 Q4_K_M | Apache-2.0 | sin probar en Chase, declarado |
| 16 GB | Granite 3.1 8B Instruct Q4_K_M | Apache-2.0 | sin probar en Chase, declarado |

Llama (licencia comunitaria) y Gemma (términos propios) no entran
como recomendados automáticos: solo licencias permisivas claras.
El candidato pengsonal sigue bloqueado sin recomendar.

## Auxiliares locales por clase y escalón

| Clase | Mínimo | Equilibrio | Calidad |
|---|---|---|---|
| Embeddings | BGE small EN 384d MIT | Nomic 768d Apache-2.0, E5 small 384d y E5 base 768d multilingües MIT | MXBAI large 1024d Apache-2.0 |
| Rerank | MS MARCO MiniLM Apache-2.0 | — | BGE reranker base MIT |
| Decisión | Qwen2.5 0.5B | Qwen2.5 1.5B | Mistral 7B, salida cerrada validada, nunca antes que el modelo principal |
| Transcripción | Whisper tiny MIT | Whisper base/small MIT | Whisper large-v3-turbo MIT |
| Voz | Piper es_MX x_low | Piper es_ES medium | Kokoro 82M Apache-2.0, español sin probar |
| Visión | no listo declarado | no listo declarado | API opcional |
| Imagen/video | no listo en equipos humildes | API opcional | API opcional |

El índice de embeddings se versiona por model_id y dimensión:
cambiar de modelo no mezcla vectores ni reindexa en silencio.
Todo con tamaño exacto, SHA-256, descarga reanudable y solo tras
confirmación. Nada precargado. La persona escoge por clase entre
local descargado, OpenRouter con su API o apagado, con preferencia
local cuando sirva.

Desfase declarado: M-440 (vitrina e ISO con Chase 0.62) seguía en
curso al publicar 0.63; la ISO queda una versión atrás hasta
reconstruirla con 0.63.

## Trae tu propio modelo, sin puerta de licencia

Carril propio: la persona pega enlace https o ruta local de
cualquier modelo, principal o auxiliar por clase, y Chase lo
descarga o copia sin puerta de licencia, mostrando la licencia
declarada y dejando la decisión a la persona. Seguridad técnica
intacta: tamaño y memoria estimada antes, confirmación previa,
descarga reanudable, SHA-256 cuando la fuente lo dé y aviso si
el equipo no lo aguanta. Así el candidato pengsonal puede usarse
por carril propio aunque siga bloqueado en el catálogo curado.
