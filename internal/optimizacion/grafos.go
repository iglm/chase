package optimizacion

import (
	"container/heap"
	"fmt"
	"math"
	"sort"
)

// WeightedEdge es una arista dirigida con peso (para Dijkstra/A*).
type WeightedEdge struct {
	From, To int
	Weight   float64
}

// UndirectedEdge es una arista no dirigida con peso (para Kruskal).
type UndirectedEdge struct {
	U, V   int
	Weight float64
}

func checkNodes(n int, edges []WeightedEdge) error {
	if n < 1 {
		return fmt.Errorf("n debe ser >= 1, no %d", n)
	}
	for i, e := range edges {
		if e.From < 0 || e.From >= n || e.To < 0 || e.To >= n {
			return fmt.Errorf("edges[%d] fuera de rango: %d->%d con n=%d", i, e.From, e.To, n)
		}
		if !finite(e.Weight) || e.Weight < 0 {
			return fmt.Errorf("edges[%d] peso inválido %v: Dijkstra/A* exigen pesos >= 0", i, e.Weight)
		}
	}
	return nil
}

func adjacency(n int, edges []WeightedEdge) [][]WeightedEdge {
	adj := make([][]WeightedEdge, n)
	for _, e := range edges {
		adj[e.From] = append(adj[e.From], e)
	}
	for i := range adj { // orden fijo: determinismo ante empates
		sort.Slice(adj[i], func(a, b int) bool {
			if adj[i][a].To != adj[i][b].To {
				return adj[i][a].To < adj[i][b].To
			}
			return adj[i][a].Weight < adj[i][b].Weight
		})
	}
	return adj
}

type pqItem struct {
	node int
	prio float64
}
type priorityQueue []pqItem

func (q priorityQueue) Len() int { return len(q) }
func (q priorityQueue) Less(i, j int) bool {
	if q[i].prio != q[j].prio {
		return q[i].prio < q[j].prio
	}
	return q[i].node < q[j].node
}
func (q priorityQueue) Swap(i, j int)       { q[i], q[j] = q[j], q[i] }
func (q *priorityQueue) Push(x interface{}) { *q = append(*q, x.(pqItem)) }
func (q *priorityQueue) Pop() interface{} {
	old := *q
	item := old[len(old)-1]
	*q = old[:len(old)-1]
	return item
}

// --- Capacidad 52: caminos mínimos (Dijkstra / A*) -------------------------

// Dijkstra calcula distancias mínimas desde source en un grafo dirigido con
// pesos >= 0. Los nodos inalcanzables quedan con distancia +Inf y prev -1.
// Ante caminos de igual costo el desempate es determinista (menor nodo
// primero en la cola), aunque el camino devuelto no promete ser el
// lexicográficamente menor.
func Dijkstra(n int, edges []WeightedEdge, source int) (dist []float64, prev []int, err error) {
	if err := checkNodes(n, edges); err != nil {
		return nil, nil, err
	}
	if source < 0 || source >= n {
		return nil, nil, fmt.Errorf("source fuera de rango: %d con n=%d", source, n)
	}
	adj := adjacency(n, edges)
	dist = make([]float64, n)
	prev = make([]int, n)
	for i := range dist {
		dist[i], prev[i] = math.Inf(1), -1
	}
	dist[source] = 0
	pq := &priorityQueue{{source, 0}}
	heap.Init(pq)
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(pqItem)
		if cur.prio > dist[cur.node] {
			continue
		}
		for _, e := range adj[cur.node] {
			if nd := cur.prio + e.Weight; nd < dist[e.To]-1e-12 {
				dist[e.To], prev[e.To] = nd, cur.node
				heap.Push(pq, pqItem{e.To, nd})
			}
		}
	}
	return dist, prev, nil
}

