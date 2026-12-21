package ml

import "math"

// OpcionesKMedias configura el k-medias (capacidad 31).
type OpcionesKMedias struct {
	K                   int         // número de grupos (>=1)
	Semilla             int64       // semilla del generador propio
	Repeticiones        int         // reinicios k-means++ (defecto 1); gana la menor inercia
	MaxIter             int         // defecto 300
	Tolerancia          float64     // parada si el centroide se mueve menos (defecto 1e-9)
	CentroidesIniciales [][]float64 // si se dan, se usan tal cual (1 repetición)
}

// ResultadoKMedias es el ajuste final.
type ResultadoKMedias struct {
	Centroides  [][]float64
	Etiquetas   []int
	Inercia     float64 // suma de distancias euclidianas al cuadrado al centroide
	Iteraciones int
}

// KMedias agrupa con inicialización k-means++ sembrada y Lloyd.
// Grupo vacío: se resiembra en el punto más lejos de su centroide.
func KMedias(X [][]float64, op OpcionesKMedias) (*ResultadoKMedias, error) {
	n, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if op.K < 1 || op.K > n {
		return nil, errf("k=%d fuera de [1,%d]", op.K, n)
	}
	if op.MaxIter <= 0 {
		op.MaxIter = 300
	}
	if op.Tolerancia <= 0 {
		op.Tolerancia = 1e-9
	}
	if op.Repeticiones <= 0 {
		op.Repeticiones = 1
	}
	r := nuevoRNG(op.Semilla)
	var mejor *ResultadoKMedias
	rep := op.Repeticiones
	if op.CentroidesIniciales != nil {
		rep = 1
		if len(op.CentroidesIniciales) != op.K {
			return nil, errf("centroides iniciales: %d, esperaba k=%d", len(op.CentroidesIniciales), op.K)
		}
		for _, c := range op.CentroidesIniciales {
			if len(c) != d {
				return nil, errf("centroide inicial con dimensión distinta")
			}
		}
	}
	for t := 0; t < rep; t++ {
		var cent [][]float64
		if op.CentroidesIniciales != nil {
			cent = copiarMatriz(op.CentroidesIniciales)
		} else {
			cent = kmeansPP(X, op.K, r)
		}
		res := lloyd(X, cent, op.MaxIter, op.Tolerancia)
		if mejor == nil || res.Inercia < mejor.Inercia {
			mejor = res
		}
	}
	return mejor, nil
}

func kmeansPP(X [][]float64, k int, r *rng) [][]float64 {
	n := len(X)
	cent := make([][]float64, 0, k)
	cent = append(cent, append([]float64(nil), X[r.intn(n)]...))
	d2 := make([]float64, n)
	for len(cent) < k {
		total := 0.0
		for i := range X {
			d2[i] = math.Inf(1)
			for _, c := range cent {
				if v := dist2(X[i], c); v < d2[i] {
					d2[i] = v
				}
			}
			total += d2[i]
		}
		if total == 0 { // todos los puntos coinciden con centroides
			cent = append(cent, append([]float64(nil), X[r.intn(n)]...))
			continue
		}
		umbral := r.float64() * total
		acum := 0.0
		elegido := n - 1
		for i := range X {
			acum += d2[i]
			if acum >= umbral {
				elegido = i
				break
			}
		}
		cent = append(cent, append([]float64(nil), X[elegido]...))
	}
	return cent
}

func lloyd(X [][]float64, cent [][]float64, maxIter int, tol float64) *ResultadoKMedias {
	n, d, k := len(X), len(X[0]), len(cent)
	etiquetas := make([]int, n)
	iter := 0
	for ; iter < maxIter; iter++ {
		for i := range X {
			mejor, bd := 0, math.Inf(1)
			for c := 0; c < k; c++ {
				if v := dist2(X[i], cent[c]); v < bd {
					bd, mejor = v, c
				}
			}
			etiquetas[i] = mejor
		}
		nuevos := make([][]float64, k)
		conteo := make([]int, k)
		for c := range nuevos {
			nuevos[c] = make([]float64, d)
		}
		for i := range X {
			conteo[etiquetas[i]]++
			for j := 0; j < d; j++ {
				nuevos[etiquetas[i]][j] += X[i][j]
			}
		}
		for c := 0; c < k; c++ {
			if conteo[c] > 0 {
				for j := 0; j < d; j++ {
					nuevos[c][j] /= float64(conteo[c])
				}
			} else {
				// resembrar en el punto más lejos de su centroide asignado
				lejos, bd := 0, -1.0
				for i := range X {
					if v := dist2(X[i], cent[etiquetas[i]]); v > bd {
						bd, lejos = v, i
					}
				}
				copy(nuevos[c], X[lejos])
			}
		}
		mov := 0.0
		for c := 0; c < k; c++ {
			mov = math.Max(mov, math.Sqrt(dist2(cent[c], nuevos[c])))
		}
		cent = nuevos
		if mov < tol {
			iter++
			break
		}
	}
	inercia := 0.0
	for i := range X {
		mejor, bd := 0, math.Inf(1)
		for c := 0; c < k; c++ {
			if v := dist2(X[i], cent[c]); v < bd {
				bd, mejor = v, c
			}
		}
		etiquetas[i] = mejor
		inercia += bd
	}
	return &ResultadoKMedias{Centroides: cent, Etiquetas: etiquetas, Inercia: inercia, Iteraciones: iter}
}

// PredecirKMedias asigna cada fila al centroide más cercano.
func PredecirKMedias(centroides, X [][]float64) ([]int, error) {
	if len(centroides) == 0 {
		return nil, errf("sin centroides")
	}
	if _, d, err := validarMatriz(X, false); err != nil {
		return nil, err
	} else if d != len(centroides[0]) {
		return nil, errf("dimensión distinta a los centroides")
	}
	out := make([]int, len(X))
	for i := range X {
		mejor, bd := 0, math.Inf(1)
		for c := range centroides {
			if v := dist2(X[i], centroides[c]); v < bd {
				bd, mejor = v, c
			}
		}
		out[i] = mejor
	}
	return out, nil
}
