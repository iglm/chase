package cienciageneral

import (
	"math"
	"sort"
)

// MetodoComparacion es el procedimiento de comparaciones múltiples.
type MetodoComparacion string

const (
	MetodoTukey  MetodoComparacion = "tukey"
	MetodoLSD    MetodoComparacion = "lsd" // diferencia mínima significativa (Fisher)
	MetodoDuncan MetodoComparacion = "duncan"
)

// ResultadoComparacion es una media con su grupo de letras.
type ResultadoComparacion struct {
	Tratamiento string
	Media       float64
	Letras      string // p. ej. "a", "ab", "bc"
}

// ComparacionPar es la comparación de un par de medias.
type ComparacionPar struct {
	A, B          string
	Diferencia    float64 // mediaA - mediaB
	Critico       float64 // diferencia crítica del método para este par
	Significativa bool
	P             float64 // p-valor cuando el método lo define (Tukey/LSD); NaN en Duncan
}

// SalidaComparaciones reúne letras, pares y el valor crítico de referencia.
type SalidaComparaciones struct {
	Metodo    MetodoComparacion
	Alfa      float64
	Ordenadas []ResultadoComparacion // medias descendentes con letras
	Pares     []ComparacionPar
	// Critico es la diferencia crítica para pares adyacentes en el orden
	// (en Duncan crece con la amplitud del rango; ver Pares).
	Critico float64
}

// CompararMedias aplica Tukey HSD, LSD de Fisher o Duncan a medias con
// error cuadrático medio del ANOVA (mse), grados de libertad del error
// (glError) y repeticiones por tratamiento (r, balanceado). Las letras
// forman una representación compacta válida: dos medias comparten letra
// si y solo si no difieren significativamente (cobertura por cliques
// maximales del grafo de no-significancia).
func CompararMedias(nombres []string, medias []float64, mse float64, glError, r int, alfa float64, metodo MetodoComparacion) (*SalidaComparaciones, error) {
	if len(nombres) != len(medias) || len(nombres) < 2 {
		return nil, errf("nombres y medias deben coincidir y ser >= 2")
	}
	if mse <= 0 || glError < 1 || r < 1 {
		return nil, errf("mse, glError y r deben ser positivos")
	}
	if alfa <= 0 || alfa >= 1 {
		return nil, errf("alfa fuera de (0,1)")
	}
	k := len(nombres)
	orden := make([]int, k)
	for i := range orden {
		orden[i] = i
	}
	sort.Slice(orden, func(a, b int) bool { return medias[orden[a]] > medias[orden[b]] })
	seMedia := math.Sqrt(mse / float64(r))
	seDif := math.Sqrt(2 * mse / float64(r))

	criticoPar := func(amplitud int) float64 {
		switch metodo {
		case MetodoTukey:
			return RangoEstudiantizadoCuantil(1-alfa, k, float64(glError)) * seMedia
		case MetodoLSD:
			return TCuantil(1-alfa/2, float64(glError)) * seDif
		case MetodoDuncan:
			// Nivel de protección de Duncan para amplitud p.
			alfaP := 1 - math.Pow(1-alfa, float64(amplitud-1))
			return RangoEstudiantizadoCuantil(1-alfaP, amplitud, float64(glError)) * seMedia
		}
		return math.NaN()
	}
	if metodo != MetodoTukey && metodo != MetodoLSD && metodo != MetodoDuncan {
		return nil, errf("método desconocido %q", metodo)
	}
	// Cache de críticos por amplitud (Duncan) para no reintegrar.
	cacheCrit := map[int]float64{}
	crit := func(amplitud int) float64 {
		if v, ok := cacheCrit[amplitud]; ok {
			return v
		}
		v := criticoPar(amplitud)
		cacheCrit[amplitud] = v
		return v
	}

	// Matriz de significancia en el orden descendente.
	sig := make([][]bool, k)
	for i := range sig {
		sig[i] = make([]bool, k)
	}
	salida := &SalidaComparaciones{Metodo: metodo, Alfa: alfa, Critico: crit(2)}
	for i := 0; i < k; i++ {
		for j := i + 1; j < k; j++ {
			amplitud := j - i + 1
			c := crit(amplitud)
			dif := medias[orden[i]] - medias[orden[j]]
			esSig := dif > c
			sig[i][j], sig[j][i] = esSig, esSig
			p := math.NaN()
			switch metodo {
			case MetodoTukey:
				q := dif / seMedia
				p = 1 - rangoEstudiantizadoCDF(q, k, float64(glError))
			case MetodoLSD:
				t := dif / seDif
				p = 2 * (1 - TCDF(math.Abs(t), float64(glError)))
			}
			salida.Pares = append(salida.Pares, ComparacionPar{
				A: nombres[orden[i]], B: nombres[orden[j]],
				Diferencia: dif, Critico: c, Significativa: esSig, P: p,
			})
		}
	}
	letras := letrasCompactas(sig)
	for pos, idx := range orden {
		salida.Ordenadas = append(salida.Ordenadas, ResultadoComparacion{
			Tratamiento: nombres[idx], Media: medias[idx], Letras: letras[pos],
		})
	}
	return salida, nil
}

