package ml

import "math"

// OpcionesBosque configura el bosque aleatorio (capacidad 34).
type OpcionesBosque struct {
	NArboles           int // defecto 100
	Semilla            int64
	MaxProfundidad     int // 0 = sin límite
	MinMuestrasHoja    int // defecto 1
	MaxCaracteristicas int // 0 = raíz(d) clasificador, d/3 regresor
	Criterio           Criterio
	SinBootstrap       bool // por defecto hay bootstrap y puntaje OOB
}

func (op *OpcionesBosque) normalizar() {
	if op.NArboles <= 0 {
		op.NArboles = 100
	}
	if op.MinMuestrasHoja <= 0 {
		op.MinMuestrasHoja = 1
	}
}

func muestraBootstrap(n int, r *rng, sin bool) ([]int, []bool) {
	idx := make([]int, n)
	enBolsa := make([]bool, n)
	for i := range idx {
		if sin {
			idx[i] = i
		} else {
			idx[i] = r.intn(n)
		}
		enBolsa[idx[i]] = true
	}
	return idx, enBolsa
}

func submatriz(X [][]float64, idx []int) [][]float64 {
	out := make([][]float64, len(idx))
	for i, j := range idx {
		out[i] = X[j]
	}
	return out
}

// BosqueClasificador: voto por probas medias de los árboles.
type BosqueClasificador struct {
	Clases       []int
	Importancias []float64
	PuntajeOOB   float64 // exactitud fuera de bolsa; NaN sin bootstrap
	arboles      []*ArbolClasificador
	d            int
}

func AjustarBosqueClasificador(X [][]float64, y []int, op OpcionesBosque) (*BosqueClasificador, error) {
	n, d, err := validarXY(X, y)
	if err != nil {
		return nil, err
	}
	op.normalizar()
	maxC := op.MaxCaracteristicas
	if maxC <= 0 {
		maxC = int(math.Sqrt(float64(d)))
		if maxC < 1 {
			maxC = 1
		}
	}
	r := nuevoRNG(op.Semilla)
	b := &BosqueClasificador{Importancias: make([]float64, d), PuntajeOOB: math.NaN(), d: d}
	cs, _ := clases(y)
	b.Clases = cs
	votosOOB := make([][]float64, n)
	conteoOOB := make([]int, n)
	for t := 0; t < op.NArboles; t++ {
		idx, enBolsa := muestraBootstrap(n, r, op.SinBootstrap)
		ySub := make([]int, n)
		for i, j := range idx {
			ySub[i] = y[j]
		}
		arb, err := ajustarArbolClasificador(submatriz(X, idx), ySub,
			OpcionesArbol{MaxProfundidad: op.MaxProfundidad, MinMuestrasHoja: op.MinMuestrasHoja, Criterio: op.Criterio},
			maxC, r)
		if err != nil {
			return nil, err
		}
		// un árbol puede no ver alguna clase: realinear probas al orden global
		b.arboles = append(b.arboles, arb)
		for j := range b.Importancias {
			b.Importancias[j] += arb.Importancias[j] / float64(op.NArboles)
		}
		if !op.SinBootstrap {
			for i := 0; i < n; i++ {
				if enBolsa[i] {
					continue
				}
				if votosOOB[i] == nil {
					votosOOB[i] = make([]float64, len(cs))
				}
				hoja := arb.raiz.bajar(X[i])
				for ci, c := range arb.Clases {
					gi := indiceClase(cs, c)
					votosOOB[i][gi] += hoja.probas[ci]
				}
				conteoOOB[i]++
			}
		}
	}
	normalizarImportancias(b.Importancias)
	if !op.SinBootstrap {
		ok, tot := 0, 0
		for i := 0; i < n; i++ {
			if conteoOOB[i] == 0 {
				continue
			}
			tot++
			if cs[argmax(votosOOB[i])] == y[i] {
				ok++
			}
		}
		if tot > 0 {
			b.PuntajeOOB = float64(ok) / float64(tot)
		}
	}
	return b, nil
}

