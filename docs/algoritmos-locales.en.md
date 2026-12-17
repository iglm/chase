# Chase local algorithms (0 tokens)

[Español](algoritmos-locales.md) · [English](algoritmos-locales.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Since 0.22.4 (M-328) Chase ships the `internal/algoritmos`
package: classic algorithms implemented from scratch with
only the Go standard library, no dependencies. The ideas come
from harvesting TheAlgorithms/Go (MIT license, verified
2026-12-16); no code was copied and the repo was not imported:
each algorithm was written for the local tool that needs it,
with its own tests.

## In natural language, no commands

- **Search many terms (Aho-Corasick):**
  "busca estos términos: broca, roya en mi memoria" or
  "busca los términos broca y roya en /path/notes.md".
  One pass per file finds every term, with per-term counts
  and matching files. In memory it walks the cerebro
  `.md`/`.txt`/`.csv` files (bounded: 500 files, 4 MB each).
- **Shortest route (Dijkstra):**
  "ruta más corta de casa a beneficio con tramos: casa-cruce 5,
  cruce-lote 2, lote-beneficio 3, casa-beneficio 20" answers
  the place-by-place path and total distance. Stretches go
  both ways, like a farm road. Without stretches, Chase asks
  for that concrete data instead of returning the task.
- **Fix typing slips (Levenshtein):**
  "corrige el tecleo: herramietnas locales" tells you what you
  meant. And typing "herramietnas locales" alone runs
  "herramientas locales" corrected: edit distance forgives
  the slip, it never hijacks ordinary conversation.
- **LRU cache:** repeating the same term search on the same
  file does not re-read it; the bounded cache (64 entries)
  stores counts by file, size, mtime and terms.

## Why local

Frequent work costs 0 tokens: searching your memory,
computing a route or forgiving a typo needs no model and no
network. The package is generic and reusable (matcher,
distance, graph, cache) and the intents live in
`internal/agent/algoritmos_answer.go` with plain-word
prefixes, like the other local tools.
