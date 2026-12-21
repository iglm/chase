package optimizacion

import (
	"fmt"
	"math"
	"sort"
)

// --- Capacidad 49: asignación óptima (húngaro) -----------------------------

// Assignment resuelve la asignación de costo mínimo entre filas y columnas
// (extensionistas o cuadrillas a fincas) con el algoritmo húngaro
// O(n³) de potenciales. La matriz puede ser rectangular: se asigna
// min(filas, columnas) parejas, cada fila y cada columna a lo sumo una vez.
// Devuelve las parejas (fila, columna) ordenadas por fila y el costo total
// en los valores originales. Los costos pueden ser negativos (se desplazan
// internamente). En empate el resultado es determinista por el orden de
// escaneo de índices, aunque no necesariamente el lexicográficamente menor.
func Assignment(cost [][]float64) (pairs [][2]int, total float64, err error) {
	rows := len(cost)
	if rows == 0 {
		return nil, 0, errEmpty
	}
	cols := len(cost[0])
	if cols == 0 {
		return nil, 0, errEmpty
	}
	minCost := math.Inf(1)
	for i, row := range cost {
		if len(row) != cols {
			return nil, 0, fmt.Errorf("cost[%d] tiene %d columnas, se esperaban %d", i, len(row), cols)
		}
		if err := checkFiniteSlice(fmt.Sprintf("cost[%d]", i), row); err != nil {
			return nil, 0, err
		}
		for _, c := range row {
			minCost = math.Min(minCost, c)
		}
	}

	// Cuadrada con filas/columnas ficticias de costo 0 tras desplazar a >= 0.
	n := rows
	if cols > n {
		n = cols
	}
	shift := 0.0
	if minCost < 0 {
		shift = -minCost
	}
	a := make([][]float64, n+1) // 1-indexado, como en la formulación clásica
	for i := range a {
		a[i] = make([]float64, n+1)
	}
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			a[i+1][j+1] = cost[i][j] + shift
		}
	}

	u := make([]float64, n+1)
	v := make([]float64, n+1)
	p := make([]int, n+1)   // p[j] = fila asignada a la columna j
	way := make([]int, n+1) // predecesor en el camino aumentante
	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		minv := make([]float64, n+1)
		used := make([]bool, n+1)
		for j := range minv {
			minv[j] = math.Inf(1)
		}
		for {
			used[j0] = true
			i0, delta, j1 := p[j0], math.Inf(1), -1
			for j := 1; j <= n; j++ {
				if used[j] {
					continue
				}
				cur := a[i0][j] - u[i0] - v[j]
				if cur < minv[j] {
					minv[j], way[j] = cur, j0
				}
				if minv[j] < delta {
					delta, j1 = minv[j], j
				}
			}
			for j := 0; j <= n; j++ {
				if used[j] {
					u[p[j]] += delta
					v[j] -= delta
				} else {
					minv[j] -= delta
				}
			}
			j0 = j1
			if p[j0] == 0 {
				break
			}
		}
		for {
			j1 := way[j0]
			p[j0] = p[j1]
			j0 = j1
			if j0 == 0 {
				break
			}
		}
	}

	for j := 1; j <= n; j++ {
		if p[j] > 0 && p[j] <= rows && j <= cols {
			pairs = append(pairs, [2]int{p[j] - 1, j - 1})
			total += cost[p[j]-1][j-1]
		}
	}
	sort.Slice(pairs, func(x, y int) bool { return pairs[x][0] < pairs[y][0] })
	return pairs, total, nil
}

// --- Capacidad 50: rutas TSP con 2-opt -------------------------------------

// TourCost suma el ciclo cerrado de un recorrido (incluye volver al inicio).
func TourCost(dist [][]float64, tour []int) float64 {
	if len(tour) < 2 {
		return 0
	}
	total := 0.0
	for i, from := range tour {
		total += dist[from][tour[(i+1)%len(tour)]]
	}
	return total
}

