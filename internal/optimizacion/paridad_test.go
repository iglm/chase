package optimizacion

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"
)

// Paridad contra el oráculo Python stdlib (testdata/oraculo.py), que calcula
// los valores esperados por fuerza bruta u otra vía independiente. Los
// conteos se afirman aquí para que una fixture recortada no pase en silencio.

type fixtures struct {
	HoltWinters []struct {
		Series   []float64 `json:"series"`
		Period   int       `json:"period"`
		Horizon  int       `json:"horizon"`
		Alpha    float64   `json:"alpha"`
		Beta     float64   `json:"beta"`
		Gamma    float64   `json:"gamma"`
		SSE      float64   `json:"sse"`
		Forecast []float64 `json:"forecast"`
	} `json:"holtWinters"`
	Anomalies []struct {
		Series    []float64 `json:"series"`
		Threshold float64   `json:"threshold"`
		Indices   []int     `json:"indices"`
		Median    float64   `json:"median"`
		MAD       float64   `json:"mad"`
	} `json:"anomalies"`
	SeasonalAnomalies []struct {
		Series    []float64 `json:"series"`
		Period    int       `json:"period"`
		Threshold float64   `json:"threshold"`
		Indices   []int     `json:"indices"`
	} `json:"seasonalAnomalies"`
	LP []struct {
		Maximize  bool        `json:"maximize"`
		Objective []float64   `json:"objective"`
		A         [][]float64 `json:"a"`
		B         []float64   `json:"b"`
		Senses    []int       `json:"senses"`
		Status    string      `json:"status"`
		Value     float64     `json:"value"`
	} `json:"lp"`
	Assignment []struct {
		Cost  [][]float64 `json:"cost"`
		Total float64     `json:"total"`
	} `json:"assignment"`
	TSP []struct {
		Dist    [][]float64 `json:"dist"`
		Optimum float64     `json:"optimum"`
	} `json:"tsp"`
	MonteCarlo []struct {
		Kind   string    `json:"kind"`
		N      int       `json:"n"`
		Seed   uint64    `json:"seed"`
		Params []float64 `json:"params"`
		Mean   float64   `json:"mean"`
		SD     float64   `json:"sd"`
		Min    float64   `json:"min"`
		Max    float64   `json:"max"`
		P5     float64   `json:"p5"`
		P50    float64   `json:"p50"`
		P95    float64   `json:"p95"`
	} `json:"monteCarlo"`
	Dijkstra []struct {
		N         int          `json:"n"`
		Edges     [][3]float64 `json:"edges"`
		Source    int          `json:"source"`
		Target    int          `json:"target"`
		Heuristic []float64    `json:"heuristic"`
		Dist      []float64    `json:"dist"`
		Cost      float64      `json:"cost"`
	} `json:"dijkstra"`
	Betweenness []struct {
		N          int       `json:"n"`
		Edges      [][2]int  `json:"edges"`
		Directed   bool      `json:"directed"`
		Normalized bool      `json:"normalized"`
		Values     []float64 `json:"values"`
	} `json:"betweenness"`
	PageRank []struct {
		N       int       `json:"n"`
		Edges   [][2]int  `json:"edges"`
		Damping float64   `json:"damping"`
		Values  []float64 `json:"values"`
	} `json:"pageRank"`
	MST []struct {
		N          int          `json:"n"`
		Edges      [][3]float64 `json:"edges"`
		Total      float64      `json:"total"`
		EdgeCount  int          `json:"edgeCount"`
		Components int          `json:"components"`
	} `json:"mst"`
	Knapsack []struct {
		Values   []float64 `json:"values"`
		Weights  []int     `json:"weights"`
		Capacity int       `json:"capacity"`
		Best     float64   `json:"best"`
	} `json:"knapsack"`
}

