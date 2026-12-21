// Package algoritmos holds classic algorithms implemented from
// scratch with only the Go standard library, wired as local
// 0-token tools (M-328, harvest of TheAlgorithms/Go, MIT: ideas
// reimplemented, no code copied, no dependency added):
//
//   - Aho-Corasick: find many terms in a text in one pass
//     (memory/books search without a model).
//   - Levenshtein: edit distance to forgive typing slips in
//     natural phrases.
//   - Dijkstra: shortest route over weighted stretches
//     (farm/delivery routes).
//   - LRU cache: bounded memory for repeated local answers.
package algoritmos

import (
	"container/heap"
	"container/list"
	"math"
	"strings"
	"sync"
)

// ---------- Aho-Corasick ----------

// Match is one occurrence of a pattern in a text. Start and End
// are rune offsets, End exclusive.
type Match struct {
	Pattern string
	Start   int
	End     int
}

type acNode struct {
	next map[rune]int
	fail int
	out  []int // pattern indexes ending at or through this node
}

// Matcher is a compiled Aho-Corasick automaton.
type Matcher struct {
	nodes    []acNode
	patterns []string
	lengths  []int
}

// NewMatcher compiles patterns (empty and duplicate patterns are
// dropped, first occurrence wins). Matching is case-insensitive:
// patterns and text are lowercased rune by rune.
func NewMatcher(patterns []string) *Matcher {
	m := &Matcher{nodes: []acNode{{next: map[rune]int{}}}}
	seen := map[string]bool{}
	for _, p := range patterns {
		low := strings.ToLower(strings.TrimSpace(p))
		if low == "" || seen[low] {
			continue
		}
		seen[low] = true
		idx := len(m.patterns)
		m.patterns = append(m.patterns, strings.TrimSpace(p))
		runes := []rune(low)
		m.lengths = append(m.lengths, len(runes))
		node := 0
		for _, r := range runes {
			nxt, ok := m.nodes[node].next[r]
			if !ok {
				nxt = len(m.nodes)
				m.nodes[node].next[r] = nxt
				m.nodes = append(m.nodes, acNode{next: map[rune]int{}})
			}
			node = nxt
		}
		m.nodes[node].out = append(m.nodes[node].out, idx)
	}
	m.buildFailures()
	return m
}

func (m *Matcher) buildFailures() {
	queue := []int{}
	for _, child := range m.nodes[0].next {
		m.nodes[child].fail = 0
		queue = append(queue, child)
	}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		// Inherit outputs through the failure link so suffix
		// patterns (e.g. "roya" inside "broya") also report.
		if f := m.nodes[v].fail; f != v {
			m.nodes[v].out = append(m.nodes[v].out, m.nodes[f].out...)
		}
		for r, child := range m.nodes[v].next {
			f := m.nodes[v].fail
			for f != 0 {
				if _, ok := m.nodes[f].next[r]; ok {
					break
				}
				f = m.nodes[f].fail
			}
			if nxt, ok := m.nodes[f].next[r]; ok && nxt != child {
				m.nodes[child].fail = nxt
			} else {
				m.nodes[child].fail = 0
			}
			queue = append(queue, child)
		}
	}
}

// Patterns returns the compiled patterns in order.
func (m *Matcher) Patterns() []string {
	return append([]string(nil), m.patterns...)
}

// FindAll returns every occurrence (including overlaps) in one
// pass over the text, ordered by end position.
func (m *Matcher) FindAll(text string) []Match {
	if len(m.patterns) == 0 {
		return nil
	}
	runes := []rune(strings.ToLower(text))
	var matches []Match
	node := 0
	for i, r := range runes {
		for node != 0 {
			if _, ok := m.nodes[node].next[r]; ok {
				break
			}
			node = m.nodes[node].fail
		}
		if nxt, ok := m.nodes[node].next[r]; ok {
			node = nxt
		}
		for _, idx := range m.nodes[node].out {
			matches = append(matches, Match{
				Pattern: m.patterns[idx],
				Start:   i - m.lengths[idx] + 1,
				End:     i + 1,
			})
		}
	}
	return matches
}

// CountByPattern counts occurrences per pattern (patterns with
// zero hits are present with 0).
func (m *Matcher) CountByPattern(text string) map[string]int {
	counts := map[string]int{}
	for _, p := range m.patterns {
		counts[p] = 0
	}
	for _, match := range m.FindAll(text) {
		counts[match.Pattern]++
	}
	return counts
}

// ---------- Levenshtein ----------

