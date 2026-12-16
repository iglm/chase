# TurboVec y el companion de Lucas en Chase

Chase sí usa la tecnología de [turbovec](https://github.com/RyanCodrai/turbovec)
(MIT) y, sobre todo, las mejoras del companion propio de
**Lucas Mateo Tabares Franco**,
[iglm/turbovec-companion](https://github.com/iglm/turbovec-companion) (MIT).
El fork limpio [iglm/turbovec](https://github.com/iglm/turbovec) recibe
actualizaciones upstream; el companion es donde viven las mejoras de la casa.

## Qué estaba y qué faltaba

Ya estaba cosechado en la biblioteca de primera carpeta: hashing
determinista ES/EN con conceptos, fusión RRF con BM25, rechazo de
fragmentos con pinta de secreto y corpus que nunca se mezclan.

Faltaba en la **memoria del cerebro**, que era solo BM25: una pregunta
por «abonado» no encontraba el párrafo que solo dice «fertilización».
Y faltaba el índice cuantizado estilo turbovec como pieza reutilizable.

## Qué quedó integrado (M-212)

- `internal/semsearch/turbovec.go` — `TurboIndex` en Go puro:
  IdMap con ids estables (duplicados fallan cerrado), cuantización
  escalar a **4-bit** (defecto) o **2-bit** —solo esos, guarda del
  companion para upstream #561/#543/#568—, dims de bloque débil
  rechazadas (#309: usar 256, 384 o 512), preselección con
  **oversample ×4** y **rerank exacto** por coseno des-cuantizado,
  allowlist, búsqueda serializada por índice (#569/#336), adds en
  chunks acotados (#571), persistencia binaria con SHA-256 que
  falla cerrado si se corrompe, y auditoría `RecallAtK` contra
  búsqueda exacta. A 384 dims y 4-bit: 192 bytes/vector contra
  1536 en float32 (8× menos).
- `internal/memory` — la memoria del cerebro ahora es **híbrida**:
  BM25 + ranking semántico del `TurboIndex` fusionados con RRF
  ponderado (1 / 1,2), peso por tipo/frescura encima, piso de
  coseno 0,25 para que un acierto solo semántico entre, y párrafos
  con pinta de secreto nunca embebidos (solo BM25). Todo local,
  determinista y a 0 tokens; `status` muestra párrafos indexados
  y bytes empaquetados contra float32.
- La biblioteca pesada sigue con su sidecar int8 y la misma fusión;
  el índice nuevo es la pieza común para memoria y corpus futuros.

## Por qué no se enlaza turbovec Rust/Python dentro del binario

Chase es un solo binario estático para Windows, macOS, Linux,
Android y Termux. Una dependencia nativa Rust/Python rompería eso
(y el APK). Lo integrado es el diseño medido del companion
reimplementado en Go stdlib, sin afirmar los kernels SIMD de
upstream: a escala personal la ganancia medida es tamaño y recall
local a 0 tokens. Un corpus de millones usaría turbovec upstream
vía el companion, fuera del binario. Un embedder real local o
auxiliar puede reemplazar el hashing detrás de la misma guarda de
privacidad: corpus privado nunca acepta embedder externo.

Medición de referencia del companion: híbrido RRF P@10 0,5043
contra 0,3814/0,3643 de cada lado solo; recall@10 del índice
cuantizado 0,9667 y 1,0 tras rerank en su muestra auditada.
