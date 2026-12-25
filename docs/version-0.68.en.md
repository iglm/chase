# Chase v0.68 — Hybrid rerank, calibrated decisions, Perplexity-style citations & 100 philosophy improvements

Date: 2026-12-25 · Author: Lucas Mateo Tabares Franco · MIT License

## Highlights

- **Hybrid RRF+MMR rerank & local embeddings (`internal/semsearch/decision_rerank.go`):** `RerankHybridMMR` fuses cosine similarity (`Hashing{Dimension: 384}`), BM25 (`k1=1.2, b=0.75`), and exact coverage via RRF (`k=60`) plus MMR diversity (`lambda=0.72`), in pure Go at 0 tokens.
- **Calibrated decision engine (`Decide`):** scores candidates by hybrid relevance, evidence, freshness, and risk (`bajo`/`medio`/`alto`) returning `elegir`, `confirmar`, or `abstenerse` with confidence margin and explanation.
- **Perplexity-style web citations (`internal/agent/sintesis_web.go`):** RRF+MMR reranking over relevant results, up to 5 domain-tagged sources `[1]..[5]`, and strict inline citation validation (`validarCitasPerplexity`).
- **Zero-AI local tools (`internal/agent/sin_ia_tools.go`):** `/sinia`, `perfil equipo`, `/idioma`, `revisar secretos:`, `redactar pii:`, `limpiar url:`, `compactar texto:`, `chequear honestidad:`, `evaluar freno:`, `mapa repo`, `buscar codigo:`, `buscar simbolo:`, `inspeccionar git`, `rerank:`, `decidir:`.
- **Usage-based self-improvement (`internal/automejora/aprendizaje_uso.go`):** redacted `uso.json` with deterministic thresholds (failures ≥3, corrections ≥2, hits ≥5) and approval-gated proposals.
- **8 diverse MCP presets (`internal/connectors/presets.go`):** disabled by default and secret-free (`token_env` names only).
- **30 embedded skills** (up from 25) and **live catalog of 100 philosophy improvements** (`chase filosofia` / `filosofia_chase`, `docs/filosofia-100-mejoras.md`).
- **Security & CI/CD:** nonce CSP, `HttpOnly SameSite=Strict` cookie, SSE `/api/chat/stream`, `p50`/`p95` traces, SHA-pinned workflows, fixed `sbom.yml`, clean `actionlint` in `release.yml` (bash arrays for SC2086), and docs synced to `0.68`.

## Honest limits

- Release Ed25519 signing stays optional until the owner sets `CHASE_RELEASE_SIGNING_KEY` in GitHub Secrets.
- Most zero-token deterministic replies remain Spanish-first (`es`/`en` base helper + honest `/idioma` diagnostic).
- Real hardware testing on Lucas's OPPO Reno7, HP laptop, and USB ChaseOS remains pending after downloading v0.68.
- `iglm/chase-os` (Debian ISO / Rust kernel) lives in a separate repository.
