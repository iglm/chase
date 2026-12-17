# Chase 0.22.7 — 500.000 filas sin cargar la tabla en RAM

[English](version-0.22.7.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Causa raíz (M-328, medición en vivo):** la ruta de datos
  cargaba el CSV completo en una tabla en memoria antes de mirar
  qué pedías; con 500.000 filas el pico era ~216 MB y ~2,2 s
  aunque solo fueras a leer/auditar el archivo.
- **Corrección:** puerta de intención antes de cargar: leer,
  auditar y buscar van por el parser office en streaming de la
  0.22.6; la tabla en memoria solo se carga si pides suma,
  promedio o agrupar. Medido tras la corrección: 500.001 filas,
  ~35 MB RSS pico, ~0,4 s, totales exactos a 0 tokens.
- La tabla de límites de la [0.22.6](version-0.22.6.md) sigue
  vigente tal cual.
- **Sin premium:** la versión libre sigue completa y funcional.
