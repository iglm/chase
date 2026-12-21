package cienciageneral

import (
	"math"
	"sort"
)

// OpcionesBoosting acota el gradient boosting por histogramas.
type OpcionesBoosting struct {
	Arboles         int     // defecto 300
	ProfundidadMax  int     // defecto 4, máximo 8
	TasaAprendizaje float64 // defecto 0.08
	MinHojas        int     // mínimo de muestras por hoja, defecto 10
	LambdaL2        float64 // regularización de hojas, defecto 1
	Submuestra      float64 // fracción de filas por árbol (0,1], defecto 1
	// Clasificacion binaria (y en {0,1}, pérdida logarítmica) o regresión
	// (pérdida cuadrática).
	Clasificacion bool
	Semilla       int64
}

// ResultadoBoosting es el modelo entrenado.
type ResultadoBoosting struct {
	Opciones             OpcionesBoosting
	Importancias         []float64 // ganancia total por característica, normalizada a 1
	PerdidaEntrenamiento []float64 // por árbol
	arboles              []*nodoBoost
	valorInicial         float64
	umbrales             [][]float64 // bordes de bins por característica
}

type nodoBoost struct {
	esHoja         bool
	valor          float64
	caracteristica int
	bin            int // división: bin <= bin va a la izquierda
	izq, der       *nodoBoost
}

// BoostingHistogramas entrena gradient boosting con histogramas de
// gradiente/hessiano por bins de cuantiles (<=255 bins). Acotado:
// n y d de campo; sin valores faltantes (declarado).
func BoostingHistogramas(X [][]float64, y []float64, opciones OpcionesBoosting) (*ResultadoBoosting, error) {
	n, d, err := validarMatriz(X, "X")
	if err != nil {
		return nil, err
	}
	if len(y) != n {
		return nil, errf("y con %d valores para %d filas", len(y), n)
	}
	if opciones.Arboles <= 0 {
		opciones.Arboles = 300
	}
	if opciones.ProfundidadMax <= 0 {
		opciones.ProfundidadMax = 4
	}
	if opciones.ProfundidadMax > 8 {
		return nil, errf("profundidad máxima acotada a 8")
	}
	if opciones.TasaAprendizaje <= 0 {
		opciones.TasaAprendizaje = 0.08
	}
	if opciones.MinHojas <= 0 {
		opciones.MinHojas = 10
	}
	if opciones.LambdaL2 < 0 {
		return nil, errf("lambdaL2 negativa")
	}
	if opciones.Submuestra <= 0 || opciones.Submuestra > 1 {
		opciones.Submuestra = 1
	}
	if opciones.Clasificacion {
		for i, v := range y {
			if v != 0 && v != 1 {
				return nil, errf("clasificación binaria exige y en {0,1}, fila %d", i)
			}
		}
	}
	// Bins por cuantiles (<=255).
	const maxBins = 255
	umbrales := make([][]float64, d)
	bins := make([][]uint8, n)
	for i := range bins {
		bins[i] = make([]uint8, d)
	}
	for j := 0; j < d; j++ {
		col := make([]float64, n)
		for i := 0; i < n; i++ {
			col[i] = X[i][j]
		}
		ordenada := append([]float64(nil), col...)
		sort.Float64s(ordenada)
		var bordes []float64
		for b := 1; b < maxBins; b++ {
			p := float64(b) / maxBins
			v := cuantilOrdenado(ordenada, p)
			if len(bordes) == 0 || v > bordes[len(bordes)-1] {
				bordes = append(bordes, v)
			}
		}
		umbrales[j] = bordes
		for i := 0; i < n; i++ {
			bins[i][j] = uint8(sort.Search(len(bordes), func(k int) bool { return X[i][j] <= bordes[k] }))
		}
	}
	res := &ResultadoBoosting{Opciones: opciones, umbrales: umbrales,
		Importancias: make([]float64, d)}
	// Valor inicial.
	if opciones.Clasificacion {
		p := media(y)
		p = math.Min(1-1e-6, math.Max(1e-6, p))
		res.valorInicial = math.Log(p / (1 - p))
	} else {
		res.valorInicial = media(y)
	}
	pred := make([]float64, n)
	for i := range pred {
		pred[i] = res.valorInicial
	}
	r := nuevoRNG(opciones.Semilla)
	for arbol := 0; arbol < opciones.Arboles; arbol++ {
		grad := make([]float64, n)
		hess := make([]float64, n)
		for i := 0; i < n; i++ {
			if opciones.Clasificacion {
				p := 1 / (1 + math.Exp(-pred[i]))
				grad[i] = p - y[i]
				hess[i] = math.Max(p*(1-p), 1e-6)
			} else {
				grad[i] = pred[i] - y[i]
				hess[i] = 1
			}
		}
		// Submuestra de filas.
		filas := make([]int, n)
		for i := range filas {
			filas[i] = i
		}
		if opciones.Submuestra < 1 {
			r.shuffle(filas)
			filas = filas[:max(1, int(opciones.Submuestra*float64(n)))]
		}
		nodo := construirNodoBoost(bins, grad, hess, filas, 0, opciones, res.Importancias)
		res.arboles = append(res.arboles, nodo)
		for i := 0; i < n; i++ {
			pred[i] += opciones.TasaAprendizaje * predecirNodoBoost(nodo, bins[i])
		}
		res.PerdidaEntrenamiento = append(res.PerdidaEntrenamiento, perdidaBoost(y, pred, opciones.Clasificacion))
	}
	sumaImp := 0.0
	for _, v := range res.Importancias {
		sumaImp += v
	}
	if sumaImp > 0 {
		for j := range res.Importancias {
			res.Importancias[j] /= sumaImp
		}
	}
	return res, nil
}

