package tools

// Descubrimiento y ayuda de herramientas locales (frente C):
// «herramientas» resume categorías con el conteo honesto sin
// volcar las 246 nombradas; «herramienta <nombre>», «ayuda
// <nombre>» y «cómo uso <nombre>» devuelven la ficha (descripción,
// alias, ejemplos, límites); «busca herramienta <tema>» encuentra
// por nombre/alias/descripción con tolerancia a acentos; y un
// nombre cercano con typo sugiere el correcto sin ejecutar nada.
// Todo a 0 tokens, reutilizando Catalog(), MasterCatalog120() y
// ToolCounts() — ninguna cifra ni lista se escribe a mano aquí.
//
// Solo reclama formas explícitas de descubrimiento: la
// conversación ordinaria («las herramientas de la finca…»,
// «cómo uso el tractor», «ayuda» a secas, que tiene su ayuda
// general en el agente) y las preguntas de opinión (ya filtradas
// en TryIn) siguen para el modelo. Las listas completas ya
// existentes («herramientas 120», «herramientas nuevas»,
// «herramientas avanzadas», «catalogo-120») no se tocan: este
// despacho corre antes, pero sus formas exactas no las capturan.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// ayudaEntry es la vista uniforme de una herramienta invocable:
// entradas del catálogo más las del maestro que no se solapan
// (la misma cuenta que ToolCounts declara como Named).
type ayudaEntry struct {
	name     string
	desc     string
	family   string // solo maestro y ampliación; "" en el resto
	aliases  []string
	examples []string
	master   bool
}

func ayudaEntries() []ayudaEntry {
	cat := Catalog()
	out := make([]ayudaEntry, 0, len(cat)+MasterCatalogCount)
	seen := make(map[string]bool, len(cat))
	for _, t := range cat {
		seen[t.Name] = true
		out = append(out, ayudaEntry{
			name: t.Name, desc: t.Description,
			aliases: t.Aliases, examples: t.Examples,
		})
	}
	// Familia de la ampliación, para la ficha y la búsqueda.
	fam := map[string]string{}
	for _, s := range Expansion60Specs() {
		fam[s.Name] = s.Family
	}
	for i := range out {
		out[i].family = fam[out[i].name]
	}
	for _, m := range MasterCatalog120() {
		if seen[m.Name] {
			continue // solape: ya está como entrada del catálogo
		}
		out = append(out, ayudaEntry{
			name:   m.Name,
			desc:   "Herramienta del catálogo maestro, familia «" + m.Family + "». Despacho explícito «" + m.Name + ": datos».",
			family: m.Family, examples: []string{m.Example}, master: true,
		})
	}
	return out
}

