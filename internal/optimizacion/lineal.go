package optimizacion

import (
	"fmt"
	"math"
)

// --- Capacidad 48: programación lineal, simplex denso ----------------------

// Sense es el sentido de una restricción lineal.
type Sense int

const (
	LessEqual    Sense = iota // a·x <= b
	GreaterEqual              // a·x >= b
	Equal                     // a·x == b
)

// LPProblem es un programa lineal denso: optimizar Objective·x sujeto a
// A[i]·x (Senses[i]) B[i], con x >= 0 siempre.
type LPProblem struct {
	Maximize  bool
	Objective []float64
	A         [][]float64
	B         []float64
	Senses    []Sense
}

// LPStatus es el estado de terminación del simplex.
type LPStatus string

const (
	LPOptimal    LPStatus = "optimal"
	LPInfeasible LPStatus = "infeasible"
	LPUnbounded  LPStatus = "unbounded"
)

// LPResult trae el estado y, si es óptimo, la solución y su valor objetivo
// (en el sentido original del problema, maximizar o minimizar).
type LPResult struct {
	Status     LPStatus
	X          []float64 // nil si no es óptimo
	Objective  float64
	Iterations int
}

const lpEps = 1e-9

// SolveLP resuelve un programa lineal con el simplex de dos fases sobre
// tablero denso y regla de Bland (sin ciclos en degeneración).
//
// Alcance declarado, tal como lo fijó la evaluación («simplex denso, alcance
// declarado»): variables x >= 0 (una variable libre se parte en x+ − x−
// antes de llamar), restricciones <=, >= y =, coeficientes densos en
// memoria. No hay variables enteras, ni dispersión, ni presolve, ni
// escalado: pensado para problemas de campo de decenas a pocos cientos de
// variables y restricciones (mezcla de fertilización de menor costo,
// raciones, presupuesto), no para reemplazar a HiGHS/scipy en problemas
// grandes o mal condicionados. Tolerancia numérica 1e-9.
func SolveLP(p LPProblem) (LPResult, error) {
	n := len(p.Objective)
	if n == 0 {
		return LPResult{}, fmt.Errorf("objetivo vacío")
	}
	m := len(p.A)
	if len(p.B) != m || len(p.Senses) != m {
		return LPResult{}, fmt.Errorf("A tiene %d filas pero B %d y Senses %d", m, len(p.B), len(p.Senses))
	}
	if err := checkFiniteSlice("Objective", p.Objective); err != nil {
		return LPResult{}, err
	}
	if err := checkFiniteSlice("B", p.B); err != nil {
		return LPResult{}, err
	}
	for i, row := range p.A {
		if len(row) != n {
			return LPResult{}, fmt.Errorf("A[%d] tiene %d columnas, se esperaban %d", i, len(row), n)
		}
		if err := checkFiniteSlice(fmt.Sprintf("A[%d]", i), row); err != nil {
			return LPResult{}, err
		}
		if p.Senses[i] < LessEqual || p.Senses[i] > Equal {
			return LPResult{}, fmt.Errorf("Senses[%d] inválido: %d", i, p.Senses[i])
		}
	}

	// Sin restricciones: óptimo en 0 salvo dirección que mejora sin cota.
	if m == 0 {
		for _, c := range p.Objective {
			if (p.Maximize && c > lpEps) || (!p.Maximize && c < -lpEps) {
				return LPResult{Status: LPUnbounded}, nil
			}
		}
		return LPResult{Status: LPOptimal, X: make([]float64, n)}, nil
	}

	// Forma estándar de minimización con b >= 0.
	type constraint struct {
		a     []float64
		b     float64
		sense Sense
	}
	cons := make([]constraint, m)
	for i := range p.A {
		a := append([]float64(nil), p.A[i]...)
		b, sense := p.B[i], p.Senses[i]
		if b < 0 {
			b = -b
			for j := range a {
				a[j] = -a[j]
			}
			switch sense {
			case LessEqual:
				sense = GreaterEqual
			case GreaterEqual:
				sense = LessEqual
			}
		}
		cons[i] = constraint{a, b, sense}
	}

	// Columnas: x (n), holguras/excedentes, artificiales.
	nSlack, nArt := 0, 0
	for _, c := range cons {
		if c.sense != Equal {
			nSlack++
		}
		if c.sense != LessEqual {
			nArt++
		}
	}
	nVars := n + nSlack + nArt
	artStart := n + nSlack
	isArt := make([]bool, nVars)
	for j := artStart; j < nVars; j++ {
		isArt[j] = true
	}

	// Tablero: filas = restricciones, última columna = lado derecho.
	tab := make([][]float64, m)
	basis := make([]int, m)
	slackCol, artCol := n, artStart
	for i, c := range cons {
		row := make([]float64, nVars+1)
		copy(row, c.a)
		row[nVars] = c.b
		switch c.sense {
		case LessEqual:
			row[slackCol] = 1
			basis[i] = slackCol
			slackCol++
		case GreaterEqual:
			row[slackCol] = -1
			slackCol++
			row[artCol] = 1
			basis[i] = artCol
			artCol++
		case Equal:
			row[artCol] = 1
			basis[i] = artCol
			artCol++
		}
		tab[i] = row
	}

	iterations := 0
	pivot := func(r, col int) {
		piv := tab[r][col]
		for j := range tab[r] {
			tab[r][j] /= piv
		}
		for i := range tab {
			if i == r {
				continue
			}
			f := tab[i][col]
			if f == 0 {
				continue
			}
			for j := range tab[i] {
				tab[i][j] -= f * tab[r][j]
			}
		}
		basis[r] = col
		iterations++
	}

	// run corre el simplex de minimización con costos dados; forbidden
	// excluye columnas (artificiales en fase 2). Devuelve false si no acotado.
	run := func(cost []float64, forbidden []bool) bool {
		for iter := 0; iter < 100000; iter++ {
			inBasis := make([]bool, nVars)
			for _, b := range basis {
				inBasis[b] = true
			}
			entering := -1
			for j := 0; j < nVars; j++ { // Bland: menor índice que mejora
				if inBasis[j] || (forbidden != nil && forbidden[j]) {
					continue
				}
				rc := cost[j]
				for i := range tab {
					rc -= cost[basis[i]] * tab[i][j]
				}
				if rc < -lpEps {
					entering = j
					break
				}
			}
			if entering < 0 {
				return true
			}
			leaving, bestRatio := -1, math.Inf(1)
			for i := range tab {
				if tab[i][entering] <= lpEps {
					continue
				}
				ratio := tab[i][nVars] / tab[i][entering]
				if ratio < bestRatio-lpEps ||
					(math.Abs(ratio-bestRatio) <= lpEps && leaving >= 0 && basis[i] < basis[leaving]) {
					leaving, bestRatio = i, ratio
				}
			}
			if leaving < 0 {
				return false
			}
			pivot(leaving, entering)
		}
		return true
	}

	// Fase 1: minimizar la suma de artificiales.
	if nArt > 0 {
		cost1 := make([]float64, nVars)
		for j := artStart; j < nVars; j++ {
			cost1[j] = 1
		}
		run(cost1, nil)
		phase1 := 0.0
		for i := range tab {
			if isArt[basis[i]] {
				phase1 += tab[i][nVars]
			}
		}
		if phase1 > 1e-7 {
			return LPResult{Status: LPInfeasible, Iterations: iterations}, nil
		}
		// Sacar artificiales de la base; filas sin pivote posible son
		// redundantes y se retiran.
		keep := make([]bool, len(tab))
		for i := range tab {
			keep[i] = true
			if !isArt[basis[i]] {
				continue
			}
			pivoted := false
			for j := 0; j < artStart; j++ {
				if math.Abs(tab[i][j]) > lpEps {
					pivot(i, j)
					pivoted = true
					break
				}
			}
			if !pivoted {
				keep[i] = false
			}
		}
		newTab := tab[:0]
		newBasis := basis[:0]
		for i := range tab {
			if keep[i] {
				newTab = append(newTab, tab[i])
				newBasis = append(newBasis, basis[i])
			}
		}
		tab, basis = newTab, newBasis
	}

	// Fase 2: objetivo original convertido a minimización.
	cost := make([]float64, nVars)
	for j := 0; j < n; j++ {
		if p.Maximize {
			cost[j] = -p.Objective[j]
		} else {
			cost[j] = p.Objective[j]
		}
	}
	if !run(cost, isArt) {
		return LPResult{Status: LPUnbounded, Iterations: iterations}, nil
	}

	x := make([]float64, n)
	for i := range tab {
		if basis[i] < n {
			v := tab[i][nVars]
			if math.Abs(v) < 1e-10 {
				v = 0
			}
			x[basis[i]] = v
		}
	}
	obj := 0.0
	for j := range x {
		obj += p.Objective[j] * x[j]
	}
	return LPResult{Status: LPOptimal, X: x, Objective: obj, Iterations: iterations}, nil
}
