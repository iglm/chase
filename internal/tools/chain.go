package tools

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Multi-step local chaining ("encadenamiento"): serious problems
// whose answer is a chain of dependent computations — density →
// plants → mortality → replanting, cherry → parchment → cargas →
// income, loan payment → total → interest → balance, regression
// slope → intercept → correlation → prediction. Each solver below
// extracts the labeled inputs from natural Spanish/English text,
// runs the whole chain deterministically in-process (0 tokens, no
// model, no network) and renders every step with its formula and
// substituted numbers, plus an inverse/consistency verification,
// so the owner can audit each link instead of trusting a bare
// result.
//
// Claiming rule (same contract as the rest of the package, only
// stricter): a solver claims a message ONLY when its domain
// signals are present AND every input it needs parsed cleanly.
// Incomplete or advice-seeking phrasing falls through untouched,
// so the model still gets open questions. When the inputs are
// complete but mathematically impossible (zero variance in a
// regression, k > n in a binomial), the solver claims the message
// and says so in plain language instead of letting the model
// improvise a number.

// chainStep is one verifiable link: what it computes, the formula
// with the actual numbers substituted, and the value it produced.
// Later steps consume earlier values, which is what makes the
// chain auditable: changing an input changes every step below it.
type chainStep struct {
	label    string
	formula  string
	value    float64
	unit     string
	decimals int // -1 = chain default
}

// chain accumulates steps, notes and one verification line.
type chain struct {
	title  string
	steps  []chainStep
	notes  []string
	verify string
	// dot asks for plain decimal-point output with fixed decimals
	// ("con 2 decimales y punto decimal"), as serious exercises and
	// benchmarks request; otherwise numbers render Spanish-style.
	dot    bool
	defDec int
}

func newChain(title, folded string) *chain {
	c := &chain{title: title, defDec: 2}
	if strings.Contains(folded, "punto decimal") ||
		strings.Contains(folded, "decimal point") {
		c.dot = true
	}
	if m := regexp.MustCompile(`(\d+)\s+decimales`).FindStringSubmatch(folded); m != nil {
		if d, err := strconv.Atoi(m[1]); err == nil && d >= 0 && d <= 8 {
			c.defDec = d
			c.dot = true
		}
	}
	if hasAny(folded, "como enteros", "con enteros", "enteros en cop",
		"matriz completa con enteros") {
		c.defDec = 0
	}
	return c
}

// add appends a step and returns its value, so solvers can feed it
// straight into the next link: total := c.add("Total", ..., a*b, "COP", -1)
func (c *chain) add(label, formula string, value float64, unit string, decimals int) float64 {
	c.steps = append(c.steps, chainStep{label, formula, value, unit, decimals})
	return value
}

func (c *chain) note(s string) { c.notes = append(c.notes, s) }

// n formats an input/intermediate for formula substitution,
// trimming binary floating-point noise (-6.400000000000006 → -6.4).
func (c *chain) n(v float64) string {
	if c.dot {
		if v != 0 && (math.Abs(v) >= 1e15 || math.Abs(v) < 1e-9) {
			return strconv.FormatFloat(v, 'g', 10, 64)
		}
		return strconv.FormatFloat(roundTo(v, 10), 'f', -1, 64)
	}
	return formatNumber(v)
}

// f formats a step result honoring the requested decimals.
func (c *chain) f(v float64, decimals int) string {
	if decimals < 0 {
		decimals = c.defDec
	}
	if roundTo(v, decimals) == 0 {
		v = 0 // never render "-0.00"
	}
	if c.dot {
		return strconv.FormatFloat(v, 'f', decimals, 64)
	}
	return formatNumber(roundTo(v, decimals))
}