// ayudaNorm normaliza para comparar nombres: sin acentos ni
// mayúsculas (fold), guiones y guiones bajos como espacios,
// comillas de cita fuera y espacios colapsados. Así
// «interés-compuesto», «interes compuesto» e «INTERÉS COMPUESTO»
// son el mismo nombre.
func ayudaNorm(s string) string {
	s = fold(strings.TrimSpace(s))
	s = strings.NewReplacer("-", " ", "_", " ", "«", "", "»", "",
		"\"", "", "'", "", "`", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func ayudaCompact(s string) string {
	return strings.ReplaceAll(ayudaNorm(s), " ", "")
}

// --- formas reclamadas -------------------------------------------------

// ayudaOverviewForms: pedir el panorama. Formas exactas a
// propósito: «herramientas 120/nuevas/avanzadas» son las listas
// completas de sus despachadores y no deben caer aquí.
var ayudaOverviewForms = map[string]bool{
	"herramientas": true, "herramientas locales": true,
	"herramientas disponibles": true, "herramientas locales disponibles": true,
	"lista de herramientas": true, "listar herramientas": true,
	"catalogo de herramientas": true, "catalogo herramientas": true,
	"que herramientas": true, "que herramientas tienes": true,
	"que herramientas hay": true, "que herramientas locales tienes": true,
	"cuales herramientas": true, "cuales herramientas tienes": true,
	"tools": true, "local tools": true,
}

var (
	// «busca herramienta <tema>» y variantes de propósito.
	ayudaSearchRe = regexp.MustCompile(`^(?:busca|buscar|buscame|encuentra|encontrar)\s+(?:una\s+|la\s+|las\s+)?herramientas?\s+(?:para\s+|de\s+|sobre\s+)?(.+)$`)
	ayudaParaRe   = regexp.MustCompile(`^(?:herramientas?\s+para|que\s+herramienta\s+(?:sirve|hay|uso|puedo\s+usar)\s+para)\s+(.+)$`)
	// «herramienta <nombre>» / «ayuda <nombre>» / «cómo uso <nombre>»:
	// solo reclaman si el nombre resuelve exacto o cercano (typo);
	// si no, es conversación («ayuda con la cosecha»).
	ayudaFichaRe = regexp.MustCompile(`^(?:herramienta|ayuda(?:\s+con\s+la\s+herramienta|\s+de\s+la\s+herramienta|\s+herramienta)?|como\s+(?:uso|usar|se\s+usa|funciona)(?:\s+la\s+herramienta)?|ficha(?:\s+de\s+la\s+herramienta|\s+de)?)\s+(.+)$`)
	// Despacho con typo: «matriz-decision-ponderda: datos». Solo
	// cabeza con guiones (forma de nombre de herramienta); una
	// etiqueta ordinaria («nota: …», «fecha: …») nunca entra.
	ayudaTypoDispatchRe = regexp.MustCompile(`^([a-z0-9]+(?:-[a-z0-9]+)+)\s*:\s*\S`)
)

// tryAyudaHerramientas es el despacho de descubrimiento. payload
// conserva acentos para citar lo pedido; folded es la vista de
// comparación (mismos índices de runas al inicio).
func tryAyudaHerramientas(payload, folded string) (string, bool) {
	f := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(folded), ":"))
	if ayudaOverviewForms[f] {
		return ayudaOverview(), true
	}
	// Salida barata para la conversación ordinaria: sin palabra
	// disparadora al inicio no se construye ningún catálogo.
	trigger := false
	for _, p := range []string{"busca", "encuentra", "encontrar", "herramienta", "ayuda",
		"como uso", "como usar", "como se usa", "como funciona",
		"ficha", "que herramienta"} {
		if strings.HasPrefix(f, p) {
			trigger = true
			break
		}
	}
	if trigger {
		if m := ayudaSearchRe.FindStringSubmatchIndex(f); m != nil {
			return ayudaSearch(ayudaSlice(payload, f, m[2])), true
		}
		if m := ayudaParaRe.FindStringSubmatchIndex(f); m != nil {
			return ayudaSearch(ayudaSlice(payload, f, m[2])), true
		}
		if m := ayudaFichaRe.FindStringSubmatchIndex(f); m != nil {
			nombre := ayudaSlice(payload, f, m[2])
			// Un nombre de herramienta es corto; una frase larga
			// tras «ayuda/cómo uso» es conversación, no ficha.
			if len(strings.Fields(nombre)) <= 5 {
				if out, ok := ayudaFicha(nombre); ok {
					return out, true
				}
			}
			return "", false
		}
		return "", false
	}
	// Typo en despacho explícito «nombre-con-guiones: datos»:
	// sugiere el nombre correcto y no ejecuta nada. El nombre
	// exacto lo ejecutan los despachadores de siempre, después.
	if m := ayudaTypoDispatchRe.FindStringSubmatch(f); m != nil && len(m[1]) >= 6 {
		if out, ok := ayudaTypoSuggest(m[1]); ok {
			return out, true
		}
	}
	return "", false
}

// ayudaSlice devuelve el resto de payload desde el desplazamiento
// en runas que el regex marcó sobre folded (fold conserva el
// conteo de runas, así los índices coinciden).
func ayudaSlice(payload, folded string, byteIdx int) string {
	runeIdx := len([]rune(folded[:byteIdx]))
	r := []rune(payload)
	if runeIdx > len(r) {
		return ""
	}
	return strings.TrimSpace(string(r[runeIdx:]))
}

// --- panorama por categorías -------------------------------------------

