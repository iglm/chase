package optimizacion

import "fmt"

// --- Capacidad 60: mochila 0/1 por programación dinámica -------------------

// MaxKnapsackCells acota la tabla DP: (n+1)·(capacity+1) celdas. Con
// float64 son ~800 MB en el límite teórico; en la práctica el llamador debe
// escalar pesos y capacidad a enteros pequeños (miles de pesos, kilos,
// minutos) para que la tabla quepa cómoda.
const MaxKnapsackCells = 100_000_000

// Knapsack resuelve la mochila 0/1 exacta por programación dinámica:
// elegir el subconjunto de mayor valor total con peso total <= capacity
// (priorizar libros, visitas o kits con presupuesto fijo). Los pesos y la
// capacidad son enteros; los valores pueden ser cualquier float finito
// (los negativos nunca se eligen). En empate se prefiere no tomar el ítem
// tardío, así el resultado es determinista. Devuelve los índices elegidos
// en orden creciente.
//
// Alcance declarado: pesos enteros (escalar antes de llamar), memoria
// O(n·capacity) con el tope MaxKnapsackCells, sin variantes acotada ni
// multidimensional.
func Knapsack(values []float64, weights []int, capacity int) (selected []int, totalValue float64, totalWeight int, err error) {
	if len(values) != len(weights) {
		return nil, 0, 0, fmt.Errorf("values tiene %d y weights %d", len(values), len(weights))
	}
	if capacity < 0 {
		return nil, 0, 0, fmt.Errorf("capacity negativa: %d", capacity)
	}
	if err := checkFiniteSlice("values", values); err != nil {
		return nil, 0, 0, err
	}
	for i, w := range weights {
		if w < 0 {
			return nil, 0, 0, fmt.Errorf("weights[%d] negativo: %d", i, w)
		}
	}
	n := len(values)
	if int64(n+1)*int64(capacity+1) > MaxKnapsackCells {
		return nil, 0, 0, fmt.Errorf("tabla DP de %d celdas supera el tope %d: escalar pesos/capacidad", int64(n+1)*int64(capacity+1), MaxKnapsackCells)
	}

	// dp[i][c] = mejor valor con los primeros i ítems y capacidad c.
	dp := make([][]float64, n+1)
	for i := range dp {
		dp[i] = make([]float64, capacity+1)
	}
	for i := 1; i <= n; i++ {
		v, w := values[i-1], weights[i-1]
		for c := 0; c <= capacity; c++ {
			best := dp[i-1][c]
			if w <= c {
				if take := dp[i-1][c-w] + v; take > best {
					best = take
				}
			}
			dp[i][c] = best
		}
	}
	selected = []int{}
	for i, c := n, capacity; i >= 1; i-- {
		if dp[i][c] != dp[i-1][c] {
			selected = append(selected, i-1)
			totalWeight += weights[i-1]
			c -= weights[i-1]
		}
	}
	for i, j := 0, len(selected)-1; i < j; i, j = i+1, j-1 {
		selected[i], selected[j] = selected[j], selected[i]
	}
	return selected, dp[n][capacity], totalWeight, nil
}
