# Chase 0.22.6 — No artificial limits: 777-entry Excel and 500,000 rows

[Español](version-0.22.6.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Root cause (live failure 2026-12-16):** the tracking workbook
  carries 777 ZIP entries (sheets, drawings, pivots, printer
  settings…) and Chase had an artificial 512-entry cap: it handed
  the task back unread. A real field file is not a threat; the cap
  was simply wrong.
- **Fix (M-328):** ZIP entries 512 → **8192**, decompressing only
  the relevant parts (workbook, shared strings, sheets).
  **Streaming** CSV/XLSX/ODS/DOCX/ODT reading: a **500,000-row**
  file is counted, summed/averaged per column and searched across
  every row at 0 tokens, keeping only a 10,000-row sample per
  sheet in RAM. The ficha says what was read. If the read-time
  bound (5 minutes by default) expires, it returns what was read
  with a note — never hands the task back.
- **Why not remove ALL limits?** A few protect against real harm;
  those stay, high and owner-configurable: zip-bomb guards (2 GiB
  decompressed + 500:1 ratio; a zeros bomb is ~1027:1, a
  repetitive legitimate sheet ~400:1), a hard visible daily API
  budget (raised to 16,000/4,000 per turn and 200,000/day,
  `CHASE_BUDGET_INPUT/OUTPUT/DAY`), confirmation for consequential
  actions, and secrets. Raised: document size 10 MiB → 512 MiB on
  disk (streamed), Telegram document 10 → 20 MiB (the Bot API's
  own ceiling), voice note 5 MiB/3 min → 20 MiB/15 min, filita
  queue 20 → 200, swarm 24 → 64 jobs, conversion/tables to
  1,000,000 rows. Office bounds are environment-configurable
  (`CHASE_OFFICE_*`).
- **Regressions:** synthetic 777-entry xlsx that failed before and
  reads now; zip-bomb by ratio and by budget still rejected;
  synthetic 500,000-row CSV and XLSX with exact totals and search
  beyond the sample; timeout returns a declared partial result.
- **No premium:** the free version stays complete and functional.
