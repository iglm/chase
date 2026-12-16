// Package graph builds Chase's own knowledge graph from the
// cerebro Markdown: notes, [[wikilinks]], Markdown links and
// #tags become nodes and edges. Original implementation (no
// Obsidian code, assets or branding copied — a graph view of
// linked notes is a generic idea); Go stdlib only, local, 0
// tokens. It powers the desktop/Android graph section and
// "graph engineering": deterministic neighborhood expansion,
// hubs, orphans, components and shortest paths used to pack
// context before any model call.
package graph

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const MaxFileBytes = 256 << 10
const MaxNodes = 2000

type Node struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Kind   string `json:"kind"` // nota | etiqueta | faltante
	Path   string `json:"path,omitempty"`
	Degree int    `json:"degree"`
	Orphan bool   `json:"orphan"`
}

type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Kind string `json:"kind"` // wikilink | enlace | etiqueta
}

type Stats struct {
	Notes      int      `json:"notes"`
	Tags       int      `json:"tags"`
	Missing    int      `json:"missing"`
	Edges      int      `json:"edges"`
	Orphans    int      `json:"orphans"`
	Components int      `json:"components"`
	Hubs       []string `json:"hubs"`
}

type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
	Stats Stats  `json:"stats"`
	adj   map[string]map[string]bool
	byID  map[string]*Node
}

var (
	wikiRe = regexp.MustCompile(`\[\[([^\]|#]+)(?:#[^\]|]*)?(?:\|[^\]]*)?\]\]`)
	mdRe   = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)`)
	tagRe  = regexp.MustCompile(`(?:^|\s)#([\p{L}\p{N}_][\p{L}\p{N}_/-]*)`)
	headRe = regexp.MustCompile(`(?m)^#\s+(.+)$`)
)

func fold(s string) string {
	r := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	return strings.ToLower(strings.TrimSpace(r.Replace(s)))
}

func titleOf(rel, text string) string {
	if m := headRe.FindStringSubmatch(text); m != nil {
		return strings.TrimSpace(m[1])
	}
	return strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
}

// Build walks dir for .md files and links them. Links resolve by
// relative path or by unique base name/title (wikilink style);
// unresolved targets become "faltante" nodes, never invented files.
func Build(dir string) (*Graph, error) {
	g := &Graph{adj: map[string]map[string]bool{}, byID: map[string]*Node{}}
	type doc struct{ rel, text string }
	var docs []doc
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".md") {
			return err
		}
		f, e := os.Open(path)
		if e != nil {
			return nil
		}
		b, _ := io.ReadAll(io.LimitReader(f, MaxFileBytes))
		f.Close()
		rel, _ := filepath.Rel(dir, path)
		docs = append(docs, doc{filepath.ToSlash(rel), string(b)})
		return nil
	})
	if err != nil {
		return g, err
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].rel < docs[j].rel })
	if len(docs) > MaxNodes {
		docs = docs[:MaxNodes]
	}
	lookup := map[string]string{}
	add := func(n Node) string {
		if _, ok := g.byID[n.ID]; !ok {
			g.Nodes = append(g.Nodes, n)
			g.byID[n.ID] = &g.Nodes[len(g.Nodes)-1]
		}
		return n.ID
	}
	for _, d := range docs {
		id := "nota:" + d.rel
		add(Node{ID: id, Label: titleOf(d.rel, d.text), Kind: "nota", Path: d.rel})
		for _, key := range []string{d.rel, strings.TrimSuffix(d.rel, ".md"),
			filepath.Base(d.rel), strings.TrimSuffix(filepath.Base(d.rel), ".md"),
			titleOf(d.rel, d.text)} {
			if _, taken := lookup[fold(key)]; !taken {
				lookup[fold(key)] = id
			}
		}
	}
	seenEdge := map[string]bool{}
	link := func(from, to, kind string) {
		if from == to {
			return
		}
		k := from + ">" + to + ">" + kind
		if seenEdge[k] {
			return
		}
		seenEdge[k] = true
		g.Edges = append(g.Edges, Edge{from, to, kind})
		for _, p := range [][2]string{{from, to}, {to, from}} {
			if g.adj[p[0]] == nil {
				g.adj[p[0]] = map[string]bool{}
			}
			g.adj[p[0]][p[1]] = true
		}
	}
	resolve := func(fromRel, target string) string {
		target = strings.TrimSpace(strings.Trim(target, "<>"))
		if target == "" || strings.HasPrefix(target, "http") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
			return ""
		}
		target = strings.Split(target, "#")[0]
		cands := []string{target,
			filepath.ToSlash(filepath.Join(filepath.Dir(fromRel), target)),
			target + ".md", filepath.ToSlash(filepath.Join(filepath.Dir(fromRel), target+".md"))}
		for _, c := range cands {
			if id, ok := lookup[fold(c)]; ok {
				return id
			}
		}
		label := strings.TrimSuffix(filepath.Base(target), ".md")
		return add(Node{ID: "faltante:" + fold(target), Label: label, Kind: "faltante"})
	}
	for _, d := range docs {
		from := "nota:" + d.rel
		for _, m := range wikiRe.FindAllStringSubmatch(d.text, -1) {
			if to := resolve(d.rel, m[1]); to != "" {
				link(from, to, "wikilink")
			}
		}
		for _, m := range mdRe.FindAllStringSubmatch(d.text, -1) {
			if to := resolve(d.rel, m[1]); to != "" {
				link(from, to, "enlace")
			}
		}
		for _, m := range tagRe.FindAllStringSubmatch(d.text, -1) {
			tag := fold(m[1])
			if tag == "" {
				continue
			}
			to := add(Node{ID: "etiqueta:" + tag, Label: "#" + m[1], Kind: "etiqueta"})
			link(from, to, "etiqueta")
		}
	}
	g.finish()
	return g, nil
}

