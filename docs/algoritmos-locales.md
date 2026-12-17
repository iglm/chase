# Algoritmos locales de Chase (0 tokens)

[Español](algoritmos-locales.md) · [English](algoritmos-locales.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Desde la 0.22.4 (M-328) Chase lleva el paquete
`internal/algoritmos`: algoritmos clásicos implementados desde
cero con solo la biblioteca estándar de Go, sin dependencias.
Las ideas vienen de la cosecha de TheAlgorithms/Go (licencia
MIT, verificada 2026-12-16); no se copió código ni se importó
el repo: cada algoritmo se escribió para la herramienta local
que lo necesita, con pruebas propias.

## En lenguaje natural, sin comandos

- **Buscar muchos términos (Aho-Corasick):**
  «busca estos términos: broca, roya en mi memoria» o
  «busca los términos broca y roya en /ruta/notas.md».
  Una sola pasada por archivo encuentra todos los términos,
  con conteo por término y archivos con coincidencias. En
  memoria recorre los `.md`/`.txt`/`.csv` del cerebro
  (acotado: 500 archivos, 4 MB por archivo).
- **Ruta más corta (Dijkstra):**
  «ruta más corta de casa a beneficio con tramos: casa-cruce 5,
  cruce-lote 2, lote-beneficio 3, casa-beneficio 20» responde
  el camino lugar por lugar y la distancia total. Los tramos
  van en los dos sentidos, como un camino de finca. Sin
  tramos, Chase pide ese dato concreto en vez de devolver la
  tarea.
- **Corregir tecleos (Levenshtein):**
  «corrige el tecleo: herramietnas locales» dice qué quisiste
  decir. Y si escribes «herramietnas locales» a secas, Chase
  entiende «herramientas locales» y lo ejecuta corregido: la
  distancia de edición perdona el tecleo, nunca secuestra una
  conversación común.
- **Caché LRU:** repetir la misma búsqueda de términos en el
  mismo archivo no lo relee; la caché acotada (64 entradas)
  guarda conteos por archivo, tamaño, fecha y términos.

## Por qué local

Lo frecuente cuesta 0 tokens: buscar en tu memoria, calcular
una ruta o perdonar un tecleo no necesita modelo ni red. El
paquete es genérico y reutilizable (matcher, distancia,
grafo, caché) y las intenciones viven en
`internal/agent/algoritmos_answer.go` con prefijos en palabras
normales, igual que las demás herramientas locales.
