package ml

// DBSCAN (capacidad 44): eps y minMuestras (incluye al propio punto,
// como sklearn). Ruido = -1. Recorrido en orden de índice: determinista.
// Vecindarios por fuerza bruta O(n^2); declarado para cientos/miles de
// filas de focos, no para millones.
func DBSCAN(X [][]float64, eps float64, minMuestras int) (etiquetas []int, esNucleo []bool, err error) {
	n, _, err := validarMatriz(X, false)
	if err != nil {
		return nil, nil, err
	}
	if eps <= 0 || minMuestras < 1 {
		return nil, nil, errf("eps>0 y minMuestras>=1 requeridos")
	}
	vecinos := make([][]int, n)
	esNucleo = make([]bool, n)
	eps2 := eps * eps
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if dist2(X[i], X[j]) <= eps2 {
				vecinos[i] = append(vecinos[i], j)
			}
		}
		esNucleo[i] = len(vecinos[i]) >= minMuestras
	}
	const sinVisitar = -2
	etiquetas = make([]int, n)
	for i := range etiquetas {
		etiquetas[i] = sinVisitar
	}
	grupo := 0
	for i := 0; i < n; i++ {
		if etiquetas[i] != sinVisitar {
			continue
		}
		if !esNucleo[i] {
			etiquetas[i] = -1 // ruido provisional: un núcleo posterior puede reclamarlo
			continue
		}
		etiquetas[i] = grupo
		cola := append([]int(nil), vecinos[i]...)
		enCola := make([]bool, n)
		for _, v := range cola {
			enCola[v] = true
		}
		for len(cola) > 0 {
			j := cola[0]
			cola = cola[1:]
			if etiquetas[j] == -1 {
				etiquetas[j] = grupo // borde reclamado
			}
			if etiquetas[j] != sinVisitar {
				continue
			}
			etiquetas[j] = grupo
			if esNucleo[j] {
				for _, v := range vecinos[j] {
					if !enCola[v] {
						enCola[v] = true
						cola = append(cola, v)
					}
				}
			}
		}
		grupo++
	}
	return etiquetas, esNucleo, nil
}
