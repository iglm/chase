package agent

// Algoritmos locales en lenguaje natural (M-328, 0 tokens,
// biblioteca estándar pura, internal/algoritmos implementado
// desde cero tras la cosecha de TheAlgorithms/Go, MIT):
//
//	busca estos términos: broca, roya en <archivo>
//	busca los términos broca y roya en mi memoria
//	ruta más corta de casa a lote con tramos: casa-cruce 5, cruce-lote 2
//	corrige el tecleo: herramietnas
//	<herramietnas locales> (tecleo cercano) -> herramientas locales
//
// Aho-Corasick busca muchos términos en una sola pasada,
// Dijkstra resuelve la ruta, Levenshtein perdona tecleos y una
// caché LRU acotada guarda búsquedas repetidas en archivos.
// Prefijos explícitos en palabras normales: la conversación
// común nunca queda secuestrada.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/algoritmos"
)

// termSearchCache guarda conteos por archivo+huella+terminos:
// repetir la misma búsqueda no relee el archivo (LRU, M-328).
var termSearchCache = algoritmos.NewLRU[string, string](64)

var (
	termsInFileRe = regexp.MustCompile(`(?i)^busca(?:me)?\s+(?:estos\s+|los\s+|las\s+)?t[eé]rminos?\s*:?\s+(.+?)\s+en\s+(?:el\s+archivo\s+|la\s+carpeta\s+)?(\S.+)$`)
	routeRe       = regexp.MustCompile(`(?i)^(?:cu[aá]l\s+es\s+la\s+|dime\s+la\s+)?ruta\s+m[aá]s\s+corta\s+de\s+(.+?)\s+a\s+(.+?)(?:\s+con\s+(?:estos\s+)?tramos?\s*:?\s+(.+))?$`)
	typoFixRe     = regexp.MustCompile(`(?i)^corrige(?:me)?\s+(?:el\s+)?tecleo\s*:?\s+(.+)$`)
	edgeRe        = regexp.MustCompile(`^(.+?)\s*[-–—>]\s*(.+?)\s+([0-9]+(?:[.,][0-9]+)?)$`)
)

// knownPhrases are the natural phrases Levenshtein forgives
// typing slips for; only safe, read-only listings execute.
var knownPhrases = []string{
	"herramientas locales", "herramientas", "conectores",
	"estado", "status", "doctor completo", "duplicados",
	"libro mayor", "audita docs", "foto gps", "vigila url",
}

func splitTerms(raw string) []string {
	raw = strings.NewReplacer(" y ", ",", " e ", ",", ";", ",").Replace(raw)
	var terms []string
	for _, part := range strings.Split(raw, ",") {
		term := strings.Trim(strings.TrimSpace(part), "\"'«»")
		if term != "" {
			terms = append(terms, term)
		}
	}
	return terms
}

func (a *Agent) algoritmosAnswer(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	reply := func(text string) (Reply, bool) {
		return Reply{Text: text, Route: "algoritmos"}, true
	}

	// Ruta más corta (Dijkstra).
	if m := routeRe.FindStringSubmatch(trimmed); m != nil {
		from := strings.TrimSpace(m[1])
		to := strings.TrimSpace(m[2])
		rawEdges := strings.TrimSpace(m[3])
		if rawEdges == "" {
			return reply("Para calcular la ruta más corta de " + from + " a " + to +
				" necesito los tramos con su distancia, así en palabras normales:\n" +
				"«ruta más corta de " + from + " a " + to + " con tramos: " +
				from + "-cruce 5, cruce-" + to + " 2»\n" +
				"Con eso la resuelvo aquí mismo, a 0 tokens (Dijkstra).")
		}
		var edges []algoritmos.Edge
		for _, part := range strings.Split(rawEdges, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			em := edgeRe.FindStringSubmatch(part)
			if em == nil {
				return reply("No entendí el tramo «" + part + "». Escríbelo como «casa-cruce 5» " +
					"(lugar-lugar distancia) y separo los demás con comas; no adivino distancias.")
			}
			cost, err := strconv.ParseFloat(strings.Replace(em[3], ",", ".", 1), 64)
			if err != nil {
				return reply("Distancia ilegible en el tramo «" + part + "».")
			}
			edges = append(edges, algoritmos.Edge{
				From: normLow(em[1]), To: normLow(em[2]), Cost: cost,
			})
		}
		path, total, ok := algoritmos.ShortestPath(edges, normLow(from), normLow(to))
		if !ok {
			return reply("Con esos tramos no hay camino de " + from + " a " + to +
				" (0 tokens). Revisa que los nombres de los lugares coincidan en todos los tramos.")
		}
		return reply(fmt.Sprintf("Ruta más corta de %s a %s (Dijkstra, 0 tokens): %s — distancia total %s.",
			from, to, strings.Join(path, " → "), strconv.FormatFloat(total, 'f', -1, 64)))
	}

	// Buscar muchos términos en una pasada (Aho-Corasick).
	if m := termsInFileRe.FindStringSubmatch(trimmed); m != nil {
		terms := splitTerms(m[1])
		target := strings.Trim(strings.TrimSpace(m[2]), "\"'")
		if len(terms) == 0 {
			return reply("Dime qué términos busco, por ejemplo: «busca estos términos: broca, roya en mi memoria».")
		}
		if normLow(target) == "mi memoria" || normLow(target) == "la memoria" ||
			normLow(target) == "memoria" || normLow(target) == "mi cerebro" {
			if a.Cerebro == "" {
				return reply("No tengo carpeta de memoria configurada en esta sesión para buscar «" +
					strings.Join(terms, ", ") + "».")
			}
			target = a.Cerebro
		}
		return reply(searchTermsInPath(terms, target))
	}

	// Corrección de tecleos (Levenshtein).
	if m := typoFixRe.FindStringSubmatch(trimmed); m != nil {
		word := strings.TrimSpace(m[1])
		best, dist, ok := algoritmos.Closest(word, knownPhrases, 4)
		if !ok {
			return reply("«" + word + "» no se parece a ninguna frase que conozca " +
				"(herramientas locales, conectores, estado…). Escríbela en palabras normales y la ejecuto.")
		}
		if dist == 0 {
			return reply("«" + word + "» ya está bien escrito: es «" + best + "» (0 tokens).")
		}
		return reply(fmt.Sprintf("Quisiste decir «%s» (distancia de tecleo %d, Levenshtein, 0 tokens). "+
			"Escríbelo así y lo ejecuto, o pídemelo en palabras normales.", best, dist))
	}

	// Tecleo cercano a «herramientas locales»: se ejecuta la
	// lista segura en vez de devolver la tarea (nunca devolver).
	low := normLow(trimmed)
	if len([]rune(low)) >= 10 && low != "herramientas locales" {
		if best, dist, ok := algoritmos.Closest(low,
			[]string{"herramientas locales"}, 3); ok && dist > 0 {
			if rep, handled := a.localToolsAnswer(best); handled {
				rep.Text = "Entendí «" + best + "» (tecleo corregido, 0 tokens).\n" + rep.Text
				return rep, true
			}
		}
	}
	return Reply{}, false
}

