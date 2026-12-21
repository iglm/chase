package optimizacion

import (
	"math"
	"testing"
)

func TestBordesSeries(t *testing.T) {
	if _, err := HoltWinters([]float64{1, 2, 3}, 4, 2); err == nil {
		t.Error("HoltWinters debió rechazar menos de dos periodos")
	}
	if _, err := DetectAnomalies(nil, 3.5); err == nil {
		t.Error("DetectAnomalies debió rechazar serie vacía")
	}
	r, err := DetectAnomalies([]float64{5, 5, 5, 5, 9}, 0) // MAD=0, umbral por defecto
	if err != nil || len(r.Indices) != 1 || r.Indices[0] != 4 {
		t.Errorf("MAD=0: %+v, %v", r, err)
	}
}

func TestBordesLP(t *testing.T) {
	// Sin restricciones y sin dirección que mejore: óptimo en cero.
	r, err := SolveLP(LPProblem{Maximize: true, Objective: []float64{-1, 0}})
	if err != nil || r.Status != LPOptimal || r.Objective != 0 {
		t.Errorf("LP sin restricciones: %+v, %v", r, err)
	}
	// Degenerado clásico (ejemplo de Beale, propenso a ciclos sin Bland):
	// min -0.75x1 + 150x2 - 0.02x3 + 6x4, óptimo -0.05.
	r, err = SolveLP(LPProblem{
		Maximize:  false,
		Objective: []float64{-0.75, 150, -0.02, 6},
		A: [][]float64{
			{0.25, -60, -0.04, 9},
			{0.5, -90, -0.02, 3},
			{0, 0, 1, 0},
		},
		B:      []float64{0, 0, 1},
		Senses: []Sense{LessEqual, LessEqual, LessEqual},
	})
	if err != nil || r.Status != LPOptimal || math.Abs(r.Objective-(-0.05)) > 1e-7 {
		t.Errorf("LP de Beale: %+v, %v", r, err)
	}
	if _, err := SolveLP(LPProblem{Objective: []float64{1}, A: [][]float64{{1, 2}}, B: []float64{1}, Senses: []Sense{LessEqual}}); err == nil {
		t.Error("LP debió rechazar dimensiones inconsistentes")
	}
}

func TestBordesAsignacionTSP(t *testing.T) {
	pairs, total, err := Assignment([][]float64{{5}})
	if err != nil || len(pairs) != 1 || total != 5 {
		t.Errorf("asignación 1x1: %v %v %v", pairs, total, err)
	}
	tour, cost, err := TSP([][]float64{{0, 3}, {3, 0}})
	if err != nil || len(tour) != 2 || cost != 6 {
		t.Errorf("TSP n=2: %v %v %v", tour, cost, err)
	}
	if _, _, err := TSP([][]float64{{0, 1}, {2, 0}}); err == nil {
		t.Error("TSP debió rechazar matriz asimétrica")
	}
}

func TestMonteCarloDeterminista(t *testing.T) {
	a, err1 := SimulateNormal(1000, 42, 10, 2)
	b, err2 := SimulateNormal(1000, 42, 10, 2)
	if err1 != nil || err2 != nil || a != b {
		t.Errorf("misma semilla, distinto resumen: %+v vs %+v", a, b)
	}
	c, _ := SimulateNormal(1000, 43, 10, 2)
	if a.Mean == c.Mean {
		t.Error("semillas distintas dieron la misma media")
	}
	// Composición: ingreso = precio × cosecha − costo fijo.
	s, err := Simulate(20000, 7, func(r *RNG) float64 {
		return r.LogNormal(7, 0.3)*r.Triangular(800, 1200, 2000)/1000 - 500
	})
	if err != nil || s.N != 20000 || !(s.P5 < s.P50 && s.P50 < s.P95) {
		t.Errorf("simulación compuesta: %+v, %v", s, err)
	}
}

func TestBordesGrafos(t *testing.T) {
	dist, prev, err := Dijkstra(3, []WeightedEdge{{0, 1, 2}}, 0)
	if err != nil || !math.IsInf(dist[2], 1) || ReconstructPath(prev, 0, 2) != nil {
		t.Errorf("Dijkstra inalcanzable: %v %v %v", dist, prev, err)
	}
	if _, _, err := Dijkstra(2, []WeightedEdge{{0, 1, -1}}, 0); err == nil {
		t.Error("Dijkstra debió rechazar peso negativo")
	}
	_, _, found, err := AStar(2, nil, 0, 1, nil)
	if err != nil || found {
		t.Errorf("A* sin camino: found=%v err=%v", found, err)
	}
	// Camino 0-1-2-3: intermediación no normalizada de 1 y 2 es 2.
	cb, err := BetweennessCentrality(4, [][2]int{{0, 1}, {1, 2}, {2, 3}}, false, false)
	if err != nil || math.Abs(cb[1]-2) > 1e-12 || math.Abs(cb[2]-2) > 1e-12 || cb[0] != 0 {
		t.Errorf("Brandes camino: %v, %v", cb, err)
	}
	pr, err := PageRank(1, nil, 0.85, 0, 0)
	if err != nil || math.Abs(pr[0]-1) > 1e-12 {
		t.Errorf("PageRank n=1: %v, %v", pr, err)
	}
	mst, total, comp, err := MinimumSpanningForest(3, []UndirectedEdge{{0, 1, 4}})
	if err != nil || len(mst) != 1 || total != 4 || comp != 2 {
		t.Errorf("MST bosque: %v %v %d %v", mst, total, comp, err)
	}
}

func TestBordesMochila(t *testing.T) {
	sel, val, w, err := Knapsack([]float64{10, -5, 7}, []int{0, 1, 3}, 3)
	if err != nil || val != 17 || w != 3 || len(sel) != 2 {
		t.Errorf("mochila peso cero/valor negativo: %v %v %d %v", sel, val, w, err)
	}
	if _, _, _, err := Knapsack([]float64{1}, []int{1}, -1); err == nil {
		t.Error("mochila debió rechazar capacidad negativa")
	}
}
