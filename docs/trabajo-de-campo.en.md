# Fieldwork: farm registry, spreadsheets, visit programming and travel allowances

Chase handles an agricultural extensionist's daily work with
deterministic local tools at **0 tokens**: farm/lot/grower
registries (SICA-style exports), operational spreadsheets
(commitments, delivery ledgers, new plantings), monthly visit
programming and travel allowances (viáticos). Everything runs on
your machine over the folder you authorize; no district data
leaves the computer or reaches a model.

## Rules Chase follows

- **The code wins, not the name.** Every join uses the farm code.
  If an operational spreadsheet carries a different name for the
  same code, Chase warns and shows the current registry name; it
  never "fixes" a code or creates a farm from a name.
- **Visit marks S/N.** Done = `S`, not done = `N`, blank =
  unmarked. Chase never guesses marks.
- **Travel allowances.** Payable days = days with at least one
  done visit + special days you declare (delivery, event, group
  activity). Kilometres are the real route of the day: Chase
  pre-fills an estimate per place from your own table and flags
  it as an estimate so you correct only what does not match.
  With no daily rate configured, Chase reports days and km
  without inventing money.
- **Your original spreadsheet is never mutated.** Macro/formatted
  workbooks are read-only; Chase proposes CSV tables to paste
  into your template.
- **Delivery follow-ups.** Seedlings at 15 and 90 days and
  cuttings at 30 days by default; configurable per material.

## Natural-language use

Set the folder once with `CHASE_FIELDWORK_DIR=/path/district`
(or `CHASE_SICA_DIR`) or say it in each message:

- "estado sica" — tables, farms, lots, hectares, orphan codes
  and stale names.
- "programación de visitas" — programmed / done / not done /
  unmarked, renovated area and counts per objective.
- "viáticos" — payable days, flagged km estimates, total at your
  configured daily rate and a CSV table for your template.
- "pendientes de campo" — overdue follow-ups and pending
  commitments/deliveries.
- "finca 1000000001" — everything joined by that code, sourced.
- "busca finca <name>" — finds the code even if the operational
  name is stale.

Accepts `.csv`, `.tsv`, `.json`, `.xlsx` and `.ods`, detects the
header row even under title rows, and classifies each sheet by
name and columns. It never follows links escaping the authorized
folder.

## Configuration (`viaticos.json` in the folder)

```json
{
  "valor_dia": 0,
  "valor_dia_especial": 0,
  "km_por_lugar": {"Vereda Demo": 25},
  "dias_especiales": [
    {"fecha": "2026-12-05", "lugar": "Ciudad Demo", "km": 300,
     "valor": 0, "nota": "evento"}
  ],
  "seguimiento_dias": {"chapola": [15, 90], "colino": [30]}
}
```

Keep your real values only in your local folder, never in a
public repository. Daily-rate alternative: `CHASE_VIATICOS_DIA`.
