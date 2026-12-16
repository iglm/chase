# Chase 0.22.1 — Bacterial design + Business and paper trading analytics

[Español](version-0.22.1.md)

Author: Lucas Mateo Tabares Franco · MIT license

- **Bacterial design wired in (M-258):** Chase learns from the
  bacterium without the costume. Say "estado bacteriano" and it
  answers with real numbers at 0 tokens. "haz espora" saves the
  minimal revival state to `spore.json` with a SHA-256 checksum
  (never keys); "germina la espora" verifies it whole and a
  tampered copy is rejected. The safety gate learns CRISPR
  signatures (hashes only, never the message): a repeat attempt
  with extra words around it is recognized and rejected, and it
  survives restarts. Transferred skills with a `plasmid.json`
  manifest only load if their `SKILL.md` hash matches and every
  requested capability is allowed; whatever was cut stays
  declared. The fallback chain orders by chemotaxis: a cooling
  provider is a repellent and the healthy one rises first; the
  offline reserve stays last. Details:
  [docs/diseno-bacteriano.en.md](diseno-bacteriano.en.md).
- **Business (M-316):** deterministic 0-token calculation in
  natural Spanish: CPM critical path with slack, PERT, earned
  value (CPI/SPI/EAC/TCPI with an honest `sin_dato` instead of an
  invented zero), project health with visible rules, KPIs with a
  safe formula and traffic light, Pareto/ABC and RFM over local
  CSV, generic break-even point. Details:
  [docs/negocios.en.md](negocios.en.md).
- **Paper trading analytics (M-316):** the missing indicators
  (OBV, CCI, Williams %R, ROC, MFI, Donchian, Keltner, pivots,
  Supertrend), rolling Pearson/Spearman correlation over
  returns, an economic calendar with trade/caution/no-trade
  bands fed by your own CSV (no invented events), an honest
  AR(p) baseline with intervals and walk-forward error (it is
  not full ARIMA and every output says so), and a paper ledger
  with real costs: spread, commission and slippage subtract on
  each side, under the same risk veto and daily-loss kill
  switch. Real money does not exist in this phase: paper first.
  Details: [docs/TRADING.en.md](TRADING.en.md).
- **No premium:** the free version stays complete and
  functional; premium will be defined later, with no published
  prices.
