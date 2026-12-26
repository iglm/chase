# Chase 0.70 — release notes

Date: 2026-12-26. Closing of Antigravity's unfinished work (commit `11cbb3f`) by the house, mission M-617, with Lucas's express authorization.

## Main changes

- **Ten pure-Go 0-token fronts, wired from the shipped binary:** reinforced self-improvement (per-route success/failure rates, repeated-LLM-query detection, idempotent `promover-0-tokens-<hash>` proposals with atomic `0600` persistence), concurrent persistent RAG (`LocalStore`, SHA-256 dedup, atomic JSONL `0600`, `SearchHybrid`), `fuzzy-match` (Levenshtein, Jaro-Winkler, Soundex), `simhash-dup` (SimHash64 + Hamming + Bloom FNV-1a), `extraer-claves` (Aho-Corasick with Unicode word boundaries), `json-patch` (RFC 6901 + RFC 6902), unified `grafico-svg` with new `tipo=dispersion`, `walkforward-paper` (IS vs OOS, drawdown, overfit alert; analysis only, never real money), `cola-mmc` (Erlang-C) and `html-a-md` (strips script/style/nav/footer/svg and `utm_*` parameters).
- **Real count:** 156 entries / 275 local invocable names at 0 tokens. Chase native subagents already existed with tests (`swarm_answer.go`, `swarm_auto.go`).
- **Closing verification:** clean `gofmt`, `go vet`, `go test -race`, `go run ./tools/checkversion` and `go run ./tools/checkreach` green; real `fuzzy-match` exercise from chat with visible result at 0 tokens.

## Honest limits

- What is not viable in pure Go (heavy OCR, ML/GPU, full LibreOffice) stays out of the base binary, with optional isolated fallback in `internal/pybridge`.
- Ed25519 release signing stays optional until the owner loads the key into GitHub Secrets; releases are unsigned meanwhile, as declared.
- Physical tests on OPPO Reno7, HP, Windows, macOS and USB remain pending with the owner; CI/QEMU do not replace real hardware.