func (g *Graph) finish() {
	for i := range g.Nodes {
		g.Nodes[i].Degree = len(g.adj[g.Nodes[i].ID])
		g.Nodes[i].Orphan = g.Nodes[i].Kind == "nota" && g.Nodes[i].Degree == 0
		switch g.Nodes[i].Kind {
		case "nota":
			g.Stats.Notes++
		case "etiqueta":
			g.Stats.Tags++
		case "faltante":
			g.Stats.Missing++
		}
		if g.Nodes[i].Orphan {
			g.Stats.Orphans++
		}
	}
	g.Stats.Edges = len(g.Edges)
	seen := map[string]bool{}
	for _, n := range g.Nodes {
		if seen[n.ID] {
			continue
		}
		g.Stats.Components++
		queue := []string{n.ID}
		seen[n.ID] = true
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for nb := range g.adj[cur] {
				if !seen[nb] {
					seen[nb] = true
					queue = append(queue, nb)
				}
			}
		}
	}
	hubs := append([]Node(nil), g.Nodes...)
	sort.Slice(hubs, func(i, j int) bool {
		if hubs[i].Degree != hubs[j].Degree {
			return hubs[i].Degree > hubs[j].Degree
		}
		return hubs[i].Label < hubs[j].Label
	})
	for i := 0; i < len(hubs) && i < 5; i++ {
		if hubs[i].Degree > 0 {
			g.Stats.Hubs = append(g.Stats.Hubs, hubs[i].Label)
		}
	}
	sort.Slice(g.Nodes, func(i, j int) bool { return g.Nodes[i].ID < g.Nodes[j].ID })
	sort.Slice(g.Edges, func(i, j int) bool {
		if g.Edges[i].From != g.Edges[j].From {
			return g.Edges[i].From < g.Edges[j].From
		}
		return g.Edges[i].To < g.Edges[j].To
	})
}

// Neighbors returns node IDs within depth hops (graph engineering:
// expand context deterministically around a seed, 0 tokens).
func (g *Graph) Neighbors(id string, depth int) []string {
	if depth < 1 {
		depth = 1
	}
	seen := map[string]bool{id: true}
	frontier := []string{id}
	for d := 0; d < depth; d++ {
		var next []string
		for _, cur := range frontier {
			for nb := range g.adj[cur] {
				if !seen[nb] {
					seen[nb] = true
					next = append(next, nb)
				}
			}
		}
		frontier = next
	}
	delete(seen, id)
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// Path is BFS shortest path between two node IDs, nil if none.
func (g *Graph) Path(from, to string) []string {
	prev := map[string]string{from: ""}
	queue := []string{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == to {
			var path []string
			for c := to; c != ""; c = prev[c] {
				path = append([]string{c}, path...)
			}
			return path
		}
		nbs := make([]string, 0, len(g.adj[cur]))
		for nb := range g.adj[cur] {
			nbs = append(nbs, nb)
		}
		sort.Strings(nbs)
		for _, nb := range nbs {
			if _, ok := prev[nb]; !ok {
				prev[nb] = cur
				queue = append(queue, nb)
			}
		}
	}
	return nil
}

// Find returns node IDs whose label/path contains query (folded).
func (g *Graph) Find(query string) []string {
	q := fold(query)
	var out []string
	for _, n := range g.Nodes {
		if strings.Contains(fold(n.Label+" "+n.Path), q) {
			out = append(out, n.ID)
		}
	}
	return out
}