// TSP busca un recorrido corto que visita cada punto una vez y vuelve al
// inicio (recorridos del distrito Río Pijao–Morro Azul): vecino más cercano
// desde cada arranque posible, mejorado con 2-opt de mejor mejora hasta que
// ningún intercambio acorta, y se queda con el mejor; en empate, el
// recorrido lexicográficamente menor ya rotado para empezar en 0.
//
// Alcance declarado: heurística, no óptimo garantizado (la evaluación la
// cosechó como tal); la matriz debe ser simétrica, no negativa y con
// diagonal 0. Sin ventanas de tiempo, capacidad ni múltiples vehículos:
// eso sería VRP, fuera de esta capacidad.
func TSP(dist [][]float64) (tour []int, cost float64, err error) {
	n := len(dist)
	if n == 0 {
		return nil, 0, errEmpty
	}
	for i, row := range dist {
		if len(row) != n {
			return nil, 0, fmt.Errorf("dist[%d] tiene %d columnas, se esperaban %d", i, len(row), n)
		}
		if err := checkFiniteSlice(fmt.Sprintf("dist[%d]", i), row); err != nil {
			return nil, 0, err
		}
		if math.Abs(row[i]) > 1e-9 {
			return nil, 0, fmt.Errorf("dist[%d][%d] debe ser 0, no %v", i, i, row[i])
		}
		for j := 0; j < n; j++ {
			if row[j] < -1e-9 {
				return nil, 0, fmt.Errorf("dist[%d][%d] negativa: %v", i, j, row[j])
			}
			if math.Abs(row[j]-dist[j][i]) > 1e-9 {
				return nil, 0, fmt.Errorf("matriz no simétrica en (%d,%d): %v vs %v", i, j, row[j], dist[j][i])
			}
		}
	}
	if n == 1 {
		return []int{0}, 0, nil
	}
	if n == 2 {
		return []int{0, 1}, 2 * dist[0][1], nil
	}

	var best []int
	bestCost := math.Inf(1)
	for start := 0; start < n; start++ {
		candidate := twoOpt(dist, nearestNeighbor(dist, start))
		candidate = rotateToZero(candidate)
		c := TourCost(dist, candidate)
		if c < bestCost-1e-12 || (math.Abs(c-bestCost) <= 1e-12 && lexLess(candidate, best)) {
			best, bestCost = candidate, c
		}
	}
	return best, bestCost, nil
}

func nearestNeighbor(dist [][]float64, start int) []int {
	n := len(dist)
	visited := make([]bool, n)
	tour := make([]int, 0, n)
	cur := start
	for len(tour) < n {
		tour = append(tour, cur)
		visited[cur] = true
		next, best := -1, math.Inf(1)
		for j := 0; j < n; j++ {
			if !visited[j] && dist[cur][j] < best {
				next, best = j, dist[cur][j]
			}
		}
		if next >= 0 {
			cur = next
		}
	}
	return tour
}

func twoOpt(dist [][]float64, tour []int) []int {
	n := len(tour)
	for {
		bestGain, bestI, bestJ := 1e-12, -1, -1
		for i := 0; i < n-1; i++ {
			a, b := tour[(i-1+n)%n], tour[i]
			for j := i + 1; j < n; j++ {
				if i == 0 && j == n-1 {
					continue // invertiría el ciclo entero
				}
				c, d := tour[j], tour[(j+1)%n]
				gain := dist[a][b] + dist[c][d] - dist[a][c] - dist[b][d]
				if gain > bestGain {
					bestGain, bestI, bestJ = gain, i, j
				}
			}
		}
		if bestI < 0 {
			return tour
		}
		for lo, hi := bestI, bestJ; lo < hi; lo, hi = lo+1, hi-1 {
			tour[lo], tour[hi] = tour[hi], tour[lo]
		}
	}
}

func rotateToZero(tour []int) []int {
	idx := 0
	for i, v := range tour {
		if v == 0 {
			idx = i
			break
		}
	}
	out := append([]int(nil), tour[idx:]...)
	return append(out, tour[:idx]...)
}

func lexLess(a, b []int) bool {
	if b == nil {
		return true
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
