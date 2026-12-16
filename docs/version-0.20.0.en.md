# Chase 0.20.0 — graph, semantic memory, offline, Binance, trading, casework and mission queue

[Español](version-0.20.0.md) · [English](version-0.20.0.en.md)

Author: Lucas Mateo Tabares Franco · MIT license

Real improvements report for this release (what an installed Chase
receives via `/update`): everything that entered the tree since
0.19.6 without a release, now in one verified stable.

- **Local interconnection graph (0 tokens):** "grafo",
  "grafo de café", "vecinos de café" over cerebro links: notes,
  tags, missing links, orphans and hubs
  ([grafo-interconexiones.en.md](grafo-interconexiones.en.md)).
- **Semantic memory with turbovec-companion:** meaning-based search
  in the first folder, local and keyless, with BM25 fallback when
  the companion is absent.
- **Small offline models:** declared frontier of what a small local
  model can and cannot do, local tools first and OpenRouter
  recommended when online
  ([OFFLINE_AND_MODELS.en.md](OFFLINE_AND_MODELS.en.md)).
- **Credits and donations:** author credits and support channels
  activated (Binance and crypto, see README).
- **Safe Binance Spot (read-only by default):** `binance_ping`,
  `binance_price`, `binance_balance`, `binance_orders` and
  `binance_order_test` (validates only, never executes real money;
  withdrawals: never) ([BINANCE.en.md](BINANCE.en.md)).
- **Trading and technical analysis:** universal engine with
  indicators, risk management and a safe-mode MT4/MT5 bridge
  ([TRADING.en.md](TRADING.en.md)).
- **Local casework invocable from chat (0 tokens):**
  "expediente en /path", "cronología del expediente en /path",
  "plazos del expediente en /path", "evidencias de <term> en /path"
  and "contradicciones del expediente en /path", always over the
  folder the owner authorizes (optional `CHASE_CASEWORK_DIR`
  default), with exact file:line sources and no following links
  that escape that folder.
- **S/M/L mission queue invocable (0 tokens):** "cola de
  misiones", "agrega misión S|M|L <title>" and "siguiente misión",
  registered before running and verified by re-reading the file.
- **Research, continuity and evidence invocable:**
  "verifica doi 10.xxxx/yyyy" normalizes the DOI and declares it
  still needs Crossref/publisher cross-checking (never cites from
  memory); "estado de continuidad" and "respaldos de memoria"
  report existence without dumping content; "hash de /path/file"
  returns the SHA-256 as verifiable evidence.
- **Integral bilingual documentation:** capability map in README,
  architecture, offline/models, graph and trading in Spanish and
  English, and [ESTADO.en.md](ESTADO.en.md) up to date.
- **Tree hygiene:** fixtures use example IPs (never the real one)
  and test state stays out of the repo (notes/agenda/backup without
  a state path go to a temp folder, never polluting the code).
- Verified before publishing with `go vet ./...`, full
  `go test ./...` and a Windows amd64 build. Linux, Windows,
  macOS and Termux installers, .deb packages and the Android APK
  with SHA-256 checksums; an installed Chase updates via `/update`.
