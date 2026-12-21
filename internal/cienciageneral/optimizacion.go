package cienciageneral

import (
	"math"
	"sort"
)

// Limites es una caja [Min, Max] por dimensión.
type Limites struct {
	Min, Max []float64
}

func validarLimites(lim Limites) (int, error) {
	d := len(lim.Min)
	if d == 0 || len(lim.Max) != d {
		return 0, errf("límites incompatibles")
	}
	for j := 0; j < d; j++ {
		if !(lim.Max[j] > lim.Min[j]) {
			return 0, errf("límite vacío en dimensión %d", j)
		}
	}
	return d, nil
}

// ResultadoOptimizacion global.
type ResultadoOptimizacion struct {
	X            []float64
	Valor        float64
	Evaluaciones int
	Metodo       string
}

// EvolucionDiferencial minimiza f en la caja (DE/rand/1/bin con
// refinamiento Nelder-Mead final). Determinista por semilla.
func EvolucionDiferencial(f func([]float64) float64, lim Limites, poblacion, generaciones int, semilla int64) (*ResultadoOptimizacion, error) {
	d, err := validarLimites(lim)
	if err != nil {
		return nil, err
	}
	if poblacion < 4 {
		poblacion = 15 * d
	}
	if generaciones < 1 {
		generaciones = 300
	}
	r := nuevoRNG(semilla)
	evaluaciones := 0
	evaluar := func(x []float64) float64 {
		evaluaciones++
		return f(x)
	}
	pob := make([][]float64, poblacion)
	valores := make([]float64, poblacion)
	for i := range pob {
		pob[i] = make([]float64, d)
		for j := 0; j < d; j++ {
			pob[i][j] = lim.Min[j] + r.float64()*(lim.Max[j]-lim.Min[j])
		}
		valores[i] = evaluar(pob[i])
	}
	const F, CR = 0.7, 0.9
	for gen := 0; gen < generaciones; gen++ {
		for i := 0; i < poblacion; i++ {
			// Tres índices distintos de i.
			indices := map[int]bool{i: true}
			var elegidos []int
			for len(elegidos) < 3 {
				k := r.intn(poblacion)
				if !indices[k] {
					indices[k] = true
					elegidos = append(elegidos, k)
				}
			}
			a, b, c := pob[elegidos[0]], pob[elegidos[1]], pob[elegidos[2]]
			jRand := r.intn(d)
			ensayo := make([]float64, d)
			for j := 0; j < d; j++ {
				if r.float64() < CR || j == jRand {
					ensayo[j] = a[j] + F*(b[j]-c[j])
				} else {
					ensayo[j] = pob[i][j]
				}
				// Reflejar dentro de la caja.
				if ensayo[j] < lim.Min[j] {
					ensayo[j] = lim.Min[j] + math.Mod(lim.Min[j]-ensayo[j], lim.Max[j]-lim.Min[j])
				}
				if ensayo[j] > lim.Max[j] {
					ensayo[j] = lim.Max[j] - math.Mod(ensayo[j]-lim.Max[j], lim.Max[j]-lim.Min[j])
				}
			}
			if v := evaluar(ensayo); v <= valores[i] {
				pob[i], valores[i] = ensayo, v
			}
		}
	}
	mejor := 0
	for i := range valores {
		if valores[i] < valores[mejor] {
			mejor = i
		}
	}
	// Refinamiento local acotado por penalización.
	pasos := make([]float64, d)
	for j := range pasos {
		pasos[j] = 0.05 * (lim.Max[j] - lim.Min[j])
	}
	penalizada := func(x []float64) float64 {
		pen := 0.0
		for j := 0; j < d; j++ {
			if x[j] < lim.Min[j] {
				pen += (lim.Min[j] - x[j]) * (lim.Min[j] - x[j])
			}
			if x[j] > lim.Max[j] {
				pen += (x[j] - lim.Max[j]) * (x[j] - lim.Max[j])
			}
		}
		return evaluar(x) + 1e6*pen
	}
	xOpt, _, _ := nelderMead(penalizada, pob[mejor], pasos, 500)
	for j := range xOpt {
		xOpt[j] = math.Min(lim.Max[j], math.Max(lim.Min[j], xOpt[j]))
	}
	valor := evaluar(xOpt)
	if valor > valores[mejor] {
		xOpt, valor = pob[mejor], valores[mejor]
	}
	return &ResultadoOptimizacion{X: xOpt, Valor: valor, Evaluaciones: evaluaciones, Metodo: "evolución diferencial + Nelder-Mead"}, nil
}

