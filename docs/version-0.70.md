# Chase 0.70 — notas de versión

Fecha: 2026-12-26. Cierre del trabajo inconcluso de Antigravity (commit `11cbb3f`) por la casa, misión M-617, con autorización expresa de Lucas.

## Novedades principales

- **Diez frentes Go puro a 0 tokens, cableados desde el binario:** automejora reforzada (tasas éxito/fallo por ruta, detección de consultas LLM repetidas y propuestas idempotentes `promover-0-tokens-<hash>` con persistencia atómica `0600`), RAG persistente concurrente (`LocalStore`, deduplicación SHA-256, JSONL atómico `0600`, `SearchHybrid`), `fuzzy-match` (Levenshtein, Jaro-Winkler, Soundex), `simhash-dup` (SimHash64 + Hamming + Bloom FNV-1a), `extraer-claves` (Aho-Corasick con límites Unicode), `json-patch` (RFC 6901 + RFC 6902), `grafico-svg` unificado con nuevo `tipo=dispersion`, `walkforward-paper` (IS vs OOS, drawdown y alerta de sobreajuste; solo análisis, jamás dinero real), `cola-mmc` (Erlang-C) y `html-a-md` (quita script/style/nav/footer/svg y parámetros `utm_*`).
- **Conteo real:** 156 entradas / 275 nombres invocables locales a 0 tokens. Subagentes nativos de Chase ya existían con pruebas (`swarm_answer.go`, `swarm_auto.go`).
- **Verificación de cierre:** `gofmt` limpio, `go vet`, `go test -race`, `go run ./tools/checkversion` y `go run ./tools/checkreach` en verde; ejercicio real de `fuzzy-match` desde el chat con resultado visible a 0 tokens.

## Límites honestos

- Lo no viable en Go puro (OCR pesado, ML/GPU, LibreOffice completo) queda fuera del binario base, con respaldo opcional aislado en `internal/pybridge`.
- Firma Ed25519 de releases sigue opcional hasta que el dueño cargue la clave en GitHub Secrets; mientras tanto las releases van sin firma, declarado.
- Pruebas físicas en OPPO Reno7, HP, Windows, macOS y USB siguen pendientes del dueño; CI/QEMU no sustituyen hardware real.
