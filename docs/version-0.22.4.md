# Chase 0.22.4 — La foto verdadera de Chase en todo + algoritmos locales

[English](version-0.22.4.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Foto oficial real en arranque, desktop e iconos (M-328):**
  la foto verdadera de Chase, el Shih Tzu de Lucas (2025-06-15,
  la misma del hero de la página), reemplaza la imagen generada
  del banner de terminal y del desktop, la huellita dibujada del
  icono de Windows (`chase.ico`/`chase.png` y el recurso
  `.syso` incrustado en `chase.exe`) y la huellita vectorial del
  icono adaptativo de Android. Todo se regenera desde
  `docs/assets/chase-oficial.jpg` con
  `go run scripts/generar-icono.go`, solo biblioteca estándar.
- **Algoritmos locales desde cero (M-328):** paquete nuevo
  `internal/algoritmos`, biblioteca estándar pura y sin
  dependencias, ideas cosechadas de TheAlgorithms/Go (MIT) e
  implementadas desde cero con pruebas propias: Aho-Corasick
  («busca estos términos: broca, roya en mi memoria» o en un
  archivo, una sola pasada), Dijkstra («ruta más corta de casa
  a lote con tramos: casa-cruce 5, cruce-lote 2»), Levenshtein
  («corrige el tecleo: herramietnas», y el tecleo cercano a
  «herramientas locales» se ejecuta corregido en vez de
  devolver la tarea) y caché LRU acotada para búsquedas
  repetidas. Todo en lenguaje natural, a 0 tokens. Guía:
  [algoritmos-locales.md](algoritmos-locales.md).
- **Sin premium:** la versión libre sigue completa y funcional.