// ReconstructPath reconstruye el camino source→target desde el prev de
// Dijkstra; devuelve nil si target es inalcanzable.
func ReconstructPath(prev []int, source, target int) []int {
	if target != source && (target < 0 || target >= len(prev) || prev[target] < 0) {
		return nil
	}
	var rev []int
	for cur := target; ; cur = prev[cur] {
		rev = append(rev, cur)
		if cur == source {
			break
		}
		if prev[cur] < 0 {
			return nil
		}
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

// AStar busca el camino mínimo source→target guiado por heuristic (una
// estimación por nodo de la distancia restante; nil equivale a Dijkstra).
// La heurística debe ser admisible (nunca sobreestimar) para garantizar el
// óptimo; eso es responsabilidad del llamador y no se verifica. Devuelve
// found=false si no hay camino.
func AStar(n int, edges []WeightedEdge, source, target int, heuristic []float64) (path []int, cost float64, found bool, err error) {
	if err := checkNodes(n, edges); err != nil {
		return nil, 0, false, err
	}
	if source < 0 || source >= n || target < 0 || target >= n {
		return nil, 0, false, fmt.Errorf("source/target fuera de rango: %d, %d con n=%d", source, target, n)
	}
	h := heuristic
	if h == nil {
		h = make([]float64, n)
	}
	if len(h) != n {
		return nil, 0, false, fmt.Errorf("heuristic tiene %d valores, se esperaban %d", len(h), n)
	}
	for i, v := range h {
		if !finite(v) || v < 0 {
			return nil, 0, false, fmt.Errorf("heuristic[%d] inválida: %v", i, v)
		}
	}
	adj := adjacency(n, edges)
	g := make([]float64, n)
	prev := make([]int, n)
	for i := range g {
		g[i], prev[i] = math.Inf(1), -1
	}
	g[source] = 0
	pq := &priorityQueue{{source, h[source]}}
	heap.Init(pq)
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(pqItem)
		if cur.node == target {
			return ReconstructPath(prev, source, target), g[target], true, nil
		}
		if cur.prio > g[cur.node]+h[cur.node]+1e-12 {
			continue
		}
		for _, e := range adj[cur.node] {
			if ng := g[cur.node] + e.Weight; ng < g[e.To]-1e-12 {
				g[e.To], prev[e.To] = ng, cur.node
				heap.Push(pq, pqItem{e.To, ng + h[e.To]})
			}
		}
	}
	return nil, math.Inf(1), false, nil
}

// --- Capacidad 53: centralidad de intermediación (Brandes) -----------------

func simpleAdjacency(n int, edges [][2]int, directed bool) ([][]int, error) {
	if n < 1 {
		return nil, fmt.Errorf("n debe ser >= 1, no %d", n)
	}
	seen := make(map[[2]int]bool)
	adj := make([][]int, n)
	add := func(u, v int) {
		if u == v || seen[[2]int{u, v}] {
			return
		}
		seen[[2]int{u, v}] = true
		adj[u] = append(adj[u], v)
	}
	for i, e := range edges {
		if e[0] < 0 || e[0] >= n || e[1] < 0 || e[1] >= n {
			return nil, fmt.Errorf("edges[%d] fuera de rango: %v con n=%d", i, e, n)
		}
		add(e[0], e[1])
		if !directed {
			add(e[1], e[0])
		}
	}
	for i := range adj {
		sort.Ints(adj[i])
	}
	return adj, nil
}

// BetweennessCentrality calcula la centralidad de intermediación con el
// algoritmo de Brandes O(n·(n+m)) sobre grafo no ponderado: fracción de
// caminos mínimos entre pares que pasa por cada nodo (extremos excluidos,
// como networkx). Aristas duplicadas y bucles se ignoran. Con normalized,
// divide por (n−1)(n−2) si es dirigido o por (n−1)(n−2)/2 si no, la misma
// convención de networkx. Alcance declarado: sin pesos; para pesos habría
// que correr Dijkstra por fuente en vez de BFS.
func BetweennessCentrality(n int, edges [][2]int, directed, normalized bool) ([]float64, error) {
	adj, err := simpleAdjacency(n, edges, directed)
	if err != nil {
		return nil, err
	}
	cb := make([]float64, n)
	for s := 0; s < n; s++ {
		var stack []int
		pred := make([][]int, n)
		sigma := make([]float64, n)
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		sigma[s], dist[s] = 1, 0
		queue := []int{s}
		for len(queue) > 0 {
			v := queue[0]
			queue = queue[1:]
			stack = append(stack, v)
			for _, w := range adj[v] {
				if dist[w] < 0 {
					dist[w] = dist[v] + 1
					queue = append(queue, w)
				}
				if dist[w] == dist[v]+1 {
					sigma[w] += sigma[v]
					pred[w] = append(pred[w], v)
				}
			}
		}
		delta := make([]float64, n)
		for len(stack) > 0 {
			w := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, v := range pred[w] {
				delta[v] += (sigma[v] / sigma[w]) * (1 + delta[w])
			}
			if w != s {
				cb[w] += delta[w]
			}
		}
	}
	if !directed {
		for i := range cb {
			cb[i] /= 2
		}
	}
	if normalized && n > 2 {
		scale := float64((n - 1) * (n - 2))
		if !directed {
			scale /= 2
		}
		for i := range cb {
			cb[i] /= scale
		}
	}
	return cb, nil
}

// --- Capacidad 54: PageRank -------------------------------------------------

// PageRank calcula PageRank por iteración de potencias sobre grafo dirigido
// (aristas duplicadas cuentan una vez; los bucles sí cuentan, como en
// networkx). Los nodos sin salida reparten su masa uniformemente. damping
// en [0,1); tol <= 0 usa 1e-12 y maxIter <= 0 usa 1000; para cuando el
// cambio L1 baja de tol. Sirve para priorizar libros y artículos por la red
// de citas.
func PageRank(n int, edges [][2]int, damping, tol float64, maxIter int) ([]float64, error) {
	if n < 1 {
		return nil, fmt.Errorf("n debe ser >= 1, no %d", n)
	}
	if damping < 0 || damping >= 1 || !finite(damping) {
		return nil, fmt.Errorf("damping debe estar en [0,1), no %v", damping)
	}
	if tol <= 0 {
		tol = 1e-12
	}
	if maxIter <= 0 {
		maxIter = 1000
	}
	seen := make(map[[2]int]bool)
	out := make([][]int, n)
	for i, e := range edges {
		if e[0] < 0 || e[0] >= n || e[1] < 0 || e[1] >= n {
			return nil, fmt.Errorf("edges[%d] fuera de rango: %v con n=%d", i, e, n)
		}
		if seen[e] {
			continue
		}
		seen[e] = true
		out[e[0]] = append(out[e[0]], e[1])
	}
	pr := make([]float64, n)
	for i := range pr {
		pr[i] = 1 / float64(n)
	}
	for iter := 0; iter < maxIter; iter++ {
		next := make([]float64, n)
		base := (1 - damping) / float64(n)
		dangling := 0.0
		for u := 0; u < n; u++ {
			if len(out[u]) == 0 {
				dangling += pr[u]
			}
		}
		for i := range next {
			next[i] = base + damping*dangling/float64(n)
		}
		for u := 0; u < n; u++ {
			if len(out[u]) == 0 {
				continue
			}
			share := damping * pr[u] / float64(len(out[u]))
			for _, v := range out[u] {
				next[v] += share
			}
		}
		change := 0.0
		for i := range pr {
			change += math.Abs(next[i] - pr[i])
		}
		pr = next
		if change < tol {
			break
		}
	}
	return pr, nil
}

// --- Capacidad 56: árbol de expansión mínima (Kruskal) ---------------------

// MinimumSpanningForest calcula el bosque de expansión mínima con Kruskal
// y union-find: si el grafo es conexo es el árbol (n−1 aristas); si no,
// devuelve el bosque y el número de componentes, sin inventar conexiones.
// Las aristas devueltas van ordenadas por (peso, U, V) con U<V, y los
// bucles se ignoran. Útil para tender sensores, riego o rutas de acopio al
// menor costo total.
func MinimumSpanningForest(n int, edges []UndirectedEdge) (mst []UndirectedEdge, total float64, components int, err error) {
	if n < 1 {
		return nil, 0, 0, fmt.Errorf("n debe ser >= 1, no %d", n)
	}
	sorted := make([]UndirectedEdge, 0, len(edges))
	for i, e := range edges {
		if e.U < 0 || e.U >= n || e.V < 0 || e.V >= n {
			return nil, 0, 0, fmt.Errorf("edges[%d] fuera de rango: %d-%d con n=%d", i, e.U, e.V, n)
		}
		if !finite(e.Weight) {
			return nil, 0, 0, fmt.Errorf("edges[%d] peso no finito: %v", i, e.Weight)
		}
		if e.U == e.V {
			continue
		}
		if e.U > e.V {
			e.U, e.V = e.V, e.U
		}
		sorted = append(sorted, e)
	}
	sort.Slice(sorted, func(a, b int) bool {
		if sorted[a].Weight != sorted[b].Weight {
			return sorted[a].Weight < sorted[b].Weight
		}
		if sorted[a].U != sorted[b].U {
			return sorted[a].U < sorted[b].U
		}
		return sorted[a].V < sorted[b].V
	})
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	components = n
	for _, e := range sorted {
		ru, rv := find(e.U), find(e.V)
		if ru == rv {
			continue
		}
		parent[ru] = rv
		mst = append(mst, e)
		total += e.Weight
		components--
	}
	if mst == nil {
		mst = []UndirectedEdge{}
	}
	return mst, total, components, nil
}
