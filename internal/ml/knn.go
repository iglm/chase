package ml

import (
	"math"
	"sort"
)

// Distancia para kNN (capacidad 32).
type Distancia int

const (
	Euclidiana Distancia = iota
	Manhattan
)

// OpcionesKNN configura clasificador y regresor de vecinos.
type OpcionesKNN struct {
	K         int
	Distancia Distancia
	Ponderado bool // peso 1/distancia (distancia 0 manda: solo esos vecinos)
}

type vecino struct {
	idx  int
	dist float64
}

func vecinos(X [][]float64, x []float64, k int, dist Distancia) []vecino {
	vs := make([]vecino, len(X))
	for i := range X {
		var d float64
		if dist == Manhattan {
			for j := range x {
				d += math.Abs(X[i][j] - x[j])
			}
		} else {
			d = math.Sqrt(dist2(X[i], x))
		}
		vs[i] = vecino{i, d}
	}
	sort.Slice(vs, func(a, b int) bool {
		if vs[a].dist != vs[b].dist {
			return vs[a].dist < vs[b].dist
		}
		return vs[a].idx < vs[b].idx
	})
	return vs[:k]
}

func validarKNN(X [][]float64, consultas [][]float64, op OpcionesKNN) error {
	n, d, err := validarMatriz(X, false)
	if err != nil {
		return err
	}
	if op.K < 1 || op.K > n {
		return errf("k=%d fuera de [1,%d]", op.K, n)
	}
	_, dc, err := validarMatriz(consultas, false)
	if err != nil {
		return err
	}
	if dc != d {
		return errf("consulta con dimensión distinta")
	}
	return nil
}

// KNNClasificador predice la clase mayoritaria entre los k vecinos.
// Desempate: mayor voto; si persiste, la clase menor.
func KNNClasificador(X [][]float64, y []int, consultas [][]float64, op OpcionesKNN) ([]int, error) {
	if _, _, err := validarXY(X, y); err != nil {
		return nil, err
	}
	if err := validarKNN(X, consultas, op); err != nil {
		return nil, err
	}
	out := make([]int, len(consultas))
	for qi, q := range consultas {
		vs := vecinos(X, q, op.K, op.Distancia)
		votos := map[int]float64{}
		for _, v := range vs {
			w := 1.0
			if op.Ponderado {
				if v.dist == 0 {
					w = 1e12
				} else {
					w = 1 / v.dist
				}
			}
			votos[y[v.idx]] += w
		}
		mejorClase, mejorVoto := 0, -1.0
		// iteración ordenada para desempate determinista
		cs := make([]int, 0, len(votos))
		for c := range votos {
			cs = append(cs, c)
		}
		sort.Ints(cs)
		for _, c := range cs {
			if votos[c] > mejorVoto {
				mejorVoto, mejorClase = votos[c], c
			}
		}
		out[qi] = mejorClase
	}
	return out, nil
}

// KNNRegresor predice la media (ponderada si se pide) de los k vecinos.
func KNNRegresor(X [][]float64, y []float64, consultas [][]float64, op OpcionesKNN) ([]float64, error) {
	n, _, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if len(y) != n {
		return nil, errf("y tiene %d elementos y X %d filas", len(y), n)
	}
	if err := validarKNN(X, consultas, op); err != nil {
		return nil, err
	}
	out := make([]float64, len(consultas))
	for qi, q := range consultas {
		vs := vecinos(X, q, op.K, op.Distancia)
		suma, pesos := 0.0, 0.0
		for _, v := range vs {
			w := 1.0
			if op.Ponderado {
				if v.dist == 0 {
					w = 1e12
				} else {
					w = 1 / v.dist
				}
			}
			suma += w * y[v.idx]
			pesos += w
		}
		out[qi] = suma / pesos
	}
	return out, nil
}