// letrasCompactas construye la representación compacta de letras desde
// la matriz de significancia (orden descendente): cliques maximales del
// grafo de no-significancia que cubren todas las aristas no significativas
// y todos los vértices, elegidas vorazmente por cobertura nueva.
func letrasCompactas(sig [][]bool) []string {
	k := len(sig)
	ady := make([][]bool, k)
	for i := range ady {
		ady[i] = make([]bool, k)
		for j := range ady[i] {
			ady[i][j] = i != j && !sig[i][j]
		}
	}
	cliques := cliquesMaximales(ady)
	// Aristas no significativas por cubrir (i<j) y vértices.
	type arista struct{ i, j int }
	pendientes := map[arista]bool{}
	for i := 0; i < k; i++ {
		for j := i + 1; j < k; j++ {
			if !sig[i][j] {
				pendientes[arista{i, j}] = true
			}
		}
	}
	cubiertoVertice := make([]bool, k)
	var elegidas [][]int
	for len(pendientes) > 0 {
		mejor, mejorGanancia := -1, -1
		for ci, cl := range cliques {
			ganancia := 0
			for a := 0; a < len(cl); a++ {
				for b := a + 1; b < len(cl); b++ {
					i, j := cl[a], cl[b]
					if i > j {
						i, j = j, i
					}
					if pendientes[arista{i, j}] {
						ganancia++
					}
				}
			}
			if ganancia > mejorGanancia {
				mejor, mejorGanancia = ci, ganancia
			}
		}
		if mejor < 0 || mejorGanancia == 0 {
			break
		}
		cl := cliques[mejor]
		elegidas = append(elegidas, cl)
		for a := 0; a < len(cl); a++ {
			cubiertoVertice[cl[a]] = true
			for b := a + 1; b < len(cl); b++ {
				i, j := cl[a], cl[b]
				if i > j {
					i, j = j, i
				}
				delete(pendientes, arista{i, j})
			}
		}
	}
	// Vértices aislados (significativos contra todos) reciben letra propia.
	for i := 0; i < k; i++ {
		if !cubiertoVertice[i] {
			elegidas = append(elegidas, []int{i})
			cubiertoVertice[i] = true
		}
	}
	// Ordenar letras por la mejor media que contienen (posición menor).
	sort.Slice(elegidas, func(a, b int) bool {
		ma, mb := k, k
		for _, v := range elegidas[a] {
			if v < ma {
				ma = v
			}
		}
		for _, v := range elegidas[b] {
			if v < mb {
				mb = v
			}
		}
		return ma < mb
	})
	nombreLetra := func(i int) string {
		// a..z, aa..az, ba.. (suficiente para cuadros de campo)
		s := ""
		for {
			s = string(rune('a'+i%26)) + s
			i = i/26 - 1
			if i < 0 {
				break
			}
		}
		return s
	}
	letras := make([]string, k)
	for li, cl := range elegidas {
		for _, v := range cl {
			letras[v] += nombreLetra(li)
		}
	}
	return letras
}

// cliquesMaximales por Bron-Kerbosch con pivote.
func cliquesMaximales(ady [][]bool) [][]int {
	k := len(ady)
	var resultado [][]int
	var bk func(R, P, X []int)
	contiene := func(s []int, v int) bool {
		for _, x := range s {
			if x == v {
				return true
			}
		}
		return false
	}
	bk = func(R, P, X []int) {
		if len(P) == 0 && len(X) == 0 {
			resultado = append(resultado, append([]int(nil), R...))
			return
		}
		// Pivote: vértice de P∪X con más vecinos en P.
		pivote, mejor := -1, -1
		for _, u := range append(append([]int(nil), P...), X...) {
			cuenta := 0
			for _, v := range P {
				if ady[u][v] {
					cuenta++
				}
			}
			if cuenta > mejor {
				mejor, pivote = cuenta, u
			}
		}
		candidatos := append([]int(nil), P...)
		for _, v := range candidatos {
			if pivote >= 0 && ady[pivote][v] {
				continue
			}
			var Pn, Xn []int
			for _, w := range P {
				if ady[v][w] {
					Pn = append(Pn, w)
				}
			}
			for _, w := range X {
				if ady[v][w] {
					Xn = append(Xn, w)
				}
			}
			bk(append(append([]int(nil), R...), v), Pn, Xn)
			// Mover v de P a X.
			var Pnuevo []int
			for _, w := range P {
				if w != v {
					Pnuevo = append(Pnuevo, w)
				}
			}
			P = Pnuevo
			if !contiene(X, v) {
				X = append(X, v)
			}
		}
	}
	P := make([]int, k)
	for i := range P {
		P[i] = i
	}
	bk(nil, P, nil)
	return resultado
}