func perdidaBoost(y, pred []float64, clasificacion bool) float64 {
	suma := 0.0
	for i := range y {
		if clasificacion {
			p := 1 / (1 + math.Exp(-pred[i]))
			p = math.Min(1-1e-12, math.Max(1e-12, p))
			suma += -(y[i]*math.Log(p) + (1-y[i])*math.Log(1-p))
		} else {
			suma += 0.5 * (y[i] - pred[i]) * (y[i] - pred[i])
		}
	}
	return suma / float64(len(y))
}

func construirNodoBoost(bins [][]uint8, grad, hess []float64, filas []int, profundidad int, opciones OpcionesBoosting, importancias []float64) *nodoBoost {
	G, H := 0.0, 0.0
	for _, i := range filas {
		G += grad[i]
		H += hess[i]
	}
	hoja := &nodoBoost{esHoja: true, valor: -G / (H + opciones.LambdaL2)}
	if profundidad >= opciones.ProfundidadMax || len(filas) < 2*opciones.MinHojas {
		return hoja
	}
	d := len(bins[0])
	mejorGanancia := 1e-12
	mejorCar, mejorBin := -1, -1
	padre := G * G / (H + opciones.LambdaL2)
	for j := 0; j < d; j++ {
		// Histogramas por bin.
		var histG, histH [256]float64
		var histN [256]int
		maxBin := 0
		for _, i := range filas {
			b := bins[i][j]
			histG[b] += grad[i]
			histH[b] += hess[i]
			histN[b]++
			if int(b) > maxBin {
				maxBin = int(b)
			}
		}
		GL, HL, NL := 0.0, 0.0, 0
		for b := 0; b < maxBin; b++ {
			GL += histG[b]
			HL += histH[b]
			NL += histN[b]
			NR := len(filas) - NL
			if NL < opciones.MinHojas || NR < opciones.MinHojas {
				continue
			}
			GR, HR := G-GL, H-HL
			ganancia := GL*GL/(HL+opciones.LambdaL2) + GR*GR/(HR+opciones.LambdaL2) - padre
			if ganancia > mejorGanancia {
				mejorGanancia, mejorCar, mejorBin = ganancia, j, b
			}
		}
	}
	if mejorCar < 0 {
		return hoja
	}
	importancias[mejorCar] += mejorGanancia
	var izq, der []int
	for _, i := range filas {
		if int(bins[i][mejorCar]) <= mejorBin {
			izq = append(izq, i)
		} else {
			der = append(der, i)
		}
	}
	return &nodoBoost{
		caracteristica: mejorCar, bin: mejorBin,
		izq: construirNodoBoost(bins, grad, hess, izq, profundidad+1, opciones, importancias),
		der: construirNodoBoost(bins, grad, hess, der, profundidad+1, opciones, importancias),
	}
}

func predecirNodoBoost(nodo *nodoBoost, binsFila []uint8) float64 {
	for !nodo.esHoja {
		if int(binsFila[nodo.caracteristica]) <= nodo.bin {
			nodo = nodo.izq
		} else {
			nodo = nodo.der
		}
	}
	return nodo.valor
}

// PrediceBoosting devuelve la predicción cruda (regresión) o el logit
// (clasificación; use ProbabilidadBoosting para probabilidad).
func (r *ResultadoBoosting) PrediceBoosting(X [][]float64) ([]float64, error) {
	n, d, err := validarMatriz(X, "X")
	if err != nil {
		return nil, err
	}
	if d != len(r.umbrales) {
		return nil, errf("se esperaban %d características", len(r.umbrales))
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		binsFila := make([]uint8, d)
		for j := 0; j < d; j++ {
			bordes := r.umbrales[j]
			binsFila[j] = uint8(sort.Search(len(bordes), func(k int) bool { return X[i][j] <= bordes[k] }))
		}
		v := r.valorInicial
		for _, arbol := range r.arboles {
			v += r.Opciones.TasaAprendizaje * predecirNodoBoost(arbol, binsFila)
		}
		out[i] = v
	}
	return out, nil
}

