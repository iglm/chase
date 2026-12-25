# Chase v0.68 — Rerank híbrido, decisiones calibradas, citas Perplexity y 100 mejoras filosóficas

Fecha: 2026-12-25 · Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Novedades principales

- **Rerank híbrido RRF+MMR y embeddings locales (`internal/semsearch/decision_rerank.go`):** `RerankHybridMMR` fusiona similitud coseno (`Hashing{Dimension: 384}`), BM25 (`k1=1.2, b=0.75`) y cobertura exacta con RRF (`k=60`) + diversidad MMR (`lambda=0.72`), en Go puro a 0 tokens.
- **Tomador de decisiones calibrado (`Decide`):** evalúa relevancia híbrida, evidencia, frescura y riesgo (`bajo`/`medio`/`alto`) y devuelve `elegir`, `confirmar` o `abstenerse` con margen de confianza y explicación transparente.
- **Navegación web con citas estilo Perplexity (`internal/agent/sintesis_web.go`):** re-ranking RRF+MMR sobre resultados relevantes, hasta 5 fuentes numeradas `[1]..[5]` con dominio real y validación estricta de citas inline (`validarCitasPerplexity`).
- **Herramientas sin IA a 0 tokens (`internal/agent/sin_ia_tools.go`):** `/sinia`, `perfil equipo`, `/idioma`, `revisar secretos:`, `redactar pii:`, `limpiar url:`, `compactar texto:`, `chequear honestidad:`, `evaluar freno:`, `mapa repo`, `buscar codigo:`, `buscar simbolo:`, `inspeccionar git`, `rerank:`, `decidir:`.
- **Automejora por uso (`internal/automejora/aprendizaje_uso.go`):** `uso.json` redactado con umbrales (fallos ≥3, correcciones ≥2, rutas ≥5) y propuestas que siempre requieren aprobación explícita del dueño.
- **8 presets MCP diversos (`internal/connectors/presets.go`):** `filesystem-ro`, `git-ro`, `sqlite-ro`, `github-mcp`, `fetch-http`, `postgres-ro`, `brave-search`, `http-mcp-custom`, desactivados por defecto y sin secretos.
- **30 skills embebidas** (subiendo de 25 a 30) y **catálogo ejecutable de 100 mejoras filosóficas** (`chase filosofia` / `filosofia_chase`, `docs/filosofia-100-mejoras.md`).
- **Seguridad y CI/CD:** CSP con nonce, cookie `HttpOnly SameSite=Strict`, SSE `/api/chat/stream`, trazas `p50`/`p95`, SHA pinning en workflows, `sbom.yml` reparado, `actionlint` limpio en `release.yml` (arrays bash para evitar SC2086) y `docs/ESTADO.md` / `CHANGELOG.md` / `docs/matriz-plataformas.md` sincronizados a `0.68`.

## Límites honestos

- Firma Ed25519 de releases sigue opcional hasta que el dueño cargue `CHASE_RELEASE_SIGNING_KEY` en GitHub Secrets.
- La mayoría de respuestas deterministas a 0 tokens siguen en español primero (con soporte base `es`/`en` y diagnóstico honesto en `/idioma`).
- Hardware real de Lucas (OPPO Reno7, HP, USB ChaseOS) pendiente de prueba tras descargar v0.68.
- `iglm/chase-os` (ISO Debian / kernel Rust) es un repositorio separado.
