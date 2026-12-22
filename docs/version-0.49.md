# Chase 0.49 — TOON, Rustyard y cosecha de rendimiento

[Español](version-0.49.md) · [English](version-0.49.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Pedido de Lucas (2026-12-22): «ambos con ambos mejoremos chase»
(TOON y Rustyard dentro de Chase) y la cosecha de cinco
herramientas de rendimiento y tokens (RTK, Headroom, Caveman,
Context Mode y TOON). Detalle completo, con mediciones propias,
en [toon-rustyard-rendimiento.md](toon-rustyard-rendimiento.md).

## Qué entró

- `internal/toon`: codificador y decodificador TOON (spec v4.4)
  en Go, solo biblioteca estándar, con formas inline, tabular,
  tabular con clave, grupos anidados uniformes, citado solo
  cuando hace falta e ida y vuelta JSON sin pérdida. Capa de
  prompt: resultados web y sesiones anteriores van al modelo en
  TOON solo si miden menos que el JSON compacto; JSON sigue en
  APIs, almacenamiento y contratos.
- `internal/rustyard`: buscar y comparar alternativas Rust es
  lectura libre; instalar exige la frase exacta del dueño con la
  app nombrada («confirmo instalar <app> con rustyard»), nunca
  por herramienta del modelo ni en silencio, con el registro de
  efectos inciertos de la 0.44 y la plantilla MCP gobernada
  `mcp-rustyard` en el catálogo existente, sin cliente duplicado.
- `internal/compresion`: compresión determinista por familia
  (tests, git, logs, builds) con código de salida intacto,
  omisión declarada, bypass y original recuperable; JSON y logs
  con pérdida declarada; contexto aislado con resumen, evidencia
  y puntero; concisión solo interna (con Lucas, oraciones
  completas); tablero de ahorro «gain» con solo mediciones
  propias. En el bucle de herramientas, las observaciones
  grandes se comprimen antes de entrar al contexto.
- Superficies: `/toon`, `/rustyard` y `/gain` en el registro
  central (32 comandos), frases cerradas del dueño, CLI
  `chase toon`, `chase rustyard`, `chase gain` y
  `chase comprimir`, y herramientas del modelo
  `herramienta_toon`, `herramienta_rustyard` y
  `herramienta_compresion`.

## Activación

- «busca alternativa rust para grep» busca sin instalar nada.
- «confirmo instalar ripgrep con rustyard» instala esa app, con
  checksum verificado por Rustyard.
- `/toon {"precios":[{"producto":"cafe","precio":185000}]}`
  convierte y compara con cifras medidas.
- «ahorro de tokens» muestra el tablero «gain» medido en casa.
- «recuperar <puntero>» devuelve el original completo de una
  salida comprimida.

## Límites honestos

Sin probar aún en el Reno7 real. Rustyard solo actúa si su CLI
está instalada; Chase no la instala por su cuenta. Ningún
porcentaje ajeno se afirma como propio: las cifras son
mediciones de esta casa. ChaseOS se actualiza en su propio
frente a esta versión; hasta entonces sigue en 0.39.
