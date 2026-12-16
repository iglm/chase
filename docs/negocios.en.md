# Chase Business — local, free core (0 tokens)

**Versión en español:** [negocios.md](negocios.md)

Most small-business questions do not need an AI model: they need correct arithmetic, comparison against a target, and spotting what slipped. Chase Business does that **on your machine, at 0 tokens**, deterministically and repeatably. Everything on this page is **free**: no paywall, licences or prices in the code.

> Honest limits: it is not official accounting, does not file taxes, does not replace an accountant or a lawyer, does not move money and does not invent data. If a variable is missing or there is a division by zero, it answers `sin_dato` (no data) with the reason, never a disguised zero.

## What you can ask in chat (natural Spanish; keywords shown)

| You say | Chase computes |
|---|---|
| "valor ganado: bac=100 pv=50 ev=40 ac=50" | PV/EV/AC, CPI, SPI, EAC, VAC, TCPI with interpretation |
| "ruta crítica: permiso:3; obra:5>permiso; apertura:1>obra" | CPM: minimum duration, critical tasks and float |
| "pert: optimista=2 probable=5 pesimista=14" | PERT expected duration and deviation |
| "salud del proyecto: spi=0,78 cpi=1,04 hitos_vencidos=1" | Green/yellow/red health with visible rules |
| "kpi" / "kpi margen_bruto_pct ingreso=1000 costo=700" | KPI catalog, safe formula, traffic light vs target |
| "pareto: cafe=80 panela=15 cacao=5" or pasted CSV | Pareto/ABC 80/20 |
| "rfm:" + pasted `cliente,fecha,monto` CSV | Recency, frequency, monetary and segments |
| "punto de equilibrio: fijos=1000 precio=50 variable=30" | Break-even units and contribution margin |
| "margen bruto: ingreso=1000 costo=700" | Gross margin in currency and % |

With incomplete data, Chase replies with the format and an example instead of improvising arithmetic.

## Formulas as implemented

- **Earned value:** CPI = EV/AC, SPI = EV/PV, EAC = BAC/CPI (assumes current cost efficiency holds), alternative EAC = AC+(BAC−EV) (atypical variance), VAC = BAC−EAC, TCPI = (BAC−EV)/(BAC−AC). Both EACs are declared scenarios, not promises.
- **PERT:** expected = (O+4M+P)/6, deviation = (P−O)/6.
- **Project health (visible rules):** red if SPI < 0.85 or CPI < 0.85 or overdue milestones; yellow if SPI < 0.95 or CPI < 0.95 or blocked tasks or unmitigated high risks; green only with at least one measured signal; no signals means `sin_dato`.
- **KPI:** safe mini-language (`+ - * /`, parentheses, variables, and `sum/avg/min/max/count/median` over series). No arbitrary code. Minimum catalog: gross margin %, average ticket, conversion %, churn %, days sales outstanding, inventory turnover, SPI, CPI, on-time delivery % and rework %. Targets are editable starting points, not universal truths.
- **Pareto/ABC:** A accumulates ~80% of the total, B up to ~95%, C the rest.
- **RFM:** 1–5 scores by quintiles of your own group; champions, loyal, at-risk, new/promising, dormant and regular segments. With fewer than 5 customers quintiles are coarse and Chase says so.
- **Break-even:** units = fixed costs / (price − variable cost). If price does not beat variable cost, no break-even exists and Chase says so.

## Local CSV

Pareto accepts `name,amount` rows and RFM accepts `customer,date,amount` rows (dates `YYYY-MM-DD` or `DD/MM/YYYY`), comma or semicolon separated, numbers like `1.234,56`. Unreadable rows are counted as skipped, never filled in. Your data never leaves the machine.

## Not included yet (and why)

- **SQLite store, HTML dashboard, SVG Gantt, folder watchers and business swarm:** later design phases; this core is the tested calculation layer they build on.
- **Cohorts, funnel, receivables aging, 13-week cash flow, anomalies:** later analytics; Pareto and RFM came first as the highest immediate use.
- **DuckDB:** noted only as a future optional downloadable module. Not embedded, due to weight and CGO; the binary stays Go stdlib with no new dependencies.
- **Premium:** paused by the author's decision. No paywalls in the code.