// RecocidoSimulado minimiza f en la caja con propuesta gaussiana y
// enfriamiento geométrico, con refinamiento local final.
func RecocidoSimulado(f func([]float64) float64, lim Limites, iteraciones int, semilla int64) (*ResultadoOptimizacion, error) {
	d, err := validarLimites(lim)
	if err != nil {
		return nil, err
	}
	if iteraciones < 100 {
		iteraciones = 20000
	}
	r := nuevoRNG(semilla)
	evaluaciones := 0
	x := make([]float64, d)
	for j := range x {
		x[j] = 0.5 * (lim.Min[j] + lim.Max[j])
	}
	fx := f(x)
	evaluaciones++
	mejorX, mejorF := append([]float64(nil), x...), fx
	// Temperatura inicial por escala de f en puntos aleatorios.
	escalaF := math.Abs(fx) + 1
	t0, t1 := escalaF, escalaF*1e-8
	for iter := 0; iter < iteraciones; iter++ {
		frac := float64(iter) / float64(iteraciones)
		temp := t0 * math.Pow(t1/t0, frac)
		pasoRel := 0.3*(1-frac) + 0.001
		candidato := make([]float64, d)
		for j := range candidato {
			candidato[j] = x[j] + r.normal()*pasoRel*(lim.Max[j]-lim.Min[j])
			candidato[j] = math.Min(lim.Max[j], math.Max(lim.Min[j], candidato[j]))
		}
		fc := f(candidato)
		evaluaciones++
		if fc <= fx || r.float64() < math.Exp(-(fc-fx)/temp) {
			x, fx = candidato, fc
			if fc < mejorF {
				mejorX, mejorF = append([]float64(nil), candidato...), fc
			}
		}
	}
	pasos := make([]float64, d)
	for j := range pasos {
		pasos[j] = 0.02 * (lim.Max[j] - lim.Min[j])
	}
	penalizada := func(x []float64) float64 {
		pen := 0.0
		for j := 0; j < d; j++ {
			if x[j] < lim.Min[j] {
				pen += (lim.Min[j] - x[j]) * (lim.Min[j] - x[j])
			}
			if x[j] > lim.Max[j] {
				pen += (x[j] - lim.Max[j]) * (x[j] - lim.Max[j])
			}
		}
		evaluaciones++
		return f(x) + 1e6*pen
	}
	xOpt, _, _ := nelderMead(penalizada, mejorX, pasos, 500)
	for j := range xOpt {
		xOpt[j] = math.Min(lim.Max[j], math.Max(lim.Min[j], xOpt[j]))
	}
	if v := f(xOpt); v < mejorF {
		mejorX, mejorF = xOpt, v
	}
	evaluaciones++
	return &ResultadoOptimizacion{X: mejorX, Valor: mejorF, Evaluaciones: evaluaciones, Metodo: "recocido simulado + Nelder-Mead"}, nil
}

// --- Multiobjetivo NSGA-II ---

// PuntoPareto es una solución no dominada.
type PuntoPareto struct {
	X         []float64
	Objetivos []float64 // todos a minimizar
}

