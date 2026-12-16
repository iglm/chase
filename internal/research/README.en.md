# internal/research — local scientific research, 0 tokens

Chase's deterministic research core. Go standard library only, no
dependencies on other Chase packages, no model, and **no network by
default**: local first. It never reads any private brain or memory; it
stores only research state (plan, sources, verdicts) in 0600 files the
caller chooses.

## What it does

- **Labelled evidence** (`research.go`): labels `[directa]`,
  `[extrapolación]`, `[por verificar]`, `[preprint]`, `[opinión]`,
  `[cautela]`; ranked source strength (meta-analysis → … → opinion).
  Opinion is context, never evidence, and neither opinion nor a preprint
  alone can carry a dose or recommendation. A source without a
  consultation date counts as not read.
- **Citation verification** (`citation.go`): normalizes DOIs and diffs a
  draft citation against the real record (Crossref/publisher/regional
  index): DOI, title (similarity ≥ 0.80), first author, author count,
  year, journal, volume, pages. Verdicts: `verificada`, `discrepancia`,
  `no_localizada` († with reason), `no_verificable`. `Bibliography`
  admits only verified citations and returns excluded ones with reasons.
- **DOI retraction cache** (`retraction.go`): local JSON cache (0600,
  atomic writes, 30-day TTL, pruning). `Check` answers from a fresh cache
  (0 network); offline it returns a stale verdict flagged `Stale` or an
  honest `desconocido`, never a fabricated "clean". The only network path
  is `CrossrefFetcher`, constructed explicitly by the caller: it reads
  `update-to` notices (retraction > concern > correction) and
  `is-retracted-by`/`is-corrected-by` relations; 404 = `no_localizado`.
- **Budgeted plan, checkpoint, citation gate** (`plan.go`): exact
  question + decision criterion before searching; 3–5 non-overlapping
  fronts; closed per-front budget (default 10 searches, house range
  8–12) and **0 tokens by default** — `SpendTokens` fails closed until
  the caller deliberately raises the cap. Search log with lane, exact
  query, hits/selected, and a mandatory consequence for every
  "not found"; saturation after 2 passes with no new primary sources; a
  stuck front is cancelled with a reason while the rest continue.
  `SaveCheckpoint`/`LoadCheckpoint` resume without losing state. `Gate`
  blocks closing when a load-bearing claim (recommendation/dose/
  conclusion) is `[por verificar]`, untriangulated (<2 independent
  origins), backed by an unverified citation or a retracted/not-found/
  concern/unchecked DOI, or when conflict/gap lists are missing.

## Tests

```bash
go test ./internal/research/...
go vet ./internal/research/...
```
