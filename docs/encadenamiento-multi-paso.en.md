# Multi-step chaining: serious problems without a model

[Español](encadenamiento-multi-paso.md) · [English](encadenamiento-multi-paso.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

The 2026-12-15 professional benchmark left an honest picture:
whatever a single local tool could execute came out exact and
free, but the 25 serious multi-step tasks (finance, regression,
dose/coffee) scored 0/25 without a model, because each answer is
a **chain** of dependent computations — density → plants →
mortality → replanting; cherry → parchment → cargas → income;
payment → total → interest → balance — and no single-step tool
could claim the whole problem. This document describes the
chaining that closes that gap: those same problems are now
solved **inside the binary, at 0 tokens, with no model and no
network**, with every step and its verification in plain sight.
Background design: [herramientas-locales.en.md](herramientas-locales.en.md)
· benchmark: [benchmark-profesional.en.md](benchmark-profesional.en.md).

## What is chained today

Everything lives in `internal/tools` (`chain.go` engine and input
extraction, `chain_finance.go`, `chain_stats.go`,
`chain_agro.go`), Go standard library only, and it reaches the
APK inside the same binary at the next stable release, with no
rebuild for this change alone.

| Family | Chains |
|---|---|
| Finance | Equal-payment loan (annuity: payment → total → interest → balance after payment k); NPV with per-year present values, the NPV>0 criterion and interpolated simple payback; exact Fisher real rate → nominal amount → purchasing power; break-even (margin → cargas → cargas/ha → kg); month-by-month cash flow → minimum balance → minimum credit; profit matrix yield×price−cost cell by cell + break-even yield; linear depreciation → cost/hour → annual cost; harvest pickers (ceiling) → daily/total cost → cost per kg; carga price from bolsa+differential+TRM with yield-factor adjustment |
| Regression & statistics | Least squares x/y (means → Sxx/Sxy → slope → intercept → r and R² → prediction, with the warning that correlation does not prove causation); descriptive statistics (mean → sample standard deviation → standard error → 95% CI); binomial (expected value, P(exactly k), P(at least 1)); AUDPC by trapezoids → relative AUDPC → daily increase; two-variable linear programming by feasible vertices |
| Dose & coffee | Nutrients N/P2O5/K2O → kg/ha of each commercial source → total kg → whole bags rounded up → total cost; density → plants sown → alive after mortality → replanting; cherry → dry parchment → cargas → gross income and price/kg; borer monitoring → infestation → excess over threshold → estimated loss; dilution C1V1=C2V2 → water → plants → hectares; irrigation depth→net/gross volume→hours; wet-basis drying with constant dry matter; coffee+plantain intercrop → production → income; trapezoid lot → useful area → plants; sprayer tank → broth → tanks → active ingredient; multi-unit conversion kg→cargas/arrobas/sacks/quintals with whole sacks and remainder |

## Verifiable steps, not just the result

Every answer carries the header "cálculo encadenado local,
0 tokens, sin modelo" (local chained calculation, 0 tokens, no
model), numbered steps with the formula and the actual numbers
substituted, criterion notes where they apply (NPV>0, threshold
exceeded or not, correlation ≠ causation), and a final
**Verificación** line that closes the loop by the inverse path:
amortizing the payment returns the balance to ≈0, the regression
line passes through (x̄, ȳ), alive + replanting = initial
sowing, minimum balance + minimum credit = 0, bags bought cover
the kg needed. If a link is wrong, you can see at which step and
with which numbers, like in an extensionist's notebook.

Formatting follows the request: "con 2 decimales y punto decimal"
(2 decimals, decimal point) comes out exactly so, with no
thousands separators; "como enteros" (as integers) comes out
whole; with no format instruction, numbers render Spanish-style
(thousands with a dot, decimal comma).

## When it claims a message, and when it does not

A stricter rule than the single-step tools: a solver claims the
message **only if** its domain signals are present **and** every
input it needs was extracted cleanly from the natural-language
text (numbers with decimal comma or point, Colombian thousands
format, bracketed lists). If a datum is missing or the question
asks for a recommendation ("which fertilizer do you recommend?",
"is a coffee loan worth it?"), chaining does not touch the
message and the open question follows its normal route to the
model. If the inputs are complete but mathematically impossible
(zero variance in the regression, k>n in the binomial, diluting
to concentrate, a price that does not beat variable cost), it
answers with the error in plain language at 0 tokens instead of
letting the model improvise a figure. No constant is assumed
silently: every equivalence used (125 kg per carga, 10 m³ per
mm·ha, density 1 kg/L) appears in the formula of the step that
uses it, and equivalences declared by the exercise itself win
over house defaults.

In the router, chaining runs **first** inside `tools.Try`: a
complete problem is chained whole, never half-claimed by a
single-step tool (density alone, one percentage alone). Frequent
work keeps costing 0 tokens and the model only enters for open
questions or synthesis, as the tool-first design requires.

## Example

> Un crédito cafetero de 18000000 COP se paga en 36 cuotas
> mensuales iguales con interés de 1.4% mensual vencido, sin
> seguros ni comisiones. Calcula cuota mensual, total pagado,
> intereses totales y saldo después de pagar la cuota 12.
> Resultados con 2 decimales y punto decimal.

```text
Crédito en cuotas iguales (anualidad) (cálculo encadenado local, 0 tokens, sin modelo):
1. Cuota mensual: P·i/(1−(1+i)^−n) = 18000000·0.014/(1−(1+0.014)^−36) = 639958.86 COP
2. Total pagado (capital + intereses): cuota·n = 639958.86·36 = 23038519.10 COP
3. Intereses totales: total − capital = 23038519.10 − 18000000 = 5038519.10 COP
4. Saldo después de la cuota 12: P(1+i)^k − cuota·((1+i)^k−1)/i, k=12 = 12968751.90 COP
Verificación: amortizando esa cuota las 36 veces el saldo final es 0.00 COP (≈ 0).
```

If the loan carries insurance, it is never silently ignored:
"seguro de vida de 15000 COP mensual" (fixed) or "seguro de
0.05% mensual sobre el saldo" (declining, simulated month by
month) enter as their own steps —total insurance, payment with
insurance and total paid with insurance— declaring that insurance
does not amortize principal.

## How it is verified

`internal/tools/chain_test.go` runs the 25 serious tasks from
the professional benchmark exactly as they appear in
`benchmarks/benchmark-profesional-2026-12-15/tareas-serias-matematicas.json`
and requires every expected value (`espera[]`, normalizing
thousands separators as the benchmark itself prescribes) to
appear in the answer, with numbered steps, a verification line
and the 0-token declaration: 25/25 today, against the 0/25
recorded before chaining existed. Variants with different
numbers prove the solvers compute from the data instead of
recognizing prompts; incomplete/recommendation cases prove they
do not hijack open questions; impossible cases prove the
declared error. `go vet ./internal/tools/` and
`go test ./internal/tools/` are green without breaking the
package's existing tests.

Honest limits: the parser is pattern-based over basic
Spanish/English, not a natural-language engine; a very different
phrasing of the labeled data may not claim and will fall through
to the model, which is the safe failure. The benchmark's serious
**data** tasks (CSV, folder, PDF) are a separate batch: this
chaining covers the mathematics/finance/coffee family.