func ayudaOverview() string {
	c := ToolCounts()
	var b strings.Builder
	b.WriteString("🧰 Herramientas locales de Chase (0 tokens, sin modelo; corren en el binario).\n")
	b.WriteString(CountLineES() + "\n")
	fmt.Fprintf(&b, "No te vuelco las %d: van por categoría, con cómo explorar cada una.\n\n", c.Named)

	samples := func(names []string, n int) string {
		if len(names) > n {
			return strings.Join(names[:n], ", ") + "…"
		}
		return strings.Join(names, ", ")
	}
	names := func(tools []Tool) []string {
		out := make([]string, len(tools))
		for i, t := range tools {
			out[i] = t.Name
		}
		return out
	}
	metaNames := func(ms []UniversalToolMeta) []string {
		out := make([]string, len(ms))
		for i, t := range ms {
			out[i] = t.Name
		}
		return out
	}

	fmt.Fprintf(&b, "• Núcleo, cálculo, texto y campo (%d): %s\n", len(catalog), samples(names(catalog), 5))
	uni := UniversalCatalog()
	fmt.Fprintf(&b, "• Universales, datos, finanzas y formatos (%d): %s\n", len(uni), samples(metaNames(uni), 5))
	adv := AdvancedCatalog()
	fmt.Fprintf(&b, "• Suite avanzada Excel/PDF/repos (%d): %s Lista completa: «herramientas avanzadas».\n", len(adv), samples(metaNames(adv), 4))
	aux := AuxiliaryLocalCatalog()
	fmt.Fprintf(&b, "• Auxiliares locales, preparar/filtrar antes del modelo (%d): %s\n", len(aux), samples(names(aux), 4))

	// Ampliación por familias, contadas de la fuente real.
	famCount := map[string]int{}
	var famOrder []string
	for _, s := range Expansion60Specs() {
		if famCount[s.Family] == 0 {
			famOrder = append(famOrder, s.Family)
		}
		famCount[s.Family]++
	}
	fams := make([]string, len(famOrder))
	for i, f := range famOrder {
		fams[i] = fmt.Sprintf("%s (%d)", f, famCount[f])
	}
	fmt.Fprintf(&b, "• Ampliación hogar/campo/negocio/datos y más (%d) en %d familias: %s. Lista completa: «herramientas nuevas».\n",
		len(Expansion60Specs()), len(famOrder), strings.Join(fams, ", "))

	ole := Oleadas234Catalog()
	suffix := make([]string, len(ole))
	for i, t := range ole {
		suffix[i] = strings.TrimPrefix(t.Name, "oleada-")
	}
	fmt.Fprintf(&b, "• Oleadas documentos/texto/campo/ML y más (%d familias): %s. Despacho «familia: …», p. ej. «campo: festivos 2026».\n",
		len(ole), strings.Join(suffix, ", "))

	// Maestro: 12 familias, nombre corto antes de la primera coma.
	master := MasterCatalog120()
	var mfam []string
	seenFam := map[string]bool{}
	for _, m := range master {
		if seenFam[m.Family] {
			continue
		}
		seenFam[m.Family] = true
		short := m.Family
		if i := strings.Index(short, ". "); i >= 0 {
			short = short[i+2:]
		}
		if i := strings.Index(short, ","); i >= 0 {
			short = short[:i]
		}
		mfam = append(mfam, short)
	}
	fmt.Fprintf(&b, "• Catálogo maestro (%d) en %d familias: %s. Lista completa: «catalogo-120».\n",
		len(master), len(mfam), strings.Join(mfam, ", "))
	b.WriteString("• Negocios, trading analítico paper y ciencia de datos (3): chase-negocios, chase-trading-analitico-paper, ciencia-datos.\n")

	b.WriteString("\nPara descubrir sin volcar todo:\n")
	b.WriteString("• «busca herramienta <tema>» — p. ej. «busca herramienta fertilizante».\n")
	b.WriteString("• «herramienta <nombre>», «ayuda <nombre>» o «cómo uso <nombre>» — la ficha con ejemplos y límites.\n")
	b.WriteString("• Y en palabras ordinarias también ejecuto: «convierte 5 km a millas», «15% de 200».")
	return b.String()
}

// --- ficha ---------------------------------------------------------------

