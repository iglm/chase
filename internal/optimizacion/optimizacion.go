// Package optimizacion cosecha, solo con la biblioteca estándar de Go y sin
// cgo, las capacidades 45, 47, 48, 49, 50, 51, 52, 53, 54, 56 y 60 de la
// evaluación de 120 capacidades Python→Go para Chase: Holt-Winters,
// anomalías en series, programación lineal por simplex denso, asignación
// húngara, rutas TSP con 2-opt, Monte Carlo con semilla, Dijkstra/A*,
// centralidad de Brandes, PageRank, árbol de expansión mínima de Kruskal y
// mochila 0/1 por programación dinámica.
//
// Todo es determinista: sin reloj, sin aleatoriedad global y con desempates
// fijos. Los alcances y límites de cada capacidad se declaran en su función
// y en el README del paquete.
package optimizacion

import (
	"errors"
	"fmt"
	"math"
)

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

func checkFiniteSlice(name string, xs []float64) error {
	for i, x := range xs {
		if !finite(x) {
			return fmt.Errorf("%s[%d] no es finito: %v", name, i, x)
		}
	}
	return nil
}

var errEmpty = errors.New("entrada vacía")
