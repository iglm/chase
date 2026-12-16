# Chase universal skills

Chase is a **universal personal agent** in Go (standard library),
modular and offline-ready: deterministic local tools at **0 tokens**
before calling any model. Trading is **one optional skill** in the
catalog, not the product's axis.

## Skill catalog

1. **Agentic core** — 0 local tokens, offline mode with small models
   managed by Chase, frontier models without fear.
2. **Local Graph Engineering** — Obsidian-style interconnection graph
   on desktop/Android, own code, 0 tokens.
3. **Knowledge, documents, timelines and evidence** — below.
4. **Software engineering and repositories** — technologies from the
   author's other repos, with credits (docs/tecnologias-del-autor.en.md).
5. **Trading and technical analysis** — optional module (docs/TRADING.en.md).
6. **Transparent donations** — PayPal + Binance/crypto; Chase is and
   will remain free and open source.

## Complex project management (`internal/casework`, 0 tokens)

Generic patterns born from real needs, abstracted with zero private
data (100% synthetic examples: "Demo Project", "Document A/B"):

| Generic capability | Go tool |
|---|---|
| Folder/case index with SHA and live state | `casework.Scan` |
| Document cross-check: search with file:line evidence | `Index.Find` |
| Verifiable timeline of dated facts | `Index.Timeline` |
| Deadline control with days remaining | `Index.Deadlines` |
| Cross-document contradictions (never silently pick one) | `Index.Conflicts` |
| Amounts cross-checked with exact source | `Index.Amounts` |
| Continuity: state summary, deadlines, gaps | `Index.Summary` |

Safety: never follows symlinks outside the authorized folder, document/
size caps, no shell, no network. Every claim links to its source file
and line so the model invents nothing.