// ayudaResolve busca nombre o alias exactos (normalizados).
// Devuelve las coincidencias y si fue por alias.
func ayudaResolve(entries []ayudaEntry, nombre string) ([]ayudaEntry, bool) {
	want := ayudaNorm(nombre)
	want = strings.TrimPrefix(want, "la ")
	want = strings.TrimPrefix(want, "el ")
	want = strings.TrimPrefix(want, "una ")
	var byName, byAlias []ayudaEntry
	for _, e := range entries {
		if ayudaNorm(e.name) == want {
			byName = append(byName, e)
			continue
		}
		for _, a := range e.aliases {
			if ayudaNorm(a) == want {
				byAlias = append(byAlias, e)
				break
			}
		}
	}
	if len(byName) > 0 {
		return byName, false
	}
	return byAlias, true
}

func ayudaFicha(nombre string) (string, bool) {
	entries := ayudaEntries()
	hits, viaAlias := ayudaResolve(entries, nombre)
	if len(hits) == 1 {
		return ayudaRenderFicha(hits[0], nombre, viaAlias), true
	}
	if len(hits) > 1 {
		var b strings.Builder
		fmt.Fprintf(&b, "«%s» es alias de %d herramientas; pide la ficha por el nombre exacto:\n", nombre, len(hits))
		for _, h := range hits {
			fmt.Fprintf(&b, "• «ayuda %s» — %s\n", h.name, ayudaTruncate(h.desc, 100))
		}
		return strings.TrimSpace(b.String()), true
	}
	// Sin exacto: ¿typo cercano? Sugiere sin ejecutar nada.
	if sug := ayudaClose(entries, nombre); len(sug) > 0 {
		return ayudaRenderSuggest(nombre, sug), true
	}
	return "", false
}

func ayudaRenderFicha(e ayudaEntry, pedido string, viaAlias bool) string {
	var b strings.Builder
	if viaAlias {
		fmt.Fprintf(&b, "🧰 `%s` (pedida por su alias «%s») — %s\n", e.name, pedido, e.desc)
	} else {
		fmt.Fprintf(&b, "🧰 `%s` — %s\n", e.name, e.desc)
	}
	if e.family != "" && !e.master {
		fmt.Fprintf(&b, "Familia: %s.\n", e.family)
	}
	// Alias útiles: sin repetir el nombre ni formas vacías.
	var alias []string
	seen := map[string]bool{ayudaNorm(e.name): true}
	for _, a := range e.aliases {
		if n := ayudaNorm(a); n != "" && !seen[n] {
			seen[n] = true
			alias = append(alias, a)
		}
	}
	if len(alias) > 0 {
		if len(alias) > 8 {
			alias = alias[:8]
		}
		fmt.Fprintf(&b, "Alias: %s.\n", strings.Join(alias, ", "))
	}
	if len(e.examples) > 0 {
		b.WriteString("Ejemplos:\n")
		for i, ex := range e.examples {
			if i == 4 {
				break
			}
			fmt.Fprintf(&b, "• «%s»\n", ayudaOneLine(ex))
		}
	}
	// Límites desde el registro único (precondiciones declaradas);
	// el maestro declara los suyos de despacho.
	limits := ""
	network := false
	if e.master {
		limits = "despacho solo por nombre explícito «" + e.name + ": datos» con los datos completos; las de archivo solo leen dentro de la carpeta autorizada"
	} else if spec, ok := RegistrySpec(e.name); ok {
		limits = strings.Join(spec.Preconditions, "; ")
		network = spec.NeedsNetwork
	}
	if limits != "" {
		fmt.Fprintf(&b, "Límites: %s.\n", limits)
	}
	if network {
		b.WriteString("Costo: 0 tokens, local; esta sí usa red (declarada arriba).")
	} else {
		b.WriteString("Costo: 0 tokens, local, sin red.")
	}
	return b.String()
}

// --- typo: sugerencia sin ejecutar ---------------------------------------