// ProbabilidadBoosting para clasificación binaria.
func (r *ResultadoBoosting) ProbabilidadBoosting(X [][]float64) ([]float64, error) {
	logits, err := r.PrediceBoosting(X)
	if err != nil {
		return nil, err
	}
	for i := range logits {
		logits[i] = 1 / (1 + math.Exp(-logits[i]))
	}
	return logits, nil
}

// --- Explicabilidad ---

// Predictor es cualquier modelo fila -> predicción.
type Predictor func(fila []float64) float64

// ImportanciaPermutacion mide el aumento de MSE al permutar cada columna
// (promedio de repeticiones sembradas). Devuelve también el MSE base.
func ImportanciaPermutacion(predecir Predictor, X [][]float64, y []float64, repeticiones int, semilla int64) (importancias []float64, mseBase float64, err error) {
	n, d, err := validarMatriz(X, "X")
	if err != nil {
		return nil, 0, err
	}
	if len(y) != n {
		return nil, 0, errf("y no coincide con X")
	}
	if repeticiones < 1 {
		repeticiones = 5
	}
	mse := func(Xm [][]float64) float64 {
		suma := 0.0
		for i := 0; i < n; i++ {
			e := y[i] - predecir(Xm[i])
			suma += e * e
		}
		return suma / float64(n)
	}
	mseBase = mse(X)
	r := nuevoRNG(semilla)
	importancias = make([]float64, d)
	for j := 0; j < d; j++ {
		suma := 0.0
		for rep := 0; rep < repeticiones; rep++ {
			idx := make([]int, n)
			for i := range idx {
				idx[i] = i
			}
			r.shuffle(idx)
			Xp := copiarMatriz(X)
			for i := 0; i < n; i++ {
				Xp[i][j] = X[idx[i]][j]
			}
			suma += mse(Xp) - mseBase
		}
		importancias[j] = suma / float64(repeticiones)
	}
	return importancias, mseBase, nil
}

// PDP es una dependencia parcial unidimensional.
type PDP struct {
	Rejilla []float64
	Valores []float64
}

// DependenciaParcial promedia la predicción fijando la característica j
// en cada valor de la rejilla (cuantiles si rejilla es nil).
func DependenciaParcial(predecir Predictor, X [][]float64, j int, rejilla []float64) (*PDP, error) {
	n, d, err := validarMatriz(X, "X")
	if err != nil {
		return nil, err
	}
	if j < 0 || j >= d {
		return nil, errf("característica fuera de rango")
	}
	if rejilla == nil {
		col := make([]float64, n)
		for i := 0; i < n; i++ {
			col[i] = X[i][j]
		}
		for q := 0; q <= 10; q++ {
			rejilla = append(rejilla, cuantil(col, float64(q)/10))
		}
	}
	pdp := &PDP{Rejilla: rejilla, Valores: make([]float64, len(rejilla))}
	for gi, v := range rejilla {
		suma := 0.0
		for i := 0; i < n; i++ {
			fila := append([]float64(nil), X[i]...)
			fila[j] = v
			suma += predecir(fila)
		}
		pdp.Valores[gi] = suma / float64(n)
	}
	return pdp, nil
}

// DependenciaParcial2D promedia sobre rejillas de dos características.
// Valores[a][b] corresponde a rejillaA[a], rejillaB[b].
func DependenciaParcial2D(predecir Predictor, X [][]float64, ja, jb int, rejillaA, rejillaB []float64) ([][]float64, error) {
	n, d, err := validarMatriz(X, "X")
	if err != nil {
		return nil, err
	}
	if ja < 0 || ja >= d || jb < 0 || jb >= d || ja == jb {
		return nil, errf("características fuera de rango o iguales")
	}
	out := make([][]float64, len(rejillaA))
	for a, va := range rejillaA {
		out[a] = make([]float64, len(rejillaB))
		for b, vb := range rejillaB {
			suma := 0.0
			for i := 0; i < n; i++ {
				fila := append([]float64(nil), X[i]...)
				fila[ja] = va
				fila[jb] = vb
				suma += predecir(fila)
			}
			out[a][b] = suma / float64(n)
		}
	}
	return out, nil
}

// ICE devuelve las curvas de esperanza condicional individual de la
// característica j para las primeras maxFilas filas.
func ICE(predecir Predictor, X [][]float64, j int, rejilla []float64, maxFilas int) ([][]float64, error) {
	n, d, err := validarMatriz(X, "X")
	if err != nil {
		return nil, err
	}
	if j < 0 || j >= d {
		return nil, errf("característica fuera de rango")
	}
	if maxFilas <= 0 || maxFilas > n {
		maxFilas = n
	}
	out := make([][]float64, maxFilas)
	for i := 0; i < maxFilas; i++ {
		out[i] = make([]float64, len(rejilla))
		for gi, v := range rejilla {
			fila := append([]float64(nil), X[i]...)
			fila[j] = v
			out[i][gi] = predecir(fila)
		}
	}
	return out, nil
}
