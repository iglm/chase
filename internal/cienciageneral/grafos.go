package cienciageneral

import "sort"

// Arista ponderada no dirigida.
type Arista struct {
	Desde, Hasta int
	Peso         float64
}

// ResultadoLouvain: comunidades por nodo y modularidad.
type ResultadoLouvain struct {
	Comunidad      []int // 0..K-1 por nodo
	NumComunidades int
	Modularidad    float64
	Resolucion     float64
}

// Louvain detecta comunidades maximizando modularidad (con resolución
// gamma) por movimiento local + agregación iterativa. Grafo no dirigido
// ponderado; n nodos numerados 0..n-1. Determinista (orden fijo, con
// mezcla sembrada del orden de visita).
func Louvain(n int, aristas []Arista, resolucion float64, semilla int64) (*ResultadoLouvain, error) {
	if n < 1 {
		return nil, errf("grafo sin nodos")
	}
	if resolucion <= 0 {
		resolucion = 1
	}
	// Adyacencia del nivel actual; se agregan supernodos iterativamente.
	type grafo struct {
		n         int
		ady       []map[int]float64
		grado     []float64
		pesoTotal float64 // 2m
	}
	construir := func(n int, aristas []Arista) (*grafo, error) {
		g := &grafo{n: n, ady: make([]map[int]float64, n), grado: make([]float64, n)}
		for i := range g.ady {
			g.ady[i] = map[int]float64{}
		}
		for _, a := range aristas {
			if a.Desde < 0 || a.Desde >= n || a.Hasta < 0 || a.Hasta >= n {
				return nil, errf("arista fuera de rango (%d,%d)", a.Desde, a.Hasta)
			}
			if a.Peso < 0 {
				return nil, errf("peso negativo (Louvain acotado a pesos >= 0)")
			}
			if a.Desde == a.Hasta {
				g.ady[a.Desde][a.Desde] += 2 * a.Peso
				g.grado[a.Desde] += 2 * a.Peso
				g.pesoTotal += 2 * a.Peso
			} else {
				g.ady[a.Desde][a.Hasta] += a.Peso
				g.ady[a.Hasta][a.Desde] += a.Peso
				g.grado[a.Desde] += a.Peso
				g.grado[a.Hasta] += a.Peso
				g.pesoTotal += 2 * a.Peso
			}
		}
		return g, nil
	}
	g, err := construir(n, aristas)
	if err != nil {
		return nil, err
	}
	if g.pesoTotal == 0 {
		// Sin aristas: cada nodo su comunidad, modularidad 0.
		com := make([]int, n)
		for i := range com {
			com[i] = i
		}
		return &ResultadoLouvain{Comunidad: com, NumComunidades: n, Modularidad: 0, Resolucion: resolucion}, nil
	}
	// membresia[nodo original] = supernodo del nivel actual.
	membresia := make([]int, n)
	for i := range membresia {
		membresia[i] = i
	}
	r := nuevoRNG(semilla)
	for nivel := 0; nivel < 20; nivel++ {
		// Fase 1: movimiento local.
		comunidad := make([]int, g.n)
		for i := range comunidad {
			comunidad[i] = i
		}
		sumaGradosCom := append([]float64(nil), g.grado...)
		mejoro := true
		for pasada := 0; pasada < 100 && mejoro; pasada++ {
			mejoro = false
			orden := make([]int, g.n)
			for i := range orden {
				orden[i] = i
			}
			r.shuffle(orden)
			for _, i := range orden {
				ci := comunidad[i]
				// Pesos hacia cada comunidad vecina.
				pesoHacia := map[int]float64{}
				for vecino, w := range g.ady[i] {
					if vecino == i {
						continue
					}
					pesoHacia[comunidad[vecino]] += w
				}
				// Retirar i de su comunidad para evaluar.
				sumaGradosCom[ci] -= g.grado[i]
				mejorCom, mejorGanancia := ci, 0.0
				// Ganancia de insertar en c: k_i_in - gamma * k_i * Sigma_tot / 2m
				// (término común omitido). Evaluar también quedarse.
				candidatas := []int{ci}
				for c := range pesoHacia {
					if c != ci {
						candidatas = append(candidatas, c)
					}
				}
				sort.Ints(candidatas)
				for _, c := range candidatas {
					ganancia := pesoHacia[c] - resolucion*g.grado[i]*sumaGradosCom[c]/g.pesoTotal
					if ganancia > mejorGanancia+1e-12 {
						mejorGanancia, mejorCom = ganancia, c
					}
				}
				// Si ninguna ganancia positiva, i queda solo en su comunidad
				// original si ya estaba solo; en general se compara contra
				// quedarse: la ganancia de ci ya está en candidatas con
				// mejorGanancia inicial 0 solo si pesoHacia[ci] compensa.
				comunidad[i] = mejorCom
				sumaGradosCom[mejorCom] += g.grado[i]
				if mejorCom != ci {
					mejoro = true
				}
			}
		}
		// Renumerar comunidades.
		renum := map[int]int{}
		numCom := 0
		for i, c := range comunidad {
			if _, ok := renum[c]; !ok {
				renum[c] = numCom
				numCom++
			}
			comunidad[i] = renum[c]
		}
		// Actualizar membresía original.
		for i := range membresia {
			membresia[i] = comunidad[membresia[i]]
		}
		if numCom == g.n || numCom == 1 {
			break
		}
		// Fase 2: agregar.
		var nuevasAristas []Arista
		pares := map[[2]int]float64{}
		for i := 0; i < g.n; i++ {
			for j, w := range g.ady[i] {
				if j < i {
					continue
				}
				ci, cj := comunidad[i], comunidad[j]
				if i == j {
					// Auto-lazo ya contado doble en ady.
					pares[[2]int{ci, cj}] += w / 2
				} else {
					pares[[2]int{min(ci, cj), max(ci, cj)}] += w
				}
			}
		}
		for par, w := range pares {
			nuevasAristas = append(nuevasAristas, Arista{Desde: par[0], Hasta: par[1], Peso: w})
		}
		g, err = construir(numCom, nuevasAristas)
		if err != nil {
			return nil, err
		}
	}
	// Modularidad final sobre el grafo original.
	mod := Modularidad(n, aristas, membresia, resolucion)
	numCom := 0
	vistos := map[int]bool{}
	for _, c := range membresia {
		if !vistos[c] {
			vistos[c] = true
			numCom++
		}
	}
	return &ResultadoLouvain{
		Comunidad: membresia, NumComunidades: numCom,
		Modularidad: mod, Resolucion: resolucion,
	}, nil
}

// Modularidad Q con resolución gamma de una partición.
func Modularidad(n int, aristas []Arista, comunidad []int, resolucion float64) float64 {
	if resolucion <= 0 {
		resolucion = 1
	}
	grado := make([]float64, n)
	pesoTotal := 0.0 // 2m
	interno := map[int]float64{}
	for _, a := range aristas {
		if a.Desde == a.Hasta {
			grado[a.Desde] += 2 * a.Peso
			pesoTotal += 2 * a.Peso
			interno[comunidad[a.Desde]] += 2 * a.Peso
		} else {
			grado[a.Desde] += a.Peso
			grado[a.Hasta] += a.Peso
			pesoTotal += 2 * a.Peso
			if comunidad[a.Desde] == comunidad[a.Hasta] {
				interno[comunidad[a.Desde]] += 2 * a.Peso
			}
		}
	}
	if pesoTotal == 0 {
		return 0
	}
	sumaGrados := map[int]float64{}
	for i := 0; i < n; i++ {
		sumaGrados[comunidad[i]] += grado[i]
	}
	q := 0.0
	for c, tot := range sumaGrados {
		q += interno[c]/pesoTotal - resolucion*(tot/pesoTotal)*(tot/pesoTotal)
	}
	return q
}