// ayudaClose devuelve herramientas cuyo nombre o alias está a
// distancia de edición pequeña de lo pedido (typo), ordenadas por
// cercanía. Umbral según largo: nombres cortos admiten 1, los
// largos hasta 3; más lejos ya no es typo, es otro tema.
func ayudaClose(entries []ayudaEntry, nombre string) []ayudaEntry {
	want := ayudaCompact(nombre)
	if len([]rune(want)) < 4 {
		return nil
	}
	type cand struct {
		e    ayudaEntry
		dist int
	}
	best := map[string]int{}
	byName := map[string]ayudaEntry{}
	for _, e := range entries {
		forms := append([]string{e.name}, e.aliases...)
		for _, f := range forms {
			cf := ayudaCompact(f)
			if cf == "" || cf == want {
				continue
			}
			d := ayudaLev(want, cf)
			// Prefijo casi completo también es typo de tecleo
			// («calcula» por «calculadora» no: eso es alias; pero
			// «matriz-decision-ponder» sí sugiere la completa).
			if strings.HasPrefix(cf, want) && len([]rune(cf))-len([]rune(want)) <= 3 {
				if dd := len([]rune(cf)) - len([]rune(want)); dd < d {
					d = dd
				}
			}
			limit := 1
			switch n := len([]rune(cf)); {
			case n > 14:
				limit = 3
			case n > 6:
				limit = 2
			}
			if d <= limit {
				if cur, ok := best[e.name]; !ok || d < cur {
					best[e.name] = d
					byName[e.name] = e
				}
			}
		}
	}
	var cands []cand
	for name, d := range best {
		cands = append(cands, cand{byName[name], d})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].dist != cands[j].dist {
			return cands[i].dist < cands[j].dist
		}
		return cands[i].e.name < cands[j].e.name
	})
	if len(cands) > 3 {
		cands = cands[:3]
	}
	out := make([]ayudaEntry, len(cands))
	for i, c := range cands {
		out[i] = c.e
	}
	return out
}

func ayudaRenderSuggest(pedido string, sug []ayudaEntry) string {
	var b strings.Builder
	fmt.Fprintf(&b, "No tengo una herramienta llamada «%s» y no ejecuté nada. ¿Quisiste decir", pedido)
	for i, s := range sug {
		if i > 0 {
			b.WriteString(" o")
		}
		fmt.Fprintf(&b, " `%s`", s.name)
	}
	b.WriteString("?\n")
	for _, s := range sug {
		fmt.Fprintf(&b, "• «ayuda %s» para su ficha", s.name)
		if len(s.examples) > 0 {
			fmt.Fprintf(&b, "; ejemplo de uso: «%s»", ayudaOneLine(s.examples[0]))
		}
		b.WriteString("\n")
	}
	b.WriteString("O busca por tema: «busca herramienta <tema>».")
	return b.String()
}

// ayudaTypoSuggest cubre el despacho «nombre-con-typo: datos»:
// solo sugiere si la cabeza no es nombre/alias exacto (eso lo
// ejecutan los despachadores) y hay un cercano claro.
func ayudaTypoSuggest(head string) (string, bool) {
	entries := ayudaEntries()
	if hits, _ := ayudaResolve(entries, head); len(hits) > 0 {
		return "", false
	}
	sug := ayudaClose(entries, head)
	if len(sug) == 0 {
		return "", false
	}
	return ayudaRenderSuggest(head, sug), true
}

