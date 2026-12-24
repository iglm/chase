# Chase 0.61 — Auxiliares OpenRouter en un paso (M-437)

Poner la API de OpenRouter basta. Chase descubre el catálogo completo
(`output_modalities=all`), propone por clase la opción barata que
sirve, la equilibrada y la calidad, y con `/model auxiliares activar`
deja el paquete equilibrado configurado para embeddings, rerank,
decisión, transcripción, voz, imagen, generación de video, visión,
video y decisión de audio, según lo que el catálogo publique.

- Sin API, con la API caída o sin saldo, Chase sigue en modo local y
  declara el límite. OpenRouter nunca es dependencia obligatoria.
- Tope mensual declarado: US$5 para auxiliares
  (`CHASE_AUX_MAX_USD_MES`; por clase
  `CHASE_MODEL_<CLASE>_MAX_USD_MES`; 0 explícito = sin tope).
- Registro auditable por llamada en `~/.chase/aux-audit.jsonl`
  (clase, modelo, tokens, costo reportado o -1 si la API no lo
  reporta, latencia y resultado; nunca texto ni claves).
- Datos sensibles (credenciales, caso Luisa, salud, derecho) nunca
  salen a un auxiliar; la puerta bloquea solo esa llamada y Chase
  sigue en modo local.
- Rutas gratuitas marcadas temporales: pueden limitarse o
  desaparecer y nunca son la base del funcionamiento.
- Endpoints verificados contra el catálogo real de OpenRouter el
  2026-12-24 (810 modelos): embeddings `/embeddings`, rerank
  `/rerank`, decisión `/decisions`, transcripción
  `/audio/transcriptions`, voz `/audio/speech`, imagen `/images`
  en OpenRouter (`/images/generations` en APIs compatibles) y
  video `/videos` asíncrono declarado como trabajo, no como enlace.
- Lo local sigue primero y el modelo principal lleva el contexto;
  los auxiliares entran solo en puntos cerrados.

## Modelos locales descargables por clase (ampliación de Lucas)

Las mismas clases pueden correr en el equipo de la persona cuando el
hardware alcanza, sin depender de OpenRouter ni gastar saldo. Nada
viene precargado: cada modelo se descarga solo con confirmación,
desde Hugging Face, reanudable, con licencia comercial verificada,
tamaño exacto y SHA-256 comprobado antes de usarse. Motores
externos opcionales (llama.cpp, whisper.cpp, Piper, ONNX), nunca
CGO dentro del binario Go.

- Embeddings: Nomic Embed Text v1.5 Q4_K_M (84 MB, Apache-2.0,
  RAM 1 GB+) con llama.cpp; índice versionado por modelo y dimensión.
- Transcripción: Whisper small q5_1 (190 MB, MIT, RAM 1 GB+) con
  whisper.cpp; ideal para audios sensibles o mala conexión.
- Rerank: MS MARCO MiniLM L6 v2 ONNX quint8 (23 MB, Apache-2.0,
  RAM 1 GB+); BM25 local primero y orden relativo, sin umbral fijo.
- Voz: Piper es_ES davefx medium (63 MB, RAM 1 GB+); verificar la
  licencia de la voz antes de redistribuirla.
- Decisión y texto: el modelo local de Chase con su motor propio
  (RAM 2 GB+), solo como herramienta y nunca antes que el modelo
  principal.
- Imagen y generación de video: no listos en local para equipos
  humildes; API opcional con confirmación de costo, declarados así.

Por clase la persona escoge local descargado, OpenRouter con su
API, o apagado (`CHASE_AUX_<CLASE>_MODO=local|openrouter|apagado`).
Lo local va primero cuando sirve.

## Cosecha de la segunda opinión de Gemini (verificada)

Incorporado: doble candado de gasto (tope local + aviso si la llave
de OpenRouter no tiene límite propio, vía `GET /api/v1/key`),
`provider: {data_collection: "deny", zdr: true}` por defecto,
regla dura `#privado`/`privado/` más detector de secretos en vez de
prometer detección mágica de salud/derecho, filtro anti-centinelas
(precio -1 y prompt 0 con cobro por petición nunca son «gratis»),
rerank por orden relativo sin umbral, índice de embeddings
versionado, bitácora sin contenido crudo, rutas `:free` temporales,
sin reintentos ciegos en endpoints caros o asíncronos, y decisión y
video configurados pero apagados por defecto hasta demostrar valor
en un lote medible. Descartado: congelar del todo decisión y video
(la orden de Lucas es que poner la API baste para las clases según
soporte real; quedan con interruptor) y la activación solo justo a
tiempo sin paquete (queda el paquete en un paso que Lucas pidió,
con lo no demostrado apagado).