// searchTermsInPath counts term occurrences in one file or in
// every .md/.txt of a folder (bounded), Aho-Corasick one pass
// per file, LRU-cached by path+size+mtime+terms.
func searchTermsInPath(terms []string, target string) string {
	info, err := os.Stat(target)
	if err != nil {
		return "No pude abrir «" + target + "»: " + err.Error() +
			". Dame la ruta del archivo o di «en mi memoria»."
	}
	matcher := algoritmos.NewMatcher(terms)
	type hit struct {
		file   string
		counts map[string]int
		total  int
	}
	var hits []hit
	files := 0
	scan := func(path string, size int64, mtime int64) {
		if size > 4<<20 {
			return
		}
		key := fmt.Sprintf("%s|%d|%d|%s", path, size, mtime, strings.Join(terms, ","))
		if cached, ok := termSearchCache.Get(key); ok {
			var counts map[string]int
			var total int
			for _, part := range strings.Split(cached, ";") {
				kv := strings.SplitN(part, "=", 2)
				if len(kv) == 2 {
					n, _ := strconv.Atoi(kv[1])
					if counts == nil {
						counts = map[string]int{}
					}
					counts[kv[0]] = n
					total += n
				}
			}
			files++
			if total > 0 {
				hits = append(hits, hit{file: path, counts: counts, total: total})
			}
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return
		}
		files++
		counts := matcher.CountByPattern(string(data))
		total := 0
		var encoded []string
		for _, term := range matcher.Patterns() {
			encoded = append(encoded, term+"="+strconv.Itoa(counts[term]))
			total += counts[term]
		}
		termSearchCache.Put(key, strings.Join(encoded, ";"))
		if total > 0 {
			hits = append(hits, hit{file: path, counts: counts, total: total})
		}
	}
	if info.IsDir() {
		_ = filepath.WalkDir(target, func(path string, d os.DirEntry, err error) error {
			if err != nil || files >= 500 {
				return nil
			}
			if d.IsDir() {
				if strings.HasPrefix(d.Name(), ".") && path != target {
					return filepath.SkipDir
				}
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext != ".md" && ext != ".txt" && ext != ".csv" {
				return nil
			}
			if fi, err := d.Info(); err == nil {
				scan(path, fi.Size(), fi.ModTime().Unix())
			}
			return nil
		})
	} else {
		scan(target, info.Size(), info.ModTime().Unix())
	}
	if files == 0 {
		return "No encontré archivos de texto (.md/.txt/.csv) para buscar en «" + target + "»."
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].total > hits[j].total })
	var b strings.Builder
	fmt.Fprintf(&b, "Busqué %d términos en %d archivo(s) en una sola pasada (Aho-Corasick, 0 tokens):\n",
		len(terms), files)
	grand := map[string]int{}
	for _, h := range hits {
		for term, n := range h.counts {
			grand[term] += n
		}
	}
	for _, term := range matcher.Patterns() {
		fmt.Fprintf(&b, "• «%s»: %d vez/veces\n", term, grand[term])
	}
	if len(hits) == 0 {
		b.WriteString("Sin coincidencias en " + target + ".")
		return strings.TrimSpace(b.String())
	}
	b.WriteString("Archivos con coincidencias:\n")
	for i, h := range hits {
		if i >= 15 {
			fmt.Fprintf(&b, "… y %d archivo(s) más\n", len(hits)-15)
			break
		}
		fmt.Fprintf(&b, "• %s (%d)\n", h.file, h.total)
	}
	return strings.TrimSpace(b.String())
}