// ayudaLev es la distancia de Levenshtein por runas, con corte
// temprano si la diferencia de largos ya supera el umbral útil.
func ayudaLev(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min3(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

// --- búsqueda por tema ---------------------------------------------------

var ayudaStopwords = map[string]bool{
	"para": true, "de": true, "la": true, "el": true, "los": true,
	"las": true, "un": true, "una": true, "unos": true, "unas": true,
	"que": true, "con": true, "en": true, "y": true, "o": true,
	"sobre": true, "sirve": true, "herramienta": true, "herramientas": true,
}

// ayudaSearch encuentra por nombre, alias, familia, descripción y
// ejemplos, sin acentos en ninguno de los dos lados. Devuelve
// como máximo 8, ordenadas por puntaje y nombre (determinista).
func ayudaSearch(tema string) string {
	tema = strings.TrimSpace(tema)
	var tokens []string
	for _, w := range strings.Fields(ayudaNorm(tema)) {
		if !ayudaStopwords[w] && len([]rune(w)) >= 2 {
			tokens = append(tokens, w)
		}
	}
	c := ToolCounts()
	if len(tokens) == 0 {
		return "¿Sobre qué tema busco la herramienta? P. ej. «busca herramienta fertilizante» o «busca herramienta pdf». El panorama por categorías sale con «herramientas»."
	}
	phrase := strings.Join(tokens, " ")
	type hit struct {
		e     ayudaEntry
		score float64
	}
	var hits []hit
	for _, e := range ayudaEntries() {
		score := 0.0
		fields := []struct {
			text   string
			weight float64
		}{
			{e.name, 10},
			{strings.Join(e.aliases, " "), 8},
			{e.family, 5},
			{e.desc, 4},
			{strings.Join(e.examples, " "), 2},
		}
		for _, f := range fields {
			norm := ayudaNorm(f.text)
			words := strings.Fields(norm)
			if len(tokens) > 1 && strings.Contains(norm, phrase) {
				score += f.weight * 1.5
			}
			for _, tok := range tokens {
				best := 0.0
				for _, w := range words {
					switch {
					case w == tok:
						best = f.weight
					case ayudaPrefixMatch(tok, w) && best < f.weight*0.7:
						best = f.weight * 0.7
					}
					if best == f.weight {
						break
					}
				}
				score += best
			}
		}
		if score > 0 {
			hits = append(hits, hit{e, score})
		}
	}
	if len(hits) == 0 {
		return fmt.Sprintf("No encontré herramienta local para «%s» entre las %d nombradas, y no ejecuté nada. Prueba otro término (sin acentos también vale) o pide «herramientas» para ver las categorías.", tema, c.Named)
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].e.name < hits[j].e.name
	})
	shown := hits
	if len(shown) > 8 {
		shown = shown[:8]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "🔎 Herramientas para «%s» (%d de %d nombradas, 0 tokens):\n", tema, len(shown), c.Named)
	for _, h := range shown {
		fmt.Fprintf(&b, "• `%s` — %s", h.e.name, ayudaTruncate(h.e.desc, 110))
		if len(h.e.examples) > 0 {
			fmt.Fprintf(&b, " Ej.: «%s»", ayudaOneLine(h.e.examples[0]))
		}
		b.WriteString("\n")
	}
	if len(hits) > len(shown) {
		fmt.Fprintf(&b, "Hay %d coincidencias más; afina el tema o pide la ficha con «ayuda <nombre>».", len(hits)-len(shown))
	} else {
		b.WriteString("Pide la ficha completa con «ayuda <nombre>».")
	}
	return b.String()
}

// ayudaPrefixMatch tolera singular/plural y raíz común:
// «fertilizantes» encuentra «fertilizante», «estadistica»
// encuentra «estadisticas». Exige raíz de al menos 5 runas.
func ayudaPrefixMatch(tok, word string) bool {
	rt, rw := []rune(tok), []rune(word)
	if len(rt) < 5 || len(rw) < 5 {
		return false
	}
	short, long := tok, word
	if len(rt) > len(rw) {
		short, long = word, tok
	}
	return strings.HasPrefix(long, short) &&
		len([]rune(long))-len([]rune(short)) <= 3
}

func ayudaOneLine(s string) string {
	s = strings.ReplaceAll(s, "\n", " ⏎ ")
	return ayudaTruncate(strings.Join(strings.Fields(s), " "), 160)
}

func ayudaTruncate(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	cut := string(r[:maxRunes])
	if i := strings.LastIndex(cut, " "); i > maxRunes/2 {
		cut = cut[:i]
	}
	return strings.TrimSpace(cut) + "…"
}

// DescubrimientoReclama dice si msg es una forma explícita de
// descubrimiento de herramientas (panorama, ficha o búsqueda por
// tema) que este despacho reclama a 0 tokens. El agente lo usa
// como sintaxis cerrada: con modelo, no espera al modelo para
// listar lo que Go ya sabe; sin modelo, no degrada.
func DescubrimientoReclama(msg string) bool {
	orig := strings.TrimSpace(msg)
	if orig == "" || len([]rune(orig)) > maxInputRunes {
		return false
	}
	orig = strings.TrimLeft(orig, "¿¡ ")
	trimmed := stripSentenceEnd(orig, true)
	payload := stripSentenceEnd(orig, false)
	if trimmed == "" {
		return false
	}
	_, ok := tryAyudaHerramientas(payload, fold(trimmed))
	return ok
}