// Levenshtein is the edit distance (insert/delete/substitute)
// between two strings, counted in runes.
func Levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min3(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

// Closest returns the candidate with the smallest edit distance
// to word, if that distance is <= maxDist. Ties keep the first
// candidate. Comparison is case-insensitive.
func Closest(word string, candidates []string, maxDist int) (string, int, bool) {
	best, bestDist := "", maxDist+1
	low := strings.ToLower(strings.TrimSpace(word))
	for _, c := range candidates {
		d := Levenshtein(low, strings.ToLower(strings.TrimSpace(c)))
		if d < bestDist {
			best, bestDist = c, d
		}
	}
	if bestDist > maxDist {
		return "", bestDist, false
	}
	return best, bestDist, true
}

// ---------- Dijkstra ----------

// Edge is one weighted stretch between two named places. Edges
// are treated as undirected (a farm road goes both ways).
type Edge struct {
	From, To string
	Cost     float64
}

type pqItem struct {
	node string
	cost float64
}
type priorityQueue []pqItem

func (q priorityQueue) Len() int           { return len(q) }
func (q priorityQueue) Less(i, j int) bool { return q[i].cost < q[j].cost }
func (q priorityQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *priorityQueue) Push(x any)        { *q = append(*q, x.(pqItem)) }
func (q *priorityQueue) Pop() any {
	old := *q
	item := old[len(old)-1]
	*q = old[:len(old)-1]
	return item
}

// ShortestPath runs Dijkstra over undirected edges with
// non-negative costs and returns the place-by-place route and
// its total cost. ok=false when there is no route or a cost is
// negative/NaN.
func ShortestPath(edges []Edge, from, to string) (path []string, total float64, ok bool) {
	adj := map[string][]Edge{}
	for _, e := range edges {
		if e.Cost < 0 || math.IsNaN(e.Cost) || e.From == "" || e.To == "" {
			return nil, 0, false
		}
		adj[e.From] = append(adj[e.From], e)
		adj[e.To] = append(adj[e.To], Edge{From: e.To, To: e.From, Cost: e.Cost})
	}
	if from == to {
		return []string{from}, 0, true
	}
	dist := map[string]float64{from: 0}
	prev := map[string]string{}
	visited := map[string]bool{}
	q := &priorityQueue{{node: from, cost: 0}}
	heap.Init(q)
	for q.Len() > 0 {
		item := heap.Pop(q).(pqItem)
		if visited[item.node] {
			continue
		}
		visited[item.node] = true
		if item.node == to {
			break
		}
		for _, e := range adj[item.node] {
			nd := item.cost + e.Cost
			if cur, seen := dist[e.To]; !seen || nd < cur {
				dist[e.To] = nd
				prev[e.To] = item.node
				heap.Push(q, pqItem{node: e.To, cost: nd})
			}
		}
	}
	total, ok = dist[to]
	if !ok {
		return nil, 0, false
	}
	for node := to; ; node = prev[node] {
		path = append([]string{node}, path...)
		if node == from {
			break
		}
	}
	return path, total, true
}

// ---------- LRU cache ----------

type lruEntry[K comparable, V any] struct {
	key   K
	value V
}

// LRU is a bounded least-recently-used cache, safe for
// concurrent use. Capacity <= 0 means 128.
type LRU[K comparable, V any] struct {
	mu       sync.Mutex
	capacity int
	order    *list.List // front = most recent
	items    map[K]*list.Element
	hits     int
	misses   int
}

// NewLRU creates an LRU cache with the given capacity.
func NewLRU[K comparable, V any](capacity int) *LRU[K, V] {
	if capacity <= 0 {
		capacity = 128
	}
	return &LRU[K, V]{
		capacity: capacity,
		order:    list.New(),
		items:    map[K]*list.Element{},
	}
}

// Get returns the value and marks it most-recently-used.
func (c *LRU[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		c.misses++
		var zero V
		return zero, false
	}
	c.hits++
	c.order.MoveToFront(el)
	return el.Value.(lruEntry[K, V]).value, true
}

// Put inserts or updates a value, evicting the
// least-recently-used entry when over capacity.
func (c *LRU[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		el.Value = lruEntry[K, V]{key: key, value: value}
		c.order.MoveToFront(el)
		return
	}
	c.items[key] = c.order.PushFront(lruEntry[K, V]{key: key, value: value})
	for c.order.Len() > c.capacity {
		back := c.order.Back()
		if back == nil {
			break
		}
		delete(c.items, back.Value.(lruEntry[K, V]).key)
		c.order.Remove(back)
	}
}

// Clear drops every cached entry (idle hibernation); hit/miss
// counters stay, they are audit, not cache.
func (c *LRU[K, V]) Clear() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.order.Len()
	c.order.Init()
	c.items = map[K]*list.Element{}
	return n
}

// Len is the number of cached entries.
func (c *LRU[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.order.Len()
}

// Stats returns cumulative hits and misses.
func (c *LRU[K, V]) Stats() (hits, misses int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses
}
