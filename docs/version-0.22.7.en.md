# Chase 0.22.7 — 500,000 rows without loading the table into RAM

[Español](version-0.22.7.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Root cause (M-328, live measurement):** the data route loaded
  the whole CSV into an in-memory table before checking what you
  asked; at 500,000 rows the peak was ~216 MB and ~2.2 s even for
  plain reading/auditing.
- **Fix:** intent gate before loading: reading, auditing and
  searching go through the 0.22.6 streaming office parser; the
  in-memory table loads only for sum/average/group-by. Measured
  after the fix: 500,001 rows, ~35 MB peak RSS, ~0.4 s, exact
  totals at 0 tokens.
- The [0.22.6](version-0.22.6.md) limits table stands as is.
- **No premium:** the free version stays complete and functional.
