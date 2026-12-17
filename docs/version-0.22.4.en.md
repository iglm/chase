# Chase 0.22.4 — Chase's real photo everywhere + local algorithms

[Español](version-0.22.4.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Real official photo at startup, desktop and icons (M-328):**
  the true photo of Chase, Lucas's Shih Tzu (2025-06-15, the
  same as the page hero), replaces the generated image in the
  terminal banner and desktop, the drawn paw in the Windows
  icon (`chase.ico`/`chase.png` and the `.syso` resource
  embedded in `chase.exe`) and the vector paw in the Android
  adaptive icon. Everything regenerates from
  `docs/assets/chase-oficial.jpg` with
  `go run scripts/generar-icono.go`, standard library only.
- **Local algorithms from scratch (M-328):** new
  `internal/algoritmos` package, pure standard library, no
  dependencies, ideas harvested from TheAlgorithms/Go (MIT)
  and implemented from scratch with its own tests:
  Aho-Corasick ("busca estos términos: broca, roya en mi
  memoria" or in a file, one pass), Dijkstra ("ruta más corta
  de casa a lote con tramos: casa-cruce 5, cruce-lote 2"),
  Levenshtein ("corrige el tecleo: herramietnas", and a near
  typo of "herramientas locales" runs corrected instead of
  returning the task) and a bounded LRU cache for repeated
  searches. All in natural language, at 0 tokens. Guide:
  [algoritmos-locales.en.md](algoritmos-locales.en.md).
- **No premium:** the free version stays complete and functional.
