package ml

import (
	"math"
	"sort"
)

// Criterio de impureza para el árbol CART (capacidad 33).
type Criterio int

const (
	Gini Criterio = iota
	Entropia
)

// OpcionesArbol configura CART clasificador y regresor.
type OpcionesArbol struct {
	MaxProfundidad      int // 0 = sin límite
	MinMuestrasHoja     int // defecto 1
	MinMuestrasDivision int // defecto 2
	Criterio            Criterio
}

type nodo struct {
	hoja     bool
	clase    int       // clasificador: clase mayoritaria
	probas   []float64 // clasificador: fracción por clase
	valor    float64   // regresor: media
	caract   int
	umbral   float64
	izq, der *nodo
	n        int
}

func (op *OpcionesArbol) normalizar() {
	if op.MinMuestrasHoja <= 0 {
		op.MinMuestrasHoja = 1
	}
	if op.MinMuestrasDivision <= 0 {
		op.MinMuestrasDivision = 2
	}
}

// candidatas elige las características a evaluar en un nodo. Con
// maxCaract<=0 o >=d son todas; si no, muestreo sin reemplazo con el
// generador sembrado, ordenado para desempate determinista.
func candidatas(d, maxCaract int, r *rng) []int {
	todas := make([]int, d)
	for i := range todas {
		todas[i] = i
	}
	if maxCaract <= 0 || maxCaract >= d || r == nil {
		return todas
	}
	for i := 0; i < maxCaract; i++ {
		j := i + r.intn(d-i)
		todas[i], todas[j] = todas[j], todas[i]
	}
	sel := append([]int(nil), todas[:maxCaract]...)
	sort.Ints(sel)
	return sel
}

func impurezaClase(conteos []int, n int, crit Criterio) float64 {
	if n == 0 {
		return 0
	}
	if crit == Entropia {
		h := 0.0
		for _, c := range conteos {
			if c > 0 {
				p := float64(c) / float64(n)
				h -= p * math.Log2(p)
			}
		}
		return h
	}
	s := 0.0
	for _, c := range conteos {
		p := float64(c) / float64(n)
		s += p * p
	}
	return 1 - s
}

// ArbolClasificador es un CART de clasificación.
type ArbolClasificador struct {
	Clases       []int
	Importancias []float64
	raiz         *nodo
	d            int
}

func AjustarArbolClasificador(X [][]float64, y []int, op OpcionesArbol) (*ArbolClasificador, error) {
	return ajustarArbolClasificador(X, y, op, 0, nil)
}

func ajustarArbolClasificador(X [][]float64, y []int, op OpcionesArbol, maxCaract int, r *rng) (*ArbolClasificador, error) {
	n, d, err := validarXY(X, y)
	if err != nil {
		return nil, err
	}
	op.normalizar()
	cs, idxClase := clases(y)
	yIdx := make([]int, n)
	for i, v := range y {
		yIdx[i] = idxClase[v]
	}
	a := &ArbolClasificador{Clases: cs, Importancias: make([]float64, d), d: d}
	todos := make([]int, n)
	for i := range todos {
		todos[i] = i
	}
	a.raiz = a.construir(X, yIdx, todos, 0, op, maxCaract, r, n)
	normalizarImportancias(a.Importancias)
	return a, nil
}

func normalizarImportancias(imp []float64) {
	s := 0.0
	for _, v := range imp {
		s += v
	}
	if s > 0 {
		for i := range imp {
			imp[i] /= s
		}
	}
}

func (a *ArbolClasificador) construir(X [][]float64, yIdx, idx []int, prof int, op OpcionesArbol, maxCaract int, r *rng, nTotal int) *nodo {
	k := len(a.Clases)
	conteos := make([]int, k)
	for _, i := range idx {
		conteos[yIdx[i]]++
	}
	nd := &nodo{hoja: true, n: len(idx), probas: make([]float64, k)}
	mejor := 0
	for c := 0; c < k; c++ {
		nd.probas[c] = float64(conteos[c]) / float64(len(idx))
		if conteos[c] > conteos[mejor] {
			mejor = c
		}
	}
	nd.clase = a.Clases[mejor]
	impPadre := impurezaClase(conteos, len(idx), op.Criterio)
	if impPadre == 0 || len(idx) < op.MinMuestrasDivision ||
		(op.MaxProfundidad > 0 && prof >= op.MaxProfundidad) {
		return nd
	}
	d := len(X[0])
	mejorGanancia, mejorCaract, mejorUmbral := 1e-12, -1, 0.0
	for _, f := range candidatas(d, maxCaract, r) {
		orden := append([]int(nil), idx...)
		sort.Slice(orden, func(p, q int) bool {
			if X[orden[p]][f] != X[orden[q]][f] {
				return X[orden[p]][f] < X[orden[q]][f]
			}
			return orden[p] < orden[q]
		})
		izq := make([]int, k)
		for t := 0; t < len(orden)-1; t++ {
			izq[yIdx[orden[t]]]++
			if X[orden[t]][f] == X[orden[t+1]][f] {
				continue
			}
			nL, nR := t+1, len(orden)-t-1
			if nL < op.MinMuestrasHoja || nR < op.MinMuestrasHoja {
				continue
			}
			der := make([]int, k)
			for c := 0; c < k; c++ {
				der[c] = conteos[c] - izq[c]
			}
			gan := impPadre -
				float64(nL)/float64(len(idx))*impurezaClase(izq, nL, op.Criterio) -
				float64(nR)/float64(len(idx))*impurezaClase(der, nR, op.Criterio)
			if gan > mejorGanancia {
				mejorGanancia, mejorCaract = gan, f
				mejorUmbral = (X[orden[t]][f] + X[orden[t+1]][f]) / 2
			}
		}
	}
	if mejorCaract < 0 {
		return nd
	}
	var idxIzq, idxDer []int
	for _, i := range idx {
		if X[i][mejorCaract] <= mejorUmbral {
			idxIzq = append(idxIzq, i)
		} else {
			idxDer = append(idxDer, i)
		}
	}
	nd.hoja = false
	nd.caract, nd.umbral = mejorCaract, mejorUmbral
	a.Importancias[mejorCaract] += float64(len(idx)) / float64(nTotal) * mejorGanancia
	nd.izq = a.construir(X, yIdx, idxIzq, prof+1, op, maxCaract, r, nTotal)
	nd.der = a.construir(X, yIdx, idxDer, prof+1, op, maxCaract, r, nTotal)
	return nd
}