// NSGAII minimiza varios objetivos en la caja (ordenamiento no dominado
// rápido, distancia de hacinamiento, cruce SBX y mutación polinómica).
func NSGAII(objetivos func([]float64) []float64, lim Limites, poblacion, generaciones int, semilla int64) ([]PuntoPareto, error) {
	d, err := validarLimites(lim)
	if err != nil {
		return nil, err
	}
	if poblacion < 8 {
		poblacion = 60
	}
	if generaciones < 1 {
		generaciones = 200
	}
	r := nuevoRNG(semilla)
	type individuo struct {
		x            []float64
		obj          []float64
		rango        int
		hacinamiento float64
	}
	evaluarPob := func(pob []*individuo) {
		for _, ind := range pob {
			ind.obj = objetivos(ind.x)
		}
	}
	domina := func(a, b []float64) bool {
		mejorEnAlguno := false
		for i := range a {
			if a[i] > b[i] {
				return false
			}
			if a[i] < b[i] {
				mejorEnAlguno = true
			}
		}
		return mejorEnAlguno
	}
	ordenarFrentes := func(pob []*individuo) [][]*individuo {
		n := len(pob)
		dominadosPor := make([][]int, n)
		conteoDominancia := make([]int, n)
		var frentes [][]*individuo
		var frente0 []*individuo
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if i == j {
					continue
				}
				if domina(pob[i].obj, pob[j].obj) {
					dominadosPor[i] = append(dominadosPor[i], j)
				} else if domina(pob[j].obj, pob[i].obj) {
					conteoDominancia[i]++
				}
			}
			if conteoDominancia[i] == 0 {
				pob[i].rango = 0
				frente0 = append(frente0, pob[i])
			}
		}
		frentes = append(frentes, frente0)
		actual := frente0
		rango := 0
		// Mapa de puntero a índice.
		indice := map[*individuo]int{}
		for i, ind := range pob {
			indice[ind] = i
		}
		for len(actual) > 0 {
			var siguiente []*individuo
			for _, ind := range actual {
				for _, j := range dominadosPor[indice[ind]] {
					conteoDominancia[j]--
					if conteoDominancia[j] == 0 {
						pob[j].rango = rango + 1
						siguiente = append(siguiente, pob[j])
					}
				}
			}
			rango++
			if len(siguiente) > 0 {
				frentes = append(frentes, siguiente)
			}
			actual = siguiente
		}
		return frentes
	}
	hacinamiento := func(frente []*individuo) {
		if len(frente) == 0 {
			return
		}
		m := len(frente[0].obj)
		for _, ind := range frente {
			ind.hacinamiento = 0
		}
		for obj := 0; obj < m; obj++ {
			ordenado := append([]*individuo(nil), frente...)
			sort.Slice(ordenado, func(a, b int) bool { return ordenado[a].obj[obj] < ordenado[b].obj[obj] })
			ordenado[0].hacinamiento = math.Inf(1)
			ordenado[len(ordenado)-1].hacinamiento = math.Inf(1)
			rangoObj := ordenado[len(ordenado)-1].obj[obj] - ordenado[0].obj[obj]
			if rangoObj == 0 {
				continue
			}
			for i := 1; i < len(ordenado)-1; i++ {
				ordenado[i].hacinamiento += (ordenado[i+1].obj[obj] - ordenado[i-1].obj[obj]) / rangoObj
			}
		}
	}
	pob := make([]*individuo, poblacion)
	for i := range pob {
		x := make([]float64, d)
		for j := range x {
			x[j] = lim.Min[j] + r.float64()*(lim.Max[j]-lim.Min[j])
		}
		pob[i] = &individuo{x: x}
	}
	evaluarPob(pob)
	for gen := 0; gen < generaciones; gen++ {
		frentes := ordenarFrentes(pob)
		for _, frente := range frentes {
			hacinamiento(frente)
		}
		// Selección por torneo + SBX + mutación polinómica.
		torneo := func() *individuo {
			a := pob[r.intn(poblacion)]
			b := pob[r.intn(poblacion)]
			if a.rango != b.rango {
				if a.rango < b.rango {
					return a
				}
				return b
			}
			if a.hacinamiento >= b.hacinamiento {
				return a
			}
			return b
		}
		hijos := make([]*individuo, 0, poblacion)
		for len(hijos) < poblacion {
			p1, p2 := torneo(), torneo()
			h1 := make([]float64, d)
			h2 := make([]float64, d)
			for j := 0; j < d; j++ {
				// SBX eta=15.
				u := r.float64()
				var beta float64
				if u <= 0.5 {
					beta = math.Pow(2*u, 1.0/16)
				} else {
					beta = math.Pow(1/(2*(1-u)), 1.0/16)
				}
				h1[j] = 0.5 * ((1+beta)*p1.x[j] + (1-beta)*p2.x[j])
				h2[j] = 0.5 * ((1-beta)*p1.x[j] + (1+beta)*p2.x[j])
				// Mutación polinómica eta=20, prob 1/d.
				for _, h := range []*float64{&h1[j], &h2[j]} {
					if r.float64() < 1/float64(d) {
						// Mutación polinómica acotada de Deb (eta=20).
						delta1 := (*h - lim.Min[j]) / (lim.Max[j] - lim.Min[j])
						delta2 := (lim.Max[j] - *h) / (lim.Max[j] - lim.Min[j])
						u := r.float64()
						var deltaq float64
						if u <= 0.5 {
							xy := 1 - delta1
							val := 2*u + (1-2*u)*math.Pow(xy, 21)
							deltaq = math.Pow(val, 1.0/21) - 1
						} else {
							xy := 1 - delta2
							val := 2*(1-u) + 2*(u-0.5)*math.Pow(xy, 21)
							deltaq = 1 - math.Pow(val, 1.0/21)
						}
						*h += deltaq * (lim.Max[j] - lim.Min[j])
					}
					*h = math.Min(lim.Max[j], math.Max(lim.Min[j], *h))
				}
			}
			hijos = append(hijos, &individuo{x: h1})
			if len(hijos) < poblacion {
				hijos = append(hijos, &individuo{x: h2})
			}
		}
		evaluarPob(hijos)
		// Supervivencia elitista.
		combinada := append(append([]*individuo(nil), pob...), hijos...)
		frentes = ordenarFrentes(combinada)
		var nueva []*individuo
		for _, frente := range frentes {
			hacinamiento(frente)
			if len(nueva)+len(frente) <= poblacion {
				nueva = append(nueva, frente...)
			} else {
				ordenado := append([]*individuo(nil), frente...)
				sort.Slice(ordenado, func(a, b int) bool { return ordenado[a].hacinamiento > ordenado[b].hacinamiento })
				nueva = append(nueva, ordenado[:poblacion-len(nueva)]...)
				break
			}
		}
		pob = nueva
	}
	frentes := ordenarFrentes(pob)
	var frente []PuntoPareto
	if len(frentes) > 0 {
		for _, ind := range frentes[0] {
			frente = append(frente, PuntoPareto{X: ind.x, Objetivos: ind.obj})
		}
	}
	sort.Slice(frente, func(a, b int) bool { return frente[a].Objetivos[0] < frente[b].Objetivos[0] })
	return frente, nil
}

// Hipervolumen2D del frente respecto a un punto de referencia (peor que
// todos), para dos objetivos a minimizar.
func Hipervolumen2D(frente []PuntoPareto, referencia [2]float64) float64 {
	ordenado := append([]PuntoPareto(nil), frente...)
	sort.Slice(ordenado, func(a, b int) bool { return ordenado[a].Objetivos[0] < ordenado[b].Objetivos[0] })
	hv := 0.0
	mejorY := referencia[1]
	for _, p := range ordenado {
		if p.Objetivos[1] < mejorY {
			hv += (referencia[0] - p.Objetivos[0]) * (mejorY - p.Objetivos[1])
			mejorY = p.Objetivos[1]
		}
	}
	return hv
}