func (c *chain) render() (string, bool) {
	for _, s := range c.steps {
		if !isFinite(s.value) {
			return nonFiniteMsg, true
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s (cálculo encadenado local, 0 tokens, sin modelo):\n", c.title)
	for i, s := range c.steps {
		unit := ""
		if s.unit != "" {
			unit = " " + s.unit
		}
		fmt.Fprintf(&b, "%d. %s: %s = %s%s\n", i+1, s.label, s.formula, c.f(s.value, s.decimals), unit)
	}
	for _, nt := range c.notes {
		fmt.Fprintf(&b, "%s\n", nt)
	}
	if c.verify != "" {
		fmt.Fprintf(&b, "Verificación: %s\n", c.verify)
	}
	return strings.TrimRight(b.String(), "\n"), true
}

// --- input extraction helpers -------------------------------------
//
// All helpers work on folded text (lowercase, accents stripped) and
// reuse parseNumber, so "2,4", "2.4", "18.000.000" and "1,000,000"
// all mean what the rest of the package means by them.

// findNum returns the first capture group of the first pattern that
// matches, parsed as a number.
func findNum(folded string, patterns ...string) (float64, bool) {
	for _, p := range patterns {
		m := regexp.MustCompile(p).FindStringSubmatch(folded)
		if m == nil {
			continue
		}
		for _, g := range m[1:] {
			if v, ok := parseNumber(g); ok {
				return v, true
			}
		}
	}
	return 0, false
}

const num = `(` + unsignedNumberPattern + `)`
const snum = `(` + numberPattern + `)`

// bracketLists returns every [...] list of numbers in order. Items
// split on commas, or on semicolons when present (then a comma
// inside an item is a decimal comma).
func bracketLists(folded string) [][]float64 {
	var out [][]float64
	for _, m := range regexp.MustCompile(`\[([^\]]*)\]`).FindAllStringSubmatch(folded, -1) {
		inner := strings.TrimSpace(m[1])
		if inner == "" {
			continue
		}
		sep := ","
		if strings.Contains(inner, ";") {
			sep = ";"
		}
		var vals []float64
		ok := true
		for _, tok := range strings.Split(inner, sep) {
			tok = strings.TrimSpace(tok)
			if tok == "" {
				continue
			}
			v, good := parseNumber(tok)
			if !good {
				// A token like "4000000 cop" still carries its number.
				if ns := numbersIn(tok); len(ns) == 1 {
					v, good = ns[0], true
				}
			}
			if !good {
				ok = false
				break
			}
			vals = append(vals, v)
		}
		if ok && len(vals) > 0 {
			out = append(out, vals)
		}
	}
	return out
}

// listAfter returns the bracket list that follows a label such as
// "x=", "flujos" or "ingresos", searching only past the label.
// An assignment form ("x=", "y =") wins over a bare mention: in
// "producción (y) según altitud (x): x=[...], y=[...]" the first
// bare "y" precedes the x list, and reading it would regress x
// on itself.
func listAfter(folded, label string) ([]float64, bool) {
	idx := -1
	for _, form := range []string{label + "=", label + " =", label + ":"} {
		if i := strings.Index(folded, form); i >= 0 {
			idx = i
			break
		}
	}
	if idx < 0 {
		idx = strings.Index(folded, label)
	}
	if idx < 0 {
		return nil, false
	}
	lists := bracketLists(folded[idx:])
	if len(lists) == 0 {
		return nil, false
	}
	return lists[0], true
}

func hasAny(folded string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(folded, w) {
			return true
		}
	}
	return false
}

// positive guards a solver input: present, finite and > 0.
func positive(v float64, ok bool) bool { return ok && v > 0 && isFinite(v) }

var chainSolvers = []func(string) (string, bool){
	// Statistics / regression first: their bracket lists must not
	// be read as money flows by the finance solvers.
	solveRegression,
	solveDescriptiveStats,
	solveBinomial,
	solveAUDPC,
	solveLinearProgram,
	// Finance.
	solveLoan,
	solveNPV,
	solveFisher,
	solveBreakEven,
	solveCashFlow,
	solveProfitMatrix,
	solveDepreciation,
	solveHarvestCrew,
	solveCoffeePrice,
	// Coffee / dose / field chains.
	solveNutrientSources,
	solveDensityMortality,
	solveCherryToIncome,
	solveBrocaMonitoring,
	solveDilution,
	solveIrrigation,
	solveDrying,
	solveIntercrop,
	solveTrapezoidLot,
	solveSprayerTank,
	solveMultiConvert,
}

// tryChain is registered first in Try: a complete multi-step
// problem must be chained whole, never partially claimed by a
// single-step tool (density alone, one percentage, one average).
// The gate keeps ordinary chat out: digits plus a calculation
// signal are required before any solver even looks.
func tryChain(orig, folded string) (string, bool) {
	if !strings.ContainsAny(folded, "0123456789") {
		return "", false
	}
	if !hasAny(folded, "calcula", "calculate", "cuanto", "cuantos",
		"cuantas", "how much", "how many", "ajusta", "regresion",
		"regression", "convierte", "convert", "construye", "matriz",
		"optimo", "saldo", "vpn", "npv", "audpc") {
		return "", false
	}
	// Advice without complete data belongs to the model; solvers
	// already require every input, this just saves the scan and
	// protects recommendation questions that happen to carry a
	// stray number.
	for _, solve := range chainSolvers {
		if out, ok := solve(folded); ok {
			return out, true
		}
	}
	return "", false
}

// ceilDiv is math.Ceil(a/b) with the floating-point guard that
// 1400/200 must be 7 tanks, never 8 from a 7.000000001 quotient.
func ceilDiv(a, b float64) float64 {
	q := a / b
	if math.Abs(q-math.Round(q)) < 1e-9 {
		return math.Round(q)
	}
	return math.Ceil(q)
}