func (nd *nodo) bajar(x []float64) *nodo {
	for !nd.hoja {
		if x[nd.caract] <= nd.umbral {
			nd = nd.izq
		} else {
			nd = nd.der
		}
	}
	return nd
}

func (a *ArbolClasificador) Predecir(X [][]float64) ([]int, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != a.d {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([]int, len(X))
	for i := range X {
		out[i] = a.raiz.bajar(X[i]).clase
	}
	return out, nil
}

// PredecirProbas devuelve fracciones por clase (orden de Clases).
func (a *ArbolClasificador) PredecirProbas(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != a.d {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([][]float64, len(X))
	for i := range X {
		out[i] = append([]float64(nil), a.raiz.bajar(X[i]).probas...)
	}
	return out, nil
}

// ArbolRegresor es un CART de regresión (impureza: varianza).
type ArbolRegresor struct {
	Importancias []float64
	raiz         *nodo
	d            int
}

func AjustarArbolRegresor(X [][]float64, y []float64, op OpcionesArbol) (*ArbolRegresor, error) {
	return ajustarArbolRegresor(X, y, op, 0, nil)
}

func ajustarArbolRegresor(X [][]float64, y []float64, op OpcionesArbol, maxCaract int, r *rng) (*ArbolRegresor, error) {
	n, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if len(y) != n {
		return nil, errf("y tiene %d elementos y X %d filas", len(y), n)
	}
	for _, v := range y {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, errf("y con valor no finito")
		}
	}
	op.normalizar()
	a := &ArbolRegresor{Importancias: make([]float64, d), d: d}
	todos := make([]int, n)
	for i := range todos {
		todos[i] = i
	}
	a.raiz = a.construir(X, y, todos, 0, op, maxCaract, r, n)
	normalizarImportancias(a.Importancias)
	return a, nil
}

func varianza(suma, suma2 float64, n int) float64 {
	m := suma / float64(n)
	v := suma2/float64(n) - m*m
	if v < 0 {
		v = 0
	}
	return v
}

func (a *ArbolRegresor) construir(X [][]float64, y []float64, idx []int, prof int, op OpcionesArbol, maxCaract int, r *rng, nTotal int) *nodo {
	suma, suma2 := 0.0, 0.0
	for _, i := range idx {
		suma += y[i]
		suma2 += y[i] * y[i]
	}
	nd := &nodo{hoja: true, n: len(idx), valor: suma / float64(len(idx))}
	impPadre := varianza(suma, suma2, len(idx))
	if impPadre == 0 || len(idx) < op.MinMuestrasDivision ||
		(op.MaxProfundidad > 0 && prof >= op.MaxProfundidad) {
		return nd
	}
	d := len(X[0])
	mejorGanancia, mejorCaract, mejorUmbral := 1e-12, -1, 0.0
	for _, f := range candidatas(d, maxCaract, r) {
		orden := append([]int(nil), idx...)
		sort.Slice(orden, func(p, q int) bool {
			if X[orden[p]][f] != X[orden[q]][f] {
				return X[orden[p]][f] < X[orden[q]][f]
			}
			return orden[p] < orden[q]
		})
		sL, s2L := 0.0, 0.0
		for t := 0; t < len(orden)-1; t++ {
			sL += y[orden[t]]
			s2L += y[orden[t]] * y[orden[t]]
			if X[orden[t]][f] == X[orden[t+1]][f] {
				continue
			}
			nL, nR := t+1, len(orden)-t-1
			if nL < op.MinMuestrasHoja || nR < op.MinMuestrasHoja {
				continue
			}
			gan := impPadre -
				float64(nL)/float64(len(idx))*varianza(sL, s2L, nL) -
				float64(nR)/float64(len(idx))*varianza(suma-sL, suma2-s2L, nR)
			if gan > mejorGanancia {
				mejorGanancia, mejorCaract = gan, f
				mejorUmbral = (X[orden[t]][f] + X[orden[t+1]][f]) / 2
			}
		}
	}
	if mejorCaract < 0 {
		return nd
	}
	var idxIzq, idxDer []int
	for _, i := range idx {
		if X[i][mejorCaract] <= mejorUmbral {
			idxIzq = append(idxIzq, i)
		} else {
			idxDer = append(idxDer, i)
		}
	}
	nd.hoja = false
	nd.caract, nd.umbral = mejorCaract, mejorUmbral
	a.Importancias[mejorCaract] += float64(len(idx)) / float64(nTotal) * mejorGanancia
	nd.izq = a.construir(X, y, idxIzq, prof+1, op, maxCaract, r, nTotal)
	nd.der = a.construir(X, y, idxDer, prof+1, op, maxCaract, r, nTotal)
	return nd
}

func (a *ArbolRegresor) Predecir(X [][]float64) ([]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != a.d {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([]float64, len(X))
	for i := range X {
		out[i] = a.raiz.bajar(X[i]).valor
	}
	return out, nil
}