func loadFixtures(t *testing.T) fixtures {
	t.Helper()
	raw, err := os.ReadFile("testdata/fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx fixtures
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{
		"holtWinters": len(fx.HoltWinters), "anomalies": len(fx.Anomalies),
		"seasonalAnomalies": len(fx.SeasonalAnomalies), "lp": len(fx.LP),
		"assignment": len(fx.Assignment), "tsp": len(fx.TSP),
		"monteCarlo": len(fx.MonteCarlo), "dijkstra": len(fx.Dijkstra),
		"betweenness": len(fx.Betweenness), "pageRank": len(fx.PageRank),
		"mst": len(fx.MST), "knapsack": len(fx.Knapsack),
	}
	want := map[string]int{
		"holtWinters": 12, "anomalies": 21, "seasonalAnomalies": 10, "lp": 34,
		"assignment": 30, "tsp": 20, "monteCarlo": 10, "dijkstra": 30,
		"betweenness": 20, "pageRank": 20, "mst": 25, "knapsack": 30,
	}
	if !reflect.DeepEqual(counts, want) {
		t.Fatalf("conteos de fixture %v, se esperaban %v", counts, want)
	}
	return fx
}

func close(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol*(1+math.Abs(want)) {
		t.Errorf("%s: obtenido %v, esperado %v (tol rel %v)", what, got, want, tol)
	}
}

func TestParidadHoltWinters(t *testing.T) {
	for i, c := range loadFixtures(t).HoltWinters {
		r, err := HoltWinters(c.Series, c.Period, c.Horizon)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		close(t, "alpha", r.Alpha, c.Alpha, 1e-12)
		close(t, "beta", r.Beta, c.Beta, 1e-12)
		close(t, "gamma", r.Gamma, c.Gamma, 1e-12)
		close(t, "sse", r.SSE, c.SSE, 1e-9)
		if len(r.Forecast) != len(c.Forecast) {
			t.Fatalf("caso %d: pronóstico de %d, se esperaban %d", i, len(r.Forecast), len(c.Forecast))
		}
		for h := range r.Forecast {
			close(t, "forecast", r.Forecast[h], c.Forecast[h], 1e-9)
		}
	}
}

func TestParidadAnomalias(t *testing.T) {
	fx := loadFixtures(t)
	for i, c := range fx.Anomalies {
		r, err := DetectAnomalies(c.Series, c.Threshold)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		if !reflect.DeepEqual(r.Indices, c.Indices) {
			t.Errorf("caso %d: índices %v, esperados %v", i, r.Indices, c.Indices)
		}
		close(t, "median", r.Median, c.Median, 1e-12)
		close(t, "mad", r.MAD, c.MAD, 1e-12)
	}
	for i, c := range fx.SeasonalAnomalies {
		r, err := DetectSeasonalAnomalies(c.Series, c.Period, c.Threshold)
		if err != nil {
			t.Fatalf("estacional %d: %v", i, err)
		}
		if !reflect.DeepEqual(r.Indices, c.Indices) {
			t.Errorf("estacional %d: índices %v, esperados %v", i, r.Indices, c.Indices)
		}
	}
}

func TestParidadLP(t *testing.T) {
	for i, c := range loadFixtures(t).LP {
		senses := make([]Sense, len(c.Senses))
		for j, s := range c.Senses {
			senses[j] = Sense(s)
		}
		r, err := SolveLP(LPProblem{Maximize: c.Maximize, Objective: c.Objective, A: c.A, B: c.B, Senses: senses})
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		if string(r.Status) != c.Status {
			t.Fatalf("caso %d: estado %s, esperado %s", i, r.Status, c.Status)
		}
		if c.Status != "optimal" {
			continue
		}
		close(t, "objetivo LP", r.Objective, c.Value, 1e-7)
		// La solución devuelta debe ser factible, no solo el valor.
		for j, x := range r.X {
			if x < -1e-7 {
				t.Errorf("caso %d: x[%d]=%v negativo", i, j, x)
			}
		}
		for row := range c.A {
			lhs := 0.0
			for j := range r.X {
				lhs += c.A[row][j] * r.X[j]
			}
			switch Sense(c.Senses[row]) {
			case LessEqual:
				if lhs > c.B[row]+1e-6 {
					t.Errorf("caso %d restricción %d: %v > %v", i, row, lhs, c.B[row])
				}
			case GreaterEqual:
				if lhs < c.B[row]-1e-6 {
					t.Errorf("caso %d restricción %d: %v < %v", i, row, lhs, c.B[row])
				}
			case Equal:
				close(t, "igualdad LP", lhs, c.B[row], 1e-7)
			}
		}
	}
}

func TestParidadAsignacion(t *testing.T) {
	for i, c := range loadFixtures(t).Assignment {
		pairs, total, err := Assignment(c.Cost)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		close(t, "costo asignación", total, c.Total, 1e-9)
		wantPairs := len(c.Cost)
		if len(c.Cost[0]) < wantPairs {
			wantPairs = len(c.Cost[0])
		}
		if len(pairs) != wantPairs {
			t.Errorf("caso %d: %d parejas, se esperaban %d", i, len(pairs), wantPairs)
		}
		seenRow, seenCol := map[int]bool{}, map[int]bool{}
		for _, p := range pairs {
			if seenRow[p[0]] || seenCol[p[1]] {
				t.Errorf("caso %d: pareja repetida %v", i, p)
			}
			seenRow[p[0]], seenCol[p[1]] = true, true
		}
	}
}

func TestParidadTSP(t *testing.T) {
	optimal := 0
	cases := loadFixtures(t).TSP
	for i, c := range cases {
		tour, cost, err := TSP(c.Dist)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		n := len(c.Dist)
		if len(tour) != n || tour[0] != 0 {
			t.Fatalf("caso %d: recorrido inválido %v", i, tour)
		}
		seen := make([]bool, n)
		for _, v := range tour {
			if v < 0 || v >= n || seen[v] {
				t.Fatalf("caso %d: recorrido no es permutación %v", i, tour)
			}
			seen[v] = true
		}
		close(t, "costo recorrido", cost, TourCost(c.Dist, tour), 1e-12)
		if cost < c.Optimum-1e-9 {
			t.Errorf("caso %d: costo %v por debajo del óptimo de fuerza bruta %v", i, cost, c.Optimum)
		}
		if math.Abs(cost-c.Optimum) <= 1e-9 {
			optimal++
		}
		// Nunca peor que el vecino más cercano pelado desde 0.
		if nn := TourCost(c.Dist, nearestNeighbor(c.Dist, 0)); cost > nn+1e-9 {
			t.Errorf("caso %d: 2-opt %v peor que vecino cercano %v", i, cost, nn)
		}
	}
	t.Logf("TSP 2-opt alcanzó el óptimo de fuerza bruta en %d/%d casos euclídeos", optimal, len(cases))
}

func TestParidadMonteCarlo(t *testing.T) {
	for i, c := range loadFixtures(t).MonteCarlo {
		var s Summary
		var err error
		switch c.Kind {
		case "normal":
			s, err = SimulateNormal(c.N, c.Seed, c.Params[0], c.Params[1])
		case "triangular":
			s, err = SimulateTriangular(c.N, c.Seed, c.Params[0], c.Params[1], c.Params[2])
		case "lognormal":
			s, err = SimulateLogNormal(c.N, c.Seed, c.Params[0], c.Params[1])
		default:
			t.Fatalf("caso %d: tipo desconocido %s", i, c.Kind)
		}
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		close(t, "mean", s.Mean, c.Mean, 1e-9)
		close(t, "sd", s.SD, c.SD, 1e-9)
		close(t, "min", s.Min, c.Min, 1e-9)
		close(t, "max", s.Max, c.Max, 1e-9)
		close(t, "p5", s.P5, c.P5, 1e-9)
		close(t, "p50", s.P50, c.P50, 1e-9)
		close(t, "p95", s.P95, c.P95, 1e-9)
	}
}

func TestParidadDijkstraYAStar(t *testing.T) {
	for i, c := range loadFixtures(t).Dijkstra {
		edges := make([]WeightedEdge, len(c.Edges))
		for j, e := range c.Edges {
			edges[j] = WeightedEdge{int(e[0]), int(e[1]), e[2]}
		}
		dist, prev, err := Dijkstra(c.N, edges, c.Source)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		for v := range dist {
			close(t, "dist", dist[v], c.Dist[v], 1e-9)
		}
		path := ReconstructPath(prev, c.Source, c.Target)
		if path == nil || path[0] != c.Source || path[len(path)-1] != c.Target {
			t.Errorf("caso %d: camino reconstruido inválido %v", i, path)
		}
		apath, acost, found, err := AStar(c.N, edges, c.Source, c.Target, c.Heuristic)
		if err != nil || !found {
			t.Fatalf("caso %d A*: found=%v err=%v", i, found, err)
		}
		close(t, "costo A*", acost, c.Cost, 1e-9)
		if apath[0] != c.Source || apath[len(apath)-1] != c.Target {
			t.Errorf("caso %d: camino A* inválido %v", i, apath)
		}
	}
}

func TestParidadBrandes(t *testing.T) {
	for i, c := range loadFixtures(t).Betweenness {
		got, err := BetweennessCentrality(c.N, c.Edges, c.Directed, c.Normalized)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		for v := range got {
			close(t, "betweenness", got[v], c.Values[v], 1e-9)
		}
	}
}

func TestParidadPageRank(t *testing.T) {
	for i, c := range loadFixtures(t).PageRank {
		got, err := PageRank(c.N, c.Edges, c.Damping, 1e-13, 10000)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		sum := 0.0
		for v := range got {
			close(t, "pagerank", got[v], c.Values[v], 1e-9)
			sum += got[v]
		}
		close(t, "suma pagerank", sum, 1, 1e-9)
	}
}

func TestParidadMST(t *testing.T) {
	for i, c := range loadFixtures(t).MST {
		edges := make([]UndirectedEdge, len(c.Edges))
		for j, e := range c.Edges {
			edges[j] = UndirectedEdge{int(e[0]), int(e[1]), e[2]}
		}
		mst, total, components, err := MinimumSpanningForest(c.N, edges)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		close(t, "total MST", total, c.Total, 1e-9)
		if len(mst) != c.EdgeCount || components != c.Components {
			t.Errorf("caso %d: %d aristas/%d componentes, esperados %d/%d",
				i, len(mst), components, c.EdgeCount, c.Components)
		}
		if len(mst) != c.N-components {
			t.Errorf("caso %d: bosque con %d aristas para n=%d, componentes=%d", i, len(mst), c.N, components)
		}
	}
}

func TestParidadMochila(t *testing.T) {
	for i, c := range loadFixtures(t).Knapsack {
		selected, value, weight, err := Knapsack(c.Values, c.Weights, c.Capacity)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		close(t, "valor mochila", value, c.Best, 1e-9)
		if weight > c.Capacity {
			t.Errorf("caso %d: peso %d supera capacidad %d", i, weight, c.Capacity)
		}
		sumV, sumW := 0.0, 0
		for _, idx := range selected {
			sumV += c.Values[idx]
			sumW += c.Weights[idx]
		}
		close(t, "valor selección", sumV, value, 1e-9)
		if sumW != weight {
			t.Errorf("caso %d: peso selección %d != %d", i, sumW, weight)
		}
	}
}
