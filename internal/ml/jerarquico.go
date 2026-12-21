package ml

import "math"

// Clustering jerárquico aglomerativo (capacidad 43). Memoria y tiempo
// cuadráticos/cúbicos ingenuos: pensado para tipologías de cientos de
// filas, no decenas de miles (límite declarado).

type Enlace int

const (
	EnlaceSimple   Enlace = iota // distancia mínima entre pares
	EnlaceCompleto               // distancia máxima
	EnlacePromedio               // media entre pares (UPGMA)
	EnlaceWard                   // aumento de suma de cuadrados interna
)

// Fusion es un paso del dendrograma: grupos A y B (ids de nodo; las hojas
// son 0..n-1 y cada fusión crea el id n+paso) a la distancia dada.
type Fusion struct {
	A, B      int
	Distancia float64
	Tamano    int // hojas del grupo resultante
}

// Jerarquico devuelve las n-1 fusiones en orden.
func Jerarquico(X [][]float64, enlace Enlace) ([]Fusion, error) {
	n, _, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if n < 2 {
		return nil, errf("se necesitan al menos 2 filas")
	}
	// distancia entre hojas
	distHoja := make([][]float64, n)
	for i := range distHoja {
		distHoja[i] = make([]float64, n)
		for j := range distHoja[i] {
			distHoja[i][j] = math.Sqrt(dist2(X[i], X[j]))
		}
	}
	type grupo struct {
		id        int
		miembros  []int
		centroide []float64
	}
	grupos := make([]*grupo, n)
	for i := 0; i < n; i++ {
		grupos[i] = &grupo{id: i, miembros: []int{i}, centroide: append([]float64(nil), X[i]...)}
	}
	distGrupos := func(a, b *grupo) float64 {
		switch enlace {
		case EnlaceSimple:
			m := math.Inf(1)
			for _, i := range a.miembros {
				for _, j := range b.miembros {
					m = math.Min(m, distHoja[i][j])
				}
			}
			return m
		case EnlaceCompleto:
			m := 0.0
			for _, i := range a.miembros {
				for _, j := range b.miembros {
					m = math.Max(m, distHoja[i][j])
				}
			}
			return m
		case EnlacePromedio:
			s := 0.0
			for _, i := range a.miembros {
				for _, j := range b.miembros {
					s += distHoja[i][j]
				}
			}
			return s / float64(len(a.miembros)*len(b.miembros))
		default: // Ward: (na*nb/(na+nb)) * ||ca-cb||^2
			na, nb := float64(len(a.miembros)), float64(len(b.miembros))
			return na * nb / (na + nb) * dist2(a.centroide, b.centroide)
		}
	}
	var fusiones []Fusion
	siguienteID := n
	for len(grupos) > 1 {
		bi, bj, bd := -1, -1, math.Inf(1)
		for i := 0; i < len(grupos); i++ {
			for j := i + 1; j < len(grupos); j++ {
				d := distGrupos(grupos[i], grupos[j])
				// desempate determinista por ids de nodo
				if d < bd-1e-15 || (math.Abs(d-bd) <= 1e-15 && bi >= 0 &&
					(grupos[i].id < grupos[bi].id ||
						(grupos[i].id == grupos[bi].id && grupos[j].id < grupos[bj].id))) {
					bi, bj, bd = i, j, d
				}
			}
		}
		a, b := grupos[bi], grupos[bj]
		miembros := append(append([]int(nil), a.miembros...), b.miembros...)
		centroide := make([]float64, len(X[0]))
		for _, i := range miembros {
			for t := range centroide {
				centroide[t] += X[i][t]
			}
		}
		for t := range centroide {
			centroide[t] /= float64(len(miembros))
		}
		fusiones = append(fusiones, Fusion{A: a.id, B: b.id, Distancia: bd, Tamano: len(miembros)})
		nuevo := &grupo{id: siguienteID, miembros: miembros, centroide: centroide}
		siguienteID++
		restantes := make([]*grupo, 0, len(grupos)-1)
		for i, g := range grupos {
			if i != bi && i != bj {
				restantes = append(restantes, g)
			}
		}
		grupos = append(restantes, nuevo)
	}
	return fusiones, nil
}

// CortarJerarquico aplica las primeras n-k fusiones y etiqueta 0..k-1
// en orden de la primera hoja de cada grupo.
func CortarJerarquico(fusiones []Fusion, n, k int) ([]int, error) {
	if n < 1 || k < 1 || k > n || len(fusiones) != n-1 {
		return nil, errf("corte inválido: n=%d k=%d fusiones=%d", n, k, len(fusiones))
	}
	padre := make([]int, 2*n)
	for i := range padre {
		padre[i] = i
	}
	var raiz func(int) int
	raiz = func(x int) int {
		for padre[x] != x {
			padre[x] = padre[padre[x]]
			x = padre[x]
		}
		return x
	}
	for paso := 0; paso < n-k; paso++ {
		f := fusiones[paso]
		nuevo := n + paso
		padre[raiz(f.A)] = nuevo
		padre[raiz(f.B)] = nuevo
	}
	etiquetas := make([]int, n)
	mapa := map[int]int{}
	siguiente := 0
	for i := 0; i < n; i++ {
		r := raiz(i)
		if _, ok := mapa[r]; !ok {
			mapa[r] = siguiente
			siguiente++
		}
		etiquetas[i] = mapa[r]
	}
	return etiquetas, nil
}

// Aglomerativo atajo: fusiones + corte en k grupos.
func Aglomerativo(X [][]float64, k int, enlace Enlace) ([]int, []Fusion, error) {
	fusiones, err := Jerarquico(X, enlace)
	if err != nil {
		return nil, nil, err
	}
	etiquetas, err := CortarJerarquico(fusiones, len(X), k)
	return etiquetas, fusiones, err
}