func indiceClase(cs []int, c int) int {
	for i, v := range cs {
		if v == c {
			return i
		}
	}
	return -1
}

func argmax(v []float64) int {
	m := 0
	for i := 1; i < len(v); i++ {
		if v[i] > v[m] {
			m = i
		}
	}
	return m
}

func (b *BosqueClasificador) PredecirProbas(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != b.d {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([][]float64, len(X))
	for i := range out {
		out[i] = make([]float64, len(b.Clases))
	}
	for _, arb := range b.arboles {
		for i := range X {
			hoja := arb.raiz.bajar(X[i])
			for ci, c := range arb.Clases {
				out[i][indiceClase(b.Clases, c)] += hoja.probas[ci] / float64(len(b.arboles))
			}
		}
	}
	return out, nil
}

func (b *BosqueClasificador) Predecir(X [][]float64) ([]int, error) {
	probas, err := b.PredecirProbas(X)
	if err != nil {
		return nil, err
	}
	out := make([]int, len(X))
	for i := range probas {
		out[i] = b.Clases[argmax(probas[i])]
	}
	return out, nil
}

// BosqueRegresor: media de los árboles.
type BosqueRegresor struct {
	Importancias []float64
	R2OOB        float64 // NaN sin bootstrap
	arboles      []*ArbolRegresor
	d            int
}

func AjustarBosqueRegresor(X [][]float64, y []float64, op OpcionesBosque) (*BosqueRegresor, error) {
	n, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if len(y) != n {
		return nil, errf("y tiene %d elementos y X %d filas", len(y), n)
	}
	op.normalizar()
	maxC := op.MaxCaracteristicas
	if maxC <= 0 {
		maxC = d / 3
		if maxC < 1 {
			maxC = 1
		}
	}
	r := nuevoRNG(op.Semilla)
	b := &BosqueRegresor{Importancias: make([]float64, d), R2OOB: math.NaN(), d: d}
	sumaOOB := make([]float64, n)
	conteoOOB := make([]int, n)
	for t := 0; t < op.NArboles; t++ {
		idx, enBolsa := muestraBootstrap(n, r, op.SinBootstrap)
		ySub := make([]float64, n)
		for i, j := range idx {
			ySub[i] = y[j]
		}
		arb, err := ajustarArbolRegresor(submatriz(X, idx), ySub,
			OpcionesArbol{MaxProfundidad: op.MaxProfundidad, MinMuestrasHoja: op.MinMuestrasHoja},
			maxC, r)
		if err != nil {
			return nil, err
		}
		b.arboles = append(b.arboles, arb)
		for j := range b.Importancias {
			b.Importancias[j] += arb.Importancias[j] / float64(op.NArboles)
		}
		if !op.SinBootstrap {
			for i := 0; i < n; i++ {
				if !enBolsa[i] {
					sumaOOB[i] += arb.raiz.bajar(X[i]).valor
					conteoOOB[i]++
				}
			}
		}
	}
	normalizarImportancias(b.Importancias)
	if !op.SinBootstrap {
		var yReal, yPred []float64
		for i := 0; i < n; i++ {
			if conteoOOB[i] > 0 {
				yReal = append(yReal, y[i])
				yPred = append(yPred, sumaOOB[i]/float64(conteoOOB[i]))
			}
		}
		if len(yReal) > 1 {
			if r2, err := R2(yReal, yPred); err == nil {
				b.R2OOB = r2
			}
		}
	}
	return b, nil
}

func (b *BosqueRegresor) Predecir(X [][]float64) ([]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != b.d {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([]float64, len(X))
	for _, arb := range b.arboles {
		for i := range X {
			out[i] += arb.raiz.bajar(X[i]).valor / float64(len(b.arboles))
		}
	}
	return out, nil
}
